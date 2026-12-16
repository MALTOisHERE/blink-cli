package ui

import "charm.land/lipgloss/v2"

// logo is blink-cli's startup banner: Blink's own logo artwork, downsampled
// to a size that fits any terminal without dominating the output.
const logo = `         ▄██▄
      ████▀▀████
▄██   ███     ██   ██▄
█████▄███     ████████
███▀▀▀████▄▄▄███▀▀ ███
███   ▄▄ ▀▀▀▀▀▄▄   ███
███   ███    ▀██   ███
 ▀▀   ███     ██   ▀▀
      ▀▀█     ▀▀`

// PrintLogo prints the banner, styled in Blink's brand green.
func PrintLogo() {
	lipgloss.Println(Logo.Render(logo))
}
