package account

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

var (
	// ErrInvalidPassword: too short or too long.
	ErrInvalidPassword = errors.New("account: invalid password")
	// ErrCommonPassword: among the most used ones, or the email itself.
	ErrCommonPassword = errors.New("account: common password")
	ErrInvalidEmail   = errors.New("account: invalid email")
)

const (
	minPassword = 8
	maxPassword = 128
)

//go:embed common_passwords.txt
var commonPasswordList string

var commonPasswords = sync.OnceValue(func() map[string]struct{} {
	set := map[string]struct{}{}
	for p := range strings.Lines(commonPasswordList) {
		set[strings.TrimSpace(p)] = struct{}{}
	}
	return set
})

// checkPassword tells whether a person may choose this password. No kind of
// character is required, and nothing is trimmed.
func checkPassword(password, emailKey string) error {
	n := utf8.RuneCountInString(password)
	if !utf8.ValidString(password) || n < minPassword || n > maxPassword {
		return ErrInvalidPassword
	}
	lower := strings.ToLower(password)
	if _, common := commonPasswords()[lower]; common || lower == emailKey {
		return ErrCommonPassword
	}
	return nil
}

// The least OWASP recommends for Argon2id (spec 007, research E1). The values
// travel in the hash, so they can grow without breaking the old ones.
const (
	argonMemory  = 19 * 1024 // KiB
	argonTime    = 2
	argonThreads = 1
	argonSalt    = 16
	argonKey     = 32
)

// hashing limits how many hashes run at once: each takes 19 MiB.
var hashing = make(chan struct{}, 4)

func argon(ctx context.Context, password string, salt []byte, time, memory uint32, threads uint8, size uint32) ([]byte, error) {
	select {
	case hashing <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-hashing }()
	return argon2.IDKey([]byte(password), salt, time, memory, threads, size), nil
}

func hashPassword(ctx context.Context, password string) (string, error) {
	salt := make([]byte, argonSalt)
	_, _ = rand.Read(salt) // never fails
	key, err := argon(ctx, password, salt, argonTime, argonMemory, argonThreads, argonKey)
	if err != nil {
		return "", err
	}
	return encodeHash(salt, key), nil
}

func encodeHash(salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads,
		b64.EncodeToString(salt), b64.EncodeToString(key))
}

// noPassword matches nothing: no password is known to hash to zeros.
var noPassword = encodeHash(make([]byte, argonSalt), make([]byte, argonKey))

// verifyPassword compares a password with a hash. An empty hash, of an account
// that has no password or does not exist, takes as long and never matches.
func verifyPassword(ctx context.Context, hash, password string) (bool, error) {
	missing := hash == ""
	if missing {
		hash = noPassword
	}
	var version int
	var memory, time uint32
	var threads uint8
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errors.New("account: malformed password hash")
	}
	_, err1 := fmt.Sscanf(parts[2], "v=%d", &version)
	_, err2 := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
	salt, err3 := b64.DecodeString(parts[4])
	want, err4 := b64.DecodeString(parts[5])
	if errors.Join(err1, err2, err3, err4) != nil || version != argon2.Version {
		return false, errors.New("account: malformed password hash")
	}
	got, err := argon(ctx, password, salt, time, memory, threads, uint32(len(want)))
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(got, want) == 1 && !missing, nil
}

// emailKey is what makes two emails the same.
func emailKey(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// parseEmail checks an address that a person typed. It accepts only plain
// ASCII ones, which every mail server takes and which cannot carry headers.
func parseEmail(s string) (email, key string, err error) {
	s = strings.TrimSpace(s)
	for _, c := range s {
		if c <= ' ' || c > '~' {
			return "", "", ErrInvalidEmail
		}
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || len(s) > 254 || strings.ContainsAny(s, `"[<`) {
		return "", "", ErrInvalidEmail
	}
	if _, domain, _ := strings.Cut(s, "@"); !strings.Contains(domain, ".") {
		return "", "", ErrInvalidEmail
	}
	return s, emailKey(s), nil
}
