package table

import (
	"context"
	"errors"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/bot"
)

func newTestRegistry(t *testing.T) (*Registry, *memStore) {
	t.Helper()
	store := newMemStore()
	r := NewRegistry(store, DefaultRules(), fixedDeck, discardLog)
	t.Cleanup(func() { r.Shutdown(context.Background()) })
	return r, store
}

func TestRegistryCreate(t *testing.T) {
	r, store := newTestRegistry(t)
	ctx := context.Background()
	tests := []struct {
		name string
		cfg  CreateConfig
		err  error
	}{
		{"ok", CreateConfig{Name: " Mesa de terça ", SmallBlind: 25, BigBlind: 50, Seats: 6}, nil},
		{"empty name", CreateConfig{Name: "  ", SmallBlind: 25, BigBlind: 50, Seats: 6}, ErrInvalidName},
		{"long name", CreateConfig{Name: "1234567890123456789012345", SmallBlind: 25, BigBlind: 50, Seats: 6}, ErrInvalidName},
		{"blinds not offered", CreateConfig{Name: "x", SmallBlind: 30, BigBlind: 60, Seats: 6}, ErrInvalidBlinds},
		{"one seat", CreateConfig{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 1}, ErrInvalidSeats},
		{"seven seats", CreateConfig{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 7}, ErrInvalidSeats},
	}
	for _, tt := range tests {
		code, err := r.Create(ctx, guest(0), tt.cfg)
		if !errors.Is(err, tt.err) {
			t.Fatalf("%s: err = %v, want %v", tt.name, err, tt.err)
		}
		if err == nil {
			if _, err := ParseCode(code); err != nil {
				t.Fatalf("code %q: %v", code, err)
			}
			if s := store.tables[code]; s.Table.Name != "Mesa de terça" || s.Table.Host != guest(0) {
				t.Fatalf("stored = %+v", s.Table)
			}
		}
	}
}

func TestRegistryCreateRetriesOnCollision(t *testing.T) {
	r, store := newTestRegistry(t)
	codes := []string{"AAAAAAAA", "AAAAAAAA", "BBBBBBBB"}
	r.newCode = func() string { c := codes[0]; codes = codes[1:]; return c }
	ctx := context.Background()
	cfg := CreateConfig{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 2}
	c1, err1 := r.Create(ctx, guest(0), cfg)
	c2, err2 := r.Create(ctx, guest(0), cfg)
	if err1 != nil || err2 != nil || c1 != "AAAAAAAA" || c2 != "BBBBBBBB" {
		t.Fatalf("codes %s %s, errors %v %v", c1, c2, err1, err2)
	}
	if len(store.tables) != 2 {
		t.Fatalf("%d tables stored", len(store.tables))
	}
}

func TestRegistryGetAndSummary(t *testing.T) {
	r, _ := newTestRegistry(t)
	ctx := context.Background()
	code, err := r.Create(ctx, guest(0), CreateConfig{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, "ZZZZZZZZ"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get missing: %v", err)
	}
	tbl, err := r.Get(ctx, code)
	if err != nil {
		t.Fatal(err)
	}

	s, err := r.Summary(ctx, code, guest(0))
	if err != nil {
		t.Fatal(err)
	}
	if s.HostNickname != nil || s.Occupied != 0 || s.StartingStack != 5000 || !s.You.IsHost || s.You.Seated {
		t.Fatalf("summary before sitting = %+v", s)
	}
	sit(t, tbl, guest(1), "Bia")
	sit(t, tbl, guest(0), "Matheus")
	s, _ = r.Summary(ctx, code, guest(1))
	if s.HostNickname == nil || *s.HostNickname != "Matheus" || s.Occupied != 2 || s.You.IsHost || !s.You.Seated {
		t.Fatalf("summary after sitting = %+v", s)
	}
	if len(s.Players) != 2 || s.Players[0].Nickname != "Bia" || s.Players[1].Seat != 1 {
		t.Fatalf("players = %+v", s.Players)
	}

	v := currentView(t, tbl, guest(0))
	if err := tbl.Do(ctx, guest(0), CloseTable{ActionSeq: v.StateSeq}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, code); !errors.Is(err, ErrClosed) {
		t.Fatalf("get closed: %v", err)
	}
	s, err = r.Summary(ctx, code, guest(1))
	if err != nil || !s.Closed || len(s.Scoreboard) != 2 || s.You.Seated {
		t.Fatalf("closed summary = %+v, %v", s, err)
	}
	if _, err := r.Summary(ctx, "ZZZZZZZZ", guest(1)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("summary missing: %v", err)
	}
}

func TestRegistrySummaryRemoved(t *testing.T) {
	r, _ := newTestRegistry(t)
	ctx := context.Background()
	code, _ := r.Create(ctx, guest(0), CreateConfig{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 3})
	tbl, _ := r.Get(ctx, code)
	sit(t, tbl, guest(1), "Bia")
	v := currentView(t, tbl, guest(1))
	if err := tbl.Do(ctx, guest(0), RemovePlayer{ActionSeq: v.StateSeq, Seat: 0}); err != nil {
		t.Fatal(err)
	}
	if s, _ := r.Summary(ctx, code, guest(1)); !s.You.Removed || s.You.Seated {
		t.Fatalf("you = %+v", s.You)
	}
}

func TestRegistryLoadAndShutdown(t *testing.T) {
	store := newMemStore()
	r1 := NewRegistry(store, DefaultRules(), fixedDeck, discardLog)
	ctx := context.Background()
	open, _ := r1.Create(ctx, guest(0), CreateConfig{Name: "Aberta", SmallBlind: 25, BigBlind: 50, Seats: 3})
	closed, _ := r1.Create(ctx, guest(0), CreateConfig{Name: "Fechada", SmallBlind: 25, BigBlind: 50, Seats: 3})
	tbl, _ := r1.Get(ctx, open)
	sit(t, tbl, guest(1), "Bia")
	ct, _ := r1.Get(ctx, closed)
	if err := ct.Do(ctx, guest(0), CloseTable{}); err != nil {
		t.Fatal(err)
	}
	r1.Shutdown(ctx)
	if _, err := tbl.Sit(ctx, guest(2), "Caio"); !errors.Is(err, ErrClosed) {
		t.Fatalf("table still running after shutdown: %v", err)
	}

	r2 := NewRegistry(store, DefaultRules(), fixedDeck, discardLog)
	defer r2.Shutdown(ctx)
	if err := r2.Load(ctx); err != nil {
		t.Fatal(err)
	}
	tbl2, err := r2.Get(ctx, open)
	if err != nil {
		t.Fatal(err)
	}
	if seat := sit(t, tbl2, guest(1), "Bia"); seat != 0 {
		t.Fatalf("Bia lost her seat: %d", seat)
	}
	if _, err := r2.Get(ctx, closed); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed table: %v", err)
	}
}

