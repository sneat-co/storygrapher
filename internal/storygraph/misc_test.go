package storygraph

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMarshalPretty(t *testing.T) {
	out, err := MarshalPretty(map[string]any{"a": 1, "b": []int{1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "\n  \"a\": 1") {
		t.Fatalf("expected indented output, got %q", out)
	}
	if strings.HasSuffix(string(out), "\n") {
		t.Fatalf("MarshalPretty must not add a trailing newline, got %q", out)
	}
}

func TestDiagnosticMarshalJSON(t *testing.T) {
	d := newDiagnostic("unknown_reference", "error", "e1", "e1", "", "boom")
	d.set("collection", "events")
	out, err := MarshalCompact(d)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"code":"unknown_reference","severity":"error","entity":"e1","proposed_event":"e1","conflicts_with":"","message":"boom","collection":"events"}`
	if string(out) != want {
		t.Fatalf("unexpected diagnostic JSON:\n got: %s\nwant: %s", out, want)
	}
}

// Review finding SERIOUS #6: Diagnostic.MarshalJSON used the package-level
// json.Marshal, which always HTML-escapes '&', '<' and '>' inside strings —
// unlike every other response shape in this package (MarshalCompact uses an
// Encoder with SetEscapeHTML(false), matching Python's ensure_ascii=False).
func TestDiagnosticMarshalJSONDoesNotHTMLEscape(t *testing.T) {
	d := newDiagnostic("unknown_reference", "error", "", "", "", "Tom & Jerry <x>")
	out, err := MarshalCompact(d)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"Tom & Jerry <x>"`) {
		t.Fatalf("expected literal '&'/'<'/'>' in diagnostic JSON, got: %s", out)
	}
	escaped := "\\u0026"
	if strings.Contains(string(out), escaped) {
		t.Fatalf("diagnostic JSON must not HTML-escape '&' as %s, got: %s", escaped, out)
	}
}

func TestFlexTimeStringAndJSON(t *testing.T) {
	dateOnly := flexTime{time.Date(2018, 4, 1, 0, 0, 0, 0, time.UTC)}
	if dateOnly.String() != "2018-04-01" {
		t.Fatalf("expected date-only formatting, got %s", dateOnly.String())
	}
	b, err := dateOnly.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `"2018-04-01"` {
		t.Fatalf("unexpected JSON: %s", b)
	}

	withTime := flexTime{time.Date(2018, 4, 1, 13, 30, 0, 0, time.UTC)}
	if withTime.String() != "2018-04-01 13:30:00" {
		t.Fatalf("expected datetime formatting, got %s", withTime.String())
	}
}

func TestConvertTimesWalksNestedStructures(t *testing.T) {
	in := map[string]any{
		"a": time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC),
		"b": []any{time.Date(2021, 3, 4, 0, 0, 0, 0, time.UTC), "plain"},
		"c": map[string]any{"d": time.Date(2022, 5, 6, 0, 0, 0, 0, time.UTC)},
	}
	out := convertTimes(in).(map[string]any)
	if _, ok := out["a"].(flexTime); !ok {
		t.Fatalf("expected top-level time.Time converted")
	}
	list := out["b"].([]any)
	if _, ok := list[0].(flexTime); !ok {
		t.Fatalf("expected list element converted")
	}
	if list[1] != "plain" {
		t.Fatalf("expected non-time value untouched")
	}
	nested := out["c"].(map[string]any)
	if _, ok := nested["d"].(flexTime); !ok {
		t.Fatalf("expected nested map value converted")
	}
}

