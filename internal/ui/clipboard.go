package ui

import (
	"fmt"

	"github.com/atotto/clipboard"
)

// CopyToClipboard copies text to the system clipboard. On Linux this
// shells out to xclip/xsel/wl-copy (documented in the README as an
// optional runtime dependency); the error it returns when none of those
// are installed is passed through as-is so the caller can fall back to
// printing instead.
func CopyToClipboard(text string) error {
	if err := clipboard.WriteAll(text); err != nil {
		return fmt.Errorf("copying to clipboard: %w", err)
	}
	return nil
}
