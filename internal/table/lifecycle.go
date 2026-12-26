package table

import (
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// handStats is what the table tracks about the running hand, per player.
type handStats struct {
	timedOut    map[account.GuestID]bool // the clock ran out at least once
	actedInTime map[account.GuestID]bool // acted before the clock ran out
}

// canPlay reports whether p is dealt into the next hand (data-model, "Aptos").
func (t *Table) canPlay(p *Player) bool {
	if p == nil || p.Seat < 0 || p.Stack <= 0 || p.unconfirmed {
		return false
	}
	// Who is away from a tournament or match still gets cards and pays blinds.
	_, awayPlays := t.awayTime()
	return p.Status == StatusActive || awayPlays && p.Status == StatusSittingOut
}

// maybeStartHand starts a hand when none is running and at least two players
// can play (RF-012), one of them a person: bots never play alone (spec 003,
// RF-024). Otherwise the table waits.
func (t *Table) maybeStartHand() {
	if t.status != TableOpen || t.phase != PhaseWaiting || t.unsaved || t.closing {
		return
	}
	if t.tour != nil && !t.tournamentReady() {
		return
	}
	if t.noRebuy && !t.matchReady() {
		return
	}
	if !t.enoughPlayers() {
		return
	}
	t.startHand()
}

func (t *Table) enoughPlayers() bool {
	n, people := 0, 0
	for _, p := range t.seats {
		if t.canPlay(p) {
			n++
			if !p.isBot() {
				people++
			}
		}
	}
	return n >= 2 && people > 0
}

// nextDealer is the first seat after the previous dealer, to the left,
// whose player can play (RF-013).
func (t *Table) nextDealer() int {
	for k := 1; k <= t.seatCount; k++ {
		s := (t.dealerSeat + k + t.seatCount) % t.seatCount
		if t.canPlay(t.seats[s]) {
			return s
		}
	}
	return -1
}

func (t *Table) startHand() {
	stacks := make([]int64, t.seatCount)
	t.dealt = make([]bool, t.seatCount)
	t.dealtTo = make([]account.GuestID, t.seatCount)
	for s, p := range t.seats {
		if t.canPlay(p) {
			stacks[s] = p.Stack
			t.dealt[s], t.dealtTo[s] = true, p.Guest
			p.Played = true
		}
	}
	dealer := t.nextDealer()
	h, err := poker.NewHand(poker.HandConfig{
		Stacks: stacks, Dealer: dealer, SmallBlind: t.smallBlind, BigBlind: t.bigBlind, Deck: t.shuffle(),
	})
	if err != nil {
		// Cannot happen with the checks above; keep waiting rather than crash.
		t.log.Error("start hand", "hand_seq", t.handSeq, "error", err)
		t.dealt = nil
		return
	}
	t.hand, t.dealerSeat = h, dealer
	t.startStacks, t.boardSeen = stacks, 0
	t.handSeq++
	t.phase = PhasePlaying
	t.handStats = handStats{timedOut: map[account.GuestID]bool{}, actedInTime: map[account.GuestID]bool{}}
	t.clock = newActionClock(t.rules.ReserveTime)
	t.log.Info("hand started", "hand_seq", t.handSeq)
	t.startPlayTime()
	if t.hand.Finished() {
		t.endHand()
		return
	}
	t.startTurn(true)
	t.changed()
}

// boardCards is how many board cards the running hand has.
func (t *Table) boardCards() int {
	return len(t.hand.View(poker.Spectator).Board)
}

// afterAction moves the table on after the engine accepted an action: next
// turn, or the end of the hand. It publishes the new state.
func (t *Table) afterAction() {
	t.clock.stop()
	if t.hand.Finished() {
		t.endHand()
		return
	}
	n := t.boardCards()
	newCards := n > t.boardSeen
	t.boardSeen = n
	t.startTurn(newCards)
	t.changed()
}

// endPauseTime is how long the result stays on screen: longer the more there
// is to show (spec 004, RF-012; spec 011, RF-011).
func (t *Table) endPauseTime() time.Duration {
	if r, ok := t.hand.Result(); !ok || len(r.Shown) == 0 && !t.revealHands {
		return t.rules.FoldPause
	}
	missing := streetsDealt(t.boardCards()) - streetsDealt(t.boardSeen)
	return t.rules.ShowdownPause + time.Duration(missing)*t.rules.RunoutStreetPause
}

// streetsDealt is how many streets a board of n cards has: flop, turn, river.
func streetsDealt(n int) int {
	return max(0, n-2)
}

// endHand settles stacks and statuses, applies what waited for the end of the
// hand, saves, and starts the showdown pause.
func (t *Table) endHand() {
	t.clock.stop()
	r, _ := t.hand.Result()
	t.night.record(t.hand.View(poker.Spectator), t.dealtTo)
	t.countHandWon(r)
	for s, p := range t.seats {
		if p == nil || !t.dealt[s] {
			continue
		}
		p.Stack = r.FinalStacks[s]
		if p.isBot() {
			// A bot never sits out and buys in again by itself (research B7).
			if p.Stack == 0 && !p.exitAfterHand && !t.noRebuy {
				p.Stack = t.rules.BotStack(t.bigBlind)
				t.addEntry(p.Guest, BuyIn, p.Stack)
			}
			continue
		}
		switch {
		case t.handStats.timedOut[p.Guest]:
			p.TimeoutsInARow++
		case t.handStats.actedInTime[p.Guest]:
			p.TimeoutsInARow = 0
		}
		if p.Stack == 0 {
			p.Status = StatusBusted
		} else if p.Status == StatusActive && p.TimeoutsInARow >= t.rules.TimeoutsToSitOut {
			p.Status = StatusSittingOut
		}
	}
	if t.tour != nil {
		t.settleTournament(r)
	}
	if t.match != nil {
		t.settleMatch()
	}
	for _, p := range t.seats {
		switch {
		case p == nil:
		case p.removeAfterHand:
			t.unseat(p, StatusRemoved)
		case p.leaveAfterHand:
			t.unseat(p, StatusLeft)
		}
	}
	t.applyBotChanges()
	t.phase = PhaseShowdownPause
	t.seatWaiting()
	t.log.Info("hand finished", "hand_seq", t.handSeq)
	t.save()
	t.changed()
	seq := t.handSeq
	t.pauseTimer = t.afterFunc(t.endPauseTime(), func() { t.endPause(seq) })
}

// endPause ends the showdown pause of hand seq; a timer of an older hand is ignored.
func (t *Table) endPause(seq int64) {
	if seq != t.handSeq || t.phase != PhaseShowdownPause {
		return
	}
	t.hand, t.dealt, t.dealtTo, t.clock = nil, nil, nil, nil
	t.phase = PhaseWaiting
	if t.closing || t.tour != nil && t.tour.finished {
		t.requestClose()
		return
	}
	if t.clearBusted() {
		t.save()
	}
	t.maybeStartHand()
	if t.phase == PhaseWaiting {
		t.changed()
	}
}

// closeTable annuls the running hand (stacks are still those of its start),
// cashes everyone out, tells every connection and stops the table (RF-033, RF-035).
func (t *Table) closeTable() {
	t.settleClose()
	t.save()
	if t.public {
		t.closePublic()
	}
	if t.wallet {
		t.index.setListing(t.code, nil)
	}
	closed := Closed{Scoreboard: t.scoreboard(), Recap: t.recap()}
	for c := range t.conns {
		t.send(c, closed)
		t.dropConn(c)
	}
	if t.unsaved {
		return // the chips are not back in the wallets yet: retrySave goes on
	}
	t.finishClose()
}

// finishClose runs once the closed table is stored.
func (t *Table) finishClose() {
	t.log.Info("table closed", "hand_seq", t.handSeq)
	if t.onClosed != nil {
		t.onClosed(t.code)
	}
}

// settleClose is closing in memory: the state to store and show from now on.
func (t *Table) settleClose() {
	if t.clock != nil {
		t.clock.stop()
	}
	t.hand, t.dealt, t.dealtTo, t.clock = nil, nil, nil, nil
	for _, p := range t.seats {
		if p != nil && t.tour == nil { // tournament chips just cease to exist
			t.unseat(p, StatusLeft)
		}
	}
	t.status, t.phase = TableClosed, PhaseClosed
	t.stateSeq++
}

// resetIdleTimer starts the idle close timer when no one is connected
// (RF-034), and stops it otherwise. Public tables have their own rule.
// A tournament never closes for that: someone may still come back.
func (t *Table) resetIdleTimer() {
	if t.tour != nil {
		return
	}
	if t.public {
		t.syncPresence()
		return
	}
	if t.wallet {
		t.syncPresence()
	}
	t.stopIdleTimer()
	if t.status != TableOpen || len(t.conns) > 0 {
		return
	}
	seq := t.idleSeq
	t.idleTimer = t.afterFunc(t.rules.IdleClose, func() {
		if seq == t.idleSeq && len(t.conns) == 0 && t.status == TableOpen {
			t.requestClose()
		}
	})
}

func (t *Table) stopIdleTimer() {
	t.idleSeq++
	if t.idleTimer != nil {
		t.idleTimer.Stop()
		t.idleTimer = nil
	}
}
