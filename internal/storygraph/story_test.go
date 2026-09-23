package storygraph

// Ported, one-for-one where possible, from the Python original's
// tests/test_story.py (24 cases). Deviations from a direct port are noted
// per test; see also validate_test.go's TestLegacyRepositoryWithoutDefinitions
// (Part 2 issue 8 changed this behaviour intentionally) and the Part 2 issue
// tests in part2_test.go.

import (
	"path/filepath"
	"testing"
)

func strp(s string) *string { return &s }

// test_sample_is_valid_and_context_is_focused
func TestSampleIsValidAndContextIsFocused(t *testing.T) {
	g := loadSample(t)
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
	neighborhood, err := Context(g, []string{"alice", "bob"})
	if err != nil {
		t.Fatal(err)
	}
	entityIDs := ids(neighborhood.Entities)
	for _, want := range []string{"alice", "bob", "mara"} {
		if !entityIDs[want] {
			t.Errorf("expected entity %s in context", want)
		}
	}
	if !ids(neighborhood.Relationships)["siblings"] {
		t.Errorf("expected siblings relationship in context")
	}
	if !ids(neighborhood.Events)["secret-revealed"] {
		t.Errorf("expected secret-revealed event in context")
	}
	if !ids(neighborhood.Chapters)["chapter-12"] {
		t.Errorf("expected chapter-12 in context")
	}
}

// test_flat_records_dir_loads_records_and_skips_readme
func TestFlatRecordsDirLoadsRecordsAndSkipsReadme(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)

	definitionPath := filepath.Join(project, "data", "plotlines", ".collection", "definition.yaml")
	raw := readFile(t, definitionPath)
	raw = replaceOnce(raw, "record_file:\n", "record_file:\n  records_dir: '.'\n  exclude_regex: '^README\\.md$'\n")
	writeFile(t, definitionPath, raw)

	recordsDir := filepath.Join(project, "data", "plotlines", "$records")
	entries := readDirNames(t, recordsDir)
	for _, name := range entries {
		moveFile(t, filepath.Join(recordsDir, name), filepath.Join(project, "data", "plotlines", name))
	}
	removeEmptyDir(t, recordsDir)
	writeFile(t, filepath.Join(project, "data", "plotlines", "README.md"), "# Browse plotlines\n")

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := g.Collections["plotlines"]["hidden-truth"]; !ok {
		t.Fatalf("expected hidden-truth plotline to load")
	}
	if _, ok := g.Collections["plotlines"]["README"]; ok {
		t.Fatalf("README must not load as a record")
	}
	if got := g.RecordPaths[RecordPath{"plotlines", "hidden-truth"}]; got != "data/plotlines/hidden-truth.md" {
		t.Fatalf("unexpected record path: %s", got)
	}
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

// test_starter_template_uses_root_level_collections
func TestStarterTemplateUsesRootLevelCollections(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, templatePath, project)

	mkdir(t, filepath.Join(project, "entities", "test-boy"))
	writeFile(t, filepath.Join(project, "entities", "test-boy", "README.md"),
		"---\nkind: character\nname: Test boy\n---\nA test character.\n")
	writeFile(t, filepath.Join(project, "entities", "test-boy", "portrait.png"), "image")

	mkdir(t, filepath.Join(project, "chapters", "opening"))
	writeFile(t, filepath.Join(project, "chapters", "opening", "README.md"),
		"---\nnumber: 1\ntitle: Opening\n---\nFirst chapter.\n")

	mkdir(t, filepath.Join(project, "events", "arrival"))
	writeFile(t, filepath.Join(project, "events", "arrival", "record.yaml"),
		"title: Arrival\nchapter_id: opening\norder: 1\nstatus: proposed\nsource: test\nphysical: false\n")

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := g.Collections["entities"]["test-boy"]; !ok {
		t.Fatalf("expected test-boy entity")
	}
	if _, ok := g.Collections["events"]["arrival"]; !ok {
		t.Fatalf("expected arrival event")
	}
	if got := g.RecordPaths[RecordPath{"entities", "test-boy"}]; got != "entities/test-boy/README.md" {
		t.Fatalf("unexpected entity path: %s", got)
	}
	if got := g.RecordPaths[RecordPath{"events", "arrival"}]; got != "events/arrival/record.yaml" {
		t.Fatalf("unexpected event path: %s", got)
	}
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

