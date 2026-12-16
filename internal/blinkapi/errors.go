package blinkapi

import "fmt"

// Sentinel errors for the reveal gates server.js's GET /api/secret/:id can
// return. Callers use errors.Is/errors.As to drive the passphrase/OTP
// retry loop the same way view.js's revealSecret() does.
var (
	ErrNotFound         = &apiError{status: 404, message: "secret not found - it may already have been viewed, or never existed"}
	ErrExpired          = &apiError{status: 410, message: "this link has expired"}
	ErrTooManyAttempts  = &apiError{status: 410, message: "too many incorrect attempts - the secret has been destroyed"}
	ErrInvalidKey       = &apiError{status: 400, message: "invalid key - the link may be corrupted"}
	ErrServerAtCapacity = &apiError{status: 503, message: "server is at capacity, try again shortly"}
)

// ErrPassphraseRequired is returned the first time a passphrase-gated
// secret is fetched, before any passphrase has been supplied.
type ErrPassphraseRequired struct{}

func (e *ErrPassphraseRequired) Error() string {
	return "a passphrase is required to reveal this secret"
}

// ErrInvalidPassphrase is returned for a wrong passphrase; AttemptsLeft
// mirrors the server's own count (5 total, same as OTP).
type ErrInvalidPassphrase struct {
	AttemptsLeft int
}

func (e *ErrInvalidPassphrase) Error() string {
	if e.AttemptsLeft == 1 {
		return "invalid passphrase - 1 attempt remaining"
	}
	return fmt.Sprintf("invalid passphrase - %d attempts remaining", e.AttemptsLeft)
}

// ErrOTPRequired is returned the first time an email-gated secret is
// fetched, before any code has been supplied.
type ErrOTPRequired struct{}

func (e *ErrOTPRequired) Error() string {
	return "a one-time code was emailed to the recipient and is required to reveal this secret"
}

// ErrInvalidOTP is returned for a wrong OTP code.
type ErrInvalidOTP struct {
	AttemptsLeft int
}

func (e *ErrInvalidOTP) Error() string {
	if e.AttemptsLeft == 1 {
		return "invalid code - 1 attempt remaining"
	}
	return fmt.Sprintf("invalid code - %d attempts remaining", e.AttemptsLeft)
}

// ErrRateLimited is returned on a 429, with the server's own message and
// (when sent) a Retry-After in seconds.
type ErrRateLimited struct {
	Message    string
	RetryAfter int
}

func (e *ErrRateLimited) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "rate limited - too many requests"
}

// apiError is the fallback for any other non-2xx response: a plain status
// + server-supplied (or default) message.
type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string { return e.message }

// StatusCode returns the HTTP status code of any error this package
// returns that carries one (every exported error type here does).
func StatusCode(err error) (int, bool) {
	switch e := err.(type) {
	case *apiError:
		return e.status, true
	case *ErrRateLimited:
		return 429, true
	case *ErrPassphraseRequired, *ErrOTPRequired:
		return 403, true
	case *ErrInvalidPassphrase, *ErrInvalidOTP:
		return 403, true
	default:
		_ = e
		return 0, false
	}
}
