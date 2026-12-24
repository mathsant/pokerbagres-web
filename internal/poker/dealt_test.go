package poker

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

func TestDealtHandsOnlyAfterTheEnd(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 24))
	folded, beforeFlop := 0, 0
	for range 2000 {
		h, err := NewHand(randomConfig(rng))
		if err != nil {
			t.Fatal(err)
		}
		playRandom(t, rng, h, func() {
			if d := h.DealtHands(); !h.Finished() && d != nil {
				t.Fatalf("on %v: %v", h.street, d)
			}
		})
		got := h.DealtHands()
		if len(got) != len(h.order) {
			t.Fatalf("%d hands, dealt to %d", len(got), len(h.order))
		}
		for i, d := range got {
			p := h.players[d.Seat]
			if i > 0 && got[i-1].Seat >= d.Seat {
				t.Fatalf("not in seat order: %v", got)
			}
			if d.Folded != p.folded || !slices.Equal(d.HoleCards, p.holeCards) {
				t.Fatalf("seat %d = %+v, want cards %v folded %v", d.Seat, d, p.holeCards, p.folded)
			}
			if (d.Rank != nil) != (len(h.board) >= 3) {
				t.Fatalf("seat %d has rank %v with a board of %d", d.Seat, d.Rank, len(h.board))
			}
			if d.Folded {
				folded++
			}
			if d.Rank == nil {
				beforeFlop++
			}
		}
	}
	if folded == 0 || beforeFlop == 0 {
		t.Fatalf("not covered: %d folded, %d before the flop", folded, beforeFlop)
	}
}

func TestDealtHandsNames(t *testing.T) {
	h := newDealtHand(t, []int64{1000, 1000, 1000}, 0, 25, 50,
		map[int]string{0: "As 2d", 1: "7c 7d", 2: "Kh Qh"}, "Kd 9c 4s Jh 3s")
	play(t, h, call(0), call(1), check(2), fold(1), fold(2))
	got := h.DealtHands()
	if len(got) != 3 || got[1].Rank.Category != eval.OnePair || !got[1].Folded || got[0].Folded {
		t.Fatalf("hands = %+v", got)
	}
	// A copy: changing it does not change the hand.
	got[0].HoleCards[0] = got[1].HoleCards[0]
	if again := h.DealtHands(); !slices.Equal(again[0].HoleCards, mustCards("As 2d")) {
		t.Fatalf("hands changed to %+v", again[0])
	}
}
