package account

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// ErrInvalidSeal is returned by Open for a value that was not sealed by us for
// this purpose, or is too old.
var ErrInvalidSeal = errors.New("account: invalid or expired value")

type sealed struct {
	Value   json.RawMessage `json:"v"`
	Expires int64           `json:"e"`
}

// Seal signs v for a short-lived cookie. The value can be read by its
// browser, not changed. purpose keeps a value of one use out of another.
func Seal(purpose string, v any, expires time.Time, secret []byte) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	raw, err = json.Marshal(sealed{Value: raw, Expires: expires.Unix()})
	if err != nil {
		return "", err
	}
	body := b64.EncodeToString(raw)
	return body + "." + b64.EncodeToString(sealMAC(purpose, body, secret)), nil
}

// Open checks a value made by Seal and decodes it into v.
func Open(purpose, s string, v any, now time.Time, secret []byte) error {
	body, sig, _ := strings.Cut(s, ".")
	got, err := b64.DecodeString(sig)
	if err != nil || !hmac.Equal(got, sealMAC(purpose, body, secret)) {
		return ErrInvalidSeal
	}
	raw, err := b64.DecodeString(body)
	if err != nil {
		return ErrInvalidSeal
	}
	var e sealed
	if json.Unmarshal(raw, &e) != nil || now.Unix() >= e.Expires || json.Unmarshal(e.Value, v) != nil {
		return ErrInvalidSeal
	}
	return nil
}

// sealMAC never collides with the guest cookie, whose signed ids have no ':'.
func sealMAC(purpose, body string, secret []byte) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(purpose + ":" + body))
	return m.Sum(nil)
}
