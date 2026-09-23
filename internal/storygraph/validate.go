package storygraph

import (
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"
)

// eventStatuses and factStatuses are the accepted authorial status vocabulary.
// Part 2 issue 9 (design review M3 evidence): "rejected" is now accepted here
// too — the Python original's validate() rejected it while context() already
// filtered it out, and the spec's statuses-and-diagnostics AC requires
// rejected alternatives to be expressible.
var eventStatuses = map[string]bool{
	"proposed": true, "accepted": true, "canonical": true,
	"disputed": true, "deprecated": true, "rejected": true,
}

var factStatuses = eventStatuses

func pathFor(g *Graph, collection, id string) string {
	if p, ok := g.RecordPaths[RecordPath{collection, id}]; ok {
		return p
	}
	return collection + "/" + id
}

func isEmptyValue(v any) bool {
	if v == nil {
		return true
	}
	if s, ok := v.(string); ok {
		return s == ""
	}
	if list, ok := v.([]any); ok {
		return len(list) == 0
	}
	return false
}

// validateSchema ports storygrapher/cli.py's validate_schema(): declared
// foreign-key and required-field checks with no story-domain assumptions.
// Part 2 issue 8 drops the Python original's hard-coded REFERENCES fallback
// table entirely — a collection with no definition.yaml gets no foreign-key
// or required-field checking, full stop, instead of falling back to a
// hard-coded guess at its schema.
func validateSchema(g *Graph) []*Diagnostic {
	var issues []*Diagnostic
	collections := sortedKeys(g.Collections)
	for _, collection := range collections {
		def := g.Definitions[collection]
		declared := map[string]string{}
		var declaredFields []string
		for field, col := range def.Columns {
			if col.ForeignKey != "" {
				declared[field] = col.ForeignKey
				declaredFields = append(declaredFields, field)
			}
		}
		sort.Strings(declaredFields)
		inScope := len(declared) > 0 || g.HasDefinition[collection]
		if !inScope {
			continue
		}
		for _, record := range g.ordered(collection) {
			id := recordString(record, "id")
			for _, field := range declaredFields {
				target := declared[field]
				for _, v := range values(record[field]) {
					valStr := asString(v)
					if _, ok := g.collection(target)[valStr]; ok {
						continue
					}
					issue := newDiagnostic("unknown_reference", "error", id, id, "",
						fmt.Sprintf("%s/%s.%s refers to missing %s/%s", collection, id, field, target, valStr))
					issue.set("collection", collection)
					issue.set("record_id", id)
					issue.set("field", field)
					issue.set("value", v)
					issue.set("target_collection", target)
					issue.set("path", pathFor(g, collection, id))
					issues = append(issues, issue)
				}
			}
			var requiredFields []string
			for field, col := range def.Columns {
				if col.Required {
					requiredFields = append(requiredFields, field)
				}
			}
			sort.Strings(requiredFields)
			for _, field := range requiredFields {
				if isEmptyValue(record[field]) {
					issue := newDiagnostic("missing_required_field", "error", id, id, "",
						fmt.Sprintf("%s/%s.%s is required", collection, id, field))
					issue.set("collection", collection)
					issue.set("record_id", id)
					issue.set("field", field)
					issue.set("path", pathFor(g, collection, id))
					issues = append(issues, issue)
				}
			}
		}
	}
	return issues
}

func requiredField(g *Graph, collection, field string) bool {
	if len(g.Definitions) == 0 {
		return true
	}
	col, ok := g.Definitions[collection].Columns[field]
	return ok && col.Required
}

func worldAfter(event, earlier Record) bool {
	eventAt := recordString(event, "world_at")
	earlierAt := recordString(earlier, "world_at")
	if eventAt == "" || earlierAt == "" {
		return false
	}
	return eventAt > earlierAt
}

