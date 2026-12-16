package config

import (
	"runtime"
	"testing"
)

// useTempConfigDir points os.UserConfigDir() at a fresh temp directory,
// whichever environment variable it reads depends on the OS running the test.
func useTempConfigDir(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("AppData", dir)
	case "darwin":
		t.Setenv("HOME", dir)
	default:
		t.Setenv("XDG_CONFIG_HOME", dir)
	}
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	useTempConfigDir(t)
	p, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if p.Server != "" || p.DefaultExpiresHours != 0 {
		t.Fatalf("expected zero-value Prefs, got %+v", p)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	useTempConfigDir(t)

	want := &Prefs{Server: "https://example.com", DefaultExpiresHours: 24, DefaultViews: 3}
	if err := Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if *got != *want {
		t.Fatalf("round trip mismatch: got %+v want %+v", got, want)
	}
}

func TestResolveServerPrecedence(t *testing.T) {
	p := &Prefs{}
	if got := p.ResolveServer("", ""); got != DefaultServer {
		t.Fatalf("expected default server, got %q", got)
	}

	p = &Prefs{Server: "https://from-config.example"}
	if got := p.ResolveServer("", ""); got != "https://from-config.example" {
		t.Fatalf("expected config value, got %q", got)
	}

	if got := p.ResolveServer("", "https://from-env.example"); got != "https://from-env.example" {
		t.Fatalf("expected env to win over config, got %q", got)
	}

	if got := p.ResolveServer("https://from-flag.example", "https://from-env.example"); got != "https://from-flag.example" {
		t.Fatalf("expected flag to win over everything, got %q", got)
	}
}
