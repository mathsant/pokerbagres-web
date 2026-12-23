package bot

import (
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// spot builds the view of seat 0 on its turn, against opponents players
// still in the hand. Blinds are 25/50.
type spot struct {
	hole, board []string
	opponents   int
	pot         int64 // everything bet in the hand
	stack       int64
	streetBet   int64
	legal       poker.LegalActions
}

func (s spot) view(t testing.TB) poker.PlayerView {
	t.Helper()
	board := cards(t, s.board...)
	street := poker.Preflop
	switch len(board) {
	case 3:
		street = poker.Flop
	case 4:
		street = poker.Turn
	case 5:
		street = poker.River
	}
	legal := s.legal
	legal.Seat = 0
	v := poker.PlayerView{
		Seat: 0, Street: street, Dealer: 0, SmallBlind: 25, BigBlind: 50,
		Board: board, PotTotal: s.pot, ToAct: 0, Legal: &legal,
	}
	v.Players = append(v.Players, poker.PlayerSeatView{
		Seat: 0, Stack: s.stack, StreetBet: s.streetBet, InHand: true, HoleCards: cards(t, s.hole...),
	})
	for o := 1; o <= s.opponents; o++ {
		v.Players = append(v.Players, poker.PlayerSeatView{
			Seat: o, Stack: 5000, StreetBet: s.streetBet + legal.CallAmount, InHand: true,
		})
	}
	// A player who folded is not an opponent.
	v.Players = append(v.Players, poker.PlayerSeatView{Seat: 5, Stack: 3000})
	return v
}

func checkLegal(t *testing.T, v poker.PlayerView, a poker.Action) {
	t.Helper()
	l := v.Legal
	if !slices.Contains(l.Types, a.Type) {
		t.Fatalf("action %s not in %v", a.Type, l.Types)
	}
	if (a.Type == poker.Bet || a.Type == poker.Raise) && (a.Amount < l.MinTo || a.Amount > l.MaxTo) {
		t.Fatalf("%s to %d outside [%d, %d]", a.Type, a.Amount, l.MinTo, l.MaxTo)
	}
}

func TestDecideIsAlwaysLegal(t *testing.T) {
	spots := map[string]spot{
		"checked to, can bet": {
			hole: []string{"As", "Ah"}, board: []string{"Ad", "Kc", "7h"}, opponents: 2, pot: 300, stack: 4850,
			legal: poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Check, poker.Bet, poker.AllIn}, MinTo: 50, MaxTo: 4850},
		},
		"facing a raise": {
			hole: []string{"Qd", "Jd"}, opponents: 1, pot: 225, stack: 4950, streetBet: 50,
			legal: poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Call, poker.Raise, poker.AllIn}, CallAmount: 100, MinTo: 250, MaxTo: 5000},
		},
		"short stack: call is all-in": {
			hole: []string{"9c", "9d"}, board: []string{"2s", "5h", "Td", "Jc"}, opponents: 1, pot: 2000, stack: 300,
			legal: poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Call, poker.AllIn}, CallAmount: 300, MaxTo: 300},
		},
		"cannot raise again": {
			hole: []string{"Ks", "Kd"}, board: []string{"2s", "5h", "Td", "Jc", "3c"}, opponents: 1, pot: 1200, stack: 4000,
			legal: poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Call}, CallAmount: 400},
		},
		"only check or fold": {
			hole: []string{"Ks", "Kd"}, board: []string{"2s", "5h", "Td"}, opponents: 1, pot: 600, stack: 0,
			legal: poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Check}},
		},
	}
	for name, s := range spots {
		t.Run(name, func(t *testing.T) {
			v := s.view(t)
			for _, lv := range []Level{Easy, Medium, Hard} {
				for seed := range uint64(200) {
					checkLegal(t, v, Decide(v, lv, seeded(seed)))
				}
			}
		})
	}
}

