package storygraph

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// resultCollectionOrder is the fixed collection order bounded_context's
// Python original uses for its `result` dict — both the JSON key order of
// the "records" object and the traversal order for --budget and --char-budget
// eviction.
var resultCollectionOrder = []string{
	"entities", "chapters", "relationships", "facts", "events",
	"scenes", "knowledge", "plotlines", "questions",
}

// ContextQuery echoes the resolved query, matching storygrapher/cli.py's
// bounded_context() "query" key order exactly.
type ContextQuery struct {
	IDs          []string `json:"ids"`
	ResolvedIDs  []string `json:"resolved_ids"`
	AtChapter    *string  `json:"at_chapter"`
	Budget       *int     `json:"budget"`
	ContentLimit int      `json:"content_limit"`
	CharBudget   *int     `json:"char_budget"`
}

// ContextRecords is bounded_context()'s "records" object; field order is the
// JSON key order and must match resultCollectionOrder above.
type ContextRecords struct {
	Entities      []Record `json:"entities"`
	Chapters      []Record `json:"chapters"`
	Relationships []Record `json:"relationships"`
	Facts         []Record `json:"facts"`
	Events        []Record `json:"events"`
	Scenes        []Record `json:"scenes"`
	Knowledge     []Record `json:"knowledge"`
	Plotlines     []Record `json:"plotlines"`
	Questions     []Record `json:"questions"`
}

func (r *ContextRecords) get(name string) []Record {
	switch name {
	case "entities":
		return r.Entities
	case "chapters":
		return r.Chapters
	case "relationships":
		return r.Relationships
	case "facts":
		return r.Facts
	case "events":
		return r.Events
	case "scenes":
		return r.Scenes
	case "knowledge":
		return r.Knowledge
	case "plotlines":
		return r.Plotlines
	case "questions":
		return r.Questions
	}
	return nil
}

func (r *ContextRecords) set(name string, records []Record) {
	if records == nil {
		records = []Record{}
	}
	switch name {
	case "entities":
		r.Entities = records
	case "chapters":
		r.Chapters = records
	case "relationships":
		r.Relationships = records
	case "facts":
		r.Facts = records
	case "events":
		r.Events = records
	case "scenes":
		r.Scenes = records
	case "knowledge":
		r.Knowledge = records
	case "plotlines":
		r.Plotlines = records
	case "questions":
		r.Questions = records
	}
}

// ContextMetadata is bounded_context()'s "metadata" object.
// ContentEvictedRecords is a Part 2 issue 3 addition (design review M4/S-6:
// "eviction drops prose before structure") with no Python equivalent.
type ContextMetadata struct {
	TotalRecords                  int `json:"total_records"`
	ReturnedRecords               int `json:"returned_records"`
	TruncatedCount                int `json:"truncated_count"`
	CharacterBudgetOmittedRecords int `json:"character_budget_omitted_records"`
	TruncatedCharCount            int `json:"truncated_char_count"`
	ContentEvictedRecords         int `json:"content_evicted_records"`
}

// ContextResponse is bounded_context()'s full response shape.
type ContextResponse struct {
	Query    ContextQuery    `json:"query"`
	Records  ContextRecords  `json:"records"`
	Metadata ContextMetadata `json:"metadata"`
}

// LegacyContextResponse is context()'s (the older, unwrapped) shape. Nothing
// in the CLI calls it — storygrapher/cli.py's own CLI only ever calls
// bounded_context() — but the Python test suite exercises context()
// directly, so the ported tests need a Go equivalent.
type LegacyContextResponse struct {
	Entities      []Record `json:"entities"`
	Chapters      []Record `json:"chapters"`
	Relationships []Record `json:"relationships"`
	Facts         []Record `json:"facts"`
	Events        []Record `json:"events"`
	Questions     []Record `json:"questions"`
}