// test_unknown_reference
func TestUnknownReference(t *testing.T) {
	g := loadSample(t)
	g.Collections["events"]["ledger-found"]["actor_id"] = "nobody"
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["unknown_reference"] {
		t.Fatalf("expected unknown_reference, got %+v", codes(issues))
	}
}

// test_action_after_death_and_flashback
func TestActionAfterDeathAndFlashback(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "bob-returns", map[string]any{
		"title": "Bob enters", "chapter_id": "chapter-15", "order": 1,
		"world_at": "2018-04-09", "actor_id": "bob", "action": "enters", "physical": true,
	})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range issues {
		if i.Code == "character_action_after_death" {
			if i.getString("conflicts_with") != "bob-death" {
				t.Fatalf("expected conflicts_with bob-death, got %s", i.getString("conflicts_with"))
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("expected character_action_after_death")
	}
	g.Collections["events"]["bob-returns"]["frame"] = "flashback"
	issues, err = Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["character_action_after_death"] {
		t.Fatalf("expected character_action_after_death to persist for a flashback (world time still after death)")
	}
}

// test_world_chronology_allows_revealed_flashback
func TestWorldChronologyAllowsRevealedFlashback(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "bob-memory", map[string]any{
		"chapter_id": "chapter-15", "order": 1, "world_at": "2018-03-29",
		"actor_id": "bob", "action": "walks", "frame": "flashback", "physical": true,
	})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["character_action_after_death"] {
		t.Fatalf("did not expect character_action_after_death")
	}
}

// test_world_time_reversal_is_warning
func TestWorldTimeReversalIsWarning(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "alice-earlier", map[string]any{
		"chapter_id": "chapter-15", "order": 1, "world_at": "2018-03-01",
		"actor_id": "alice", "action": "walks", "physical": true,
	})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range issues {
		if i.Code == "world_time_reversal" && i.severity() == "warning" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected world_time_reversal warning")
	}
}

// test_destroyed_object_requires_restoration
func TestDestroyedObjectRequiresRestoration(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "burned", map[string]any{"chapter_id": "chapter-09", "order": 2, "world_at": "2018-04-03", "action": "destroyed", "target_id": "ledger"})
	addEvent(g, "used", map[string]any{"chapter_id": "chapter-12", "order": 2, "world_at": "2018-04-06", "actor_id": "alice", "action": "uses", "target_id": "ledger", "physical": true})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["object_used_after_destruction"] {
		t.Fatalf("expected object_used_after_destruction")
	}
	addEvent(g, "restored", map[string]any{"chapter_id": "chapter-12", "order": 1, "world_at": "2018-04-05", "action": "restored", "target_id": "ledger"})
	issues, err = Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["object_used_after_destruction"] {
		t.Fatalf("did not expect object_used_after_destruction once restored")
	}
}

// test_undated_and_same_day_bounds_do_not_infer_world_order
func TestUndatedAndSameDayBoundsDoNotInferWorldOrder(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "start", map[string]any{"chapter_id": "chapter-15", "order": 2, "action": "changes"})
	addEvent(g, "end", map[string]any{"chapter_id": "chapter-07", "order": 1, "action": "changes"})
	setRecord(g, "facts", "range", Record{
		"subject_id": "alice", "predicate": "state", "value": "ready", "status": "canonical",
		"source": "author", "from_event_id": "start", "until_event_id": "end",
	})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["invalid_temporal_range"] {
		t.Fatalf("did not expect invalid_temporal_range for undated events")
	}
	g.Collections["events"]["start"]["world_at"] = "2018-04-01"
	g.Collections["events"]["end"]["world_at"] = "2018-04-01"
	issues, err = Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["invalid_temporal_range"] {
		t.Fatalf("did not expect invalid_temporal_range for same-day bounds")
	}
	g.Collections["events"]["start"]["world_at"] = "2018-04-02"
	issues, err = Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["invalid_temporal_range"] {
		t.Fatalf("expected invalid_temporal_range")
	}
}

