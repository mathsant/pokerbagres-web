package table

import (
	"strings"
	"testing"
)

func TestNewCode(t *testing.T) {
	seen := map[string]bool{}
	for range 10000 {
		c := NewCode()
		if len(c) != 8 {
			t.Fatalf("code %q has length %d", c, len(c))
		}
		if strings.ContainsAny(c, "ILOU") || strings.Trim(c, crockford) != "" {
			t.Fatalf("code %q outside the alphabet", c)
		}
		if seen[c] {
			t.Fatalf("repeated code %q", c)
		}
		seen[c] = true
	}
}

func TestParseCode(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"7K2QM9XA", "7K2QM9XA", true},
		{"7k2q-m9xa", "7K2QM9XA", true},
		{" 7K2Q-M9XA ", "7K2QM9XA", true},
		{"7K2QM9X", "", false},
		{"7K2QM9XAB", "", false},
		{"7K2QM9XI", "", false},
		{"7K2QM9X!", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, err := ParseCode(tt.in)
		if tt.ok != (err == nil) || got != tt.want {
			t.Errorf("ParseCode(%q) = %q, %v; want %q ok=%v", tt.in, got, err, tt.want, tt.ok)
		}
	}
}
