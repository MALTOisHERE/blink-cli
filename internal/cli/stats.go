package cli

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/MALTOisHERE/blink-cli/internal/ui"
)

func newStatsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Show how many secrets this server has created (all time)",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := cmdContext()
			defer cancel()

			n, err := client().Stats(ctx)
			if err != nil {
				return err
			}
			lipgloss.Println(ui.Title.Render(fmt.Sprintf("%d", n)), "secrets created")
			return nil
		},
	}
}
