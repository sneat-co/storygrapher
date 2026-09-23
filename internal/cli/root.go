// Package cli wires storygrapher's cobra command tree. Every subcommand
// mirrors storygrapher/cli.py's argparse contract (see design doc in the
// module root's README for the command reference); output is pretty JSON
// (2-space indent, HTML-unsafe characters unescaped) except `context
// --char-budget`, which writes compact JSON with no trailing newline —
// matching the Python original's sys.stdout.write vs print() split.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/sneat-co/storygrapher/internal/storygraph"
	"github.com/spf13/cobra"
	"github.com/strongo/buildinfo"
	"github.com/strongo/buildinfo/cobracmd"
)

// osExit is a testable indirection for os.Exit (mirroring specscore-cli's
// internal/cli/root.go pattern): tests replace it with a stub to verify
// exit codes without killing the test process.
var osExit = os.Exit

// marshalPretty and marshalCompact are storygraph.MarshalPretty/
// MarshalCompact, indirected through package vars (the same pattern as
// osExit above and storygraph's templateDefinitionsFunc): every command's
// marshal-error branch is structurally unreachable via any real CLI
// invocation, since storygraph.Load only ever produces JSON-safe data from
// YAML, so there is no way to make MarshalPretty/MarshalCompact actually
// fail from a genuine end-to-end run. Swapping these vars in a test
// exercises that error-handling branch without pretending a real project
// could ever produce unencodable output.
var marshalPretty = storygraph.MarshalPretty
var marshalCompact = storygraph.MarshalCompact

// validateGraph is storygraph.Validate, indirected the same way and for the
// same reason: every one of Validate's own error causes (a malformed
// record_file.name glob, the embedded template set) would already have
// made storygraph.Load itself fail for that same project, before Validate
// ever runs — so validate.go's error-propagation branch is unreachable for
// any Graph a real CLI invocation could actually hand it.
var validateGraph = storygraph.Validate

// Execute builds the command tree, runs it against args, and returns the
// process exit code storygrapher/cli.py's main() would have returned: 0 on
// success, 1 for validate finding blocking errors, 2 for a load or query
// error (printed to stderr).
//
// A RunE that already printed its own output (the validate command's JSON
// diagnostics array) and only needs to signal a non-zero exit code without
// an extra stderr message returns *exitError directly (defined further
// below, alongside Run/Fatal) rather than a dedicated type of its own —
// round-2 review finding #6 removed the previous single-purpose silentExit
// type once TestSilentExitErrorStringIsEmpty (its only reason to carry a
// distinct, separately-covered Error() method) was deleted as unreachable
// test scaffolding; *exitError's own Error() is already exercised via Run.
func Execute(args []string, stdout, stderr io.Writer) int {
	root := NewRootCmd()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	err := root.Execute()
	if err == nil {
		return 0
	}
	var ee *exitError
	if errors.As(err, &ee) {
		return ee.code
	}
	_, _ = fmt.Fprintln(stderr, err)
	return 2
}

// NewRootCmd builds and returns the root cobra command with every subcommand
// attached. It does not call Execute() itself.
func NewRootCmd() *cobra.Command {
	info := buildinfo.Get("storygrapher")

	root := &cobra.Command{
		Use:   "storygrapher",
		Short: "A small, deterministic companion to inGitDB for story-specific queries and checks",
		Long: `storygrapher validates a Git-native story graph's references and story-specific
contradictions, and answers bounded-context, explain, knowledge and refs
queries against it.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		// storygrapher/cli.py used argparse's add_subparsers(...,
		// required=True): no command is an error (parser.error -> exit 2),
		// not success. Cobra's own default for a root with no RunE is to
		// print help and return nil (exit 0) instead — review finding minor
		// #7 caught this exit-code parity gap. This RunE only runs when no
		// subcommand matched the given args (including zero args); it never
		// runs for `--help`/`-h`, which cobra's built-in help command
		// intercepts first and always exits 0.
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("a command is required; see 'storygrapher --help'")
		},
	}
	root.PersistentFlags().String("project", ".", "path to the StoryGrapher inGitDB project (default: current directory)")

	root.AddCommand(
		newValidateCmd(),
		newContextCmd(),
		newExplainCmd(),
		newKnowledgeCmd(),
		newRefsCmd(),
		newStatsCmd(),
	)
	cobracmd.WireCobra(root, info)

	return root
}

// projectPath reads the --project flag. It is a PersistentFlag declared once
// on the root command (NewRootCmd above) and inherited by every subcommand
// added under it, so every *cobra.Command this is ever called with in
// production always has it. Round-2 review finding #6: the previous
// (string, error) signature (cmd.Flags().GetString's own return shape) had
// an error path only reachable by deliberately running a subcommand
// standalone, outside NewRootCmd's tree — a real CLI invocation can never do
// that — so callers were checking an error that could never fire. Ignoring
// GetString's own error here is deliberate, not an oversight: it can only
// fire for a flag that was never registered, which every caller controls
// at compile time via NewRootCmd, not at runtime.
func projectPath(cmd *cobra.Command) string {
	value, _ := cmd.Flags().GetString("project")
	return value
}

// exitError carries a process exit code as a typed error, for Run/Fatal
// (mirroring specscore-cli's cmd/specscore + internal/cli main.go seam).
// Execute has already written everything the caller needs to see — JSON
// output on success, an error message to stderr, or nothing at all for a
// validate command that already printed its own diagnostics — by the time
// Run returns, so exitError's message is intentionally empty and Fatal does
// not print it again.
type exitError struct{ code int }

func (e *exitError) Error() string { return "" }
func (e *exitError) ExitCode() int { return e.code }

// Run executes the storygrapher CLI against real args (including argv[0],
// e.g. os.Args), stdout and stderr, and returns nil on success or an
// *exitError carrying the process exit code Execute would have returned. It
// is the seam cmd/storygrapher/main.go calls through; Execute (which takes
// explicit writers and args without argv[0]) remains the one tests exercise
// directly to assert on stdout/stderr content.
func Run(args []string) error {
	var cmdArgs []string
	if len(args) > 1 {
		cmdArgs = args[1:]
	}
	code := Execute(cmdArgs, os.Stdout, os.Stderr)
	if code == 0 {
		return nil
	}
	return &exitError{code: code}
}

// Fatal exits the process with err's exit code (1 if err carries none),
// printing err's message first unless it is empty. Every error Run can
// return has an empty message (see exitError's doc comment above), so in
// practice Fatal never prints here — the empty-message guard exists so
// Fatal stays correct for any other exitCoder-satisfying error a future
// caller passes it.
func Fatal(err error) {
	if err == nil {
		return
	}
	if msg := err.Error(); msg != "" {
		_, _ = fmt.Fprintln(os.Stderr, msg)
	}
	type exitCoder interface{ ExitCode() int }
	var ec exitCoder
	if errors.As(err, &ec) {
		osExit(ec.ExitCode())
		return
	}
	osExit(1)
}