// test_alias_cutoff_participants_plotlines_knowledge_and_content_cap
func TestAliasCutoffParticipantsPlotlinesKnowledgeAndContentCap(t *testing.T) {
	g := loadSample(t)
	g.Collections["entities"]["alice"]["aliases"] = []any{"Al"}
	g.Collections["entities"]["alice"]["content"] = repeatX(40)
	g.Collections["events"]["alliance-renewed"]["participant_ids"] = []any{"alice"}
	g.Collections["events"]["alliance-renewed"]["plotline_ids"] = []any{"trust"}
	replaceCollection(g, "plotlines", map[string]Record{
		"trust": {"id": "trust", "title": "Trust", "entity_ids": []any{"alice"}, "revealed_in_chapter_id": "chapter-12"},
	})
	replaceCollection(g, "knowledge", map[string]Record{
		"early": {"id": "early", "knower_id": "alice", "fact_id": "alice-knows-secret", "acquired_in_event_id": "secret-revealed", "revealed_in_chapter_id": "chapter-12"},
		"late":  {"id": "late", "knower_id": "alice", "fact_id": "alice-knows-secret", "acquired_in_event_id": "secret-revealed", "revealed_in_chapter_id": "chapter-15"},
	})

	result, err := BoundedContext(g, []string{"al"}, strp("chapter-12"), nil, 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Query.ResolvedIDs) != 1 || result.Query.ResolvedIDs[0] != "alice" {
		t.Fatalf("expected resolved_ids [alice], got %v", result.Query.ResolvedIDs)
	}
	if got := ids(result.Records.Knowledge); len(got) != 1 || !got["early"] {
		t.Fatalf("expected only early knowledge, got %v", got)
	}
	if len(result.Records.Facts) != 0 {
		t.Fatalf("expected no facts, got %+v", result.Records.Facts)
	}
	if got := ids(result.Records.Plotlines); len(got) != 1 || !got["trust"] {
		t.Fatalf("expected only trust plotline, got %v", got)
	}
	var alice Record
	for _, e := range result.Records.Entities {
		if recordString(e, "id") == "alice" {
			alice = e
		}
	}
	if alice == nil {
		t.Fatalf("expected alice in entities")
	}
	if _, ok := alice["content"]; ok {
		t.Fatalf("expected content stripped from cutoff entity")
	}
	if g.Collections["entities"]["alice"]["content"] != repeatX(40) {
		t.Fatalf("cutoff must not mutate the loaded graph")
	}

	budget := 1
	limited, err := BoundedContext(g, []string{"Al"}, nil, &budget, 2000, nil)
	if err != nil {
		t.Fatal(err)
	}
	if limited.Metadata.ReturnedRecords != 1 {
		t.Fatalf("expected returned_records 1, got %d", limited.Metadata.ReturnedRecords)
	}
	if limited.Metadata.TruncatedCount <= 0 {
		t.Fatalf("expected truncated_count > 0")
	}

	g.Collections["knowledge"]["private"] = Record{"id": "private", "knower_id": "alice", "fact_id": "alice-knows-secret", "acquired_in_event_id": "secret-revealed"}
	g.Order["knowledge"] = append(g.Order["knowledge"], "private")
	cutoff, err := BoundedContext(g, []string{"alice"}, strp("chapter-15"), nil, 2000, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ids(cutoff.Records.Knowledge)["private"] {
		t.Fatalf("did not expect private knowledge before its reveal chapter")
	}

	charBudget := 700
	charLimited, err := BoundedContext(g, []string{"alice"}, nil, nil, 2000, &charBudget)
	if err != nil {
		t.Fatal(err)
	}
	serialized, err := MarshalCompact(charLimited)
	if err != nil {
		t.Fatal(err)
	}
	if runeLen(string(serialized)) > 700 {
		t.Fatalf("expected serialized length <= 700, got %d", runeLen(string(serialized)))
	}
	if charLimited.Metadata.CharacterBudgetOmittedRecords <= 0 {
		t.Fatalf("expected character_budget_omitted_records > 0")
	}
}

// test_alias_collision_only_rejects_the_ambiguous_query
func TestAliasCollisionOnlyRejectsTheAmbiguousQuery(t *testing.T) {
	g := loadSample(t)
	g.Collections["entities"]["alice"]["aliases"] = []any{"Al"}
	g.Collections["entities"]["bob"]["aliases"] = []any{"Al"}
	direct, err := BoundedContext(g, []string{"alice"}, nil, nil, 2000, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(direct.Query.ResolvedIDs) != 1 || direct.Query.ResolvedIDs[0] != "alice" {
		t.Fatalf("expected resolved_ids [alice], got %v", direct.Query.ResolvedIDs)
	}
	_, err = BoundedContext(g, []string{"Al"}, nil, nil, 2000, nil)
	if err == nil {
		t.Fatalf("expected an ambiguous alias error")
	}
	if _, ok := err.(*AmbiguousError); !ok {
		t.Fatalf("expected *AmbiguousError, got %T: %v", err, err)
	}
}

// test_declared_optional_collection_and_list_foreign_key
func TestDeclaredOptionalCollectionAndListForeignKey(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)

	definition := filepath.Join(project, "data", "scenes", ".collection", "definition.yaml")
	writeFile(t, definition, `columns:
  title:
    type: string
    required: true
  participant_ids:
    type: list[string]
    foreign_key: entities
`)
	records := filepath.Join(project, "data", "scenes", "$records")
	mkdir(t, records)
	writeFile(t, filepath.Join(records, "arrival.yaml"), "participant_ids: [alice, missing-person]\n")

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	byCode := map[string]*Diagnostic{}
	for _, i := range issues {
		if i.getString("collection") == "scenes" {
			byCode[i.Code] = i
		}
	}
	if byCode["unknown_reference"] == nil || byCode["unknown_reference"].getString("field") != "participant_ids" {
		t.Fatalf("expected unknown_reference on participant_ids, got %+v", byCode["unknown_reference"])
	}
	if got := byCode["unknown_reference"].getString("path"); got != "data/scenes/$records/arrival.yaml" {
		t.Fatalf("unexpected path: %s", got)
	}
	if byCode["missing_required_field"] == nil || byCode["missing_required_field"].getString("field") != "title" {
		t.Fatalf("expected missing_required_field on title, got %+v", byCode["missing_required_field"])
	}
}

// test_legacy_repository_without_definitions_keeps_core_fk_checks (ADAPTED,
// Part 2 issue 8): the Python original deleted every definition.yaml and
// still expected unknown_reference via the hard-coded REFERENCES fallback
// table. That fallback is intentionally removed in this port (design review
// "quick hardening": drop the legacy data/, $records and hard-coded
// REFERENCES loaders) — a collection with no definition.yaml now gets no
// foreign-key checking at all, so this test is repurposed to assert exactly
// that: removing every definition.yaml makes the same dangling actor_id
// invisible to validate(), where the Python original made it an error.
func TestLegacyRepositoryWithoutDefinitionsSkipsFKChecks(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)
	removeDefinitions(t, project)

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	g.Collections["events"]["ledger-found"]["actor_id"] = "nobody"
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["unknown_reference"] {
		t.Fatalf("Part 2 issue 8: a collection with no definition.yaml must not get foreign-key checking (no REFERENCES fallback)")
	}
}

