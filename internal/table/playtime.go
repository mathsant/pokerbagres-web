package table

import (
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// How long a table has played and how many hands each player won (spec 019).

// NotCounted is the HandsWon of every row at a table where hands had ended
// before they were counted: part of them would be missing.
const NotCounted = -1

// PlayTime is how long the table has played since its first hand started.
type PlayTime struct {
	Counted bool // false at a table that had played before the time was kept
	Elapsed time.Duration
	Running bool
}

// startPlayTime runs at the start of each hand and marks the first one. It
// saves at once, so that a crash during that hand does not restart the clock.
func (t *Table) startPlayTime() {
	if t.uncounted || !t.firstHandAt.IsZero() {
		return
	}
	t.firstHandAt = time.Now().UTC()
	t.save()
}

func (t *Table) playTime() PlayTime {
	if t.uncounted {
		return PlayTime{}
	}
	if t.firstHandAt.IsZero() {
		return PlayTime{Counted: true}
	}
	end, running := time.Now(), t.status == TableOpen
	if at, over := t.playEndedAt(); over {
		end, running = at, false
	}
	return PlayTime{Counted: true, Elapsed: max(0, end.Sub(t.firstHandAt)), Running: running}
}

// playEndedAt is when the tournament or match of the table ended; other
// tables play until they close.
func (t *Table) playEndedAt() (at time.Time, over bool) {
	switch {
	case t.tour != nil:
		return t.tour.finishedAt, t.tour.finished
	case t.match != nil && t.match.finished:
		for _, e := range t.match.players {
			if e.EndedAt.After(at) {
				at = e.EndedAt
			}
		}
		return at, true
	}
	return time.Time{}, false
}

// countHandWon adds the hand that ended to everyone who took a share of a pot,
// once each. A bet given back is not in the pots. The cards belong to who was
// dealt in, even if the seat has changed hands.
func (t *Table) countHandWon(r poker.HandResult) {
	counted := map[account.GuestID]bool{}
	for _, pot := range r.Pots {
		for _, w := range pot.Winners {
			g := t.dealtTo[w.Seat]
			if p := t.player(g); p != nil && !counted[g] {
				counted[g] = true
				p.HandsWon++
			}
		}
	}
}

func (t *Table) handsWon(p *Player) int {
	if t.uncounted {
		return NotCounted
	}
	return p.HandsWon
}

// withHandsWon hides the counts of a table that did not keep them all.
func (t *Table) withHandsWon(rows []ScoreRow) []ScoreRow {
	if t.uncounted {
		for i := range rows {
			rows[i].HandsWon = NotCounted
		}
	}
	return rows
}
