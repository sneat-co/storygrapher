package storygraph

import (
	"strings"
	"testing"
	"testing/fstest"
)

// Targeted white-box tests for readRecord's branches that neither the
// golden/end-to-end tests nor loader_test.go's TestReadRecordErrorsNameThePath
// happen to exercise: the fs.ReadFile failure itself (as opposed to a parse
// failure on content that WAS read), a markdown file with an opening "---\n"
// but no closing "---" separator, a markdown record with an empty front
// matter header, and a YAML record file whose content parses to nil (e.g. an
// empty file).

func TestReadRecordPropagatesReadFileError(t *testing.T) {
	fsys := fstest.MapFS{} // "missing.yaml" does not exist
	_, err := readRecord(fsys, "missing.yaml")
	if err == nil || !strings.Contains(err.Error(), "missing.yaml") {
		t.Fatalf("expected a read error naming missing.yaml, got %v", err)
	}
}

func TestReadRecordErrorsOnUnterminatedFrontMatter(t *testing.T) {
	fsys := fstest.MapFS{
		"note.md": {Data: []byte("---\nno closing separator at all\n")},
	}
	_, err := readRecord(fsys, "note.md")
	if err == nil || !strings.Contains(err.Error(), "front matter") {
		t.Fatalf("expected a front-matter error, got %v", err)
	}
}

func TestReadRecordErrorsOnUnparseableFrontMatterHeader(t *testing.T) {
	fsys := fstest.MapFS{
		"note.md": {Data: []byte("---\n[not: a, valid: mapping\n---\nbody\n")},
	}
	_, err := readRecord(fsys, "note.md")
	if err == nil || !strings.Contains(err.Error(), "note.md") {
		t.Fatalf("expected a front-matter parse error naming note.md, got %v", err)
	}
}

func TestReadRecordEmptyFrontMatterHeaderDefaultsToEmptyMap(t *testing.T) {
	fsys := fstest.MapFS{
		"note.md": {Data: []byte("---\n---\nbody text\n")},
	}
	rec, err := readRecord(fsys, "note.md")
	if err != nil {
		t.Fatal(err)
	}
	if rec["content"] != "body text" {
		t.Fatalf("expected body text to survive an empty front-matter header, got %+v", rec)
	}
}

func TestReadRecordEmptyYAMLFileDefaultsToEmptyMap(t *testing.T) {
	fsys := fstest.MapFS{
		"empty.yaml": {Data: []byte("")},
	}
	rec, err := readRecord(fsys, "empty.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(rec) != 0 {
		t.Fatalf("expected an empty record for an empty YAML file, got %+v", rec)
	}
}
