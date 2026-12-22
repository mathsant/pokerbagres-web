package poker

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

// cardsIn collects every Card anywhere inside v, following structs, slices,
// arrays, pointers and maps, so that no field of a view can hide a card.
func cardsIn(v any) []card.Card {
	var found []card.Card
	cardType := reflect.TypeFor[card.Card]()
	var walk func(reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer, reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Struct:
			if v.Type() == cardType {
				found = append(found, v.Interface().(card.Card))
				return
			}
			for i := range v.NumField() {
				walk(v.Field(i))
			}
		case reflect.Slice, reflect.Array:
			for i := range v.Len() {
				walk(v.Index(i))
			}
		case reflect.Map:
			for _, k := range v.MapKeys() {
				walk(k)
				walk(v.MapIndex(k))
			}
		}
	}
	walk(reflect.ValueOf(v))
	return found
}

// assertNoForeignCards checks the view of every seat and of a spectator.
// A viewer may see its own cards and the board; other players' cards only
// once they are exposed (all-in run-out or showdown), and never a folded
// player's cards.
func assertNoForeignCards(t *testing.T, h *Hand) {
	t.Helper()
	for viewer := -1; viewer < len(h.players); viewer++ {
		allowed := map[card.Card]bool{}
		for _, c := range h.board {
			allowed[c] = true
		}
		for _, s := range h.order {
			p := h.players[s]
			if s == viewer || (h.cardsExposed && !p.folded) {
				for _, c := range p.holeCards {
					allowed[c] = true
				}
			}
		}
		for _, c := range cardsIn(h.View(viewer)) {
			if !allowed[c] {
				t.Fatalf("view of seat %d on %v leaks %v", viewer, h.street, c)
			}
		}
	}
}

// assertViewsUnchanged checks that every view of after equals the one of before.
func assertViewsUnchanged(t *testing.T, before, after *Hand) {
	t.Helper()
	for viewer := -1; viewer < len(before.players); viewer++ {
		if !reflect.DeepEqual(before.View(viewer), after.View(viewer)) {
			t.Errorf("view of seat %d changed", viewer)
		}
	}
}

func TestViewHidesCardsInEveryPhase(t *testing.T) {
	// scenario 13 through a whole hand that reaches showdown with one fold.
	h := newDealtHand(t, []int64{1000, 1000, 1000}, 0, 25, 50,
		map[int]string{0: "As Ad", 1: "Ks Kd", 2: "Qs Qd"}, "2c 5d 9h Jh 3s")
	steps := []step{
		call(0), fold(1), check(2),
		check(2), check(0),
		check(2), check(0),
		check(2), check(0),
	}
	assertNoForeignCards(t, h)
	for _, s := range steps {
		if h.street != Finished && h.cardsExposed {
			t.Fatalf("cards exposed on %v before showdown", h.street)
		}
		play(t, h, s)
		assertNoForeignCards(t, h)
	}
	if h.street != Finished {
		t.Fatalf("street %v, want finished", h.street)
	}
	for _, c := range mustCards("Ks Kd") {
		for _, viewer := range []int{-1, 0, 2} {
			if slices.Contains(cardsIn(h.View(viewer)), c) {
				t.Errorf("folded seat 1 card %v visible to seat %d", c, viewer)
			}
		}
	}
	if !slices.Contains(cardsIn(h.View(2)), mustCards("As")[0]) {
		t.Error("showdown cards of seat 0 not visible to seat 2")
	}
}

func TestViewDuringRunOut(t *testing.T) {
	h := newDealtHand(t, []int64{1000, 1000, 300}, 0, 25, 50,
		map[int]string{0: "As Ad", 1: "Ks Kd", 2: "Qs Qd"}, "2c 5d 9h Jh 3s")
	play(t, h, fold(0), call(1))
	assertNoForeignCards(t, h)
	play(t, h, allIn(2), call(1))
	assertNoForeignCards(t, h)
	v := h.View(-1)
	for _, s := range v.Players {
		if s.Seat == 0 && len(s.HoleCards) != 0 {
			t.Errorf("folded seat 0 shows %v", s.HoleCards)
		}
		if (s.Seat == 1 || s.Seat == 2) && len(s.HoleCards) != 2 {
			t.Errorf("seat %d cards not exposed in the run-out", s.Seat)
		}
	}
}

func TestViewWhenEveryoneFolds(t *testing.T) {
	h := newTestHand(t, []int64{1000, 1000, 1000}, 0)
	play(t, h, raise(0, 200), fold(1), fold(2))
	assertNoForeignCards(t, h)
	for _, s := range h.View(1).Players {
		if s.Seat != 1 && len(s.HoleCards) != 0 {
			t.Errorf("seat %d cards visible after a win without showdown", s.Seat)
		}
	}
}