// resolveIDs resolves each requested id/alias to an entity ID. Part 2 issue 2
// (design review M5): an id that matches no entity is now an error with
// ranked candidates, and an alias matching more than one entity is an
// AmbiguousError listing every match — Python's original silently kept an
// unresolved value as a bogus "resolved" id (`context Cian nonexistent-id`
// used to exit 0).
func resolveIDs(g *Graph, ids []string) ([]string, error) {
	entities := g.collection("entities")
	aliasIndex := map[string]map[string]bool{}
	for id, e := range entities {
		terms := []string{id}
		if name, ok := e["name"].(string); ok && name != "" {
			terms = append(terms, name)
		}
		terms = append(terms, stringValues(e["aliases"])...)
		for _, term := range terms {
			if term == "" {
				continue
			}
			key := strings.ToLower(term)
			if aliasIndex[key] == nil {
				aliasIndex[key] = map[string]bool{}
			}
			aliasIndex[key][id] = true
		}
	}
	selectedSet := map[string]bool{}
	for _, value := range ids {
		if _, ok := entities[value]; ok {
			selectedSet[value] = true
			continue
		}
		matches := aliasIndex[strings.ToLower(value)]
		switch len(matches) {
		case 0:
			candidates := rankCandidates(candidatesFromCollection(entities), value, 5)
			return nil, &NotFoundError{Kind: "entity", Query: value, Candidates: candidates}
		case 1:
			for id := range matches {
				selectedSet[id] = true
			}
		default:
			names := make([]string, 0, len(matches))
			for id := range matches {
				names = append(names, id)
			}
			return nil, &AmbiguousError{Kind: "entity alias", Query: value, Matches: names}
		}
	}
	selected := make([]string, 0, len(selectedSet))
	for id := range selectedSet {
		selected = append(selected, id)
	}
	sort.Strings(selected)
	return selected, nil
}

func chapterNumber(g *Graph, chapterID string) int {
	ch := g.collection("chapters")[chapterID]
	if n, ok := ch["number"].(int); ok {
		return n
	}
	return -1
}

func atOrBefore(g *Graph, record Record, chapterID *string) bool {
	if chapterID == nil || *chapterID == "" {
		return true
	}
	recordChapter, _ := record["revealed_in_chapter_id"].(string)
	if recordChapter == "" {
		recordChapter, _ = record["chapter_id"].(string)
	}
	if recordChapter == "" {
		if sceneID, ok := record["revealed_in_scene_id"].(string); ok && sceneID != "" {
			scene := g.collection("scenes")[sceneID]
			recordChapter, _ = scene["chapter_id"].(string)
		}
	}
	if recordChapter == "" {
		return false
	}
	return chapterNumber(g, recordChapter) <= chapterNumber(g, *chapterID)
}

func readerVisible(g *Graph, record Record, chapterID *string) bool {
	if chapterID == nil || *chapterID == "" {
		return true
	}
	status, _ := record["status"].(string)
	if status == "rejected" || status == "deprecated" {
		return false
	}
	hasRevealPoint := recordString(record, "revealed_in_chapter_id") != "" || recordString(record, "revealed_in_scene_id") != ""
	return hasRevealPoint && atOrBefore(g, record, chapterID)
}

func recordString(record Record, key string) string {
	s, _ := record[key].(string)
	return s
}

func cloneRecord(r Record) Record {
	out := make(Record, len(r))
	for k, v := range r {
		out[k] = v
	}
	return out
}

