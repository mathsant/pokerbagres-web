package poker

import (
	"slices"

	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

// Pot is an amount and the seats still in the hand that can win it.
type Pot struct {
	Amount   int64
	Eligible []int // in order from the left of the dealer
}

// pots returns the pots collected in previous streets; bets of the current
// street are not in them yet.
func (h *Hand) pots() []Pot {
	return h.potsBy(func(p *player) int64 { return p.totalContributed - p.streetBet })
}

// potsBy splits the contributions into a main pot and side pots, one per
// distinct contribution level of the players still in the hand. Folded
// players' chips count up to each level, but they are never eligible.
func (h *Hand) potsBy(contribution func(*player) int64) []Pot {
	var levels []int64
	for _, s := range h.order {
		if p := h.players[s]; !p.folded {
			levels = append(levels, contribution(p))
		}
	}
	slices.Sort(levels)
	levels = slices.Compact(levels)

	var pots []Pot
	var prev int64
	for _, level := range levels {
		pot := Pot{}
		for _, s := range h.order {
			p := h.players[s]
			c := contribution(p)
			pot.Amount += min(c, level) - min(c, prev)
			if !p.folded && c >= level {
				pot.Eligible = append(pot.Eligible, s)
			}
		}
		prev = level
		if pot.Amount > 0 {
			pots = append(pots, pot)
		}
	}
	return pots
}

// showdown compares the hands of everyone still in, pays each pot and ends the hand.
func (h *Hand) showdown() {
	h.cardsExposed = true
	ranks := map[int]eval.HandRank{}
	var shown []ShownHand
	for _, s := range h.order {
		p := h.players[s]
		if p.folded {
			continue
		}
		r := eval.Evaluate(append(slices.Clone(p.holeCards), h.board...))
		ranks[s] = r
		shown = append(shown, ShownHand{Seat: s, HoleCards: slices.Clone(p.holeCards), Rank: r})
	}

	var results []PotResult
	for _, pot := range h.potsBy(func(p *player) int64 { return p.totalContributed }) {
		var winners []int
		for _, s := range pot.Eligible {
			switch {
			case len(winners) == 0:
				winners = []int{s}
			case eval.Compare(ranks[s], ranks[winners[0]]) > 0:
				winners = []int{s}
			case eval.Compare(ranks[s], ranks[winners[0]]) == 0:
				winners = append(winners, s)
			}
		}
		results = append(results, PotResult{Amount: pot.Amount, Winners: h.split(pot.Amount, winners, ranks)})
	}
	h.finish(results, shown)
}

// split divides amount equally; leftover chips go one by one to the winners
// from the left of the dealer (winners are already in that order).
func (h *Hand) split(amount int64, winners []int, ranks map[int]eval.HandRank) []Award {
	share := amount / int64(len(winners))
	odd := amount % int64(len(winners))
	awards := make([]Award, len(winners))
	for i, s := range winners {
		won := share
		if int64(i) < odd {
			won++
		}
		r := ranks[s]
		awards[i] = Award{Seat: s, Amount: won, Rank: &r}
		h.players[s].stack += won
	}
	return awards
}

// finishUncontested gives everything to the only player left, without showing cards.
func (h *Hand) finishUncontested() {
	var winner int
	var total int64
	for _, s := range h.order {
		p := h.players[s]
		total += p.totalContributed
		if !p.folded {
			winner = s
		}
	}
	h.players[winner].stack += total
	h.finish([]PotResult{{Amount: total, Winners: []Award{{Seat: winner, Amount: total}}}}, nil)
}

func (h *Hand) finish(pots []PotResult, shown []ShownHand) {
	h.toAct = -1
	h.street = Finished
	stacks := make([]int64, len(h.players))
	for s, p := range h.players {
		if p != nil {
			stacks[s] = p.stack
		}
	}
	h.result = &HandResult{Pots: pots, Refund: h.refund, Shown: shown, FinalStacks: stacks}
}
