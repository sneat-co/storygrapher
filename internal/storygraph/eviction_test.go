package storygraph

// Regression tests for the adversarial review of PR #10's char-budget
// eviction (review finding SERIOUS #1): stripping short content used to be
// able to make the response *grow* (the `content_evicted: true` marker costs
// more than a one-word content field saves), and content stripped to make
// room was never given back after a whole-record drop freed up more than
// enough space on its own.

import (
	"path/filepath"
	"testing"
)

// buildEvictionFixture is a minimal synthetic project (no chapters/events
// needed — querying entities by their own IDs selects them directly) with
// one short-content entity and three same-length long-content entities, so
// the eviction order (highest id first) and the resulting savings are
// predictable: querying ["a","b","c","d"] visits content in the order
// d, c, b, a.
func buildEvictionFixture(t *testing.T) *Graph {
	t.Helper()
	root := t.TempDir()
	project := filepath.Join(root, "story")
	writeFile(t, filepath.Join(project, ".ingitdb", "root-collections.yaml"), "entities: entities\n")
	writeFile(t, filepath.Join(project, "entities", ".collection", "definition.yaml"), `columns:
  kind:
    type: string
    required: true
  name:
    type: string
    required: true
  content:
    type: string
    required: false
`)
	long := repeatX(60)
	for _, e := range []struct{ id, content string }{
		{"a", "y"}, // shorter than the content_evicted marker: must never be stripped
		{"b", long}, {"c", long}, {"d", long},
	} {
		writeFile(t, filepath.Join(project, "entities", "$records", e.id+".yaml"),
			"kind: thing\nname: "+e.id+"\ncontent: '"+e.content+"'\n")
	}
	g, err := Load(project)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func contentEvictedIDs(t *testing.T, resp *ContextResponse) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, e := range resp.Records.Entities {
		if v, ok := e["content_evicted"].(bool); ok && v {
			out[recordString(e, "id")] = true
		}
	}
	return out
}

// Review finding #1a: a content field shorter than what the content_evicted
// marker costs must never be stripped — stripping it would grow, not shrink,
// the response.
func TestCharBudgetNeverEvictsContentThatWouldNotHelp(t *testing.T) {
	g := buildEvictionFixture(t)
	full, err := BoundedContext(g, []string{"a", "b", "c", "d"}, nil, nil, 2000, nil)
	if err != nil {
		t.Fatal(err)
	}
	fullLen, err := charLen(full)
	if err != nil {
		t.Fatal(err)
	}

	// Sweep a wide range of budgets, from barely-under to very tight. "a"'s
	// one-character content must never be stripped at any of them: it can
	// only ever be reached by content eviction once every longer content
	// field has already failed to free enough room, and by then stripping
	// "a" specifically would not help either.
	for budget := fullLen - 1; budget > 40; budget -= 7 {
		b := budget
		resp, err := BoundedContext(g, []string{"a", "b", "c", "d"}, nil, nil, 2000, &b)
		if err != nil {
			continue // "budget too small" once nothing more can be dropped
		}
		for _, e := range resp.Records.Entities {
			if recordString(e, "id") == "a" && e["content_evicted"] != nil {
				t.Fatalf("budget=%d: content_evicted must never be set on the 1-char record, got %+v", b, e)
			}
		}
	}
}

// Review finding #1b: once a whole-record drop frees more room than a
// content strip ever could, previously-evicted content must be restored
// (forward order: the earlier-id records get their content back first)
// rather than staying blanked for no reason.
func TestCharBudgetRestoresContentAfterRecordDrop(t *testing.T) {
	g := buildEvictionFixture(t)
	full, err := BoundedContext(g, []string{"a", "b", "c", "d"}, nil, nil, 2000, nil)
	if err != nil {
		t.Fatal(err)
	}
	fullLen, err := charLen(full)
	if err != nil {
		t.Fatal(err)
	}

	// Find a budget that (a) forces at least one whole record to be dropped,
	// and (b) leaves the response with room to spare (proving some evicted
	// content got restored rather than left blanked) — search a range
	// instead of hand-computing exact struct overhead.
	found := false
	for budget := fullLen - 50; budget > 60; budget-- {
		b := budget
		resp, err := BoundedContext(g, []string{"a", "b", "c", "d"}, nil, nil, 2000, &b)
		if err != nil {
			continue
		}
		if len(resp.Records.Entities) == 4 {
			continue // no record dropped yet at this budget
		}
		respLen, err := charLen(resp)
		if err != nil {
			t.Fatal(err)
		}
		slack := b - respLen
		if slack < 25 {
			continue // not enough freed room to prove restoration happened
		}
		evicted := contentEvictedIDs(t, resp)
		remaining := ids(resp.Records.Entities)
		restoredSomething := false
		for id := range remaining {
			if id != "a" && !evicted[id] {
				restoredSomething = true
			}
		}
		if !restoredSomething {
			continue
		}
		found = true
		t.Logf("budget=%d dropped=%d respLen=%d slack=%d evicted=%v remaining=%v",
			b, 4-len(resp.Records.Entities), respLen, slack, evicted, remaining)
		if respLen > b {
			t.Fatalf("response exceeds its own budget: %d > %d", respLen, b)
		}
		break
	}
	if !found {
		t.Fatalf("no budget in the swept range dropped a record with room to spare for restored content — the restoration path was never exercised")
	}
}