// BoundedContext ports storygrapher/cli.py's bounded_context(): a stable,
// alias-aware one-hop neighborhood with truncation metadata.
func BoundedContext(g *Graph, ids []string, chapterID *string, budget *int, contentLimit int, charBudget *int) (*ContextResponse, error) {
	selected, err := resolveIDs(g, ids)
	if err != nil {
		return nil, err
	}
	if chapterID != nil && *chapterID != "" {
		if _, ok := g.collection("chapters")[*chapterID]; !ok {
			return nil, fmt.Errorf("chapter not found: %s", *chapterID)
		}
	}
	selectedSet := stringSet(selected)

	// Every collection starts as an empty (non-nil) slice so it always
	// marshals as JSON "[]", matching Python's dict-of-lists — a nil Go
	// slice would marshal as "null" instead, and would also throw off
	// --char-budget's length accounting (see MarshalCompact usage below).
	records := ContextRecords{
		Entities: []Record{}, Chapters: []Record{}, Relationships: []Record{},
		Facts: []Record{}, Events: []Record{}, Scenes: []Record{},
		Knowledge: []Record{}, Plotlines: []Record{}, Questions: []Record{},
	}

	for _, r := range g.collection("relationships") {
		if (selectedSet[recordString(r, "subject_id")] || selectedSet[recordString(r, "object_id")]) && readerVisible(g, r, chapterID) {
			records.Relationships = append(records.Relationships, r)
		}
	}
	for _, e := range g.collection("events") {
		actor := selectedSet[recordString(e, "actor_id")]
		target := selectedSet[recordString(e, "target_id")]
		participant := false
		for _, p := range stringValues(e["participant_ids"]) {
			if selectedSet[p] {
				participant = true
				break
			}
		}
		if (actor || target || participant) && atOrBefore(g, e, chapterID) {
			records.Events = append(records.Events, e)
		}
	}
	visibleEvents := map[string]bool{}
	for _, e := range records.Events {
		visibleEvents[recordString(e, "id")] = true
	}
	for _, f := range g.collection("facts") {
		if (selectedSet[recordString(f, "subject_id")] || selectedSet[recordString(f, "value")]) && readerVisible(g, f, chapterID) {
			records.Facts = append(records.Facts, f)
		}
	}
	for _, q := range g.collection("questions") {
		status := recordString(q, "status")
		if selectedSet[recordString(q, "related_id")] && status != "resolved" && status != "rejected" && readerVisible(g, q, chapterID) {
			records.Questions = append(records.Questions, q)
		}
	}
	adjacent := map[string]bool{}
	for id := range selectedSet {
		adjacent[id] = true
	}
	for _, r := range records.Relationships {
		adjacent[recordString(r, "subject_id")] = true
		adjacent[recordString(r, "object_id")] = true
	}
	for id, e := range g.collection("entities") {
		if adjacent[id] {
			records.Entities = append(records.Entities, e)
		}
	}
	chapterIDs := map[string]bool{}
	for _, e := range records.Events {
		if cid := recordString(e, "chapter_id"); cid != "" {
			chapterIDs[cid] = true
		}
	}
	for _, s := range g.collection("scenes") {
		if !atOrBefore(g, s, chapterID) {
			continue
		}
		inChapter := chapterIDs[recordString(s, "chapter_id")]
		isPOV := selectedSet[recordString(s, "pov_id")]
		hasEntity := false
		for _, e := range stringValues(s["entity_ids"]) {
			if selectedSet[e] {
				hasEntity = true
				break
			}
		}
		if inChapter || isPOV || hasEntity {
			records.Scenes = append(records.Scenes, s)
		}
	}
	for _, s := range records.Scenes {
		if cid := recordString(s, "chapter_id"); cid != "" {
			chapterIDs[cid] = true
		}
	}
	factIDs := map[string]bool{}
	for _, f := range records.Facts {
		factIDs[recordString(f, "id")] = true
	}
	for _, k := range g.collection("knowledge") {
		if !readerVisible(g, k, chapterID) {
			continue
		}
		if chapterID != nil && *chapterID != "" {
			fact := g.collection("facts")[recordString(k, "fact_id")]
			status := recordString(fact, "status")
			if status == "rejected" || status == "deprecated" {
				continue
			}
		}
		if selectedSet[recordString(k, "knower_id")] || factIDs[recordString(k, "fact_id")] {
			records.Knowledge = append(records.Knowledge, k)
		}
	}
	plotlineIDs := map[string]bool{}
	for _, e := range records.Events {
		for _, pid := range stringValues(e["plotline_ids"]) {
			plotlineIDs[pid] = true
		}
	}
	for _, p := range g.collection("plotlines") {
		hasEntity := false
		for _, e := range stringValues(p["entity_ids"]) {
			if selectedSet[e] {
				hasEntity = true
				break
			}
		}
		if (plotlineIDs[recordString(p, "id")] || hasEntity) && readerVisible(g, p, chapterID) {
			records.Plotlines = append(records.Plotlines, p)
		}
	}
	for _, c := range g.collection("chapters") {
		if chapterIDs[recordString(c, "id")] {
			records.Chapters = append(records.Chapters, c)
		}
	}

	// Context is a projection; clone before mutating so eviction/truncation
	// never touches the loaded graph.
	for _, name := range resultCollectionOrder {
		cloned := make([]Record, len(records.get(name)))
		for i, r := range records.get(name) {
			cloned[i] = cloneRecord(r)
		}
		records.set(name, cloned)
	}

	if chapterID != nil && *chapterID != "" {
		reduced := make([]Record, len(records.Entities))
		for i, e := range records.Entities {
			r := Record{}
			for _, key := range []string{"id", "kind", "name", "aliases"} {
				if v, ok := e[key]; ok {
					r[key] = v
				}
			}
			reduced[i] = r
		}
		records.Entities = reduced
	}

	for _, name := range resultCollectionOrder {
		list := records.get(name)
		sort.Slice(list, func(i, j int) bool { return recordString(list[i], "id") < recordString(list[j], "id") })
	}

	type ordered struct {
		collection string
		record     Record
	}
	var orderedRecords []ordered
	for _, name := range resultCollectionOrder {
		for _, r := range records.get(name) {
			orderedRecords = append(orderedRecords, ordered{name, r})
		}
	}
	total := len(orderedRecords)

	if budget != nil {
		if *budget < 0 {
			return nil, fmt.Errorf("budget must be non-negative")
		}
		allowed := map[string]bool{}
		for i, item := range orderedRecords {
			if i >= *budget {
				break
			}
			allowed[item.collection+"\x00"+recordString(item.record, "id")] = true
		}
		for _, name := range resultCollectionOrder {
			list := records.get(name)
			var kept []Record
			for _, r := range list {
				if allowed[name+"\x00"+recordString(r, "id")] {
					kept = append(kept, r)
				}
			}
			records.set(name, kept)
		}
	}

	if contentLimit < 0 {
		return nil, fmt.Errorf("content limit must be non-negative")
	}
	truncatedChars := 0
	for _, name := range resultCollectionOrder {
		for _, r := range records.get(name) {
			content, ok := r["content"].(string)
			if !ok {
				continue
			}
			runes := []rune(content)
			if len(runes) > contentLimit {
				overflow := len(runes) - contentLimit
				truncatedChars += overflow
				r["content"] = string(runes[:contentLimit])
				r["content_truncated_chars"] = overflow
			}
		}
	}

	charOmitted := 0

	returned := func() int {
		n := 0
		for _, name := range resultCollectionOrder {
			n += len(records.get(name))
		}
		return n
	}

	// contentEvicted counts records currently in the response with
	// content_evicted set — computed fresh each time, never tracked as a
	// running counter, so it can never drift out of sync with restoration
	// (below) or with a record being dropped out of the response entirely.
	contentEvicted := func() int {
		n := 0
		for _, name := range resultCollectionOrder {
			for _, r := range records.get(name) {
				if v, ok := r["content_evicted"].(bool); ok && v {
					n++
				}
			}
		}
		return n
	}

	buildResponse := func() *ContextResponse {
		return &ContextResponse{
			Query: ContextQuery{
				IDs: ids, ResolvedIDs: selected, AtChapter: chapterID,
				Budget: budget, ContentLimit: contentLimit, CharBudget: charBudget,
			},
			Records: records,
			Metadata: ContextMetadata{
				TotalRecords: total, ReturnedRecords: returned(),
				TruncatedCount:                total - returned(),
				CharacterBudgetOmittedRecords: charOmitted,
				TruncatedCharCount:            truncatedChars,
				ContentEvictedRecords:         contentEvicted(),
			},
		}
	}

	if charBudget != nil {
		if *charBudget < 0 {
			return nil, fmt.Errorf("character budget must be non-negative")
		}

		// Prove records encodes cleanly exactly once, up front — the only
		// mutations the eviction logic below ever makes are setting content
		// to a string, adding/removing a content_evicted bool, and
		// truncating slices, none of which can newly break encoding a
		// record set that already encoded cleanly. So this is the one
		// charLen call in this block whose error is real and checked;
		// every repeated length check after this point uses lengthOf,
		// which cannot fail (see its doc comment).
		if _, err := charLen(buildResponse()); err != nil {
			return nil, err
		}

		// Part 2 issue 3 (design review "eviction drops prose before
		// structure"): first strip `content` from records, one at a time, in
		// the exact order full-record eviction below would visit them
		// (reversed collection order, highest id first within a collection —
		// the same sequence repeated list.pop() on a reversed dict would
		// produce), before dropping any whole record.
		//
		// Blanking content and adding `content_evicted: true` only helps when
		// the stripped content was longer than that marker costs to add; a
		// short `content` field can make the response *grow*. So each strip
		// is provisional: measure before and after, and revert immediately if
		// it didn't shrink the response (review finding #1). evictedContents
		// remembers the original text so it can be restored later if dropping
		// whole records (below) freed up enough room.
		type evictedContent struct {
			record   Record
			original string
		}
		var evictedContents []evictedContent

		var popOrder []Record
		for _, name := range reversedNames(resultCollectionOrder) {
			list := records.get(name)
			for i := len(list) - 1; i >= 0; i-- {
				popOrder = append(popOrder, list[i])
			}
		}
		for _, r := range popOrder {
			length := lengthOf(buildResponse())
			if length <= *charBudget {
				break
			}
			content, ok := r["content"].(string)
			if !ok || content == "" {
				continue
			}
			r["content"] = ""
			r["content_evicted"] = true
			newLength := lengthOf(buildResponse())
			if newLength >= length {
				// Stripping this one didn't help (or made it worse, e.g. a
				// one-word content shorter than the marker) — revert and
				// leave it for whole-record eviction below instead.
				r["content"] = content
				delete(r, "content_evicted")
				continue
			}
			evictedContents = append(evictedContents, evictedContent{r, content})
		}

		for {
			length := lengthOf(buildResponse())
			if length <= *charBudget {
				break
			}
			name := lastNonEmptyCollection(records)
			if name == "" {
				return nil, fmt.Errorf("character budget too small; minimum is %d", length)
			}
			list := records.get(name)
			records.set(name, list[:len(list)-1])
			charOmitted++
		}

		// Review finding #1: dropping whole records above may have freed
		// enough room that some earlier content-eviction was unnecessary.
		// Restore in forward response order — the reverse of the stripping
		// loop above, which walked popOrder (reverse response order) and
		// appended to evictedContents as it went, so evictedContents' last
		// entry is the record stripped last (most recently evicted), and it
		// is also the earliest record in response order. Round-2 review
		// item #10 caught this comment previously claiming the opposite
		// ("earliest-considered records first" — backwards: the
		// earliest-considered record during stripping, popOrder[0], is
		// actually the *latest* in response order and gets restored last
		// here, not first). A record already dropped from the response
		// entirely is harmless to "restore" here — the mutation just never
		// reaches the output.
		for i := len(evictedContents) - 1; i >= 0; i-- {
			e := evictedContents[i]
			e.record["content"] = e.original
			delete(e.record, "content_evicted")
			length := lengthOf(buildResponse())
			if length > *charBudget {
				e.record["content"] = ""
				e.record["content_evicted"] = true
			}
		}
	}

	return buildResponse(), nil
}

