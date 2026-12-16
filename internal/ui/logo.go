package ui

import "charm.land/lipgloss/v2"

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

// PrintLogo prints the banner: the big wordmark (Blink's brand green)
// with a small muted "CLI" tag on its right, on the baseline (the last
// line), then a blank line after so it doesn't run straight into
// whatever prints next.
func PrintLogo() {
	last := len(logoLines) - 1
	for i, line := range logoLines {
		out := Title.Render(line)
		if i == last {
			out += "  " + Muted.Render("CLI")
		}
		lipgloss.Println(out)
	}
	lipgloss.Println()
}
