package poker

import (
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

// HandResult is how the hand ended.
type HandResult struct {
	Pots []PotResult
	// Refund is the uncalled part of the largest bet, if any.
	Refund *Refund
	// Shown are the hands revealed at showdown; empty when everyone else folded.
	Shown       []ShownHand
	FinalStacks []int64 // by seat
}

// PotResult is one pot and who took it.
type PotResult struct {
	Amount  int64
	Winners []Award
}

// Award is what one winner received from a pot. Rank is nil when the pot was
// won without a showdown.
type Award struct {
	Seat   int
	Amount int64
	Rank   *eval.HandRank
}

// Refund is the uncalled part of a bet that went back to its owner.
type Refund struct {
	Seat   int
	Amount int64
}

// ShownHand is a hand revealed at showdown.
type ShownHand struct {
	Seat      int
	HoleCards []card.Card
	Rank      eval.HandRank
}

// Result returns how the hand ended. ok is false while the hand is running.
func (h *Hand) Result() (HandResult, bool) {
	if h.result == nil {
		return HandResult{}, false
	}
	return *h.result, true
}
