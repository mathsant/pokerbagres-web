package table

import (
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

func TestCryptoShuffle(t *testing.T) {
	a, b := CryptoShuffle(), CryptoShuffle()
	if len(a) != 52 {
		t.Fatalf("deck has %d cards", len(a))
	}
	seen := map[card.Card]bool{}
	for _, c := range a {
		if seen[c] {
			t.Fatalf("repeated card %v", c)
		}
		seen[c] = true
	}
	if slices.Equal(a, b) {
		t.Fatal("two shuffles gave the same order")
	}
}
