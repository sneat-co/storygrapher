package storygraph

// Regression tests for the Part 2 "identified issues" (design review
// docs/reviews/design-review-2026-09-23.md and issue sneat-co/storygrapher#8's
// "Quick hardening" list). Issue 2 (unknown/ambiguous IDs are errors) and
// issue 3 (eviction drops prose before structure) are already covered by
// story_test.go's ported alias/context-budget tests; this file covers the
// remaining issues plus 2/3's edge cases.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Issue 1 (design review M4): strip generated storygrapher:references blocks
// on load. This is the real block format found in
// trakhimenok/famines-castle/entities/close-friend/README.md (46% of loaded
// content there, per the review) — reproduced verbatim as a regression case.
func TestStripGeneratedBlocksRealCase(t *testing.T) {
	content := "A pupil whose loyalty becomes costly; name and specific choices open.\n\n" +
		"Readable profile: `characters/close-friend.md`. Development plan: `characters/plans/close-friend.md`.\n\n" +
		"<!-- storygrapher:references:start -->\n" +
		"## References\n\n" +
		"- **Chapters:** [Friendships](../../chapters/05-friendships/README.md)\n" +
		"- **Events:** [Friendships](../../events/friendships/README.md)\n\n" +
		"<!-- storygrapher:references:end -->\n"

	stripped, changed := stripGeneratedBlocks(content)
	if !changed {
		t.Fatalf("expected a generated block to be detected")
	}
	if strings.Contains(stripped, "storygrapher:references") {
		t.Fatalf("generated block survived stripping: %q", stripped)
	}
	if strings.Contains(stripped, "## References") {
		t.Fatalf("generated block body survived stripping: %q", stripped)
	}
	want := "A pupil whose loyalty becomes costly; name and specific choices open.\n\n" +
		"Readable profile: `characters/close-friend.md`. Development plan: `characters/plans/close-friend.md`."
	if stripped != want {
		t.Fatalf("unexpected stripped content:\n got: %q\nwant: %q", stripped, want)
	}
}

func TestStripGeneratedBlocksNoBlockIsNoOp(t *testing.T) {
	content := "Plain profile text with no generated block."
	stripped, changed := stripGeneratedBlocks(content)
	if changed {
		t.Fatalf("did not expect a change")
	}
	if stripped != content {
		t.Fatalf("content must be unchanged: %q", stripped)
	}
}

// readRecord must strip generated blocks on load (issue 1 end-to-end).
func TestReadRecordStripsGeneratedBlockOnLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "close-friend.md")
	writeFile(t, path, "---\nkind: character\nname: Finn Doyle\n---\n"+
		"A pupil whose loyalty becomes costly.\n\n"+
		"<!-- storygrapher:references:start -->\n## References\n\n- x\n\n<!-- storygrapher:references:end -->\n")
	record, err := readRecord(os.DirFS(dir), "close-friend.md")
	if err != nil {
		t.Fatal(err)
	}
	content, _ := record["content"].(string)
	if strings.Contains(content, "storygrapher:references") {
		t.Fatalf("expected generated block stripped, got: %q", content)
	}
	if content != "A pupil whose loyalty becomes costly." {
		t.Fatalf("unexpected content: %q", content)
	}
}

