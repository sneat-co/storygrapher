package storygraph

import (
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
