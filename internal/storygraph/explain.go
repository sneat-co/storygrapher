package storygraph

import (
	"fmt"
	"strings"
)

// ExplainSource is explain()'s "source" object: only the keys the record
// actually sets, in this fixed order — porting the Python original's dict
// comprehension over ("source", "source_kind", "source_ref").
type ExplainSource struct {
	Source     *string `json:"source,omitempty"`
	SourceKind *string `json:"source_kind,omitempty"`
	SourceRef  *string `json:"source_ref,omitempty"`
}

// ExplainResponse is explain()'s response shape.
type ExplainResponse struct {
	Record      string        `json:"record"`
	Source      ExplainSource `json:"source"`
	DerivedFrom []string      `json:"derived_from"`
}

// Explain ports storygrapher/cli.py's explain(): recorded provenance for a
// fact or event. Part 2 issue 2 (design review M5): a missing record is now
// a NotFoundError carrying up to 5 ranked candidates, instead of a bare
// ValueError.
func Explain(g *Graph, reference string) (*ExplainResponse, error) {
	idx := strings.Index(reference, "/")
	if idx < 0 {
		return nil, fmt.Errorf("record must be COLLECTION/ID")
	}
	collection, id := reference[:idx], reference[idx+1:]
	if collection != "facts" && collection != "events" {
		return nil, fmt.Errorf("explain supports facts/ID or events/ID")
	}
	records := g.collection(collection)
	record, ok := records[id]
	if !ok {
		candidates := rankCandidates(candidatesFromCollection(records), id, 5)
		return nil, &NotFoundError{Kind: collection + " record", Query: reference, Candidates: candidates}
	}
	var source ExplainSource
	if v, ok := record["source"].(string); ok {
		source.Source = &v
	}
	if v, ok := record["source_kind"].(string); ok {
		source.SourceKind = &v
	}
	if v, ok := record["source_ref"].(string); ok {
		source.SourceRef = &v
	}
	// stringValues always returns a non-nil (possibly empty) slice — see its
	// make([]string, 0, ...) — so there is no nil case to normalize here.
	derived := stringValues(record["derived_from"])
	return &ExplainResponse{Record: reference, Source: source, DerivedFrom: derived}, nil
}
