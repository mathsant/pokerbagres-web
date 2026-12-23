package account

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCheckPassword(t *testing.T) {
	tests := []struct {
		password string
		want     error
	}{
		{"quatro bagres no rio", nil},
		{"çãéîõüñß", nil}, // 8 characters, 16 bytes
		{strings.Repeat("é", 128), nil},
		{"  8 com ", nil}, // spaces count
		{"curta12", ErrInvalidPassword},
		{"çãéîõüñ", ErrInvalidPassword},
		{strings.Repeat("x", 129), ErrInvalidPassword},
		{"\xff\xfe\xfd\xfc\xfb\xfa\xf9\xf8", ErrInvalidPassword},
		{"12345678", ErrCommonPassword},
		{"PassWord1", ErrCommonPassword},
		{"senha123", ErrCommonPassword},
		{"ANA.bagre@example.com", ErrCommonPassword},
	}
	for _, tt := range tests {
		if err := checkPassword(tt.password, "ana.bagre@example.com"); !errors.Is(err, tt.want) {
			t.Errorf("%q: %v, want %v", tt.password, err, tt.want)
		}
	}
}

func TestPasswordHash(t *testing.T) {
	ctx := t.Context()
	long := strings.Repeat("é", 128)
	hash, err := hashPassword(ctx, long)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("hash = %q", hash)
	}
	if again, _ := hashPassword(ctx, long); again == hash {
		t.Fatal("the same salt twice")
	}
	verify := func(hash, password string) bool {
		t.Helper()
		ok, err := verifyPassword(ctx, hash, password)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !verify(hash, long) || verify(hash, long[:len(long)-2]) || verify(hash, long+" ") {
		t.Fatal("wrong comparison")
	}
	if verify("", "") || verify("", long) {
		t.Fatal("an account with no password accepted one")
	}
	if _, err := verifyPassword(ctx, "$argon2id$broken", long); err == nil {
		t.Fatal("a broken hash was not reported")
	}

	// Waiting for a turn ends with the request.
	for range cap(hashing) {
		hashing <- struct{}{}
	}
	defer func() {
		for range cap(hashing) {
			<-hashing
		}
	}()
	gone, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := hashPassword(gone, long); !errors.Is(err, context.Canceled) {
		t.Fatalf("busy: %v", err)
	}
}

func TestParseEmail(t *testing.T) {
	for in, key := range map[string]string{
		"ana@example.com":         "ana@example.com",
		" Ana.B+1@Example.COM \t": "ana.b+1@example.com",
	} {
		email, got, err := parseEmail(in)
		if err != nil || got != key || email != strings.TrimSpace(in) {
			t.Errorf("%q = %q, %q, %v", in, email, got, err)
		}
	}
	for _, in := range []string{
		"", "ana", "ana@", "@example.com", "ana@localhost", "a b@example.com", "Ana <ana@example.com>",
		"ana@example.com, bia@example.com", "ana@example.com\r\nBcc: x@example.com", "aná@example.com",
		`"a b"@example.com`, "ana@[127.0.0.1]", strings.Repeat("a", 250) + "@example.com",
	} {
		if _, _, err := parseEmail(in); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("%q accepted: %v", in, err)
		}
	}
}
