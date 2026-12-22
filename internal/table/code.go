package table

import (
	"crypto/rand"
	"errors"
	"strings"
)

// crockford is base32 without I, L, O and U (R6).
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

const codeLen = 8

// ErrInvalidCode is returned by ParseCode.
var ErrInvalidCode = errors.New("table: invalid invite code")

// NewCode returns 8 random Crockford characters (40 bits).
func NewCode() string {
	b := make([]byte, codeLen)
	_, _ = rand.Read(b) // never fails (crypto/rand docs)
	for i := range b {
		b[i] = crockford[b[i]&31]
	}
	return string(b)
}

// ParseCode accepts what a person may type: lowercase, hyphens, spaces around.
func ParseCode(s string) (string, error) {
	s = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), "-", ""))
	if len(s) != codeLen || strings.Trim(s, crockford) != "" {
		return "", ErrInvalidCode
	}
	return s, nil
}
