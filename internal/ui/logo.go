package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// logoLines is "blink" rendered in figlet's "doom" font - plain text, not
// a downsampled image, so it stays crisp at any terminal size and never
// loses fidelity the way a shrunk pixel logo does.
var logoLines = []string{
	` _      _  _         _`,
	`| |    | |(_)       | |`,
	`| |__  | | _  _ __  | | __`,
	`| '_ \ | || || '_ \ | |/ /`,
	`| |_) || || || | | ||   <`,
	`|_.__/ |_||_||_| |_||_|\_\`,
}

// tag is the small label placed beside the wordmark, and blank is an
// equal-width blank prefix for every other row, so the block of text
// stays a rectangle with the tag sitting at its vertical center.
const tag = "CLI   "

var blank = strings.Repeat(" ", len(tag))

// PrintLogo prints the banner: the small muted "CLI" tag sitting beside
// the big wordmark (styled in Blink's brand green), then a blank line
// after so it doesn't run straight into whatever prints next.
func PrintLogo() {
	centerRow := len(logoLines) / 2
	for i, line := range logoLines {
		prefix := blank
		if i == centerRow {
			prefix = tag
		}
		lipgloss.Println(Muted.Render(prefix) + Title.Render(line))
	}
	lipgloss.Println()
}