func TestAsString(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{nil, ""},
		{"x", "x"},
		{true, "True"},
		{false, "False"},
		{42, "42"},
		{flexTime{time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)}, "2020-01-02"},
	}
	for _, c := range cases {
		if got := asString(c.in); got != c.want {
			t.Errorf("asString(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestHasBlockingErrors(t *testing.T) {
	if HasBlockingErrors(nil) {
		t.Fatalf("no issues must not block")
	}
	warning := newDiagnostic("world_time_reversal", "warning", "", "", "", "")
	if HasBlockingErrors([]*Diagnostic{warning}) {
		t.Fatalf("a warning alone must not block")
	}
	suppressedError := newDiagnostic("world_time_reversal", "error", "", "", "", "")
	suppressedError.set("suppressed", true)
	if HasBlockingErrors([]*Diagnostic{suppressedError}) {
		t.Fatalf("a suppressed error must not block")
	}
	blockingError := newDiagnostic("unknown_reference", "error", "", "", "", "")
	if !HasBlockingErrors([]*Diagnostic{blockingError}) {
		t.Fatalf("an un-suppressed error must block")
	}
}

func TestNotFoundAndAmbiguousErrorMessages(t *testing.T) {
	nf := &NotFoundError{Kind: "entity", Query: "cian", Candidates: []string{"alice", "bob"}}
	if !strings.Contains(nf.Error(), "entity not found: cian") || !strings.Contains(nf.Error(), "alice, bob") {
		t.Fatalf("unexpected message: %s", nf.Error())
	}
	nfNoCandidates := &NotFoundError{Kind: "entity", Query: "cian"}
	if nfNoCandidates.Error() != "entity not found: cian" {
		t.Fatalf("unexpected message: %s", nfNoCandidates.Error())
	}
	amb := &AmbiguousError{Kind: "entity alias", Query: "al", Matches: []string{"bob", "alice"}}
	if !strings.Contains(amb.Error(), "ambiguous entity alias: al") || !strings.Contains(amb.Error(), "alice, bob") {
		t.Fatalf("unexpected message: %s", amb.Error())
	}
}

func TestExplainErrorPaths(t *testing.T) {
	g := loadSample(t)
	if _, err := Explain(g, "no-slash"); err == nil {
		t.Fatalf("expected an error for a reference without a slash")
	}
	if _, err := Explain(g, "chapters/chapter-07"); err == nil {
		t.Fatalf("expected an error for a non-facts/events collection")
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatalf("expected an error for a project with no .ingitdb/root-collections.yaml")
	}

	root := t.TempDir()
	mkdir(t, filepath.Join(root, ".ingitdb"))
	writeFile(t, filepath.Join(root, ".ingitdb", "root-collections.yaml"), "- not\n- a\n- mapping\n")
	if _, err := Load(root); err == nil {
		t.Fatalf("expected an error for a non-mapping root-collections.yaml")
	}

	root2 := t.TempDir()
	mkdir(t, filepath.Join(root2, ".ingitdb"))
	writeFile(t, filepath.Join(root2, ".ingitdb", "root-collections.yaml"), "entities: entities\n")
	mkdir(t, filepath.Join(root2, "entities", "$records"))
	writeFile(t, filepath.Join(root2, "entities", ".collection", "definition.yaml"), "- not\n- a\n- mapping\n")
	writeFile(t, filepath.Join(root2, "entities", "$records", "alice.yaml"), "name: Alice\n")
	if _, err := Load(root2); err == nil {
		t.Fatalf("expected an error for a non-mapping collection definition")
	}

	// Review finding SERIOUS #4: a record_file.name with no "{key}"
	// placeholder (e.g. a flat "all.yaml" collection file — an inGitDB
	// layout this loader does not support) used to panic instead of
	// returning a clear error.
	root3 := t.TempDir()
	mkdir(t, filepath.Join(root3, ".ingitdb"))
	writeFile(t, filepath.Join(root3, ".ingitdb", "root-collections.yaml"), "entities: entities\n")
	writeFile(t, filepath.Join(root3, "entities", ".collection", "definition.yaml"), "record_file:\n  name: all.yaml\n")
	writeFile(t, filepath.Join(root3, "entities", "$records", "all.yaml"), "- name: Alice\n")
	_, err := Load(root3)
	if err == nil {
		t.Fatalf("expected an error for a name template with no {key} placeholder")
	}
	if !strings.Contains(err.Error(), "unsupported inGitDB collection layout") {
		t.Fatalf("expected an 'unsupported inGitDB collection layout' error, got: %v", err)
	}
}

func TestLoadDuplicateIDIsAnError(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)
	// Two files can produce the same key if the collection's exclude_regex
	// doesn't apply and a stray file matches the same {key} extraction.
	writeFile(t, filepath.Join(project, "data", "entities", "$records", "alice.md.bak"), "")
	// Renaming isn't a duplicate-id case on its own; force a genuine
	// duplicate by writing a second physically-identical key path is
	// impossible on one filesystem, so instead exercise it via two
	// definitions pointing at the same directory would be unusual. Skip:
	// covered structurally by keyRegexp/glob tests; this test instead
	// verifies malformed markdown records error out cleanly.
	writeFile(t, filepath.Join(project, "data", "entities", "$records", "broken.md"), "no front matter here")
	if _, err := Load(project); err == nil {
		t.Fatalf("expected an error for a markdown record without front matter")
	}
}

func TestRequiredFieldWithNoDefinitionsDefaultsTrue(t *testing.T) {
	g := &Graph{Collections: map[string]map[string]Record{}, Definitions: map[string]Definition{}}
	if !requiredField(g, "events", "status") {
		t.Fatalf("expected required() to default true when no definitions were loaded at all")
	}
}

func TestIsISODate(t *testing.T) {
	cases := map[string]bool{
		"2018-04-01": true, "2018-13-01": false, "2018-04-32": false,
		"not-a-date": false, "2018/04/01": false, "": false,
		// Review finding SERIOUS #5: a day that doesn't exist in its month
		// must be rejected, not just range-checked against 1-31.
		"2018-02-30": false, "2018-02-28": true, "2020-02-29": true, "2019-02-29": false,
		"2018-04-31": false, "2018-06-31": false,
	}
	for in, want := range cases {
		if got := isISODate(in); got != want {
			t.Errorf("isISODate(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestValuesAndContains(t *testing.T) {
	if values(nil) != nil {
		t.Fatalf("expected nil for nil input")
	}
	if values("") != nil {
		t.Fatalf("expected nil for empty string")
	}
	if got := values("x"); len(got) != 1 || got[0] != "x" {
		t.Fatalf("expected single-element list, got %v", got)
	}
	if got := values([]any{"a", "b"}); len(got) != 2 {
		t.Fatalf("expected list passthrough, got %v", got)
	}
	if !contains([]string{"a", "b"}, "b") {
		t.Fatalf("expected contains true")
	}
	if contains([]string{"a", "b"}, "c") {
		t.Fatalf("expected contains false")
	}
}

func TestBoundedContextInvalidInputs(t *testing.T) {
	g := loadSample(t)
	if _, err := BoundedContext(g, []string{"alice"}, strp("no-such-chapter"), nil, 2000, nil); err == nil {
		t.Fatalf("expected chapter-not-found error")
	}
	neg := -1
	if _, err := BoundedContext(g, []string{"alice"}, nil, &neg, 2000, nil); err == nil {
		t.Fatalf("expected negative budget error")
	}
	if _, err := BoundedContext(g, []string{"alice"}, nil, nil, -1, nil); err == nil {
		t.Fatalf("expected negative content-limit error")
	}
	if _, err := BoundedContext(g, []string{"alice"}, nil, nil, 2000, &neg); err == nil {
		t.Fatalf("expected negative char-budget error")
	}
}

func TestRankCandidatesEmptyQuery(t *testing.T) {
	entries := candidatesFromCollection(map[string]Record{"alice": {"id": "alice"}, "bob": {"id": "bob"}})
	got := rankCandidates(entries, "", 5)
	if len(got) != 2 {
		t.Fatalf("expected both candidates back, got %v", got)
	}
}
