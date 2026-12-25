package table

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

func parseCards(t *testing.T, short ...string) []card.Card {
	t.Helper()
	var out []card.Card
	for _, s := range short {
		c, err := card.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	return out
}

// endedHand is the public view of a hand of guests 0, 1, … where hands[i] is
// what guest i showed. The best one takes a pot of amount.
func endedHand(t *testing.T, amount int64, board []string, hands ...[]string) poker.PlayerView {
	t.Helper()
	b := parseCards(t, board...)
	r := &poker.HandResult{Pots: []poker.PotResult{{Amount: amount}}}
	best := 0
	for i, h := range hands {
		hole := parseCards(t, h...)
		r.Shown = append(r.Shown, poker.ShownHand{Seat: i, HoleCards: hole, Rank: eval.Evaluate(append(slices.Clone(hole), b...))})
		if eval.Compare(r.Shown[i].Rank, r.Shown[best].Rank) > 0 {
			best = i
		}
	}
	for i, sh := range r.Shown {
		if eval.Compare(sh.Rank, r.Shown[best].Rank) == 0 {
			r.Pots[0].Winners = append(r.Pots[0].Winners, poker.Award{Seat: i, Rank: &sh.Rank})
		}
	}
	return poker.PlayerView{Board: b, Result: r}
}

var recapSeats = []account.GuestID{guest(0), guest(1), guest(2)}

// closedNight is a closed table of n people with the stats of the night.
func closedNight(t *testing.T, n int, night *NightStats) *Table {
	t.Helper()
	tbl, _ := syncTable(t, 6, actives(n)...)
	tbl.night = night
	tbl.rules.RecapMinHands = 1
	return tbl
}

func awardOf(r *Recap, kind AwardKind) *Award {
	if r == nil {
		return nil
	}
	for i := range r.Awards {
		if r.Awards[i].Kind == kind {
			return &r.Awards[i]
		}
	}
	return nil
}

func names(a *Award) []string {
	if a == nil {
		return nil
	}
	var out []string
	for _, p := range a.Players {
		out = append(out, p.Nickname)
	}
	return out
}

func TestRecapScoreboardAwards(t *testing.T) {
	tests := []struct {
		name                 string
		stacks               []int64 // everyone brought 5000
		rebuys               []int
		shark, catfish, atms []string
		net, rebought        int64
	}{
		{"one of each", []int64{9000, 1000, 5000}, []int{0, 1, 0}, []string{"P0"}, []string{"P1"}, []string{"P1"}, 4000, 1},
		{"ties share", []int64{7000, 7000, 1000}, []int{2, 0, 2}, []string{"P1"}, []string{"P2"}, []string{"P0", "P2"}, 2000, 2},
		{"tie on top", []int64{6000, 6000, 3000}, nil, []string{"P0", "P1"}, []string{"P2"}, nil, 1000, 0},
		{"nobody moved", []int64{5000, 5000, 5000}, nil, nil, nil, nil, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tbl := closedNight(t, 3, &NightStats{Hands: 1})
			for i, s := range tt.stacks {
				tbl.seats[i].Stack = s
				for k := 0; tt.rebuys != nil && k < tt.rebuys[i]; k++ {
					tbl.addEntry(guest(i), BuyIn, 5000)
				}
			}
			tbl.settleClose()
			r := tbl.recap()
			if got := names(awardOf(r, AwardShark)); !slices.Equal(got, tt.shark) {
				t.Errorf("shark %v, want %v", got, tt.shark)
			}
			if got := names(awardOf(r, AwardCatfish)); !slices.Equal(got, tt.catfish) {
				t.Errorf("catfish %v, want %v", got, tt.catfish)
			}
			if got := names(awardOf(r, AwardATM)); !slices.Equal(got, tt.atms) {
				t.Errorf("atm %v, want %v", got, tt.atms)
			}
			if a := awardOf(r, AwardShark); a != nil && a.Value != tt.net {
				t.Errorf("shark value %d, want %d", a.Value, tt.net)
			}
			if a := awardOf(r, AwardATM); a != nil && a.Value != tt.rebought {
				t.Errorf("atm value %d, want %d", a.Value, tt.rebought)
			}
		})
	}
}

