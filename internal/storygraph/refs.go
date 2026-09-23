package storygraph

import (
	"regexp"
	"sort"
	"strings"
)

// RefsReference is one reverse reference to a queried ID: either a declared
// foreign-key field naming it, or its owning collection/ID mentioned in
// another record's content.
type RefsReference struct {
	Collection string `json:"collection"`
	RecordID   string `json:"record_id"`
	Field      string `json:"field"` // a column name, or the literal "content"
	// TargetCollection is the specific collection the reference points at
	// (review finding SERIOUS #3). An ID can exist in more than one
	// collection; this says which one this particular reference means,
	// rather than leaving it implicit.
	TargetCollection string `json:"target_collection"`
}

// RefsResponse is the `storygrapher refs ID` response shape (Part 2 issue 7).
type RefsResponse struct {
	ID         string          `json:"id"`
	References []RefsReference `json:"references"`
}

// Refs ports Part 2 issue 7 (design review "quick hardening"): every record
// whose declared foreign-key field contains id, plus every record whose
// content mentions the collection-directory/id path (inline code, or a
// relative link into it), for each collection id belongs to.
//
// query may be a bare ID ("cheesecake") or a typed "collection/id" ID
// (review finding SERIOUS #3, e.g. "entities/protagonist") to disambiguate
// an ID that exists in more than one collection.
func Refs(g *Graph, query string) (*RefsResponse, error) {
	typedCollection, plainID := splitTypedID(g, query)

	var owners []string
	if typedCollection != "" {
		if _, ok := g.collection(typedCollection)[plainID]; ok {
			owners = []string{typedCollection}
		}
	} else {
		for _, collection := range sortedKeys(g.Definitions) {
			if _, ok := g.collection(collection)[plainID]; ok {
				owners = append(owners, collection)
			}
		}
	}

	if len(owners) == 0 {
		searchCollections := sortedKeys(g.Definitions)
		if typedCollection != "" {
			searchCollections = []string{typedCollection}
		}
		candidates := rankCandidates(dedupedCandidates(g, searchCollections), plainID, 5)
		return nil, &NotFoundError{Kind: "record", Query: query, Candidates: candidates}
	}

	mentionPaths := map[string][]string{} // owner collection -> candidate "dir/id" mention paths
	for _, owner := range owners {
		mentionPaths[owner] = mentionPathCandidates(g, owner, plainID)
	}
	ownerSet := stringSet(owners)

	var refs []RefsReference
	for _, collection := range sortedKeys(g.Definitions) {
		def := g.Definitions[collection]
		// Review finding SERIOUS #3: only count a foreign-key field's match
		// as a reference to plainID when that field's declared foreign_key
		// is one of the ID's actual owning collections — otherwise a field
		// pointing at, say, "chapters" would false-positive on an entity
		// that happens to share an ID string with some chapter.
		var fkFields []string
		for field, col := range def.Columns {
			if col.ForeignKey != "" && ownerSet[col.ForeignKey] {
				fkFields = append(fkFields, field)
			}
		}
		sort.Strings(fkFields)
		for _, record := range g.ordered(collection) {
			recordID := recordString(record, "id")
			for _, field := range fkFields {
				target := def.Columns[field].ForeignKey
				for _, v := range stringValues(record[field]) {
					if v == plainID {
						refs = append(refs, RefsReference{Collection: collection, RecordID: recordID, Field: field, TargetCollection: target})
					}
				}
			}
			content, ok := record["content"].(string)
			if !ok || content == "" {
				continue
			}
			for _, owner := range owners {
				if collection == owner && recordID == plainID {
					continue // never a reference to itself
				}
				if mentionsAnyPath(content, mentionPaths[owner]) {
					refs = append(refs, RefsReference{Collection: collection, RecordID: recordID, Field: "content", TargetCollection: owner})
				}
			}
		}
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i].Collection != refs[j].Collection {
			return refs[i].Collection < refs[j].Collection
		}
		if refs[i].RecordID != refs[j].RecordID {
			return refs[i].RecordID < refs[j].RecordID
		}
		if refs[i].Field != refs[j].Field {
			return refs[i].Field < refs[j].Field
		}
		return refs[i].TargetCollection < refs[j].TargetCollection
	})
	if refs == nil {
		refs = []RefsReference{}
	}
	return &RefsResponse{ID: plainID, References: refs}, nil
}

