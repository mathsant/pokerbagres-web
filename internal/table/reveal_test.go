package table

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// With the hands revealed, nothing changes until the hand ends; then everyone
// at the table gets the cards of everyone who was dealt in.
func TestRevealOnlyAfterTheHand(t *testing.T) {
	tests := []struct {
		name   string
		policy policy
	}{
		{"showdown", callDown},
		{"showdown with folds", foldSome},
		{"everyone folds", everyoneFolds},
		{"all-in with board to come", shoveThenCallThenFold},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tbl, _ := syncTable(t, 6, actives(5)...)
			tbl.revealHands = true
			tbl.maybeStartHand()
			dealt := holeCards(tbl.hand)
			for step := 0; !tbl.hand.Finished(); step++ {
				checkAllViews(t, tbl, dealt)
				for _, v := range []TableView{tbl.buildView(guest(0)), spectatorView(tbl)} {
					if !v.Table.RevealHands || v.Hand.Revealed != nil {
						t.Fatalf("running hand: option %v, revealed %v", v.Table.RevealHands, v.Hand.Revealed)
					}
				}
				l, _ := tbl.hand.Legal()
				act(t, tbl, tt.policy(step, l))
			}
			for _, v := range []TableView{tbl.buildView(guest(0)), tbl.buildView(guest(3)), spectatorView(tbl)} {
				if len(v.Hand.Revealed) != 5 {
					t.Fatalf("revealed %d hands, want 5", len(v.Hand.Revealed))
				}
				for _, r := range v.Hand.Revealed {
					if !slices.Equal(r.HoleCards, dealt[r.Seat]) || r.Nickname != tbl.seats[r.Seat].Nickname {
						t.Fatalf("seat %d revealed as %+v, dealt %v", r.Seat, r, dealt[r.Seat])
					}
				}
			}
		})
	}
}

// Without the option, and at the other kinds of table, the cards of who
// folded, or won without showing, never come.
func TestNoRevealWithoutTheOption(t *testing.T) {
	tables := map[string]func() *Table{
		"private": func() *Table { tbl, _ := syncTable(t, 6, actives(6)...); return tbl },
		"public":  func() *Table { return syncPublicTable(t, 6, actives(6)...) },
		"wallet":  func() *Table { tbl, _ := syncWalletTable(t, 6, 6); return tbl },
		"sit and go": func() *Table {
			tbl := newTable(tournamentSnapshot(6), DefaultRules(), fixedDeck, newMemStore(), discardLog)
			close(tbl.done)
			t.Cleanup(tbl.stopTimers)
			return tbl
		},
	}
	for name, table := range tables {
		for i, p := range []policy{foldSome, everyoneFolds, shoveThenCallThenFold} {
			t.Run(fmt.Sprintf("%s/%d", name, i), func(t *testing.T) {
				tbl := table()
				if tbl.hand == nil {
					tbl.startHand()
				}
				dealt := holeCards(tbl.hand)
				guests := slices.Clone(tbl.dealtTo)
				for step := 0; !tbl.hand.Finished(); step++ {
					l, _ := tbl.hand.Legal()
					act(t, tbl, p(step, l))
				}
				shown := map[int]bool{}
				res, _ := tbl.hand.Result()
				for _, sh := range res.Shown {
					shown[sh.Seat] = true
				}
				for seat, g := range guests {
					v := tbl.buildView(g)
					if v.Table.RevealHands || v.Hand.Revealed != nil {
						t.Fatalf("revealed %v", v.Hand.Revealed)
					}
					for other, cards := range dealt {
						if other == seat || shown[other] {
							continue
						}
						for _, c := range viewCards(v) {
							if slices.Contains(cards, c) {
								t.Fatalf("seat %d sees %s of seat %d", seat, c, other)
							}
						}
					}
				}
			})
		}
	}
}

