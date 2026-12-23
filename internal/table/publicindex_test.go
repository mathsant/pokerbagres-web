package table

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
)

func newPublicRegistry(t *testing.T, store Store) *Registry {
	t.Helper()
	r := NewRegistry(store, publicRules(), fixedDeck, discardLog)
	t.Cleanup(func() { r.Shutdown(context.Background()) })
	return r
}

func publicCfg(address string) CreateConfig {
	return CreateConfig{Name: "Aberta", SmallBlind: 25, BigBlind: 50, Seats: 4, Public: true, Address: address}
}

func mustCreate(t *testing.T, r *Registry, g account.GuestID, cfg CreateConfig) *Table {
	t.Helper()
	code, err := r.Create(context.Background(), g, cfg)
	if err != nil {
		t.Fatal(err)
	}
	tbl, err := r.Get(context.Background(), code)
	if err != nil {
		t.Fatal(err)
	}
	return tbl
}

func closeNow(t *testing.T, tbl *Table) {
	t.Helper()
	if err := tbl.exec(context.Background(), func() error { tbl.closeTable(); return nil }); err != nil {
		t.Fatal(err)
	}
	<-tbl.done
}

func TestPublicCreateLimits(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	r := newPublicRegistry(t, store)
	first := mustCreate(t, r, guest(0), publicCfg("a"))
	if s := store.tables[first.code].Table; !s.Public || s.Creator != guest(0) || s.CreatorAddress != "a" {
		t.Fatalf("stored = %+v", s)
	}
	if _, err := r.Create(ctx, guest(0), publicCfg("b")); !errors.Is(err, ErrGuestTableLimit) {
		t.Fatalf("second table of a guest: %v", err)
	}
	private := publicCfg("a")
	private.Public = false
	for range 6 { // private tables have no limit and do not count
		tbl := mustCreate(t, r, guest(0), private)
		if s := store.tables[tbl.code].Table; s.Public || s.CreatorAddress != "" {
			t.Fatalf("private stored = %+v", s)
		}
	}
	for i := 1; i < 5; i++ {
		mustCreate(t, r, guest(i), publicCfg("a"))
	}
	if _, err := r.Create(ctx, guest(5), publicCfg("a")); !errors.Is(err, ErrAddressTableLimit) {
		t.Fatalf("sixth table of an address: %v", err)
	}
	mustCreate(t, r, guest(5), publicCfg("b")) // the refusal above took no place

	closeNow(t, first)
	mustCreate(t, r, guest(0), publicCfg("a"))

	// After a restart the open tables still count.
	r.Shutdown(ctx)
	r2 := newPublicRegistry(t, store)
	if err := r2.Load(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r2.Create(ctx, guest(0), publicCfg("c")); !errors.Is(err, ErrGuestTableLimit) {
		t.Fatalf("guest limit after a restart: %v", err)
	}
	if _, err := r2.Create(ctx, guest(9), publicCfg("a")); !errors.Is(err, ErrAddressTableLimit) {
		t.Fatalf("address limit after a restart: %v", err)
	}
}

func TestPublicCreateRefusals(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	r := newPublicRegistry(t, store)
	r.rules.BlockedTerms = []string{"droga"}

	bad := publicCfg("a")
	bad.Name = "Mesa da dr0ga"
	if _, err := r.Create(ctx, guest(0), bad); !errors.Is(err, ErrBlockedName) {
		t.Fatalf("blocked name: %v", err)
	}
	bad.Public = false
	if _, err := r.Create(ctx, guest(0), bad); err != nil {
		t.Fatalf("the same name at a private table: %v", err)
	}
	store.setFail(true)
	if _, err := r.Create(ctx, guest(0), publicCfg("a")); !errors.Is(err, errStoreDown) {
		t.Fatalf("store down: %v", err)
	}
	store.setFail(false)
	mustCreate(t, r, guest(0), publicCfg("a")) // the failure gave its place back

	off := NewRegistry(store, DefaultRules(), fixedDeck, discardLog)
	if _, err := off.Create(ctx, guest(1), publicCfg("a")); !errors.Is(err, ErrPublicDisabled) {
		t.Fatalf("disabled: %v", err)
	}
	if _, err := off.PublicTables(); !errors.Is(err, ErrPublicDisabled) {
		t.Fatalf("list when disabled: %v", err)
	}
}

func TestPublicCreateLimitsConcurrent(t *testing.T) {
	r := newPublicRegistry(t, newMemStore())
	run := func(n int, g func(i int) account.GuestID, address func(i int) string) int64 {
		var ok atomic.Int64
		var wg sync.WaitGroup
		for i := range n {
			wg.Go(func() {
				_, err := r.Create(context.Background(), g(i), publicCfg(address(i)))
				switch {
				case err == nil:
					ok.Add(1)
				case !errors.Is(err, ErrGuestTableLimit) && !errors.Is(err, ErrAddressTableLimit):
					t.Errorf("create: %v", err)
				}
			})
		}
		wg.Wait()
		return ok.Load()
	}
	if n := run(20, func(int) account.GuestID { return guest(0) }, func(i int) string { return fmt.Sprint("x", i) }); n != 1 {
		t.Fatalf("%d tables for one guest", n)
	}
	if n := run(20, func(i int) account.GuestID { return guest(100 + i) }, func(int) string { return "shared" }); n != 5 {
		t.Fatalf("%d tables for one address", n)
	}
}

func TestOnePublicTableAtATime(t *testing.T) {
	ctx := context.Background()
	r := newPublicRegistry(t, newMemStore())
	a := mustCreate(t, r, guest(0), publicCfg("a"))
	b := mustCreate(t, r, guest(1), publicCfg("a"))
	seat := sit(t, a, guest(5), "Edu")

	_, err := b.Sit(ctx, guest(5), "Edu")
	var elsewhere SeatedElsewhereError
	if !errors.As(err, &elsewhere) || elsewhere.Code != a.code || elsewhere.Name != "Aberta" {
		t.Fatalf("second public table: %v", err)
	}
	if got := sit(t, a, guest(5), "Outro"); got != seat {
		t.Fatalf("same table again: seat %d, want %d", got, seat)
	}
	private := publicCfg("a")
	private.Public = false
	sit(t, mustCreate(t, r, guest(5), private), guest(5), "Edu") // private ones do not count

	leave := func(tbl *Table, g account.GuestID) {
		t.Helper()
		if err := tbl.exec(ctx, func() error { return tbl.doLeave(tbl.player(g)) }); err != nil {
			t.Fatal(err)
		}
	}
	leave(a, guest(5))
	sit(t, b, guest(5), "Edu")
	closeNow(t, b) // closing frees everyone
	sit(t, a, guest(5), "Edu")

	// Refused for another reason: no claim is left behind.
	if _, err := a.Sit(ctx, guest(6), "Edu"); !errors.Is(err, ErrNicknameTaken) {
		t.Fatal(err)
	}
	c := mustCreate(t, r, guest(1), publicCfg("a"))
	sit(t, c, guest(6), "Fê")
}

func TestWaitingCountsAsAPublicTable(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	r := newPublicRegistry(t, store)
	cfg := publicCfg("a")
	cfg.Seats, cfg.Bots, cfg.BotLevel = 3, 2, bot.Easy
	a := mustCreate(t, r, guest(0), cfg)
	b := mustCreate(t, r, guest(1), publicCfg("a"))
	sit(t, a, guest(5), "Edu") // starts a hand with the bots
	if seat := sit(t, a, guest(6), "Fê"); seat != -1 {
		t.Fatalf("seat %d, want to wait", seat)
	}
	var elsewhere SeatedElsewhereError
	if _, err := b.Sit(ctx, guest(6), "Fê"); !errors.As(err, &elsewhere) {
		t.Fatalf("waiting at another table: %v", err)
	}

	// The rule survives a restart.
	r.Shutdown(ctx)
	r2 := newPublicRegistry(t, store)
	if err := r2.Load(ctx); err != nil {
		t.Fatal(err)
	}
	b2, _ := r2.Get(ctx, b.code)
	if _, err := b2.Sit(ctx, guest(5), "Edu"); !errors.As(err, &elsewhere) {
		t.Fatalf("after a restart: %v", err)
	}
}

func TestLeavingTheQueueFreesThePerson(t *testing.T) {
	r := newPublicRegistry(t, newMemStore())
	cfg := publicCfg("a")
	cfg.Seats, cfg.Bots, cfg.BotLevel = 3, 2, bot.Easy
	a := mustCreate(t, r, guest(0), cfg)
	b := mustCreate(t, r, guest(1), publicCfg("a"))
	sit(t, a, guest(5), "Edu")
	sit(t, a, guest(6), "Fê")
	if err := a.exec(context.Background(), func() error { return a.doLeave(a.player(guest(6))) }); err != nil {
		t.Fatal(err)
	}
	sit(t, b, guest(6), "Fê")
}

func TestOnePublicTableConcurrent(t *testing.T) {
	r := newPublicRegistry(t, newMemStore())
	var tables []*Table
	for i := range 8 {
		tables = append(tables, mustCreate(t, r, guest(i), publicCfg(fmt.Sprint(i))))
	}
	var ok atomic.Int64
	var wg sync.WaitGroup
	for _, tbl := range tables {
		wg.Go(func() {
			if _, err := tbl.Sit(context.Background(), guest(50), "Zeca"); err == nil {
				ok.Add(1)
			}
		})
	}
	wg.Wait()
	if ok.Load() != 1 {
		t.Fatalf("seated at %d public tables", ok.Load())
	}
}

func list(t *testing.T, r *Registry) []Listing {
	t.Helper()
	l, err := r.PublicTables()
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestPublicList(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := NewRegistry(newMemStore(), publicRules(), fixedDeck, discardLog)
		defer r.Shutdown(context.Background())
		cfg := publicCfg("a")
		cfg.Seats, cfg.Bots, cfg.BotLevel = 3, 2, bot.Easy
		tbl := mustCreate(t, r, guest(0), cfg)
		private := cfg
		private.Public = false
		ptbl := mustCreate(t, r, guest(0), private)
		sit(t, ptbl, guest(9), "Iara")
		listen(t, ptbl, guest(9))
		if got := list(t, r); len(got) != 0 {
			t.Fatalf("before anyone sits: %+v", got)
		}
		sit(t, tbl, guest(0), "Ana")
		if got := list(t, r); len(got) != 0 {
			t.Fatalf("seated but not connected: %+v", got)
		}
		ana := listen(t, tbl, guest(0))
		got := list(t, r)
		if len(got) != 1 {
			t.Fatalf("list = %+v", got)
		}
		l := got[0]
		if l.Code != tbl.code || l.Name != "Aberta" || l.SmallBlind != 25 || l.BigBlind != 50 ||
			l.SeatCount != 3 || l.People != 1 || l.Bots != 2 || !l.CanSit {
			t.Fatalf("listing = %+v", l)
		}
		// Two more people take the seats of the bots: full.
		sit(t, tbl, guest(1), "Bia")
		sit(t, tbl, guest(2), "Caio")
		if l := list(t, r)[0]; l.CanSit {
			t.Fatalf("no one else can sit: %+v", l)
		}
		ana.close()
		synctest.Wait()
		if got := list(t, r); len(got) != 0 {
			t.Fatalf("no one connected: %+v", got)
		}
		listen(t, tbl, guest(0))
		if got := list(t, r); len(got) != 1 {
			t.Fatalf("back: %+v", got)
		}
		closeNow(t, tbl)
		if got := list(t, r); len(got) != 0 {
			t.Fatalf("closed: %+v", got)
		}
	})
}

