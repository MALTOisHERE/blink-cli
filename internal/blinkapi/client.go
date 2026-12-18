package blinkapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const defaultUserAgent = "blink-cli"

// Client talks to one Blink server instance over HTTP(S).
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	UserAgent  string
}

// NewClient returns a Client for baseURL (e.g. "https://blink.malto.icu"),
// with a sane default timeout.
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		HTTPClient: &http.Client{Timeout: 20 * time.Second},
		UserAgent:  defaultUserAgent,
	}
}

// errorBody is the shape of every non-2xx JSON response server.js sends.
type errorBody struct {
	Error        string `json:"error"`
	AttemptsLeft int    `json:"attemptsLeft"`
}

// CreateSecret posts an already-encrypted secret and returns its id.
func (c *Client) CreateSecret(ctx context.Context, req CreateRequest) (string, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("blinkapi: encoding request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/secret", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", c.UserAgent)
	httpReq.Header.Set("X-Blink-Client", "cli")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return "", c.friendlyRequestError(err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("blinkapi: reading response: %w", err)
	}

	if resp.StatusCode == http.StatusCreated {
		var out CreateResponse
		if err := json.Unmarshal(raw, &out); err != nil {
			return "", fmt.Errorf("blinkapi: decoding response: %w", err)
		}
		return out.ID, nil
	}

	return "", c.createError(resp.StatusCode, resp.Header, raw)
}

func (c *Client) createError(status int, header http.Header, raw []byte) error {
	var eb errorBody
	_ = json.Unmarshal(raw, &eb)

	if status == http.StatusTooManyRequests {
		return &ErrRateLimited{Message: eb.Error, RetryAfter: retryAfterSeconds(header)}
	}
	if status == http.StatusServiceUnavailable {
		return ErrServerAtCapacity
	}
	msg := eb.Error
	if msg == "" {
		msg = fmt.Sprintf("unexpected response (HTTP %d)", status)
	}
	return &apiError{status: status, message: msg}
}

// RevealSecret fetches an encrypted secret (still-encrypted - decryption
// is the caller's job, see internal/cryptox). keyHashB64 is
// base64(SHA-256(K1)); auth carries an OTP and/or passphrase if a previous
// call indicated one is required.
func (c *Client) RevealSecret(ctx context.Context, id, keyHashB64 string, auth RevealAuth) (*RevealResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api/secret/"+id, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("X-Key-Hash", keyHashB64)
	httpReq.Header.Set("User-Agent", c.UserAgent)
	httpReq.Header.Set("X-Blink-Client", "cli")
	if auth.OTP != "" {
		httpReq.Header.Set("X-OTP", auth.OTP)
	}
	if auth.Passphrase != "" {
		// Mirrors view.js's revealSecret(), which sends the raw passphrase
		// through encodeURIComponent as a header value.
		httpReq.Header.Set("X-Passphrase", encodeURIComponentHeader(auth.Passphrase))
	}

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, c.friendlyRequestError(err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("blinkapi: reading response: %w", err)
	}

	if resp.StatusCode == http.StatusOK {
		var out RevealResponse
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, fmt.Errorf("blinkapi: decoding response: %w", err)
		}
		return &out, nil
	}

	return nil, c.revealError(resp.StatusCode, resp.Header, raw)
}

func (c *Client) revealError(status int, header http.Header, raw []byte) error {
	var eb errorBody
	_ = json.Unmarshal(raw, &eb)

	switch status {
	case http.StatusBadRequest:
		return ErrInvalidKey
	case http.StatusForbidden:
		switch eb.Error {
		case "passphrase_required":
			return &ErrPassphraseRequired{}
		case "invalid_passphrase":
			return &ErrInvalidPassphrase{AttemptsLeft: eb.AttemptsLeft}
		case "otp_required":
			return &ErrOTPRequired{}
		case "invalid_otp":
			return &ErrInvalidOTP{AttemptsLeft: eb.AttemptsLeft}
		}
		return &apiError{status: status, message: eb.Error}
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusGone:
		if eb.Error == "too_many_attempts" {
			return ErrTooManyAttempts
		}
		return ErrExpired
	case http.StatusTooManyRequests:
		return &ErrRateLimited{Message: eb.Error, RetryAfter: retryAfterSeconds(header)}
	default:
		msg := eb.Error
		if msg == "" {
			msg = fmt.Sprintf("unexpected response (HTTP %d)", status)
		}
		return &apiError{status: status, message: msg}
	}
}

