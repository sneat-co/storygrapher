package storygraph

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
)

// Targeted white-box tests for validate.go branches the story_test.go/
// part2_test.go end-to-end suites never happen to exercise.

func TestIsEmptyValueEmptyList(t *testing.T) {
	if !isEmptyValue([]any{}) {
		t.Fatalf("expected an empty []any to be empty")
	}
	if isEmptyValue([]any{"x"}) {
		t.Fatalf("expected a non-empty []any to not be empty")
	}
}

func TestWorldAfterFalseWhenEitherSideHasNoWorldAt(t *testing.T) {
	if worldAfter(Record{"world_at": ""}, Record{"world_at": "2018-01-01"}) {
		t.Fatalf("expected false when the event has no world_at")
	}
	if worldAfter(Record{"world_at": "2018-01-01"}, Record{"world_at": ""}) {
		t.Fatalf("expected false when the earlier record has no world_at")
	}
}

func TestValidateFlagsInvalidChapterNumber(t *testing.T) {
	g := loadSample(t)
	setRecord(g, "chapters", "broken", Record{"number": 0})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["invalid_chapter_number"] {
		t.Fatalf("expected invalid_chapter_number, got %v", codes(issues))
	}
}

func TestValidateFlagsInvalidEventStatus(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "bad-status", map[string]any{"chapter_id": "chapter-07", "order": 1, "status": "not-a-real-status"})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["invalid_event_status"] {
		t.Fatalf("expected invalid_event_status, got %v", codes(issues))
	}
}

func TestValidateFlagsMissingPhysicalFlag(t *testing.T) {
	g := loadSample(t)
	setRecord(g, "events", "no-physical-flag", Record{
		"id": "no-physical-flag", "title": "t", "status": "canonical", "source": "author",
		"chapter_id": "chapter-07", "order": 1, "physical": "not-a-bool",
	})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["missing_physical_flag"] {
		t.Fatalf("expected missing_physical_flag, got %v", codes(issues))
	}
}

func TestValidateFlagsInvalidWorldDate(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "bad-date", map[string]any{"chapter_id": "chapter-07", "order": 1, "world_at": "not-a-date"})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["invalid_world_date"] {
		t.Fatalf("expected invalid_world_date, got %v", codes(issues))
	}
}

// The facts-only variant of invalid_temporal_range is already covered
// (TestUndatedAndSameDayBoundsDoNotInferWorldOrder); relationships has its
// own, separate check with the exact same shape.
func TestValidateFlagsInvalidTemporalRangeForRelationships(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "rel-start", map[string]any{"chapter_id": "chapter-15", "order": 2, "world_at": "2018-04-02", "action": "changes"})
	addEvent(g, "rel-end", map[string]any{"chapter_id": "chapter-07", "order": 1, "world_at": "2018-04-01", "action": "changes"})
	setRecord(g, "relationships", "backwards", Record{
		"subject_id": "alice", "object_id": "bob", "kind": "knows",
		"from_event_id": "rel-start", "until_event_id": "rel-end",
	})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["invalid_temporal_range"] {
		t.Fatalf("expected invalid_temporal_range for a relationship, got %v", codes(issues))
	}
}

// hasCandidateEntries' three branches: a malformed glob pattern propagates
// an error, a matched-but-wrong-extension file is skipped, and the
// collection's own top-level README.md is skipped even though it
// glob-matches a single-segment "{key}.md" pattern.

func TestHasCandidateEntriesPropagatesGlobError(t *testing.T) {
	g := &Graph{
		FS: fstest.MapFS{"broken/whatever.yaml": {Data: []byte("")}},
		Definitions: map[string]Definition{
			"broken": {RecordFile: RecordFile{Name: "{key}[.yaml"}},
		},
		CollectionDirs: map[string]string{"broken": "broken"},
	}
	_, err := hasCandidateEntries(g, "broken")
	if err == nil {
		t.Fatalf("expected an error for a malformed glob pattern")
	}
}

func TestHasCandidateEntriesSkipsNonRecordExtension(t *testing.T) {
	g := &Graph{
		FS: fstest.MapFS{"images/cover.png": {Data: []byte("")}},
		Definitions: map[string]Definition{
			"images": {RecordFile: RecordFile{Name: "{key}.png"}},
		},
		CollectionDirs: map[string]string{"images": "images"},
	}
	has, err := hasCandidateEntries(g, "images")
	if err != nil {
		t.Fatal(err)
	}
	if has {
		t.Fatalf("expected a .png match to be skipped as a non-record extension")
	}
}

