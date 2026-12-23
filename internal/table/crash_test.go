package table

import (
	"context"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// TestCrashAnnulsHand plays three hands on Postgres, starts a fourth and plays
// to the flop, kills the table without saving and loads it again: stacks are
// those of the start of the fourth hand, with the same seats and scoreboard,
// and a new hand starts by itself (scenario 18, RF-025, R17).
func TestCrashAnnulsHand(t *testing.T) {
	store := NewPgStore(dbtest.Schema(t, true))
	ctx := context.Background()
	reg := NewRegistry(store, DefaultRules(), CryptoShuffle, discardLog)
	code, err := reg.Create(ctx, guest(0), CreateConfig{Name: "Queda", SmallBlind: 25, BigBlind: 50, Seats: 6})
	if err != nil {
		t.Fatal(err)
	}
	tbl, _ := reg.Get(ctx, code)
	for i := 1; i <= 3; i++ {
		sit(t, tbl, guest(i), []string{"", "Ana", "Bia", "Caio"}[i])
	}

	// Play hands 1-3 with folds and calls; the pause is skipped by calling
	// endPause on the table goroutine.
	for hand := int64(1); hand <= 3; hand++ {
		for {
			v := currentView(t, tbl, guest(1))
			if v.Table.Phase == PhaseShowdownPause {
				break
			}
			mine := currentView(t, tbl, guest(v.Hand.ToAct+1))
			a := callDown(0, *mine.You.Legal)
			if mine.Hand.Street == poker.Preflop && len(mine.Hand.History)%3 == 0 {
				a = poker.Action{Type: poker.Fold}
			}
			if err := tbl.Do(ctx, guest(v.Hand.ToAct+1), PlayerAction{ActionSeq: mine.StateSeq, Action: a}); err != nil {
				t.Fatal(err)
			}
		}
		if err := tbl.exec(ctx, func() error { tbl.endPause(hand); return nil }); err != nil {
			t.Fatal(err)
		}
	}

	// Hand 4 has started: note the stacks and scoreboard, then play to the flop.
	start := currentView(t, tbl, guest(1))
	if start.Table.HandSeq != 4 || start.Table.Phase != PhasePlaying {
		t.Fatalf("hand %d phase %s", start.Table.HandSeq, start.Table.Phase)
	}
	startStacks := map[int]int64{}
	for _, p := range mustSnapshotPlayers(t, store, code) {
		startStacks[p.Seat] = p.Stack
	}
	for {
		v := currentView(t, tbl, guest(1))
		if v.Hand.Street != poker.Preflop {
			break
		}
		mine := currentView(t, tbl, guest(v.Hand.ToAct+1))
		if err := tbl.Do(ctx, guest(v.Hand.ToAct+1), PlayerAction{ActionSeq: mine.StateSeq, Action: callDown(0, *mine.You.Legal)}); err != nil {
			t.Fatal(err)
		}
	}
	if v := currentView(t, tbl, guest(1)); v.Hand.PotTotal == 0 {
		t.Fatal("no chips in the pot before the crash")
	}

	tbl.Kill()

	reg2 := NewRegistry(store, DefaultRules(), CryptoShuffle, discardLog)
	defer reg2.Shutdown(ctx)
	if err := reg2.Load(ctx); err != nil {
		t.Fatal(err)
	}
	tbl2, err := reg2.Get(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	after := currentView(t, tbl2, guest(1))
	if after.Table.HandSeq != 4 || after.Table.Phase != PhasePlaying {
		t.Fatalf("after reload: hand %d phase %s, want a new hand 4", after.Table.HandSeq, after.Table.Phase)
	}
	var total int64
	for seat, s := range after.Seats {
		if s == nil {
			continue
		}
		if want, ok := startStacks[seat]; !ok || s.Nickname != start.Seats[seat].Nickname {
			t.Fatalf("seat %d changed: %+v", seat, s)
		} else {
			total += want
		}
	}
	if total != 15000 {
		t.Fatalf("stacks at reload sum to %d", total)
	}
	for _, p := range mustSnapshotPlayers(t, store, code) {
		if p.Stack != startStacks[p.Seat] {
			t.Fatalf("seat %d stack %d, want %d (start of hand 4)", p.Seat, p.Stack, startStacks[p.Seat])
		}
	}
	for i, row := range after.Scoreboard {
		if row != start.Scoreboard[i] {
			t.Fatalf("scoreboard row %d = %+v, want %+v", i, row, start.Scoreboard[i])
		}
	}
}

func mustSnapshotPlayers(t *testing.T, store Store, code string) []PlayerRecord {
	t.Helper()
	s, err := store.LoadTable(context.Background(), code)
	if err != nil {
		t.Fatal(err)
	}
	return s.Players
}

// TestCrashWithBotChanges kills a table in the middle of a hand in which a bot
// was removed, another had its level changed and a person waits for a seat.
// After loading: the hand is annulled, the removed bot left, the new level
// holds and the person sits in the freed seat (spec 003, RF-027).
func TestCrashWithBotChanges(t *testing.T) {
	store := NewPgStore(dbtest.Schema(t, true))
	ctx := context.Background()
	reg := NewRegistry(store, DefaultRules(), CryptoShuffle, discardLog)
	code, err := reg.Create(ctx, guest(0), CreateConfig{Name: "Queda", SmallBlind: 25, BigBlind: 50, Seats: 3, Bots: 2, BotLevel: bot.Medium})
	if err != nil {
		t.Fatal(err)
	}
	tbl, _ := reg.Get(ctx, code)
	sit(t, tbl, guest(1), "Ana") // seat 2; the hand starts
	var removed account.GuestID
	err = tbl.exec(ctx, func() error {
		if tbl.phase != PhasePlaying {
			t.Errorf("phase %s, want a hand", tbl.phase)
		}
		removed = tbl.seats[0].Guest
		if err := tbl.do(guest(0), RemoveBot{ActionSeq: tbl.stateSeq, Seat: 0}); err != nil {
			return err
		}
		return tbl.do(guest(0), SetBotLevel{ActionSeq: tbl.stateSeq, Seat: 1, Level: bot.Hard})
	})
	if err != nil {
		t.Fatal(err)
	}
	if seat, err := tbl.Sit(ctx, guest(2), "Bia"); err != nil || seat != -1 {
		t.Fatalf("Bia: seat %d, err %v; want to wait", seat, err)
	}

	tbl.Kill()

	reg2 := NewRegistry(store, DefaultRules(), CryptoShuffle, discardLog)
	defer reg2.Shutdown(ctx)
	if err := reg2.Load(ctx); err != nil {
		t.Fatal(err)
	}
	tbl2, err := reg2.Get(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	err = tbl2.exec(ctx, func() error {
		if p := tbl2.player(removed); p.Status != StatusLeft || p.Seat != -1 {
			t.Errorf("removed bot = %+v", p)
		}
		if b := tbl2.seats[1]; b == nil || b.Bot == nil || b.Bot.Level != bot.Hard {
			t.Errorf("seat 1 = %+v, want the bot at hard", b)
		}
		if p := tbl2.seats[0]; p == nil || p.Guest != guest(2) || p.Stack != 5000 {
			t.Errorf("seat 0 = %+v, want Bia", p)
		}
		if len(tbl2.waiting) != 0 {
			t.Errorf("still waiting: %d", len(tbl2.waiting))
		}
		// Player stacks change only at the end of a hand, so they balance the
		// ledger with no pot even if the new hand has started.
		var stacks []int64
		for _, p := range tbl2.seats {
			if p != nil {
				stacks = append(stacks, p.Stack)
			}
		}
		return checkConservation(stacks, 0, tbl2.ledger)
	})
	if err != nil {
		t.Fatal(err)
	}
	snap, _ := store.LoadTable(ctx, code)
	var outs int
	for _, e := range snap.Ledger {
		if e.Guest == removed && e.Kind == CashOut {
			outs++
			if e.Amount != 5000 {
				t.Fatalf("removed bot cashed out %d, want its stack at the start of the hand", e.Amount)
			}
		}
	}
	if outs != 1 {
		t.Fatalf("removed bot cash-outs stored = %d", outs)
	}
}

// TestCrashWalletTable kills a wallet table in the middle of a hand: nobody
// wins or loses chips, and leaving gives back the stack of the start of the
// hand (spec 006).
func TestCrashWalletTable(t *testing.T) {
	pool := dbtest.Schema(t, true)
	store := NewPgStore(pool)
	ctx := t.Context()
	ana, bia := newTestAccount(t, pool, "Ana", 15000), newTestAccount(t, pool, "Bia", 15000)
	reg := NewRegistry(store, walletRules(), CryptoShuffle, discardLog)
	tbl := mustCreate(t, reg, AccountPlayer(ana), CreateConfig{Name: "Queda", SmallBlind: 25, BigBlind: 50, Seats: 2, Wallet: true})
	for id, nick := range map[wallet.AccountID]string{ana: "Ana", bia: "Bia"} {
		if _, err := tbl.SitWithWallet(ctx, id, nick, 5000); err != nil {
			t.Fatal(err)
		}
	}
	if err := tbl.exec(ctx, func() error {
		l, _ := tbl.hand.Legal()
		return tbl.do(tbl.seats[l.Seat].Guest, PlayerAction{ActionSeq: tbl.stateSeq, Action: poker.Action{Type: poker.AllIn}})
	}); err != nil {
		t.Fatal(err)
	}
	tbl.Kill()

	reg2 := NewRegistry(store, walletRules(), CryptoShuffle, discardLog)
	defer reg2.Shutdown(context.Background())
	if err := reg2.Load(ctx); err != nil {
		t.Fatal(err)
	}
	for _, id := range []wallet.AccountID{ana, bia} {
		if b, n := balanceOf(t, pool, id); b != 10000 || n != 2 {
			t.Fatalf("balance %d in %d entries after the crash", b, n)
		}
	}
	tbl2, err := reg2.Get(ctx, tbl.code)
	if err != nil {
		t.Fatal(err)
	}
	tbl2.Kill() // before the new hand takes blinds
	s, err := store.LoadTable(ctx, tbl.code)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range s.Players {
		if p.Stack != 5000 || p.Seat < 0 {
			t.Fatalf("player after the crash = %+v", p)
		}
	}
	if err := reg2.closeStored(ctx, s, "test"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []wallet.AccountID{ana, bia} {
		if b, n := balanceOf(t, pool, id); b != 15000 || n != 3 {
			t.Fatalf("balance %d in %d entries after leaving", b, n)
		}
	}
}
