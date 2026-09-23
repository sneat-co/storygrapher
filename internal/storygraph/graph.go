// Package storygraph is the Go port of storygrapher/cli.py's core: loading
// an inGitDB-shaped story project, validating it, and answering bounded
// context/explain/knowledge/refs/stats queries. See Load's doc comment for
// the loader-reuse decision (custom port vs github.com/ingitdb/ingitdb-go)
// and spec/decisions/0001-go-port-own-loader-not-ingitdb.md for the fuller
// record.
package storygraph

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// coreCollections are the collections storygrapher's own validate()/context()
// logic accesses unconditionally (graph["chapters"], graph["entities"], ...).
// A project that does not declare one of these in root-collections.yaml still
// gets an empty collection for it, so those accesses never fail. This is NOT
// the removed data/<collection> directory fallback (Part 2 issue 8): it never
// looks at the filesystem, it only guarantees the map key exists.
var coreCollections = []string{"entities", "chapters", "events", "relationships", "facts", "questions", "diagnostics"}

// Column is one field of a collection's .collection/definition.yaml.
type Column struct {
	Type       string `yaml:"type"`
	Required   bool   `yaml:"required"`
	ForeignKey string `yaml:"foreign_key"`
}

// RecordFile is the record_file section of a collection definition.
type RecordFile struct {
	RecordsDir   string `yaml:"records_dir"`
	Name         string `yaml:"name"`
	Type         string `yaml:"type"`
	Format       string `yaml:"format"`
	ContentField string `yaml:"content_field"`
	ExcludeRegex string `yaml:"exclude_regex"`
}

// Definition is a collection's .collection/definition.yaml.
type Definition struct {
	Titles     map[string]string `yaml:"titles"`
	RecordFile RecordFile        `yaml:"record_file"`
	Columns    map[string]Column `yaml:"columns"`
}

// RecordPath is the (collection, id) key used by Graph.RecordPaths.
type RecordPath struct {
	Collection string
	ID         string
}

// Graph is a loaded story project: every declared collection's records, plus
// the schema metadata generic checks need (definitions, and each record's
// path relative to the project root, for diagnostics).
type Graph struct {
	Collections map[string]map[string]Record
	Definitions map[string]Definition
	RecordPaths map[RecordPath]string
	// CollectionDirs holds each declared collection's records directory,
	// fs.FS-relative (forward-slash, no leading "/"), for the
	// empty_collection diagnostic (Part 2 issue 4) and for stats(). It
	// includes record_file.records_dir (e.g. the "$records" inGitDB
	// convention) when the collection declares or defaults to one.
	CollectionDirs map[string]string
	// CollectionBaseDirs holds each declared collection's own
	// root-collections.yaml path, fs.FS-relative — deliberately *not*
	// including record_file.records_dir. This is the "collection/id" path
	// authors actually write in cross-references (review finding SERIOUS
	// #3's refs mention-path fix): $records is an inGitDB storage-layout
	// convention invisible to a record's public identity, e.g.
	// famines-castle's artifacts.food collection is at "artifacts/food" and
	// mentions read "artifacts/food/cheesecake", never
	// "artifacts/food/$records/cheesecake".
	CollectionBaseDirs map[string]string
	// HasDefinition reports, per declared collection, whether a
	// .collection/definition.yaml file was found — this is what
	// validate_schema's Python original meant by `definitions.get(collection)`
	// being truthy (a collection can be declared in root-collections.yaml
	// with no definition.yaml at all, e.g. a legacy repository).
	HasDefinition map[string]bool
	// Project is a human-readable label for the loaded project (typically
	// the --project flag's value), used only in error messages. It plays no
	// part in path resolution: every stored path is already fs.FS-relative.
	Project string
	// FS is the filesystem Load read from. validate()'s empty_collection
	// diagnostic (Part 2 issue 4 / review finding SERIOUS #2) needs to peek
	// at a collection's records directory again, beyond what Load itself
	// matched, so it reuses this rather than reopening the project.
	FS fs.FS
	// Order holds each collection's record ids in load order (the order
	// sorted directory globbing produced them, mirroring Python dict
	// insertion order from the original loader). A handful of validate()
	// rules are order-sensitive in Python (e.g. "the first chapter to claim
	// a duplicate number wins"); iterating a Go map directly would make that
	// nondeterministic, so anywhere order matters, iterate via Order instead
	// of ranging the map.
	Order map[string][]string
}

