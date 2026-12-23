package table

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// publicRules has quiet bots off the way: long turns, the default limits.
func publicRules() Rules {
	r := DefaultRules()
	r.PublicTables = true
	return r
}

// livePublicTable is liveTableWith for a public table created by guest(0).
func livePublicTable(t *testing.T, seatCount int) (*Table, *memStore) {
	t.Helper()
	store := newMemStore()
	nt := NewTable{
		Code: "PUBLCODE", Name: "Mesa", SmallBlind: 25, BigBlind: 50, SeatCount: seatCount,
		Host: guest(0), Creator: guest(0), Public: true, CreatorAddress: "203.0.113.7",
	}
	if _, err := store.CreateTable(context.Background(), nt); err != nil {
		t.Fatal(err)
	}
	return startStored(t, store, nt.Code), store
}

// startStored starts a stored table, as after a restart.
func startStored(t *testing.T, store *memStore, code string) *Table {
	t.Helper()
	s, err := store.LoadTable(context.Background(), code)
	if err != nil {
		t.Fatal(err)
	}
	tbl := newTable(s, publicRules(), fixedDeck, store, discardLog)
	tbl.start(context.Background())
	t.Cleanup(tbl.stop)
	return tbl
}

// syncPublicTable is syncTable for a public table; seats sat in seat order.
func syncPublicTable(t *testing.T, seatCount int, statuses ...PlayerStatus) *Table {
	t.Helper()
	tbl, _ := syncTable(t, seatCount, statuses...)
	tbl.public, tbl.creator = true, guest(0)
	for i, p := range tbl.players {
		p.SatSeq = int64(i + 1)
	}
	return tbl
}

// inbox reads a connection as a client would, so its queue never fills, and
// keeps the last message.
type inbox struct {
	last  Outbound
	ended bool
	close func()
}

// listen connects g. Read the inbox only after synctest.Wait.
func listen(t *testing.T, tbl *Table, g account.GuestID) *inbox {
	t.Helper()
	ch, closeConn, err := tbl.Connect(context.Background(), g)
	if err != nil {
		t.Fatalf("Connect(%s): %v", g, err)
	}
	in := &inbox{close: closeConn}
	go func() {
		for {
			select {
			case m, ok := <-ch:
				if !ok {
					in.ended = true
					return
				}
				in.last = m
			case <-tbl.done: // the table stopped, as in a restart
				return
			}
		}
	}()
	return in
}

