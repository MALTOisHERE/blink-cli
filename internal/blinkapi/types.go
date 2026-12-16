// Package blinkapi is a typed HTTP client for the Blink server's two
// secret-sharing endpoints (POST /api/secret, GET /api/secret/:id) plus
// /api/stats and /api/config. It sends and receives only already-encrypted
// material - see internal/cryptox for the crypto itself - exactly what
// server.js's own route handlers expect, field for field.
package blinkapi

// Protocol limits mirrored from server.js (lines ~279-494), so the CLI can
// give an honest error before a round trip instead of surfacing a bare 400.
const (
	MaxSecretPlaintextBytes = 10 * 1024       // MAX_SECRET_BYTES in app.js
	MaxFilePlaintextBytes   = 5 * 1024 * 1024 // MAX_FILE_BYTES in app.js
	MaxFilenameLen          = 255             // MAX_FILENAME_LEN
	MaxViews                = 5               // MAX_VIEWS
	DefaultTTLHours         = 48              // DEFAULT_TTL_HOURS
	PassphraseMinLen        = 4               // PASSPHRASE_MIN_LEN
	PassphraseMaxLen        = 128             // PASSPHRASE_MAX_LEN
)

// AllowedTTLHours mirrors server.js's ALLOWED_TTL_HOURS set.
var AllowedTTLHours = map[int]bool{1: true, 6: true, 24: true, 48: true, 168: true}

// CreateRequest is the JSON body for POST /api/secret, matching app.js's
// btnCreate handler field for field.
type CreateRequest struct {
	Ciphertext     string `json:"ciphertext"`
	IV             string `json:"iv"`
	K2             string `json:"k2"`
	K1Hash         string `json:"k1Hash"`
	ExpiresIn      int    `json:"expiresIn"`
	RecipientEmail string `json:"recipientEmail,omitempty"`
	IsFile         bool   `json:"isFile,omitempty"`
	Filename       string `json:"filename,omitempty"`
	Mimetype       string `json:"mimetype,omitempty"`
	Views          int    `json:"views,omitempty"`
	Passphrase     string `json:"passphrase,omitempty"`
	NotifyEmail    string `json:"notifyEmail,omitempty"`
}

// CreateResponse is the 201 JSON body from POST /api/secret.
type CreateResponse struct {
	ID string `json:"id"`
}

// RevealAuth carries the optional gates a reveal may need to satisfy.
type RevealAuth struct {
	OTP        string
	Passphrase string
}

// RevealResponse is the 200 JSON body from GET /api/secret/:id - still
// fully encrypted; decrypting it is the caller's job (internal/cryptox).
type RevealResponse struct {
	Ciphertext string `json:"ciphertext"`
	IV         string `json:"iv"`
	K2         string `json:"k2"`
	IsFile     bool   `json:"isFile"`
	Filename   string `json:"filename"`
	Mimetype   string `json:"mimetype"`
	ViewsLeft  int    `json:"viewsLeft"`
}

// StatsResponse is the body of GET /api/stats.
type StatsResponse struct {
	SecretsCreated int `json:"secretsCreated"`
}

// ConfigResponse is the body of GET /api/config.
type ConfigResponse struct {
	Version string `json:"version"`
}
