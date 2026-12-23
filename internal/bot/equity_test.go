package bot

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

func cards(t testing.TB, ss ...string) []card.Card {
	t.Helper()
	out := make([]card.Card, 0, len(ss))
	for _, s := range ss {
		c, err := card.Parse(s)
		if err != nil {
			t.Fatalf("parse %q: %v", s, err)
		}
		out = append(out, c)
	}
	return out
}

func seeded(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) }

func TestEquity(t *testing.T) {
	tests := []struct {
		name      string
		hole      []string
		board     []string
		opponents int
		want, tol float64
	}{
		{"aces preflop heads-up", []string{"As", "Ah"}, nil, 1, 0.85, 0.04},
		{"seven-two preflop heads-up", []string{"7c", "2d"}, nil, 1, 0.35, 0.05},
		{"royal flush on the river", []string{"As", "Ks"}, []string{"Qs", "Js", "Ts", "2d", "3c"}, 3, 1, 0},
		{"board plays, everyone splits", []string{"2c", "3d"}, []string{"As", "Ks", "Qs", "Js", "Ts"}, 1, 0.5, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := equity(cards(t, tt.hole...), cards(t, tt.board...), tt.opponents, 4000, seeded(1))
			if math.Abs(got-tt.want) > tt.tol {
				t.Fatalf("equity = %.3f, want %.2f ± %.2f", got, tt.want, tt.tol)
			}
		})
	}
}

func TestEquityMoreOpponentsIsLower(t *testing.T) {
	hole := cards(t, "Kd", "Kc")
	one := equity(hole, nil, 1, 3000, seeded(2))
	five := equity(hole, nil, 5, 3000, seeded(2))
	if five >= one {
		t.Fatalf("equity with 5 opponents %.3f, with 1 %.3f: want lower", five, one)
	}
}

func TestUnseen(t *testing.T) {
	hole := cards(t, "As", "Ah")
	board := cards(t, "2d", "3c", "Kd")
	rest := unseen(hole, board)
	if len(rest) != 52-5 {
		t.Fatalf("unseen has %d cards, want 47", len(rest))
	}
	for _, c := range append(hole, board...) {
		if slices.Contains(rest, c) {
			t.Fatalf("unseen holds a known card %s", c)
		}
	}
}
