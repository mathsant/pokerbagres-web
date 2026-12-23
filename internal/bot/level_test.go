package bot

import (
	"errors"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := []struct {
		in   string
		want Level
		err  error
	}{
		{"easy", Easy, nil},
		{"medium", Medium, nil},
		{"hard", Hard, nil},
		{"", "", ErrInvalidLevel},
		{"Hard", "", ErrInvalidLevel},
		{"expert", "", ErrInvalidLevel},
	}
	for _, tt := range tests {
		got, err := ParseLevel(tt.in)
		if got != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("ParseLevel(%q) = %q, %v; want %q, %v", tt.in, got, err, tt.want, tt.err)
		}
	}
}
