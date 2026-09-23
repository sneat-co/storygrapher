package cli

import (
	"github.com/sneat-co/storygrapher/internal/storygraph"
	"github.com/spf13/cobra"
)

func newKnowledgeCmd() *cobra.Command {
	var atWorldEvent string
	cmd := &cobra.Command{
		Use:   "knowledge CHARACTER",
		Short: "Compare explicit knowledge-acquisition dates with a world event",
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
			result, err := storygraph.WorldKnowledge(g, args[0], atWorldEvent)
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
	cmd.Flags().StringVar(&atWorldEvent, "at-world-event", "", "event ID to compare acquisition dates against")
	_ = cmd.MarkFlagRequired("at-world-event")
	return cmd
}
