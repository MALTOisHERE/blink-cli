package blinkapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewClient(srv.URL)
}

func TestCreateSecretSuccess(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/secret" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body CreateRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decoding body: %v", err)
		}
		if body.Ciphertext == "" || body.IV == "" || body.K2 == "" || body.K1Hash == "" {
			t.Fatalf("missing required field in body: %+v", body)
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(CreateResponse{ID: "0199b2c4-8f3a-4e1b-9c2d-6a7f1e2b3c4d"})
	})

	id, err := c.CreateSecret(context.Background(), CreateRequest{
		Ciphertext: "YWJjZA==", IV: "YWJjZGVmZ2hpams=", K2: "YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXowMTIzNDU=", K1Hash: "YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXowMTIzNDU=",
		ExpiresIn: 48,
	})
	if err != nil {
		t.Fatalf("CreateSecret: %v", err)
	}
	if id != "0199b2c4-8f3a-4e1b-9c2d-6a7f1e2b3c4d" {
		t.Fatalf("unexpected id: %q", id)
	}
}

func TestCreateSecretRateLimited(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "42")
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "slow down"})
	})

	_, err := c.CreateSecret(context.Background(), CreateRequest{})
	var rl *ErrRateLimited
	if !errors.As(err, &rl) {
		t.Fatalf("expected *ErrRateLimited, got %T: %v", err, err)
	}
	if rl.RetryAfter != 42 || rl.Message != "slow down" {
		t.Fatalf("unexpected rate limit error: %+v", rl)
	}
}

func TestRevealSecretSuccess(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/secret/some-id" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("X-Key-Hash") == "" {
			t.Fatal("missing X-Key-Hash header")
		}
		_ = json.NewEncoder(w).Encode(RevealResponse{Ciphertext: "ct", IV: "iv", K2: "k2", ViewsLeft: 0})
	})

	resp, err := c.RevealSecret(context.Background(), "some-id", "hash==", RevealAuth{})
	if err != nil {
		t.Fatalf("RevealSecret: %v", err)
	}
	if resp.Ciphertext != "ct" || resp.ViewsLeft != 0 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestRevealSecretPassphraseFlow(t *testing.T) {
	calls := 0
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		pass := r.Header.Get("X-Passphrase")
		switch pass {
		case "":
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "passphrase_required"})
		case "wrong":
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_passphrase", "attemptsLeft": 3})
		case "correct":
			_ = json.NewEncoder(w).Encode(RevealResponse{Ciphertext: "ct", IV: "iv", K2: "k2", ViewsLeft: 0})
		}
	})

	_, err := c.RevealSecret(context.Background(), "id", "hash==", RevealAuth{})
	var reqErr *ErrPassphraseRequired
	if !errors.As(err, &reqErr) {
		t.Fatalf("expected *ErrPassphraseRequired, got %T: %v", err, err)
	}

	_, err = c.RevealSecret(context.Background(), "id", "hash==", RevealAuth{Passphrase: "wrong"})
	var invErr *ErrInvalidPassphrase
	if !errors.As(err, &invErr) || invErr.AttemptsLeft != 3 {
		t.Fatalf("expected *ErrInvalidPassphrase{3}, got %T: %v", err, err)
	}

	resp, err := c.RevealSecret(context.Background(), "id", "hash==", RevealAuth{Passphrase: "correct"})
	if err != nil {
		t.Fatalf("RevealSecret with correct passphrase: %v", err)
	}
	if resp.Ciphertext != "ct" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if calls != 3 {
		t.Fatalf("expected 3 calls, got %d", calls)
	}
}

func TestRevealSecretOTPFlow(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		otp := r.Header.Get("X-OTP")
		switch otp {
		case "":
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "otp_required"})
		case "000000":
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_otp", "attemptsLeft": 4})
		default:
			_ = json.NewEncoder(w).Encode(RevealResponse{Ciphertext: "ct", IV: "iv", K2: "k2"})
		}
	})

	_, err := c.RevealSecret(context.Background(), "id", "hash==", RevealAuth{})
	var reqErr *ErrOTPRequired
	if !errors.As(err, &reqErr) {
		t.Fatalf("expected *ErrOTPRequired, got %T: %v", err, err)
	}

	_, err = c.RevealSecret(context.Background(), "id", "hash==", RevealAuth{OTP: "000000"})
	var invErr *ErrInvalidOTP
	if !errors.As(err, &invErr) || invErr.AttemptsLeft != 4 {
		t.Fatalf("expected *ErrInvalidOTP{4}, got %T: %v", err, err)
	}
}

func TestRevealSecretNotFoundExpiredDestroyed(t *testing.T) {
	cases := []struct {
		status  int
		body    string
		wantErr error
	}{
		{http.StatusNotFound, `{"error":"not_found"}`, ErrNotFound},
		{http.StatusGone, `{"error":"expired"}`, ErrExpired},
		{http.StatusGone, `{"error":"too_many_attempts"}`, ErrTooManyAttempts},
		{http.StatusBadRequest, `{"error":"Invalid key."}`, ErrInvalidKey},
	}
	for _, tc := range cases {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		})
		_, err := c.RevealSecret(context.Background(), "id", "hash==", RevealAuth{})
		if !errors.Is(err, tc.wantErr) {
			t.Fatalf("status %d: expected %v, got %v", tc.status, tc.wantErr, err)
		}
	}
}

func TestStats(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(StatsResponse{SecretsCreated: 12345})
	})
	n, err := c.Stats(context.Background())
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if n != 12345 {
		t.Fatalf("unexpected count: %d", n)
	}
}