func TestRegistryCreateWithBots(t *testing.T) {
	r, store := newTestRegistry(t)
	ctx := context.Background()
	for _, tt := range []struct {
		name string
		cfg  CreateConfig
		err  error
	}{
		{"negative", CreateConfig{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 3, Bots: -1}, ErrInvalidBots},
		{"no seat left for a person", CreateConfig{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 3, Bots: 3, BotLevel: bot.Easy}, ErrInvalidBots},
		{"no level", CreateConfig{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 3, Bots: 1}, bot.ErrInvalidLevel},
		{"bad level", CreateConfig{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 3, Bots: 1, BotLevel: "expert"}, bot.ErrInvalidLevel},
	} {
		if _, err := r.Create(ctx, guest(0), tt.cfg); !errors.Is(err, tt.err) {
			t.Fatalf("%s: err = %v, want %v", tt.name, err, tt.err)
		}
	}

	code, err := r.Create(ctx, guest(0), CreateConfig{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 6, Bots: 4, BotLevel: bot.Medium})
	if err != nil {
		t.Fatal(err)
	}
	snap := store.tables[code]
	if len(snap.Players) != 4 || len(snap.Ledger) != 4 {
		t.Fatalf("stored players %d, ledger %d; want 4 bots with buy-ins", len(snap.Players), len(snap.Ledger))
	}
	for i, p := range snap.Players {
		if p.Seat != i || p.BotLevel != bot.Medium || p.Stack != 5000 || p.SatSeq != snap.Ledger[i].Seq {
			t.Fatalf("bot %d = %+v", i, p)
		}
	}
	tbl, _ := r.Get(ctx, code)
	var phase Phase
	_ = tbl.exec(ctx, func() error { phase = tbl.phase; return nil })
	if phase != PhaseWaiting {
		t.Fatalf("bots alone: phase %s", phase)
	}
	s, _ := r.Summary(ctx, code, guest(1))
	if s.Occupied != 4 || !s.CanSit || s.ReplacesBot || len(s.Players) != 4 || !s.Players[0].IsBot {
		t.Fatalf("summary with free seats = %+v", s)
	}
}

func TestRegistrySummaryFullTable(t *testing.T) {
	r, _ := newTestRegistry(t)
	ctx := context.Background()
	code, _ := r.Create(ctx, guest(0), CreateConfig{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 2, Bots: 1, BotLevel: bot.Easy})
	tbl, _ := r.Get(ctx, code)
	sit(t, tbl, guest(1), "Ana") // a hand starts: Ana and the bot

	s, _ := r.Summary(ctx, code, guest(2))
	if !s.CanSit || !s.ReplacesBot {
		t.Fatalf("full with a bot: %+v", s)
	}
	if seat, err := tbl.Sit(ctx, guest(2), "Bia"); err != nil || seat != -1 {
		t.Fatalf("seat %d, err %v", seat, err)
	}
	if s, _ := r.Summary(ctx, code, guest(2)); !s.You.Waiting || s.You.Seated {
		t.Fatalf("waiting you = %+v", s.You)
	}
	if s, _ := r.Summary(ctx, code, guest(3)); s.CanSit || s.ReplacesBot {
		t.Fatalf("full, the bot already taken: %+v", s)
	}
}
