package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

// A pixel row of another length, or a character that isn't a known pixel, would
// shift or tear the picture.
func TestLogoPixels(t *testing.T) {
	if len(logoPixels)%2 != 0 {
		t.Fatalf("%d rows of pixels: a line of text needs two", len(logoPixels))
	}
	for i, row := range logoPixels {
		if len(row) != len(logoPixels[0]) || strings.Trim(row, ".#o") != "" {
			t.Errorf("row %d is not %d pixels of . # o: %q", i, len(logoPixels[0]), row)
		}
	}
}

func TestLogoLines(t *testing.T) {
	lines := logoLines()
	if want := len(logoPixels) / 2; len(lines) != want {
		t.Fatalf("got %d lines, want %d", len(lines), want)
	}
	for i, line := range lines {
		if got := lipgloss.Width(line); got != len(logoPixels[0]) {
			t.Errorf("line %d is %d wide, want %d", i, got, len(logoPixels[0]))
		}
	}
	// The top of the b, in the terminal's own color.
	if want := "    ▄▄█"; !strings.HasPrefix(lines[0], want) {
		t.Errorf("first line starts with %q, want %q", lines[0], want)
	}
	if !strings.Contains(lines[4], "\x1b[") {
		t.Error("the eye has no color")
	}
}

func TestLogoBanner(t *testing.T) {
	lines := logoBanner()
	width, last := len(logoPixels[0]), len(lines)-1
	if got := lipgloss.Width(lines[last]); got != width || !strings.Contains(lines[last], "by MALTO") {
		t.Errorf("\"by MALTO\" should end where the logo ends (%d), got %d: %q", width, got, lines[last])
	}
	if got := lipgloss.Width(lines[last-1]); got != width+len("  CLI") || !strings.Contains(lines[last-1], "CLI") {
		t.Errorf("\"CLI\" should follow the logo, got a line of %d: %q", got, lines[last-1])
	}
}