func TestHasCandidateEntriesSkipsOwnReadme(t *testing.T) {
	g := &Graph{
		FS: fstest.MapFS{"notes/README.md": {Data: []byte("")}},
		Definitions: map[string]Definition{
			"notes": {RecordFile: RecordFile{Name: "{key}.md"}},
		},
		CollectionDirs: map[string]string{"notes": "notes"},
	}
	has, err := hasCandidateEntries(g, "notes")
	if err != nil {
		t.Fatal(err)
	}
	if has {
		t.Fatalf("expected the collection's own README.md to be skipped")
	}
}

// hasLayoutMismatchCandidates' item-folder fallback (round-2 review major
// #1): a sibling subdirectory that is neither the records dir itself nor an
// item folder (no record.yaml/README.md inside it) must not stop the scan
// early — the loop keeps looking at the rest of scanDir's entries.
func TestHasLayoutMismatchCandidatesSkipsNonItemSubdirectory(t *testing.T) {
	fsys := fstest.MapFS{
		"story/other/notes.txt": {Data: []byte("")}, // a subdir, but not an item folder
	}
	if hasLayoutMismatchCandidates(fsys, "story", "story/$records") {
		t.Fatalf("expected a non-item-folder subdirectory to be skipped, not treated as a candidate")
	}
}

// erroringReadDirFS wraps an fstest.MapFS and fails ReadDir for exactly one
// path. A real fs.FS can't produce a directory entry (from its parent's own
// ReadDir) that then errors on its own ReadDir, so — like duplicateEntryFS
// in loader_test.go — this exists solely to exercise hasAnyFile's own
// ReadDir-error branch against a misbehaving fs.FS, not a scenario disk I/O
// could really produce.
type erroringReadDirFS struct {
	fstest.MapFS
	errDir string
}

func (e erroringReadDirFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == e.errDir {
		return nil, errors.New("simulated read error")
	}
	return e.MapFS.ReadDir(name)
}

func TestHasAnyFileReturnsFalseOnReadDirError(t *testing.T) {
	fsys := erroringReadDirFS{
		MapFS:  fstest.MapFS{"story/item/record.yaml": {Data: []byte("")}},
		errDir: "story/item",
	}
	if hasAnyFile(fsys, "story/item", "record.yaml", "README.md") {
		t.Fatalf("expected a ReadDir error to be treated as no match, not a crash or a false positive")
	}
}

// Validate propagates hasCandidateEntries' error (as opposed to
// hasCandidateEntries' own error being merely reachable in isolation).
func TestValidatePropagatesHasCandidateEntriesError(t *testing.T) {
	g := loadSample(t)
	// A directory that actually exists in FS (so globRecords' ReadDir
	// succeeds and reaches path.Match) for a collection with no loaded
	// records (so empty_collection's own check runs) and a malformed name
	// template, forcing hasCandidateEntries to error from inside Validate.
	g.FS = fstest.MapFS{"artifacts/whatever.yaml": {Data: []byte("")}}
	setRecord(g, "artifacts", "placeholder", Record{})
	delete(g.Collections["artifacts"], "placeholder")
	g.Order["artifacts"] = nil
	g.Definitions["artifacts"] = Definition{RecordFile: RecordFile{Name: "{key}[.yaml"}}
	g.CollectionDirs["artifacts"] = "artifacts"
	_, err := Validate(g)
	if err == nil {
		t.Fatalf("expected Validate to propagate hasCandidateEntries' glob error")
	}
}

// Validate propagates profileDriftDiagnostics' error via the same
// templateDefinitionsFunc indirection profile_test.go uses directly.
func TestValidatePropagatesProfileDriftDiagnosticsError(t *testing.T) {
	g := loadSample(t)
	original := templateDefinitionsFunc
	templateDefinitionsFunc = func() (map[string]Definition, error) {
		return nil, errors.New("boom")
	}
	defer func() { templateDefinitionsFunc = original }()

	_, err := Validate(g)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("expected Validate to propagate the templateDefinitionsFunc error, got %v", err)
	}
}