// Issue 4 (design review M5): empty_collection is an error when a declared
// collection's records directory has candidate entries but zero records
// loaded, and `stats` reports a count per collection.
func TestEmptyCollectionDiagnosticAndStats(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)

	// Give the events collection an exclude_regex that (mis)matches every
	// real record file, while leaving those .yaml files themselves sitting
	// untouched in its records directory: real candidate files that match
	// the name pattern, but load zero records because they were all
	// excluded — the scenario empty_collection exists to surface (review
	// finding SERIOUS #2 kept the diagnostic honest about not flagging a
	// collection's own README.md, but a misconfigured exclude_regex that
	// swallows every real record is still exactly what it should catch).
	definition := filepath.Join(project, "data", "events", ".collection", "definition.yaml")
	content := readFile(t, definition)
	writeFile(t, definition, strings.Replace(content, "record_file:\n  name: '{key}.yaml'",
		"record_file:\n  name: '{key}.yaml'\n  exclude_regex: '.*'", 1))

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Collections["events"]) != 0 {
		t.Fatalf("expected zero events to load, got %d", len(g.Collections["events"]))
	}
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range issues {
		if i.Code == "empty_collection" && i.getString("collection") == "events" {
			found = true
			if i.severity() != "error" {
				t.Fatalf("expected empty_collection to be an error, got %s", i.severity())
			}
		}
	}
	if !found {
		t.Fatalf("expected empty_collection for events, got %+v", codes(issues))
	}

	stats := Stats(g)
	if stats["events"] != 0 {
		t.Fatalf("expected events count 0, got %d", stats["events"])
	}
	if stats["entities"] == 0 {
		t.Fatalf("expected entities count > 0")
	}
}

func TestEmptyCollectionNotReportedWhenDirectoryIsGenuinelyEmpty(t *testing.T) {
	g := loadSample(t)
	// diagnostics has zero records in the sample and its records directory
	// genuinely has no candidate entries — no empty_collection diagnostic.
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range issues {
		if i.Code == "empty_collection" {
			t.Fatalf("did not expect empty_collection for a genuinely empty directory: %+v", i)
		}
	}
}

// Review finding SERIOUS #2's exact repro: `ingitdb materialize` writes a
// README.md directly into a collection's records directory (documentation,
// not a record) — that alone must not trip empty_collection.
func TestEmptyCollectionNotReportedForCollectionsOwnReadme(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)

	recordsDir := filepath.Join(project, "data", "diagnostics", "$records")
	writeFile(t, filepath.Join(recordsDir, "README.md"), "# Diagnostics\n\nThis collection has no records yet.\n")

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Collections["diagnostics"]) != 0 {
		t.Fatalf("expected zero diagnostics to load, got %d", len(g.Collections["diagnostics"]))
	}
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range issues {
		if i.Code == "empty_collection" && i.getString("collection") == "diagnostics" {
			t.Fatalf("did not expect empty_collection for a collection whose only file is its own README.md: %+v", i)
		}
	}
}

// Round-2 review major #1's exact repro: a story's questions were
// physically reorganized from flat "$records/<id>.md" files into
// item-folder "$records/<id>/README.md" folders, but the collection
// definition still declares the flat "{key}.md" record_file.name — nobody
// updated it to match. hasCandidateEntries' declared-pattern glob alone
// finds nothing in that shape (design review S9's exact layout-mismatch
// gap); the item-folder fallback scan in hasLayoutMismatchCandidates must
// still catch it so `validate` doesn't silently report zero issues while
// `stats` reports questions: 0.
func TestEmptyCollectionDetectsItemFolderLayoutMismatch(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)

	recordsDir := filepath.Join(project, "data", "questions", "$records")
	entries, err := os.ReadDir(recordsDir)
	if err != nil {
		t.Fatal(err)
	}
	moved := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".md")
		itemDir := filepath.Join(recordsDir, id)
		if err := os.MkdirAll(itemDir, 0o755); err != nil {
			t.Fatal(err)
		}
		content := readFile(t, filepath.Join(recordsDir, entry.Name()))
		writeFile(t, filepath.Join(itemDir, "README.md"), content)
		if err := os.Remove(filepath.Join(recordsDir, entry.Name())); err != nil {
			t.Fatal(err)
		}
		moved++
	}
	if moved == 0 {
		t.Fatalf("expected at least one question record to move into an item folder")
	}

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Collections["questions"]) != 0 {
		t.Fatalf("expected zero questions to load under the mismatched layout, got %d", len(g.Collections["questions"]))
	}
	stats := Stats(g)
	if stats["questions"] != 0 {
		t.Fatalf("expected stats questions=0, got %d", stats["questions"])
	}

	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range issues {
		if i.Code == "empty_collection" && i.getString("collection") == "questions" {
			found = true
			if i.severity() != "error" {
				t.Fatalf("expected empty_collection to be an error, got %s", i.severity())
			}
		}
	}
	if !found {
		t.Fatalf("expected empty_collection for questions under an item-folder layout mismatch, got %+v", codes(issues))
	}
	if !HasBlockingErrors(issues) {
		t.Fatalf("expected the layout mismatch to block (exit 1), like it did before the regression")
	}
}

