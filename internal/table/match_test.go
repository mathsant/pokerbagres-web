package table

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// noRebuyTable runs a table without rebuy, 10/20, hosted by guest 0. Inside a
// synctest bubble it must be created inside the bubble.
func noRebuyTable(t *testing.T, seats int, public bool, shuffle Shuffler) (*Table, *memStore) {
	t.Helper()
	store := newMemStore()
	nt := NewTable{
		Code: "NOREBUYX", Name: "Mesa", SmallBlind: 10, BigBlind: 20, SeatCount: seats,
		Host: guest(0), Creator: guest(0), Public: public, NoRebuy: true,
	}
	if _, err := store.CreateTable(context.Background(), nt); err != nil {
		t.Fatal(err)
	}
	s, _ := store.LoadTable(context.Background(), nt.Code)
	s.Night = nt.night()
	rules := publicRules()
	rules.RecapMinHands = 1
	tbl := newTable(s, rules, shuffle, store, discardLog)
	tbl.start(context.Background())
	t.Cleanup(tbl.stop)
	return tbl, store
}

func startMatch(t *testing.T, tbl *Table, g account.GuestID) {
	t.Helper()
	cmd(t, tbl, g, func(seq int64) Command { return StartMatch{seq} })
}

// startedMatch seats n guests, P0 to Pn-1, with the given stacks or 2.000
// each, and starts. Dealer of the first hand: seat 0.
func startedMatch(t *testing.T, shuffle Shuffler, n int, stacks ...int64) (*Table, *memStore) {
	t.Helper()
	tbl, store := noRebuyTable(t, max(n, 2), false, shuffle)
	for i := range n {
		sit(t, tbl, guest(i), fmt.Sprintf("P%d", i))
	}
	if len(stacks) > 0 {
		on(tbl, func() {
			for i, s := range stacks {
				tbl.seats[i].Stack = s
			}
		})
	}
	startMatch(t, tbl, guest(0))
	return tbl, store
}

func positions(tbl *Table) (out []int) {
	on(tbl, func() {
		for _, e := range tbl.match.players {
			out = append(out, e.Position)
		}
	})
	return out
}

func TestMatchWaitsForTheHost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := noRebuyTable(t, 2, false, fixedDeck)
		if err := tbl.StartMatch(t.Context(), guest(0)); !errors.Is(err, ErrNotEnoughPlayers) {
			t.Fatalf("empty: %v", err)
		}
		sit(t, tbl, guest(1), "Ana")
		sit(t, tbl, guest(2), "Bia")
		wait(10 * time.Minute)
		v := see(tbl, guest(1))
		if v.Table.Phase != PhaseWaiting || v.Match.Status != MatchWaiting || v.Match.CanStart || !v.Table.NoRebuy {
			t.Fatalf("a full private table: %+v %+v", v.Table, v.Match)
		}
		if err := do(tbl, guest(1), StartMatch{v.StateSeq}); !errors.Is(err, ErrNotHost) {
			t.Fatalf("started by a guest: %v", err)
		}
		// The host does not sit.
		if err := tbl.StartMatch(t.Context(), guest(0)); err != nil {
			t.Fatal(err)
		}
		v = see(tbl, guest(1))
		if v.Table.Phase != PhasePlaying || v.Match.Status != MatchRunning || v.Match.PlayersLeft != 2 || v.Match.NextIn != 5*time.Minute || v.Match.Next.Big != 30 {
			t.Fatalf("started: %+v %+v", v.Table, v.Match)
		}
		if err := tbl.StartMatch(t.Context(), guest(0)); !errors.Is(err, ErrMatchStarted) {
			t.Fatalf("twice: %v", err)
		}
	})
}

// Bots alone do not make a match, and start with the stack of everyone.
func TestMatchNeedsAPerson(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := noRebuyTable(t, 3, false, fixedDeck)
		on(tbl, func() {
			tbl.rules.BotStackBB = 50
			tbl.seatBot(0, bot.Easy)
			tbl.seatBot(1, bot.Easy)
			if tbl.seats[0].Stack != 2000 {
				t.Errorf("bot with %d", tbl.seats[0].Stack)
			}
		})
		if err := tbl.StartMatch(t.Context(), guest(0)); !errors.Is(err, ErrNotEnoughPlayers) {
			t.Fatalf("only bots: %v", err)
		}
	})
}

