// Package storygraph is the Go port of storygrapher/cli.py's core: loading
// an inGitDB-shaped story project, validating it, and answering bounded
// context/explain/knowledge/refs/stats queries. See load.go's doc comment
// for the loader-reuse decision (custom port vs github.com/ingitdb/ingitdb-go).
package storygraph

import (
	"fmt"
	"os"
	"path/filepath"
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
	// joined onto the project path, for the empty_collection diagnostic
	// (Part 2 issue 4) and for stats(). It includes record_file.records_dir
	// (e.g. the "$records" inGitDB convention) when the collection declares
	// or defaults to one.
	CollectionDirs map[string]string
	// CollectionBaseDirs holds each declared collection's own
	// root-collections.yaml path, relative to the project root and
	// PosixToSlash'd (e.g. "data/entities", or "artifacts/food") —
	// deliberately *not* including record_file.records_dir. This is the
	// "collection/id" path authors actually write in cross-references
	// (review finding SERIOUS #3's refs mention-path fix): $records is an
	// inGitDB storage-layout convention invisible to a record's public
	// identity, e.g. famines-castle's artifacts.food collection is at
	// "artifacts/food" and mentions read "artifacts/food/cheesecake", never
	// "artifacts/food/$records/cheesecake".
	CollectionBaseDirs map[string]string
	// HasDefinition reports, per declared collection, whether a
	// .collection/definition.yaml file was found — this is what
	// validate_schema's Python original meant by `definitions.get(collection)`
	// being truthy (a collection can be declared in root-collections.yaml
	// with no definition.yaml at all, e.g. a legacy repository).
	HasDefinition map[string]bool
	Project       string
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

// Load ports storygrapher/cli.py's load(). Loader-reuse decision: this is a
// direct Go port of the Python loader, not a wrapper around
// github.com/ingitdb/ingitdb-go/ingitdb. That library's public surface (as of
// the v0.7.0 module cached on this machine) is oriented around dalgo-backed
// read/write access and does not expose a "walk root-collections.yaml, apply
// a collection's name template, return maps" primitive that matches what
// storygrapher needs; adopting it would mean depending on its dalgo storage
// abstraction for a purely local, read-only, few-hundred-record use case, for
// no behavioural gain over porting ~90 lines of well-understood Python. The
// port keeps a few of ingitdb's own conventions as documented facts, not
// re-implemented guesses: the default records_dir is "$records" (this is
// inGitDB's own convention, visible in every $records directory in this
// repository's examples/templates, not a "legacy" fallback — see Part 2
// issue 8's KEEP instruction).
func Load(project string) (*Graph, error) {
	rootsPath := filepath.Join(project, ".ingitdb", "root-collections.yaml")
	rootsRaw, err := os.ReadFile(rootsPath)
	if err != nil {
		return nil, fmt.Errorf("not a StoryGrapher inGitDB project: %s", project)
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
		Project:            project,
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
		relative := roots[collection]
		base := filepath.Join(project, relative)
		graph.CollectionBaseDirs[collection] = filepath.ToSlash(filepath.Clean(relative))
		definitionPath := filepath.Join(base, ".collection", "definition.yaml")
		var definition Definition
		if raw, err := os.ReadFile(definitionPath); err == nil {
			if err := yaml.Unmarshal(raw, &definition); err != nil {
				return nil, fmt.Errorf("collection definition must be a mapping: %s", definitionPath)
			}
			graph.HasDefinition[collection] = true
		}
		graph.Definitions[collection] = definition

		recordsDir := definition.RecordFile.RecordsDir
		if recordsDir == "" {
			recordsDir = "$records"
		}
		directory := base
		if recordsDir != "." {
			directory = filepath.Join(base, recordsDir)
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

		matches, err := globRecords(directory, pattern)
		if err != nil {
			return nil, err
		}
		records := map[string]Record{}
		for _, path := range matches {
			ext := filepath.Ext(path)
			if ext != ".yaml" && ext != ".md" {
				continue
			}
			fileName := filepath.Base(path)
			if excluded != nil && excluded.MatchString(fileName) {
				continue
			}
			relPath, err := filepath.Rel(directory, path)
			if err != nil {
				return nil, err
			}
			relPosix := filepath.ToSlash(relPath)
			match := keyPattern.FindStringSubmatch(relPosix)
			if match == nil {
				continue
			}
			key := match[keyPattern.SubexpIndex("key")]
			if _, exists := records[key]; exists {
				return nil, fmt.Errorf("duplicate ID: %s/%s", collection, key)
			}
			record, err := readRecord(path)
			if err != nil {
				return nil, err
			}
			record["id"] = key
			records[key] = record
			graph.Order[collection] = append(graph.Order[collection], key)
			relFromProject, err := filepath.Rel(project, path)
			if err != nil {
				return nil, err
			}
			graph.RecordPaths[RecordPath{collection, key}] = filepath.ToSlash(relFromProject)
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
// glob, it never matches dotfiles/dotdirs.
func globRecords(directory, pattern string) ([]string, error) {
	segments := splitSlash(pattern)
	current := []string{directory}
	for i, seg := range segments {
		last := i == len(segments)-1
		var next []string
		for _, dir := range current {
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue // directory absent: no matches from this branch
			}
			for _, entry := range entries {
				name := entry.Name()
				if len(name) > 0 && name[0] == '.' {
					continue
				}
				ok, err := filepath.Match(seg, name)
				if err != nil {
					return nil, err
				}
				if !ok {
					continue
				}
				full := filepath.Join(dir, name)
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
