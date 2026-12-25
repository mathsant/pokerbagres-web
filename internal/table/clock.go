package table

import (
	"slices"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// ActionClock is the clock of the player to act (RF-018): TurnTime first,
// then the reserve, which is full at the start of every hand.
type ActionClock struct {
	seat         int
	turnSeq      int64
	graceEndsAt  time.Time
	turnEndsAt   time.Time
	reserveStart time.Time
	reserveLeft  map[int]time.Duration
	reserveFull  time.Duration
	usingReserve bool
	timer        *time.Timer
}

func newActionClock(reserve time.Duration) *ActionClock {
	return &ActionClock{seat: -1, reserveLeft: map[int]time.Duration{}, reserveFull: reserve}
}

func (c *ActionClock) reserve(seat int) time.Duration {
	if r, ok := c.reserveLeft[seat]; ok {
		return r
	}
	return c.reserveFull
}

// stop ends the current turn, keeping what is left of the reserve.
func (c *ActionClock) stop() {
	if c == nil || c.seat < 0 {
		return
	}
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
	if c.usingReserve {
		c.reserveLeft[c.seat] = max(0, c.reserve(c.seat)-time.Since(c.reserveStart))
	}
	c.seat, c.usingReserve = -1, false
}

// remaining returns what is left of the grace, of the turn and of the reserve
// now. The turn is full while the grace lasts.
func (c *ActionClock) remaining() (grace, turn, reserve time.Duration) {
	reserve = c.reserve(c.seat)
	if c.usingReserve {
		return 0, 0, max(0, reserve-time.Since(c.reserveStart))
	}
	grace = max(0, time.Until(c.graceEndsAt))
	return grace, max(0, time.Until(c.turnEndsAt)-grace), reserve
}

// startTurn starts the clock of the player to act. A player who asked to
// leave folds at once, without waiting for the clock (RF-031). After new
// cards the clock waits for DealGrace, so that seeing them costs no time; the
// player may act during it (spec 004, RF-009).
func (t *Table) startTurn(newCards bool) {
	l, ok := t.hand.Legal()
	if !ok {
		return
	}
	c := t.clock
	c.turnSeq++
	c.seat = l.Seat
	var grace time.Duration
	if newCards {
		grace = t.rules.DealGrace
	}
	c.graceEndsAt = time.Now().Add(grace)
	c.turnEndsAt = c.graceEndsAt.Add(t.rules.TurnTime)
	if turn, ok := t.awayTime(); ok && t.seats[l.Seat].Status == StatusSittingOut {
		t.startAwayTurn(c, grace, turn)
		return
	}
	if p := t.seats[l.Seat]; p != nil && p.leaveAfterHand {
		seq := c.turnSeq
		t.post(func() { // after this change is published
			if t.clock == c && c.turnSeq == seq {
				t.autoAct(poker.Action{Type: poker.Fold})
			}
		})
		return
	}
	seq := c.turnSeq
	c.timer = t.afterFunc(grace+t.rules.TurnTime, func() { t.onTurnTimer(c, seq) })
	if p := t.seats[l.Seat]; p != nil && p.isBot() {
		t.runBot(p, c, seq, grace)
	}
}

// onTurnTimer moves the turn to the reserve. It is not a visible change: the
// view already carries both durations.
func (t *Table) onTurnTimer(c *ActionClock, seq int64) {
	if t.clock != c || c.turnSeq != seq || c.seat < 0 {
		return
	}
	c.usingReserve = true
	c.reserveStart = time.Now()
	c.timer = t.afterFunc(c.reserve(c.seat), func() { t.onReserveTimer(c, seq) })
}

// onReserveTimer acts for the player whose time ran out: check if allowed,
// otherwise fold (RF-019).
func (t *Table) onReserveTimer(c *ActionClock, seq int64) {
	if t.clock != c || c.turnSeq != seq || c.seat < 0 {
		return
	}
	if p := t.seats[c.seat]; p != nil {
		t.handStats.timedOut[p.Guest] = true
	}
	a := t.checkOrFold()
	t.log.Info("time ran out", "hand_seq", t.handSeq, "seat", c.seat, "action_type", string(a.Type))
	t.autoAct(a)
}

// checkOrFold is what the table does for someone who does not act.
func (t *Table) checkOrFold() poker.Action {
	if l, ok := t.hand.Legal(); ok && slices.Contains(l.Types, poker.Check) {
		return poker.Action{Type: poker.Check}
	}
	return poker.Action{Type: poker.Fold}
}

// autoAct applies an action for the player to act, chosen by the table.
func (t *Table) autoAct(a poker.Action) {
	l, ok := t.hand.Legal()
	if !ok {
		return
	}
	if err := t.hand.Apply(l.Seat, a); err != nil {
		t.log.Error("automatic action", "hand_seq", t.handSeq, "seat", l.Seat, "action_type", string(a.Type), "error", err)
		return
	}
	t.afterAction()
}
