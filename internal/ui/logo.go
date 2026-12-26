package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// logoPixels is Blink's logo, traced from the website's (public/logo-letters.svg
// and logo-accent.svg in the main Blink repo): '#' is the letters, 'o' the green
// accent. Two rows of pixels make one line of text, see logoLines.
var logoPixels = []string{
	"......#.......................................",
	"....###.......................................",
	"....###.............#.ooo.............#.......",
	"....##########....###.ooo...........###.......",
	"....###########...###.ooo...........###.......",
	"....###oooo#####..###.......###.....###...oooo",
	"...oooo......###..###.###.########..###..oooo.",
	"..ooo....oo...###.###.###.#########.###.oooo..",
	".oo...#.ooo...###.###.###.###...###.###oooo...",
	"oo..###..ooo..###.###.###.###...###.###ooo....",
	"oo..###..ooo..###.###.###.###...###.###ooo....",
	"o...####.....###..###.###.###...###.###.ooo...",
	".o...###########..###.###.###...###.###..ooo..",
	"..o...#########...###.###.###...###.###...ooo.",
	".......######.................................",
	"..............................................",
}

// logoLines draws the pixels with half blocks: a character cell is twice as tall
// as it is wide, so each holds one pixel above another. The letters keep the
// terminal's own text color, which can be read on a light and a dark background.
func logoLines() []string {
	green := Title.GetForeground()
	accent := lipgloss.NewStyle().Foreground(green)
	onAccent := lipgloss.NewStyle().Background(green)

	var lines []string
	for y := 0; y < len(logoPixels); y += 2 {
		var line strings.Builder
		for x := range logoPixels[y] {
			switch top, bottom := logoPixels[y][x], logoPixels[y+1][x]; string([]byte{top, bottom}) {
			case "##":
				line.WriteString("█")
			case "#.":
				line.WriteString("▀")
			case ".#":
				line.WriteString("▄")
			case "oo":
				line.WriteString(accent.Render("█"))
			case "o.":
				line.WriteString(accent.Render("▀"))
			case ".o":
				line.WriteString(accent.Render("▄"))
			case "#o":
				line.WriteString(onAccent.Render("▀"))
			case "o#":
				line.WriteString(onAccent.Render("▄"))
			default:
				line.WriteString(" ")
			}
		}
		lines = append(lines, line.String())
	}
	return lines
}

// logoBanner is the logo with "by MALTO" under its end, where the real one has
// it, and a small muted "CLI" tag right after it, on the letters' baseline.
func logoBanner() []string {
	lines := logoLines()
	last := len(lines) - 1

	const byline = "by MALTO"
	// Only the bottom of the b is on the last line, so there is room.
	bowl := strings.TrimRight(lines[last], " ")
	gap := strings.Repeat(" ", len(logoPixels[0])-lipgloss.Width(bowl)-len(byline))
	lines[last] = bowl + gap + lipgloss.NewStyle().Foreground(Title.GetForeground()).Render(byline)
	lines[last-1] += "  " + Muted.Render("CLI")
	return lines
}

// PrintLogo prints the banner, then a blank line so it doesn't run straight into
// whatever prints next.
func PrintLogo() {
	for _, line := range logoBanner() {
		lipgloss.Println(line)
	}
	lipgloss.Println()
}