func TestMatchLeavingBeforeTheStart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := noRebuyTable(t, 3, false, fixedDeck)
		for i := range 3 {
			sit(t, tbl, guest(i), fmt.Sprintf("P%d", i))
		}
		leave(t, tbl, guest(1))
		sit(t, tbl, guest(1), "P1")
		leave(t, tbl, guest(2))
		startMatch(t, tbl, guest(0))
		rows := see(tbl, guest(0)).Scoreboard
		if len(rows) != 2 || rows[1].BuyIns != 1 || rows[0].Net != 0 {
			t.Fatalf("scoreboard: %+v", rows)
		}
		if _, err := tbl.Sit(t.Context(), guest(2), "P2"); !errors.Is(err, ErrMatchStarted) {
			t.Fatalf("sat after the start: %v", err)
		}
		if _, _, err := tbl.Connect(t.Context(), guest(2)); !errors.Is(err, ErrNotSeated) {
			t.Fatalf("watched without playing: %v", err)
		}
	})
}

func TestMatchPublicStartsByItself(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := noRebuyTable(t, 2, true, fixedDeck)
		sit(t, tbl, guest(1), "Ana")
		sit(t, tbl, guest(2), "Bia")
		connect(t, tbl, guest(1))
		if v := see(tbl, guest(1)); v.Match.Status != MatchStarting || v.Match.StartsIn != 10*time.Second {
			t.Fatalf("full: %+v", v.Match)
		}
		wait(9 * time.Second)
		leave(t, tbl, guest(2))
		wait(time.Minute)
		if v := see(tbl, guest(1)); v.Match.Status != MatchWaiting || v.Table.Phase != PhaseWaiting {
			t.Fatalf("after a seat was freed: %+v", v.Match)
		}
		sit(t, tbl, guest(2), "Bia")
		if l := tbl.index.list(); len(l) != 1 || !l[0].NoRebuy || l[0].MatchStarted {
			t.Fatalf("listing: %+v", l)
		}
		wait(10 * time.Second)
		if v := see(tbl, guest(1)); v.Match.Status != MatchRunning || v.Table.Phase != PhasePlaying {
			t.Fatalf("after 10 s: %+v", v.Match)
		}
		if l := tbl.index.list(); len(l) != 1 || !l[0].MatchStarted || l[0].CanSit {
			t.Fatalf("listing: %+v", l)
		}
	})
}

func TestMatchLevels(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := startedMatch(t, fixedDeck, 2)
		on(tbl, func() { tbl.match.elapsed = 5*time.Minute - 5*time.Second })
		wait(6 * time.Second)
		v := see(tbl, guest(0))
		if v.Table.BigBlind != 20 || v.Match.Level != 0 || v.Match.NextIn != 0 || v.Match.Next.Big != 30 {
			t.Fatalf("changed during the hand: %+v %+v", v.Table, v.Match)
		}
		on(tbl, func() { tbl.autoAct(poker.Action{Type: poker.Fold}) })
		wait(3 * time.Second)
		if v = see(tbl, guest(0)); v.Table.BigBlind != 30 || v.Match.Level != 1 {
			t.Fatalf("next hand: %+v %+v", v.Table, v.Match)
		}
		if got := store.lastSave().Table; got.BigBlind != 20 {
			t.Fatalf("the blinds of the table changed: %+v", got)
		}
	})
}

