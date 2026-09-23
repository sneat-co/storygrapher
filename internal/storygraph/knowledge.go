package storygraph

import "sort"

// KnowledgeItem is one entry of world_knowledge()'s "knowledge" list.
type KnowledgeItem struct {
	KnowledgeID       string  `json:"knowledge_id"`
	FactID            *string `json:"fact_id"`
	State             string  `json:"state"`
	Status            *string `json:"status"`
	Source            *string `json:"source"`
	FactStatus        *string `json:"fact_status"`
	AcquiredInEventID *string `json:"acquired_in_event_id"`
}

// WorldKnowledgeResponse is world_knowledge()'s response shape.
type WorldKnowledgeResponse struct {
	CharacterID    string          `json:"character_id"`
	AtWorldEventID string          `json:"at_world_event_id"`
	Knowledge      []KnowledgeItem `json:"knowledge"`
}

func optionalString(record Record, key string) *string {
	if v, ok := record[key].(string); ok {
		return &v
	}
	return nil
}

// WorldKnowledge ports storygrapher/cli.py's world_knowledge(): compares
// explicit acquisition dates with an event, never inferring same-day order.
// Part 2 issue 2: an unknown character or event is now a NotFoundError with
// candidates.
func WorldKnowledge(g *Graph, characterID, eventID string) (*WorldKnowledgeResponse, error) {
	entities := g.collection("entities")
	if _, ok := entities[characterID]; !ok {
		candidates := rankCandidates(candidatesFromCollection(entities), characterID, 5)
		return nil, &NotFoundError{Kind: "entity", Query: characterID, Candidates: candidates}
	}
	events := g.collection("events")
	atEvent, ok := events[eventID]
	if !ok {
		candidates := rankCandidates(candidatesFromCollection(events), eventID, 5)
		return nil, &NotFoundError{Kind: "event", Query: eventID, Candidates: candidates}
	}
	queriedAt := recordString(atEvent, "world_at")

	facts := g.collection("facts")
	var results []KnowledgeItem
	for _, record := range g.ordered("knowledge") {
		if recordString(record, "knower_id") != characterID {
			continue
		}
		status := recordString(record, "status")
		if status == "rejected" || status == "deprecated" {
			continue
		}
		fact := facts[recordString(record, "fact_id")]
		factStatus := recordString(fact, "status")
		if factStatus == "rejected" || factStatus == "deprecated" {
			continue
		}
		acquired := events[recordString(record, "acquired_in_event_id")]
		acquiredAt := recordString(acquired, "world_at")
		var state string
		switch {
		case acquiredAt == "" || queriedAt == "" || acquiredAt == queriedAt:
			state = "unknown"
		case acquiredAt < queriedAt:
			state = "known"
		default:
			state = "not_yet_known"
		}
		results = append(results, KnowledgeItem{
			KnowledgeID:       recordString(record, "id"),
			FactID:            optionalString(record, "fact_id"),
			State:             state,
			Status:            optionalString(record, "status"),
			Source:            optionalString(record, "source"),
			FactStatus:        optionalString(fact, "status"),
			AcquiredInEventID: optionalString(record, "acquired_in_event_id"),
		})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].KnowledgeID < results[j].KnowledgeID })
	if results == nil {
		results = []KnowledgeItem{}
	}
	return &WorldKnowledgeResponse{CharacterID: characterID, AtWorldEventID: eventID, Knowledge: results}, nil
}