// seatOfGuest reads the seat of g on the table goroutine; -1 when not seated.
func seatOfGuest(t *testing.T, tbl *Table, g account.GuestID) int {
	t.Helper()
	seat := -1
	err := tbl.exec(context.Background(), func() error {
		if p := tbl.player(g); p != nil {
			seat = p.Seat
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return seat
}

func hostOf(t *testing.T, tbl *Table) account.GuestID {
	t.Helper()
	var h account.GuestID
	if err := tbl.exec(context.Background(), func() error { h = tbl.host; return nil }); err != nil {
		t.Fatal(err)
	}
	return h
}

func TestPublicTableRefusesRemoveAndClose(t *testing.T) {
	tbl := syncPublicTable(t, 4, StatusActive, StatusSittingOut)
	seq := tbl.stateSeq
	for _, g := range []account.GuestID{guest(0), guest(1), "stranger"} {
		for _, c := range []Command{RemovePlayer{ActionSeq: seq, Seat: 1}, CloseTable{ActionSeq: seq}} {
			if err := tbl.do(g, c); !errors.Is(err, ErrNotAllowedInPublic) {
				t.Fatalf("%T by %s: %v", c, g, err)
			}
		}
	}
	if tbl.stateSeq != seq || tbl.status != TableOpen || tbl.seats[1] == nil {
		t.Fatal("a refused command changed the table")
	}
	// Bots belong to the host, as at a private table.
	if err := tbl.do(guest(1), AddBot{ActionSeq: seq, Seat: 2, Level: bot.Easy}); !errors.Is(err, ErrNotHost) {
		t.Fatalf("bot by another person: %v", err)
	}
	if err := tbl.do(guest(0), AddBot{ActionSeq: seq, Seat: 2, Level: bot.Easy}); err != nil {
		t.Fatalf("bot by the host: %v", err)
	}
}

func TestPublicHostPassesOn(t *testing.T) {
	leave := func(t *testing.T, tbl *Table, g account.GuestID) {
		t.Helper()
		if err := tbl.do(g, Leave{ActionSeq: tbl.stateSeq}); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("to who sat first, and it does not come back", func(t *testing.T) {
		tbl := syncPublicTable(t, 4, StatusSittingOut, StatusSittingOut, StatusSittingOut)
		makeBot(t, tbl, 1, bot.Easy) // sat before guest 2, but bots never manage bots
		_, _ = tbl.sit(guest(3), "Duda")
		leave(t, tbl, guest(0))
		if tbl.host != guest(2) {
			t.Fatalf("host = %s", tbl.host)
		}
		if _, err := tbl.sit(guest(0), "Ana"); err != nil {
			t.Fatal(err)
		}
		if tbl.host != guest(2) {
			t.Fatal("the host came back to who left")
		}
		if tbl.creator != guest(0) {
			t.Fatal("the creator changed")
		}
	})
	t.Run("not to someone who left and sat again", func(t *testing.T) {
		tbl := syncPublicTable(t, 4, StatusSittingOut, StatusSittingOut, StatusSittingOut)
		tbl.entrySeq = 3
		leave(t, tbl, guest(1))
		_, _ = tbl.sit(guest(1), "Bia")
		leave(t, tbl, guest(0))
		if tbl.host != guest(2) {
			t.Fatalf("host = %s", tbl.host)
		}
	})
	t.Run("to the next person to sit when no one is left", func(t *testing.T) {
		tbl := syncPublicTable(t, 4, StatusSittingOut)
		leave(t, tbl, guest(0))
		_, _ = tbl.sit(guest(5), "Edu")
		if tbl.host != guest(5) {
			t.Fatalf("host = %s", tbl.host)
		}
	})
	t.Run("to who sits before the creator", func(t *testing.T) {
		tbl := syncPublicTable(t, 4)
		_, _ = tbl.sit(guest(5), "Edu")
		_, _ = tbl.sit(guest(0), "Ana")
		if tbl.host != guest(5) {
			t.Fatalf("host = %s", tbl.host)
		}
	})
	t.Run("private tables keep the host", func(t *testing.T) {
		tbl, _ := syncTable(t, 4, StatusSittingOut, StatusSittingOut)
		leave(t, tbl, guest(0))
		_, _ = tbl.sit(guest(5), "Edu")
		if tbl.host != guest(0) {
			t.Fatalf("host = %s", tbl.host)
		}
	})
}

func TestPublicHostKeptOnDisconnectAndRestart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := livePublicTable(t, 4)
		sit(t, tbl, guest(0), "Ana")
		sit(t, tbl, guest(1), "Bia")
		ana := listen(t, tbl, guest(0))
		listen(t, tbl, guest(1))
		ana.close()
		time.Sleep(time.Minute)
		synctest.Wait()
		if h := hostOf(t, tbl); h != guest(0) {
			t.Fatalf("host after a disconnect = %s", h)
		}
		if err := tbl.exec(context.Background(), func() error {
			return tbl.doLeave(tbl.player(guest(0)))
		}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute) // the hand ends
		synctest.Wait()
		tbl.Kill()
		if h := hostOf(t, startStored(t, store, tbl.code)); h != guest(1) {
			t.Fatalf("host after a restart = %s", h)
		}
	})
}

func TestPublicAbsenceLosesTheSeat(t *testing.T) {
	limit := DefaultRules().PublicAbsenceLimit
	tests := []struct {
		name  string
		setup func(tbl *Table, p *Player)
	}{
		{"sitting out", func(_ *Table, p *Player) { p.Status = StatusSittingOut }},
		{"busted", func(tbl *Table, p *Player) {
			tbl.addEntry(p.Guest, CashOut, p.Stack) // keeps the books right
			p.Stack, p.Status = 0, StatusBusted
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tbl, _ := livePublicTable(t, 4)
				sit(t, tbl, guest(1), "Bia")
				bia := listen(t, tbl, guest(1))
				_ = tbl.exec(context.Background(), func() error {
					tt.setup(tbl, tbl.player(guest(1)))
					tbl.changed()
					return nil
				})
				time.Sleep(limit - time.Second)
				synctest.Wait()
				if seatOfGuest(t, tbl, guest(1)) < 0 {
					t.Fatal("lost the seat too early")
				}
				time.Sleep(time.Second)
				synctest.Wait()
				if seatOfGuest(t, tbl, guest(1)) >= 0 {
					t.Fatal("kept the seat")
				}
				if _, ok := bia.last.(SeatLost); !ok || !bia.ended {
					t.Fatalf("last message %T, ended %v", bia.last, bia.ended)
				}
				_ = tbl.exec(context.Background(), func() error {
					if s := tbl.summary(guest(1)); !s.You.LostSeat {
						t.Error("the summary does not say the seat was lost")
					}
					return nil
				})
				// Back with a new stack, on the same scoreboard row.
				sit(t, tbl, guest(1), "Bia")
				_ = tbl.exec(context.Background(), func() error {
					p := tbl.player(guest(1))
					if p.Stack != 5000 || len(tbl.players) != 1 || tbl.summary(guest(1)).You.LostSeat {
						t.Errorf("after sitting again: %+v, %d rows", p, len(tbl.players))
					}
					return nil
				})
			})
		})
	}
}

