package table

import (
	"context"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/poker"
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
