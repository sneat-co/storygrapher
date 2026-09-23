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

// candidateEntry is one searchable record for candidate ranking: its ID,
// any name-like text (entity name, record title, aliases) for matching, and
// a separate display Name (record's own name or title, "" if it has
// neither) for rendering "id (name)" candidates (review finding minor #6).
type candidateEntry struct {
	ID    string
	Name  string
	Terms []string // id + name/title + aliases, for matching
}

func candidatesFromCollection(records map[string]Record) []candidateEntry {
	entries := make([]candidateEntry, 0, len(records))
	for id, record := range records {
		terms := []string{id}
		name := ""
		if v, ok := record["name"].(string); ok && v != "" {
			name = v
			terms = append(terms, v)
		}
		if title, ok := record["title"].(string); ok && title != "" {
			if name == "" {
				name = title
			}
			terms = append(terms, title)
		}
		terms = append(terms, stringValues(record["aliases"])...)
		entries = append(entries, candidateEntry{ID: id, Name: name, Terms: terms})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	return entries
}

// candidateLabel renders one ranked candidate as "id (name)" when the
// record has a display name or title, or just "id" otherwise (review
// finding minor #6: a bare id list forces the caller to go look each one
// up; the name is already loaded).
func candidateLabel(id, name string) string {
	if name == "" {
		return id
	}
	return id + " (" + name + ")"
}

// rankCandidates ports the review's M5 remedy: rank by case-insensitive
// prefix match, then substring match, then edit distance, and return up to
// `limit` IDs (rendered via candidateLabel).
func rankCandidates(entries []candidateEntry, query string, limit int) []string {
	needle := strings.ToLower(query)
	type scored struct {
		id       string
		name     string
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
		scored_ = append(scored_, scored{entry.ID, entry.Name, tier, best})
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
		out = append(out, candidateLabel(scored_[i].id, scored_[i].name))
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
