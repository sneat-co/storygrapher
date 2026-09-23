package cli

import (
	"github.com/sneat-co/storygrapher/internal/storygraph"
	"github.com/spf13/cobra"
)

// newStatsCmd is Part 2 issue 4: a record count per declared collection.
func newStatsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Print a record count per declared collection",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			project, err := projectPath(cmd)
			if err != nil {
				return err
			}
			g, err := storygraph.Load(project)
			if err != nil {
				return err
			}
			result := storygraph.Stats(g)
			out, err := storygraph.MarshalPretty(result)
			if err != nil {
				return err
			}
			_, err = cmd.OutOrStdout().Write(append(out, '\n'))
			return err
		},
	}
}