// Issue 5 (design review S11): warn when a story's own collection definition
// dropped a foreign key (or a whole column) the starter template declares.
func TestProfileDriftDiagnostics(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)

	// The ashes plotlines definition matches the template's foreign keys.
	// Drop entity_ids entirely (this is the same shape as the real S11
	// finding: Famine's Castle dropped its plotline foreign keys the same
	// way; verified separately against a copy of that repository, see the
	// PR body's parity evidence) and separately weaken chapter_ids' declared
	// foreign_key without removing the column, to exercise both diagnostics
	// — and to prove a fully-removed column reports only
	// profile_column_removed, not also profile_column_weakened for the same
	// field (review finding minor #4: reporting both would just be the same
	// drift twice).
	definition := filepath.Join(project, "data", "plotlines", ".collection", "definition.yaml")
	content := readFile(t, definition)
	content = strings.Replace(content, "  entity_ids:\n    type: any\n    required: false\n    foreign_key: entities\n", "", 1)
	content = strings.Replace(content, "foreign_key: chapters\n  event_ids:", "foreign_key: not-chapters\n  event_ids:", 1)
	writeFile(t, definition, content)

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	var weakened, columnRemoved []string
	for _, i := range issues {
		if i.getString("collection") != "plotlines" {
			continue
		}
		if i.Code == "profile_column_weakened" {
			weakened = append(weakened, i.getString("field"))
			if i.severity() != "warning" {
				t.Fatalf("expected a warning, got %s", i.severity())
			}
		}
		if i.Code == "profile_column_removed" {
			columnRemoved = append(columnRemoved, i.getString("field"))
		}
	}
	if !contains(weakened, "chapter_ids") {
		t.Errorf("expected profile_column_weakened for plotlines.chapter_ids, got %v", weakened)
	}
	if contains(weakened, "entity_ids") {
		t.Errorf("expected no profile_column_weakened for a fully-removed column (entity_ids), got %v", weakened)
	}
	if !contains(columnRemoved, "entity_ids") {
		t.Errorf("expected profile_column_removed for plotlines.entity_ids (fully dropped), got %v", columnRemoved)
	}
	if contains(columnRemoved, "chapter_ids") {
		t.Errorf("expected no profile_column_removed for a still-present, merely weakened column (chapter_ids), got %v", columnRemoved)
	}
}

// Round-2 review finding #5: a collection with no definition.yaml at all
// (the "legacy" case Part 2 issue 8 already exempts from FK/required-field
// checking) must not be reported as having "removed" every template
// column — it simply never declared a custom definition to compare against
// the template in the first place.
func TestProfileDriftDiagnosticsSkipsCollectionWithNoDefinitionAtAll(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)

	// relationships' own record layout ({key}.yaml under $records) already
	// matches the loader's defaults, so removing its definition.yaml keeps
	// it loading, just without a custom schema to compare.
	definition := filepath.Join(project, "data", "relationships", ".collection", "definition.yaml")
	if err := os.Remove(definition); err != nil {
		t.Fatal(err)
	}

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	if g.HasDefinition["relationships"] {
		t.Fatalf("expected relationships to have no definition after removing its definition.yaml")
	}
	if len(g.Collections["relationships"]) == 0 {
		t.Fatalf("expected relationships to still load records under the legacy/no-definition path")
	}

	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range issues {
		if i.getString("collection") == "relationships" && (i.Code == "profile_column_removed" || i.Code == "profile_column_weakened") {
			t.Fatalf("did not expect profile drift diagnostics for a collection with no definition.yaml, got %+v", i)
		}
	}
}

