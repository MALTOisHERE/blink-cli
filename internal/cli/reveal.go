package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/MALTOisHERE/blink-cli/internal/blinkapi"
	"github.com/MALTOisHERE/blink-cli/internal/cryptox"
	"github.com/MALTOisHERE/blink-cli/internal/ui"
)

func newRevealCmd() *cobra.Command {
	var (
		outFlag   string
		copyFlag  bool
		quietFlag bool
		forceFlag bool
	)

	cmd := &cobra.Command{
		Use:   "reveal [link]",
		Short: "Reveal a Blink secret - this destroys it (or consumes one view)",
		Long: "Reveal a Blink secret. This is a one-time action: the server destroys\n" +
			"the secret as soon as this succeeds (or decrements it, for a multi-view\n" +
			"link) - there's no way to read it again after this.\n\n" +
			"Passing the link as an argument leaves it in your shell history and\n" +
			"visible to other processes on this machine via `ps`, because it\n" +
			"carries half the decryption key (K1). Prefer piping it in, or running\n" +
			"`blink reveal` with no argument for a masked interactive prompt:\n" +
			"  - cat link.txt | blink reveal\n" +
			"  - blink reveal            (prompts, input hidden)",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := cmdContext()
			defer cancel()

			rawLink, err := resolveLinkInput(args)
			if err != nil {
				return err
			}
			id, k1, err := cryptox.ParseLink(rawLink)
			if err != nil {
				return fmt.Errorf("that doesn't look like a valid Blink link: %w", err)
			}

			resp, err := revealWithRetries(ctx, client(), id, cryptox.HashK1(k1))
			if err != nil {
				return err
			}

			ciphertext, err := cryptox.FromB64(resp.Ciphertext)
			if err != nil {
				return fmt.Errorf("server sent malformed ciphertext: %w", err)
			}
			iv, err := cryptox.FromB64(resp.IV)
			if err != nil {
				return fmt.Errorf("server sent malformed iv: %w", err)
			}
			k2, err := cryptox.FromB64(resp.K2)
			if err != nil {
				return fmt.Errorf("server sent malformed key material: %w", err)
			}

			plaintext, err := cryptox.Decrypt(ciphertext, iv, k1, k2)
			if err != nil {
				return fmt.Errorf("decryption failed - the link may be corrupted: %w", err)
			}

			if resp.IsFile {
				name, content, err := cryptox.UnpackFile(plaintext)
				if err != nil {
					// The view is spent, so keep what came rather than lose it.
					ui.PrintWarn(err.Error())
					content = plaintext
				}
				return writeRevealedFile(content, name, outFlag, forceFlag, resp.ViewsLeft)
			}
			return printRevealedSecret(plaintext, resp.ViewsLeft, copyFlag, quietFlag)
		},
	}

	cmd.Flags().StringVar(&outFlag, "out", "", "write a revealed file secret to this path (default: its original filename, in the current directory)")
	cmd.Flags().BoolVarP(&copyFlag, "copy", "c", false, "copy a revealed text secret to the clipboard instead of printing it")
	cmd.Flags().BoolVarP(&quietFlag, "quiet", "q", false, "print only the bare secret, no decoration - safe to pipe")
	cmd.Flags().BoolVar(&forceFlag, "force", false, "overwrite an existing file without asking")

	return cmd
}

// resolveLinkInput reads the link to reveal, in priority order: the
// positional argument, piped stdin, or a masked interactive prompt.
func resolveLinkInput(args []string) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	if stdinIsPiped() {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("reading stdin: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	}
	return ui.PromptLink()
}

// revealWithRetries drives the same passphrase/OTP retry loop view.js's
// revealSecret() does: ask the server, and if it asks back for a
// passphrase or code, prompt for it and try again.
func revealWithRetries(ctx context.Context, c *blinkapi.Client, id, keyHash string) (*blinkapi.RevealResponse, error) {
	var auth blinkapi.RevealAuth
	for {
		resp, err := c.RevealSecret(ctx, id, keyHash, auth)
		if err == nil {
			return resp, nil
		}

		var passReq *blinkapi.ErrPassphraseRequired
		var passInv *blinkapi.ErrInvalidPassphrase
		var otpReq *blinkapi.ErrOTPRequired
		var otpInv *blinkapi.ErrInvalidOTP
		switch {
		case errors.As(err, &passReq):
			pp, perr := ui.PromptPassphrase(blinkapi.PassphraseMinLen, blinkapi.PassphraseMaxLen)
			if perr != nil {
				return nil, perr
			}
			auth.Passphrase = pp
		case errors.As(err, &passInv):
			ui.PrintWarn(passInv.Error())
			pp, perr := ui.PromptPassphrase(blinkapi.PassphraseMinLen, blinkapi.PassphraseMaxLen)
			if perr != nil {
				return nil, perr
			}
			auth.Passphrase = pp
		case errors.As(err, &otpReq):
			otp, oerr := ui.PromptOTP()
			if oerr != nil {
				return nil, oerr
			}
			auth.OTP = otp
		case errors.As(err, &otpInv):
			ui.PrintWarn(otpInv.Error())
			otp, oerr := ui.PromptOTP()
			if oerr != nil {
				return nil, oerr
			}
			auth.OTP = otp
		default:
			return nil, err
		}
	}
}

func writeRevealedFile(content []byte, name, outFlag string, force bool, viewsLeft int) error {
	path := outFlag
	if path == "" {
		path = filepath.Base(name)
		if path == "" || path == "." {
			path = "blink-secret"
		}
	}
	if _, err := os.Stat(path); err == nil && !force {
		ok, err := ui.Confirm(fmt.Sprintf("%s already exists - overwrite it?", path))
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("not overwriting %s (use --out to pick a different path)", path)
		}
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	ui.PrintSuccess(fmt.Sprintf("Saved to %s", path))
	printViewsLeft(viewsLeft)
	return nil
}

func printRevealedSecret(plaintext []byte, viewsLeft int, copyFlag, quietFlag bool) error {
	switch {
	case copyFlag:
		if err := ui.CopyToClipboard(string(plaintext)); err != nil {
			return fmt.Errorf("copying to clipboard: %w", err)
		}
		ui.PrintSuccess("Copied to clipboard")
		printViewsLeft(viewsLeft)
	case quietFlag:
		fmt.Fprintln(os.Stdout, string(plaintext))
	default:
		lipgloss.Println(ui.Box.Render(string(plaintext)))
		printViewsLeft(viewsLeft)
	}
	return nil
}

func printViewsLeft(viewsLeft int) {
	if viewsLeft > 0 {
		lipgloss.Println(ui.Muted.Render(fmt.Sprintf(
			"can still be viewed %d more time%s before it is destroyed", viewsLeft, plural(viewsLeft),
		)))
		return
	}
	lipgloss.Println(ui.Muted.Render("this secret has now been destroyed"))
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
