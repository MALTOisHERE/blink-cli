package cryptox

import (
	"bytes"
	"strings"
	"testing"
)

func TestPackFileRoundTrip(t *testing.T) {
	for _, name := range []string{"a.txt", "salaires été 🔑.pdf", `R&D <"draft">.md`} {
		content := []byte("contents\x00\xff")
		packed, err := PackFile(name, "text/plain", content)
		if err != nil {
			t.Fatalf("PackFile(%q): %v", name, err)
		}
		if len(packed) != 1024+len(content) {
			t.Errorf("%q: packed size %d gives away the name's length", name, len(packed))
		}
		gotName, gotContent, err := UnpackFile(packed)
		if err != nil || gotName != name || !bytes.Equal(gotContent, content) {
			t.Errorf("UnpackFile = %q, %q, %v; want %q, %q", gotName, gotContent, err, name, content)
		}
	}
}

// Packed as public/shared/file.js in blink does it.
func TestUnpackFileFromWebsite(t *testing.T) {
	header := `{"name":"été.txt","type":"text/plain"}`
	packed := header + strings.Repeat(" ", 1024-len(header)) + "hello"
	name, content, err := UnpackFile([]byte(packed))
	if err != nil || name != "été.txt" || string(content) != "hello" {
		t.Errorf("UnpackFile = %q, %q, %v", name, content, err)
	}
}

func TestPackFileRejectsNameThatDoesNotFit(t *testing.T) {
	if _, err := PackFile(strings.Repeat("a", 1024), "text/plain", nil); err == nil {
		t.Error("expected an error")
	}
}

func TestUnpackFileRejectsUnpackedFile(t *testing.T) {
	for _, in := range []string{"", "short", strings.Repeat("x", 2000)} {
		if _, _, err := UnpackFile([]byte(in)); err == nil {
			t.Errorf("%d bytes without a header: expected an error", len(in))
		}
	}
}
