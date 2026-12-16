// Package cli wires Blink's crypto (internal/cryptox) and HTTP client
// (internal/blinkapi) into the actual blink command: create, reveal,
// stats, config, version.
package cli

import (
	"context"
	"os"
	"os/signal"

	"github.com/spf13/cobra"

	"github.com/MALTOisHERE/blink-cli/internal/blinkapi"
	"github.com/MALTOisHERE/blink-cli/internal/config"
	"github.com/MALTOisHERE/blink-cli/internal/ui"
	"github.com/MALTOisHERE/blink-cli/internal/version"
)

var (
	serverFlag  string
	noColorFlag bool
	prefs       *config.Prefs
	noColor     bool
)

// NewRootCmd builds the `blink` command tree.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "blink",
		Short: "Share secrets that disappear - from your terminal",
		Long: "blink is a CLI for Blink (https://blink.malto.icu), a self-hosted,\n" +
			"end-to-end encrypted, view-once secret sharing service.\n\n" +
			"All encryption happens on this machine, exactly like the website and\n" +
			"browser extension do - the server never sees a secret's plaintext or\n" +
			"the full decryption key. There is no account system and nothing\n" +
			"sensitive is ever written to disk or passed as a flag value (which\n" +
			"would land in shell history and be visible to other processes via\n" +
			"`ps`) - secrets, passphrases, OTP codes and the key half carried in a\n" +
			"link are only ever read from an interactive prompt or stdin.",
		Version:           version.String(),
		SilenceUsage:      true,
		SilenceErrors:     true,
		DisableAutoGenTag: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			p, err := config.Load()
			if err != nil {
				return err
			}
			prefs = p
			noColor = noColorFlag || prefs.NoColor || os.Getenv("NO_COLOR") != ""
			if noColor {
				ui.DisableColor()
			} else {
				ui.Init()
			}
			// Skip for `completion`: its output is a shell script meant to
			// be eval'd, so nothing else may go to stdout. Also skip when
			// color is off or stdout isn't a real terminal (piped/
			// redirected), so scripted use stays clean.
			if !noColor && stdoutIsTerminal() && !isCompletionCmd(cmd) {
				ui.PrintLogo()
			}
			return nil
		},
		// Only fires for a bare `blink` with no subcommand - cobra skips
		// Run entirely once a subcommand (create, reveal, ...) matches.
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}

	root.PersistentFlags().StringVar(&serverFlag, "server", "",
		"Blink server URL (default: config file, $BLINK_SERVER, or https://blink.malto.icu)")
	root.PersistentFlags().BoolVar(&noColorFlag, "no-color", false, "disable colored/styled output")

	root.AddCommand(
		newCreateCmd(),
		newRevealCmd(),
		newStatsCmd(),
		newConfigCmd(),
		newVersionCmd(),
	)
	return root
}

// resolveServer applies --server > $BLINK_SERVER > the config file >
// the built-in default (see config.DefaultServer).
func resolveServer() string {
	return prefs.ResolveServer(serverFlag, os.Getenv("BLINK_SERVER"))
}

// client builds a blinkapi.Client for whichever server resolveServer picks.
func client() *blinkapi.Client {
	return blinkapi.NewClient(resolveServer())
}

// stdinIsPiped reports whether stdin is a pipe/redirect rather than an
// interactive terminal - used by create/reveal to decide whether to read
// a secret or link from stdin instead of prompting for it.
func stdinIsPiped() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice == 0
}

// stdoutIsTerminal reports whether stdout is an interactive terminal
// rather than a pipe/redirect - used to skip the startup banner for
// scripted/piped invocations.
func stdoutIsTerminal() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// isCompletionCmd reports whether cmd (or any of its ancestors) is
// cobra's built-in `completion` command - its output is a shell script
// meant to be eval'd, so nothing else may be printed alongside it.
func isCompletionCmd(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		if c.Name() == "completion" {
			return true
		}
	}
	return false
}

// cmdContext returns a context canceled on Ctrl+C, so an in-flight request
// or an open prompt can unwind cleanly instead of leaving the terminal in
// a half-drawn state.
func cmdContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt)
}
