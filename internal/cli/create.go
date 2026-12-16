package cli

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/MALTOisHERE/blink-cli/internal/blinkapi"
	"github.com/MALTOisHERE/blink-cli/internal/cryptox"
	"github.com/MALTOisHERE/blink-cli/internal/ui"
)

// emailRE mirrors server.js's EMAIL_RE - a deliberately loose check; the
// server re-validates regardless, this just avoids a pointless round trip.
var emailRE = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)

// blockedExtensions mirrors app.js's BLOCKED_EXTENSIONS - a UX nudge, not
// a real security boundary (renaming the file trivially bypasses it, as
// app.js's own comment says). --force skips the confirmation prompt.
var blockedExtensions = map[string]bool{
	"exe": true, "bat": true, "cmd": true, "com": true, "msi": true, "msp": true, "msc": true,
	"scr": true, "pif": true, "lnk": true, "ps1": true, "psm1": true, "psd1": true, "vbs": true,
	"vbe": true, "jse": true, "wsf": true, "wsh": true, "hta": true,
	"sh": true, "bash": true, "zsh": true, "fish": true, "csh": true, "ksh": true,
	"reg": true, "inf": true, "cpl": true, "dll": true, "so": true, "dylib": true,
	"jar": true, "apk": true, "ipa": true, "dmg": true, "pkg": true, "deb": true, "rpm": true,
}

func newCreateCmd() *cobra.Command {
	var (
		fileFlag       string
		expiresFlag    string
		viewsFlag      int
		passphraseFlag bool
		emailFlag      string
		notifyFlag     string
		qrFlag         bool
		copyFlag       bool
		forceFlag      bool
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Encrypt a secret and create a one-time Blink link",
		Long: "Encrypt a secret and create a one-time Blink link.\n\n" +
			"The secret itself is never a flag - that would land in shell history\n" +
			"and be visible to other processes via `ps`. Instead:\n" +
			"  - pipe it in:        echo -n 'hunter2' | blink create\n" +
			"  - or just run `blink create` with no input piped, for an\n" +
			"    interactive prompt (same as pasting into the website).",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := cmdContext()
			defer cancel()

			hours, err := resolveExpiryHours(expiresFlag)
			if err != nil {
				return err
			}
			views := viewsFlag
			if views == 0 {
				views = defaultInt(prefs.DefaultViews, 1)
			}
			if views < 1 || views > blinkapi.MaxViews {
				return fmt.Errorf("--views must be between 1 and %d", blinkapi.MaxViews)
			}

			plaintext, isFile, filename, mimetype, err := readSecretInput(fileFlag, forceFlag)
			if err != nil {
				return err
			}

			if emailFlag != "" && !emailRE.MatchString(emailFlag) {
				return fmt.Errorf("--email %q doesn't look like a valid address", emailFlag)
			}
			if notifyFlag != "" && !emailRE.MatchString(notifyFlag) {
				return fmt.Errorf("--notify %q doesn't look like a valid address", notifyFlag)
			}

			var passphrase string
			if passphraseFlag {
				passphrase, err = ui.PromptPassphrase(blinkapi.PassphraseMinLen, blinkapi.PassphraseMaxLen)
				if err != nil {
					return err
				}
			}

			enc, err := cryptox.Encrypt(plaintext)
			if err != nil {
				return fmt.Errorf("encrypting: %w", err)
			}

			server := resolveServer()
			id, err := blinkapi.NewClient(server).CreateSecret(ctx, blinkapi.CreateRequest{
				Ciphertext:     cryptox.B64(enc.Ciphertext),
				IV:             cryptox.B64(enc.IV),
				K2:             cryptox.B64(enc.K2),
				K1Hash:         cryptox.HashK1(enc.K1),
				ExpiresIn:      hours,
				Views:          views,
				IsFile:         isFile,
				Filename:       filename,
				Mimetype:       mimetype,
				RecipientEmail: emailFlag,
				Passphrase:     passphrase,
				NotifyEmail:    notifyFlag,
			})
			if err != nil {
				return err
			}

			link := cryptox.BuildLink(server, id, enc.K1)

			ui.PrintSuccess("Secret created")
			lipgloss.Println()
			// Box.Render on plain text, not a pre-styled string: nesting an
			// already-ANSI'd string inside a bordered Style re-applies SGR
			// codes per rune to track width correctly, which is harmless but
			// needlessly verbose on the wire.
			lipgloss.Println(ui.Box.Render(link))
			lipgloss.Println()
			lipgloss.Println(ui.Muted.Render(fmt.Sprintf(
				"%s · expires in %s · never stored in plaintext", viewsLabel(views), expiryLabel(hours),
			)))

			if qrFlag {
				lipgloss.Println()
				ui.PrintQR(link)
			}
			if copyFlag {
				if err := ui.CopyToClipboard(link); err != nil {
					ui.PrintWarn("couldn't copy to clipboard: " + err.Error())
				} else {
					ui.PrintSuccess("Copied to clipboard")
				}
			} else {
				lipgloss.Println(ui.Muted.Render("Tip: pass -c/--copy next time to copy the link straight to your clipboard."))
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&fileFlag, "file", "", "encrypt this file instead of a text secret")
	cmd.Flags().StringVar(&expiresFlag, "expires", "", "expiry: 1h, 6h, 24h, 48h, or 7d (default: config file's default, or 48h)")
	cmd.Flags().IntVar(&viewsFlag, "views", 0, fmt.Sprintf("number of views, 1-%d (default: config file's default, or 1)", blinkapi.MaxViews))
	cmd.Flags().BoolVar(&passphraseFlag, "passphrase", false, "require a passphrase to reveal (prompts separately, masked)")
	cmd.Flags().StringVar(&emailFlag, "email", "", "lock the link to this recipient (emails a 6-digit code they must enter)")
	cmd.Flags().StringVar(&notifyFlag, "notify", "", "email this address when the secret is viewed")
	cmd.Flags().BoolVar(&qrFlag, "qr", false, "also print the link as a terminal QR code")
	cmd.Flags().BoolVarP(&copyFlag, "copy", "c", false, "copy the link to the clipboard")
	cmd.Flags().BoolVar(&forceFlag, "force", false, "skip the confirmation prompt for a commonly-blocked file extension")

	return cmd
}

// readSecretInput resolves the secret to encrypt, in priority order: a
// --file path, piped stdin, or (as a last resort) an interactive prompt.
func readSecretInput(filePath string, force bool) (plaintext []byte, isFile bool, filename, mimetype string, err error) {
	if filePath != "" {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, false, "", "", fmt.Errorf("reading %s: %w", filePath, err)
		}
		if len(data) > blinkapi.MaxFilePlaintextBytes {
			return nil, false, "", "", fmt.Errorf("file is too large - max %s", humanBytes(blinkapi.MaxFilePlaintextBytes))
		}
		name := filepath.Base(filePath)
		if len(name) > blinkapi.MaxFilenameLen {
			return nil, false, "", "", fmt.Errorf("filename is too long (max %d characters)", blinkapi.MaxFilenameLen)
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		if blockedExtensions[ext] && !force {
			ok, err := ui.Confirm(fmt.Sprintf(
				".%s files are blocked by Blink's own website by default (not a real security boundary - just a nudge). Share it anyway?", ext,
			))
			if err != nil {
				return nil, false, "", "", err
			}
			if !ok {
				return nil, false, "", "", errors.New("aborted")
			}
		}
		mt := mime.TypeByExtension(filepath.Ext(name))
		if mt == "" {
			mt = "application/octet-stream"
		}
		return data, true, name, mt, nil
	}

	var text string
	if stdinIsPiped() {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, false, "", "", fmt.Errorf("reading stdin: %w", err)
		}
		text = string(data)
	} else {
		text, err = ui.PromptSecretText()
		if err != nil {
			return nil, false, "", "", err
		}
	}
	if text == "" {
		return nil, false, "", "", errors.New("secret is empty")
	}
	if len(text) > blinkapi.MaxSecretPlaintextBytes {
		return nil, false, "", "", fmt.Errorf("secret is too large - max %d KB", blinkapi.MaxSecretPlaintextBytes/1024)
	}
	return []byte(text), false, "", "", nil
}

