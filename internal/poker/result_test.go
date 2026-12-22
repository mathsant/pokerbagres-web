package poker

import (
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

func TestResultOnlyWhenFinished(t *testing.T) {
	h := newTestHand(t, []int64{1000, 1000, 1000}, 0)
	if _, ok := h.Result(); ok {
		t.Fatal("result available while the hand is running")
	}
	play(t, h, raise(0, 200), fold(1), fold(2))
	r, ok := h.Result()
	if !ok {
		t.Fatal("no result after the hand ended")
	}
	// won without showdown: no rank, nothing shown, refund of the uncalled raise
	want := []PotResult{{Amount: 125, Winners: []Award{{Seat: 0, Amount: 125}}}}
	if len(r.Pots) != 1 || r.Pots[0].Amount != want[0].Amount || len(r.Pots[0].Winners) != 1 ||
		r.Pots[0].Winners[0] != want[0].Winners[0] {
		t.Errorf("pots = %+v, want %+v", r.Pots, want)
	}
	if len(r.Shown) != 0 {
		t.Errorf("cards shown without showdown: %+v", r.Shown)
	}
	if r.Refund == nil || *r.Refund != (Refund{Seat: 0, Amount: 150}) {
		t.Errorf("refund = %v, want seat 0 gets 150", r.Refund)
	}
	if !slices.Equal(r.FinalStacks, []int64{1075, 975, 950}) {
		t.Errorf("final stacks = %v", r.FinalStacks)
	}
}

func TestResultAtShowdown(t *testing.T) {
	// scenario 4 at the table: K♠ 7♥ against Q♠ Q♦ on K♦ 7♣ 2♠ J♥ 4♠.
	h := newDealtHand(t, []int64{1000, 1000, 0, 1000}, 0, 25, 50,
		map[int]string{0: "Ks 7h", 1: "Qs Qd", 3: "9c 8c"}, "Kd 7c 2s Jh 4s")
	play(t, h, call(0), fold(1), check(3),
		check(3), check(0), check(3), check(0), check(3), check(0))
	r, ok := h.Result()
	if !ok {
		t.Fatal("hand not finished")
	}
	if len(r.Pots) != 1 || len(r.Pots[0].Winners) != 1 {
		t.Fatalf("pots = %+v, want one pot with one winner", r.Pots)
	}
	w := r.Pots[0].Winners[0]
	if w.Seat != 0 || w.Amount != 125 {
		t.Errorf("winner = seat %d amount %d, want seat 0 amount 125", w.Seat, w.Amount)
	}
	if w.Rank == nil || w.Rank.Category != eval.TwoPair || !slices.Equal(w.Rank.Ranks, []card.Rank{card.King, card.Seven, card.Jack}) || len(w.Rank.Cards) != 5 {
		t.Errorf("winner rank = %+v, want two pair kings and sevens with 5 cards", w.Rank)
	}
	var seats []int
	for _, s := range r.Shown {
		seats = append(seats, s.Seat)
		if len(s.HoleCards) != 2 || len(s.Rank.Cards) != 5 {
			t.Errorf("shown hand of seat %d incomplete: %+v", s.Seat, s)
		}
	}
	if !slices.Equal(seats, []int{3, 0}) {
		t.Errorf("shown seats = %v, want [3 0] (everyone at showdown, never the folded seat 1)", seats)
	}
	if !slices.Equal(r.FinalStacks, []int64{1075, 975, 0, 950}) {
		t.Errorf("final stacks = %v", r.FinalStacks)
	}
}
