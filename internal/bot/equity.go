package bot

import (
	"math/rand/v2"
	"slices"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

// equity estimates the share of the pot hole wins against opponents random
// hands, by dealing the cards the bot cannot see sims times. Ties count as a
// split. It only knows hole and board: never anyone else's cards or the deck.
func equity(hole, board []card.Card, opponents, sims int, rng *rand.Rand) float64 {
	rest := unseen(hole, board)
	need := 5 - len(board)
	draw := need + 2*opponents
	if sims <= 0 || draw > len(rest) {
		return 0
	}
	mine := make([]card.Card, 0, 7)
	theirs := make([]card.Card, 0, 7)
	var won float64
	for range sims {
		// Partial Fisher–Yates: the first draw cards of rest are the deal.
		for i := range draw {
			j := i + rng.IntN(len(rest)-i)
			rest[i], rest[j] = rest[j], rest[i]
		}
		full := append(slices.Clone(board), rest[:need]...)
		my := eval.Evaluate(append(append(mine[:0], hole...), full...))
		ties, lost := 1, false
		for o := range opponents {
			k := need + 2*o
			their := eval.Evaluate(append(append(theirs[:0], rest[k], rest[k+1]), full...))
			switch c := eval.Compare(their, my); {
			case c > 0:
				lost = true
			case c == 0:
				ties++
			}
			if lost {
				break
			}
		}
		if !lost {
			won += 1 / float64(ties)
		}
	}
	return won / float64(sims)
}

// unseen returns the cards of a full deck minus hole and board.
func unseen(hole, board []card.Card) []card.Card {
	rest := make([]card.Card, 0, 52)
	for _, c := range card.NewOrderedDeck() {
		if !slices.Contains(hole, c) && !slices.Contains(board, c) {
			rest = append(rest, c)
		}
	}
	return rest
}