func TestRecapHandAwards(t *testing.T) {
	n := &NightStats{}
	board := []string{"Ks", "7d", "7c", "2h", "As"}
	// Kings full loses to four sevens.
	n.record(endedHand(t, 4000, board, []string{"Kh", "Kd"}, []string{"7h", "7s"}, []string{"3c", "4c"}), recapSeats)
	// A bigger pot, with a weaker loser: only the pot changes.
	n.record(endedHand(t, 9000, []string{"2s", "5d", "9c", "Jh", "Qs"}, []string{"Ah", "Ad"}, []string{"Kc", "Kd"}), recapSeats)
	// The same amount and the same losing hand again: the first ones stay.
	n.record(endedHand(t, 9000, board, []string{"7h", "7s"}, []string{"3c", "4c"}, []string{"Kh", "Kc"}), recapSeats)

	tbl := closedNight(t, 3, n)
	tbl.settleClose()
	r := tbl.recap()
	pot := awardOf(r, AwardBiggestPot)
	if pot == nil || pot.Value != 9000 || !slices.Equal(names(pot), []string{"P0"}) || pot.Players[0].Rank.Category != eval.OnePair {
		t.Fatalf("biggest pot %+v", pot)
	}
	beat := awardOf(r, AwardBadBeat)
	if beat == nil || !slices.Equal(names(beat), []string{"P0"}) || beat.Players[0].Rank.Category != eval.FullHouse {
		t.Fatalf("bad beat %+v", beat)
	}
	if len(beat.BeatenBy) != 1 || beat.BeatenBy[0].Nickname != "P1" || beat.BeatenBy[0].Rank.Category != eval.FourOfAKind {
		t.Fatalf("beaten by %+v", beat.BeatenBy)
	}
	if !slices.Equal(beat.Board, parseCards(t, board...)) || !slices.Equal(beat.Players[0].HoleCards, parseCards(t, "Kh", "Kd")) {
		t.Fatalf("cards %v %v", beat.Board, beat.Players[0].HoleCards)
	}
	if r.Hands != 3 {
		t.Fatalf("%d hands", r.Hands)
	}
}

func TestRecapPots(t *testing.T) {
	t.Run("split", func(t *testing.T) {
		n := &NightStats{}
		// The board plays for both.
		n.record(endedHand(t, 1000, []string{"As", "Ks", "Qs", "Js", "Ts"}, []string{"2h", "3h"}, []string{"2d", "3d"}), recapSeats)
		if len(n.BiggestPot.Winners) != 2 || n.BadBeat != nil {
			t.Fatalf("%+v", n)
		}
	})
	t.Run("side pot: whoever takes a part did not lose", func(t *testing.T) {
		v := endedHand(t, 300, []string{"2s", "5d", "9c", "Jh", "Qs"}, []string{"Ah", "Ad"}, []string{"Kc", "Kd"}, []string{"3h", "4h"})
		v.Result.Pots = append(v.Result.Pots, poker.PotResult{Amount: 200, Winners: []poker.Award{{Seat: 1}}})
		n := &NightStats{}
		n.record(v, recapSeats)
		if n.BiggestPot.Amount != 500 || len(n.BiggestPot.Winners) != 2 || n.BadBeat.Loser.Player != guest(2) {
			t.Fatalf("pot %+v, beat %+v", n.BiggestPot, n.BadBeat)
		}
	})
}

// playHand plays the running hand with p.
func playHand(t *testing.T, tbl *Table, p policy) {
	t.Helper()
	for step := 0; tbl.phase == PhasePlaying; step++ {
		l, _ := tbl.hand.Legal()
		act(t, tbl, p(step, l))
	}
}

