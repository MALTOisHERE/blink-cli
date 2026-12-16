package ui

import (
	"os"

	"github.com/mdp/qrterminal/v3"
)

// PrintQR renders text as a compact QR code directly to stdout, using
// half-block Unicode characters so it stays small in a real terminal.
func PrintQR(text string) {
	qrterminal.GenerateHalfBlock(text, qrterminal.M, os.Stdout)
}
