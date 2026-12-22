package poker

import (
	"reflect"
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

// The six examples of docs/brief/spec-001-poker-engine.md, through the public API only.
func TestBriefExamples(t *testing.T) {
	t.Run("scenario 1: side pots 100/300/1000 all-in pay 300, 400, 700", func(t *testing.T) {
		stacks := []int64{100, 300, 1000}
		h, err := NewHand(HandConfig{
			Stacks: stacks, Dealer: 0, SmallBlind: 25, BigBlind: 50,
			Deck: deckFor(stacks, 0, map[int]string{0: "As Ad", 1: "Ks Kd", 2: "2s 7d"}, "3c 4c 9h Jh Qd"),
		})
		if err != nil {
			t.Fatal(err)
		}
		play(t, h, allIn(0), allIn(1), call(2))
		r, ok := h.Result()
		if !ok || !slices.Equal(r.FinalStacks, []int64{300, 400, 700}) {
			t.Errorf("final stacks = %v (finished %v), want [300 400 700]", r.FinalStacks, ok)
		}
	})

	t.Run("scenario 2: heads-up dealer posts small, acts first preflop and last after", func(t *testing.T) {
		h, err := NewHand(HandConfig{Stacks: []int64{1000, 1000}, Dealer: 0, SmallBlind: 25, BigBlind: 50, Deck: card.NewOrderedDeck()})
		if err != nil {
			t.Fatal(err)
		}
		v := h.View(Spectator)
		if v.History[0] != (ActionRecord{Seat: 0, Street: Preflop, Type: PostSmallBlind, Amount: 25}) {
			t.Errorf("first post = %+v, want seat 0 small blind", v.History[0])
		}
		if l, _ := h.Legal(); l.Seat != 0 {
			t.Errorf("preflop first to act = %d, want 0", l.Seat)
		}
		play(t, h, call(0), check(1))
		if l, _ := h.Legal(); h.Street() != Flop || l.Seat != 1 {
			t.Errorf("flop first to act = %d, want 1", l.Seat)
		}
		play(t, h, check(1))
		if l, _ := h.Legal(); l.Seat != 0 {
			t.Errorf("flop last to act = %d, want 0", l.Seat)
		}
	})

	t.Run("scenario 3: short all-in does not reopen the raise", func(t *testing.T) {
		h, err := NewHand(HandConfig{Stacks: []int64{1000, 1000, 230, 1000}, Dealer: 0, SmallBlind: 25, BigBlind: 50, Deck: card.NewOrderedDeck()})
		if err != nil {
			t.Fatal(err)
		}
		// A = seat 3 raises to 200, B = seat 0 calls, small blind folds, C = seat 2 all-in for 230.
		play(t, h, raise(3, 200), call(0), fold(1), allIn(2))
		l, _ := h.Legal()
		want := LegalActions{Seat: 3, Types: []ActionType{Fold, Call}, CallAmount: 30}
		if !reflect.DeepEqual(l, want) {
			t.Errorf("Legal() = %+v, want %+v", l, want)
		}
	})

	t.Run("scenario 4: K7 on K 7 2 J 4 is two pair, kings and sevens", func(t *testing.T) {
		r := eval.Evaluate(mustCards("Ks 7h Kd 7c 2s Jh 4s"))
		if r.Category != eval.TwoPair || r.Ranks[0] != card.King || r.Ranks[1] != card.Seven {
			t.Errorf("got %v %v", r.Category, r.Ranks)
		}
	})

	t.Run("scenario 5: A 2 3 4 5 K K is a straight to the five", func(t *testing.T) {
		r := eval.Evaluate(mustCards("As 2d 3s 4s 5h Kd Kc"))
		if r.Category != eval.Straight || r.Ranks[0] != card.Five {
			t.Errorf("got %v %v", r.Category, r.Ranks)
		}
	})

	t.Run("scenario 6: pot of 101 for two winners pays 51 left of dealer and 50", func(t *testing.T) {
		stacks := []int64{1000, 1000, 1000}
		h, err := NewHand(HandConfig{
			Stacks: stacks, Dealer: 0, SmallBlind: 1, BigBlind: 50,
			Deck: deckFor(stacks, 0, nil, "As Ks Qs Js Ts"),
		})
		if err != nil {
			t.Fatal(err)
		}
		play(t, h, call(0), fold(1), check(2), check(2), check(0), check(2), check(0), check(2), check(0))
		r, _ := h.Result()
		want := []Award{{Seat: 2, Amount: 51}, {Seat: 0, Amount: 50}}
		if len(r.Pots) != 1 || r.Pots[0].Amount != 101 || len(r.Pots[0].Winners) != 2 {
			t.Fatalf("pots = %+v", r.Pots)
		}
		for i, w := range r.Pots[0].Winners {
			if w.Seat != want[i].Seat || w.Amount != want[i].Amount {
				t.Errorf("winner %d = seat %d amount %d, want seat %d amount %d", i, w.Seat, w.Amount, want[i].Seat, want[i].Amount)
			}
		}
	})
}
