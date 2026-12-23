package table

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// --- consecutive hands (T029) ---

func TestHandStartsWithTwoPlayers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 3)
		sit(t, tbl, guest(1), "Ana")
		ch := connect(t, tbl, guest(1))
		synctest.Wait()
		if v := latest(t, ch); v.Table.Phase != PhaseWaiting || v.Hand != nil {
			t.Fatalf("one player: phase %s", v.Table.Phase)
		}
		sit(t, tbl, guest(2), "Bia")
		synctest.Wait()
		v := latest(t, ch)
		if v.Table.Phase != PhasePlaying || v.Table.HandSeq != 1 || v.Table.DealerSeat != 0 {
			t.Fatalf("after second player: phase %s hand %d dealer %d", v.Table.Phase, v.Table.HandSeq, v.Table.DealerSeat)
		}
	})
}

func TestDealerSkipsSeatsThatCannotPlay(t *testing.T) {
	// 0 active, 1 empty, 2 sitting out, 3 active, 4 busted, 5 active.
	tbl, _ := syncTable(t, 6, StatusActive, "", StatusSittingOut, StatusActive, StatusBusted, StatusActive)
	want := []int{0, 3, 5, 0}
	for i, dealer := range want {
		tbl.maybeStartHand()
		if tbl.hand == nil {
			t.Fatalf("hand %d did not start", i+1)
		}
		if tbl.dealerSeat != dealer {
			t.Fatalf("hand %d: dealer %d, want %d", i+1, tbl.dealerSeat, dealer)
		}
		for _, s := range []int{1, 2, 4} {
			if tbl.dealt[s] {
				t.Fatalf("seat %d was dealt", s)
			}
		}
		for !tbl.hand.Finished() {
			act(t, tbl, poker.Action{Type: poker.Fold})
		}
		tbl.endPause(tbl.handSeq)
	}
}

func TestWaitingWithFewerThanTwo(t *testing.T) {
	tbl, _ := syncTable(t, 4, StatusActive, StatusSittingOut, StatusBusted)
	tbl.maybeStartHand()
	if tbl.hand != nil || tbl.phase != PhaseWaiting {
		t.Fatalf("phase = %s, hand = %v", tbl.phase, tbl.hand)
	}
}

func TestShowdownPauseThenNextHand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := liveTable(t, 3)
		sit(t, tbl, guest(1), "Ana")
		sit(t, tbl, guest(2), "Bia")
		ch := connect(t, tbl, guest(1))
		synctest.Wait()
		v := latest(t, ch)
		saves := store.savesCount()

		// The player to act folds: the hand ends.
		actor := guest(v.Hand.ToAct + 1)
		if err := do(tbl, actor, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Fold}}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		v = latest(t, ch)
		if v.Table.Phase != PhaseShowdownPause || v.Hand == nil || v.Hand.Result == nil {
			t.Fatalf("after fold: phase %s", v.Table.Phase)
		}
		if store.savesCount() != saves+1 {
			t.Fatalf("saves = %d, want %d", store.savesCount(), saves+1)
		}
		s := store.lastSave()
		var total int64
		for _, p := range s.Players {
			total += p.Stack
		}
		if total != 10000 || s.Table.HandSeq != 1 {
			t.Fatalf("saved stacks sum %d, hand %d", total, s.Table.HandSeq)
		}

		time.Sleep(2900 * time.Millisecond)
		synctest.Wait()
		if !empty(ch) {
			t.Fatal("next hand started before the pause")
		}
		time.Sleep(100 * time.Millisecond)
		synctest.Wait()
		v = latest(t, ch)
		if v.Table.Phase != PhasePlaying || v.Table.HandSeq != 2 || v.Table.DealerSeat != 1 {
			t.Fatalf("after pause: phase %s hand %d dealer %d", v.Table.Phase, v.Table.HandSeq, v.Table.DealerSeat)
		}
	})
}

func TestBustedAfterLosingEverything(t *testing.T) {
	tbl, store := syncTable(t, 2, StatusActive, StatusActive)
	// Dealer 0: seat 1 is dealt first. Seat 1 gets aces, seat 0 gets 7-2;
	// burn, flop, burn, turn, burn, river give seat 0 nothing.
	tbl.shuffle = deckFrom(t, "As", "2c", "Ah", "7d", "5h", "Ks", "Kh", "3d", "6h", "4c", "8h", "9s")
	tbl.maybeStartHand()
	act(t, tbl, poker.Action{Type: poker.AllIn})
	act(t, tbl, poker.Action{Type: poker.AllIn})
	if !tbl.hand.Finished() {
		t.Fatal("hand should be over")
	}
	r, _ := tbl.hand.Result()
	var busted *Player
	for _, p := range tbl.players {
		if r.FinalStacks[p.Seat] == 0 {
			busted = p
		}
	}
	if busted == nil || busted.Seat != 0 {
		t.Fatalf("seat 0 should lose everything: final stacks %v", r.FinalStacks)
	}
	if busted.Status != StatusBusted || busted.Stack != 0 {
		t.Fatalf("loser = %+v", busted)
	}
	if s := store.lastSave(); s.Players[busted.Seat].Status != StatusBusted {
		t.Fatalf("saved status %s", s.Players[busted.Seat].Status)
	}
	tbl.endPause(tbl.handSeq)
	if tbl.phase != PhaseWaiting {
		t.Fatalf("one player left with chips: phase %s", tbl.phase)
	}
}

