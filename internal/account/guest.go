// Package account holds player identity: guests, known by a random id in a signed
// cookie, and accounts, which sign in with Google and have sessions.
package account

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
)

// GuestID identifies one browser. It is the only identity of a guest.
type GuestID string

// CookieName is the cookie that carries the signed guest id.
const CookieName = "pb_guest"

const cookieMaxAge = 400 * 24 * 60 * 60 // 400 days, the browser limit

// ErrInvalidCookie is returned by Verify for a value that was not signed by us.
var ErrInvalidCookie = errors.New("account: invalid guest cookie")

var b64 = base64.RawURLEncoding

// NewGuestID returns 16 random bytes in base64url.
func NewGuestID() (GuestID, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return GuestID(b64.EncodeToString(b)), nil
}

// Sign returns "<id>.<HMAC-SHA256 of id>".
func Sign(id GuestID, secret []byte) string {
	return string(id) + "." + b64.EncodeToString(mac(id, secret))
}

// Verify checks a value produced by Sign and returns its id.
func Verify(value string, secret []byte) (GuestID, error) {
	id, sig, ok := strings.Cut(value, ".")
	if !ok || id == "" {
		return "", ErrInvalidCookie
	}
	got, err := b64.DecodeString(sig)
	if err != nil || !hmac.Equal(got, mac(GuestID(id), secret)) {
		return "", ErrInvalidCookie
	}
	return GuestID(id), nil
}

// Cookie builds the guest cookie. secure is false only in local development.
func Cookie(id GuestID, secret []byte, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    Sign(id, secret),
		Path:     "/",
		MaxAge:   cookieMaxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
}

// FromRequest returns the guest of a valid cookie in r.
func FromRequest(r *http.Request, secret []byte) (GuestID, bool) {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return "", false
	}
	id, err := Verify(c.Value, secret)
	return id, err == nil
}

func mac(id GuestID, secret []byte) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(id))
	return m.Sum(nil)
}