func TestPublicListOrder(t *testing.T) {
	x := newPublicIndex()
	for _, l := range []Listing{
		{Code: "full-new", id: 9, People: 6},
		{Code: "one-old", id: 1, People: 1, CanSit: true},
		{Code: "one-new", id: 5, People: 1, CanSit: true},
		{Code: "three", id: 2, People: 3, CanSit: true},
		{Code: "full-old", id: 3, People: 6},
	} {
		x.setListing(l.Code, &l)
	}
	want := []string{"three", "one-new", "one-old", "full-new", "full-old"}
	for i, l := range x.list() {
		if l.Code != want[i] {
			t.Fatalf("position %d: %s, want %s", i, l.Code, want[i])
		}
	}
}

func TestLoadClosesPublicTablesWhenOff(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	r := newPublicRegistry(t, store)
	pub := mustCreate(t, r, guest(0), publicCfg("a"))
	private := publicCfg("a")
	private.Public = false
	priv := mustCreate(t, r, guest(0), private)
	sit(t, pub, guest(1), "Bia")
	sit(t, pub, guest(2), "Caio") // a hand is running
	r.Shutdown(ctx)

	store.setFail(true)
	off := NewRegistry(store, DefaultRules(), fixedDeck, discardLog)
	if err := off.Load(ctx); !errors.Is(err, errStoreDown) {
		t.Fatalf("load that cannot close: %v", err)
	}
	store.setFail(false)
	off = NewRegistry(store, DefaultRules(), fixedDeck, discardLog)
	defer off.Shutdown(ctx)
	if err := off.Load(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := off.Get(ctx, priv.code); err != nil {
		t.Fatalf("private table: %v", err)
	}
	if _, err := off.Get(ctx, pub.code); !errors.Is(err, ErrClosed) {
		t.Fatalf("public table: %v", err)
	}
	s, err := off.Summary(ctx, pub.code, guest(1))
	if err != nil || !s.Closed || len(s.Scoreboard) != 2 {
		t.Fatalf("summary = %+v, %v", s, err)
	}
	var sum int64
	for _, row := range s.Scoreboard {
		sum += row.Net
	}
	if rec := store.tables[pub.code].Table; sum != 0 || rec.CreatorAddress != "" || rec.ClosedAt == nil {
		t.Fatalf("net %d, stored %+v", sum, rec)
	}
}

func TestPublicSummary(t *testing.T) {
	ctx := context.Background()
	r := newPublicRegistry(t, newMemStore())
	tbl := mustCreate(t, r, guest(0), publicCfg("a"))
	sit(t, tbl, guest(0), "Ana")
	s, err := r.Summary(ctx, tbl.code, guest(1))
	if err != nil || !s.Public || s.HostNickname != nil {
		t.Fatalf("summary = %+v, %v", s, err)
	}
}
