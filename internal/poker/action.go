package poker

import (
	"errors"
	"slices"
)

// ActionType names an action. The zero value means no action yet.
type ActionType string

const (
	Fold  ActionType = "fold"
	Check ActionType = "check"
	Call  ActionType = "call"
	Bet   ActionType = "bet"
	Raise ActionType = "raise"
	AllIn ActionType = "all_in"
	// Only in the history: Apply refuses them.
	PostSmallBlind ActionType = "post_small_blind"
	PostBigBlind   ActionType = "post_big_blind"
)

// Action is what a player asks to do. Amount is used only by Bet and Raise,
// and is the player's total bet in the street ("raise to 200").
type Action struct {
	Type   ActionType
	Amount int64
}

// ActionRecord is one public entry of the hand history. It never holds cards.
type ActionRecord struct {
	Seat   int
	Street Street
	Type   ActionType
	// Amount is the player's total bet in the street after the action.
	Amount int64
}

// LegalActions is what the player to act may do now.
type LegalActions struct {
	Seat  int
	Types []ActionType
	// CallAmount is what Call costs, capped at the stack; 0 when Check is allowed.
	CallAmount int64
	// MinTo and MaxTo bound the total of a Bet or Raise; both 0 when neither is allowed.
	// MaxTo is the current bet plus the stack, which is also where AllIn goes.
	MinTo int64
	MaxTo int64
}

// Errors returned by Apply. None of them carries cards.
var (
	ErrHandFinished     = errors.New("poker: hand is finished")
	ErrNotYourTurn      = errors.New("poker: not your turn")
	ErrActionNotAllowed = errors.New("poker: action not allowed now")
	ErrAmountTooLow     = errors.New("poker: amount below the minimum")
	ErrAmountTooHigh    = errors.New("poker: amount above the stack")
)

// Legal returns what the player to act may do. ok is false when no one acts.
func (h *Hand) Legal() (LegalActions, bool) {
	if h.toAct < 0 {
		return LegalActions{}, false
	}
	p := h.players[h.toAct]
	toCall := min(h.currentBet-p.streetBet, p.stack)
	maxTo := p.streetBet + p.stack
	canRaise := !p.hasActed && maxTo > h.currentBet && h.othersCanBet(p.seat)

	l := LegalActions{Seat: p.seat, Types: []ActionType{Fold}, CallAmount: toCall}
	if toCall == 0 {
		l.Types = append(l.Types, Check)
	} else {
		l.Types = append(l.Types, Call)
	}
	if canRaise {
		if h.currentBet == 0 {
			l.Types = append(l.Types, Bet)
		} else {
			l.Types = append(l.Types, Raise)
		}
		l.MinTo = min(maxTo, h.currentBet+h.lastRaiseSize)
		l.MaxTo = maxTo
	}
	if canRaise || (toCall > 0 && toCall == p.stack) {
		l.Types = append(l.Types, AllIn)
		l.MaxTo = maxTo
	}
	return l, true
}

// othersCanBet reports whether anyone besides seat is still in the hand and not all-in.
func (h *Hand) othersCanBet(seat int) bool {
	for _, s := range h.order {
		if p := h.players[s]; s != seat && !p.folded && !p.allIn {
			return true
		}
	}
	return false
}

// Apply performs an action for seat. It checks everything first: on error the
// hand is left exactly as it was. On success the hand moves forward by itself
// to the next player to act, or to the end of the hand.
func (h *Hand) Apply(seat int, a Action) error {
	if h.street == Finished {
		return ErrHandFinished
	}
	if seat != h.toAct {
		return ErrNotYourTurn
	}
	legal, _ := h.Legal()
	if !slices.Contains(legal.Types, a.Type) {
		return ErrActionNotAllowed
	}
	if a.Type == Bet || a.Type == Raise {
		if a.Amount < legal.MinTo {
			return ErrAmountTooLow
		}
		if a.Amount > legal.MaxTo {
			return ErrAmountTooHigh
		}
	}

	p := h.players[seat]
	switch a.Type {
	case Fold:
		p.folded = true
	case Check:
	case Call:
		h.pay(p, legal.CallAmount)
	case Bet, Raise:
		h.raiseTo(p, a.Amount)
	case AllIn:
		if legal.MaxTo > h.currentBet {
			h.raiseTo(p, legal.MaxTo)
		} else {
			h.pay(p, p.stack)
		}
	}
	recorded := a.Type
	if p.allIn {
		recorded = AllIn
	}
	p.hasActed = true
	p.lastAction = recorded
	h.lastActor = seat
	h.history = append(h.history, ActionRecord{Seat: seat, Street: h.street, Type: recorded, Amount: p.streetBet})
	h.progress()
	return nil
}

// raiseTo makes p's total bet in the street equal to "to". A raise at least as
// large as the last full raise reopens the betting for everyone else; a
// smaller all-in does not.
func (h *Hand) raiseTo(p *player, to int64) {
	if increase := to - h.currentBet; increase >= h.lastRaiseSize {
		h.lastRaiseSize = increase
		for _, s := range h.order {
			if s != p.seat {
				h.players[s].hasActed = false
			}
		}
	}
	h.currentBet = to
	h.pay(p, to-p.streetBet)
}
