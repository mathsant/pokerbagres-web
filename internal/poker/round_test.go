package poker

import (
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

func TestStreetsBurnAndDeal(t *testing.T) {
	h := newTestHand(t, []int64{1000, 1000, 1000}, 0)
	deck := card.NewOrderedDeck()
	// 6 hole cards: deck[0:6]. Burn 6, flop 7-9, burn 10, turn 11, burn 12, river 13.
	play(t, h, call(0), call(1), check(2))
	if h.street != Flop || !slices.Equal(h.board, deck[7:10]) {
		t.Fatalf("flop: street %v board %v, want %v", h.street, h.board, deck[7:10])
	}
	if h.toAct != 1 {
		t.Errorf("first to act after the flop = %d, want 1 (left of dealer)", h.toAct)
	}
	play(t, h, check(1), check(2), check(0))
	if h.street != Turn || len(h.board) != 4 || h.board[3] != deck[11] {
		t.Fatalf("turn: street %v board %v, want turn card %v", h.street, h.board, deck[11])
	}
	play(t, h, check(1), check(2), check(0))
	if h.street != River || len(h.board) != 5 || h.board[4] != deck[13] {
		t.Fatalf("river: street %v board %v, want river card %v", h.street, h.board, deck[13])
	}
	play(t, h, check(1), check(2), check(0))
	if h.street != Finished {
		t.Errorf("after the river: street %v, want finished", h.street)
	}
	if !h.cardsExposed {
		t.Error("showdown did not expose the cards")
	}
}

func TestRoundClosesOnlyWhenBetsAreEqual(t *testing.T) {
	h := newTestHand(t, []int64{1000, 1000, 1000}, 0)
	play(t, h, call(0), call(1), check(2), bet(1, 100), call(2))
	if h.street != Flop || h.toAct != 0 {
		t.Fatalf("street %v toAct %d, want flop and seat 0 still to act", h.street, h.toAct)
	}
	play(t, h, raise(0, 300))
	if h.toAct != 1 {
		t.Fatalf("toAct %d, want the raise to reopen seat 1", h.toAct)
	}
	play(t, h, call(1), call(2))
	if h.street != Turn {
		t.Errorf("street %v, want turn after everyone matched", h.street)
	}
}

func TestHeadsUpOrder(t *testing.T) {
	// scenario 2: two players, dealer in seat 0.
	h := newTestHand(t, []int64{1000, 1000}, 0)
	if h.toAct != 0 {
		t.Fatalf("preflop first to act = %d, want 0 (dealer, small blind)", h.toAct)
	}
	play(t, h, call(0))
	if h.toAct != 1 {
		t.Fatalf("big blind did not get the option: toAct %d", h.toAct)
	}
	play(t, h, check(1))
	if h.street != Flop || h.toAct != 1 {
		t.Fatalf("after the flop: street %v toAct %d, want seat 1 first", h.street, h.toAct)
	}
	play(t, h, check(1))
	if h.toAct != 0 {
		t.Errorf("dealer should act last after the flop, toAct %d", h.toAct)
	}
}

func TestEveryoneFoldsEndsTheHand(t *testing.T) {
	// scenario 7 and scenario 8: the uncalled part of the raise goes back.
	h := newTestHand(t, []int64{1000, 1000, 1000}, 0)
	play(t, h, raise(0, 200), fold(1), fold(2))
	if h.street != Finished {
		t.Fatalf("street %v, want finished", h.street)
	}
	if len(h.board) != 0 {
		t.Errorf("board dealt after everyone folded: %v", h.board)
	}
	if h.cardsExposed {
		t.Error("cards exposed without a showdown")
	}
	if h.refund == nil || *h.refund != (Refund{Seat: 0, Amount: 150}) {
		t.Errorf("refund = %v, want seat 0 gets 150 back", h.refund)
	}
	stacks := []int64{h.players[0].stack, h.players[1].stack, h.players[2].stack}
	if !slices.Equal(stacks, []int64{1075, 975, 950}) {
		t.Errorf("stacks = %v, want [1075 975 950]", stacks)
	}
	if h.toAct != -1 {
		t.Errorf("toAct = %d after the end", h.toAct)
	}
}

func TestUncalledBetReturnsWhenTheStreetCloses(t *testing.T) {
	h := newTestHand(t, []int64{1000, 1000, 300}, 0)
	play(t, h, fold(0), raise(1, 800), call(2))
	if h.refund == nil || *h.refund != (Refund{Seat: 1, Amount: 500}) {
		t.Fatalf("refund = %v, want seat 1 gets 500 back", h.refund)
	}
	if got := h.players[1].totalContributed; got != 300 {
		t.Errorf("seat 1 contributed %d, want 300", got)
	}
}

func TestRunOutWhenNoMoreBetting(t *testing.T) {
	// scenario 9: at most one player can still bet.
	h := newTestHand(t, []int64{1000, 1000, 300}, 0)
	play(t, h, fold(0), call(1))
	if h.cardsExposed {
		t.Fatal("cards exposed while betting is still possible")
	}
	play(t, h, allIn(2), call(1))
	if h.street != Finished || len(h.board) != 5 {
		t.Fatalf("street %v board %v, want the board run out to the end", h.street, h.board)
	}
	if !h.cardsExposed {
		t.Error("hole cards of the players in the pot were not exposed")
	}
	for _, r := range h.history[len(h.history)-1:] {
		if r.Seat != 1 || r.Type != Call {
			t.Errorf("unexpected action after the run-out started: %+v", r)
		}
	}
}

func TestAllInOnTheBlinds(t *testing.T) {
	h := newTestHand(t, []int64{25, 50}, 0)
	if h.street != Finished || len(h.board) != 5 {
		t.Fatalf("street %v board %v, want finished with 5 cards", h.street, h.board)
	}
	if len(h.history) != 2 {
		t.Errorf("history has %d entries, want only the blinds", len(h.history))
	}
	if h.refund == nil || *h.refund != (Refund{Seat: 1, Amount: 25}) {
		t.Errorf("refund = %v, want seat 1 gets 25 back", h.refund)
	}
}

func TestShortBigBlindStillOwesFullBlind(t *testing.T) {
	// scenario 11: the big blind has 30, the others still pay 50.
	h := newTestHand(t, []int64{1000, 1000, 30}, 0)
	l, _ := h.Legal()
	if l.CallAmount != 50 {
		t.Errorf("CallAmount = %d, want 50", l.CallAmount)
	}
	play(t, h, call(0), call(1))
	if h.street != Flop {
		t.Errorf("street %v, want flop: the all-in big blind has no option", h.street)
	}
}
