package table

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

func seatAcct(i int) account.GuestID { return AccountPlayer(wallet.AccountID(i + 1)) }

// tournamentSnapshot is a tournament of 1.000 that just filled up, with the
// given stacks, or 1.500 each. The dealer of the first hand is seat 0.
func tournamentSnapshot(players int, stacks ...int64) Snapshot {
	s := Snapshot{
		Table: TableRecord{
			ID: 1, Code: "TESTCODE", Name: "Sit & Go 1.000", SmallBlind: 10, BigBlind: 20,
			SeatCount: players, Status: TableOpen, DealerSeat: -1,
		},
		Tournament: &TournamentRecord{
			ID: 9, BuyIn: 1000, Structure: tournament.DefaultConfig().Structure, Status: tournament.Starting, Fresh: true,
		},
	}
	for i := range players {
		stack := int64(1500)
		if len(stacks) > 0 {
			stack = stacks[i]
		}
		nick := fmt.Sprintf("P%d", i)
		s.Players = append(s.Players, PlayerRecord{Guest: seatAcct(i), Nickname: nick, NicknameKey: nick, Seat: i, Stack: stack, Status: StatusActive})
		s.Tournament.Entries = append(s.Tournament.Entries, TournamentEntry{ID: int64(100 + i), Player: seatAcct(i)})
	}
	return s
}

// tourneyTable runs a tournament over a store in memory. Inside a synctest
// bubble it must be created inside the bubble.
func tourneyTable(t *testing.T, s Snapshot, shuffle Shuffler) (*Table, *memStore) {
	t.Helper()
	store := newMemStore()
	kept := cloneSnapshot(s)
	store.tables[s.Table.Code] = &kept
	tbl := newTable(s, DefaultRules(), shuffle, store, discardLog)
	tbl.start(context.Background())
	t.Cleanup(tbl.stop)
	return tbl, store
}

// on runs f on the goroutine of the table.
func on(tbl *Table, f func()) {
	_ = tbl.exec(context.Background(), func() error { f(); return nil })
}

// see is what g sees now.
func see(tbl *Table, g account.GuestID) (v TableView) {
	on(tbl, func() { v = tbl.buildView(g) })
	return v
}

// allIn makes everyone still to act go all-in or call.
func allIn(t *testing.T, tbl *Table) {
	t.Helper()
	on(tbl, func() {
		for tbl.phase == PhasePlaying {
			l, _ := tbl.hand.Legal()
			a := poker.Action{Type: poker.AllIn}
			if !slices.Contains(l.Types, poker.AllIn) {
				a.Type = poker.Call
			}
			if err := tbl.doAction(tbl.seats[l.Seat], PlayerAction{Action: a}); err != nil {
				t.Errorf("all-in of seat %d: %v", l.Seat, err)
				return
			}
		}
	})
}

func cmd(t *testing.T, tbl *Table, g account.GuestID, make func(seq int64) Command) {
	t.Helper()
	if err := do(tbl, g, make(see(tbl, g).StateSeq)); err != nil {
		t.Fatal(err)
	}
}

// stay checks or calls, on the goroutine of the table.
func stay(tbl *Table) {
	l, _ := tbl.hand.Legal()
	a := poker.Action{Type: poker.Check}
	if !slices.Contains(l.Types, poker.Check) {
		a.Type = poker.Call
	}
	tbl.autoAct(a)
}

func leave(t *testing.T, tbl *Table, g account.GuestID) {
	t.Helper()
	cmd(t, tbl, g, func(seq int64) Command { return Leave{ActionSeq: seq} })
}

func sitBack(t *testing.T, tbl *Table, g account.GuestID) {
	t.Helper()
	cmd(t, tbl, g, func(seq int64) Command { return SitBack{ActionSeq: seq} })
}

func wait(d time.Duration) {
	time.Sleep(d)
	synctest.Wait()
}

