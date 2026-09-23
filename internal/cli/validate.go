package cli

import (
	"github.com/sneat-co/storygrapher/internal/storygraph"
	"github.com/spf13/cobra"
)

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Validate reference integrity and story-specific rules",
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
			issues, err := storygraph.Validate(g)
			if err != nil {
				return err
			}
			if issues == nil {
				issues = []*storygraph.Diagnostic{}
			}
			out, err := storygraph.MarshalPretty(issues)
			if err != nil {
				return err
			}
			if _, err := cmd.OutOrStdout().Write(append(out, '\n')); err != nil {
				return err
			}
			if storygraph.HasBlockingErrors(issues) {
				return &silentExit{1}
			}
			return nil
		},
	}
}
