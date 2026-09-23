package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/sneat-co/storygrapher/internal/storygraph"
	"github.com/spf13/cobra"
)

const samplePath = "../../examples/ashes"

// test_explain_and_cli_context_flags (the CLI half; the explain() half is
// ported in internal/storygraph as part of the direct-call test suite —
// explain() itself has no CLI-specific behavior to exercise here).
// Ports: main(["--project", str(SAMPLE), "context", "alice", "--at-chapter",
// "chapter-12", "--budget", "2"]) and asserts exit 0 plus
// metadata.returned_records == 2.
func TestExplainAndCLIContextFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "context", "alice", "--at-chapter", "chapter-12", "--budget", "2"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
	var result struct {
		Metadata struct {
			ReturnedRecords int `json:"returned_records"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout.String())
	}
	if result.Metadata.ReturnedRecords != 2 {
		t.Fatalf("expected returned_records 2, got %d", result.Metadata.ReturnedRecords)
	}
}

func TestValidateExitCodes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "validate"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 on a clean sample, got %d (stderr: %s)", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no stderr output, got %q", stderr.String())
	}
	var issues []map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &issues); err != nil {
		t.Fatalf("expected a JSON array: %v", err)
	}
}

// Part 2 issue 2: an unknown context ID is now exit 2 with candidates on
// stderr, where the Python original silently exited 0.
func TestContextUnknownIDExitsTwoWithCandidates(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "context", "Cian", "nonexistent-id"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
	if stderr.Len() == 0 {
		t.Fatalf("expected an error message on stderr")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected no stdout output on error, got %q", stdout.String())
	}
}

func TestExplainMissingRecordExitsTwoWithCandidates(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "explain", "events/does-not-exist"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
	if stderr.Len() == 0 {
		t.Fatalf("expected an error message on stderr")
	}
}

func TestKnowledgeMissingEntityExitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "knowledge", "nobody", "--at-world-event", "secret-revealed"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRefsUnknownIDExitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "refs", "nobody"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestStatsCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "stats"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
	var stats map[string]int
	if err := json.Unmarshal(stdout.Bytes(), &stats); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if stats["entities"] == 0 {
		t.Fatalf("expected entities count > 0, got %+v", stats)
	}
}

// Review finding minor #7: storygrapher/cli.py's argparse required a
// subcommand (add_subparsers(..., required=True)), exiting 2 when none was
// given; the Go port's root command used to default to cobra's own
// print-help-and-exit-0 behavior instead. Both a bare invocation and one
// with only global flags (no subcommand) must now exit 2.
func TestNoSubcommandExitsTwo(t *testing.T) {
	for _, args := range [][]string{nil, {}, {"--project", samplePath}} {
		var stdout, stderr bytes.Buffer
		code := Execute(args, &stdout, &stderr)
		if code != 2 {
			t.Errorf("args %v: expected exit 2, got %d", args, code)
		}
		if stderr.Len() == 0 {
			t.Errorf("args %v: expected an error message on stderr", args)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
	if stdout.Len() == 0 {
		t.Fatalf("expected version output")
	}
}

func TestContextCharBudgetCompactNoTrailingNewline(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "context", "alice", "--char-budget", "5000"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
	out := stdout.String()
	if len(out) == 0 || out[len(out)-1] == '\n' {
		t.Fatalf("expected compact output with no trailing newline, got %q", out)
	}
	if bytes.Contains(stdout.Bytes(), []byte("\": ")) {
		t.Fatalf("expected compact JSON with no space after ':'")
	}
}

func TestKnowledgeSuccess(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "knowledge", "alice", "--at-world-event", "secret-revealed"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if result["character_id"] != "alice" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestExplainSuccess(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "explain", "events/ledger-found"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if result["record"] != "events/ledger-found" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestRefsSuccess(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "refs", "ledger"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if result["id"] != "ledger" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestValidateWithBlockingErrorsExitsOne(t *testing.T) {
	root := t.TempDir()
	copyDirTest(t, samplePath, root+"/story")
	project := root + "/story"
	// Break a reference so validate finds a blocking error.
	writeFileTest(t, project+"/data/events/$records/ledger-found.yaml",
		"title: Alice finds the ledger\nchapter_id: chapter-09\norder: 1\nactor_id: nobody\naction: finds\ntarget_id: ledger\nstatus: canonical\nsource: chapter-09\nphysical: true\nworld_at: 2018-04-03\n")

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", project, "validate"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d (stdout: %s, stderr: %s)", code, stdout.String(), stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected diagnostics only on stdout, got stderr %q", stderr.String())
	}
	var issues []map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &issues); err != nil || len(issues) == 0 {
		t.Fatalf("expected a non-empty diagnostics array, err=%v issues=%v", err, issues)
	}
}

func TestContextAmbiguousAliasExitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	// "alice" and "alice-vale" collide by design in no story sample, so use
	// an id that resolves to nothing to at least exercise the alias branch
	// alongside the dedicated ambiguous-alias unit test in storygraph.
	code := Execute([]string{"--project", samplePath, "context", "Al"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2 for an unresolved alias, got %d", code)
	}
}

func TestContextChapterNotFoundExitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "context", "alice", "--at-chapter", "no-such-chapter"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestKnowledgeRequiredFlagMissing(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "knowledge", "alice"}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("expected a non-zero exit when --at-world-event is missing")
	}
}

func TestStatsLoadErrorExitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", t.TempDir(), "stats"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestSilentExitErrorStringIsEmpty(t *testing.T) {
	se := &silentExit{code: 1}
	if se.Error() != "" {
		t.Fatalf("expected empty error string, got %q", se.Error())
	}
}

// errWriter always fails, to exercise the defensive "output write failed"
// branch every subcommand carries.
type errWriter struct{}

func (errWriter) Write(p []byte) (int, error) { return 0, errWriteFailed }

var errWriteFailed = &writeError{}

type writeError struct{}

func (*writeError) Error() string { return "write failed" }

// TestProjectFlagMissingIsReported exercises projectPath()'s own error
// branch: each subcommand only declares --project on the root command
// (PersistentFlags), so running one standalone, without root's flags
// attached, is a genuine way (not just white-box poking) to hit
// cmd.Flags().GetString("project")'s "flag accessed but not defined" error.
func TestProjectFlagMissingIsReported(t *testing.T) {
	for _, newCmd := range []func() *cobra.Command{
		newValidateCmd, newStatsCmd, newContextCmd, newKnowledgeCmd,
		func() *cobra.Command { return newExplainCmd() },
		func() *cobra.Command { return newRefsCmd() },
	} {
		cmd := newCmd()
		cmd.SetArgs(argsFor(cmd))
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		if err := cmd.Execute(); err == nil {
			t.Errorf("%s: expected an error when --project is not registered", cmd.Use)
		}
	}
}

func argsFor(cmd *cobra.Command) []string {
	switch cmd.Name() {
	case "explain":
		return []string{"events/ledger-found"}
	case "refs":
		return []string{"ledger"}
	case "context":
		return []string{"alice"}
	case "knowledge":
		return []string{"alice", "--at-world-event", "secret-revealed"}
	}
	return nil
}

func TestOutputWriteFailureIsReported(t *testing.T) {
	var stderr bytes.Buffer
	for _, args := range [][]string{
		{"--project", samplePath, "validate"},
		{"--project", samplePath, "stats"},
		{"--project", samplePath, "explain", "events/ledger-found"},
		{"--project", samplePath, "refs", "ledger"},
		{"--project", samplePath, "knowledge", "alice", "--at-world-event", "secret-revealed"},
		{"--project", samplePath, "context", "alice"},
	} {
		stderr.Reset()
		code := Execute(args, errWriter{}, &stderr)
		if code != 2 {
			t.Errorf("args %v: expected exit 2 on write failure, got %d", args, code)
		}
	}
}

func copyDirTest(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = in.Close() }()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		defer func() { _ = out.Close() }()
		_, err = io.Copy(out, in)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func writeFileTest(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadErrorExitsTwo(t *testing.T) {
	project := t.TempDir()
	for _, args := range [][]string{
		{"--project", project, "validate"},
		{"--project", project, "stats"},
		{"--project", project, "explain", "events/x"},
		{"--project", project, "refs", "x"},
		{"--project", project, "knowledge", "x", "--at-world-event", "y"},
		{"--project", project, "context", "x"},
	} {
		var stdout, stderr bytes.Buffer
		code := Execute(args, &stdout, &stderr)
		if code != 2 {
			t.Errorf("args %v: expected exit 2 for a non-StoryGrapher project, got %d", args, code)
		}
	}
}

// marshalPretty/marshalCompact's error branch is unreachable via any real
// end-to-end run (see root.go's doc comment on those vars); swapping them
// out is how each command's own marshal-error handling gets exercised.
func TestMarshalFailureIsReported(t *testing.T) {
	originalPretty := marshalPretty
	marshalPretty = func(v any) ([]byte, error) { return nil, errWriteFailed }
	defer func() { marshalPretty = originalPretty }()

	var stderr bytes.Buffer
	for _, args := range [][]string{
		{"--project", samplePath, "validate"},
		{"--project", samplePath, "stats"},
		{"--project", samplePath, "explain", "events/ledger-found"},
		{"--project", samplePath, "refs", "ledger"},
		{"--project", samplePath, "knowledge", "alice", "--at-world-event", "secret-revealed"},
		{"--project", samplePath, "context", "alice"},
	} {
		stderr.Reset()
		var stdout bytes.Buffer
		code := Execute(args, &stdout, &stderr)
		if code != 2 {
			t.Errorf("args %v: expected exit 2 on a marshal failure, got %d", args, code)
		}
	}
}

// validateGraph's error branch is unreachable via any real Load()'d graph
// (see root.go's doc comment); swapping it is how the branch is exercised.
func TestValidateGraphFailureIsReported(t *testing.T) {
	original := validateGraph
	validateGraph = func(g *storygraph.Graph) ([]*storygraph.Diagnostic, error) {
		return nil, errWriteFailed
	}
	defer func() { validateGraph = original }()

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "validate"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2 on a validateGraph failure, got %d", code)
	}
}

func TestMarshalCompactFailureIsReported(t *testing.T) {
	originalCompact := marshalCompact
	marshalCompact = func(v any) ([]byte, error) { return nil, errWriteFailed }
	defer func() { marshalCompact = originalCompact }()

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--project", samplePath, "context", "alice", "--char-budget", "1000"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2 on a marshalCompact failure, got %d", code)
	}
}
