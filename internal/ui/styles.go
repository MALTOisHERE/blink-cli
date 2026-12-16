// Package ui holds blink-cli's terminal presentation: lipgloss styles,
// interactive prompts (built on huh), QR rendering, and the clipboard
// helper. Every print in this package goes through lipgloss.Print*, which
// auto-downsamples or strips color for pipes, dumb terminals, and NO_COLOR
// - DisableColor forces that same stripped output on request (--no-color
// or the config file's "noColor").
package ui

import (
	"os"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

var (
	colorPrimary = lipgloss.Color("#00D4AA") // Blink's own brand teal, from public/style.css
	colorMuted   = lipgloss.Color("244")
	colorWarn    = lipgloss.Color("#F5A623")
	colorErr     = lipgloss.Color("#ef4444")

	Title   = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)
	Muted   = lipgloss.NewStyle().Foreground(colorMuted)
	Success = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)
	Warn    = lipgloss.NewStyle().Bold(true).Foreground(colorWarn)
	Err     = lipgloss.NewStyle().Bold(true).Foreground(colorErr)
	Box     = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorPrimary).
		Padding(0, 1)
)

// DisableColor strips all color/styling from every subsequent print in
// this package, for --no-color or the config file's noColor preference.
func DisableColor() {
	lipgloss.Writer.Profile = colorprofile.Ascii
}

// PrintError prints err prefixed with a bold red "Error:" to stderr.
func PrintError(err error) {
	lipgloss.Fprintln(os.Stderr, Err.Render("Error:"), err)
}

// PrintSuccess prints msg prefixed with a bold brand-colored checkmark.
func PrintSuccess(msg string) {
	lipgloss.Println(Success.Render("✓"), msg)
}

// PrintWarn prints msg prefixed with a bold amber "!".
func PrintWarn(msg string) {
	lipgloss.Println(Warn.Render("!"), msg)
}
