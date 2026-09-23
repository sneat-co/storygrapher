package storygraph

import (
	"fmt"
	"sort"
	"strings"
)

// Part 2 issue 2 (design review M5): an unknown or ambiguous ID is now an
// error with candidates, instead of silently resolving to nothing (today
// `context Cian nonexistent-id` exits 0).

// NotFoundError is returned when a queried ID does not resolve to any
// record. It carries up to 5 ranked candidate IDs for the CLI to print.
type NotFoundError struct {
	Kind       string // e.g. "entity", "facts/events record", "event"
	Query      string
	Candidates []string
}

func (e *NotFoundError) Error() string {
	if len(e.Candidates) == 0 {
		return fmt.Sprintf("%s not found: %s", e.Kind, e.Query)
	}
	return fmt.Sprintf("%s not found: %s (candidates: %s)", e.Kind, e.Query, strings.Join(e.Candidates, ", "))
}

// AmbiguousError is returned when a queried alias matches more than one
// record.
type AmbiguousError struct {
	Kind    string
	Query   string
	Matches []string
}

func (e *AmbiguousError) Error() string {
	sorted := append([]string(nil), e.Matches...)
	sort.Strings(sorted)
	return fmt.Sprintf("ambiguous %s: %s (matches: %s)", e.Kind, e.Query, strings.Join(sorted, ", "))
}

// candidateEntry is one searchable record for candidate ranking: its ID plus
// any name-like text (entity name, record title, aliases).
type candidateEntry struct {
	ID    string
	Terms []string // id + name/title + aliases, for matching
}

func candidatesFromCollection(records map[string]Record) []candidateEntry {
	entries := make([]candidateEntry, 0, len(records))
	for id, record := range records {
		terms := []string{id}
		if name, ok := record["name"].(string); ok && name != "" {
			terms = append(terms, name)
		}
		if title, ok := record["title"].(string); ok && title != "" {
			terms = append(terms, title)
		}
		terms = append(terms, stringValues(record["aliases"])...)
		entries = append(entries, candidateEntry{ID: id, Terms: terms})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	return entries
}

// rankCandidates ports the review's M5 remedy: rank by case-insensitive
// prefix match, then substring match, then edit distance, and return up to
// `limit` IDs.
func rankCandidates(entries []candidateEntry, query string, limit int) []string {
	needle := strings.ToLower(query)
	type scored struct {
		id       string
		tier     int
		distance int
	}
	scored_ := make([]scored, 0, len(entries))
	for _, entry := range entries {
		tier := 2
		best := -1
		for _, term := range entry.Terms {
			t := strings.ToLower(term)
			d := levenshtein(needle, t)
			if best == -1 || d < best {
				best = d
			}
			if strings.HasPrefix(t, needle) || strings.HasPrefix(needle, t) {
				if tier > 0 {
					tier = 0
				}
			} else if strings.Contains(t, needle) {
				if tier > 1 {
					tier = 1
				}
			}
		}
		if best < 0 {
			best = levenshtein(needle, strings.ToLower(entry.ID))
		}
		scored_ = append(scored_, scored{entry.ID, tier, best})
	}
	sort.Slice(scored_, func(i, j int) bool {
		if scored_[i].tier != scored_[j].tier {
			return scored_[i].tier < scored_[j].tier
		}
		if scored_[i].distance != scored_[j].distance {
			return scored_[i].distance < scored_[j].distance
		}
		return scored_[i].id < scored_[j].id
	})
	out := make([]string, 0, limit)
	for i := 0; i < len(scored_) && i < limit; i++ {
		out = append(out, scored_[i].id)
	}
	return out
}

// levenshtein computes the classic edit distance between two strings (by
// rune, so it behaves sanely on non-ASCII IDs/names too).
func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			curr[j] = m
		}
		prev, curr = curr, prev
	}
	return prev[lb]
}
