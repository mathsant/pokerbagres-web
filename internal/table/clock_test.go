package table

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// --- turn clock (T033) ---

// headsUp seats two players and connects both; returns the views channels.
func headsUp(t *testing.T, tbl *Table) (a, b <-chan Outbound) {
	t.Helper()
	sit(t, tbl, guest(1), "Ana")
	sit(t, tbl, guest(2), "Bia")
	a, b = connect(t, tbl, guest(1)), connect(t, tbl, guest(2))
	synctest.Wait()
	return a, b
}

func TestTurnThenReserveThenAutoAction(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 2)
		a, _ := headsUp(t, tbl)
		v := latest(t, a)
		if v.Clock == nil || v.Clock.TurnRemaining != 20*time.Second || v.Clock.ReserveRemaining != 30*time.Second {
			t.Fatalf("clock at start: %+v", v.Clock)
		}
		actor := v.Hand.ToAct

		time.Sleep(DefaultRules().DealGrace + 25*time.Second)
		synctest.Wait()
		// Reconnect in the middle of the reserve: the clock says what is left.
		c := connect(t, tbl, guest(1))
		v = latest(t, c)
		if !v.Clock.UsingReserve || v.Clock.TurnRemaining != 0 || v.Clock.ReserveRemaining != 25*time.Second {
			t.Fatalf("clock in reserve: %+v", v.Clock)
		}

		time.Sleep(25 * time.Second)
		synctest.Wait()
		v = latest(t, a)
		// Small blind facing the big blind cannot check: it folds.
		if v.Table.HandSeq != 1 || v.Table.Phase != PhaseShowdownPause {
			t.Fatalf("after time ran out: phase %s", v.Table.Phase)
		}
		if last := v.Hand.History[len(v.Hand.History)-1]; last.Seat != actor || last.Type != poker.Fold {
			t.Fatalf("last action = %+v", last)
		}
	})
}

func TestTimeoutChecksWhenItCan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 2)
		a, _ := headsUp(t, tbl)
		v := latest(t, a)
		// The small blind calls; the big blind may check, and lets time run out.
		sb := guest(v.Hand.ToAct + 1)
		if err := do(tbl, sb, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Call}}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		bbSeat := latest(t, a).Hand.ToAct
		time.Sleep(50 * time.Second)
		synctest.Wait()
		v = latest(t, a)
		if v.Hand.Street != poker.Flop {
			t.Fatalf("street = %s, want flop after the automatic check", v.Hand.Street)
		}
		var found bool
		for _, r := range v.Hand.History {
			if r.Seat == bbSeat && r.Type == poker.Check {
				found = true
			}
		}
		if !found {
			t.Fatal("no automatic check")
		}
	})
}

func TestActingInTimeKeepsReserveAndCancelsTimer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 2)
		a, _ := headsUp(t, tbl)
		v := latest(t, a)
		sb := guest(v.Hand.ToAct + 1)
		time.Sleep(DefaultRules().DealGrace + 30*time.Second) // 10 s into the reserve
		synctest.Wait()
		if err := do(tbl, sb, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Call}}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		v = latest(t, a)
		// Big blind checks quickly; on the flop the big blind acts first, then sb.
		bb := guest(v.Hand.ToAct + 1)
		if err := do(tbl, bb, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Check}}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		v = latest(t, a)
		if err := do(tbl, bb, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Check}}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		v = latest(t, a)
		if guest(v.Clock.Seat+1) != sb {
			t.Fatalf("clock seat %d", v.Clock.Seat)
		}
		if v.Clock.ReserveRemaining != 20*time.Second {
			t.Fatalf("reserve = %s, want 20s left", v.Clock.ReserveRemaining)
		}
		// The reserve timer of the first turn (due at 50 s) must not act.
		time.Sleep(25 * time.Second)
		synctest.Wait()
		if !empty(a) {
			t.Fatal("an old timer acted")
		}
	})
}

func TestReserveRefillsEachHand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 2)
		a, _ := headsUp(t, tbl)
		v := latest(t, a)
		sb := guest(v.Hand.ToAct + 1)
		time.Sleep(40 * time.Second)
		synctest.Wait()
		if err := do(tbl, sb, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Fold}}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(3 * time.Second)
		synctest.Wait()
		v = latest(t, a)
		if v.Table.HandSeq != 2 || v.Clock.ReserveRemaining != 30*time.Second {
			t.Fatalf("hand %d reserve %s", v.Table.HandSeq, v.Clock.ReserveRemaining)
		}
	})
}

// --- sitting out (T035) ---

func TestTwoTimedOutHandsSitOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 3)
		sit(t, tbl, guest(1), "Ana")
		sit(t, tbl, guest(2), "Bia")
		sit(t, tbl, guest(3), "Caio")
		synctest.Wait()
		var watch <-chan Outbound
		// Hand 1 started before Caio sat: play it normally.
		playUntilHandEnds(t, tbl, watch, "")
		time.Sleep(DefaultRules().ShowdownPause)
		synctest.Wait()
		// Ana and Bia act at once on every turn; Caio never acts.
		for range 2 {
			playUntilHandEnds(t, tbl, watch, guest(3))
			time.Sleep(DefaultRules().ShowdownPause)
			synctest.Wait()
		}
		v := currentView(t, tbl, guest(1))
		if v.Table.HandSeq != 4 {
			t.Fatalf("hand %d", v.Table.HandSeq)
		}
		caio := v.Seats[2]
		if caio.Status != StatusSittingOut || caio.InHand || caio.StreetBet != 0 {
			t.Fatalf("Caio in hand 4: %+v", caio)
		}
		// Back to the game: only when sitting out, and in the next hand.
		if err := do(tbl, guest(1), SitBack{ActionSeq: v.StateSeq}); err == nil {
			t.Fatal("sit back while active accepted")
		}
		if err := do(tbl, guest(3), SitBack{ActionSeq: v.StateSeq}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		v = currentView(t, tbl, guest(1))
		if v.Seats[2].Status != StatusActive || v.Seats[2].InHand {
			t.Fatalf("after sit back: %+v", v.Seats[2])
		}
		playUntilHandEnds(t, tbl, watch, "")
		time.Sleep(DefaultRules().ShowdownPause)
		synctest.Wait()
		if v = currentView(t, tbl, guest(1)); !v.Seats[2].InHand {
			t.Fatal("Caio not dealt after sitting back")
		}
	})
}

func TestActingInTimeResetsTimeouts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 3)
		sit(t, tbl, guest(1), "Ana")
		sit(t, tbl, guest(2), "Bia")
		sit(t, tbl, guest(3), "Caio")
		synctest.Wait()
		var watch <-chan Outbound
		playUntilHandEnds(t, tbl, watch, "") // hand 1, without Caio
		time.Sleep(DefaultRules().ShowdownPause)
		synctest.Wait()
		playUntilHandEnds(t, tbl, watch, guest(3)) // Caio times out
		time.Sleep(DefaultRules().ShowdownPause)
		synctest.Wait()
		playUntilHandEnds(t, tbl, watch, "") // Caio acts in time
		time.Sleep(DefaultRules().ShowdownPause)
		synctest.Wait()
		playUntilHandEnds(t, tbl, watch, guest(3)) // times out again: only 1 in a row
		time.Sleep(DefaultRules().ShowdownPause)
		synctest.Wait()
		if v := currentView(t, tbl, guest(1)); v.Seats[2].Status != StatusActive {
			t.Fatalf("Caio = %s, want active", v.Seats[2].Status)
		}
	})
}

func TestEveryoneDisconnectedHandStillEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := liveTable(t, 2)
		sit(t, tbl, guest(1), "Ana")
		sit(t, tbl, guest(2), "Bia")
		synctest.Wait()
		saves := store.savesCount()
		time.Sleep(time.Minute)
		synctest.Wait()
		if store.savesCount() == saves {
			t.Fatal("the hand did not end with no one connected")
		}
	})
}

// playUntilHandEnds plays the current hand: everyone but slow checks or
// calls at once; slow lets the clock run out. It returns when the hand ends.
func playUntilHandEnds(t *testing.T, tbl *Table, _ <-chan Outbound, slow account.GuestID) {
	t.Helper()
	for range 1000 {
		synctest.Wait()
		v := currentView(t, tbl, guest(1))
		if v.Table.Phase != PhasePlaying {
			return
		}
		g := guest(v.Hand.ToAct + 1)
		if slow != "" && g == slow {
			time.Sleep(time.Second) // short: no one else may lose time
			continue
		}
		mine := currentView(t, tbl, g)
		if err := do(tbl, g, PlayerAction{ActionSeq: mine.StateSeq, Action: callDown(0, *mine.You.Legal)}); err != nil {
			t.Fatalf("seat %d: %v", v.Hand.ToAct, err)
		}
	}
	t.Fatal("hand did not end")
}

// currentView opens a short connection of g to read its view now.
func currentView(t *testing.T, tbl *Table, g account.GuestID) TableView {
	t.Helper()
	ch, closeConn, err := tbl.Connect(context.Background(), g)
	if err != nil {
		t.Fatalf("connect %s: %v", g, err)
	}
	defer closeConn()
	return (<-ch).(TableView)
}
