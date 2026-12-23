// Package bot decides what a table bot does. It is pure like internal/poker:
// no network, database, clock or log, and the random generator comes in as a
// parameter. A bot sees only the poker.PlayerView of its own seat.
package bot

import "errors"

// Level is how well a bot plays.
type Level string

const (
	Easy   Level = "easy"
	Medium Level = "medium"
	Hard   Level = "hard"
)

// Levels lists the levels from the weakest.
func Levels() []Level { return []Level{Easy, Medium, Hard} }

// ErrInvalidLevel is returned by ParseLevel.
var ErrInvalidLevel = errors.New("bot: invalid level")

// ParseLevel reads a level as it travels on the wire.
func ParseLevel(s string) (Level, error) {
	switch l := Level(s); l {
	case Easy, Medium, Hard:
		return l, nil
	}
	return "", ErrInvalidLevel
}

// params tune a level (research B3, from the prototype).
type params struct {
	sims  int     // Monte Carlo runs per decision
	noise float64 // random error added to the equity, ±
	slack float64 // extra equity needed (or forgiven) to call
	bet   float64 // chance to bet or raise with a strong hand
	bluff float64 // chance to bet with nothing when checked to
	fear  float64 // equity lost when facing a big bet
	enter float64 // preflop limp threshold, times the fair share
}

var levels = map[Level]params{
	Easy:   {sims: 40, noise: 0.16, slack: -0.09, bet: 0.40, bluff: 0.03, fear: 0, enter: 0.9},
	Medium: {sims: 140, noise: 0.06, slack: 0, bet: 0.60, bluff: 0.05, fear: 0.06, enter: 1.1},
	Hard:   {sims: 320, noise: 0.02, slack: 0.03, bet: 0.85, bluff: 0.06, fear: 0.16, enter: 1.25},
}

// paramsOf returns the tuning of l; an unknown level plays as Medium.
func paramsOf(l Level) params {
	if p, ok := levels[l]; ok {
		return p
	}
	return levels[Medium]
}