// resolveExpiryHours accepts "1h"/"6h"/"24h"/"48h"/"7d", a bare hour
// count, or (if s is empty) falls back to the config file's default, then
// the server's own DefaultTTLHours.
func resolveExpiryHours(s string) (int, error) {
	if s == "" {
		if prefs.DefaultExpiresHours != 0 {
			return prefs.DefaultExpiresHours, nil
		}
		return blinkapi.DefaultTTLHours, nil
	}
	s = strings.TrimSpace(strings.ToLower(s))
	switch {
	case strings.HasSuffix(s, "d"):
		days, err := strconv.Atoi(strings.TrimSuffix(s, "d"))
		if err != nil {
			return 0, fmt.Errorf("invalid --expires value %q", s)
		}
		s = strconv.Itoa(days * 24)
	case strings.HasSuffix(s, "h"):
		s = strings.TrimSuffix(s, "h")
	}
	hours, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid --expires value - use one of 1h, 6h, 24h, 48h, 7d")
	}
	if !blinkapi.AllowedTTLHours[hours] {
		return 0, fmt.Errorf("--expires must be one of 1h, 6h, 24h, 48h, 7d")
	}
	return hours, nil
}

func expiryLabel(hours int) string {
	switch hours {
	case 168:
		return "7 days"
	case 1:
		return "1 hour"
	default:
		return fmt.Sprintf("%d hours", hours)
	}
}

func viewsLabel(n int) string {
	if n == 1 {
		return "view once only"
	}
	return fmt.Sprintf("can be viewed %d times", n)
}

func humanBytes(n int) string {
	if n >= 1024*1024 {
		return fmt.Sprintf("%.0f MB", float64(n)/(1024*1024))
	}
	return fmt.Sprintf("%.0f KB", float64(n)/1024)
}
