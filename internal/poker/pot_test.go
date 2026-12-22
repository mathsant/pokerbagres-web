package poker

import (
	"slices"
	"testing"
)

func newDealtHand(t *testing.T, stacks []int64, dealer int, sb, bb int64, holes map[int]string, board string) *Hand {
	t.Helper()
	h, err := NewHand(HandConfig{Stacks: stacks, Dealer: dealer, SmallBlind: sb, BigBlind: bb, Deck: deckFor(stacks, dealer, holes, board)})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func finalStacks(t *testing.T, h *Hand) []int64 {
	t.Helper()
	r, ok := h.Result()
	if !ok {
		t.Fatalf("hand not finished: street %v", h.street)
	}
	return r.FinalStacks
}

func TestSidePots(t *testing.T) {
	// scenario 1: stacks 100, 300 and 1000, all-in; 100 has the best hand, 300 the second.
	h := newDealtHand(t, []int64{100, 300, 1000}, 0, 25, 50,
		map[int]string{0: "As Ad", 1: "Ks Kd", 2: "2s 7d"}, "3c 4c 9h Jh Qd")
	// The 1000 stack can only call: everyone else is already all-in.
	play(t, h, allIn(0), allIn(1), call(2))
	if got := finalStacks(t, h); !slices.Equal(got, []int64{300, 400, 700}) {
		t.Errorf("final stacks = %v, want [300 400 700]", got)
	}
}

func TestOddChipsGoLeftOfDealer(t *testing.T) {
	tests := []struct {
		name   string
		stacks []int64
		sb     int64
		steps  []step
		want   []int64
	}{
		{
			// scenario 6: pot of 101 split between seats 0 and 2; seat 2 is first left of the dealer.
			name:   "two winners, pot of 101",
			stacks: []int64{1000, 1000, 1000},
			sb:     1,
			steps:  []step{call(0), fold(1), check(2), check(2), check(0), check(2), check(0), check(2), check(0)},
			want:   []int64{1000 - 50 + 50, 999, 1000 - 50 + 51},
		},
		{
			name:   "three winners, two chips left over",
			stacks: []int64{1000, 1000, 1000, 1000},
			sb:     2,
			steps: []step{
				call(3), call(0), fold(1), check(2),
				check(2), check(3), check(0), check(2), check(3), check(0), check(2), check(3), check(0),
			},
			want: []int64{1000, 998, 1001, 1001},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Royal flush on the board: everyone still in the hand ties.
			h := newDealtHand(t, tt.stacks, 0, tt.sb, 50, nil, "As Ks Qs Js Ts")
			play(t, h, tt.steps...)
			if got := finalStacks(t, h); !slices.Equal(got, tt.want) {
				t.Errorf("final stacks = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFoldedPlayerContributesButNeverWins(t *testing.T) {
	h := newDealtHand(t, []int64{100, 1000, 1000, 1000}, 0, 25, 50,
		map[int]string{0: "Ks Kd", 1: "Qs Qd", 2: "7c 2d", 3: "As Ad"}, "3c 4d 9h Jh 2s")
	play(t, h,
		raise(3, 200), allIn(0), call(1), call(2),
		bet(1, 100), call(2), fold(3),
		check(1), check(2), check(1), check(2),
	)
	if got := finalStacks(t, h); !slices.Equal(got, []int64{400, 1200, 700, 800}) {
		t.Errorf("final stacks = %v, want [400 1200 700 800]", got)
	}
	r, _ := h.Result()
	for _, p := range r.Pots {
		for _, w := range p.Winners {
			if w.Seat == 3 {
				t.Errorf("folded seat 3 won %d", w.Amount)
			}
		}
	}
	wantPots := []int64{400, 500}
	var gotPots []int64
	for _, p := range r.Pots {
		gotPots = append(gotPots, p.Amount)
	}
	if !slices.Equal(gotPots, wantPots) {
		t.Errorf("pots = %v, want %v", gotPots, wantPots)
	}
}

func TestSuitsDoNotBreakTies(t *testing.T) {
	h := newDealtHand(t, []int64{1000, 1000}, 0, 25, 50,
		map[int]string{0: "As Kd", 1: "Ah Kc"}, "2c 5d 9h Jh 3s")
	play(t, h, call(0), check(1), check(1), check(0), check(1), check(0), check(1), check(0))
	if got := finalStacks(t, h); !slices.Equal(got, []int64{1000, 1000}) {
		t.Errorf("final stacks = %v, want the pot split [1000 1000]", got)
	}
}

func TestPotsDuringTheHand(t *testing.T) {
	h := newDealtHand(t, []int64{100, 1000, 1000, 1000}, 0, 25, 50, nil, "")
	play(t, h, raise(3, 200), allIn(0), call(1), call(2))
	got := h.pots()
	want := []Pot{{Amount: 400, Eligible: []int{1, 2, 3, 0}}, {Amount: 300, Eligible: []int{1, 2, 3}}}
	if len(got) != len(want) {
		t.Fatalf("pots = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].Amount != want[i].Amount || !slices.Equal(got[i].Eligible, want[i].Eligible) {
			t.Errorf("pot %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	play(t, h, bet(1, 100))
	if got := h.pots(); len(got) != 2 || got[1].Amount != 300 {
		t.Errorf("a bet in the current street is not in the pots yet: %+v", got)
	}
}
