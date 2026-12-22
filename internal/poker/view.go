package poker

import (
	"slices"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

// Spectator is the seat to pass to View for a view with no private cards.
const Spectator = -1

// PlayerView is what one seat may see of the hand. It is a copy: changing it
// does not change the hand.
type PlayerView struct {
	Seat       int // owner of the view, or Spectator
	Street     Street
	Dealer     int
	SmallBlind int64
	BigBlind   int64
	Board      []card.Card
	Players    []PlayerSeatView // occupied seats, in seat order
	Pots       []Pot            // collected in previous streets
	PotTotal   int64            // everything bet in the hand, current street included
	ToAct      int              // -1 when no one acts
	Legal      *LegalActions    // only when it is the owner's turn
	BestHand   *eval.HandRank   // owner's best hand so far; nil if folded or spectator
	History    []ActionRecord
	Result     *HandResult // when the hand is finished
}

// PlayerSeatView is the public state of one seat. HoleCards are set only for
// the owner of the view, and for players still in the hand once their cards
// are exposed (all-in run-out or showdown).
type PlayerSeatView struct {
	Seat       int
	Stack      int64
	StreetBet  int64
	InHand     bool
	AllIn      bool
	LastAction ActionType
	HoleCards  []card.Card
}

// View builds what seat may see. Use Spectator for the public view.
func (h *Hand) View(seat int) PlayerView {
	v := PlayerView{
		Seat:       seat,
		Street:     h.street,
		Dealer:     h.dealer,
		SmallBlind: h.smallBlind,
		BigBlind:   h.bigBlind,
		Board:      slices.Clone(h.board),
		Pots:       h.pots(),
		ToAct:      h.toAct,
		History:    slices.Clone(h.history),
	}
	for s, p := range h.players {
		if p == nil {
			continue
		}
		ps := PlayerSeatView{
			Seat:       s,
			Stack:      p.stack,
			StreetBet:  p.streetBet,
			InHand:     !p.folded,
			AllIn:      p.allIn,
			LastAction: p.lastAction,
		}
		if s == seat || (h.cardsExposed && !p.folded) {
			ps.HoleCards = slices.Clone(p.holeCards)
		}
		v.Players = append(v.Players, ps)
		v.PotTotal += p.totalContributed
	}
	if seat >= 0 && seat < len(h.players) && h.players[seat] != nil {
		if l, ok := h.Legal(); ok && l.Seat == seat {
			v.Legal = &l
		}
		if p := h.players[seat]; !p.folded {
			best := eval.Evaluate(append(slices.Clone(p.holeCards), h.board...))
			v.BestHand = &best
		}
	}
	if h.result != nil {
		r := cloneResult(*h.result)
		v.Result = &r
	}
	return v
}

func cloneResult(r HandResult) HandResult {
	c := HandResult{FinalStacks: slices.Clone(r.FinalStacks)}
	for _, p := range r.Pots {
		c.Pots = append(c.Pots, PotResult{Amount: p.Amount, Winners: slices.Clone(p.Winners)})
	}
	if r.Refund != nil {
		ref := *r.Refund
		c.Refund = &ref
	}
	for _, s := range r.Shown {
		s.HoleCards = slices.Clone(s.HoleCards)
		s.Rank.Cards = slices.Clone(s.Rank.Cards)
		s.Rank.Ranks = slices.Clone(s.Rank.Ranks)
		c.Shown = append(c.Shown, s)
	}
	return c
}