func TestLegalize(t *testing.T) {
	checkOrBet := poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Check, poker.Bet, poker.AllIn}, MinTo: 50, MaxTo: 1000}
	callOnly := poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Call}, CallAmount: 100}
	checkOnly := poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Check}}
	tests := []struct {
		name  string
		legal poker.LegalActions
		in    poker.Action
		want  poker.Action
	}{
		{"raise becomes bet when no one bet", checkOrBet, poker.Action{Type: poker.Raise, Amount: 300}, poker.Action{Type: poker.Bet, Amount: 300}},
		{"bet clamped up to MinTo", checkOrBet, poker.Action{Type: poker.Bet, Amount: 10}, poker.Action{Type: poker.Bet, Amount: 50}},
		{"bet clamped down to MaxTo", checkOrBet, poker.Action{Type: poker.Bet, Amount: 9000}, poker.Action{Type: poker.Bet, Amount: 1000}},
		{"raise without raising becomes call", callOnly, poker.Action{Type: poker.Raise, Amount: 300}, poker.Action{Type: poker.Call}},
		{"raise without call becomes check", checkOnly, poker.Action{Type: poker.Raise, Amount: 300}, poker.Action{Type: poker.Check}},
		{"call without call becomes check", checkOnly, poker.Action{Type: poker.Call}, poker.Action{Type: poker.Check}},
		{"check facing a bet becomes fold", callOnly, poker.Action{Type: poker.Check}, poker.Action{Type: poker.Fold}},
		{"fold stays fold", checkOnly, poker.Action{Type: poker.Fold}, poker.Action{Type: poker.Fold}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := legalize(tt.in, tt.legal); got != tt.want {
				t.Fatalf("legalize(%+v) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}

func TestHardFoldsTrashToABigBet(t *testing.T) {
	s := spot{
		hole: []string{"7c", "2d"}, board: []string{"Ah", "Kd", "Qs"}, opponents: 1, pot: 1900, stack: 4000,
		legal: poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Call, poker.Raise, poker.AllIn}, CallAmount: 900, MinTo: 1800, MaxTo: 4000},
	}
	v := s.view(t)
	for seed := range uint64(100) {
		if a := Decide(v, Hard, seeded(seed)); a.Type != poker.Fold {
			t.Fatalf("seed %d: hard played %s with 7-2 against a big bet", seed, a.Type)
		}
	}
}

func TestHardBetsStrongHandsMoreThanEasy(t *testing.T) {
	s := spot{
		hole: []string{"As", "Ah"}, board: []string{"Ad", "Kc", "7h"}, opponents: 1, pot: 300, stack: 4850,
		legal: poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Check, poker.Bet, poker.AllIn}, MinTo: 50, MaxTo: 4850},
	}
	v := s.view(t)
	bets := func(l Level) int {
		n := 0
		for seed := range uint64(1000) {
			if Decide(v, l, seeded(seed)).Type == poker.Bet {
				n++
			}
		}
		return n
	}
	hard, easy := bets(Hard), bets(Easy)
	if hard <= easy+150 {
		t.Fatalf("bets with a set of aces: hard %d, easy %d of 1000; want hard clearly ahead", hard, easy)
	}
}

func TestBetSizeIsMultipleOfSmallBlind(t *testing.T) {
	s := spot{
		hole: []string{"As", "Ah"}, board: []string{"Ad", "Kc", "7h"}, opponents: 1, pot: 300, stack: 4850,
		legal: poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Check, poker.Bet, poker.AllIn}, MinTo: 50, MaxTo: 4850},
	}
	v := s.view(t)
	for seed := range uint64(300) {
		a := Decide(v, Hard, seeded(seed))
		if a.Type == poker.Bet && a.Amount%25 != 0 && a.Amount != v.Legal.MaxTo {
			t.Fatalf("seed %d: bet %d is not a multiple of the small blind", seed, a.Amount)
		}
	}
}

// Decide must not change the view it gets.
func TestDecideDoesNotChangeTheView(t *testing.T) {
	s := spot{
		hole: []string{"Qd", "Jd"}, board: []string{"2s", "5h", "Td"}, opponents: 2, pot: 400, stack: 4800,
		legal: poker.LegalActions{Types: []poker.ActionType{poker.Fold, poker.Check, poker.Bet, poker.AllIn}, MinTo: 50, MaxTo: 4800},
	}
	v := s.view(t)
	board := slices.Clone(v.Board)
	hole := slices.Clone(v.Players[0].HoleCards)
	for seed := range uint64(50) {
		Decide(v, Hard, seeded(seed))
	}
	if !slices.Equal(board, v.Board) || !slices.Equal(hole, v.Players[0].HoleCards) {
		t.Fatal("Decide changed the view")
	}
}
