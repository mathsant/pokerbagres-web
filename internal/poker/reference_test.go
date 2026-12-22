package poker

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

type referenceHand struct {
	Stacks     []int64  `json:"stacks"`
	Dealer     int      `json:"dealer"`
	SmallBlind int64    `json:"smallBlind"`
	BigBlind   int64    `json:"bigBlind"`
	Deck       []string `json:"deck"`
	Actions    []struct {
		Seat   int        `json:"seat"`
		Type   ActionType `json:"type"`
		Amount int64      `json:"amount"`
	} `json:"actions"`
	FinalStacks []int64 `json:"finalStacks"`
	Pots        []int64 `json:"pots"`
}

// Replays the hands recorded from docs/brief/reference/engine.js by
// testdata/gen_reference_hands.js and compares final stacks and pots.
func TestReference(t *testing.T) {
	data, err := os.ReadFile("testdata/reference_hands.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Hands []referenceHand `json:"hands"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Hands) != 1000 {
		t.Fatalf("%d reference hands, want 1000", len(file.Hands))
	}
	for i, ref := range file.Hands {
		deck := make(card.Deck, len(ref.Deck))
		for j, s := range ref.Deck {
			if deck[j], err = card.Parse(s); err != nil {
				t.Fatalf("hand %d: card %q: %v", i, s, err)
			}
		}
		h, err := NewHand(HandConfig{Stacks: ref.Stacks, Dealer: ref.Dealer, SmallBlind: ref.SmallBlind, BigBlind: ref.BigBlind, Deck: deck})
		if err != nil {
			t.Fatalf("hand %d: %v", i, err)
		}
		for j, a := range ref.Actions {
			if err := h.Apply(a.Seat, Action{Type: a.Type, Amount: a.Amount}); err != nil {
				t.Fatalf("hand %d action %d (seat %d %s %d): %v", i, j, a.Seat, a.Type, a.Amount, err)
			}
		}
		r, ok := h.Result()
		if !ok {
			t.Fatalf("hand %d: not finished after the recorded actions (street %v)", i, h.Street())
		}
		if !slices.Equal(r.FinalStacks, ref.FinalStacks) {
			t.Errorf("hand %d: final stacks %v, engine.js %v", i, r.FinalStacks, ref.FinalStacks)
		}
		var pots []int64
		for _, p := range r.Pots {
			pots = append(pots, p.Amount)
		}
		if !slices.Equal(pots, ref.Pots) {
			t.Errorf("hand %d: pots %v, engine.js %v", i, pots, ref.Pots)
		}
	}
}
