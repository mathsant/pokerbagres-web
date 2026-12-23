package table

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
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

// TestConservationWithBots: like TestConservation, with bots coming and going,
// level changes, people waiting for their seats, automatic stacks for busted
// bots and timeouts (spec 003, RF-015).
func TestConservationWithBots(t *testing.T) {
	hands := 2000
	if testing.Short() {
		hands = 200
	}
	rng := rand.New(rand.NewPCG(3, 5))
	tbl, _ := syncTable(t, 6)
	tbl.shuffle = func() card.Deck { return shuffleWith(rng) }
	tbl.botRand = rand.New(rand.NewPCG(9, 9))
	tbl.decide = func(poker.PlayerView, bot.Level, *rand.Rand) poker.Action { return poker.Action{} } // never applied
	levels := []bot.Level{bot.Easy, bot.Medium, bot.Hard}
	host := func(c Command) { _ = tbl.do(tbl.host, withSeq(c, tbl.stateSeq)) }
	nextGuest := 0
	sitNew := func() {
		nextGuest++
		_, _ = tbl.sit(guest(100+nextGuest), fmt.Sprintf("N%d", nextGuest))
	}
	randomSeat := func() int { return rng.IntN(len(tbl.seats)) }
	sitNew()
	for range 3 {
		host(AddBot{Seat: slices.Index(tbl.seats, nil), Level: levels[rng.IntN(3)]})
	}

	sawWaiting := false
	for steps := 0; tbl.handSeq < int64(hands); steps++ {
		if steps > hands*200 {
			t.Fatalf("table stuck at hand %d, phase %s", tbl.handSeq, tbl.phase)
		}
		switch tbl.phase {
		case PhasePlaying:
			l, _ := tbl.hand.Legal()
			if p := tbl.seats[l.Seat]; p.isBot() {
				a := randomAction(l, rng)
				if rng.IntN(20) == 0 {
					tbl.onReserveTimer(tbl.clock, tbl.clock.turnSeq) // a stuck bot
				} else {
					tbl.onBotAction(tbl.clock, tbl.clock.turnSeq, a)
				}
			} else {
				playStep(t, tbl, rng)
			}
		case PhaseShowdownPause:
			for _, p := range tbl.seats {
				if p != nil && p.isBot() && (p.Status != StatusActive || p.Stack == 0) {
					t.Fatalf("bot after the hand: %+v", p)
				}
			}
			checkNetZero(t, tbl)
			tbl.endPause(tbl.handSeq)
		default:
			sitNew()
			for _, p := range tbl.seats {
				if p != nil && !p.isBot() {
					_ = tbl.do(p.Guest, Rebuy{ActionSeq: tbl.stateSeq})
					_ = tbl.do(p.Guest, SitBack{ActionSeq: tbl.stateSeq})
				}
			}
		}
		switch rng.IntN(30) {
		case 0:
			host(AddBot{Seat: randomSeat(), Level: levels[rng.IntN(3)]})
		case 1:
			host(SetBotLevel{Seat: randomSeat(), Level: levels[rng.IntN(3)]})
		case 2:
			host(RemoveBot{Seat: randomSeat()})
		case 3:
			host(KeepBot{Seat: randomSeat()})
		case 4:
			sitNew() // may wait for a bot's seat
		case 5:
			if p := randomSeated(tbl, rng); p != nil && !p.isBot() {
				_ = tbl.do(p.Guest, Leave{ActionSeq: tbl.stateSeq})
			}
		case 6:
			if len(tbl.waiting) > 0 {
				_ = tbl.do(tbl.waiting[rng.IntN(len(tbl.waiting))].Guest, Leave{ActionSeq: tbl.stateSeq})
			}
		}
		checkChips(t, tbl)
		sawWaiting = sawWaiting || len(tbl.waiting) > 0
		for _, w := range tbl.waiting {
			if w.Stack != 0 || w.Seat != -1 || w.Status != StatusWaiting {
				t.Fatalf("waiting person = %+v", w)
			}
		}
	}
	if !sawWaiting || botRebuys(tbl) == 0 {
		t.Fatalf("cases not reached: waiting %v, bot rebuys %d", sawWaiting, botRebuys(tbl))
	}
	if err := tbl.do(tbl.host, CloseTable{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	checkChips(t, tbl)
	checkNetZero(t, tbl)
}

func randomAction(l poker.LegalActions, rng *rand.Rand) poker.Action {
	a := poker.Action{Type: l.Types[rng.IntN(len(l.Types))]}
	if a.Type == poker.Bet || a.Type == poker.Raise {
		a.Amount = l.MinTo + rng.Int64N(l.MaxTo-l.MinTo+1)
	}
	return a
}

// botRebuys counts the automatic stacks: bot buy-ins beyond the first.
func botRebuys(tbl *Table) int {
	seen := map[account.GuestID]bool{}
	n := 0
	for _, e := range tbl.ledger {
		if e.Kind != BuyIn || !strings.HasPrefix(string(e.Guest), "bot:") {
			continue
		}
		if seen[e.Guest] {
			n++
		}
		seen[e.Guest] = true
	}
	return n
}

// TestConservationPublic: a public table where people lose their seats at any
// moment and everyone is gone in the end (spec 005, RF-027).
func TestConservationPublic(t *testing.T) {
	hands := 1000
	if testing.Short() {
		hands = 200
	}
	rng := rand.New(rand.NewPCG(13, 17))
	tbl := syncPublicTable(t, 6)
	tbl.shuffle = func() card.Deck { return shuffleWith(rng) }
	nextGuest, lost := 0, 0
	sitNew := func() {
		nextGuest++
		_, _ = tbl.sit(guest(100+nextGuest), fmt.Sprintf("N%d", nextGuest))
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
		default:
			sitNew()
			for _, p := range tbl.seats {
				if p != nil && p.Status != StatusActive && rng.IntN(2) == 0 {
					tbl.loseSeat(p)
					lost++
				}
			}
		}
		switch rng.IntN(20) {
		case 0:
			sitNew()
		case 1:
			if p := tbl.seats[rng.IntN(len(tbl.seats))]; p != nil {
				tbl.loseSeat(p)
				lost++
			}
		}
		checkChips(t, tbl)
	}
	if lost == 0 {
		t.Fatal("no one lost a seat")
	}
	tbl.closeTable()
	checkChips(t, tbl)
	checkNetZero(t, tbl)
}
