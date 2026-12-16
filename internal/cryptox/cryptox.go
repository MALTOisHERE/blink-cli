// Package cryptox implements Blink's client-side crypto: the same
// AES-256-GCM encryption and K1/K2 key split performed by the browser
// (public/app.js, public/view.js) and the extension (extension/crypto.js).
// None of this ever runs on the server - see the Blink README's Key
// architecture table. Interop with Web Crypto is the entire point of this
// package, so every encoding choice here mirrors the browser exactly:
// standard base64 (btoa/atob), a 12-byte GCM IV, and a 32-byte raw AES key
// split as K = K1 XOR K2.
package cryptox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

const (
	// KeyLen is the size in bytes of K, K1 and K2 - a raw AES-256 key.
	KeyLen = 32
	// IVLen is the size in bytes of the AES-GCM nonce.
	IVLen = 12
)

var (
	ErrKeyLen = errors.New("cryptox: key must be 32 bytes")
	ErrIVLen  = errors.New("cryptox: iv must be 12 bytes")
)

// Encrypted holds everything a creation request needs to send, and
// everything K1 needs to be reconstructed from later.
type Encrypted struct {
	Ciphertext []byte // includes the 16-byte GCM tag, same layout Web Crypto returns
	IV         []byte
	K1         []byte
	K2         []byte
}

// Encrypt generates a fresh random key, encrypts plaintext with
// AES-256-GCM, and splits the key into K1/K2 - mirroring app.js's
// encryptSecret()/encryptFile().
func Encrypt(plaintext []byte) (*Encrypted, error) {
	key := make([]byte, KeyLen)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	iv := make([]byte, IVLen)
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ciphertext := gcm.Seal(nil, iv, plaintext, nil)

	k1 := make([]byte, KeyLen)
	if _, err := rand.Read(k1); err != nil {
		return nil, err
	}
	k2 := xor(key, k1)

	return &Encrypted{Ciphertext: ciphertext, IV: iv, K1: k1, K2: k2}, nil
}

// Decrypt reconstructs K = K1 XOR K2 and AES-GCM-decrypts ciphertext -
// mirroring view.js's clientDecrypt(). This is the one place in the whole
// CLI where plaintext comes into existence, same as the browser.
func Decrypt(ciphertext, iv, k1, k2 []byte) ([]byte, error) {
	if len(k1) != KeyLen || len(k2) != KeyLen {
		return nil, ErrKeyLen
	}
	if len(iv) != IVLen {
		return nil, ErrIVLen
	}
	key := xor(k1, k2)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, iv, ciphertext, nil)
}

// HashK1 returns base64(SHA-256(k1)) - sent to the server in place of K1
// itself, at both creation (as k1Hash) and reveal (as the X-Key-Hash
// header), so the server can verify key possession without ever seeing K1.
func HashK1(k1 []byte) string {
	sum := sha256.Sum256(k1)
	return base64.StdEncoding.EncodeToString(sum[:])
}

func xor(a, b []byte) []byte {
	out := make([]byte, len(a))
	for i := range a {
		out[i] = a[i] ^ b[i]
	}
	return out
}

// B64 encodes with standard (btoa/atob-compatible) base64.
func B64(b []byte) string {
	return base64.StdEncoding.EncodeToString(b)
}

// FromB64 decodes standard base64, matching atob.
func FromB64(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}