// The persisted-resolution matching loop's four independent mismatch
// checks (proposed_event_id, conflicts_with_id, status, rationale) each
// have their own "continue" — TestPersistedResolutionPreservesEvidence only
// ever exercises the all-match path. A near-miss saved diagnostic for each
// check, evaluated ahead of a final fully-matching one, proves each
// mismatch is actually checked (not just present) before the real match is
// found and applied — including the world_time_reversal-only "suppressed"
// flag the all-match story_test.go case never sets (its diagnostic isn't
// world_time_reversal).
func TestValidatePersistedResolutionMismatchesAreEachChecked(t *testing.T) {
	// A fully synthetic, minimal graph (no schema Definitions at all, so
	// validateSchema/empty_collection/profileDriftDiagnostics all no-op)
	// isolates exactly one issue — a world_time_reversal between two events
	// for the same actor, sorted into narrative (chapter-number) order —
	// so the persisted-resolution loop's behaviour can be asserted without
	// noise from unrelated diagnostics.
	g := &Graph{
		Collections: map[string]map[string]Record{
			"entities": {"alice": {"id": "alice"}},
			"chapters": {
				"ch-a": {"id": "ch-a", "number": 1},
				"ch-b": {"id": "ch-b", "number": 2},
			},
			"events": {
				"e-first": {
					"id": "e-first", "actor_id": "alice", "chapter_id": "ch-a", "order": 1,
					"world_at": "2020-06-01", "status": "canonical", "physical": false, "action": "walks",
				},
				"e-second": {
					"id": "e-second", "actor_id": "alice", "chapter_id": "ch-b", "order": 1,
					"world_at": "2020-01-01", "status": "canonical", "physical": false, "action": "walks",
				},
			},
		},
		Order: map[string][]string{
			"entities": {"alice"},
			"chapters": {"ch-a", "ch-b"},
			"events":   {"e-first", "e-second"},
		},
	}
	// "e-first" (chapter 1) narratively precedes "e-second" (chapter 2), but
	// e-second's world_at is earlier — a reversal, proposing e-second and
	// conflicting with e-first.
	setRecord(g, "diagnostics", "wrong-proposed-event", Record{
		"code": "world_time_reversal", "proposed_event_id": "some-other-event",
		"conflicts_with_id": "e-first", "status": "resolved", "rationale": "n/a",
	})
	setRecord(g, "diagnostics", "wrong-conflict", Record{
		"code": "world_time_reversal", "proposed_event_id": "e-second",
		"conflicts_with_id": "some-other-event", "status": "resolved", "rationale": "n/a",
	})
	setRecord(g, "diagnostics", "not-resolved", Record{
		"code": "world_time_reversal", "proposed_event_id": "e-second",
		"conflicts_with_id": "e-first", "status": "open", "rationale": "n/a",
	})
	setRecord(g, "diagnostics", "no-rationale", Record{
		"code": "world_time_reversal", "proposed_event_id": "e-second",
		"conflicts_with_id": "e-first", "status": "resolved", "rationale": "",
	})
	setRecord(g, "diagnostics", "the-real-match", Record{
		"code": "world_time_reversal", "proposed_event_id": "e-second",
		"conflicts_with_id": "e-first", "status": "resolved", "rationale": "Intentional flashback.",
	})

	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	var issue *Diagnostic
	for _, i := range issues {
		if i.Code == "world_time_reversal" {
			issue = i
		}
	}
	if issue == nil {
		t.Fatalf("expected a world_time_reversal issue, got %+v", codes(issues))
	}
	if issue.getString("proposed_event") != "e-second" || issue.getString("conflicts_with") != "e-first" {
		t.Fatalf("expected proposed_event=e-second conflicts_with=e-first, got %q/%q",
			issue.getString("proposed_event"), issue.getString("conflicts_with"))
	}
	if issue.getString("resolution") != "Intentional flashback." {
		t.Fatalf("expected the real match's rationale to win despite the near-misses, got %q", issue.getString("resolution"))
	}
	if issue.getString("diagnostic_id") != "the-real-match" {
		t.Fatalf("expected diagnostic_id the-real-match, got %q", issue.getString("diagnostic_id"))
	}
	if suppressed, _ := issue.get("suppressed"); suppressed != true {
		t.Fatalf("expected a resolved world_time_reversal to be marked suppressed")
	}
}

func TestHasLayoutMismatchCandidates_ReadDirError(t *testing.T) {
	fsys := fstest.MapFS{}
	if hasLayoutMismatchCandidates(fsys, "nonexistent", "records") {
		t.Errorf("expected false for nonexistent directory")
	}
}

func TestGlobRecords_NonexistentDirectory(t *testing.T) {
	fsys := fstest.MapFS{}
	matches, err := globRecords(fsys, "nonexistent", "*.yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected 0 matches, got %v", matches)
	}
}