// Aces for seat 0; seats 1 and 2 tie, and seat 3 began the hand with more.
func TestMatchEliminationsAndChampion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deck := deckFrom(t, "2c", "2d", "3c", "As", "7c", "7d", "8h", "Ah", "Kd", "Qs", "9h", "4s", "Jh")
		tbl, store := noRebuyTable(t, 4, false, deck)
		for i := range 4 {
			sit(t, tbl, guest(i), fmt.Sprintf("P%d", i))
		}
		on(tbl, func() {
			for i, s := range []int64{2500, 1000, 1000, 1500} {
				tbl.addEntry(guest(i), CashOut, 2000)
				tbl.addEntry(guest(i), BuyIn, s)
				tbl.seats[i].Stack = s
			}
			tbl.seats[1].Bot = &BotInfo{Level: bot.Easy}
		})
		ch := connect(t, tbl, guest(2))
		startMatch(t, tbl, guest(0))
		on(tbl, func() { tbl.clock.stop() })
		allIn(t, tbl)
		if got := positions(tbl); !slices.Equal(got, []int{1, 3, 3, 2}) {
			t.Fatalf("positions = %v", got)
		}
		if v := see(tbl, guest(2)); v.You.Seat != 2 || v.Match.YourPosition != 3 || v.Match.Status != MatchFinished || v.Hand.Result == nil {
			t.Fatalf("the hand is not shown: %+v %+v", v.You, v.Match)
		}
		if err := do(tbl, guest(2), Rebuy{ActionSeq: see(tbl, guest(2)).StateSeq}); !errors.Is(err, ErrNotAllowedNow) {
			t.Fatalf("rebuy: %v", err)
		}
		wait(time.Minute)
		for m := range ch {
			c, ok := m.(Closed)
			if !ok {
				continue
			}
			var net int64
			var order []string
			for _, r := range c.Scoreboard {
				net += r.Net
				order = append(order, fmt.Sprintf("%s:%d", r.Nickname, r.Position))
			}
			if want := []string{"P0:1", "P3:2", "P1:3", "P2:3"}; net != 0 || !slices.Equal(order, want) || c.Recap == nil {
				t.Fatalf("closed: net %d, %v, recap %v", net, order, c.Recap)
			}
		}
		if s := store.lastSave(); s.Table.Status != TableClosed || !s.Match.Finished {
			t.Fatalf("saved: %+v", s.Table)
		}
	})
}

// Who is out keeps no seat, watches with no private card, and cannot act.
func TestMatchSpectator(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deck := deckFrom(t, "2c", "3c", "As", "7d", "8h", "Ah")
		tbl, _ := startedMatch(t, deck, 3, 2000, 100, 2400)
		connect(t, tbl, guest(1))
		on(tbl, func() {
			tbl.autoAct(poker.Action{Type: poker.AllIn})
			tbl.autoAct(poker.Action{Type: poker.AllIn})
			tbl.autoAct(poker.Action{Type: poker.Fold})
		})
		if err := tbl.React(t.Context(), guest(1), "clap"); !errors.Is(err, ErrNotAllowedNow) {
			t.Errorf("react: %v", err)
		}
		wait(16 * time.Second)
		ch := connect(t, tbl, guest(1)) // reopened the link
		for range 4 {
			v := see(tbl, guest(1))
			if v.Table.Phase != PhasePlaying || v.You.Seat != -1 || v.Seats[1] != nil || v.Match.YourPosition != 3 || v.Match.PlayersLeft != 2 {
				t.Fatalf("not watching: %+v %+v", v.You, v.Match)
			}
			if v.You.Legal != nil || v.You.HoleCards != nil || v.You.BestHand != nil {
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
				stay(tbl)
			})
		}
		if len(ch) == 0 {
			t.Error("no messages to who watches")
		}
		seq := see(tbl, guest(1)).StateSeq
		for _, c := range []Command{PlayerAction{ActionSeq: seq}, Rebuy{ActionSeq: seq}, SitBack{seq}, Leave{seq}} {
			if err := do(tbl, guest(1), c); err == nil {
				t.Errorf("%T accepted", c)
			}
		}
		if _, err := tbl.Sit(t.Context(), guest(1), "P1"); !errors.Is(err, ErrMatchStarted) {
			t.Errorf("sat again: %v", err)
		}
	})
}