func TestPublicAbsenceByConnection(t *testing.T) {
	limit := DefaultRules().PublicAbsenceLimit
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := livePublicTable(t, 4)
		sit(t, tbl, guest(0), "Ana")
		listen(t, tbl, guest(0)) // alone, waiting for players: not absent
		time.Sleep(3 * limit)
		synctest.Wait()
		if seatOfGuest(t, tbl, guest(0)) < 0 {
			t.Fatal("someone waiting for players lost the seat")
		}

		// Never connected.
		sit(t, tbl, guest(1), "Bia")
		time.Sleep(limit + time.Minute) // the hand in progress ends too
		synctest.Wait()
		if seatOfGuest(t, tbl, guest(1)) >= 0 {
			t.Fatal("who never connected kept the seat")
		}
	})
	synctest.Test(t, func(t *testing.T) {
		// Coming back starts the count again; changing the kind of absence does not.
		tbl, _ := livePublicTable(t, 4)
		sit(t, tbl, guest(1), "Bia")
		bia := listen(t, tbl, guest(1))
		setStatus := func(s PlayerStatus) {
			_ = tbl.exec(context.Background(), func() error {
				tbl.player(guest(1)).Status = s
				tbl.changed()
				return nil
			})
		}
		setStatus(StatusSittingOut)
		time.Sleep(limit - time.Second)
		setStatus(StatusActive)
		time.Sleep(time.Second)
		setStatus(StatusSittingOut)
		time.Sleep(limit / 2)
		bia.close()
		synctest.Wait()
		setStatus(StatusActive) // still disconnected: the same absence
		time.Sleep(limit/2 - time.Second)
		synctest.Wait()
		if seatOfGuest(t, tbl, guest(1)) < 0 {
			t.Fatal("lost the seat too early")
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		err := tbl.exec(context.Background(), func() error {
			if tbl.player(guest(1)).Seat >= 0 {
				t.Error("mixed absences kept the seat")
			}
			return nil
		})
		if err != nil && !errors.Is(err, ErrClosed) { // it may also have closed for lack of people
			t.Fatal(err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		// A private table never takes the seat.
		tbl, _ := liveTable(t, 4)
		sit(t, tbl, guest(1), "Bia")
		time.Sleep(3 * limit)
		synctest.Wait()
		if seatOfGuest(t, tbl, guest(1)) < 0 {
			t.Fatal("lost the seat at a private table")
		}
	})
}

// The time runs out in the middle of a hand: fold on the turn, seat free at
// the end, and coming back in between does not undo it.
func TestPublicAbsenceDuringHand(t *testing.T) {
	tbl := syncPublicTable(t, 4, actives(3)...)
	tbl.maybeStartHand()
	l, _ := tbl.hand.Legal()
	acting := tbl.seats[l.Seat]
	other := tbl.seats[(l.Seat+1)%3]

	tbl.loseSeat(other)
	if other.Seat < 0 || !other.leaveAfterHand {
		t.Fatalf("not their turn: %+v", other)
	}
	tbl.loseSeat(acting) // folds at once
	if tbl.phase == PhasePlaying {
		if l, ok := tbl.hand.Legal(); !ok || tbl.seats[l.Seat] != other {
			t.Fatal("the turn did not move to the other absent player")
		}
		tbl.autoAct(poker.Action{Type: poker.Fold}) // queued by startTurn
	}
	if tbl.phase != PhaseShowdownPause || acting.Seat >= 0 || other.Seat >= 0 {
		t.Fatalf("phase %s, seats %d %d", tbl.phase, acting.Seat, other.Seat)
	}
	checkChips(t, tbl)
	checkNetZero(t, tbl)
}

func TestPublicIdleClose(t *testing.T) {
	idle := DefaultRules().PublicIdleClose
	closed := func(store *memStore, code string) bool {
		s, _ := store.LoadTable(context.Background(), code)
		return s.Table.Status == TableClosed
	}
	t.Run("no one ever sits", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			tbl, store := livePublicTable(t, 4)
			time.Sleep(idle - time.Second)
			synctest.Wait()
			if closed(store, tbl.code) {
				t.Fatal("closed too early")
			}
			time.Sleep(time.Second)
			synctest.Wait()
			if !closed(store, tbl.code) {
				t.Fatal("still open")
			}
			if s, _ := store.LoadTable(context.Background(), tbl.code); s.Table.CreatorAddress != "" {
				t.Fatal("the address outlived the table")
			}
		})
	})
	t.Run("back in time, then gone, with bots", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			tbl, store := livePublicTable(t, 4)
			sit(t, tbl, guest(0), "Ana")
			listen(t, tbl, guest(0)).close()
			_ = tbl.exec(context.Background(), func() error {
				tbl.seatBot(3, bot.Easy)
				tbl.changed()
				return nil
			})
			time.Sleep(idle - time.Second)
			synctest.Wait()
			ana := listen(t, tbl, guest(0))
			time.Sleep(time.Second)
			synctest.Wait()
			if closed(store, tbl.code) {
				t.Fatal("closed with a person connected")
			}
			ana.close()
			time.Sleep(idle)
			synctest.Wait()
			if !closed(store, tbl.code) {
				t.Fatal("bots kept the table open")
			}
		})
	})
	t.Run("a connection of someone who left does not count", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			tbl, store := livePublicTable(t, 4)
			sit(t, tbl, guest(0), "Ana")
			listen(t, tbl, guest(0))
			_ = tbl.exec(context.Background(), func() error { return tbl.doLeave(tbl.player(guest(0))) })
			time.Sleep(idle)
			synctest.Wait()
			if !closed(store, tbl.code) {
				t.Fatal("still open")
			}
		})
	})
}

func TestPublicBlockedNickname(t *testing.T) {
	tbl := syncPublicTable(t, 4)
	tbl.rules.BlockedTerms = []string{"droga"}
	if _, err := tbl.sit(guest(1), "Dr0ga"); !errors.Is(err, ErrBlockedNickname) {
		t.Fatalf("public: %v", err)
	}
	if len(tbl.players) != 0 {
		t.Fatal("a refused nickname left a player behind")
	}
	if _, err := tbl.sit(guest(1), "Drogaria"); err != nil {
		t.Fatalf("a common word: %v", err)
	}
	private, _ := syncTable(t, 4)
	private.rules.BlockedTerms = []string{"droga"}
	if _, err := private.sit(guest(1), "Droga"); err != nil {
		t.Fatalf("private: %v", err)
	}
}
