package cli

import (
	"github.com/sneat-co/storygrapher/internal/storygraph"
	"github.com/spf13/cobra"
)

// newRefsCmd is Part 2 issue 7: reverse references to an ID.
func newRefsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "refs ID",
		Short: "List every record that references ID (declared foreign keys or content mentions)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project, err := projectPath(cmd)
			if err != nil {
				return err
			}
			g, err := storygraph.Load(project)
			if err != nil {
				return err
			}
			result, err := storygraph.Refs(g, args[0])
			if err != nil {
				return err
			}
			out, err := storygraph.MarshalPretty(result)
			if err != nil {
				return err
			}
			_, err = cmd.OutOrStdout().Write(append(out, '\n'))
			return err
		},
	}
}
