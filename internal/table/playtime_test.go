package table

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

func wins(tbl *Table) []int {
	out := make([]int, len(tbl.seats))
	for s, p := range tbl.seats {
		if p != nil {
			out[s] = p.HandsWon
		}
	}
	return out
}

// The dealer is seat 0, so the cards go to seats 1, 2 and 0, twice, and then
// to the board.
func TestHandsWon(t *testing.T) {
	fold, allIn := poker.Action{Type: poker.Fold}, poker.Action{Type: poker.AllIn}
	board := []string{"Kd", "Qs", "9h", "4s", "Jh"}
	tests := []struct {
		name   string
		cards  []string
		stacks []int64
		action poker.Action
		refund bool
		want   []int
	}{
		{"everyone folds", nil, []int64{5000, 5000, 5000}, fold, true, []int{0, 0, 1}},
		{"split pot", []string{"2c", "2d", "3c", "4c", "4d", "5c", "As", "Ks", "Qs", "Js", "Ts"}, []int64{5000, 5000, 5000}, allIn, false, []int{1, 1, 1}},
		{"side pot and a bet given back", append([]string{"3c", "Qc", "As", "8d", "2d", "Ah"}, board...), []int64{1000, 8000, 5000}, allIn, true, []int{1, 0, 1}},
		{"main and side pot count once", append([]string{"As", "Qc", "3c", "Ah", "2d", "8d"}, board...), []int64{1000, 5000, 5000}, allIn, false, []int{0, 1, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tbl, store := syncTable(t, 3, actives(3)...)
			if tt.cards != nil {
				tbl.shuffle = deckFrom(t, tt.cards...)
			}
			for i, s := range tt.stacks {
				tbl.seats[i].Stack = s
			}
			tbl.maybeStartHand()
			for tbl.phase == PhasePlaying {
				a := tt.action
				if l, _ := tbl.hand.Legal(); !slices.Contains(l.Types, a.Type) {
					a.Type = poker.Call
				}
				act(t, tbl, a)
			}
			if r, _ := tbl.hand.Result(); (r.Refund != nil) != tt.refund {
				t.Fatalf("refund = %+v", r.Refund)
			}
			if got := wins(tbl); !slices.Equal(got, tt.want) {
				t.Fatalf("hands won = %v, want %v", got, tt.want)
			}
			for i, p := range store.lastSave().Players {
				if p.HandsWon != tt.want[i] {
					t.Errorf("saved %d for seat %d", p.HandsWon, i)
				}
			}
			for _, r := range tbl.scoreboard() {
				if want := tt.want[r.Nickname[1]-'0']; r.HandsWon != want {
					t.Errorf("%s has %d on the scoreboard, want %d", r.Nickname, r.HandsWon, want)
				}
			}
		})
	}
}

func TestPlayTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 3)
		sit(t, tbl, guest(0), "Ana")
		connect(t, tbl, guest(0)) // or the table closes for being idle
		wait(time.Hour)
		if p := see(tbl, guest(0)).Table.PlayTime; p != (PlayTime{Counted: true}) {
			t.Fatalf("before the first hand: %+v", p)
		}
		sit(t, tbl, guest(1), "Bia")
		wait(90 * time.Second) // hands go on, or wait for people: it does not stop
		if p := see(tbl, guest(0)).Table.PlayTime; p != (PlayTime{Counted: true, Elapsed: 90 * time.Second, Running: true}) {
			t.Fatalf("playing: %+v", p)
		}
	})
}

// The clock of a tournament stops with its last hand, still on the table.
func TestPlayTimeEndsWithTheTournament(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deck := deckFrom(t, "2c", "As", "7d", "Ah", "Kd", "Qs", "9h", "4s", "Jh")
		tbl, _ := tourneyTable(t, tournamentSnapshot(2), deck)
		wait(10*time.Second + 500*time.Millisecond)
		before := see(tbl, seatAcct(0))
		if p := before.Table.PlayTime; !p.Running || p.Elapsed <= 0 {
			t.Fatalf("playing: %+v", p)
		}
		allIn(t, tbl)
		wait(time.Second)
		v := see(tbl, seatAcct(0))
		if v.Table.Phase != PhaseShowdownPause || v.Table.PlayTime.Running || v.Table.PlayTime.Elapsed != before.Table.PlayTime.Elapsed {
			t.Fatalf("after the end: %s %+v, was %+v", v.Table.Phase, v.Table.PlayTime, before.Table.PlayTime)
		}
		st := v.Tournament.Standings
		if st[0].Position != 1 || st[0].HandsWon != 1 || st[1].HandsWon != 0 {
			t.Errorf("standings = %+v", st)
		}
	})
}

func TestPlayTimeEndsWithTheMatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := startedMatch(t, fixedDeck, 2)
		wait(time.Second)
		allIn(t, tbl)
		on(tbl, func() {
			if !tbl.match.finished { // a split pot: whoever it is, end it here
				for _, p := range tbl.seats {
					if !tbl.match.finished {
						tbl.eliminate(p, OutLeft)
					}
				}
			}
		})
		first := see(tbl, guest(0)).Table.PlayTime
		wait(time.Second)
		if p := see(tbl, guest(0)).Table.PlayTime; p.Running || p != first || !p.Counted {
			t.Fatalf("after the end: %+v, was %+v", p, first)
		}
	})
}

// A table that had played before the columns existed shows neither, even
// after more hands, because part of the game is not known.
func TestUncountedTable(t *testing.T) {
	store := newMemStore()
	s := Snapshot{Table: TableRecord{
		ID: 1, Code: "OLDTABLE", SmallBlind: 25, BigBlind: 50, SeatCount: 2, Status: TableOpen, HandSeq: 7,
	}}
	for i, n := range []string{"Ana", "Bia"} {
		s.Players = append(s.Players, PlayerRecord{Guest: guest(i), Nickname: n, NicknameKey: n, Seat: i, Stack: 5000, Status: StatusActive})
		s.Ledger = append(s.Ledger, LedgerEntry{Seq: int64(i + 1), Guest: guest(i), Kind: BuyIn, Amount: 5000})
	}
	store.tables["OLDTABLE"] = &Snapshot{Table: s.Table}
	tbl := newTable(s, DefaultRules(), fixedDeck, store, discardLog)
	close(tbl.done)
	t.Cleanup(tbl.stopTimers)
	tbl.maybeStartHand()
	act(t, tbl, poker.Action{Type: poker.Fold})
	v := tbl.buildView(guest(0))
	if v.Table.PlayTime != (PlayTime{}) || v.Scoreboard[0].HandsWon != NotCounted || v.Scoreboard[1].HandsWon != NotCounted {
		t.Fatalf("play time %+v, scoreboard %+v", v.Table.PlayTime, v.Scoreboard)
	}
	if !store.lastSave().Table.FirstHandAt.IsZero() {
		t.Fatal("it started to count halfway")
	}
}

// Killing the server in the first hand, and again in the third, loses neither
// the time nor a hand that ended, and counts none twice.
func TestPlayTimeAndHandsWonSurviveCrash(t *testing.T) {
	pool := dbtest.Schema(t, true)
	ctx := context.Background()
	reg := NewRegistry(NewPgStore(pool), DefaultRules(), CryptoShuffle, discardLog)
	code, err := reg.Create(ctx, guest(1), CreateConfig{Name: "Noite", SmallBlind: 25, BigBlind: 50, Seats: 2})
	if err != nil {
		t.Fatal(err)
	}
	tbl, _ := reg.Get(ctx, code)
	restart := func() {
		t.Helper()
		tbl.Kill()
		reg = NewRegistry(NewPgStore(pool), DefaultRules(), CryptoShuffle, discardLog)
		if err := reg.Load(ctx); err != nil {
			t.Fatal(err)
		}
		if tbl, err = reg.Get(ctx, code); err != nil {
			t.Fatal(err)
		}
	}
	startedAt := func() (at time.Time) {
		on(tbl, func() { at = tbl.firstHandAt })
		return at.Truncate(time.Microsecond) // as Postgres keeps it
	}
	sit(t, tbl, guest(1), "Ana")
	sit(t, tbl, guest(2), "Bia")
	first := startedAt()
	if first.IsZero() {
		t.Fatal("the first hand did not start the clock")
	}
	restart()
	if got := startedAt(); !got.Equal(first) {
		t.Fatalf("after a crash in the first hand: %v, want %v", got, first)
	}

	want := map[string]int{}
	for range 2 {
		on(tbl, func() {
			l, _ := tbl.hand.Legal()
			want[tbl.seats[1-l.Seat].Nickname]++
			tbl.autoAct(poker.Action{Type: poker.Fold})
			tbl.endPause(tbl.handSeq)
		})
	}
	restart() // the third hand is running
	check := func(rows []ScoreRow) {
		t.Helper()
		if len(rows) != 2 {
			t.Fatalf("scoreboard %+v", rows)
		}
		for _, r := range rows {
			if r.HandsWon != want[r.Nickname] {
				t.Errorf("%s has %d hands, want %d", r.Nickname, r.HandsWon, want[r.Nickname])
			}
		}
	}
	check(see(tbl, guest(1)).Scoreboard)
	if got := startedAt(); !got.Equal(first) {
		t.Fatalf("after the second crash: %v, want %v", got, first)
	}
	closeNow(t, tbl)
	defer reg.Shutdown(ctx)
	s, err := reg.Summary(ctx, code, "")
	if err != nil {
		t.Fatal(err)
	}
	check(s.Scoreboard)
}
