package poker

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

type step struct {
	seat   int
	action Action
}

func fold(seat int) step            { return step{seat, Action{Type: Fold}} }
func check(seat int) step           { return step{seat, Action{Type: Check}} }
func call(seat int) step            { return step{seat, Action{Type: Call}} }
func allIn(seat int) step           { return step{seat, Action{Type: AllIn}} }
func bet(seat int, to int64) step   { return step{seat, Action{Type: Bet, Amount: to}} }
func raise(seat int, to int64) step { return step{seat, Action{Type: Raise, Amount: to}} }

func newTestHand(t *testing.T, stacks []int64, dealer int) *Hand {
	t.Helper()
	h, err := NewHand(HandConfig{Stacks: stacks, Dealer: dealer, SmallBlind: 25, BigBlind: 50, Deck: card.NewOrderedDeck()})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func play(t *testing.T, h *Hand, steps ...step) {
	t.Helper()
	for i, s := range steps {
		if err := h.Apply(s.seat, s.action); err != nil {
			t.Fatalf("step %d: seat %d %v %d: %v", i, s.seat, s.action.Type, s.action.Amount, err)
		}
	}
}

// clone deep-copies the hand so a test can prove that nothing changed.
func clone(h *Hand) *Hand {
	c := *h
	c.players = make([]*player, len(h.players))
	for i, p := range h.players {
		if p != nil {
			cp := *p
			cp.holeCards = slices.Clone(p.holeCards)
			c.players[i] = &cp
		}
	}
	c.order = slices.Clone(h.order)
	c.deck = slices.Clone(h.deck)
	c.board = slices.Clone(h.board)
	c.history = slices.Clone(h.history)
	if h.refund != nil {
		r := *h.refund
		c.refund = &r
	}
	return &c
}

func TestLegalActions(t *testing.T) {
	tests := []struct {
		name   string
		stacks []int64
		steps  []step
		want   LegalActions
	}{
		{
			name:   "facing the big blind",
			stacks: []int64{1000, 1000, 1000},
			want:   LegalActions{Seat: 0, Types: []ActionType{Fold, Call, Raise, AllIn}, CallAmount: 50, MinTo: 100, MaxTo: 1000},
		},
		{
			name:   "scenario 10: big blind option after everyone called",
			stacks: []int64{1000, 1000, 1000},
			steps:  []step{call(0), call(1)},
			want:   LegalActions{Seat: 2, Types: []ActionType{Fold, Check, Raise, AllIn}, CallAmount: 0, MinTo: 100, MaxTo: 1000},
		},
		{
			name:   "no bet after the flop",
			stacks: []int64{1000, 1000, 1000},
			steps:  []step{call(0), call(1), check(2)},
			want:   LegalActions{Seat: 1, Types: []ActionType{Fold, Check, Bet, AllIn}, CallAmount: 0, MinTo: 50, MaxTo: 950},
		},
		{
			name:   "facing a raise: minimum is the last raise again",
			stacks: []int64{1000, 1000, 1000},
			steps:  []step{raise(0, 200)},
			want:   LegalActions{Seat: 1, Types: []ActionType{Fold, Call, Raise, AllIn}, CallAmount: 175, MinTo: 350, MaxTo: 1000},
		},
		{
			name:   "stack smaller than the call",
			stacks: []int64{40, 1000, 1000},
			want:   LegalActions{Seat: 0, Types: []ActionType{Fold, Call, AllIn}, CallAmount: 40, MinTo: 0, MaxTo: 40},
		},
		{
			name:   "stack between call and minimum raise",
			stacks: []int64{80, 1000, 1000},
			want:   LegalActions{Seat: 0, Types: []ActionType{Fold, Call, Raise, AllIn}, CallAmount: 50, MinTo: 80, MaxTo: 80},
		},
		{
			name:   "cannot raise when everyone else is all-in",
			stacks: []int64{1000, 1000, 300},
			steps:  []step{fold(0), allIn(1)},
			want:   LegalActions{Seat: 2, Types: []ActionType{Fold, Call, AllIn}, CallAmount: 250, MinTo: 0, MaxTo: 300},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHand(t, tt.stacks, 0)
			play(t, h, tt.steps...)
			got, ok := h.Legal()
			if !ok {
				t.Fatal("no one to act")
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Legal() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestApplyRejectsInvalidActions(t *testing.T) {
	scenario3 := func(t *testing.T) *Hand {
		h := newTestHand(t, []int64{1000, 1000, 230, 1000}, 0)
		play(t, h, raise(3, 200), call(0), fold(1), allIn(2))
		return h
	}
	fresh := func(t *testing.T) *Hand { return newTestHand(t, []int64{1000, 1000, 0, 1000}, 0) }
	tests := []struct {
		name   string
		setup  func(*testing.T) *Hand
		seat   int
		action Action
		want   error
	}{
		{"out of turn", fresh, 3, Action{Type: Call}, ErrNotYourTurn},
		{"empty seat", fresh, 2, Action{Type: Call}, ErrNotYourTurn},
		{"seat out of range", fresh, 9, Action{Type: Call}, ErrNotYourTurn},
		{"negative seat", fresh, -1, Action{Type: Call}, ErrNotYourTurn},
		{"folded player", func(t *testing.T) *Hand {
			h := newTestHand(t, []int64{1000, 1000, 1000}, 0)
			play(t, h, fold(0), call(1), check(2))
			return h
		}, 0, Action{Type: Check}, ErrNotYourTurn},
		{"all-in player", scenario3, 2, Action{Type: Fold}, ErrNotYourTurn},
		{"check when facing a bet", fresh, 0, Action{Type: Check}, ErrActionNotAllowed},
		{"scenario 3: raise when the action was not reopened", scenario3, 3, Action{Type: Raise, Amount: 600}, ErrActionNotAllowed},
		{"bet when there is a bet", fresh, 0, Action{Type: Bet, Amount: 200}, ErrActionNotAllowed},
		{"posting a blind", fresh, 0, Action{Type: PostBigBlind}, ErrActionNotAllowed},
		{"unknown type", fresh, 0, Action{Type: "jump"}, ErrActionNotAllowed},
		{"raise below minimum", fresh, 0, Action{Type: Raise, Amount: 60}, ErrAmountTooLow},
		{"raise above stack", fresh, 0, Action{Type: Raise, Amount: 1001}, ErrAmountTooHigh},
		{"bet below minimum", func(t *testing.T) *Hand {
			h := fresh(t)
			play(t, h, call(0), call(1), check(3))
			return h
		}, 1, Action{Type: Bet, Amount: 49}, ErrAmountTooLow},
		{"action after the hand", func(t *testing.T) *Hand {
			h := fresh(t)
			play(t, h, fold(0), fold(1))
			return h
		}, 3, Action{Type: Check}, ErrHandFinished},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := tt.setup(t)
			before := clone(h)
			legalBefore, okBefore := h.Legal()
			err := h.Apply(tt.seat, tt.action)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if !reflect.DeepEqual(h, before) {
				t.Error("rejected action changed the hand")
			}
			legalAfter, okAfter := h.Legal()
			if okBefore != okAfter || !reflect.DeepEqual(legalBefore, legalAfter) {
				t.Error("rejected action changed the legal actions")
			}
			assertViewsUnchanged(t, before, h)
		})
	}
}

func TestShortAllInDoesNotReopen(t *testing.T) {
	// scenario 3: blinds 25/50, A raises to 200, B calls, C all-in for 230.
	h := newTestHand(t, []int64{1000, 1000, 230, 1000}, 0)
	play(t, h, raise(3, 200), call(0), fold(1), allIn(2))
	got, _ := h.Legal()
	want := LegalActions{Seat: 3, Types: []ActionType{Fold, Call}, CallAmount: 30}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Legal() = %+v, want %+v", got, want)
	}
}

func TestFullRaiseAfterShortAllInReopens(t *testing.T) {
	h := newTestHand(t, []int64{1000, 1000, 1000, 1000, 260}, 0)
	play(t, h, raise(3, 200), allIn(4), raise(0, 500), fold(1), fold(2))
	got, _ := h.Legal()
	if got.Seat != 3 || !slices.Contains(got.Types, Raise) {
		t.Errorf("Legal() = %+v, want seat 3 allowed to raise", got)
	}
	if got.MinTo != 500+240 {
		t.Errorf("MinTo = %d, want 740", got.MinTo)
	}
}

func TestWholeStackIsRecordedAsAllIn(t *testing.T) {
	tests := []struct {
		name   string
		stacks []int64
		steps  []step
		seat   int
	}{
		{"raise with the whole stack", []int64{1000, 1000, 1000}, []step{raise(0, 1000)}, 0},
		{"call without enough chips", []int64{1000, 1000, 1000}, []step{raise(0, 1000), call(1)}, 1},
		{"bet with the whole stack", []int64{1000, 1000, 600}, []step{call(0), call(1), check(2), check(1), bet(2, 550)}, 2},
		{"all-in that only calls", []int64{40, 1000, 1000}, []step{allIn(0)}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHand(t, tt.stacks, 0)
			play(t, h, tt.steps...)
			var last ActionRecord
			for _, r := range h.history {
				if r.Seat == tt.seat {
					last = r
				}
			}
			if last.Type != AllIn {
				t.Errorf("recorded %v, want all_in", last.Type)
			}
			if h.players[tt.seat].lastAction != AllIn {
				t.Errorf("lastAction = %v, want all_in", h.players[tt.seat].lastAction)
			}
		})
	}
}
