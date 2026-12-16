package ui

import (
	"errors"
	"fmt"
	"regexp"

	"charm.land/huh/v2"
)

// theme wraps huh.ThemeCharm as a huh.Theme: the isDark bool it takes is
// resolved lazily, by huh itself, when the form actually renders - not by
// us up front.
func theme() huh.Theme {
	return huh.ThemeFunc(huh.ThemeCharm)
}

// PromptSecretText asks for the secret to encrypt, as a plain (unmasked)
// multi-line field - the same way Blink's own website presents it (a plain
// <textarea>, not a password field; see public/index.html). Only the
// passphrase and link fields below are masked, since those specifically
// carry key material.
func PromptSecretText() (string, error) {
	var secret string
	f := huh.NewText().
		Title("Secret").
		Description("The text to encrypt. Never sent anywhere in plaintext.").
		Validate(func(s string) error {
			if s == "" {
				return errors.New("secret cannot be empty")
			}
			return nil
		}).
		Value(&secret)
	if err := f.WithTheme(theme()).Run(); err != nil {
		return "", err
	}
	return secret, nil
}

// PromptPassphrase asks for a passphrase, masked, with Blink's own
// length bounds (server.js's PASSPHRASE_MIN/MAX_LEN).
func PromptPassphrase(minLen, maxLen int) (string, error) {
	var pass string
	f := huh.NewInput().
		Title("Passphrase").
		Description(fmt.Sprintf("%d-%d characters.", minLen, maxLen)).
		EchoMode(huh.EchoModePassword).
		Validate(func(s string) error {
			if len(s) < minLen || len(s) > maxLen {
				return fmt.Errorf("must be %d-%d characters", minLen, maxLen)
			}
			return nil
		}).
		Value(&pass)
	if err := f.WithTheme(theme()).Run(); err != nil {
		return "", err
	}
	return pass, nil
}

var otpRE = regexp.MustCompile(`^\d{6}$`)

// PromptOTP asks for the 6-digit email verification code. Not masked -
// it's a short-lived, single-use code mailed to the recipient, not key
// material (view.js's own otp-input field isn't masked either).
func PromptOTP() (string, error) {
	var otp string
	f := huh.NewInput().
		Title("Verification code").
		Description("The 6-digit code emailed to the recipient.").
		Validate(func(s string) error {
			if !otpRE.MatchString(s) {
				return errors.New("must be exactly 6 digits")
			}
			return nil
		}).
		Value(&otp)
	if err := f.WithTheme(theme()).Run(); err != nil {
		return "", err
	}
	return otp, nil
}

// PromptLink asks the user to paste a Blink link, masked - it carries K1,
// the half of the decryption key that must never be persisted anywhere
// (including shell history, which this prompt avoids: it's never argv).
func PromptLink() (string, error) {
	var link string
	f := huh.NewInput().
		Title("Blink link").
		Description("Paste the full link, or just the id#key part.").
		EchoMode(huh.EchoModePassword).
		Validate(func(s string) error {
			if s == "" {
				return errors.New("a link is required")
			}
			return nil
		}).
		Value(&link)
	if err := f.WithTheme(theme()).Run(); err != nil {
		return "", err
	}
	return link, nil
}

// Confirm asks a yes/no question, defaulting to no for anything
// destructive (e.g. overwriting a file).
func Confirm(title string) (bool, error) {
	var ok bool
	f := huh.NewConfirm().
		Title(title).
		Affirmative("Yes").
		Negative("No").
		Value(&ok)
	if err := f.WithTheme(theme()).Run(); err != nil {
		return false, err
	}
	return ok, nil
}