func TestViewNeverLeaksInRandomHands(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 13))
	for range 2000 {
		h, err := NewHand(randomConfig(rng))
		if err != nil {
			t.Fatal(err)
		}
		playRandom(t, rng, h, func() { assertNoForeignCards(t, h) })
	}
}

func TestViewContents(t *testing.T) {
	h := newDealtHand(t, []int64{1000, 0, 1000, 1000}, 0, 25, 50,
		map[int]string{0: "As Ad", 2: "Ks Kd", 3: "7c 2d"}, "Ac 5d 9h Jh 3s")
	play(t, h, raise(0, 150), fold(2), call(3))

	v := h.View(3)
	if v.Seat != 3 || v.Street != Flop || v.Dealer != 0 || v.SmallBlind != 25 || v.BigBlind != 50 {
		t.Errorf("header = seat %d street %v dealer %d blinds %d/%d", v.Seat, v.Street, v.Dealer, v.SmallBlind, v.BigBlind)
	}
	if !slices.Equal(v.Board, mustCards("Ac 5d 9h")) {
		t.Errorf("board = %v", v.Board)
	}
	wantPlayers := []PlayerSeatView{
		{Seat: 0, Stack: 850, InHand: true, LastAction: Raise},
		{Seat: 2, Stack: 975, InHand: false, LastAction: Fold},
		{Seat: 3, Stack: 850, InHand: true, LastAction: Call, HoleCards: mustCards("7c 2d")},
	}
	if !reflect.DeepEqual(v.Players, wantPlayers) {
		t.Errorf("players =\n%+v\nwant\n%+v", v.Players, wantPlayers)
	}
	if v.PotTotal != 325 || len(v.Pots) != 1 || v.Pots[0].Amount != 325 {
		t.Errorf("pots = %+v total %d, want one pot of 325", v.Pots, v.PotTotal)
	}
	if v.ToAct != 3 || v.Legal == nil || v.Legal.Seat != 3 {
		t.Errorf("seat 3 should see its legal actions: toAct %d legal %+v", v.ToAct, v.Legal)
	}
	if other := h.View(0); other.Legal != nil {
		t.Error("seat 0 sees legal actions while it is not its turn")
	}
	if v.BestHand == nil || v.BestHand.Category != eval.HighCard {
		t.Errorf("best hand = %+v, want high card", v.BestHand)
	}
	if b := h.View(0).BestHand; b == nil || b.Category != eval.ThreeOfAKind || b.Ranks[0] != card.Ace {
		t.Errorf("seat 0 best hand = %+v, want three aces", b)
	}
	if h.View(2).BestHand != nil {
		t.Error("folded seat has a best hand")
	}
	if h.View(-1).BestHand != nil || h.View(-1).Legal != nil {
		t.Error("spectator has a best hand or legal actions")
	}
	if len(v.History) != 5 || v.History[2] != (ActionRecord{Seat: 0, Street: Preflop, Type: Raise, Amount: 150}) {
		t.Errorf("history = %+v", v.History)
	}
	if v.Result != nil {
		t.Error("result before the end")
	}

	play(t, h, bet(3, 100), call(0))
	if v := h.View(3); len(v.Players) != 3 || v.Players[2].StreetBet != 0 {
		t.Errorf("street bets not reset on the turn: %+v", v.Players)
	}
	play(t, h, bet(3, 100))
	if v := h.View(0); v.Players[2].StreetBet != 100 || v.PotTotal != 625 {
		t.Errorf("street bet %d total %d, want 100 and 625", v.Players[2].StreetBet, v.PotTotal)
	}
	play(t, h, fold(0))
	if v := h.View(0); v.Result == nil || v.Street != Finished || v.ToAct != -1 {
		t.Errorf("finished view: street %v toAct %d result %v", v.Street, v.ToAct, v.Result)
	}
}

func TestViewIsACopy(t *testing.T) {
	h := newTestHand(t, []int64{1000, 1000, 1000}, 0)
	play(t, h, call(0), call(1), check(2))
	v := h.View(0)
	v.Board[0] = card.Card{Rank: card.Two, Suit: card.Clubs}
	v.Players[0].HoleCards[0] = card.Card{Rank: card.Two, Suit: card.Clubs}
	v.History[0].Amount = 999
	if w := h.View(0); reflect.DeepEqual(v, w) {
		t.Error("changing a view changed the hand")
	}
}
