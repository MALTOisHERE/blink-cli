package cryptox

import (
	"bytes"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	plaintext := []byte("the quick brown fox jumps over the lazy dog")

	enc, err := Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if len(enc.K1) != KeyLen || len(enc.K2) != KeyLen {
		t.Fatalf("K1/K2 must be %d bytes, got %d/%d", KeyLen, len(enc.K1), len(enc.K2))
	}
	if len(enc.IV) != IVLen {
		t.Fatalf("IV must be %d bytes, got %d", IVLen, len(enc.IV))
	}

	got, err := Decrypt(enc.Ciphertext, enc.IV, enc.K1, enc.K2)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("round trip mismatch: got %q want %q", got, plaintext)
	}
}

func TestDecryptWrongKeyFails(t *testing.T) {
	enc, err := Encrypt([]byte("secret"))
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	wrongK1 := make([]byte, KeyLen)
	copy(wrongK1, enc.K1)
	wrongK1[0] ^= 0xFF // flip a bit so K1 XOR K2 no longer equals the real key

	if _, err := Decrypt(enc.Ciphertext, enc.IV, wrongK1, enc.K2); err == nil {
		t.Fatal("expected GCM tag verification to fail with the wrong key, got nil error")
	}
}

func TestDecryptRejectsBadKeyOrIVLength(t *testing.T) {
	enc, err := Encrypt([]byte("x"))
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if _, err := Decrypt(enc.Ciphertext, enc.IV, enc.K1[:16], enc.K2); err != ErrKeyLen {
		t.Fatalf("expected ErrKeyLen, got %v", err)
	}
	if _, err := Decrypt(enc.Ciphertext, enc.IV[:8], enc.K1, enc.K2); err != ErrIVLen {
		t.Fatalf("expected ErrIVLen, got %v", err)
	}
}

func TestHashK1IsDeterministicAndLength(t *testing.T) {
	k1 := bytes.Repeat([]byte{0x42}, KeyLen)
	h1 := HashK1(k1)
	h2 := HashK1(k1)
	if h1 != h2 {
		t.Fatalf("HashK1 must be deterministic: %q != %q", h1, h2)
	}
	// base64 of a 32-byte SHA-256 digest is always 44 chars (43 + one '=' pad),
	// matching server.js's K2_B64_LEN check applied to k1Hash too.
	if len(h1) != 44 {
		t.Fatalf("expected 44-char base64 digest, got %d chars: %q", len(h1), h1)
	}
}

func TestB64RoundTrip(t *testing.T) {
	raw := []byte{0, 1, 2, 253, 254, 255}
	s := B64(raw)
	back, err := FromB64(s)
	if err != nil {
		t.Fatalf("FromB64: %v", err)
	}
	if !bytes.Equal(back, raw) {
		t.Fatalf("B64 round trip mismatch: got %v want %v", back, raw)
	}
}
