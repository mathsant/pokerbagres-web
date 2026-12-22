package table

import (
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// policy picks the action for the player to act.
type policy func(step int, l poker.LegalActions) poker.Action

func callDown(_ int, l poker.LegalActions) poker.Action {
	if slices.Contains(l.Types, poker.Check) {
		return poker.Action{Type: poker.Check}
	}
	return poker.Action{Type: poker.Call}
}

func everyoneFolds(_ int, _ poker.LegalActions) poker.Action {
	return poker.Action{Type: poker.Fold}
}

// shoveThenCallThenFold: the first player goes all-in, the second calls with
// everything, the others fold, and the board runs out with cards exposed.
func shoveThenCallThenFold(step int, l poker.LegalActions) poker.Action {
	switch step {
	case 0:
		return poker.Action{Type: poker.AllIn}
	case 1:
		if slices.Contains(l.Types, poker.AllIn) {
			return poker.Action{Type: poker.AllIn}
		}
		return poker.Action{Type: poker.Call}
	}
	return poker.Action{Type: poker.Fold}
}

// foldSome: two early players fold, the rest call down to the showdown.
func foldSome(step int, l poker.LegalActions) poker.Action {
	if step < 2 {
		return poker.Action{Type: poker.Fold}
	}
	return callDown(step, l)
}

func TestViewNeverLeaksCards(t *testing.T) {
	tests := []struct {
		name   string
		policy policy
	}{
		{"showdown", callDown},
		{"showdown with folds", foldSome},
		{"everyone folds", everyoneFolds},
		{"all-in with board to come", shoveThenCallThenFold},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tbl, _ := syncTable(t, 6, actives(6)...)
			tbl.maybeStartHand()
			if tbl.hand == nil {
				t.Fatal("hand did not start")
			}
			dealt := holeCards(tbl.hand)
			if len(dealt) != 6 {
				t.Fatalf("dealt to %d seats", len(dealt))
			}
			checkAllViews(t, tbl, dealt)
			for step := 0; !tbl.hand.Finished(); step++ {
				l, _ := tbl.hand.Legal()
				act(t, tbl, tt.policy(step, l))
				checkAllViews(t, tbl, dealt)
			}
			if tbl.phase != PhaseShowdownPause {
				t.Fatalf("phase = %s after the hand", tbl.phase)
			}
		})
	}
}

// checkAllViews checks the view of every seated player: no hidden card of
// another player, never the cards of who folded, legal only on the turn.
func checkAllViews(t *testing.T, tbl *Table, dealt map[int][]card.Card) {
	t.Helper()
	public := map[card.Card]bool{}
	for _, c := range viewCards(spectatorView(tbl)) {
		public[c] = true
	}
	folded := map[int]bool{}
	for _, r := range tbl.hand.View(poker.Spectator).History {
		if r.Type == poker.Fold {
			folded[r.Seat] = true
		}
	}
	toAct := tbl.hand.View(poker.Spectator).ToAct
	for seat, p := range tbl.seats {
		if p == nil {
			continue
		}
		v := tbl.buildView(p.Guest)
		for _, c := range viewCards(v) {
			if public[c] || slices.Contains(dealt[seat], c) {
				continue
			}
			t.Fatalf("seat %d sees hidden card %s (street %s)", seat, c, tbl.hand.Street())
		}
		for other := range folded {
			if other == seat {
				continue
			}
			for _, c := range dealt[other] {
				if slices.Contains(viewCards(v), c) {
					t.Fatalf("seat %d sees card %s of folded seat %d", seat, c, other)
				}
			}
		}
		if (v.You.Legal != nil) != (seat == toAct) {
			t.Fatalf("seat %d: legal present = %v, toAct = %d", seat, v.You.Legal != nil, toAct)
		}
		if len(v.Seats) != tbl.seatCount {
			t.Fatalf("seats has %d entries, want %d", len(v.Seats), tbl.seatCount)
		}
	}
}

// spectatorView is the view of someone with no seat in the hand.
func spectatorView(tbl *Table) TableView {
	return tbl.buildView("nobody")
}

func TestViewOutsideTheHand(t *testing.T) {
	// seat 0..3 active, 4 sitting out, 5 empty.
	tbl, _ := syncTable(t, 6, StatusActive, StatusActive, StatusActive, StatusActive, StatusSittingOut)
	tbl.maybeStartHand()
	dealt := holeCards(tbl.hand)
	if _, ok := dealt[4]; ok {
		t.Fatal("sitting out player was dealt")
	}
	v := tbl.buildView(guest(4))
	if v.You.HoleCards != nil || v.You.Legal != nil || v.You.BestHand != nil {
		t.Fatalf("sitting out player has private data: %+v", v.You)
	}
	if v.You.Seat != 4 || v.You.Status != StatusSittingOut {
		t.Fatalf("you = %+v", v.You)
	}
	for _, c := range viewCards(v) {
		for _, cards := range dealt {
			if slices.Contains(cards, c) {
				t.Fatalf("sitting out player sees %s", c)
			}
		}
	}
	if v.Seats[5] != nil {
		t.Fatalf("empty seat = %+v, want nil", v.Seats[5])
	}
	if v.Seats[4] == nil || v.Seats[4].InHand {
		t.Fatalf("sitting out seat = %+v", v.Seats[4])
	}
	if v.Clock == nil || v.Clock.Seat != v.Hand.ToAct || v.Clock.TurnRemaining <= 0 {
		t.Fatalf("clock = %+v", v.Clock)
	}
	if len(v.Scoreboard) != 5 {
		t.Fatalf("scoreboard has %d rows", len(v.Scoreboard))
	}
}

func TestViewBusted(t *testing.T) {
	tbl, _ := syncTable(t, 3, StatusActive, StatusActive, StatusBusted)
	tbl.maybeStartHand()
	v := tbl.buildView(guest(2))
	if v.You.HoleCards != nil || v.You.Status != StatusBusted {
		t.Fatalf("busted you = %+v", v.You)
	}
	if v.Table.Phase != PhasePlaying {
		t.Fatalf("phase = %s", v.Table.Phase)
	}
}

func TestViewWaiting(t *testing.T) {
	tbl, _ := syncTable(t, 4, StatusActive)
	tbl.maybeStartHand()
	v := tbl.buildView(guest(0))
	if v.Table.Phase != PhaseWaiting || v.Hand != nil || v.Clock != nil {
		t.Fatalf("waiting view: phase %s, hand %v, clock %v", v.Table.Phase, v.Hand, v.Clock)
	}
	if !v.You.IsHost {
		t.Fatal("guest 0 is the host")
	}
}