func (g *Graph) collection(name string) map[string]Record {
	if g.Collections[name] == nil {
		return map[string]Record{}
	}
	return g.Collections[name]
}

// ordered returns a collection's records in load order (see Graph.Order).
func (g *Graph) ordered(name string) []Record {
	records := g.collection(name)
	out := make([]Record, 0, len(records))
	for _, id := range g.Order[name] {
		out = append(out, records[id])
	}
	return out
}

// Load reads a StoryGrapher inGitDB project rooted at the given directory.
// It is the one place in this package that touches the real filesystem
// directly (os.DirFS) — everything else, including the rest of Load's own
// logic (loadFS below), works through fs.FS, so it can be driven by an
// in-memory fstest.MapFS in tests exactly as it is driven by a real
// directory here.
func Load(project string) (*Graph, error) {
	return loadFS(os.DirFS(project), project)
}

// loadFS ports storygrapher/cli.py's load(). Loader-reuse decision: this is
// a direct Go port of the Python loader, not a wrapper around
// github.com/ingitdb/ingitdb-go/ingitdb. As of the v0.7.0 module, that
// library does expose lower-level primitives this loader could have been
// built on (validator.ReadDefinition, materializer.NewFileRecordsReader().
// ReadRecords()) — the earlier version of this comment claiming no matching
// primitive existed was wrong. The real reason this loader is its own port
// rather than reusing those: ingitdb's own markdown record parser drops any
// front-matter key not declared in the collection's columns (ingitdb/
// parse.go), which would silently drop real, undeclared story data (e.g.
// Famine's Castle's entities carry an undeclared `aliases` field). See
// spec/decisions/0001-go-port-own-loader-not-ingitdb.md for the full
// rationale, the declined alternative, and what would need to change
// upstream to revisit this.
//
// This loader also does not implement every inGitDB record_file feature;
// where it does not, it fails loudly instead of silently loading nothing
// (review finding SERIOUS #8): a content_field other than the default
// "content", a record format other than yaml/markdown (e.g. a name
// template ending .yml/.json), and a root-collections.yaml namespace-import
// key (containing "*") are all reported as unsupported rather than quietly
// producing an empty collection.
func loadFS(fsys fs.FS, projectLabel string) (*Graph, error) {
	rootsRaw, err := fs.ReadFile(fsys, ".ingitdb/root-collections.yaml")
	if err != nil {
		return nil, fmt.Errorf("not a StoryGrapher inGitDB project: %s", projectLabel)
	}
	var roots map[string]string
	if err := yaml.Unmarshal(rootsRaw, &roots); err != nil || roots == nil {
		return nil, fmt.Errorf(".ingitdb/root-collections.yaml must be a mapping")
	}

	graph := &Graph{
		Collections:        map[string]map[string]Record{},
		Definitions:        map[string]Definition{},
		RecordPaths:        map[RecordPath]string{},
		CollectionDirs:     map[string]string{},
		CollectionBaseDirs: map[string]string{},
		HasDefinition:      map[string]bool{},
		Order:              map[string][]string{},
		Project:            projectLabel,
		FS:                 fsys,
	}

	// Deterministic iteration order for anything that depends on it (none of
	// the response shapes do — collections are addressed by name — but a
	// stable order keeps error messages and stats reproducible).
	names := make([]string, 0, len(roots))
	for name := range roots {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, collection := range names {
		// Review finding SERIOUS #8: a root-collections.yaml key naming a
		// namespace import (inGitDB's "collect every sub-collection under
		// this prefix" convention, e.g. "artifacts.*") is not supported —
		// this loader treats every key as exactly one collection.
		if strings.Contains(collection, "*") {
			return nil, fmt.Errorf("unsupported inGitDB feature: namespace import %q (wildcard root-collections.yaml keys are not supported)", collection)
		}

		relative := roots[collection]
		base := path.Clean(relative)
		graph.CollectionBaseDirs[collection] = base
		definitionPath := path.Join(base, ".collection", "definition.yaml")
		var definition Definition
		if raw, err := fs.ReadFile(fsys, definitionPath); err == nil {
			if err := yaml.Unmarshal(raw, &definition); err != nil {
				return nil, fmt.Errorf("collection definition must be a mapping: %s", definitionPath)
			}
			graph.HasDefinition[collection] = true
		}
		graph.Definitions[collection] = definition

		if err := checkSupportedRecordFile(collection, definition.RecordFile); err != nil {
			return nil, err
		}

		recordsDir := definition.RecordFile.RecordsDir
		if recordsDir == "" {
			recordsDir = "$records"
		}
		directory := base
		if recordsDir != "." {
			directory = path.Join(base, recordsDir)
		}
		graph.CollectionDirs[collection] = directory

		nameTemplate := definition.RecordFile.Name
		if nameTemplate == "" {
			nameTemplate = "{key}.yaml"
		}
		pattern := globPattern(nameTemplate)
		keyPattern, err := keyRegexp(nameTemplate)
		if err != nil {
			return nil, err
		}
		var excluded *regexp.Regexp
		if definition.RecordFile.ExcludeRegex != "" {
			excluded, err = regexp.Compile(definition.RecordFile.ExcludeRegex)
			if err != nil {
				return nil, err
			}
		}

		matches, err := globRecords(fsys, directory, pattern)
		if err != nil {
			return nil, err
		}
		records := map[string]Record{}
		for _, recordPath := range matches {
			// No extension filter here: checkSupportedRecordFile above
			// already guarantees nameTemplate (defaulted or explicit) ends
			// in ".yaml" or ".md", and globRecords only ever returns paths
			// matching pattern, which is nameTemplate with "{key}" replaced
			// by "*" — the literal extension suffix survives that
			// substitution unchanged, so every matched path already has one
			// of those two extensions; a redundant re-check here would
			// never actually filter anything out.
			fileName := path.Base(recordPath)
			if excluded != nil && excluded.MatchString(fileName) {
				continue
			}
			relPosix := strings.TrimPrefix(strings.TrimPrefix(recordPath, directory), "/")
			match := keyPattern.FindStringSubmatch(relPosix)
			if match == nil {
				continue
			}
			key := match[keyPattern.SubexpIndex("key")]
			if _, exists := records[key]; exists {
				return nil, fmt.Errorf("duplicate ID: %s/%s", collection, key)
			}
			record, err := readRecord(fsys, recordPath)
			if err != nil {
				return nil, err
			}
			record["id"] = key
			records[key] = record
			graph.Order[collection] = append(graph.Order[collection], key)
			graph.RecordPaths[RecordPath{collection, key}] = recordPath
		}
		graph.Collections[collection] = records
	}

	for _, collection := range coreCollections {
		if graph.Collections[collection] == nil {
			graph.Collections[collection] = map[string]Record{}
		}
	}
	return graph, nil
}

// checkSupportedRecordFile fails loudly on inGitDB record_file features this
// loader does not implement (review finding SERIOUS #8), rather than
// silently matching zero records:
//   - content_field other than the default "content": readRecord always
//     stores markdown body text under the Go record key "content", which
//     every content-aware feature (char-budget eviction, refs mentions,
//     profile drift) reads directly; honouring an arbitrary declared field
//     name would need threading that name through all of them.
//   - a record format other than yaml/markdown, surfaced either via an
//     explicit record_file.format or via a name template ending in an
//     extension this loader's own matching loop does not recognise
//     (.yaml/.md only) — most commonly .yml or .json.
func checkSupportedRecordFile(collection string, rf RecordFile) error {
	if rf.ContentField != "" && rf.ContentField != "content" {
		return fmt.Errorf("unsupported inGitDB feature: %s declares content_field %q (only the default \"content\" is supported)", collection, rf.ContentField)
	}
	if rf.Format != "" && rf.Format != "yaml" && rf.Format != "markdown" {
		return fmt.Errorf("unsupported inGitDB feature: %s declares record_file.format %q (only \"yaml\" and \"markdown\" are supported)", collection, rf.Format)
	}
	nameTemplate := rf.Name
	if nameTemplate == "" {
		return nil
	}
	ext := path.Ext(strings.ReplaceAll(nameTemplate, "{key}", "key"))
	if ext != "" && ext != ".yaml" && ext != ".md" {
		return fmt.Errorf("unsupported inGitDB feature: %s's record_file.name %q uses extension %q (only .yaml and .md are supported)", collection, nameTemplate, ext)
	}
	return nil
}

// globPattern turns a record_file.name template such as "{key}/README.md"
// into a glob pattern such as "*/README.md".
func globPattern(nameTemplate string) string {
	return strings.ReplaceAll(nameTemplate, "{key}", "*")
}

// keyRegexp ports `"^" + re.escape(name_template).replace(r"\{key\}",
// r"(?P<key>[^/]+)") + "$"`.
func keyRegexp(nameTemplate string) (*regexp.Regexp, error) {
	// Review finding SERIOUS #4: a record_file.name with no "{key}"
	// placeholder at all (e.g. a flat "all.yaml" collection file, which
	// inGitDB supports but this loader does not) used to reach
	// SubexpIndex("key") returning -1 and panic on `match[-1]` the first
	// time a collection was loaded. Fail loudly and specifically instead.
	if !strings.Contains(nameTemplate, "{key}") {
		return nil, fmt.Errorf("unsupported inGitDB collection layout: record_file.name %q has no {key} placeholder", nameTemplate)
	}
	escaped := regexp.QuoteMeta(nameTemplate)
	escapedKey := regexp.QuoteMeta("{key}")
	pattern := "^" + strings.ReplaceAll(escaped, escapedKey, `(?P<key>[^/]+)`) + "$"
	return regexp.Compile(pattern)
}

// globRecords replicates pathlib.Path.glob(pattern) for the limited pattern
// shapes storygrapher's collection definitions use: one or two "/"-separated
// segments, each a plain glob with at most one "*" wildcard. Like pathlib
// glob, it never matches dotfiles/dotdirs (entries whose name starts with
// "." — not just the collection's own ".collection" metadata directory, but
// also any dotfile a story project happens to keep alongside its records,
// e.g. editor swap files or a ".gitkeep").
func globRecords(fsys fs.FS, directory, pattern string) ([]string, error) {
	segments := splitSlash(pattern)
	current := []string{directory}
	for i, seg := range segments {
		last := i == len(segments)-1
		var next []string
		for _, dir := range current {
			entries, err := fs.ReadDir(fsys, dir)
			if err != nil {
				continue // directory absent: no matches from this branch
			}
			for _, entry := range entries {
				name := entry.Name()
				if len(name) > 0 && name[0] == '.' {
					continue
				}
				ok, err := path.Match(seg, name)
				if err != nil {
					return nil, err
				}
				if !ok {
					continue
				}
				full := path.Join(dir, name)
				if last {
					if !entry.IsDir() {
						next = append(next, full)
					}
				} else if entry.IsDir() {
					next = append(next, full)
				}
			}
		}
		current = next
	}
	sort.Strings(current)
	return current, nil
}

func splitSlash(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '/' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}
