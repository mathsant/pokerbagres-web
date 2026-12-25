package table

import (
	"time"

	"github.com/mathsant/pokerbagres-web/internal/tournament"
)

// blindsClock makes the blinds go up with the time of play, at a tournament
// and at a table without rebuy.
type blindsClock struct {
	structure  tournament.Structure
	level      int           // of the running hand, or of the next one
	elapsed    time.Duration // until clockSince
	clockSince time.Time     // zero while the clock is stopped
}

// played is the time on the clock.
func (b *blindsClock) played() time.Duration {
	if b.clockSince.IsZero() {
		return b.elapsed
	}
	return b.elapsed + time.Since(b.clockSince)
}

func (b *blindsClock) startClock() {
	if b.clockSince.IsZero() {
		b.clockSince = time.Now()
	}
}

func (b *blindsClock) stopClock() {
	b.elapsed, b.clockSince = b.played(), time.Time{}
}

// next returns the blinds that come after the ones of now, and in how long; 0
// when the next hand already has them.
func (b *blindsClock) next() (tournament.BlindLevel, time.Duration) {
	now, left := b.structure.Level(b.played())
	if now > b.level {
		return b.structure.Blinds(now), 0
	}
	return b.structure.Blinds(b.level + 1), left
}

// setLevel brings the blinds to the level of now. It only runs between hands.
func (t *Table) setLevel(b *blindsClock) {
	b.level, _ = b.structure.Level(b.played())
	l := b.structure.Blinds(b.level)
	t.smallBlind, t.bigBlind = l.Small, l.Big
}

// awayTime is how long the turn of someone who is away lasts, where they still
// get cards: at a tournament and in a match.
func (t *Table) awayTime() (turn time.Duration, ok bool) {
	switch {
	case t.tour != nil:
		return t.tour.structure.AwayTime, true
	case t.match != nil:
		return t.match.structure.AwayTime, true
	}
	return 0, false
}
