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

// Blink's own brand colors, copied from public/style.css's :root (light)
// and dark-mode blocks in the main Blink repo - not a generic Charm theme
// default. Blink has no purple/indigo anywhere in its palette: green is
// the one accent color (also the PWA's theme-color, #61cf5a), used here
// for titles, success, and box borders alike. Each has a separate light-
// and dark-background value because the dark-mode green (#61cf5a) is too
// pale to read on a white terminal - style.css darkens it to #2f9e2a for
// light backgrounds, so Init() picks the right one instead of hardcoding
// a single value.
var (
	Title   lipgloss.Style
	Muted   lipgloss.Style
	Success lipgloss.Style
	Warn    lipgloss.Style
	Err     lipgloss.Style
	Box     lipgloss.Style
)

func init() {
	// A safe default (same fallback lipgloss itself uses when a background
	// query fails) in case Init() is never called - e.g. in tests, or if
	// DisableColor's output-stripping makes the actual colors moot anyway.
	setColors(true)
}

// Init detects whether the terminal has a light or dark background and
// rebuilds every style with the correct variant of Blink's brand colors
// for it. Call it once at startup, before any styled output, unless color
// is being disabled entirely (DisableColor makes the color choice moot).
func Init() {
	setColors(lipgloss.HasDarkBackground(os.Stdin, os.Stdout))
}

func setColors(isDark bool) {
	lightDark := lipgloss.LightDark(isDark)
	primary := lightDark(lipgloss.Color("#2f9e2a"), lipgloss.Color("#61cf5a"))
	muted := lightDark(lipgloss.Color("#68707c"), lipgloss.Color("#8B9AC2"))
	warn := lightDark(lipgloss.Color("#b5790a"), lipgloss.Color("#F5A623"))
	errColor := lightDark(lipgloss.Color("#d92d2d"), lipgloss.Color("#ef4444"))

	Title = lipgloss.NewStyle().Bold(true).Foreground(primary)
	Muted = lipgloss.NewStyle().Foreground(muted)
	Success = lipgloss.NewStyle().Bold(true).Foreground(primary)
	Warn = lipgloss.NewStyle().Bold(true).Foreground(warn)
	Err = lipgloss.NewStyle().Bold(true).Foreground(errColor)
	Box = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primary).
		Padding(0, 1)
}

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
