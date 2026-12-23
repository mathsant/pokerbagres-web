package table

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// The first turn after new cards has a grace before the clock (spec 004, RF-009).
func TestGraceOnlyAfterNewCards(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 2)
		a, _ := headsUp(t, tbl)
		grace := DefaultRules().DealGrace
		wantClock := func(when string, grace, turn time.Duration) TableView {
			t.Helper()
			synctest.Wait()
			v := currentView(t, tbl, guest(1))
			c := v.Clock
			if c == nil || c.GraceRemaining != grace || c.TurnRemaining != turn || c.UsingReserve || c.ReserveRemaining != 30*time.Second {
				t.Fatalf("%s: clock %+v, want grace %s and turn %s", when, c, grace, turn)
			}
			return v
		}
		play := func(v TableView, typ poker.ActionType) {
			t.Helper()
			if err := do(tbl, guest(v.Hand.ToAct+1), PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: typ}}); err != nil {
				t.Fatal(err)
			}
		}

		wantClock("deal", grace, 20*time.Second)
		time.Sleep(time.Second)
		v := wantClock("1 s into the grace", grace-time.Second, 20*time.Second)
		// Acting during the grace counts at once, and the next turn has none.
		play(v, poker.Call)
		v = wantClock("second turn of the street", 0, 20*time.Second)
		time.Sleep(time.Second)
		play(v, poker.Check)
		wantClock("flop", grace, 20*time.Second)
		time.Sleep(grace + 5*time.Second)
		v = wantClock("5 s after the grace", 0, 15*time.Second)
		play(v, poker.Check)
		wantClock("second turn of the flop", 0, 20*time.Second)

		// The reserve starts only after grace and turn time.
		v = currentView(t, tbl, guest(1))
		play(v, poker.Check)
		wantClock("turn card", grace, 20*time.Second)
		_ = latest(t, a)
		time.Sleep(grace + 20*time.Second + time.Second)
		synctest.Wait()
		c := currentView(t, tbl, guest(1)).Clock
		if !c.UsingReserve || c.TurnRemaining != 0 || c.ReserveRemaining != 29*time.Second {
			t.Fatalf("reserve after the grace: %+v", c)
		}
	})
}

// allInCall makes everyone go all-in or call until the hand ends.
func allInCall(t *testing.T, tbl *Table) {
	t.Helper()
	for !tbl.hand.Finished() {
		l, _ := tbl.hand.Legal()
		a := poker.Action{Type: poker.AllIn}
		if l.MaxTo == 0 {
			a.Type = poker.Call
		}
		act(t, tbl, a)
	}
}

// The pause between hands covers what there is to show (spec 004, RF-012).
func TestEndPauseFollowsTheEnding(t *testing.T) {
	r := DefaultRules()
	toStreet := func(t *testing.T, tbl *Table, s poker.Street) {
		t.Helper()
		for tbl.hand.View(poker.Spectator).Street != s {
			l, _ := tbl.hand.Legal()
			act(t, tbl, callDown(0, l))
		}
	}
	tests := []struct {
		name string
		play func(t *testing.T, tbl *Table)
		want time.Duration
	}{
		{"everyone folds", func(t *testing.T, tbl *Table) {
			for !tbl.hand.Finished() {
				act(t, tbl, poker.Action{Type: poker.Fold})
			}
		}, r.FoldPause},
		{"showdown on the river", func(t *testing.T, tbl *Table) {
			for !tbl.hand.Finished() {
				l, _ := tbl.hand.Legal()
				act(t, tbl, callDown(0, l))
			}
		}, r.ShowdownPause},
		{"all-in on the river", func(t *testing.T, tbl *Table) { toStreet(t, tbl, poker.River); allInCall(t, tbl) }, r.ShowdownPause},
		{"all-in on the turn", func(t *testing.T, tbl *Table) { toStreet(t, tbl, poker.Turn); allInCall(t, tbl) }, r.ShowdownPause + r.RunoutStreetPause},
		{"all-in on the flop", func(t *testing.T, tbl *Table) { toStreet(t, tbl, poker.Flop); allInCall(t, tbl) }, r.ShowdownPause + 2*r.RunoutStreetPause},
		{"all-in before the flop", allInCall, r.ShowdownPause + 3*r.RunoutStreetPause},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tbl, _ := syncTable(t, 3, actives(3)...)
			tbl.maybeStartHand()
			tt.play(t, tbl)
			if got := tbl.endPauseTime(); got != tt.want {
				t.Fatalf("pause %s, want %s", got, tt.want)
			}
		})
	}

	t.Run("blinds all-in end the hand at the deal", func(t *testing.T) {
		tbl, _ := syncTable(t, 2, actives(2)...)
		tbl.seats[0].Stack, tbl.seats[1].Stack = 10, 10
		tbl.maybeStartHand()
		if tbl.phase != PhaseShowdownPause {
			t.Fatalf("phase %s", tbl.phase)
		}
		if got, want := tbl.endPauseTime(), r.ShowdownPause+3*r.RunoutStreetPause; got != want {
			t.Fatalf("pause %s, want %s", got, want)
		}
	})
}
