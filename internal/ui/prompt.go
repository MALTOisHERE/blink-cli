package ui

import (
	"errors"
	"fmt"
	"regexp"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// theme wraps blinkTheme as a huh.Theme: the isDark bool it takes is
// resolved lazily, by huh itself, when the form actually renders - not by
// us up front.
func theme() huh.Theme {
	return huh.ThemeFunc(blinkTheme)
}

// blinkTheme applies Blink's own brand palette to huh's forms, built on
// ThemeBase rather than ThemeCharm - ThemeCharm's indigo/fuchsia accents
// belong to Charm's own branding, not Blink's. Blink has exactly one
// accent color, green (public/style.css's --green, also the PWA's
// theme-color #61cf5a), adaptive the same way styles.go's colors are:
// the dark-mode value is too pale to read on a white terminal, so light
// backgrounds get style.css's darker #2f9e2a instead.
func blinkTheme(isDark bool) *huh.Styles {
	t := huh.ThemeBase(isDark)
	lightDark := lipgloss.LightDark(isDark)

	var (
		normalFg   = lightDark(lipgloss.Color("252"), lipgloss.Color("235"))
		green      = lightDark(lipgloss.Color("#2f9e2a"), lipgloss.Color("#61cf5a"))
		red        = lightDark(lipgloss.Color("#d92d2d"), lipgloss.Color("#ef4444"))
		dim        = lightDark(lipgloss.Color(""), lipgloss.Color("243"))
		buttonText = lightDark(lipgloss.Color("255"), lipgloss.Color("0")) // contrast against the green button background, which flips light/dark the other way
	)

	t.Focused.Base = t.Focused.Base.BorderForeground(green)
	t.Focused.Card = t.Focused.Base
	t.Focused.Title = t.Focused.Title.Foreground(green).Bold(true)
	t.Focused.NoteTitle = t.Focused.NoteTitle.Foreground(green).Bold(true).MarginBottom(1)
	t.Focused.Directory = t.Focused.Directory.Foreground(green)
	t.Focused.Description = t.Focused.Description.Foreground(dim)
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(red)
	t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(red)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(green)
	t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(green)
	t.Focused.PrevIndicator = t.Focused.PrevIndicator.Foreground(green)
	t.Focused.Option = t.Focused.Option.Foreground(normalFg)
	t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(green)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(green)
	t.Focused.SelectedPrefix = lipgloss.NewStyle().Foreground(green).SetString("✓ ")
	t.Focused.UnselectedPrefix = lipgloss.NewStyle().Foreground(dim).SetString("• ")
	t.Focused.UnselectedOption = t.Focused.UnselectedOption.Foreground(normalFg)
	t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(buttonText).Background(green)
	t.Focused.Next = t.Focused.FocusedButton
	t.Focused.BlurredButton = t.Focused.BlurredButton.Foreground(normalFg).Background(lightDark(lipgloss.Color("237"), lipgloss.Color("252")))

	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(green)
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(lightDark(lipgloss.Color("248"), lipgloss.Color("238")))
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(green)

	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()

	t.Group.Title = t.Focused.Title
	t.Group.Description = t.Focused.Description
	return t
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
		Description("The text to encrypt (never sent anywhere in plaintext). Enter submits - shift+enter (or ctrl+j) for a new line. (alt+enter also inserts one, but many terminals, including Windows Terminal, intercept it to toggle fullscreen instead.)").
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