// Issue 6 (design review M5): warn about an ID present in more than one
// collection.
func TestAmbiguousIDDiagnostic(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)
	// Give a chapter the same id as an existing entity ("alice").
	writeFile(t, filepath.Join(project, "data", "chapters", "$records", "alice.md"),
		"---\nnumber: 99\ntitle: Alice's chapter\n---\nCollides with the alice entity id.\n")

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range issues {
		if i.Code == "ambiguous_id" && i.getString("id") == "alice" {
			found = true
			if i.severity() != "warning" {
				t.Fatalf("expected a warning, got %s", i.severity())
			}
			// The colliding id is a chapter, not an entity (see the fixture
			// above) — ambiguous_id must not mislabel it via the generic
			// "entity" field (review finding minor #5).
			if i.getString("entity") != "" {
				t.Fatalf("expected no entity field on ambiguous_id, got %q", i.getString("entity"))
			}
		}
	}
	if !found {
		t.Fatalf("expected ambiguous_id for alice, got %+v", codes(issues))
	}
}

// Issue 7: `refs ID` reverse references, both declared-foreign-key and
// content-mention.
func TestRefs(t *testing.T) {
	g := loadSample(t)
	result, err := Refs(g, "ledger")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ref := range result.References {
		if ref.Collection == "events" && ref.RecordID == "ledger-found" && ref.Field == "target_id" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected events/ledger-found.target_id in refs, got %+v", result.References)
	}
}