// Stats returns the server's running secretsCreated counter.
func (c *Client) Stats(ctx context.Context) (int, error) {
	var out StatsResponse
	if err := c.getJSON(ctx, "/api/stats", &out); err != nil {
		return 0, err
	}
	return out.SecretsCreated, nil
}

// Config returns the server's reported version string.
func (c *Client) Config(ctx context.Context) (string, error) {
	var out ConfigResponse
	if err := c.getJSON(ctx, "/api/config", &out); err != nil {
		return "", err
	}
	return out.Version, nil
}

func (c *Client) getJSON(ctx context.Context, path string, out any) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return err
	}
	httpReq.Header.Set("User-Agent", c.UserAgent)
	httpReq.Header.Set("X-Blink-Client", "cli")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return c.friendlyRequestError(err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("blinkapi: reading response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		var eb errorBody
		_ = json.Unmarshal(raw, &eb)
		msg := eb.Error
		if msg == "" {
			msg = fmt.Sprintf("unexpected response (HTTP %d)", resp.StatusCode)
		}
		return &apiError{status: resp.StatusCode, message: msg}
	}
	return json.Unmarshal(raw, out)
}

// friendlyRequestError turns the raw error http.Client.Do returns for a
// connection-level failure - a *url.Error wrapping things like "dial tcp:
// lookup blink.malto.icu: no such host" - into a short, human message. A
// context cancellation (Ctrl+C mid-request) is passed through unchanged so
// main can still recognize and exit on it quietly.
func (c *Client) friendlyRequestError(err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("could not reach %s: timed out", c.BaseURL)
	case isDNSError(err):
		return fmt.Errorf("could not reach %s: no such host - check the server URL (--server, $BLINK_SERVER, or `blink config get server`)", c.BaseURL)
	case isConnRefused(err):
		return fmt.Errorf("could not reach %s: connection refused - is the server running?", c.BaseURL)
	default:
		// Strip *url.Error's own "Get \"...\": " prefix - it just repeats
		// the URL we're already naming - and surface its wrapped cause.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("could not reach %s: %w", c.BaseURL, err)
	}
}

func isDNSError(err error) bool {
	var dnsErr *net.DNSError
	return errors.As(err, &dnsErr)
}

// isConnRefused checks errors.Is(err, syscall.ECONNREFUSED) first (true on
// Unix), then falls back to the dial error's own message - on Windows, the
// underlying WSAECONNREFUSED errno doesn't satisfy that Is() comparison,
// but net.OpError's Error() text always includes "refused" for this case.
func isConnRefused(err error) bool {
	if errors.Is(err, syscall.ECONNREFUSED) {
		return true
	}
	var opErr *net.OpError
	return errors.As(err, &opErr) && strings.Contains(strings.ToLower(opErr.Error()), "refused")
}

func retryAfterSeconds(header http.Header) int {
	v, err := strconv.Atoi(header.Get("Retry-After"))
	if err != nil {
		return 0
	}
	return v
}

// encodeURIComponentHeader percent-encodes a passphrase the same way
// view.js's encodeURIComponent(auth.passphrase) does before setting it as
// the X-Passphrase header, so non-ASCII/space passphrases survive transit
// the same way they would from a browser.
func encodeURIComponentHeader(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9',
			c == '-' || c == '_' || c == '.' || c == '!' || c == '~' || c == '*' || c == '\'' || c == '(' || c == ')':
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