// splitTypedID recognizes a "collection/id" query (review finding SERIOUS
// #3) — collection names never contain "/" (root-collections.yaml keys use
// "." for nesting, e.g. "artifacts.food"), so a "/"-separated prefix
// unambiguously identifies a typed collection, when that prefix actually
// names one. Round-2 review finding #4: an author is at least as likely to
// type the directory form ("artifacts/food/cheesecake", the same shape
// mentionPathCandidates' base-dir candidate uses) as the declared dotted
// name ("artifacts.food/cheesecake") — accept either. Ties are broken by
// preferring the longest matching prefix, so a nested collection's own
// directory ("artifacts/food") wins over a shorter sibling's ("artifacts",
// if one existed) rather than an arbitrary map-iteration order. Anything
// that matches no collection's name or directory is treated as a bare id.
func splitTypedID(g *Graph, query string) (collection, id string) {
	bestPrefix, bestCollection := "", ""
	for _, name := range sortedKeys(g.Definitions) {
		for _, prefix := range []string{name, g.CollectionBaseDirs[name]} {
			if prefix == "" || len(prefix) <= len(bestPrefix) {
				continue
			}
			if rest, ok := strings.CutPrefix(query, prefix+"/"); ok && rest != "" {
				bestPrefix, bestCollection = prefix, name
			}
		}
	}
	if bestCollection == "" {
		return "", query
	}
	return bestCollection, query[len(bestPrefix)+1:]
}

// mentionPathCandidates returns the "collection-directory/id" path shapes
// (review finding SERIOUS #3) authors plausibly write in inline code or a
// relative link into a record — e.g. "artifacts/food/cheesecake". Round-2
// review finding #3: a single Graph.CollectionBaseDirs-only shape missed
// real links. Four shapes are checked, most to least literal:
//
//   - base dir + id, e.g. "data/entities/alice" — the original shape, built
//     from Graph.CollectionBaseDirs (the collection's root-collections.yaml
//     path), not the collection's declared name (which for a nested
//     collection like "artifacts.food" uses "." where the directory, and
//     what authors actually write, uses "/").
//   - records dir + id, e.g. "data/entities/$records/alice" — adds
//     record_file.records_dir (the "$records" inGitDB storage convention).
//     It is invisible to a record's public identity, but a relative link
//     resolved from elsewhere in the tree walks through it on disk, and
//     authors sometimes copy that literal resolved path rather than the
//     collection's public one.
//   - both of the above with a shared leading project-specific path segment
//     stripped, e.g. "entities/alice" and "entities/$records/alice" — a
//     relative link written from another record under that same shared
//     prefix (e.g. "../../entities/$records/alice.md" from a chapter two
//     levels under "data/") never repeats it. Only added when there is a
//     segment to strip (a starter-template project with collections
//     declared at the repository root has none).
func mentionPathCandidates(g *Graph, collection, id string) []string {
	base := g.CollectionBaseDirs[collection]
	dir := g.CollectionDirs[collection]
	seen := map[string]bool{}
	var out []string
	add := func(prefix string) {
		if prefix == "" {
			return
		}
		p := prefix + "/" + id
		if seen[p] {
			return
		}
		seen[p] = true
		out = append(out, p)
	}
	add(base)
	add(dir)
	add(stripFirstSegment(base))
	add(stripFirstSegment(dir))
	return out
}

// stripFirstSegment removes p's first "/"-separated path segment, or
// returns "" when p has none to strip (a single-segment base/records dir —
// no shared project prefix to strip).
func stripFirstSegment(p string) string {
	idx := strings.Index(p, "/")
	if idx < 0 {
		return ""
	}
	return p[idx+1:]
}

// mentionsAnyPath reports whether content mentions any of paths (see
// mentionsPath).
func mentionsAnyPath(content string, paths []string) bool {
	for _, p := range paths {
		if mentionsPath(content, p) {
			return true
		}
	}
	return false
}

// mentionsPath reports whether content contains mentionPath as a path
// component: preceded by the start of the string or a non-identifier
// character, and followed by "/" (item-folder link), "." (flat-layout link
// extension), a closing bracket/quote/backtick (inline code or markdown
// link), whitespace, or the end of the string. This is deliberately laxer
// than requiring an exact link target match — the leading "../../" prefix
// depth of a relative link varies by the mentioning record's own depth in
// the tree — while still avoiding "alice" false-matching inside "alice2".
func mentionsPath(content, mentionPath string) bool {
	pattern := `(?:^|[^A-Za-z0-9_-])` + regexp.QuoteMeta(mentionPath) + "(?:[/.)`\"']|\\s|$)"
	return regexp.MustCompile(pattern).MatchString(content)
}

// dedupedCandidates pools candidate entries across collections, merging
// entries that share an ID (review finding SERIOUS #3: an ID that exists in
// more than one collection used to show up twice in the "not found"
// candidate list with identical text).
func dedupedCandidates(g *Graph, collections []string) []candidateEntry {
	byID := map[string]*candidateEntry{}
	var order []string
	for _, collection := range collections {
		for _, entry := range candidatesFromCollection(g.collection(collection)) {
			existing, ok := byID[entry.ID]
			if !ok {
				e := entry
				byID[entry.ID] = &e
				order = append(order, entry.ID)
				continue
			}
			existing.Terms = append(existing.Terms, entry.Terms...)
			if existing.Name == "" {
				existing.Name = entry.Name
			}
		}
	}
	sort.Strings(order)
	out := make([]candidateEntry, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	return out
}