// A host who is out still removes players and closes the table.
func TestMatchHostOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := startedMatch(t, fixedDeck, 4)
		leave(t, tbl, guest(0))
		on(tbl, func() {
			for tbl.phase == PhasePlaying {
				tbl.autoAct(poker.Action{Type: poker.Fold})
			}
		})
		if got := positions(tbl); !slices.Equal(got, []int{4, 0, 0, 0}) {
			t.Fatalf("positions = %v", got)
		}
		cmd(t, tbl, guest(0), func(seq int64) Command { return RemovePlayer{seq, 2} })
		if got := positions(tbl); !slices.Equal(got, []int{4, 0, 3, 0}) {
			t.Fatalf("after removing: %v", got)
		}
		if _, _, err := tbl.Connect(t.Context(), guest(2)); !errors.Is(err, ErrRemoved) {
			t.Fatalf("a removed player watches: %v", err)
		}
		cmd(t, tbl, guest(0), func(seq int64) Command { return CloseTable{seq} })
		s := store.lastSave()
		if s.Table.Status != TableClosed || s.Match.Finished {
			t.Fatalf("closed: %+v", s.Match)
		}
		closed := storedSummary(s, Visitor{Guest: guest(0)}, DefaultRules())
		if closed.You.Position != 4 || slices.ContainsFunc(closed.Scoreboard, func(r ScoreRow) bool { return r.Position == 1 }) {
			t.Fatalf("closed early with a champion: %+v", closed)
		}
	})
}

// In one hand: who leaves with chips is above who ran out of them.
func TestMatchLeaveAndBustTogether(t *testing.T) {
	tbl, _ := syncTable(t, 5, actives(5)...)
	tbl.noRebuy = true
	tbl.beginMatch()
	for i, s := range []int64{9000, 700, 900, 0, 0} {
		tbl.seats[i].Stack = s
	}
	tbl.startStacks = []int64{1, 1, 1, 300, 400}
	tbl.seats[1].leaveAfterHand = true
	tbl.seats[2].leaveAfterHand, tbl.seats[2].removeAfterHand = true, true
	tbl.seats[4].leaveAfterHand = true // asked to leave, and lost everything
	tbl.settleMatch()
	want := []MatchEntry{{Position: 1}, {Position: 3, Reason: OutLeft}, {Position: 2, Reason: OutRemoved}, {Position: 5, Reason: OutBusted}, {Position: 4, Reason: OutBusted}}
	for i, w := range want {
		if e := tbl.match.players[i]; e.Position != w.Position || e.Reason != w.Reason {
			t.Errorf("seat %d: %+v, want %+v", i, e, w)
		}
	}
}

func TestMatchEndsWithOnlyBots(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := noRebuyTable(t, 4, false, fixedDeck)
		on(tbl, func() {
			for i := range 3 {
				tbl.seatBot(i, bot.Easy)
			}
		})
		sit(t, tbl, guest(1), "Ana")
		startMatch(t, tbl, guest(0))
		on(tbl, func() {
			tbl.clock.stop()
			tbl.hand = nil // between hands
			tbl.phase = PhaseWaiting
			tbl.seats[0].Stack, tbl.seats[1].Stack, tbl.seats[2].Stack = 1000, 2500, 2500
		})
		leave(t, tbl, guest(1))
		s := store.lastSave()
		if s.Table.Status != TableClosed || !s.Match.Finished {
			t.Fatalf("still open: %+v", s.Table)
		}
		var got []int
		for _, e := range s.Match.Players {
			got = append(got, e.Position)
		}
		if !slices.Equal(got, []int{3, 1, 1, 4}) {
			t.Fatalf("positions = %v", got)
		}
	})
}