// --- closing (T039) ---

func TestCloseTableAnnulsHand(t *testing.T) {
	tbl, store := liveTable(t, 3)
	sit(t, tbl, guest(1), "Ana")
	sit(t, tbl, guest(2), "Bia")
	a, b := connect(t, tbl, guest(1)), connect(t, tbl, guest(2))
	v := latest(t, a)
	latest(t, b)
	// One call moves chips into the pot; closing must give them back.
	actor := guest(v.Hand.ToAct + 1)
	if err := do(tbl, actor, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Raise, Amount: 500}}); err != nil {
		t.Fatal(err)
	}
	v = latest(t, a)
	latest(t, b)
	if err := do(tbl, guest(1), CloseTable{ActionSeq: v.StateSeq}); !errors.Is(err, ErrNotHost) {
		t.Fatalf("close by non host: %v", err)
	}
	if err := do(tbl, guest(0), CloseTable{ActionSeq: v.StateSeq}); err != nil {
		t.Fatal(err)
	}
	for _, ch := range []<-chan Outbound{a, b} {
		m := next(t, ch)
		c, ok := m.(Closed)
		if !ok {
			t.Fatalf("message %T, want Closed", m)
		}
		var sum int64
		for _, r := range c.Scoreboard {
			sum += r.Net
			if r.Net != 0 || r.Seated {
				t.Fatalf("hand not annulled: %+v", r)
			}
		}
		if sum != 0 || len(c.Scoreboard) != 2 {
			t.Fatalf("scoreboard %+v", c.Scoreboard)
		}
		if _, ok := <-ch; ok {
			t.Fatal("connection still open")
		}
	}
	s := store.lastSave()
	if s.Table.Status != TableClosed || s.Table.ClosedAt == nil {
		t.Fatalf("saved table = %+v", s.Table)
	}
	for _, e := range s.Ledger {
		if e.Kind != CashOut || e.Amount != 5000 {
			t.Fatalf("closing entries = %+v", s.Ledger)
		}
	}
	if err := do(tbl, guest(0), CloseTable{ActionSeq: v.StateSeq}); !errors.Is(err, ErrClosed) {
		t.Fatalf("after closing: %v", err)
	}
	if _, err := tbl.Sit(t.Context(), guest(5), "Novo"); !errors.Is(err, ErrClosed) {
		t.Fatalf("sit after closing: %v", err)
	}
}

func TestIdleClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := liveTable(t, 3)
		sit(t, tbl, guest(1), "Ana")
		time.Sleep(29 * time.Minute)
		synctest.Wait()
		// A connection before the deadline cancels the timer.
		_, closeConn, err := tbl.Connect(t.Context(), guest(1))
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Minute)
		synctest.Wait()
		if store.lastSave().Table.Status != TableOpen {
			t.Fatal("closed while someone was connected")
		}
		closeConn()
		time.Sleep(30*time.Minute - time.Second)
		synctest.Wait()
		if store.lastSave().Table.Status != TableOpen {
			t.Fatal("closed too early")
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if store.lastSave().Table.Status != TableClosed {
			t.Fatal("not closed after 30 min with no one connected")
		}
		if _, err := tbl.Sit(t.Context(), guest(2), "Bia"); !errors.Is(err, ErrClosed) {
			t.Fatalf("sit after idle close: %v", err)
		}
	})
}

// --- pause without people (spec 003, RF-024) ---

func TestBotsDoNotPlayAlone(t *testing.T) {
	// Seat 0 is a person sitting out, seat 1 a busted person, seats 2-4 bots.
	tbl, _ := syncTable(t, 5, StatusSittingOut, StatusBusted, StatusActive, StatusActive, StatusActive)
	for s := 2; s < 5; s++ {
		makeBot(t, tbl, s, bot.Medium)
	}
	tbl.maybeStartHand()
	if tbl.phase != PhaseWaiting || tbl.hand != nil {
		t.Fatalf("bots alone: phase %s, want waiting", tbl.phase)
	}
	// The person comes back: the hand starts.
	if err := tbl.do(guest(0), SitBack{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if tbl.phase != PhasePlaying {
		t.Fatalf("after sit back: phase %s, want a hand", tbl.phase)
	}
}

func TestRebuyWakesATableOfBots(t *testing.T) {
	tbl, _ := syncTable(t, 3, StatusBusted, StatusActive)
	makeBot(t, tbl, 1, bot.Easy)
	tbl.maybeStartHand()
	if tbl.phase != PhaseWaiting {
		t.Fatalf("phase %s, want waiting", tbl.phase)
	}
	if err := tbl.do(guest(0), Rebuy{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if tbl.phase != PhasePlaying || !tbl.dealt[0] || !tbl.dealt[1] {
		t.Fatalf("heads-up person and bot: phase %s, dealt %v", tbl.phase, tbl.dealt)
	}
}