// Validate ports storygrapher/cli.py's validate(): schema checks plus the
// story-specific integrity/warning rules.
func Validate(g *Graph) ([]*Diagnostic, error) {
	issues := validateSchema(g)

	chapters := g.collection("chapters")
	numbers := map[int]string{}
	for _, ch := range g.ordered("chapters") {
		id := recordString(ch, "id")
		n, ok := ch["number"].(int)
		switch {
		case !ok || n < 1:
			issues = append(issues, newDiagnostic("invalid_chapter_number", "error", id, "", "", "Chapter number must be positive"))
		default:
			if conflict, exists := numbers[n]; exists {
				issues = append(issues, newDiagnostic("duplicate_chapter_number", "error", id, "", conflict,
					fmt.Sprintf("Chapter number %d is duplicated", n)))
			} else {
				numbers[n] = id
			}
		}
	}

	rank := func(event Record) (int, int) {
		ch := chapters[recordString(event, "chapter_id")]
		number := -1
		if n, ok := ch["number"].(int); ok {
			number = n
		}
		order := -1
		if o, ok := event["order"].(int); ok {
			order = o
		}
		return number, order
	}

	deaths := map[string][]Record{}
	destructions := map[string][]Record{}
	events := g.collection("events")
	for _, event := range g.ordered("events") {
		id := recordString(event, "id")
		action := recordString(event, "action")
		if requiredField(g, "events", "status") && !eventStatuses[recordString(event, "status")] {
			issues = append(issues, newDiagnostic("invalid_event_status", "error", "", id, "", "Event status is required"))
		}
		if requiredField(g, "events", "physical") {
			if _, ok := event["physical"].(bool); !ok {
				issues = append(issues, newDiagnostic("missing_physical_flag", "error", "", id, "", "Event physical flag must be boolean"))
			}
		}
		actorID := recordString(event, "actor_id")
		targetID := recordString(event, "target_id")
		status := recordString(event, "status")
		if action == "dies" && actorID != "" && status == "canonical" {
			deaths[actorID] = append(deaths[actorID], event)
		}
		if action == "destroyed" && targetID != "" && status == "canonical" {
			destructions[targetID] = append(destructions[targetID], event)
		}
		if worldAt := recordString(event, "world_at"); worldAt != "" {
			if !isISODate(worldAt) {
				issues = append(issues, newDiagnostic("invalid_world_date", "error", "", id, "", "Invalid world date: "+worldAt))
			}
		}
	}

	for _, actor := range g.ordered("entities") {
		actorID := recordString(actor, "id")
		var sequence []Record
		for _, e := range g.ordered("events") {
			if recordString(e, "actor_id") == actorID && recordString(e, "world_at") != "" {
				sequence = append(sequence, e)
			}
		}
		sort.SliceStable(sequence, func(i, j int) bool {
			ni, oi := rank(sequence[i])
			nj, oj := rank(sequence[j])
			if ni != nj {
				return ni < nj
			}
			return oi < oj
		})
		for i := 0; i+1 < len(sequence); i++ {
			earlier, later := sequence[i], sequence[i+1]
			frame := recordString(later, "frame")
			if frame == "" {
				frame = "ordinary"
			}
			if frame == "ordinary" && recordString(later, "world_at") < recordString(earlier, "world_at") {
				issues = append(issues, newDiagnostic("world_time_reversal", "warning", actorID, recordString(later, "id"), recordString(earlier, "id"),
					"Narrative order moves backward in world time; mark a flashback if intentional"))
			}
		}
	}

	for _, event := range g.ordered("events") {
		id := recordString(event, "id")
		actor := recordString(event, "actor_id")
		physical, _ := event["physical"].(bool)
		status := recordString(event, "status")
		if deathList, ok := deaths[actor]; ok && physical && (status == "proposed" || status == "accepted" || status == "canonical") {
			for _, death := range deathList {
				if worldAfter(event, death) {
					issues = append(issues, newDiagnostic("character_action_after_death", "error", actor, id, recordString(death, "id"),
						fmt.Sprintf("%s performs a physical action after canonical death", actor)))
				}
			}
		}
		target := recordString(event, "target_id")
		action := recordString(event, "action")
		if destroyedList, ok := destructions[target]; ok && (action == "uses" || action == "takes") &&
			(status == "proposed" || status == "accepted" || status == "canonical") {
			for _, destroyed := range destroyedList {
				restored := false
				for _, e := range g.ordered("events") {
					eAction := recordString(e, "action")
					eStatus := recordString(e, "status")
					if recordString(e, "target_id") == target && (eAction == "restored" || eAction == "replaced") &&
						(eStatus == "accepted" || eStatus == "canonical") && worldAfter(e, destroyed) && worldAfter(event, e) {
						restored = true
						break
					}
				}
				if worldAfter(event, destroyed) && !restored {
					issues = append(issues, newDiagnostic("object_used_after_destruction", "error", target, id, recordString(destroyed, "id"),
						fmt.Sprintf("%s is used after destruction without restoration", target)))
				}
			}
		}
	}

	entities := g.collection("entities")
	for _, fact := range g.ordered("facts") {
		id := recordString(fact, "id")
		subject := recordString(fact, "subject_id")
		status := recordString(fact, "status")
		if requiredField(g, "facts", "status") && !factStatuses[status] {
			issues = append(issues, newDiagnostic("invalid_fact_status", "error", subject, "", "", "Invalid status on fact "+id))
		}
		predicate := recordString(fact, "predicate")
		if (predicate == "knows" || predicate == "livesAt") && status == "canonical" {
			value := recordString(fact, "value")
			if _, ok := entities[value]; !ok {
				issues = append(issues, newDiagnostic("unknown_fact_value", "error", subject, "", "", "Fact "+id+" value must name an entity"))
			}
		}
		start := events[recordString(fact, "from_event_id")]
		end := events[recordString(fact, "until_event_id")]
		if start != nil && end != nil && recordString(start, "world_at") != "" && recordString(end, "world_at") != "" && worldAfter(start, end) {
			issues = append(issues, newDiagnostic("invalid_temporal_range", "error", subject, recordString(start, "id"), recordString(end, "id"),
				"Fact "+id+" starts after it ends"))
		}
	}

	for _, rel := range g.ordered("relationships") {
		id := recordString(rel, "id")
		subject := recordString(rel, "subject_id")
		start := events[recordString(rel, "from_event_id")]
		end := events[recordString(rel, "until_event_id")]
		if start != nil && end != nil && recordString(start, "world_at") != "" && recordString(end, "world_at") != "" && worldAfter(start, end) {
			issues = append(issues, newDiagnostic("invalid_temporal_range", "error", subject, recordString(start, "id"), recordString(end, "id"),
				"Relationship "+id+" starts after it ends"))
		}
	}

	// Part 2 issue 4 (design review M5): a collection whose records
	// directory looks non-empty but loaded zero records is an error.
	for _, collection := range sortedKeys(g.Definitions) {
		if len(g.collection(collection)) > 0 {
			continue
		}
		has, err := hasCandidateEntries(g, collection)
		if err != nil {
			return nil, err
		}
		if !has {
			continue
		}
		dir := g.CollectionDirs[collection]
		issue := newDiagnostic("empty_collection", "error", "", "", "",
			fmt.Sprintf("%s has candidate record files in %s but loaded zero records", collection, dir))
		issue.set("collection", collection)
		issues = append(issues, issue)
	}

	// Part 2 issue 6 (design review M5): warn about an ID present in more
	// than one collection.
	issues = append(issues, ambiguousIDDiagnostics(g)...)

	// Part 2 issue 5 (design review S11): warn when a story's own definition
	// dropped a foreign key or column the starter template declares.
	drift, err := profileDriftDiagnostics(g)
	if err != nil {
		return nil, err
	}
	issues = append(issues, drift...)

	// Intentional deviation from storygrapher/cli.py's original resolution
	// matching (review finding minor #5): Python compared
	// saved.get("proposed_event_id") (None when the key is absent from the
	// diagnostics record) against issue["proposed_event"] (always a string,
	// "" for a diagnostic with no real event — e.g. ambiguous_id,
	// empty_collection, profile_column_removed/weakened). None == "" is
	// False in Python, so a saved resolution had to spell out
	// "proposed_event_id: \"\"" (and "conflicts_with_id: \"\"") explicitly
	// to resolve one of those non-event diagnostics — omitting the field
	// entirely, the natural way to write "not applicable", silently never
	// matched. recordString below returns "" uniformly whether the YAML key
	// is absent, explicit null, or an explicit empty string, so the Go port
	// does not require that boilerplate. This is a deliberate improvement,
	// not an oversight: nothing depends on rejecting an absent field the
	// way Python's stricter identity comparison accidentally did.
	suppressible := map[string]bool{"world_time_reversal": true}
	for _, issue := range issues {
		for _, saved := range g.ordered("diagnostics") {
			if recordString(saved, "code") != issue.Code {
				continue
			}
			if recordString(saved, "proposed_event_id") != issue.getString("proposed_event") {
				continue
			}
			savedConflict := recordString(saved, "conflicts_with_id")
			if savedConflict != issue.getString("conflicts_with") {
				continue
			}
			if recordString(saved, "status") != "resolved" {
				continue
			}
			rationale := recordString(saved, "rationale")
			if rationale == "" {
				continue
			}
			issue.set("resolution", rationale)
			issue.set("diagnostic_id", recordString(saved, "id"))
			if suppressible[issue.Code] {
				issue.set("suppressed", true)
			}
		}
	}

	sort.SliceStable(issues, func(i, j int) bool {
		a, b := issues[i], issues[j]
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.getString("proposed_event") != b.getString("proposed_event") {
			return a.getString("proposed_event") < b.getString("proposed_event")
		}
		return a.getString("entity") < b.getString("entity")
	})
	return issues, nil
}