// Review finding SERIOUS #3's own repro shape: a famines-castle-like
// project where a collection's declared name ("artifacts.food", dotted,
// per root-collections.yaml convention for nested collections) differs
// from its actual directory ("artifacts/food", the path authors write in
// cross-references), using item-folder ("{key}/README.md") records. Proves
// mention paths are built from the directory, that both inline-code and
// relative-link mentions are found, and that typed "collection/id" input
// resolves a specific owner.
func TestRefsFaminesCastleLikeFixture(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	// "images" is a sibling root-level collection (base dir "images", no
	// "/") alongside nested "artifacts.food" (base dir "artifacts/food").
	// Its presence is what round-3 review's negative-test repro needs:
	// sharedCollectionPrefix(g) must see it has no leading segment to
	// share and refuse to strip anything from "artifacts/food", so the
	// over-broad "food/cheesecake" candidate is never generated.
	writeFile(t, filepath.Join(project, ".ingitdb", "root-collections.yaml"),
		"entities: entities\nartifacts.food: artifacts/food\nevents: events\nimages: images\n")
	writeFile(t, filepath.Join(project, "entities", ".collection", "definition.yaml"),
		"record_file:\n  records_dir: '.'\n  name: '{key}/README.md'\n  format: markdown\n  content_field: content\ncolumns:\n  name:\n    type: string\n    required: true\n  content:\n    type: string\n    required: false\n")
	writeFile(t, filepath.Join(project, "artifacts", "food", ".collection", "definition.yaml"),
		"record_file:\n  records_dir: '.'\n  name: '{key}/README.md'\n  format: markdown\n  content_field: content\ncolumns:\n  name:\n    type: string\n    required: true\n  content:\n    type: string\n    required: false\n")
	writeFile(t, filepath.Join(project, "events", ".collection", "definition.yaml"),
		"record_file:\n  records_dir: '.'\n  name: '{key}/README.md'\n  format: markdown\n  content_field: content\ncolumns:\n  title:\n    type: string\n    required: true\n  content:\n    type: string\n    required: false\n")
	writeFile(t, filepath.Join(project, "images", ".collection", "definition.yaml"),
		"record_file:\n  records_dir: '.'\n  name: '{key}/README.md'\n  format: markdown\n  content_field: content\ncolumns:\n  title:\n    type: string\n    required: true\n  content:\n    type: string\n    required: false\n")

	writeFile(t, filepath.Join(project, "entities", "protagonist", "README.md"),
		"---\nname: Cian Byrne\n---\nThe protagonist.\n")
	writeFile(t, filepath.Join(project, "artifacts", "food", "cheesecake", "README.md"),
		"---\nname: Cheesecake\n---\nA ticket-two dessert.\n")
	// Inline-code mention.
	writeFile(t, filepath.Join(project, "events", "first-supper", "README.md"),
		"---\ntitle: First supper\n---\nCian offers ticket 2 for `artifacts/food/cheesecake`.\n")
	// Relative-link mention (the storygrapher:references generated-block
	// style, but here written by hand outside any generated block so it
	// survives stripGeneratedBlocks and exercises the link-mention path).
	writeFile(t, filepath.Join(project, "events", "cheesecake-refused", "README.md"),
		"---\ntitle: Cheesecake refused\n---\nSee [Cheesecake](../../artifacts/food/cheesecake/README.md) for the prop.\n")
	// Round-3 review's negative repro: an unrelated image path that
	// happens to contain "food/cheesecake" as a substring — the exact
	// shape the previous (buggy) stripFirstSegment(base) would have
	// produced as artifacts.food's own candidate ("food/cheesecake"),
	// false-matching this.
	writeFile(t, filepath.Join(project, "images", "unrelated-photo", "README.md"),
		"---\ntitle: Unrelated photo\n---\nSee images/food/cheesecake.png for an unrelated stock photo.\n")

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}

	result, err := Refs(g, "cheesecake")
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range result.References {
		if ref.Collection == "images" {
			t.Fatalf("did not expect images/unrelated-photo's incidental 'food/cheesecake' substring to match artifacts.food/cheesecake, got %+v", ref)
		}
	}
	var sawInline, sawLink bool
	for _, ref := range result.References {
		if ref.Collection == "events" && ref.RecordID == "first-supper" && ref.Field == "content" && ref.TargetCollection == "artifacts.food" {
			sawInline = true
		}
		if ref.Collection == "events" && ref.RecordID == "cheesecake-refused" && ref.Field == "content" && ref.TargetCollection == "artifacts.food" {
			sawLink = true
		}
	}
	if !sawInline {
		t.Fatalf("expected the backtick inline-code mention to be found, got %+v", result.References)
	}
	if !sawLink {
		t.Fatalf("expected the relative-link mention to be found, got %+v", result.References)
	}

	// Typed "collection/id" input resolves a specific owner directly.
	typed, err := Refs(g, "entities/protagonist")
	if err != nil {
		t.Fatal(err)
	}
	if typed.ID != "protagonist" {
		t.Fatalf("expected typed refs to resolve to the bare id, got %q", typed.ID)
	}

	// Round-2 review finding #4: "artifacts/food" (the directory form,
	// what mentionPathCandidates itself builds and what the fixture's own
	// mentions above write) must resolve a typed query too, not just the
	// declared dotted name "artifacts.food".
	typedByDir, err := Refs(g, "artifacts/food/cheesecake")
	if err != nil {
		t.Fatal(err)
	}
	if typedByDir.ID != "cheesecake" {
		t.Fatalf("expected the directory-typed query to resolve to the bare id, got %q", typedByDir.ID)
	}
}

