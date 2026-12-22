package table

import (
	"errors"
	"testing"
)

func TestNormalizeNickname(t *testing.T) {
	_, anaKey, err := NormalizeNickname("Ana")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		in       string
		nickname string
		sameKey  bool
		err      error
	}{
		{"plain", "Ana", "Ana", true, nil},
		{"upper", "ANA", "ANA", true, nil},
		{"accent and spaces", " ána ", "ána", true, nil},
		{"decomposed", "A\u0301na", "A\u0301na", true, nil},
		{"different", "Anna", "Anna", false, nil},
		{"twelve runes", "ááááááááááá1", "ááááááááááá1", false, nil},
		{"empty", "   ", "", false, ErrInvalidNickname},
		{"thirteen runes", "ááááááááááá12", "", false, ErrInvalidNickname},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nick, key, err := NormalizeNickname(tt.in)
			if tt.err != nil {
				if !errors.Is(err, tt.err) {
					t.Fatalf("err = %v, want %v", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if nick != tt.nickname {
				t.Fatalf("nickname = %q, want %q", nick, tt.nickname)
			}
			if (key == anaKey) != tt.sameKey {
				t.Fatalf("key %q vs %q, sameKey want %v", key, anaKey, tt.sameKey)
			}
		})
	}
}
