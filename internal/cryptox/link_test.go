package cryptox

import (
	"bytes"
	"crypto/rand"
	"strings"
	"testing"
)

const testUUID = "0199b2c4-8f3a-4e1b-9c2d-6a7f1e2b3c4d"

func TestBuildParseLinkRoundTrip(t *testing.T) {
	for i := 0; i < 200; i++ {
		k1 := make([]byte, KeyLen)
		if _, err := rand.Read(k1); err != nil {
			t.Fatalf("rand.Read: %v", err)
		}

		link := BuildLink("https://blink.malto.icu", testUUID, k1)
		id, gotK1, err := ParseLink(link)
		if err != nil {
			t.Fatalf("ParseLink(%q): %v", link, err)
		}
		if id != testUUID {
			t.Fatalf("id mismatch: got %q want %q", id, testUUID)
		}
		if !bytes.Equal(gotK1, k1) {
			t.Fatalf("k1 mismatch: got %x want %x", gotK1, k1)
		}
	}
}

func TestBuildLinkEscapesBase64SpecialChars(t *testing.T) {
	// k1[0] = 0xFB's top 6 bits are 111110 = base64 '+'; a run of 0xFF
	// bytes base64-encodes to '/'. Both must survive encodeURIComponent
	// as %2B/%2F, exactly like app.js's own encodeURIComponent(k1) call -
	// a browser pasting this link must decodeURIComponent it back intact.
	k1 := bytes.Repeat([]byte{0xFF}, KeyLen)
	k1[0] = 0xFB

	link := BuildLink("https://blink.malto.icu", testUUID, k1)
	frag := link[strings.IndexByte(link, '#')+1:]
	if strings.ContainsAny(frag, "+/") {
		t.Fatalf("fragment must not contain a raw '+' or '/', got %q", frag)
	}
	if !strings.Contains(frag, "%2B") && !strings.Contains(frag, "%2F") {
		t.Fatalf("expected percent-encoded '+' or '/' in fragment, got %q", frag)
	}

	_, gotK1, err := ParseLink(link)
	if err != nil {
		t.Fatalf("ParseLink: %v", err)
	}
	if !bytes.Equal(gotK1, k1) {
		t.Fatalf("k1 mismatch after escaping round trip: got %x want %x", gotK1, k1)
	}
}

func TestParseLinkRejectsMissingFragment(t *testing.T) {
	if _, _, err := ParseLink("https://blink.malto.icu/view/" + testUUID); err == nil {
		t.Fatal("expected an error for a link with no '#' fragment")
	}
}

func TestParseLinkRejectsBadUUID(t *testing.T) {
	k1 := make([]byte, KeyLen)
	link := BuildLink("https://blink.malto.icu", "not-a-uuid", k1)
	if _, _, err := ParseLink(link); err == nil {
		t.Fatal("expected an error for an invalid secret id")
	}
}

func TestParseLinkRejectsCorruptKey(t *testing.T) {
	if _, _, err := ParseLink("https://blink.malto.icu/view/" + testUUID + "#not-valid-base64!!"); err == nil {
		t.Fatal("expected an error for a corrupted key fragment")
	}
}

func TestParseLinkAcceptsBareFragmentWithoutFullURL(t *testing.T) {
	k1 := make([]byte, KeyLen)
	if _, err := rand.Read(k1); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	bare := testUUID + "#" + encodeURIComponent(B64(k1))
	id, gotK1, err := ParseLink(bare)
	if err != nil {
		t.Fatalf("ParseLink(%q): %v", bare, err)
	}
	if id != testUUID || !bytes.Equal(gotK1, k1) {
		t.Fatal("bare id#fragment form did not parse correctly")
	}
}
