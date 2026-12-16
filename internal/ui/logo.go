package ui

import "charm.land/lipgloss/v2"

// logo is "blink" rendered in figlet's "doom" font - plain text, not a
// downsampled image, so it stays crisp at any terminal size and never
// loses fidelity the way a shrunk pixel logo does.
const logo = ` _      _  _         _
| |    | |(_)       | |
| |__  | | _  _ __  | | __
| '_ \ | || || '_ \ | |/ /
| |_) || || || | | ||   <
|_.__/ |_||_||_| |_||_|\_\`

// PrintLogo prints the banner, styled in Blink's brand green.
func PrintLogo() {
	lipgloss.Println(Title.Render(logo))
}
