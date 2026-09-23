package cli

import (
	"github.com/sneat-co/storygrapher/internal/storygraph"
	"github.com/spf13/cobra"
)

func newContextCmd() *cobra.Command {
	var atChapter string
	var budget, charBudget int
	var contentLimit int
	cmd := &cobra.Command{
		Use:   "context IDS...",
		Short: "Return a stable, alias-aware one-hop neighborhood around the given entity IDs",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project, err := projectPath(cmd)
			if err != nil {
				return err
			}
			g, err := storygraph.Load(project)
			if err != nil {
				return err
			}
			var chapterPtr *string
			if cmd.Flags().Changed("at-chapter") || cmd.Flags().Changed("as-of-chapter") {
				chapterPtr = &atChapter
			}
			var budgetPtr *int
			if cmd.Flags().Changed("budget") {
				budgetPtr = &budget
			}
			var charBudgetPtr *int
			if cmd.Flags().Changed("char-budget") {
				charBudgetPtr = &charBudget
			}
			result, err := storygraph.BoundedContext(g, args, chapterPtr, budgetPtr, contentLimit, charBudgetPtr)
			if err != nil {
				return err
			}
			if charBudgetPtr != nil {
				out, err := storygraph.MarshalCompact(result)
				if err != nil {
					return err
				}
				_, err = cmd.OutOrStdout().Write(out)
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
	cmd.Flags().StringVar(&atChapter, "at-chapter", "", "reader-state cutoff chapter ID")
	cmd.Flags().StringVar(&atChapter, "as-of-chapter", "", "alias for --at-chapter")
	cmd.Flags().IntVar(&budget, "budget", 0, "maximum number of records to return")
	cmd.Flags().IntVar(&contentLimit, "content-limit", 2000, "per-record content character limit")
	cmd.Flags().IntVar(&charBudget, "char-budget", 0, "total response character budget (compact JSON output)")
	return cmd
}
