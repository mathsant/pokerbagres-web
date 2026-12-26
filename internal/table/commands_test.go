package table

import (
	"errors"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// --- sitting (T026) ---

func TestSit(t *testing.T) {
	tbl, store := liveTable(t, 3)
	if seat := sit(t, tbl, guest(1), "Ana"); seat != 0 {
		t.Fatalf("first seat = %d", seat)
	}
	s := store.lastSave()
	if len(s.Players) != 1 || s.Players[0].Stack != 5000 || s.Players[0].Status != StatusActive {
		t.Fatalf("saved players = %+v", s.Players)
	}
	if len(s.Ledger) != 1 || s.Ledger[0].Kind != BuyIn || s.Ledger[0].Amount != 5000 {
		t.Fatalf("saved ledger = %+v", s.Ledger)
	}

	tests := []struct {
		name string
		g    int
		nick string
		seat int
		err  error
	}{
		{"same nickname by key", 2, " ÁNA ", 0, ErrNicknameTaken},
		{"invalid nickname", 2, "", 0, ErrInvalidNickname},
		{"second seat", 2, "Bia", 1, nil},
		{"same guest again keeps seat", 1, "Outro", 0, nil},
		{"third seat", 3, "Caio", 2, nil},
		{"table full", 4, "Duda", 0, ErrTableFull},
	}
	for _, tt := range tests {
		seat, err := tbl.Sit(t.Context(), guest(tt.g), tt.nick)
		if !errors.Is(err, tt.err) {
			t.Fatalf("%s: err = %v, want %v", tt.name, err, tt.err)
		}
		if err == nil && seat != tt.seat {
			t.Fatalf("%s: seat = %d, want %d", tt.name, seat, tt.seat)
		}
	}
	var buyIns int
	for _, e := range store.tables["LIVECODE"].Ledger {
		if e.Kind == BuyIn {
			buyIns++
		}
	}
	if buyIns != 3 {
		t.Fatalf("buy-ins = %d, want 3 (sitting again gives no new stack)", buyIns)
	}
}

func TestSitDuringHandWaitsForNextHand(t *testing.T) {
	tbl, _ := liveTable(t, 3)
	sit(t, tbl, guest(1), "Ana")
	sit(t, tbl, guest(2), "Bia")
	ch := connect(t, tbl, guest(1))
	if v := nextView(t, ch); v.Table.Phase != PhasePlaying {
		t.Fatalf("phase = %s", v.Table.Phase)
	}
	seat := sit(t, tbl, guest(3), "Caio")
	v := nextView(t, ch)
	if v.Seats[seat] == nil || v.Seats[seat].InHand {
		t.Fatalf("new seat = %+v, want seated and not in hand", v.Seats[seat])
	}
	if v.Table.HandSeq != 1 {
		t.Fatalf("hand changed: %d", v.Table.HandSeq)
	}
}

func TestSitRemoved(t *testing.T) {
	tbl, _ := syncTable(t, 3, StatusActive, StatusRemoved)
	tbl.seats[1] = nil
	tbl.players[1].Seat = -1
	if _, err := tbl.sit(guest(1), "Bia"); !errors.Is(err, ErrRemoved) {
		t.Fatalf("err = %v, want ErrRemoved", err)
	}
}

func TestSitClosed(t *testing.T) {
	tbl, _ := syncTable(t, 3, StatusActive)
	tbl.status = TableClosed
	if _, err := tbl.sit(guest(1), "Bia"); !errors.Is(err, ErrClosed) {
		t.Fatalf("err = %v, want ErrClosed", err)
	}
}

// --- connection and actions (T027) ---

func TestConnect(t *testing.T) {
	tbl, _ := liveTable(t, 3)
	if _, _, err := tbl.Connect(t.Context(), guest(1)); !errors.Is(err, ErrNotSeated) {
		t.Fatalf("connect without seat: %v", err)
	}
	sit(t, tbl, guest(1), "Ana")
	a, b := connect(t, tbl, guest(1)), connect(t, tbl, guest(1))
	va, vb := nextView(t, a), nextView(t, b)
	if va.StateSeq != vb.StateSeq || va.You.Seat != 0 {
		t.Fatalf("two connections differ: %d / %d", va.StateSeq, vb.StateSeq)
	}
	sit(t, tbl, guest(2), "Bia")
	va, vb = nextView(t, a), nextView(t, b)
	if va.StateSeq != vb.StateSeq || va.Table.Phase != vb.Table.Phase {
		t.Fatal("two connections got different states")
	}
}

func TestDisconnect(t *testing.T) {
	tbl, _ := liveTable(t, 3)
	sit(t, tbl, guest(1), "Ana")
	sit(t, tbl, guest(2), "Bia")
	ch1, closeConn, err := tbl.Connect(t.Context(), guest(1))
	if err != nil {
		t.Fatal(err)
	}
	ch2 := connect(t, tbl, guest(2))
	nextView(t, ch1)
	if v := nextView(t, ch2); !v.Seats[0].Connected {
		t.Fatal("seat 0 should be connected")
	}
	closeConn()
	if v := nextView(t, ch2); v.Seats[0].Connected {
		t.Fatal("seat 0 should be disconnected")
	}
}

func TestActionsRejected(t *testing.T) {
	tbl, store := liveTable(t, 3)
	sit(t, tbl, guest(1), "Ana")
	sit(t, tbl, guest(2), "Bia")
	ch := connect(t, tbl, guest(1))
	v := nextView(t, ch)
	toAct := v.Hand.ToAct
	actor, other := guest(toAct+1), guest(2-toAct)
	saves := store.savesCount()

	tests := []struct {
		name string
		g    account.GuestID
		c    Command
		err  error
	}{
		{"stale", actor, PlayerAction{ActionSeq: v.StateSeq - 1, Action: poker.Action{Type: poker.Call}}, ErrStale},
		{"future", actor, PlayerAction{ActionSeq: v.StateSeq + 1, Action: poker.Action{Type: poker.Call}}, ErrStale},
		{"not your turn", other, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Call}}, poker.ErrNotYourTurn},
		{"not allowed", actor, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Check}}, poker.ErrActionNotAllowed},
		{"too low", actor, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Raise, Amount: 60}}, poker.ErrAmountTooLow},
		{"not seated", guest(9), PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Fold}}, ErrNotSeated},
		{"sit back while active", actor, SitBack{ActionSeq: v.StateSeq}, ErrNotAllowedNow},
		{"rebuy while active", actor, Rebuy{ActionSeq: v.StateSeq}, ErrNotAllowedNow},
		{"remove by non host", actor, RemovePlayer{ActionSeq: v.StateSeq, Seat: 0}, ErrNotHost},
		{"close by non host", actor, CloseTable{ActionSeq: v.StateSeq}, ErrNotHost},
	}
	for _, tt := range tests {
		err := do(tbl, tt.g, tt.c)
		if !errors.Is(err, tt.err) {
			t.Fatalf("%s: err = %v, want %v", tt.name, err, tt.err)
		}
	}
	time.Sleep(20 * time.Millisecond)
	if !empty(ch) {
		t.Fatal("a rejected command sent a view")
	}
	if store.savesCount() != saves {
		t.Fatal("a rejected command saved")
	}

	// The right action with the right seq works, and the same seq again is stale.
	if err := do(tbl, actor, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Call}}); err != nil {
		t.Fatal(err)
	}
	if err := do(tbl, actor, PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Call}}); !errors.Is(err, ErrStale) {
		t.Fatalf("repeated action: %v", err)
	}
	if v2 := nextView(t, ch); v2.StateSeq != v.StateSeq+1 {
		t.Fatalf("stateSeq %d -> %d", v.StateSeq, v2.StateSeq)
	}
}