// HasBlockingErrors reports whether validate's result should exit non-zero:
// any un-suppressed error-severity diagnostic.
func HasBlockingErrors(issues []*Diagnostic) bool {
	for _, issue := range issues {
		if issue.severity() == "error" {
			if suppressed, ok := issue.get("suppressed"); ok {
				if b, _ := suppressed.(bool); b {
					continue
				}
			}
			return true
		}
	}
	return false
}

// isISODate reports whether s is a real calendar date in "YYYY-MM-DD" form.
// Review finding SERIOUS #5: the previous manual digit/range check accepted
// impossible dates like "2018-02-30" (any day 1-31 passed regardless of the
// month) because it never checked a day against its actual month length.
// time.Parse with Go's reference layout rejects those the same way Python's
// datetime.date parsing does.
func isISODate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// hasCandidateEntries reports whether collection's records directory
// contains any file that could plausibly be a record under its own
// record_file.name pattern (review finding SERIOUS #2). It reuses
// globRecords (graph.go) — the same glob the loader (Load) expands the
// pattern with — instead of the previous "any non-hidden file or directory"
// heuristic, which false-positived on the collection's own README.md (e.g.
// the one `ingitdb materialize` writes directly into the records
// directory) and on non-record media files/folders sitting alongside
// records but never matching the pattern's shape at all.
//
// It deliberately does not also require the full record_file.name ->
// regexp match Load() does, nor honour exclude_regex: those can cause a
// file that superficially looks like a record (right pattern shape, right
// extension) to be silently skipped during loading (e.g. a misconfigured
// exclude_regex that matches everything) — that is exactly the case this
// diagnostic exists to surface, so a laxer, glob-only match is used here on
// purpose.
func hasCandidateEntries(g *Graph, collection string) (bool, error) {
	definition := g.Definitions[collection]
	dir := g.CollectionDirs[collection]
	nameTemplate := definition.RecordFile.Name
	if nameTemplate == "" {
		nameTemplate = "{key}.yaml"
	}
	pattern := globPattern(nameTemplate)
	matches, err := globRecords(g.FS, dir, pattern)
	if err != nil {
		return false, err
	}
	for _, recordPath := range matches {
		ext := path.Ext(recordPath)
		if ext != ".yaml" && ext != ".md" {
			continue // not a record file extension: a non-matching media file
		}
		// The collection's own top-level README.md (e.g. what `ingitdb
		// materialize` writes) is documentation, not a candidate record,
		// even though a single-segment "{key}.md" pattern would otherwise
		// glob-match it. Per-record README.md files nested under an item
		// folder ("{key}/README.md" layouts) are unaffected — this only
		// excludes the file sitting directly in the records directory
		// itself, not one one level down.
		if path.Dir(recordPath) == dir && path.Base(recordPath) == "README.md" {
			continue
		}
		return true, nil
	}

	// The glob above only ever looks for files matching the collection's
	// own *declared* record_file.name shape, directly in dir. Round-2
	// review major #1: when a story's records have been physically
	// reorganized into an item-folder layout ("<id>/README.md" or
	// "<id>/record.yaml", the shapes this repository's own artifact
	// categories use — see SKILL.md's "Artifact categories" section) that
	// the collection definition was never updated to declare, that glob
	// finds nothing — silently, even though the layout mismatch is exactly
	// what this diagnostic exists to catch (design review S9). Scan both
	// the records dir and the collection's own base dir (they can differ,
	// and a writer can misplace records directly under either one) one
	// level deep for a plausible item folder or loose record-shaped file,
	// without requiring it to match the declared template at all.
	base := g.CollectionBaseDirs[collection]
	for _, scanDir := range dedupNonEmptyDirs(dir, base) {
		if hasLayoutMismatchCandidates(g.FS, scanDir, dir) {
			return true, nil
		}
	}
	return false, nil
}

