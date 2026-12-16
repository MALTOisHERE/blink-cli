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

// Blink's own brand colors, copied from public/style.css's light-mode
// :root block in the main Blink repo, not a generic Charm theme default.
// Blink has no purple/indigo anywhere in its palette: green is the one
// accent color (also the PWA's theme-color, #61cf5a), used here for
// titles, success, and box borders alike.
//
// style.css itself has a separate, brighter dark-mode green (#61cf5a)
// that's too pale to read on a white terminal - detecting which one
// applies would mean lipgloss.HasDarkBackground's live OSC query to the
// terminal, which hangs indefinitely on anything that reports as a TTY
// but never answers it (seen firsthand: a sandboxed non-interactive pty).
// The light-mode value below reads fine on both a white terminal (it's
// calibrated for exactly that) and a typical dark one (it's still a
// clearly legible medium green), so it's used unconditionally - no
// runtime detection, no hang risk.
var (
	Title   lipgloss.Style
	Muted   lipgloss.Style
	Success lipgloss.Style
	Warn    lipgloss.Style
	Err     lipgloss.Style
	Box     lipgloss.Style
	Logo    lipgloss.Style
)

func init() {
	setColors()
}

// Init is a no-op kept for callers that set up styling at startup before
// any output; colors are fixed at package init, not detected per run.
func Init() {}

func setColors() {
	primary := lipgloss.Color("#2f9e2a")
	muted := lipgloss.Color("#68707c")
	warn := lipgloss.Color("#b5790a")
	errColor := lipgloss.Color("#d92d2d")

	Title = lipgloss.NewStyle().Bold(true).Foreground(primary)
	Muted = lipgloss.NewStyle().Foreground(muted)
	Success = lipgloss.NewStyle().Bold(true).Foreground(primary)
	Warn = lipgloss.NewStyle().Bold(true).Foreground(warn)
	Err = lipgloss.NewStyle().Bold(true).Foreground(errColor)
	Box = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primary).
		Padding(0, 1)
	Logo = lipgloss.NewStyle().Foreground(primary)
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
