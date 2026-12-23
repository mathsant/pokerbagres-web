package account

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewGuestID(t *testing.T) {
	seen := map[GuestID]bool{}
	for range 1000 {
		id, err := NewGuestID()
		if err != nil {
			t.Fatal(err)
		}
		if len(id) != 22 { // 16 bytes in unpadded base64url
			t.Fatalf("id %q has length %d, want 22", id, len(id))
		}
		if seen[id] {
			t.Fatalf("repeated id %q", id)
		}
		seen[id] = true
	}
}

func TestSignVerify(t *testing.T) {
	secret := []byte("secret")
	id, _ := NewGuestID()
	signed := Sign(id, secret)
	// Not the last character: its low bits are padding, and changing only them
	// leaves the signature as it was.
	dot := strings.IndexByte(signed, '.')

	tests := []struct {
		name   string
		value  string
		secret []byte
		ok     bool
	}{
		{"round trip", signed, secret, true},
		{"other secret", signed, []byte("other"), false},
		{"changed signature", signed[:dot+1] + flip(signed[dot+1]) + signed[dot+2:], secret, false},
		{"changed id", flip(signed[0]) + signed[1:], secret, false},
		{"no dot", strings.ReplaceAll(signed, ".", ""), secret, false},
		{"empty", "", secret, false},
		{"empty id", "." + strings.SplitN(signed, ".", 2)[1], secret, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Verify(tt.value, tt.secret)
			if tt.ok {
				if err != nil || got != id {
					t.Fatalf("Verify = %q, %v; want %q, nil", got, err, id)
				}
				return
			}
			if err == nil {
				t.Fatalf("Verify accepted %q", tt.value)
			}
		})
	}
}

func TestCookieAndFromRequest(t *testing.T) {
	secret := []byte("secret")
	id, _ := NewGuestID()
	c := Cookie(id, secret, true)
	if c.Name != CookieName || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Fatalf("cookie attributes: %+v", c)
	}
	if c.MaxAge != 400*24*60*60 {
		t.Fatalf("MaxAge = %d", c.MaxAge)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if _, ok := FromRequest(r, secret); ok {
		t.Fatal("no cookie should give no guest")
	}
	r.AddCookie(c)
	if got, ok := FromRequest(r, secret); !ok || got != id {
		t.Fatalf("FromRequest = %q, %v", got, ok)
	}
}

func flip(b byte) string {
	if b == 'A' {
		return "B"
	}
	return "A"
}