func TestTournamentStarts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := tourneyTable(t, tournamentSnapshot(4), fixedDeck)
		v := see(tbl, seatAcct(1))
		if v.Table.Phase != PhaseWaiting || v.Tournament.StartsIn != 10*time.Second || v.Tournament.ClockRunning {
			t.Fatalf("before the start: %s %+v", v.Table.Phase, v.Tournament)
		}
		if !slices.Equal(v.Tournament.Prizes, []int64{2600, 1400}) || len(v.Tournament.Standings) != 4 || len(v.Scoreboard) != 0 {
			t.Fatalf("view: %+v", v.Tournament)
		}
		wait(10*time.Second - 1)
		if see(tbl, seatAcct(1)).Table.Phase != PhaseWaiting {
			t.Fatal("started before 10 s")
		}
		wait(1)
		v = see(tbl, seatAcct(1))
		if v.Table.Phase != PhasePlaying || v.Table.SmallBlind != 10 || v.Table.BigBlind != 20 || !v.Tournament.ClockRunning || v.Tournament.StartsIn != 0 {
			t.Fatalf("after 10 s: %+v %+v", v.Table, v.Tournament)
		}
		for _, s := range v.Seats {
			if s.Stack+s.StreetBet != 1500 {
				t.Errorf("seat %d has %d", s.Seat, s.Stack+s.StreetBet)
			}
		}
	})
}

func TestTournamentLevels(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := tournamentSnapshot(2)
		s.Tournament.Elapsed = 5*time.Minute - 5*time.Second
		tbl, _ := tourneyTable(t, s, fixedDeck)
		wait(10 * time.Second)
		if v := see(tbl, seatAcct(0)); v.Table.BigBlind != 20 || v.Tournament.NextIn != 5*time.Second || v.Tournament.Next != (tournament.BlindLevel{Small: 15, Big: 30}) {
			t.Fatalf("first hand: %+v %+v", v.Table, v.Tournament)
		}
		wait(6 * time.Second)
		v := see(tbl, seatAcct(0))
		if v.Table.BigBlind != 20 || v.Tournament.Level != 0 || v.Tournament.NextIn != 0 || v.Tournament.Next.Big != 30 {
			t.Fatalf("the level changed during the hand: %+v %+v", v.Table, v.Tournament)
		}
		on(tbl, func() { tbl.autoAct(poker.Action{Type: poker.Fold}) })
		wait(DefaultRules().FoldPause)
		if v = see(tbl, seatAcct(0)); v.Table.Phase != PhasePlaying || v.Table.SmallBlind != 15 || v.Table.BigBlind != 30 || v.Tournament.Level != 1 {
			t.Fatalf("next hand: %+v %+v", v.Table, v.Tournament)
		}
	})
}

// After the last level of the structure the blinds double, and a blind larger
// than a stack still makes a hand.
func TestTournamentLateLevels(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := tournamentSnapshot(2)
		s.Tournament.Elapsed = 61 * time.Minute
		tbl, _ := tourneyTable(t, s, fixedDeck)
		wait(10 * time.Second)
		if v := see(tbl, seatAcct(0)); v.Table.BigBlind != 400<<5 {
			t.Fatalf("level 13: %+v", v.Table)
		}
	})
}

func TestTournamentAway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := tourneyTable(t, tournamentSnapshot(3), fixedDeck)
		wait(10 * time.Second)
		// Dealer 0, blinds 1 and 2: seat 0 acts first. A turn that runs out twice.
		for range 2 {
			for see(tbl, seatAcct(0)).Table.Phase == PhasePlaying {
				v := see(tbl, seatAcct(0))
				if v.Clock.Seat == 0 {
					wait(53 * time.Second)
				} else {
					on(tbl, func() { stay(tbl) })
				}
			}
			for see(tbl, seatAcct(0)).Table.Phase != PhasePlaying {
				wait(time.Second)
			}
		}
		v := see(tbl, seatAcct(0))
		if v.You.Status != StatusSittingOut || v.Table.Phase != PhasePlaying || !v.Seats[0].InHand {
			t.Fatalf("after 2 hands: %s, in hand %v", v.You.Status, v.Seats[0].InHand)
		}
		// The table acts for them in 1 s, after the grace of new cards.
		for see(tbl, seatAcct(0)).Clock.Seat != 0 {
			on(tbl, func() { stay(tbl) })
		}
		before := see(tbl, seatAcct(0))
		if d := before.Clock.TurnRemaining; d != time.Second {
			t.Fatalf("away turn of %s", d)
		}
		wait(before.Clock.GraceRemaining + time.Second)
		if v = see(tbl, seatAcct(0)); v.Clock != nil && v.Clock.Seat == 0 && len(v.Hand.History) == len(before.Hand.History) {
			t.Fatal("still waiting for who is away")
		}
		sitBack(t, tbl, seatAcct(0))
		if v = see(tbl, seatAcct(0)); v.You.Status != StatusActive {
			t.Fatalf("back: %s", v.You.Status)
		}
	})
}

