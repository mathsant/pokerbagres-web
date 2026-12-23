package bot

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// Decide picks an action for the owner of view, who must be on their turn
// (view.Legal != nil). It sees only view: no deck, no other hole cards. The
// action is always one of view.Legal.Types, with an amount inside
// [MinTo, MaxTo] for Bet and Raise. rng is the only source of randomness.
//
// The idea (research B3): estimate the equity by Monte Carlo, add some noise,
// and compare it with the pot odds; the level sets how many simulations, how
// much noise and how aggressive the bot is.
func Decide(view poker.PlayerView, level Level, rng *rand.Rand) poker.Action {
	l := view.Legal
	if l == nil {
		return poker.Action{Type: poker.Fold}
	}
	s := readSpot(view)
	p := paramsOf(level)

	eq := equity(s.hole, view.Board, s.opponents, p.sims, rng) + (rng.Float64()-0.5)*2*p.noise
	fair := 1 / float64(s.opponents+1)
	preflop := len(view.Board) == 0
	toCall := l.CallAmount
	pot := view.PotTotal
	bb := view.BigBlind
	if toCall > bb {
		eq -= p.fear * math.Min(1, float64(toCall)/float64(max(1, pot-toCall)))
	}

	canRaise := slices.Contains(l.Types, poker.Bet) || slices.Contains(l.Types, poker.Raise)
	raise := func() poker.Action {
		var to float64
		if preflop && s.raises == 0 {
			to = float64(bb) * (2.5 + rng.Float64())
		} else {
			to = float64(s.currentBet) + float64(pot+toCall)*(0.45+rng.Float64()*0.4)
		}
		return legalize(poker.Action{Type: poker.Raise, Amount: roundTo(to, view.SmallBlind)}, *l)
	}
	threshold := fair * 1.35
	if !preflop {
		threshold = math.Max(0.56, threshold)
	}
	strong, monster := eq > threshold, eq > 0.8

	if toCall == 0 {
		if canRaise && ((strong && rng.Float64() < p.bet) || rng.Float64() < p.bluff) {
			return raise()
		}
		return legalize(poker.Action{Type: poker.Check}, *l)
	}
	odds := float64(toCall) / float64(pot+toCall)
	heavy := float64(toCall) > float64(s.stack)*0.4
	aggression := p.bet * 0.8
	if s.raises > 0 {
		aggression = p.bet * 0.4
	}
	if canRaise && s.raises < 3 && !heavy && strong && eq > odds+0.16 && rng.Float64() < aggression {
		return raise()
	}
	if canRaise && monster && rng.Float64() < p.bet {
		return raise()
	}
	extra := 0.0
	if heavy {
		extra = 0.1
	}
	if eq > odds+p.slack+extra {
		return legalize(poker.Action{Type: poker.Call}, *l)
	}
	if preflop && toCall <= bb && eq > fair*p.enter {
		return legalize(poker.Action{Type: poker.Call}, *l)
	}
	return poker.Action{Type: poker.Fold}
}

// spotInfo is what Decide reads from the view besides the board.
type spotInfo struct {
	hole       []card.Card
	stack      int64
	opponents  int   // others still in the hand
	currentBet int64 // largest bet of the street
	raises     int   // bets and raises in this street, blinds excluded
}

func readSpot(v poker.PlayerView) spotInfo {
	var s spotInfo
	for _, p := range v.Players {
		s.currentBet = max(s.currentBet, p.StreetBet)
		switch {
		case p.Seat == v.Seat:
			s.hole, s.stack = p.HoleCards, p.Stack
		case p.InHand:
			s.opponents++
		}
	}
	s.opponents = max(1, s.opponents)
	var top int64
	for _, r := range v.History {
		if r.Street != v.Street {
			continue
		}
		switch r.Type {
		case poker.PostSmallBlind, poker.PostBigBlind:
			top = max(top, r.Amount)
		case poker.Bet, poker.Raise, poker.AllIn:
			if r.Amount > top {
				s.raises++
				top = r.Amount
			}
		}
	}
	return s
}

// legalize turns a wish into an action the engine accepts: bets are kept in
// [MinTo, MaxTo] and use Bet or Raise as the street asks; what is not allowed
// falls back to calling, then checking, then folding.
func legalize(a poker.Action, l poker.LegalActions) poker.Action {
	has := func(t poker.ActionType) bool { return slices.Contains(l.Types, t) }
	if a.Type == poker.Bet || a.Type == poker.Raise {
		switch {
		case has(poker.Bet):
			return poker.Action{Type: poker.Bet, Amount: min(max(a.Amount, l.MinTo), l.MaxTo)}
		case has(poker.Raise):
			return poker.Action{Type: poker.Raise, Amount: min(max(a.Amount, l.MinTo), l.MaxTo)}
		}
		a = poker.Action{Type: poker.Call}
	}
	if a.Type == poker.Call && !has(poker.Call) {
		a = poker.Action{Type: poker.Check}
	}
	if a.Type == poker.Check && !has(poker.Check) {
		a = poker.Action{Type: poker.Fold}
	}
	return poker.Action{Type: a.Type}
}

// roundTo rounds x to a multiple of step (the small blind).
func roundTo(x float64, step int64) int64 {
	if step <= 0 {
		return int64(math.Round(x))
	}
	return int64(math.Round(x/float64(step))) * step
}
