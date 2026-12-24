package poker

import (
	"slices"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

// DealtHand is what one player held in a finished hand.
type DealtHand struct {
	Seat      int
	HoleCards []card.Card
	Folded    bool
	// Rank is the best hand with the board as it ended; nil before the flop.
	Rank *eval.HandRank
}

// DealtHands returns the cards of everyone who was dealt in, folded or not,
// in seat order. It is nil while the hand runs. Unlike View, it is for tables
// whose players agreed to open every hand after its end.
func (h *Hand) DealtHands() []DealtHand {
	if !h.Finished() {
		return nil
	}
	var out []DealtHand
	for s, p := range h.players {
		if p == nil {
			continue
		}
		d := DealtHand{Seat: s, HoleCards: slices.Clone(p.holeCards), Folded: p.folded}
		if len(h.board) >= 3 {
			r := eval.Evaluate(append(slices.Clone(p.holeCards), h.board...))
			d.Rank = &r
		}
		out = append(out, d)
	}
	return out
}
