package storygraph

import "testing"

// Targeted white-box tests for refs.go branches the end-to-end refs tests in
// part2_test.go never happen to exercise.

// A typed "collection/id" query that resolves to no owner narrows the
// candidate search to just that one collection, rather than the whole
// project.
func TestRefsTypedQueryNotFoundNarrowsCandidatesToThatCollection(t *testing.T) {
	g := &Graph{
		Definitions: map[string]Definition{
			"entities": {},
			"events":   {},
		},
		Collections: map[string]map[string]Record{
			"entities": {"alice": {"id": "alice"}},
			"events":   {"bob-arrives": {"id": "bob-arrives"}},
		},
	}
	_, err := Refs(g, "entities/nope")
	nf, ok := err.(*NotFoundError)
	if !ok {
		t.Fatalf("expected *NotFoundError, got %T (%v)", err, err)
	}
	if len(nf.Candidates) != 1 || !containsCandidateID(nf.Candidates, "alice") {
		t.Fatalf("expected candidates narrowed to just the typed collection (alice), got %v", nf.Candidates)
	}
}

// Two references sharing the same Collection and RecordID but a different
// Field: the sort comparator's Field tie-break decides their order.
func TestRefsSortOrdersByFieldWhenCollectionAndRecordIDMatch(t *testing.T) {
	g := &Graph{
		Definitions: map[string]Definition{
			"entities": {Columns: map[string]Column{
				"ally_id":  {Type: "string", ForeignKey: "entities"},
				"rival_id": {Type: "string", ForeignKey: "entities"},
			}},
		},
		Collections: map[string]map[string]Record{
			"entities": {
				"hero": {"id": "hero"},
				"duo":  {"id": "duo", "ally_id": "hero", "rival_id": "hero"},
			},
		},
		Order: map[string][]string{"entities": {"hero", "duo"}},
	}
	result, err := Refs(g, "hero")
	if err != nil {
		t.Fatal(err)
	}
	var fields []string
	for _, ref := range result.References {
		if ref.RecordID == "duo" {
			fields = append(fields, ref.Field)
		}
	}
	if len(fields) != 2 || fields[0] != "ally_id" || fields[1] != "rival_id" {
		t.Fatalf("expected [ally_id rival_id] in field order, got %v", fields)
	}
}

// Two references sharing Collection, RecordID and Field ("content") but a
// different TargetCollection: the sort comparator's final TargetCollection
// tie-break decides their order. This happens when one record's content
// mentions two different collections' owners of the same shared ID.
func TestRefsSortOrdersByTargetCollectionWhenFieldMatches(t *testing.T) {
	g := &Graph{
		Definitions: map[string]Definition{
			"entities": {},
			"events":   {},
			"notes":    {},
		},
		Collections: map[string]map[string]Record{
			"entities": {"hero": {"id": "hero"}},
			"events":   {"hero": {"id": "hero"}},
			"notes": {"n1": {
				"id":      "n1",
				"content": "See entities/hero and events/hero.",
			}},
		},
		CollectionBaseDirs: map[string]string{
			"entities": "entities",
			"events":   "events",
			"notes":    "notes",
		},
		Order: map[string][]string{
			"entities": {"hero"},
			"events":   {"hero"},
			"notes":    {"n1"},
		},
	}
	result, err := Refs(g, "hero")
	if err != nil {
		t.Fatal(err)
	}
	var targets []string
	for _, ref := range result.References {
		if ref.Collection == "notes" && ref.RecordID == "n1" && ref.Field == "content" {
			targets = append(targets, ref.TargetCollection)
		}
	}
	if len(targets) != 2 || targets[0] != "entities" || targets[1] != "events" {
		t.Fatalf("expected [entities events] in target-collection order, got %v", targets)
	}
}

// splitTypedID falls back to treating the whole query as a bare id when the
// "/"-prefix doesn't name a declared collection (as opposed to when there is
// no "/" at all, which a different branch already covers).
func TestSplitTypedIDFallsBackWhenPrefixIsNotACollection(t *testing.T) {
	g := &Graph{Definitions: map[string]Definition{"entities": {}}}
	collection, id := splitTypedID(g, "not-a-collection/rest")
	if collection != "" || id != "not-a-collection/rest" {
		t.Fatalf("expected a bare-id fallback, got collection=%q id=%q", collection, id)
	}
}

// dedupedCandidates merges an id's Terms across collections rather than
// listing it twice, when the same id string exists as a record in more than
// one collection.
func TestDedupedCandidatesMergesSharedID(t *testing.T) {
	g := &Graph{
		Definitions: map[string]Definition{"entities": {}, "events": {}},
		Collections: map[string]map[string]Record{
			"entities": {"shared": {"id": "shared", "name": "Entity Shared"}},
			"events":   {"shared": {"id": "shared", "name": "Event Shared"}},
		},
	}
	entries := dedupedCandidates(g, []string{"entities", "events"})
	if len(entries) != 1 {
		t.Fatalf("expected the shared id to be merged into one entry, got %+v", entries)
	}
	if entries[0].ID != "shared" {
		t.Fatalf("expected the merged entry's ID to be 'shared', got %q", entries[0].ID)
	}
	if !contains(entries[0].Terms, "Entity Shared") || !contains(entries[0].Terms, "Event Shared") {
		t.Fatalf("expected merged Terms from both collections, got %v", entries[0].Terms)
	}
}

// dedupedCandidates fills in a merged entry's display Name from a later
// collection when the first-seen collection's record had none at all
// (review finding minor #6's "id (name)" candidate format needs a name from
// wherever one is available, not just the first-encountered collection).
func TestDedupedCandidatesFillsInNameFromLaterCollection(t *testing.T) {
	g := &Graph{
		Definitions: map[string]Definition{"entities": {}, "events": {}},
		Collections: map[string]map[string]Record{
			"entities": {"shared": {"id": "shared"}}, // no name or title
			"events":   {"shared": {"id": "shared", "title": "Event Shared"}},
		},
	}
	entries := dedupedCandidates(g, []string{"entities", "events"})
	if len(entries) != 1 {
		t.Fatalf("expected the shared id to be merged into one entry, got %+v", entries)
	}
	if entries[0].Name != "Event Shared" {
		t.Fatalf("expected the merged entry's Name to be filled in from events, got %q", entries[0].Name)
	}
}