// Round-3 review's exact repro for the major regression in
// mentionPathCandidates: a starter-template-shaped project with entities,
// chapters and scenes all declared at the repository root, each using the
// default "$records" records dir. The same id ("x") exists in both
// entities and chapters. scenes/s links only to chapters' x
// ("../../chapters/$records/x.md"), never entities'. Before the fix,
// stripFirstSegment(dir) stripped each collection's own first path
// segment unconditionally, so BOTH entities/$records/x and
// chapters/$records/x reduced to the identical, collection-agnostic
// candidate "$records/x" — a typed `refs entities/x` query would then
// wrongly report scenes/s as a reference, because chapters' own link
// satisfied entities' equally-generic candidate too. sharedCollectionPrefix
// must see these three root-level collections share no leading segment at
// all and refuse to strip anything, so entities' only candidates stay
// "entities/x" and "entities/$records/x" — neither of which scenes/s's
// content mentions.
func TestRefsDoesNotCrossCollectionMisattributeRootLevelRecordsDirCandidates(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	writeFile(t, filepath.Join(project, ".ingitdb", "root-collections.yaml"),
		"entities: entities\nchapters: chapters\nscenes: scenes\n")
	for _, collection := range []string{"entities", "chapters", "scenes"} {
		writeFile(t, filepath.Join(project, collection, ".collection", "definition.yaml"),
			"record_file:\n  name: '{key}.md'\n  format: markdown\n  content_field: content\ncolumns:\n  name:\n    type: string\n    required: false\n  content:\n    type: string\n    required: false\n")
	}
	writeFile(t, filepath.Join(project, "entities", "$records", "x.md"),
		"---\nname: Entity X\n---\nAn entity, also happens to share id x with a chapter.\n")
	writeFile(t, filepath.Join(project, "chapters", "$records", "x.md"),
		"---\nname: Chapter X\n---\nA chapter sharing id x with an entity.\n")
	writeFile(t, filepath.Join(project, "scenes", "$records", "s.md"),
		"---\nname: Scene S\n---\nSee [Chapter X](../../chapters/$records/x.md) for context.\n")

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}

	entityRefs, err := Refs(g, "entities/x")
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range entityRefs.References {
		if ref.Collection == "scenes" && ref.RecordID == "s" {
			t.Fatalf("did not expect scenes/s (which only links chapters/x) to be misattributed as a reference to entities/x, got %+v", entityRefs.References)
		}
	}

	// The legitimate reference must still be found: scenes/s really does
	// link chapters/x.
	chapterRefs, err := Refs(g, "chapters/x")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ref := range chapterRefs.References {
		if ref.Collection == "scenes" && ref.RecordID == "s" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected scenes/s to be found as a genuine reference to chapters/x, got %+v", chapterRefs.References)
	}
}

func TestRefsContentMention(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)
	// The mention path is built from the collection's actual records
	// directory (review finding SERIOUS #3), which for examples/ashes is
	// "data/entities" (root-collections.yaml maps entities -> data/entities),
	// not the bare collection name "entities".
	writeFile(t, filepath.Join(project, "data", "entities", "$records", "mentions-alice.md"),
		"---\nkind: character\nname: Someone\n---\nSee `data/entities/alice` for background.\n")

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Refs(g, "alice")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ref := range result.References {
		if ref.Collection == "entities" && ref.RecordID == "mentions-alice" && ref.Field == "content" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected content mention reference, got %+v", result.References)
	}
}

