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

	"github.com/spf13/cobra"
	"github.com/strongo/buildinfo"
	"github.com/strongo/buildinfo/cobracmd"
)

// silentExit is returned by a RunE that already printed its own output (the
// validate command's JSON diagnostics array) and only needs to signal a
// non-zero exit code without an extra stderr message.
type silentExit struct{ code int }

func (s *silentExit) Error() string { return "" }

// Execute builds the command tree, runs it against args, and returns the
// process exit code storygrapher/cli.py's main() would have returned: 0 on
// success, 1 for validate finding blocking errors, 2 for a load or query
// error (printed to stderr).
func Execute(args []string, stdout, stderr io.Writer) int {
	root := NewRootCmd()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	err := root.Execute()
	if err == nil {
		return 0
	}
	var se *silentExit
	if errors.As(err, &se) {
		return se.code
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

func projectPath(cmd *cobra.Command) (string, error) {
	return cmd.Flags().GetString("project")
}
