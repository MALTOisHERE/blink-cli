// Package config persists the CLI's non-secret preferences only: which
// server to talk to, and default expiry/views for `blink create`. Blink has
// no accounts and no session tokens, so there is nothing sensitive to ever
// put in this file - it is plain, human-editable JSON, safe to back up,
// sync, or commit to a dotfiles repo.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// DefaultServer matches the browser extension's own default
// (extension/config.js's BLINK_API_BASE) - the hosted instance at
// blink.malto.icu. Self-hosters override it via --server, BLINK_SERVER, or
// this config file.
const DefaultServer = "https://blink.malto.icu"

// Prefs is the whole contents of the config file. Every field is optional;
// the zero value means "use the built-in default."
type Prefs struct {
	Server              string `json:"server,omitempty"`
	DefaultExpiresHours int    `json:"defaultExpiresHours,omitempty"`
	DefaultViews        int    `json:"defaultViews,omitempty"`
	NoColor             bool   `json:"noColor,omitempty"`
}

// Path returns the config file's location: os.UserConfigDir()/blink-cli/config.json
// (e.g. ~/.config/blink-cli/config.json on Linux, %AppData%\blink-cli\config.json
// on Windows, ~/Library/Application Support/blink-cli/config.json on macOS).
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "blink-cli", "config.json"), nil
}

// Load reads the config file, returning an empty (all-defaults) Prefs if it
// doesn't exist yet.
func Load() (*Prefs, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Prefs{}, nil
	}
	if err != nil {
		return nil, err
	}
	var p Prefs
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// Save writes p to the config file, creating its directory if needed.
func Save(p *Prefs) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

// ResolveServer applies the precedence order documented for --server: an
// explicit flag value wins, then BLINK_SERVER, then the config file, then
// the built-in default.
func (p *Prefs) ResolveServer(flagValue, envValue string) string {
	if flagValue != "" {
		return flagValue
	}
	if envValue != "" {
		return envValue
	}
	if p.Server != "" {
		return p.Server
	}
	return DefaultServer
}