// dedupNonEmptyDirs returns dirs with empty strings and duplicates removed,
// preserving order — dir and base are frequently identical
// (record_file.records_dir: '.'), and base is empty for the synthetic
// *Graph literals some tests build without populating CollectionBaseDirs.
func dedupNonEmptyDirs(dirs ...string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(dirs))
	for _, d := range dirs {
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		out = append(out, d)
	}
	return out
}

// hasLayoutMismatchCandidates scans scanDir's immediate entries — not the
// declared record_file.name pattern — for anything that plausibly belongs
// to this collection regardless of whether it matches the definition: a
// loose .yaml/.yml/.md file (other than the collection's own top-level
// README.md, which — like hasCandidateEntries' main glob above — is
// documentation, not a record), or a subdirectory (other than a dotdir or
// the records dir itself, when scanning the base dir) containing its own
// record.yaml or README.md. Like globRecords (graph.go), it never
// distinguishes ReadDir error causes — an absent or unreadable directory
// simply has no candidates — so, also like globRecords, it reports no
// error of its own.
func hasLayoutMismatchCandidates(fsys fs.FS, scanDir, recordsDir string) bool {
	entries, err := fs.ReadDir(fsys, scanDir)
	if err != nil {
		return false // directory absent: no candidates from this branch
	}
	for _, entry := range entries {
		name := entry.Name()
		if len(name) > 0 && name[0] == '.' {
			continue // dotfile/dotdir, e.g. .collection
		}
		entryPath := path.Join(scanDir, name)
		if entry.IsDir() {
			if entryPath == recordsDir {
				continue // scanned separately; don't re-descend into it here
			}
			if hasAnyFile(fsys, entryPath, "record.yaml", "README.md") {
				return true
			}
			continue
		}
		if name == "README.md" {
			continue // the collection's own top-level documentation
		}
		switch path.Ext(name) {
		case ".yaml", ".yml", ".md":
			return true
		}
	}
	return false
}