// Who left during the hand is revealed by name, even with someone else
// already in the seat.
func TestRevealOfWhoLeft(t *testing.T) {
	tbl, _ := syncTable(t, 3, actives(3)...)
	tbl.revealHands = true
	tbl.maybeStartHand()
	dealt := holeCards(tbl.hand)
	leaver := tbl.hand.View(poker.Spectator).ToAct
	if err := tbl.do(guest(leaver), Leave{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	for !tbl.hand.Finished() {
		act(t, tbl, poker.Action{Type: poker.Fold})
	}
	if tbl.seats[leaver] != nil {
		t.Fatal("still seated")
	}
	if seat, err := tbl.sit("newcomer", "Nova"); err != nil || seat != leaver {
		t.Fatalf("seat %d, %v", seat, err)
	}
	v := tbl.buildView("newcomer")
	i := slices.IndexFunc(v.Hand.Revealed, func(r RevealedHand) bool { return r.Seat == leaver })
	if i < 0 {
		t.Fatal("who left is not revealed")
	}
	r := v.Hand.Revealed[i]
	if r.Nickname != "P"+string(rune('0'+leaver)) || !r.Folded || !slices.Equal(r.HoleCards, dealt[leaver]) {
		t.Fatalf("revealed %+v", r)
	}
	if v.You.HoleCards != nil || v.Seats[leaver].HoleCards != nil {
		t.Fatal("the newcomer was given the cards of who left")
	}
}

// With everyone folded there are hands to read, as at the showdown.
func TestRevealPause(t *testing.T) {
	r := DefaultRules()
	for _, reveal := range []bool{false, true} {
		tbl, _ := syncTable(t, 3, actives(3)...)
		tbl.revealHands = reveal
		tbl.maybeStartHand()
		for !tbl.hand.Finished() {
			act(t, tbl, poker.Action{Type: poker.Fold})
		}
		want := r.FoldPause
		if reveal {
			want = r.ShowdownPause
		}
		if got := tbl.endPauseTime(); got != want {
			t.Fatalf("reveal %v: pause %s, want %s", reveal, got, want)
		}
	}
}

func TestCreateRevealTable(t *testing.T) {
	rules := DefaultRules()
	rules.PublicTables, rules.Accounts = true, true
	store := newMemStore()
	r := NewRegistry(store, rules, fixedDeck, discardLog)
	t.Cleanup(func() { r.Shutdown(context.Background()) })
	cfg := CreateConfig{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 6, RevealHands: true}

	public, onWallet := cfg, cfg
	public.Public, onWallet.Wallet = true, true
	for name, c := range map[string]CreateConfig{"public": public, "wallet": onWallet} {
		if _, err := r.Create(t.Context(), AccountPlayer(1), c); !errors.Is(err, ErrRevealNotAllowed) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(store.tables) != 0 {
		t.Fatalf("%d tables created", len(store.tables))
	}

	code, err := r.Create(t.Context(), "host", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if s, err := r.Summary(t.Context(), code, "someone"); err != nil || !s.RevealHands {
		t.Fatalf("summary %+v, %v", s, err)
	}
	cfg.RevealHands = false
	code, _ = r.Create(t.Context(), "host", cfg)
	if s, _ := r.Summary(t.Context(), code, "someone"); s.RevealHands {
		t.Fatal("option on without asking")
	}
}

// The option survives a restart, and a save between hands does not drop it.
func TestPgStoreRevealHands(t *testing.T) {
	store := NewPgStore(dbtest.Schema(t, true))
	ctx := t.Context()
	for _, reveal := range []bool{true, false} {
		nt := NewTable{Code: NewCode(), Name: "Mesa", SmallBlind: 25, BigBlind: 50, SeatCount: 6, Host: "host", RevealHands: reveal}
		if _, err := store.CreateTable(ctx, nt); err != nil {
			t.Fatal(err)
		}
		s, err := store.LoadTable(ctx, nt.Code)
		if err != nil {
			t.Fatal(err)
		}
		tbl := newTable(s, DefaultRules(), fixedDeck, store, discardLog)
		if err := store.SaveBetweenHands(ctx, tbl.snapshot()); err != nil {
			t.Fatal(err)
		}
		if s, err = store.LoadTable(ctx, nt.Code); err != nil || s.Table.RevealHands != reveal {
			t.Fatalf("stored %v, want %v (%v)", s.Table.RevealHands, reveal, err)
		}
	}
}
