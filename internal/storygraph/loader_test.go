package storygraph

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

// Review finding SERIOUS #8: unsupported inGitDB record_file features must
// fail loudly at load time instead of silently matching zero records.

func TestLoadErrorsOnUnsupportedContentField(t *testing.T) {
	fsys := fstest.MapFS{
		".ingitdb/root-collections.yaml":       {Data: []byte("entities: entities\n")},
		"entities/.collection/definition.yaml": {Data: []byte("record_file:\n  content_field: body\n")},
		"entities/$records/alice.yaml":         {Data: []byte("name: Alice\n")},
	}
	_, err := loadFS(fsys, "test")
	if err == nil {
		t.Fatalf("expected an error for a non-default content_field")
	}
	if !strings.Contains(err.Error(), "content_field") {
		t.Fatalf("expected the error to name content_field, got: %v", err)
	}
}

func TestLoadErrorsOnUnsupportedFormat(t *testing.T) {
	fsys := fstest.MapFS{
		".ingitdb/root-collections.yaml":       {Data: []byte("entities: entities\n")},
		"entities/.collection/definition.yaml": {Data: []byte("record_file:\n  format: csv\n")},
	}
	_, err := loadFS(fsys, "test")
	if err == nil {
		t.Fatalf("expected an error for an unsupported record_file.format")
	}
	if !strings.Contains(err.Error(), "format") {
		t.Fatalf("expected the error to name format, got: %v", err)
	}
}

func TestLoadErrorsOnUnsupportedExtension(t *testing.T) {
	fsys := fstest.MapFS{
		".ingitdb/root-collections.yaml":       {Data: []byte("entities: entities\n")},
		"entities/.collection/definition.yaml": {Data: []byte("record_file:\n  name: '{key}.json'\n")},
	}
	_, err := loadFS(fsys, "test")
	if err == nil {
		t.Fatalf("expected an error for a .json name template")
	}
	if !strings.Contains(err.Error(), ".json") {
		t.Fatalf("expected the error to name the extension, got: %v", err)
	}
}

func TestLoadErrorsOnNamespaceImportKey(t *testing.T) {
	fsys := fstest.MapFS{
		".ingitdb/root-collections.yaml": {Data: []byte("artifacts.*: artifacts\n")},
	}
	_, err := loadFS(fsys, "test")
	if err == nil {
		t.Fatalf("expected an error for a namespace-import root-collections.yaml key")
	}
	if !strings.Contains(err.Error(), "namespace import") {
		t.Fatalf("expected the error to mention namespace import, got: %v", err)
	}
}

// Proves the loader's core (loadFS) works against an in-memory fs.FS with no
// real filesystem involved at all — Load(project) itself is a one-line
// os.DirFS(project) wrapper around this.
func TestLoadFSAgainstInMemoryFS(t *testing.T) {
	fsys := fstest.MapFS{
		".ingitdb/root-collections.yaml":       {Data: []byte("entities: entities\n")},
		"entities/.collection/definition.yaml": {Data: []byte("columns:\n  name:\n    type: string\n    required: true\n")},
		"entities/$records/alice.yaml":         {Data: []byte("name: Alice\n")},
	}
	g, err := loadFS(fsys, "in-memory")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Collections["entities"]) != 1 {
		t.Fatalf("expected one entity loaded, got %d", len(g.Collections["entities"]))
	}
	if g.Collections["entities"]["alice"]["name"] != "Alice" {
		t.Fatalf("expected alice's name to be loaded, got %+v", g.Collections["entities"]["alice"])
	}
	if g.CollectionBaseDirs["entities"] != "entities" {
		t.Fatalf("expected CollectionBaseDirs[entities] = entities, got %q", g.CollectionBaseDirs["entities"])
	}
}

func TestLoadErrorsOnInvalidExcludeRegex(t *testing.T) {
	fsys := fstest.MapFS{
		".ingitdb/root-collections.yaml":       {Data: []byte("entities: entities\n")},
		"entities/.collection/definition.yaml": {Data: []byte("record_file:\n  exclude_regex: '[unterminated'\n")},
		"entities/$records/alice.yaml":         {Data: []byte("name: Alice\n")},
	}
	if _, err := loadFS(fsys, "test"); err == nil {
		t.Fatalf("expected an error for an invalid exclude_regex")
	}
}

func TestLoadErrorsOnBadGlobPattern(t *testing.T) {
	// "{key}" -> "*" substitution leaves the rest of the template intact,
	// so an unclosed "[" character class elsewhere in it produces a
	// malformed glob pattern (path.Match's ErrBadPattern) while still
	// passing checkSupportedRecordFile (which only inspects the extension).
	fsys := fstest.MapFS{
		".ingitdb/root-collections.yaml":       {Data: []byte("entities: entities\n")},
		"entities/.collection/definition.yaml": {Data: []byte("record_file:\n  name: '{key}[.yaml'\n")},
		"entities/$records/alice[.yaml":        {Data: []byte("name: Alice\n")},
	}
	if _, err := loadFS(fsys, "test"); err == nil {
		t.Fatalf("expected an error for a malformed glob pattern")
	}
}