// --- new stack (T031) ---

func TestRebuy(t *testing.T) {
	tbl, store := syncTable(t, 3, StatusActive, StatusActive, StatusBusted)
	p := tbl.seats[2]
	if err := tbl.do(p.Guest, Rebuy{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if p.Status != StatusActive || p.Stack != 5000 {
		t.Fatalf("after rebuy: %+v", p)
	}
	// The first save: the hand that starts with the rebuy saves once more.
	if e := store.saves[0].Ledger; len(e) != 1 || e[0].Kind != BuyIn || e[0].Amount != 5000 || e[0].Guest != p.Guest {
		t.Fatalf("saved entries = %+v", e)
	}
	if tbl.hand == nil || !tbl.dealt[2] {
		t.Fatal("rebuy player should be in the hand that started")
	}
	if err := tbl.do(p.Guest, Rebuy{ActionSeq: tbl.stateSeq}); !errors.Is(err, ErrNotAllowedNow) {
		t.Fatalf("rebuy while active: %v", err)
	}
	// No limit: bust again and buy again.
	for i := range 3 {
		p.Status, p.Stack = StatusBusted, 0
		if err := tbl.do(p.Guest, Rebuy{ActionSeq: tbl.stateSeq}); err != nil {
			t.Fatalf("rebuy %d: %v", i, err)
		}
	}
	if rows := tbl.scoreboard(); rowOf(rows, "P2").BuyIns != 5 {
		t.Fatalf("buy-ins = %d, want 5", rowOf(rows, "P2").BuyIns)
	}
}

func TestRebuyDuringHandJoinsNextHand(t *testing.T) {
	tbl, _ := syncTable(t, 3, StatusActive, StatusActive, StatusBusted)
	tbl.maybeStartHand()
	p := tbl.seats[2]
	if err := tbl.do(p.Guest, Rebuy{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if tbl.dealt[2] {
		t.Fatal("joined the running hand")
	}
	for !tbl.hand.Finished() {
		act(t, tbl, poker.Action{Type: poker.Fold})
	}
	tbl.endPause(tbl.handSeq)
	if !tbl.dealt[2] {
		t.Fatal("not dealt in the next hand")
	}
}

func rowOf(rows []ScoreRow, nick string) ScoreRow {
	for _, r := range rows {
		if r.Nickname == nick {
			return r
		}
	}
	return ScoreRow{}
}

// --- leave and remove (T037) ---

func TestLeaveBetweenHands(t *testing.T) {
	tbl, store := syncTable(t, 3, StatusActive)
	p := tbl.seats[0]
	if err := tbl.do(p.Guest, Leave{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if p.Status != StatusLeft || p.Seat != -1 || tbl.seats[0] != nil {
		t.Fatalf("after leave: %+v", p)
	}
	if e := store.lastSave().Ledger; len(e) != 1 || e[0].Kind != CashOut || e[0].Amount != 5000 {
		t.Fatalf("saved entries = %+v", e)
	}
	// Coming back: same row, new stack.
	seat, err := tbl.sit(p.Guest, "Volta")
	if err != nil || seat != 0 || p.Stack != 5000 {
		t.Fatalf("sit again: seat %d err %v stack %d", seat, err, p.Stack)
	}
	rows := tbl.scoreboard()
	if len(rows) != 1 || rows[0].BuyIns != 2 || rows[0].Net != 0 || rows[0].Nickname != "Volta" {
		t.Fatalf("scoreboard = %+v", rows)
	}
}

func TestLeaveDuringHandFoldsOnTurn(t *testing.T) {
	tbl, _ := syncTable(t, 3, actives(3)...)
	tbl.maybeStartHand()
	toAct := tbl.hand.View(poker.Spectator).ToAct
	// Someone who is not to act asks to leave: nothing happens until their turn.
	leaver := tbl.seats[(toAct+1)%3]
	if err := tbl.do(leaver.Guest, Leave{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if leaver.Seat < 0 || !leaver.leaveAfterHand {
		t.Fatalf("leaver = %+v", leaver)
	}
	if v := tbl.buildView(guest(toAct)); !v.Seats[leaver.Seat].LeavingAfterHand {
		t.Fatal("view should show leaving after hand")
	}
	act(t, tbl, poker.Action{Type: poker.Call})
	// It is the leaver's turn: the fold is queued on the table goroutine; run it.
	if l, _ := tbl.hand.Legal(); l.Seat != leaver.Seat {
		t.Fatalf("turn of %d, want leaver %d", l.Seat, leaver.Seat)
	}
	tbl.autoAct(poker.Action{Type: poker.Fold})
	if tbl.hand.View(poker.Spectator).Players[leaver.Seat].InHand {
		t.Fatal("leaver still in hand")
	}
	for !tbl.hand.Finished() {
		act(t, tbl, poker.Action{Type: poker.Fold})
	}
	if leaver.Status != StatusLeft || leaver.Seat != -1 {
		t.Fatalf("after the hand: %+v", leaver)
	}
	var cashOut int64 = -1
	for _, e := range tbl.ledger {
		if e.Guest == leaver.Guest && e.Kind == CashOut {
			cashOut = e.Amount
		}
	}
	if cashOut <= 0 {
		t.Fatalf("cash out = %d", cashOut)
	}
}

func TestLeaveOnOwnTurnFoldsAtOnce(t *testing.T) {
	tbl, _ := syncTable(t, 3, actives(3)...)
	tbl.maybeStartHand()
	l, _ := tbl.hand.Legal()
	p := tbl.seats[l.Seat]
	if err := tbl.do(p.Guest, Leave{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if tbl.hand.View(poker.Spectator).Players[l.Seat].InHand {
		t.Fatal("should have folded at once")
	}
}

func TestRemovePlayer(t *testing.T) {
	tbl, _ := liveTable(t, 3)
	sit(t, tbl, guest(1), "Bia")
	ch := connect(t, tbl, guest(1))
	v := nextView(t, ch)
	if err := do(tbl, guest(1), RemovePlayer{ActionSeq: v.StateSeq, Seat: 0}); !errors.Is(err, ErrNotHost) {
		t.Fatalf("remove by non host: %v", err)
	}
	// The host (guest 0) is not even seated, and still may remove.
	if err := do(tbl, guest(0), RemovePlayer{ActionSeq: v.StateSeq, Seat: 2}); !errors.Is(err, ErrInvalidSeat) {
		t.Fatalf("remove empty seat: %v", err)
	}
	if err := do(tbl, guest(0), RemovePlayer{ActionSeq: v.StateSeq, Seat: 0}); err != nil {
		t.Fatal(err)
	}
	if _, ok := next(t, ch).(Removed); !ok {
		t.Fatal("removed player was not told")
	}
	if _, ok := <-ch; ok {
		t.Fatal("connection still open")
	}
	if _, err := tbl.Sit(t.Context(), guest(1), "Bia"); !errors.Is(err, ErrRemoved) {
		t.Fatalf("sit after removal: %v", err)
	}
	if _, _, err := tbl.Connect(t.Context(), guest(1)); !errors.Is(err, ErrRemoved) {
		t.Fatalf("connect after removal: %v", err)
	}
}

func TestRemoveDuringHandWaitsForTheEnd(t *testing.T) {
	tbl, _ := syncTable(t, 3, actives(3)...)
	tbl.maybeStartHand()
	l, _ := tbl.hand.Legal()
	target := (l.Seat + 1) % 3
	if target == 0 {
		target = (l.Seat + 2) % 3 // never the host
	}
	p := tbl.seats[target]
	if err := tbl.do(guest(0), RemovePlayer{ActionSeq: tbl.stateSeq, Seat: target}); err != nil {
		t.Fatal(err)
	}
	if p.Seat != target {
		t.Fatal("removed before the end of the hand")
	}
	for !tbl.hand.Finished() {
		if l, _ := tbl.hand.Legal(); l.Seat == target {
			tbl.autoAct(poker.Action{Type: poker.Fold})
			continue
		}
		act(t, tbl, poker.Action{Type: poker.Fold})
	}
	if p.Status != StatusRemoved || p.Seat != -1 {
		t.Fatalf("after the hand: %+v", p)
	}
}

func TestHostWhoLeftKeepsPowers(t *testing.T) {
	tbl, _ := syncTable(t, 3, StatusActive, StatusActive)
	if err := tbl.do(guest(0), Leave{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if err := tbl.do(guest(0), RemovePlayer{ActionSeq: tbl.stateSeq, Seat: 1}); err != nil {
		t.Fatalf("remove after leaving: %v", err)
	}
	if err := tbl.do(guest(0), CloseTable{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatalf("close after leaving: %v", err)
	}
}
