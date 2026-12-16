// Command blink is a terminal client for Blink (https://blink.malto.icu),
// a self-hosted, end-to-end encrypted, view-once secret sharing service.
package main

import (
	"os"

	"github.com/MALTOisHERE/blink-cli/internal/cli"
	"github.com/MALTOisHERE/blink-cli/internal/ui"
)

func main() {
	if err := cli.NewRootCmd().Execute(); err != nil {
		ui.PrintError(err)
		os.Exit(1)
	}
}
