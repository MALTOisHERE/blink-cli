// Command blink is a terminal client for Blink (https://blink.malto.icu),
// a self-hosted, end-to-end encrypted, view-once secret sharing service.
package main

import (
	"context"
	"errors"
	"os"

	"charm.land/huh/v2"
	"github.com/MALTOisHERE/blink-cli/internal/cli"
	"github.com/MALTOisHERE/blink-cli/internal/ui"
)

func main() {
	err := cli.NewRootCmd().Execute()
	if err == nil {
		return
	}
	if errors.Is(err, huh.ErrUserAborted) || errors.Is(err, context.Canceled) {
		// Ctrl+C, whether during a prompt or an in-flight request: a
		// user-initiated cancel, not a failure - exit quietly with the
		// conventional SIGINT code instead of printing it as an error.
		os.Exit(130)
	}
	ui.PrintError(err)
	os.Exit(1)
}