// The stats only ever hold cards that the showdown opened, whether or not the
// table reveals the hands of who folded.
func TestNightStatsLeak(t *testing.T) {
	for _, reveal := range []bool{false, true} {
		for i, p := range []policy{callDown, foldSome, everyoneFolds, shoveThenCallThenFold} {
			t.Run(fmt.Sprintf("reveal %v/%d", reveal, i), func(t *testing.T) {
				tbl, store := syncTable(t, 6, actives(6)...)
				tbl.revealHands, tbl.night, tbl.rules.RecapMinHands = reveal, &NightStats{}, 1
				tbl.shuffle = CryptoShuffle
				tbl.maybeStartHand()
				dealt := holeCards(tbl.hand)
				playHand(t, tbl, p)
				res, _ := tbl.hand.Result()
				shown := map[int]bool{}
				for _, sh := range res.Shown {
					shown[sh.Seat] = true
				}
				board := tbl.hand.View(poker.Spectator).Board
				stored, err := json.Marshal(store.lastSave().Night)
				if err != nil {
					t.Fatal(err)
				}
				tbl.settleClose()
				recap := fmt.Sprintf("%+v", tbl.recap())
				for _, a := range tbl.recap().Awards {
					recap += fmt.Sprint(a.Board)
					for _, pl := range slices.Concat(a.Players, a.BeatenBy) {
						recap += fmt.Sprint(pl.HoleCards)
						if pl.Rank != nil {
							recap += fmt.Sprint(pl.Rank.Cards)
						}
					}
				}
				for seat, cards := range dealt {
					for _, c := range cards {
						if shown[seat] || slices.Contains(board, c) {
							continue
						}
						if containsCard(string(stored), c) || containsCard(recap, c) {
							t.Fatalf("%s of seat %d leaks:\n%s\n%s", c, seat, stored, recap)
						}
					}
				}
			})
		}
	}
}

func TestAllInCountsOncePerHand(t *testing.T) {
	tbl, _ := syncTable(t, 6, actives(3)...)
	tbl.night = &NightStats{}
	tbl.maybeStartHand()
	var shoved []account.GuestID
	playHand(t, tbl, func(step int, l poker.LegalActions) poker.Action {
		if step < 2 {
			shoved = append(shoved, tbl.dealtTo[l.Seat])
		}
		return shoveThenCallThenFold(step, l)
	})
	if len(tbl.night.AllIns) != 2 || tbl.night.AllIns[shoved[0]] != 1 || tbl.night.AllIns[shoved[1]] != 1 {
		t.Fatalf("all-ins %v, want one for each of %v", tbl.night.AllIns, shoved)
	}

	// The last chips went in as a blind: no all-in.
	blind, _ := syncTable(t, 6, actives(3)...)
	blind.night = &NightStats{}
	blind.seats[2].Stack = 50 // the big blind
	blind.maybeStartHand()
	playHand(t, blind, everyoneFolds)
	if len(blind.night.AllIns) != 0 {
		t.Fatalf("all-ins %v", blind.night.AllIns)
	}
}

func TestRecapWhenItComes(t *testing.T) {
	t.Run("only once closed, and from the minimum", func(t *testing.T) {
		tbl := closedNight(t, 3, &NightStats{Hands: 10})
		tbl.rules.RecapMinHands = 10
		if tbl.recap() != nil {
			t.Fatal("an open table has a recap")
		}
		tbl.settleClose()
		if tbl.recap() == nil {
			t.Fatal("no recap")
		}
		tbl.night.Hands = 9
		if tbl.recap() != nil {
			t.Fatal("a recap below the minimum")
		}
	})
	t.Run("a table from before has none", func(t *testing.T) {
		tbl, _ := syncTable(t, 6, actives(3)...)
		tbl.rules.RecapMinHands = 1
		tbl.maybeStartHand()
		playHand(t, tbl, everyoneFolds)
		tbl.settleClose()
		if tbl.night != nil || tbl.recap() != nil {
			t.Fatal("a table with no record of the night has a recap")
		}
	})
	t.Run("an annulled hand does not count", func(t *testing.T) {
		tbl := closedNight(t, 3, &NightStats{})
		tbl.maybeStartHand()
		tbl.closeTable()
		if tbl.night.Hands != 0 || tbl.recap() != nil {
			t.Fatalf("%d hands", tbl.night.Hands)
		}
	})
	t.Run("only private tables keep the night", func(t *testing.T) {
		r := newPublicRegistry(t, newMemStore())
		private := publicCfg("")
		private.Public = false
		if mustCreate(t, r, guest(1), private).night == nil {
			t.Fatal("a private table does not keep the night")
		}
		if mustCreate(t, r, guest(2), publicCfg("a")).night != nil {
			t.Fatal("a public table keeps the night")
		}
	})
}

