package table

import (
	"errors"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/bot"
)

// fullTable: 4 seats, the host at seat 0 and bots at 1-3, added in seat
// order, so the bot at seat 3 is the last one in; all of them in the hand.
func fullTable(t *testing.T) *Table {
	t.Helper()
	tbl, _ := syncTable(t, 4, StatusSittingOut) // bots alone do not play
	for s := 1; s < 4; s++ {
		addBot(t, tbl, s, bot.Medium)
	}
	if err := tbl.do(guest(0), SitBack{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	for s := range 4 {
		if !tbl.dealt[s] {
			t.Fatalf("seat %d not in the hand", s)
		}
	}
	return tbl
}

func TestFullTableQueuesForBotSeats(t *testing.T) {
	tbl := fullTable(t)
	if tbl.phase != PhasePlaying {
		t.Fatal("no hand running")
	}
	last := tbl.seats[3]
	// Three bots: three people may queue, the fourth finds the table full.
	for i, nick := range []string{"Wil", "Xavi", "Yara"} {
		seat, err := tbl.sit(guest(10+i), nick)
		if err != nil || seat != -1 {
			t.Fatalf("%s: seat %d, err %v; want to wait (-1)", nick, seat, err)
		}
		if p := tbl.player(guest(10 + i)); p.Status != StatusWaiting || p.Seat != -1 {
			t.Fatalf("%s = %+v", nick, p)
		}
	}
	if _, err := tbl.sit(guest(20), "Zeca"); !errors.Is(err, ErrTableFull) {
		t.Fatalf("fourth person: %v, want ErrTableFull", err)
	}
	// Same nickname as someone waiting is refused.
	tbl2 := fullTable(t)
	if _, err := tbl2.sit(guest(10), "Wil"); err != nil {
		t.Fatal(err)
	}
	if _, err := tbl2.sit(guest(11), "wil"); !errors.Is(err, ErrNicknameTaken) {
		t.Fatalf("nickname of someone waiting: %v", err)
	}

	// During the hand, the bots that will give up their seats show it.
	v := tbl.buildView(guest(0))
	for s := 1; s < 4; s++ {
		if !v.Seats[s].LeavingAfterHand {
			t.Fatalf("bot at seat %d not marked as leaving", s)
		}
	}
	if v.WaitingCount != 3 {
		t.Fatalf("waiting count %d", v.WaitingCount)
	}
	// A waiting person connects and sees the public table.
	w := tbl.buildView(guest(10))
	if w.You.Seat != -1 || w.You.Status != StatusWaiting || w.You.HoleCards != nil {
		t.Fatalf("waiting view: %+v", w.You)
	}

	finishHand(t, tbl)
	for i := range 3 {
		p := tbl.player(guest(10 + i))
		if p.Status != StatusActive || p.Seat < 1 || p.Stack != 5000 {
			t.Fatalf("waiting person %d after the hand: %+v", i, p)
		}
		if buys := ledgerOf(tbl, p.Guest, BuyIn); len(buys) != 1 || p.SatSeq != buys[0].Seq {
			t.Fatalf("person %d buy-ins %+v, SatSeq %d", i, buys, p.SatSeq)
		}
	}
	if last.Seat != -1 || last.Status != StatusLeft || len(ledgerOf(tbl, last.Guest, CashOut)) != 1 {
		t.Fatalf("last bot = %+v", last)
	}
}

func TestLastBotInGivesUpItsSeat(t *testing.T) {
	tbl := fullTable(t)
	last := tbl.seats[3]
	if _, err := tbl.sit(guest(10), "Wil"); err != nil {
		t.Fatal(err)
	}
	v := tbl.buildView(guest(0))
	if v.Seats[1].LeavingAfterHand || v.Seats[2].LeavingAfterHand || !v.Seats[3].LeavingAfterHand {
		t.Fatal("want only the last bot in (seat 3) marked as leaving")
	}
	finishHand(t, tbl)
	if p := tbl.player(guest(10)); p.Seat != 3 {
		t.Fatalf("person took seat %d, want 3 (the last bot's)", p.Seat)
	}
	if last.Status != StatusLeft || tbl.seats[1].Bot == nil || tbl.seats[2].Bot == nil {
		t.Fatal("wrong bot left")
	}
}

func TestBetweenHandsThePersonSitsAtOnce(t *testing.T) {
	tbl, _ := syncTable(t, 2, StatusSittingOut) // no hand: the only person is out
	addBot(t, tbl, 1, bot.Easy)
	b := tbl.seats[1]
	seat, err := tbl.sit(guest(10), "Wil")
	if err != nil || seat != 1 {
		t.Fatalf("seat %d, err %v; want seat 1 at once", seat, err)
	}
	if b.Status != StatusLeft || len(ledgerOf(tbl, b.Guest, CashOut)) != 1 {
		t.Fatal("bot did not leave")
	}
}

func TestHostRemovesTheBotChosenToLeave(t *testing.T) {
	tbl := fullTable(t)
	if _, err := tbl.sit(guest(10), "Wil"); err != nil {
		t.Fatal(err)
	}
	if err := hostDo(tbl, RemoveBot{ActionSeq: tbl.stateSeq, Seat: 3}); err != nil {
		t.Fatal(err)
	}
	// Seat 3 frees anyway: no other bot is marked.
	v := tbl.buildView(guest(0))
	if v.Seats[1].LeavingAfterHand || v.Seats[2].LeavingAfterHand {
		t.Fatal("another bot marked as leaving")
	}
	finishHand(t, tbl)
	if p := tbl.player(guest(10)); p.Seat != 3 {
		t.Fatalf("person seat %d, want 3", p.Seat)
	}
	if tbl.seats[1].Bot == nil || tbl.seats[2].Bot == nil {
		t.Fatal("a bot that should stay left")
	}
}

func TestWaitingPersonLeaves(t *testing.T) {
	tbl := fullTable(t)
	if _, err := tbl.sit(guest(10), "Wil"); err != nil {
		t.Fatal(err)
	}
	if err := tbl.do(guest(10), Leave{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if p := tbl.player(guest(10)); p.Status != StatusLeft || len(ledgerOf(tbl, p.Guest, CashOut)) != 0 {
		t.Fatalf("waiting person after leaving = %+v", p)
	}
	if tbl.buildView(guest(0)).Seats[3].LeavingAfterHand {
		t.Fatal("bot still marked as leaving")
	}
	finishHand(t, tbl)
	for s := 1; s < 4; s++ {
		if tbl.seats[s] == nil || tbl.seats[s].Bot == nil {
			t.Fatalf("bot at seat %d left", s)
		}
	}
	// Coming back: waits again, with the same scoreboard row.
	if seat, err := tbl.sit(guest(10), "Wil"); err != nil || seat != 3 {
		t.Fatalf("back between hands: seat %d, err %v", seat, err)
	}
}

func TestFullTableWithoutBots(t *testing.T) {
	tbl, _ := syncTable(t, 2, StatusActive, StatusActive)
	if _, err := tbl.sit(guest(10), "Wil"); !errors.Is(err, ErrTableFull) {
		t.Fatalf("err = %v, want ErrTableFull", err)
	}
}
