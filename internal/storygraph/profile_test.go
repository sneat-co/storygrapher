package storygraph

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
)

// Targeted white-box tests for profile.go's dependency-injected pure core,
// templateDefinitionsFS, and profileDriftDiagnostics' "collection has no
// matching embedded template" branch — neither is exercised by
// TestProfileDriftDiagnostics (part2_test.go), which only ever drops columns
// from a collection (plotlines) that DOES have a matching template; every
// collection examples/ashes declares has one (see templates/story/).

func TestTemplateDefinitionsFSErrorsWhenTemplatesStoryDirIsMissing(t *testing.T) {
	fsys := fstest.MapFS{} // no templates/story directory at all
	_, err := templateDefinitionsFS(fsys)
	if err == nil {
		t.Fatalf("expected an error when templates/story is missing")
	}
}

func TestTemplateDefinitionsFSSkipsNonDirectoryEntries(t *testing.T) {
	fsys := fstest.MapFS{
		"templates/story/README.md": {Data: []byte("not a collection directory")},
		"templates/story/entities/.collection/definition.yaml": {
			Data: []byte("columns:\n  name:\n    type: string\n"),
		},
	}
	defs, err := templateDefinitionsFS(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := defs["README.md"]; ok {
		t.Fatalf("expected the non-directory entry README.md to be skipped, got %+v", defs)
	}
	if _, ok := defs["entities"]; !ok {
		t.Fatalf("expected the entities template directory to be loaded, got %+v", defs)
	}
}

func TestTemplateDefinitionsFSTolerantOfATemplateWithNoSchema(t *testing.T) {
	// A template collection directory with no .collection/definition.yaml at
	// all is tolerated (fs.ReadFile fails, the loop just continues) rather
	// than being an error.
	fsys := fstest.MapFS{
		"templates/story/scenes/some-file.txt": {Data: []byte("placeholder")},
	}
	defs, err := templateDefinitionsFS(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := defs["scenes"]; ok {
		t.Fatalf("expected scenes (no definition.yaml) to be absent, got %+v", defs)
	}
}

func TestTemplateDefinitionsFSErrorsOnUnparseableDefinition(t *testing.T) {
	fsys := fstest.MapFS{
		"templates/story/entities/.collection/definition.yaml": {
			Data: []byte("columns: [not, a, mapping"), // malformed YAML
		},
	}
	_, err := templateDefinitionsFS(fsys)
	if err == nil {
		t.Fatalf("expected an error for an unparseable template definition.yaml")
	}
}

// profileDriftDiagnostics must silently skip a project collection that has
// no counterpart at all in the embedded templates (as opposed to one that
// does, but with some columns dropped, which TestProfileDriftDiagnostics
// already covers).
func TestProfileDriftDiagnosticsSkipsCollectionWithNoMatchingTemplate(t *testing.T) {
	g := &Graph{
		Definitions: map[string]Definition{
			"a-custom-collection-not-in-any-template": {
				Columns: map[string]Column{"whatever": {Type: "string"}},
			},
		},
		// HasDefinition: true distinguishes this from round-2 review
		// finding #5's "no definition.yaml at all" case (see
		// TestProfileDriftDiagnosticsSkipsCollectionWithNoDefinitionAtAll
		// in part2_test.go) — this collection does have its own
		// definition, it just has no same-named template to compare it
		// against.
		HasDefinition: map[string]bool{"a-custom-collection-not-in-any-template": true},
	}
	issues, err := profileDriftDiagnostics(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("expected no drift diagnostics for a collection absent from every template, got %+v", issues)
	}
}

// profileDriftDiagnostics' error-propagation branch is unreachable against
// the real, compiled-in template embed, so it is exercised through the
// templateDefinitionsFunc indirection instead.
func TestProfileDriftDiagnosticsPropagatesTemplateDefinitionsError(t *testing.T) {
	original := templateDefinitionsFunc
	templateDefinitionsFunc = func() (map[string]Definition, error) {
		return nil, errors.New("boom")
	}
	defer func() { templateDefinitionsFunc = original }()

	_, err := profileDriftDiagnostics(&Graph{})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("expected the templateDefinitionsFunc error to propagate, got %v", err)
	}
}

func TestSortedKeysIsAlphabetical(t *testing.T) {
	m := map[string]int{"c": 3, "a": 1, "b": 2}
	got := sortedKeys(m)
	want := []string{"a", "b", "c"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
}