// Losing the connection alone does not make anyone away.
func TestTournamentDisconnected(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := tourneyTable(t, tournamentSnapshot(3), fixedDeck)
		_, gone, err := tbl.Connect(context.Background(), seatAcct(0))
		if err != nil {
			t.Fatal(err)
		}
		wait(10 * time.Second)
		gone()
		synctest.Wait()
		if v := see(tbl, seatAcct(0)); v.You.Status != StatusActive || v.Clock.Seat != 0 || v.Clock.TurnRemaining != 20*time.Second {
			t.Fatalf("disconnected: %s, %+v", v.You.Status, v.Clock)
		}
	})
}

func TestTournamentLeaveAndPause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := tourneyTable(t, tournamentSnapshot(2), fixedDeck)
		wait(10 * time.Second)
		if v := see(tbl, seatAcct(0)); v.Clock.Seat != 0 {
			t.Fatalf("clock: %+v", v.Clock)
		}
		leave(t, tbl, seatAcct(0)) // on their turn: folds at once, and keeps the seat
		v := see(tbl, seatAcct(0))
		if v.Table.Phase != PhaseShowdownPause || v.You.Status != StatusSittingOut || v.You.Seat != 0 || v.Seats[0].Stack != 1490 {
			t.Fatalf("after leaving: %+v %+v", v.Table, v.Seats[0])
		}
		leave(t, tbl, seatAcct(0)) // again: nothing
		leave(t, tbl, seatAcct(1))
		wait(3 * time.Second)
		v = see(tbl, seatAcct(1))
		if !v.Tournament.Paused || v.Tournament.ClockRunning || v.Table.Phase != PhaseWaiting || store.lastSave().Tournament.Status != tournament.Paused {
			t.Fatalf("everyone away: %+v %+v", v.Table, v.Tournament)
		}
		left := v.Tournament.NextIn
		wait(24 * time.Hour)
		if v = see(tbl, seatAcct(1)); v.Table.Phase != PhaseWaiting || v.Tournament.NextIn != left {
			t.Fatalf("a day later: %+v %+v", v.Table, v.Tournament)
		}
		sitBack(t, tbl, seatAcct(1))
		if v = see(tbl, seatAcct(1)); v.Tournament.Paused || !v.Tournament.ClockRunning || v.Table.Phase != PhasePlaying || v.Table.BigBlind != 20 {
			t.Fatalf("one is back: %+v %+v", v.Table, v.Tournament)
		}
	})
}

// Who is away can still win.
func TestTournamentAwayWins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := tournamentSnapshot(2, 2990, 10)
		s.Table.DealerSeat = 0 // the next one is seat 1, all-in in the small blind
		tbl, store := tourneyTable(t, s, deckFrom(t, "As", "2c", "Ah", "7d", "Kd", "Qs", "9h", "4s", "3h"))
		wait(9 * time.Second)
		leave(t, tbl, seatAcct(0))
		wait(time.Minute)
		if e := store.lastSave().Tournament.Entries[0]; e.Position != 1 || e.Prize != 2000 {
			t.Fatalf("away winner: %+v", e)
		}
	})
}

func TestTournamentEliminationsAndEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Aces for seat 0. Seats 1 and 2 tie with 1.000, and seat 3 began with more.
		// Order of the deal with dealer 0: 1, 2, 3, 0.
		deck := deckFrom(t, "2c", "2d", "3c", "As", "7c", "7d", "8h", "Ah", "Kd", "Qs", "9h", "4s", "Jh")
		tbl, store := tourneyTable(t, tournamentSnapshot(4, 2500, 1000, 1000, 1500), deck)
		var mu sync.Mutex
		var ended []wallet.AccountID
		on(tbl, func() {
			tbl.onEnded = func(ids []wallet.AccountID) {
				mu.Lock()
				defer mu.Unlock()
				ended = append(ended, ids...)
			}
		})
		ch := connect(t, tbl, seatAcct(1))
		wait(10 * time.Second)
		allIn(t, tbl)
		synctest.Wait()

		r := store.lastSave().Tournament
		want := []struct {
			position int
			prize    int64
		}{{1, 2600}, {3, 0}, {3, 0}, {2, 1400}}
		for i, w := range want {
			if e := r.Entries[i]; e.Position != w.position || e.Prize != w.prize || !e.Unpaid || e.EndedAt.IsZero() {
				t.Errorf("entry %d = %+v, want %+v", i, e, w)
			}
		}
		if r.Status != tournament.Finished || r.WinningHand == nil || r.FinishedAt.IsZero() {
			t.Errorf("record = %+v", r)
		}
		mu.Lock()
		if len(ended) != 4 {
			t.Errorf("told about %v", ended)
		}
		mu.Unlock()
		v := see(tbl, seatAcct(1))
		if v.Table.Phase != PhaseShowdownPause || v.You.Status != StatusBusted || v.You.Seat != 1 || v.Hand.Result == nil {
			t.Fatalf("the end is not shown: %+v", v.You)
		}
		st := v.Tournament.Standings
		if st[0].Nickname != "P0" || st[1].Nickname != "P3" || st[2].Position != 3 || !st[2].You {
			t.Errorf("standings = %+v", st)
		}
		wait(time.Minute)
		for {
			m, ok := <-ch
			if !ok {
				t.Fatal("closed with no last message")
			}
			if _, isClosed := m.(Closed); isClosed {
				break
			}
		}
		if got := store.lastSave(); got.Table.Status != TableClosed || got.Tournament.Entries[0].Unpaid {
			t.Errorf("closed as %+v, %+v", got.Table, got.Tournament.Entries[0])
		}
	})
}

// Who is out watches with no private cards and cannot act.
func TestTournamentSpectator(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deck := deckFrom(t, "2c", "3c", "As", "7d", "8h", "Ah")
		tbl, _ := tourneyTable(t, tournamentSnapshot(3, 2000, 100, 2400), deck)
		wait(10 * time.Second)
		on(tbl, func() {
			tbl.autoAct(poker.Action{Type: poker.AllIn})
			tbl.autoAct(poker.Action{Type: poker.AllIn})
			tbl.autoAct(poker.Action{Type: poker.Fold})
		})
		wait(time.Minute)
		ch := connect(t, tbl, seatAcct(1))
		for range 4 {
			v := see(tbl, seatAcct(1))
			if v.Table.Phase != PhasePlaying || v.You.Status != StatusBusted {
				t.Fatalf("not watching a hand: %s %s", v.Table.Phase, v.You.Status)
			}
			if v.You.Legal != nil || v.You.HoleCards != nil || v.You.BestHand != nil || v.Seats[1].InHand {
				t.Fatalf("who is out plays: %+v", v.You)
			}
			on(tbl, func() {
				for seat, cs := range holeCards(tbl.hand) {
					for _, c := range cs {
						if slices.Contains(viewCards(v), c) {
							t.Errorf("the view has a card of seat %d", seat)
						}
					}
				}
				tbl.autoAct(poker.Action{Type: poker.Call})
			})
		}
		if len(ch) == 0 {
			t.Error("no messages to who watches")
		}
		seq := see(tbl, seatAcct(1)).StateSeq
		if err := do(tbl, seatAcct(1), PlayerAction{ActionSeq: seq, Action: poker.Action{Type: poker.Fold}}); err == nil {
			t.Error("who is out acted")
		}
		if err := do(tbl, seatAcct(1), SitBack{ActionSeq: seq}); !errors.Is(err, ErrNotAllowedNow) {
			t.Errorf("sit back: %v", err)
		}
		if err := tbl.React(context.Background(), seatAcct(1), "clap"); !errors.Is(err, ErrNotAllowedNow) {
			t.Errorf("react: %v", err)
		}
	})
}