// hasAnyFile reports whether dir directly contains any of names.
func hasAnyFile(fsys fs.FS, dir string, names ...string) bool {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return false // directory absent/unreadable: nothing to find
	}
	want := map[string]bool{}
	for _, name := range names {
		want[name] = true
	}
	for _, entry := range entries {
		if !entry.IsDir() && want[entry.Name()] {
			return true
		}
	}
	return false
}

// Stats is the new `storygrapher stats` command (Part 2 issue 4): a record
// count per declared collection.
func Stats(g *Graph) map[string]int {
	out := map[string]int{}
	for collection := range g.Definitions {
		out[collection] = len(g.collection(collection))
	}
	return out
}

// ambiguousIDDiagnostics implements Part 2 issue 6 (design review M5): warn
// about every ID present in more than one collection.
func ambiguousIDDiagnostics(g *Graph) []*Diagnostic {
	owners := map[string][]string{}
	for _, collection := range sortedKeys(g.Definitions) {
		for _, id := range g.Order[collection] {
			owners[id] = append(owners[id], collection)
		}
	}
	var issues []*Diagnostic
	for _, id := range sortedKeys(mapToSet(owners)) {
		collections := owners[id]
		if len(collections) < 2 {
			continue
		}
		sorted := append([]string(nil), collections...)
		sort.Strings(sorted)
		// The colliding id is not necessarily an entity — the id could
		// equally belong to chapters, events, or any other collection (see
		// TestAmbiguousIDDiagnostic's own fixture: a chapter id colliding
		// with an entity id). Reusing the generic "entity" field here would
		// mislabel it, so ambiguous_id gets its own "id" field instead
		// (review finding minor #5).
		issue := newDiagnostic("ambiguous_id", "warning", "", "", "",
			fmt.Sprintf("%s is used in more than one collection: %s", id, strings.Join(sorted, ", ")))
		issue.set("id", id)
		issue.set("collections", sorted)
		issues = append(issues, issue)
	}
	return issues
}

func mapToSet(m map[string][]string) map[string]struct{} {
	out := make(map[string]struct{}, len(m))
	for k := range m {
		out[k] = struct{}{}
	}
	return out
}