func TestRecapBotsAndDeletedAccounts(t *testing.T) {
	tbl := closedNight(t, 3, &NightStats{Hands: 1, AllIns: map[account.GuestID]int{guest(0): 2, guest(1): 2, guest(2): 1}})
	makeBot(t, tbl, 0, "easy")
	tbl.seats[1].anonymized = true
	tbl.settleClose()
	a := awardOf(tbl.recap(), AwardAllInKing)
	if a == nil || a.Value != 2 || len(a.Players) != 2 {
		t.Fatalf("%+v", a)
	}
	if !a.Players[0].IsBot || a.Players[0].Nickname != "P0" {
		t.Errorf("bot %+v", a.Players[0])
	}
	if !a.Players[1].Deleted || a.Players[1].Nickname != "" {
		t.Errorf("deleted account %+v", a.Players[1])
	}
}

// A crash in the middle of the night, on Postgres, changes nothing: the recap
// is the one of the same night with no crash (spec 015, RF-014).
func TestRecapSurvivesCrash(t *testing.T) {
	pool := dbtest.Schema(t, true)
	night := func(crash bool) *Recap {
		ctx := context.Background()
		rules := DefaultRules()
		rules.RecapMinHands = 4
		reg := NewRegistry(NewPgStore(pool), rules, fixedDeck, discardLog)
		code, err := reg.Create(ctx, guest(1), CreateConfig{Name: "Noite", SmallBlind: 25, BigBlind: 50, Seats: 2})
		if err != nil {
			t.Fatal(err)
		}
		tbl, _ := reg.Get(ctx, code)
		sit(t, tbl, guest(1), "Ana")
		sit(t, tbl, guest(2), "Bia")
		for hand := int64(1); hand <= 4; hand++ {
			if crash && hand == 3 {
				// Hand 3 is running: it is annulled, and played again.
				tbl.Kill()
				reg = NewRegistry(NewPgStore(pool), rules, fixedDeck, discardLog)
				if err := reg.Load(ctx); err != nil {
					t.Fatal(err)
				}
				if tbl, err = reg.Get(ctx, code); err != nil {
					t.Fatal(err)
				}
			}
			policies := []policy{callDown, everyoneFolds, shoveThenCallThenFold, everyoneFolds}
			if err := tbl.exec(ctx, func() error {
				for step := 0; tbl.phase == PhasePlaying; step++ {
					l, _ := tbl.hand.Legal()
					a := PlayerAction{ActionSeq: tbl.stateSeq, Action: policies[hand-1](step, l)}
					if err := tbl.doAction(tbl.seats[l.Seat], a); err != nil {
						return err
					}
				}
				for _, p := range tbl.seats {
					if p.Status == StatusBusted {
						if err := tbl.doRebuy(p); err != nil {
							return err
						}
					}
				}
				tbl.endPause(tbl.handSeq)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		}
		closeNow(t, tbl)
		defer reg.Shutdown(ctx)
		s, err := reg.Summary(ctx, code, "")
		if err != nil {
			t.Fatal(err)
		}
		return s.Recap
	}
	want, got := night(false), night(true)
	if want == nil || got == nil || want.Hands != 4 || got.StartedAt.IsZero() {
		t.Fatalf("recaps %+v and %+v", want, got)
	}
	a, _ := json.Marshal(want.Awards)
	b, _ := json.Marshal(got.Awards)
	if string(a) != string(b) || got.Hands != 4 {
		t.Fatalf("after a crash:\n%s\nwant:\n%s", b, a)
	}
	if awardOf(want, AwardBiggestPot) == nil || awardOf(want, AwardAllInKing) == nil {
		t.Fatalf("awards %s", a)
	}
}