// test_proposed_restoration_does_not_repair_destroyed_object
func TestProposedRestorationDoesNotRepairDestroyedObject(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "burned", map[string]any{"chapter_id": "chapter-09", "order": 2, "world_at": "2018-04-10", "action": "destroyed", "target_id": "ledger"})
	addEvent(g, "restored", map[string]any{"chapter_id": "chapter-12", "order": 1, "world_at": "2018-04-05", "action": "restored", "target_id": "ledger", "status": "proposed"})
	addEvent(g, "used", map[string]any{"chapter_id": "chapter-15", "order": 1, "world_at": "2018-04-11", "actor_id": "alice", "action": "uses", "target_id": "ledger", "physical": true})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["object_used_after_destruction"] {
		t.Fatalf("expected object_used_after_destruction")
	}
}

// test_chapter_and_fact_status
func TestChapterAndFactStatus(t *testing.T) {
	g := loadSample(t)
	g.Collections["chapters"]["chapter-15"]["number"] = 14
	g.Collections["facts"]["alice-london"]["status"] = "guessed"
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	c := codes(issues)
	if !c["duplicate_chapter_number"] {
		t.Fatalf("expected duplicate_chapter_number")
	}
	if !c["invalid_fact_status"] {
		t.Fatalf("expected invalid_fact_status")
	}
}