func TestMatchAwayAndPause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := noRebuyTable(t, 3, true, fixedDeck)
		on(tbl, func() {
			tbl.decide = func(poker.PlayerView, bot.Level, *rand.Rand) poker.Action { return poker.Action{Type: poker.Fold} }
		})
		sit(t, tbl, guest(1), "Ana")
		sit(t, tbl, guest(2), "Bia")
		on(tbl, func() { tbl.seatBot(2, bot.Easy) })
		startMatch(t, tbl, guest(1))
		connect(t, tbl, guest(1))
		for range 100 { // nobody acts
			wait(10 * time.Second)
			if see(tbl, guest(1)).Match.Status == MatchPaused {
				break
			}
		}
		v := see(tbl, guest(1))
		if v.Match.Status != MatchPaused || v.Match.ClockRunning || v.Table.Phase != PhaseWaiting || v.You.Status != StatusSittingOut || v.Seats[2] == nil && v.Match.PlayersLeft == 3 {
			t.Fatalf("not paused: %+v %+v", v.Match, v.You)
		}
		left := v.Match.NextIn
		wait(4 * time.Minute)
		sitBack(t, tbl, guest(1))
		if v = see(tbl, guest(1)); v.Match.Status != MatchRunning || v.Table.Phase != PhasePlaying || v.Match.NextIn != left {
			t.Fatalf("not resumed: %+v, want %s", v.Match, left)
		}
		// Who is away gets cards, and the table plays for them in 1 s.
		if !v.Seats[1].InHand {
			t.Fatal("who is away got no cards")
		}
		for range 100 {
			wait(10 * time.Second)
			if see(tbl, guest(1)).Match.Status == MatchPaused {
				break
			}
		}
		wait(6 * time.Minute) // everyone away, and someone connected
		if s := store.lastSave(); s.Table.Status != TableClosed || s.Match.Finished {
			t.Fatalf("a paused match stays open: %+v", s.Table)
		}
	})
}

// A crash voids the hand and keeps the rest of the match.
func TestMatchResumes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deck := deckFrom(t, "2c", "3c", "As", "7d", "8h", "Ah")
		tbl, store := startedMatch(t, deck, 3, 2000, 100, 2400)
		on(tbl, func() {
			tbl.match.elapsed = 6 * time.Minute
			tbl.autoAct(poker.Action{Type: poker.AllIn})
			tbl.autoAct(poker.Action{Type: poker.AllIn})
			tbl.autoAct(poker.Action{Type: poker.Fold})
			tbl.seats[2].Status = StatusSittingOut
			tbl.save() // seat 1 is out, and still has the seat
		})
		saved := store.lastSave()
		tbl.Kill()
		wait(time.Hour)
		rules := DefaultRules()
		rules.MatchLevelTime = time.Minute // a match keeps the values it started with
		reg := NewRegistry(store, rules, fixedDeck, discardLog)
		if err := reg.Load(t.Context()); err != nil {
			t.Fatal(err)
		}
		defer reg.Shutdown(context.Background())
		again, err := reg.Get(t.Context(), "NOREBUYX")
		if err != nil {
			t.Fatal(err)
		}
		v := see(again, guest(0))
		if v.Table.Phase != PhasePlaying || v.Table.BigBlind != 30 || v.Match.Level != 1 || v.Match.NextIn != 10*time.Minute-saved.Match.Elapsed {
			t.Fatalf("after the crash: %+v %+v", v.Table, v.Match)
		}
		if v.Seats[1] != nil || v.Seats[2].Status != StatusSittingOut || v.Match.PlayersLeft != 2 {
			t.Fatalf("players: %+v", v.Match)
		}
		if got := positions(again); !slices.Equal(got, []int{0, 3, 0}) {
			t.Fatalf("positions = %v", got)
		}
	})
}

// A match that ended just before a crash closes when the server is back.
func TestMatchFinishedBeforeCrash(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := startedMatch(t, fixedDeck, 2)
		leave(t, tbl, guest(0))
		on(tbl, func() {
			if tbl.phase == PhasePlaying {
				tbl.autoAct(poker.Action{Type: poker.Fold})
			}
		})
		tbl.Kill()
		if s := store.lastSave(); s.Table.Status != TableOpen || !s.Match.Finished {
			t.Fatalf("saved: %+v", s.Match)
		}
		reg := NewRegistry(store, DefaultRules(), fixedDeck, discardLog)
		if err := reg.Load(t.Context()); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		s, err := reg.Summary(t.Context(), "NOREBUYX", guest(0))
		if err != nil || !s.Closed || s.Scoreboard[0].Position != 1 {
			t.Fatalf("summary: %+v, %v", s, err)
		}
	})
}

