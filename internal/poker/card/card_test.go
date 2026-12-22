package card

import (
	"errors"
	"testing"
)

func TestNewOrderedDeck(t *testing.T) {
	deck := NewOrderedDeck()
	if len(deck) != 52 {
		t.Fatalf("len = %d, want 52", len(deck))
	}
	seen := map[Card]bool{}
	for _, c := range deck {
		if c.Rank < Two || c.Rank > Ace {
			t.Errorf("card %v has rank out of range", c)
		}
		if c.Suit > Clubs {
			t.Errorf("card %v has suit out of range", c)
		}
		if seen[c] {
			t.Errorf("card %v repeated", c)
		}
		seen[c] = true
	}
}

func TestCardStringRoundTrip(t *testing.T) {
	tests := []struct {
		text string
		card Card
	}{
		{"Ks", Card{King, Spades}},
		{"7h", Card{Seven, Hearts}},
		{"Td", Card{Ten, Diamonds}},
		{"Ac", Card{Ace, Clubs}},
		{"2s", Card{Two, Spades}},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			got, err := Parse(tt.text)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.text, err)
			}
			if got != tt.card {
				t.Errorf("Parse(%q) = %v, want %v", tt.text, got, tt.card)
			}
			if s := tt.card.String(); s != tt.text {
				t.Errorf("String() = %q, want %q", s, tt.text)
			}
		})
	}
	for _, c := range NewOrderedDeck() {
		back, err := Parse(c.String())
		if err != nil || back != c {
			t.Errorf("round trip of %v gave %v, %v", c, back, err)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, s := range []string{"", "K", "Kx", "1s", "10s", "ks"} {
		if _, err := Parse(s); !errors.Is(err, ErrInvalid) {
			t.Errorf("Parse(%q) err = %v, want ErrInvalid", s, err)
		}
	}
}