// test_proposed_death_is_not_canon
func TestProposedDeathIsNotCanon(t *testing.T) {
	g := loadSample(t)
	g.Collections["events"]["bob-death"]["status"] = "proposed"
	addEvent(g, "bob-cooks", map[string]any{"chapter_id": "chapter-15", "order": 1, "world_at": "2018-04-09", "actor_id": "bob", "action": "cooks", "physical": true})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["character_action_after_death"] {
		t.Fatalf("did not expect character_action_after_death for a proposed death")
	}
}

// test_proposed_action_is_checked_against_canon
func TestProposedActionIsCheckedAgainstCanon(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "bob-cooks", map[string]any{"chapter_id": "chapter-15", "order": 1, "world_at": "2018-04-09", "actor_id": "bob", "action": "cooks", "physical": true, "status": "proposed"})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["character_action_after_death"] {
		t.Fatalf("expected character_action_after_death for a proposed action against canonical death")
	}
}

// test_later_world_time_trumps_earlier_chapter
func TestLaterWorldTimeTrumpsEarlierChapter(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "bob-cooks", map[string]any{"chapter_id": "chapter-07", "order": 0, "world_at": "2018-04-09", "actor_id": "bob", "action": "cooks", "physical": true})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["character_action_after_death"] {
		t.Fatalf("expected character_action_after_death")
	}
}

// test_persisted_resolution_preserves_evidence
func TestPersistedResolutionPreservesEvidence(t *testing.T) {
	g := loadSample(t)
	addEvent(g, "bob-cooks", map[string]any{"chapter_id": "chapter-15", "order": 1, "world_at": "2018-04-09", "actor_id": "bob", "action": "cooks", "physical": true})
	setRecord(g, "diagnostics", "intentional", Record{
		"code": "character_action_after_death", "proposed_event_id": "bob-cooks", "conflicts_with_id": "bob-death",
		"status": "resolved", "rationale": "The author confirmed a resurrection scene outside this excerpt.",
	})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	var issue *Diagnostic
	for _, i := range issues {
		if i.Code == "character_action_after_death" {
			issue = i
		}
	}
	if issue == nil {
		t.Fatalf("expected character_action_after_death")
	}
	if issue.has("suppressed") {
		t.Fatalf("an error diagnostic must never be marked suppressed")
	}
	if issue.getString("diagnostic_id") != "intentional" {
		t.Fatalf("expected diagnostic_id intentional, got %s", issue.getString("diagnostic_id"))
	}
}