func TestTournamentRefusals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := tourneyTable(t, tournamentSnapshot(3), fixedDeck)
		seq := see(tbl, seatAcct(0)).StateSeq
		for _, c := range []Command{
			AddBot{seq, 0, "easy"},
			SetBotLevel{seq, 0, "easy"},
			RemoveBot{seq, 0},
			KeepBot{seq, 0},
			RemovePlayer{seq, 1},
			CloseTable{seq},
			Rebuy{ActionSeq: seq, Amount: 1500},
		} {
			for _, g := range []account.GuestID{seatAcct(0), ""} {
				if err := do(tbl, g, c); !errors.Is(err, ErrNotAllowedNow) {
					t.Errorf("%T by %q: %v", c, g, err)
				}
			}
		}
		if _, err := tbl.Sit(context.Background(), "someone", "Zé"); !errors.Is(err, ErrTournamentTable) {
			t.Errorf("sit: %v", err)
		}
		if _, err := tbl.SitWithWallet(context.Background(), 77, "Zé", 1500); err == nil {
			t.Error("sat with the wallet")
		}
		if _, _, err := tbl.Connect(context.Background(), seatAcct(50)); !errors.Is(err, ErrNotSeated) {
			t.Errorf("a stranger connected: %v", err)
		}
	})
}

// A crash voids the hand, stops the clock and waits 30 s.
func TestTournamentResumes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := tourneyTable(t, tournamentSnapshot(2), fixedDeck)
		wait(10 * time.Second)
		on(tbl, func() { tbl.autoAct(poker.Action{Type: poker.Fold}) })
		wait(3 * time.Second)
		saved := store.lastSave()
		on(tbl, func() { tbl.autoAct(poker.Action{Type: poker.AllIn}) }) // in the second hand
		tbl.Kill()
		wait(time.Hour)

		reg := NewRegistry(store, DefaultRules(), fixedDeck, discardLog)
		if err := reg.Load(context.Background()); err != nil {
			t.Fatal(err)
		}
		defer reg.Shutdown(context.Background())
		again, err := reg.Get(context.Background(), "TESTCODE")
		if err != nil {
			t.Fatal(err)
		}
		v := see(again, seatAcct(0))
		if v.Table.Phase != PhaseWaiting || v.Tournament.StartsIn != 30*time.Second || v.Tournament.NextIn != 5*time.Minute-saved.Tournament.Elapsed {
			t.Fatalf("after the crash: %+v %+v", v.Table, v.Tournament)
		}
		if v.Seats[0].Stack != 1490 || v.Seats[1].Stack != 1510 {
			t.Fatalf("stacks %d and %d", v.Seats[0].Stack, v.Seats[1].Stack)
		}
		wait(30 * time.Second)
		if v = see(again, seatAcct(0)); v.Table.Phase != PhasePlaying || v.Table.BigBlind != 20 {
			t.Fatalf("not resumed: %+v", v.Table)
		}
	})
}