// Tables with the option off have no match at all.
func TestNoMatchWithoutTheOption(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 2)
		sit(t, tbl, guest(0), "Ana")
		sit(t, tbl, guest(1), "Bia")
		v := see(tbl, guest(0))
		if v.Match != nil || v.Table.NoRebuy || v.Table.Phase != PhasePlaying {
			t.Fatalf("view: %+v %+v", v.Table, v.Match)
		}
		if err := do(tbl, guest(0), StartMatch{v.StateSeq}); !errors.Is(err, ErrNotAllowedNow) {
			t.Fatalf("started: %v", err)
		}
	})
}

// playMatch drives one step of a match with no goroutine.
func playMatch(t *testing.T, tbl *Table, rng *rand.Rand) {
	t.Helper()
	switch tbl.phase {
	case PhasePlaying:
		l, _ := tbl.hand.Legal()
		a := poker.Action{Type: l.Types[rng.IntN(len(l.Types))]}
		if a.Type == poker.Bet || a.Type == poker.Raise {
			a.Amount = l.MinTo + rng.Int64N(l.MaxTo-l.MinTo+1)
		}
		tbl.autoAct(a)
	case PhaseShowdownPause:
		if tbl.match != nil {
			tbl.match.elapsed += time.Duration(rng.IntN(60)) * time.Second
		}
		tbl.endPause(tbl.handSeq)
	case PhaseWaiting:
		tbl.maybeStartHand()
	}
}

// checkMatch verifies the chips and the places of a match.
func checkMatch(t *testing.T, tbl *Table) {
	t.Helper()
	checkChips(t, tbl)
	var net int64
	for _, r := range tbl.scoreboard() {
		net += r.Net
		if r.Position == 1 && !tbl.match.finished {
			t.Fatal("a champion before the end")
		}
	}
	if net != 0 && tbl.phase != PhasePlaying {
		t.Fatalf("net %d", net)
	}
}

// Whole matches with random actions, players leaving and removals: no chip is
// made or lost, and everyone ends with a place.
func TestMatchConservation(t *testing.T) {
	rng := rand.New(rand.NewPCG(17, 2026))
	left, removed := 0, 0
	for n := range 150 {
		players := 2 + n%5
		tbl, store := syncTable(t, players, actives(players)...)
		tbl.noRebuy, tbl.shuffle = true, func() card.Deck { return shuffleWith(rng) }
		for i := 1; i < players; i++ {
			if rng.IntN(3) == 0 {
				makeBot(t, tbl, i, bot.Easy)
			}
		}
		tbl.beginMatch()
		for step := 0; tbl.status == TableOpen; step++ {
			if step > 100000 {
				t.Fatal("the match does not end")
			}
			playMatch(t, tbl, rng)
			if rng.IntN(60) == 0 {
				seat := rng.IntN(players)
				switch p := tbl.seats[seat]; {
				case p == nil:
				case p.isBot():
					if tbl.do(guest(0), RemoveBot{tbl.stateSeq, seat}) == nil {
						removed++
					}
				case seat > 0 && rng.IntN(2) == 0:
					if tbl.do(guest(0), RemovePlayer{tbl.stateSeq, seat}) == nil {
						removed++
					}
				default:
					if tbl.do(p.Guest, Leave{tbl.stateSeq}) == nil {
						left++
					}
				}
			}
			checkMatch(t, tbl)
		}
		s := store.lastSave()
		if !s.Match.Finished {
			t.Fatal("closed with no end")
		}
		champions := 0
		for _, e := range s.Match.Players {
			if e.Position == 0 {
				t.Fatalf("no place: %+v", s.Match.Players)
			}
			if e.Position == 1 {
				champions++
			}
		}
		if champions == 0 {
			t.Fatalf("no champion: %+v", s.Match.Players)
		}
	}
	if left == 0 || removed == 0 {
		t.Fatal("the test did not reach every case")
	}
}
