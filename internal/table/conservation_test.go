package table

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// TestConservation plays many hands with random valid actions, mixed with
// sitting, leaving, rebuys, removals, timeouts and sitting back. After every
// command the chips on the table must equal the chips issued (RF-041), and
// between hands the scoreboard must sum to zero (RF-028).
func TestConservation(t *testing.T) {
	hands := 2000
	if testing.Short() {
		hands = 200
	}
	rng := rand.New(rand.NewPCG(7, 11))
	tbl, _ := syncTable(t, 6)
	tbl.shuffle = func() card.Deck { return shuffleWith(rng) }
	nextGuest := 0
	sitNew := func() {
		g := guest(100 + nextGuest)
		nextGuest++
		_, _ = tbl.sit(g, fmt.Sprintf("N%d", nextGuest))
	}
	for range 3 {
		sitNew()
	}

	for steps := 0; tbl.handSeq < int64(hands); steps++ {
		if steps > hands*200 {
			t.Fatalf("table stuck at hand %d, phase %s", tbl.handSeq, tbl.phase)
		}
		switch tbl.phase {
		case PhasePlaying:
			playStep(t, tbl, rng)
		case PhaseShowdownPause:
			checkNetZero(t, tbl)
			tbl.endPause(tbl.handSeq)
		default: // waiting: bring people in
			sitNew()
			for _, p := range tbl.seats {
				if p != nil && p.Status == StatusBusted {
					_ = tbl.do(p.Guest, Rebuy{ActionSeq: tbl.stateSeq})
				}
				if p != nil && p.Status == StatusSittingOut {
					_ = tbl.do(p.Guest, SitBack{ActionSeq: tbl.stateSeq})
				}
			}
		}
		// Seat-level commands at random moments.
		switch rng.IntN(40) {
		case 0:
			sitNew()
		case 1:
			if p := randomSeated(tbl, rng); p != nil {
				_ = tbl.do(p.Guest, Leave{ActionSeq: tbl.stateSeq})
			}
		case 2:
			if p := randomSeated(tbl, rng); p != nil {
				_ = tbl.do(tbl.host, RemovePlayer{ActionSeq: tbl.stateSeq, Seat: p.Seat})
			}
		case 3, 4:
			if p := randomSeated(tbl, rng); p != nil {
				_ = tbl.do(p.Guest, Rebuy{ActionSeq: tbl.stateSeq})
				_ = tbl.do(p.Guest, SitBack{ActionSeq: tbl.stateSeq})
			}
		case 5:
			if p := randomSeated(tbl, rng); p != nil {
				_, _ = tbl.sit(p.Guest, "again") // already seated: no new stack
			}
		}
		checkChips(t, tbl)
	}
	// Close at the end: every stack goes back as a cash-out.
	if err := tbl.do(tbl.host, CloseTable{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	checkChips(t, tbl)
	checkNetZero(t, tbl)
}

// playStep makes the player to act do something valid, or lets their time
// run out, or folds for a player who is leaving.
func playStep(t *testing.T, tbl *Table, rng *rand.Rand) {
	t.Helper()
	l, ok := tbl.hand.Legal()
	if !ok {
		t.Fatalf("hand %d running with no one to act", tbl.handSeq)
	}
	p := tbl.seats[l.Seat]
	if p.leaveAfterHand { // the fold queued by startTurn; run it here
		tbl.autoAct(poker.Action{Type: poker.Fold})
		return
	}
	if rng.IntN(15) == 0 {
		tbl.onReserveTimer(tbl.clock, tbl.clock.turnSeq)
		return
	}
	a := poker.Action{Type: l.Types[rng.IntN(len(l.Types))]}
	if a.Type == poker.Bet || a.Type == poker.Raise {
		a.Amount = l.MinTo + rng.Int64N(l.MaxTo-l.MinTo+1)
	}
	if a.Type == poker.Fold && rng.IntN(3) > 0 {
		a = callDown(0, l) // fewer folds, more showdowns
	}
	if err := tbl.do(p.Guest, PlayerAction{ActionSeq: tbl.stateSeq, Action: a}); err != nil {
		t.Fatalf("valid action %v refused: %v", a, err)
	}
}

func randomSeated(tbl *Table, rng *rand.Rand) *Player {
	var seated []*Player
	for _, p := range tbl.seats {
		if p != nil && p.Guest != tbl.host {
			seated = append(seated, p)
		}
	}
	if len(seated) == 0 {
		return nil
	}
	return seated[rng.IntN(len(seated))]
}

// checkChips verifies Σ stacks + pot = Σ buy_in − Σ cash_out, with live
// stacks from the engine while a hand runs.
func checkChips(t *testing.T, tbl *Table) {
	t.Helper()
	var stacks []int64
	var pot int64
	live := map[int]int64{}
	if tbl.phase == PhasePlaying {
		v := tbl.hand.View(poker.Spectator)
		pot = v.PotTotal
		for _, ps := range v.Players {
			live[ps.Seat] = ps.Stack
		}
	}
	for s, p := range tbl.seats {
		if p == nil {
			continue
		}
		if p.Stack < 0 {
			t.Fatalf("negative stack %d", p.Stack)
		}
		if st, ok := live[s]; ok && tbl.dealt[s] {
			stacks = append(stacks, st)
		} else {
			stacks = append(stacks, p.Stack)
		}
	}
	if err := checkConservation(stacks, pot, tbl.ledger); err != nil {
		t.Fatalf("hand %d phase %s: %v", tbl.handSeq, tbl.phase, err)
	}
}

func checkNetZero(t *testing.T, tbl *Table) {
	t.Helper()
	var sum int64
	for _, r := range tbl.scoreboard() {
		sum += r.Net
	}
	if sum != 0 {
		t.Fatalf("hand %d: scoreboard sums to %d", tbl.handSeq, sum)
	}
}

func shuffleWith(rng *rand.Rand) card.Deck {
	d := fixedDeck()
	rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	return d
}
