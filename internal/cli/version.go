package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MALTOisHERE/blink-cli/internal/ui"
	"github.com/MALTOisHERE/blink-cli/internal/version"
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the blink-cli version",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !noColor {
				ui.PrintLogo()
			}
			fmt.Fprintln(cmd.OutOrStdout(), version.Version)
			return nil
		},
	}
}
