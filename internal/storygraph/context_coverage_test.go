package storygraph

import "testing"

// Targeted white-box tests for context.go branches BoundedContext's own
// higher-level golden/regression tests never happen to exercise: an
// unrecognised collection name, an alias index's empty-term skip, an
// unknown alias/id, an unknown chapter, the revealed-via-scene and
// no-reveal-info paths of atOrBefore, a scene included only via
// entity_ids, and a chapter-scoped fact status suppressing knowledge.

func TestContextRecordsGetUnknownNameReturnsNil(t *testing.T) {
	r := &ContextRecords{}
	if got := r.get("no-such-collection"); got != nil {
		t.Fatalf("expected nil for an unrecognised collection name, got %v", got)
	}
}

func TestResolveIDsSkipsEmptyAliasTerms(t *testing.T) {
	g := &Graph{Collections: map[string]map[string]Record{
		"entities": {"alice": {"id": "alice", "aliases": []any{""}}},
	}}
	selected, err := resolveIDs(g, []string{"alice"})
	if err != nil {
		t.Fatal(err)
	}
	if len(selected) != 1 || selected[0] != "alice" {
		t.Fatalf("expected [alice], got %v", selected)
	}
}

func TestResolveIDsUnknownIDReturnsCandidates(t *testing.T) {
	g := &Graph{Collections: map[string]map[string]Record{
		"entities": {"alice": {"id": "alice", "name": "Alice"}},
	}}
	_, err := resolveIDs(g, []string{"totally-unknown"})
	nf, ok := err.(*NotFoundError)
	if !ok {
		t.Fatalf("expected *NotFoundError, got %T (%v)", err, err)
	}
	if nf.Kind != "entity" || nf.Query != "totally-unknown" {
		t.Fatalf("unexpected NotFoundError: %+v", nf)
	}
}

func TestChapterNumberUnknownChapterReturnsNegativeOne(t *testing.T) {
	g := &Graph{Collections: map[string]map[string]Record{"chapters": {}}}
	if got := chapterNumber(g, "no-such-chapter"); got != -1 {
		t.Fatalf("expected -1 for an unknown chapter, got %d", got)
	}
}

func TestAtOrBeforeViaRevealedInScene(t *testing.T) {
	chapterID := "ch2"
	g := &Graph{Collections: map[string]map[string]Record{
		"chapters": {"ch1": {"number": 1}, "ch2": {"number": 2}},
		"scenes":   {"s1": {"chapter_id": "ch1"}},
	}}
	record := Record{"revealed_in_scene_id": "s1"}
	if !atOrBefore(g, record, &chapterID) {
		t.Fatalf("expected a record revealed via a chapter-1 scene to be at-or-before chapter 2")
	}
}

func TestAtOrBeforeNoRevealInfoReturnsFalse(t *testing.T) {
	chapterID := "ch1"
	g := &Graph{Collections: map[string]map[string]Record{"chapters": {"ch1": {"number": 1}}}}
	if atOrBefore(g, Record{}, &chapterID) {
		t.Fatalf("expected false for a record with no chapter/scene reveal info at all")
	}
}

func TestBoundedContextIncludesSceneViaEntityIDsOnly(t *testing.T) {
	g := &Graph{Collections: map[string]map[string]Record{
		"entities": {"alice": {"id": "alice"}},
		"scenes": {"s1": {
			"id": "s1", "pov_id": "someone-else", "chapter_id": "unrelated-chapter",
			"entity_ids": []any{"alice"},
		}},
	}}
	resp, err := BoundedContext(g, []string{"alice"}, nil, nil, 1000, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range resp.Records.Scenes {
		if recordString(s, "id") == "s1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected scene s1 to be included via entity_ids, got %+v", resp.Records.Scenes)
	}
}

func TestBoundedContextSuppressesKnowledgeForRejectedFactAtChapter(t *testing.T) {
	chapterID := "ch1"
	g := &Graph{Collections: map[string]map[string]Record{
		"entities": {"alice": {"id": "alice"}},
		"chapters": {"ch1": {"id": "ch1", "number": 1}},
		"facts":    {"f1": {"id": "f1", "status": "rejected", "subject_id": "alice"}},
		"knowledge": {"k1": {
			"id": "k1", "knower_id": "alice", "fact_id": "f1",
			"revealed_in_chapter_id": "ch1",
		}},
	}}
	resp, err := BoundedContext(g, []string{"alice"}, &chapterID, nil, 1000, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range resp.Records.Knowledge {
		if recordString(k, "id") == "k1" {
			t.Fatalf("expected knowledge of a rejected fact to be suppressed at a chapter, got %+v", resp.Records.Knowledge)
		}
	}
}

// The char-budget eviction block's one real, error-checked charLen call
// (context.go's "prove records encodes cleanly exactly once, up front")
// is reachable through a Record holding a genuinely unencodable value — a
// channel, which the YAML loader never produces, but Record's type
// (map[string]any) does not itself forbid.
func TestBoundedContextCharBudgetPropagatesEncodeError(t *testing.T) {
	g := &Graph{Collections: map[string]map[string]Record{
		"entities": {"alice": {"id": "alice", "bad": make(chan int)}},
	}}
	budget := 100
	_, err := BoundedContext(g, []string{"alice"}, nil, nil, 1000, &budget)
	if err == nil {
		t.Fatalf("expected an error encoding a channel-valued record field")
	}
}

// Context() (the legacy pre-char-budget response shape) propagates
// BoundedContext's error unchanged.
func TestContextPropagatesResolveIDsError(t *testing.T) {
	g := &Graph{Collections: map[string]map[string]Record{"entities": {}}}
	if _, err := Context(g, []string{"unknown"}); err == nil {
		t.Fatalf("expected Context to propagate resolveIDs' NotFoundError")
	}
}