// A name template using a glob metacharacter that regexp.QuoteMeta treats
// literally (keyRegexp) but path.Match treats specially (globRecords) can
// match a file by glob without that file also matching the full key
// regexp — e.g. "?" matches any one character in a glob but only a literal
// "?" in the escaped regexp. Proves the resulting mismatch is skipped
// rather than mis-keyed.
func TestLoadSkipsGlobMatchThatIsNotAKeyRegexpMatch(t *testing.T) {
	fsys := fstest.MapFS{
		".ingitdb/root-collections.yaml":       {Data: []byte("entities: entities\n")},
		"entities/.collection/definition.yaml": {Data: []byte("record_file:\n  name: '{key}?.yaml'\n")},
		"entities/$records/alice2.yaml":        {Data: []byte("name: Alice\n")}, // glob-matches "*?.yaml"; regexp needs a literal "?"
	}
	g, err := loadFS(fsys, "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Collections["entities"]) != 0 {
		t.Fatalf("expected the glob-only match to be skipped, got %+v", g.Collections["entities"])
	}
}

// path.Match's "*" has no special leading-dot treatment (unlike a shell
// glob's default), so ".alice.yaml" glob-matches the record template's
// "*.yaml" pattern; without globRecords' own dotfile/dotdir skip (review
// finding minor #8), a stray dotfile such as an editor swap file or
// ".DS_Store" left alongside real records would load as a spurious entity.
func TestLoadIgnoresDotfilesAndDotDirsWhenGlobbing(t *testing.T) {
	fsys := fstest.MapFS{
		".ingitdb/root-collections.yaml":       {Data: []byte("entities: entities\n")},
		"entities/.collection/definition.yaml": {Data: []byte("")},
		"entities/$records/alice.yaml":         {Data: []byte("name: Alice\n")},
		"entities/$records/.alice.yaml":        {Data: []byte("name: Not Loaded\n")},
	}
	g, err := loadFS(fsys, "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Collections["entities"]) != 1 {
		t.Fatalf("expected only the non-dotfile record loaded, got %+v", g.Collections["entities"])
	}
	if _, ok := g.Collections["entities"]["alice"]; !ok {
		t.Fatalf("expected alice to load, got %+v", g.Collections["entities"])
	}
}

// duplicateEntryFS wraps an fstest.MapFS and duplicates the first directory
// entry any ReadDir call for exactly its dupDir returns. A real filesystem
// (or fstest.MapFS on its own) can never produce two directory entries with
// the same name, so the matching loop's "duplicate ID" guard is otherwise
// unreachable — every filename-to-key extraction the loader does is a
// deterministic function of one unique directory-entry name, so two
// distinct entries can never yield the same key (this was proven, not just
// assumed, before deciding the guard was worth keeping rather than
// removed: for a fixed literal prefix/suffix template, "prefix+key+suffix"
// determines the original filename uniquely, so filename->key is
// injective). This fs.FS exists solely to exercise that defensive guard
// against a misbehaving fs.FS implementation without pretending disk I/O
// could ever really produce it.
type duplicateEntryFS struct {
	fstest.MapFS
	dupDir string
}

func (d duplicateEntryFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := d.MapFS.ReadDir(name)
	if err != nil {
		return nil, err
	}
	if name == d.dupDir && len(entries) > 0 {
		entries = append(entries, entries[0])
	}
	return entries, nil
}

func TestLoadErrorsOnDuplicateIDFromAMisbehavingFS(t *testing.T) {
	fsys := duplicateEntryFS{
		MapFS: fstest.MapFS{
			".ingitdb/root-collections.yaml":       {Data: []byte("entities: entities\n")},
			"entities/.collection/definition.yaml": {Data: []byte("")},
			"entities/$records/alice.yaml":         {Data: []byte("name: Alice\n")},
		},
		dupDir: "entities/$records",
	}
	_, err := loadFS(fsys, "test")
	if err == nil || !strings.Contains(err.Error(), "duplicate ID") {
		t.Fatalf("expected a duplicate ID error, got: %v", err)
	}
}

// Minor finding #3: parse errors must name the file path.
func TestReadRecordErrorsNameThePath(t *testing.T) {
	fsys := fstest.MapFS{
		"broken.yaml": {Data: []byte("- not\n- a\n- mapping\n")},
	}
	_, err := readRecord(fsys, "broken.yaml")
	if err == nil || !strings.Contains(err.Error(), "broken.yaml") {
		t.Fatalf("expected the error to name broken.yaml, got: %v", err)
	}

	fsysMD := fstest.MapFS{
		"broken.md": {Data: []byte("no front matter here")},
	}
	_, err = readRecord(fsysMD, "broken.md")
	if err == nil || !strings.Contains(err.Error(), "broken.md") {
		t.Fatalf("expected the error to name broken.md, got: %v", err)
	}
}