// lengthOf is charLen without its error return, for the repeated internal
// length checks inside BoundedContext's char-budget eviction. charLen can
// only fail to encode a *ContextResponse when it holds a value
// encoding/json cannot marshal (a channel, a func, a cyclic reference, a
// NaN/Inf float); a Record only ever holds YAML-decoded data plus this
// package's own string/bool/int additions (content, content_evicted,
// content_truncated_chars — never any of those types), and BoundedContext
// already confirmed via one real, error-checked charLen call that the exact
// same records value encodes cleanly before ever calling lengthOf. So this
// cannot newly fail from there on, and is not a branch worth carrying (and
// leaving untested) at every one of its call sites.
func lengthOf(v any) int {
	n, _ := charLen(v)
	return n
}

func reversedNames(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[len(names)-1-i] = n
	}
	return out
}

func lastNonEmptyCollection(records ContextRecords) string {
	for _, name := range reversedNames(resultCollectionOrder) {
		if len(records.get(name)) > 0 {
			return name
		}
	}
	return ""
}

// Context ports storygrapher/cli.py's context(): the legacy, unwrapped
// result shape. No Python code path in the CLI calls it (only the CLI's
// `context` command, which is bounded_context()); it exists here only
// because the ported Python test suite exercises it directly.
func Context(g *Graph, ids []string) (*LegacyContextResponse, error) {
	resp, err := BoundedContext(g, ids, nil, nil, math.MaxInt32, nil)
	if err != nil {
		return nil, err
	}
	return &LegacyContextResponse{
		Entities: resp.Records.Entities, Chapters: resp.Records.Chapters,
		Relationships: resp.Records.Relationships, Facts: resp.Records.Facts,
		Events: resp.Records.Events, Questions: resp.Records.Questions,
	}, nil
}
