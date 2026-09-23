package storygraph

import (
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
}

// RefsResponse is the `storygrapher refs ID` response shape (Part 2 issue 7).
type RefsResponse struct {
	ID         string          `json:"id"`
	References []RefsReference `json:"references"`
}

// Refs ports Part 2 issue 7 (design review "quick hardening"): every record
// whose declared foreign-key field contains id, plus every record whose
// markdown content mentions `collection/id` (inline code) or a relative link
// to collection/id/, for each collection id belongs to.
func Refs(g *Graph, id string) (*RefsResponse, error) {
	var owners []string
	for _, collection := range sortedKeys(g.Definitions) {
		if _, ok := g.collection(collection)[id]; ok {
			owners = append(owners, collection)
		}
	}
	if len(owners) == 0 {
		var pool []candidateEntry
		for _, collection := range sortedKeys(g.Definitions) {
			pool = append(pool, candidatesFromCollection(g.collection(collection))...)
		}
		candidates := rankCandidates(pool, id, 5)
		return nil, &NotFoundError{Kind: "record", Query: id, Candidates: candidates}
	}

	var refs []RefsReference
	for _, collection := range sortedKeys(g.Definitions) {
		def := g.Definitions[collection]
		var fkFields []string
		for field, col := range def.Columns {
			if col.ForeignKey != "" {
				fkFields = append(fkFields, field)
			}
		}
		sort.Strings(fkFields)
		for _, record := range g.ordered(collection) {
			recordID := recordString(record, "id")
			for _, field := range fkFields {
				for _, v := range stringValues(record[field]) {
					if v == id {
						refs = append(refs, RefsReference{Collection: collection, RecordID: recordID, Field: field})
					}
				}
			}
			content, ok := record["content"].(string)
			if !ok || content == "" {
				continue
			}
			for _, owner := range owners {
				inline := "`" + owner + "/" + id + "`"
				link := owner + "/" + id + "/"
				if strings.Contains(content, inline) || strings.Contains(content, link) {
					refs = append(refs, RefsReference{Collection: collection, RecordID: recordID, Field: "content"})
					break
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
		return refs[i].Field < refs[j].Field
	})
	if refs == nil {
		refs = []RefsReference{}
	}
	return &RefsResponse{ID: id, References: refs}, nil
}
