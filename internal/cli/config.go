package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/MALTOisHERE/blink-cli/internal/blinkapi"
	"github.com/MALTOisHERE/blink-cli/internal/config"
	"github.com/MALTOisHERE/blink-cli/internal/ui"
)

// configKeys are the only preferences `blink config` manages - all
// non-secret (see internal/config's package doc for why there's nothing
// else to put here).
var configKeys = []string{"server", "expires", "views", "no-color"}

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "View or change blink-cli's non-secret preferences (server, default expiry/views)",
	}
	cmd.AddCommand(newConfigGetCmd(), newConfigSetCmd(), newConfigPathCmd())
	return cmd
}

func newConfigPathCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print the config file's path",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := config.Path()
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), path)
			return nil
		},
	}
}

func newConfigGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "get [key]",
		Short:     "Print one preference, or all of them if no key is given",
		ValidArgs: configKeys,
		Args:      cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := config.Load()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(args) == 0 {
				fmt.Fprintf(out, "server    %s\n", p.ResolveServer("", ""))
				fmt.Fprintf(out, "expires   %d\n", defaultInt(p.DefaultExpiresHours, blinkapi.DefaultTTLHours))
				fmt.Fprintf(out, "views     %d\n", defaultInt(p.DefaultViews, 1))
				fmt.Fprintf(out, "no-color  %v\n", p.NoColor)
				return nil
			}
			switch args[0] {
			case "server":
				fmt.Fprintln(out, p.ResolveServer("", ""))
			case "expires":
				fmt.Fprintln(out, defaultInt(p.DefaultExpiresHours, blinkapi.DefaultTTLHours))
			case "views":
				fmt.Fprintln(out, defaultInt(p.DefaultViews, 1))
			case "no-color":
				fmt.Fprintln(out, p.NoColor)
			default:
				return fmt.Errorf("unknown key %q (valid keys: %v)", args[0], configKeys)
			}
			return nil
		},
	}
}

func newConfigSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "set <key> <value>",
		Short:     "Change one preference and save it",
		ValidArgs: configKeys,
		Args:      cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := config.Load()
			if err != nil {
				return err
			}
			key, value := args[0], args[1]
			switch key {
			case "server":
				p.Server = value
			case "expires":
				hours, err := strconv.Atoi(value)
				if err != nil || !blinkapi.AllowedTTLHours[hours] {
					return fmt.Errorf("expires must be one of 1, 6, 24, 48, 168 (hours)")
				}
				p.DefaultExpiresHours = hours
			case "views":
				n, err := strconv.Atoi(value)
				if err != nil || n < 1 || n > blinkapi.MaxViews {
					return fmt.Errorf("views must be between 1 and %d", blinkapi.MaxViews)
				}
				p.DefaultViews = n
			case "no-color":
				b, err := strconv.ParseBool(value)
				if err != nil {
					return fmt.Errorf("no-color must be true or false")
				}
				p.NoColor = b
			default:
				return fmt.Errorf("unknown key %q (valid keys: %v)", key, configKeys)
			}
			if err := config.Save(p); err != nil {
				return err
			}
			ui.PrintSuccess(fmt.Sprintf("%s = %s", key, value))
			return nil
		},
	}
}

func defaultInt(v, fallback int) int {
	if v == 0 {
		return fallback
	}
	return v
}