// With the store down, the prize waits and no hand starts.
func TestTournamentUnsaved(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deck := deckFrom(t, "2c", "3c", "As", "7d", "8h", "Ah")
		tbl, store := tourneyTable(t, tournamentSnapshot(3, 2000, 100, 2400), deck)
		wait(10 * time.Second)
		store.setFail(true)
		on(tbl, func() {
			tbl.autoAct(poker.Action{Type: poker.AllIn})
			tbl.autoAct(poker.Action{Type: poker.AllIn})
			tbl.autoAct(poker.Action{Type: poker.Fold})
		})
		wait(time.Minute)
		if v := see(tbl, seatAcct(0)); v.Table.Phase != PhaseWaiting || !v.Table.Saving {
			t.Fatalf("went on without saving: %+v", v.Table)
		}
		store.setFail(false)
		wait(2 * time.Second)
		if v := see(tbl, seatAcct(0)); v.Table.Phase != PhasePlaying {
			t.Fatalf("did not go on: %+v", v.Table)
		}
		if e := store.lastSave().Tournament.Entries[1]; e.Position != 3 {
			t.Fatalf("lost the elimination: %+v", e)
		}
	})
}

// Whole tournaments with random actions keep the chips at every save and pay
// exactly the buy-ins.
func TestTournamentConservation(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 2026))
	for n := range 60 {
		players := 2 + n%5
		s := tournamentSnapshot(players)
		store := newMemStore()
		kept := cloneSnapshot(s)
		store.tables[s.Table.Code] = &kept
		tbl := newTable(s, DefaultRules(), func() card.Deck { return shuffleWith(rng) }, store, discardLog)
		close(tbl.done)
		tbl.phase = PhaseWaiting
		for step := 0; tbl.status == TableOpen; step++ {
			if step > 100000 {
				t.Fatal("the tournament does not end")
			}
			switch tbl.phase {
			case PhasePlaying:
				l, _ := tbl.hand.Legal()
				a := poker.Action{Type: l.Types[rng.IntN(len(l.Types))]}
				if a.Type == poker.Bet || a.Type == poker.Raise {
					a.Amount = l.MinTo + rng.Int64N(l.MaxTo-l.MinTo+1)
				}
				tbl.autoAct(a)
			case PhaseShowdownPause:
				tbl.endPause(tbl.handSeq)
				tbl.tour.elapsed += 20 * time.Second
			case PhaseWaiting:
				tbl.maybeStartHand()
			}
		}
		tbl.stopTimers()
		var prizes int64
		for _, sv := range store.saves {
			var sum int64
			for _, p := range sv.Players {
				sum += p.Stack
			}
			if sum != int64(players)*1500 {
				t.Fatalf("%d players: %d chips in a save", players, sum)
			}
		}
		for _, e := range store.lastSave().Tournament.Entries {
			if e.Position == 0 {
				t.Fatalf("no place for %+v", e)
			}
			prizes += e.Prize
		}
		if prizes != int64(players)*1000 {
			t.Fatalf("%d players: paid %d", players, prizes)
		}
	}
}

// In a league nothing is at stake, so everyone being away does not hold the
// season: the blinds end the match (spec 009, RF-016).
func TestLeagueMatchEndsWithEveryoneAway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := tournamentSnapshot(4)
		s.Tournament.BuyIn = 0
		s.Tournament.Structure.Prizes = map[int][]int64{4: {100}}
		tbl, store := tourneyTable(t, s, CryptoShuffle)
		for i := range 4 {
			leave(t, tbl, seatAcct(i))
		}
		if v := see(tbl, seatAcct(0)); !v.Tournament.League || v.Tournament.Paused {
			t.Fatalf("tournament = %+v", v.Tournament)
		}
		start := time.Now()
		for {
			time.Sleep(time.Minute)
			select {
			case <-tbl.done:
			default:
				if time.Since(start) > 3*time.Hour {
					t.Fatal("still going after 3 hours")
				}
				continue
			}
			break
		}
		got, err := store.LoadTable(t.Context(), "TESTCODE")
		if err != nil {
			t.Fatal(err)
		}
		if got.Tournament.Status != tournament.Finished {
			t.Fatalf("status = %s", got.Tournament.Status)
		}
		winners := 0
		for _, e := range got.Tournament.Entries {
			if e.Position == 1 {
				winners++
			}
			if e.Position == 0 || e.Prize != 0 {
				t.Errorf("entry = %+v", e)
			}
		}
		if winners != 1 {
			t.Errorf("%d winners", winners)
		}
	})
}
