package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestGolden runs the CLI's command function (Execute) against examples/ashes
// for every command/flag combination the parity gate exercised against the
// Python original (see the PR body's parity evidence table for the manual
// byte-for-byte comparison run during the port), and pins the result as a
// regression golden under testdata/golden/. These are Go's own canonical
// output — the source of truth once storygrapher/cli.py is gone, not a copy
// of Python's output (record key order intentionally differs; see
// internal/storygraph/graph.go's package doc).
func TestGolden(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"validate.json", []string{"validate"}},
		{"context_alice_bob_mara.json", []string{"context", "alice", "bob", "mara"}},
		{"context_at_chapter.json", []string{"context", "alice", "--at-chapter", "chapter-12"}},
		{"context_budget.json", []string{"context", "alice", "bob", "--budget", "3"}},
		{"context_content_limit.json", []string{"context", "alice", "bob", "--content-limit", "5"}},
		{"context_char_budget.json", []string{"context", "alice", "--char-budget", "5000"}},
		// A tight budget that actually triggers eviction end-to-end: some
		// content is stripped (content_evicted:true), some whole records are
		// dropped, and — since dropping frees more room than stripping any
		// one more record's content would — at least one record keeps its
		// content (restoration; review finding SERIOUS #1). See
		// internal/storygraph/eviction_test.go for the isolated unit tests.
		{"context_char_budget_tight.json", []string{"context", "alice", "--char-budget", "1200"}},
		{"explain_events.json", []string{"explain", "events/ledger-found"}},
		{"explain_facts.json", []string{"explain", "facts/alice-london"}},
		{"knowledge.json", []string{"knowledge", "alice", "--at-world-event", "secret-revealed"}},
		{"stats.json", []string{"stats"}},
		{"refs.json", []string{"refs", "alice"}},
		// Typed "collection/id" input (review finding SERIOUS #3): resolves
		// to the same record as the bare id.
		{"refs_typed.json", []string{"refs", "entities/alice"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := append([]string{"--project", samplePath}, c.args...)
			code := Execute(args, &stdout, &stderr)

			goldenPath := filepath.Join("testdata", "golden", c.name)
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("reading golden %s: %v", goldenPath, err)
			}
			if stdout.String() != string(want) {
				t.Errorf("stdout mismatch for %v\n--- got ---\n%s\n--- want ---\n%s", c.args, stdout.String(), want)
			}

			exitPath := goldenPath + ".exit"
			wantExit, err := os.ReadFile(exitPath)
			if err != nil {
				t.Fatalf("reading golden exit %s: %v", exitPath, err)
			}
			wantCode, err := strconv.Atoi(strings.TrimSpace(string(wantExit)))
			if err != nil {
				t.Fatalf("parsing golden exit %s: %v", exitPath, err)
			}
			if code != wantCode {
				t.Errorf("exit code mismatch for %v: got %d, want %d (stderr: %s)", c.args, code, wantCode, stderr.String())
			}
		})
	}
}