// Round-2 review finding #3's exact repro: examples/ashes nests every
// collection under a shared "data/" folder (root-collections.yaml maps
// entities -> data/entities), and its records live one level deeper still,
// under the "$records" inGitDB storage convention
// (data/entities/$records/alice.md). A relative link written from another
// record under that same "data/" folder — e.g.
// "data/chapters/$records/ch1.md" linking to Alice two directories up and
// back down — never repeats "data/" and does include "$records":
// "../../entities/$records/alice.md". mentionPathCandidates' original
// single base-dir-only shape ("data/entities/alice") missed this.
func TestRefsContentMentionMatchesRecordsDirAndProjectPrefixStrippedForms(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "story")
	copyDir(t, samplePath, project)
	writeFile(t, filepath.Join(project, "data", "chapters", "$records", "mentions-alice-relative.md"),
		"---\ntitle: Mentions Alice\nnumber: 99\n---\nSee [Alice](../../entities/$records/alice.md) for background.\n")
	writeFile(t, filepath.Join(project, "data", "entities", "$records", "mentions-alice-recordsdir.md"),
		"---\nkind: character\nname: Someone Else\n---\nSee `data/entities/$records/alice` directly.\n")

	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Refs(g, "alice")
	if err != nil {
		t.Fatal(err)
	}
	var sawProjectPrefixStripped, sawRecordsDir bool
	for _, ref := range result.References {
		if ref.Collection == "chapters" && ref.RecordID == "mentions-alice-relative" && ref.Field == "content" {
			sawProjectPrefixStripped = true
		}
		if ref.Collection == "entities" && ref.RecordID == "mentions-alice-recordsdir" && ref.Field == "content" {
			sawRecordsDir = true
		}
	}
	if !sawProjectPrefixStripped {
		t.Fatalf("expected the project-prefix-stripped, records-dir-included relative link to be found, got %+v", result.References)
	}
	if !sawRecordsDir {
		t.Fatalf("expected the records-dir-included inline-code mention to be found, got %+v", result.References)
	}
}

func TestRefsUnknownIDReturnsCandidates(t *testing.T) {
	g := loadSample(t)
	_, err := Refs(g, "alcie")
	if err == nil {
		t.Fatalf("expected an error for an unknown id")
	}
	nf, ok := err.(*NotFoundError)
	if !ok {
		t.Fatalf("expected *NotFoundError, got %T", err)
	}
	if !containsCandidateID(nf.Candidates, "alice") {
		t.Fatalf("expected alice among candidates, got %v", nf.Candidates)
	}
}

// Issue 9 (design review M3 evidence): validate must accept "rejected" as an
// event/fact status — the Python original rejected it while context()
// already filtered it, contradicting the statuses-and-diagnostics AC.
func TestRejectedStatusIsAcceptedByValidate(t *testing.T) {
	g := loadSample(t)
	g.Collections["events"]["bob-death"]["status"] = "rejected"
	issues, err := Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["invalid_event_status"] {
		t.Fatalf("expected rejected to be a valid event status")
	}
	g.Collections["facts"]["alice-london"]["status"] = "rejected"
	issues, err = Validate(g)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["invalid_fact_status"] {
		t.Fatalf("expected rejected to be a valid fact status")
	}
}

// Issue 3 edge case: when the character budget is smaller than the minimum
// possible response, BoundedContext still reports the same
// "character budget too small; minimum is N" error the Python original did.
func TestCharBudgetTooSmallError(t *testing.T) {
	g := loadSample(t)
	tiny := 5
	_, err := BoundedContext(g, []string{"alice"}, nil, nil, 2000, &tiny)
	if err == nil {
		t.Fatalf("expected an error")
	}
	if !strings.Contains(err.Error(), "character budget too small; minimum is") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// Issue 2 edge case: explain() with a missing record returns candidates too.
func TestExplainUnknownRecordCandidates(t *testing.T) {
	g := loadSample(t)
	_, err := Explain(g, "events/ledgr-found")
	nf, ok := err.(*NotFoundError)
	if !ok {
		t.Fatalf("expected *NotFoundError, got %T (%v)", err, err)
	}
	if !containsCandidateID(nf.Candidates, "ledger-found") {
		t.Fatalf("expected ledger-found among candidates, got %v", nf.Candidates)
	}
}

func TestKnowledgeUnknownEventCandidates(t *testing.T) {
	g := loadSample(t)
	_, err := WorldKnowledge(g, "alice", "secret-reveled")
	nf, ok := err.(*NotFoundError)
	if !ok {
		t.Fatalf("expected *NotFoundError, got %T (%v)", err, err)
	}
	if !containsCandidateID(nf.Candidates, "secret-revealed") {
		t.Fatalf("expected secret-revealed among candidates, got %v", nf.Candidates)
	}
}
