package cryptox

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// uuidRE mirrors server.js's UUID_RE exactly (a UUID v4).
var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// k1B64RE mirrors view.js's K1_B64_RE: base64 of exactly 32 raw bytes is
// always 43 chars plus one '=' pad.
var k1B64RE = regexp.MustCompile(`^[A-Za-z0-9+/]{43}=$`)

// unreserved is the exact set of characters JavaScript's encodeURIComponent
// leaves unescaped. Everything else becomes %XX. Matching this precisely
// (rather than Go's url.PathEscape, which has different escaping rules)
// guarantees a link built here decodes identically via the browser's
// decodeURIComponent in view.js.
func encodeURIComponent(s string) string {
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

// BuildLink produces {server}/view/{id}#{encodeURIComponent(base64(k1))},
// the exact shape app.js's btnCreate handler assembles.
func BuildLink(server, id string, k1 []byte) string {
	server = strings.TrimRight(server, "/")
	return fmt.Sprintf("%s/view/%s#%s", server, id, encodeURIComponent(B64(k1)))
}

// ParseLink extracts the secret id and raw K1 bytes from a Blink view
// link, decoding the fragment the same way view.js's init() does
// (decodeURIComponent - NOT the form-encoded "+' means space" variant,
// which would corrupt base64's literal '+'). Accepts a bare id#k1 fragment
// too, so callers can parse what a user pastes even without the full URL.
func ParseLink(link string) (id string, k1 []byte, err error) {
	link = strings.TrimSpace(link)

	hashIdx := strings.IndexByte(link, '#')
	if hashIdx < 0 {
		return "", nil, fmt.Errorf("link is missing its key fragment (the part after '#') - it's incomplete")
	}
	head, fragment := link[:hashIdx], link[hashIdx+1:]

	// url.PathUnescape only decodes %XX sequences and leaves every other
	// byte - including a literal '+' - untouched, which is exactly
	// decodeURIComponent's behavior (unlike url.QueryUnescape, which would
	// turn '+' into a space and corrupt the base64).
	k1B64, err := url.PathUnescape(fragment)
	if err != nil {
		return "", nil, fmt.Errorf("link's key fragment is malformed: %w", err)
	}
	if !k1B64RE.MatchString(k1B64) {
		return "", nil, fmt.Errorf("link's key is missing or corrupted")
	}
	k1, err = FromB64(k1B64)
	if err != nil {
		return "", nil, fmt.Errorf("link's key is not valid base64: %w", err)
	}

	id = head
	if slash := strings.LastIndexByte(head, '/'); slash >= 0 {
		id = head[slash+1:]
	}
	if !uuidRE.MatchString(id) {
		return "", nil, fmt.Errorf("link format is invalid (no valid secret id found)")
	}

	return id, k1, nil
}