// test_world_knowledge_and_reader_cutoff
func TestWorldKnowledgeAndReaderCutoff(t *testing.T) {
	g := loadSample(t)
	g.Collections["knowledge"]["secret"] = Record{
		"id": "secret", "knower_id": "alice", "fact_id": "alice-knows-secret", "acquired_in_event_id": "ledger-found",
		"revealed_in_chapter_id": "chapter-12", "chapter_id": "chapter-07",
	}
	g.Order["knowledge"] = append(g.Order["knowledge"], "secret")
	result, err := WorldKnowledge(g, "alice", "secret-revealed")
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]string{}
	for _, k := range result.Knowledge {
		states[k.KnowledgeID] = k.State
	}
	if states["secret"] != "known" {
		t.Fatalf("expected secret to be known, got %s", states["secret"])
	}
	early, err := BoundedContext(g, []string{"alice"}, strp("chapter-07"), nil, 2000, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(early.Records.Knowledge) != 0 {
		t.Fatalf("expected no knowledge before reveal chapter")
	}
	if len(early.Records.Relationships) != 0 {
		t.Fatalf("expected no relationships before reveal chapter")
	}
	if len(early.Records.Facts) != 0 {
		t.Fatalf("expected no facts before reveal chapter")
	}
	for _, e := range early.Records.Entities {
		if recordString(e, "id") == "alice" {
			if _, ok := e["content"]; ok {
				t.Fatalf("expected content stripped from cutoff entity")
			}
		}
	}
}

// test_null_order_is_machine_readable_error
func TestNullOrderIsMachineReadableError(t *testing.T) {
	g := loadSample(t)
	g.Collections["events"]["ledger-found"]["order"] = nil
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if !codes(issues)["missing_required_field"] {
		t.Fatalf("expected missing_required_field")
	}
}

// test_rejected_knowledge_is_not_reported_as_known
func TestRejectedKnowledgeIsNotReportedAsKnown(t *testing.T) {
	g := loadSample(t)
	g.Collections["knowledge"]["rejected"] = Record{
		"id": "rejected", "knower_id": "alice", "fact_id": "alice-knows-secret", "acquired_in_event_id": "ledger-found",
		"revealed_in_chapter_id": "chapter-12", "status": "rejected", "source": "discarded draft",
	}
	g.Order["knowledge"] = append(g.Order["knowledge"], "rejected")
	result, err := WorldKnowledge(g, "alice", "secret-revealed")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range result.Knowledge {
		if k.KnowledgeID == "rejected" {
			t.Fatalf("did not expect rejected knowledge in world_knowledge")
		}
	}
	ctx, err := BoundedContext(g, []string{"alice"}, strp("chapter-12"), nil, 2000, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ids(ctx.Records.Knowledge)["rejected"] {
		t.Fatalf("did not expect rejected knowledge in context")
	}
	g.Collections["knowledge"]["rejected"]["status"] = "proposed"
	result, err = WorldKnowledge(g, "alice", "secret-revealed")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, k := range result.Knowledge {
		if k.KnowledgeID == "rejected" {
			found = true
			if k.Status == nil || *k.Status != "proposed" {
				t.Fatalf("expected status proposed")
			}
		}
	}
	if !found {
		t.Fatalf("expected proposed knowledge to be reported")
	}
}

// test_resolution_cannot_suppress_integrity_error
func TestResolutionCannotSuppressIntegrityError(t *testing.T) {
	g := loadSample(t)
	g.Collections["events"]["ledger-found"]["actor_id"] = "nobody"
	setRecord(g, "diagnostics", "ignore", Record{
		"code": "unknown_reference", "proposed_event_id": "ledger-found", "status": "resolved", "rationale": "ignore",
	})
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	var issue *Diagnostic
	for _, i := range issues {
		if i.Code == "unknown_reference" {
			issue = i
		}
	}
	if issue == nil {
		t.Fatalf("expected unknown_reference")
	}
	if issue.has("suppressed") {
		t.Fatalf("unknown_reference must never be suppressed")
	}
}

// --- small helpers local to this file ---

func repeatX(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'x'
	}
	return string(b)
}

func runeLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
