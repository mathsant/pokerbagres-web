// Package table runs live poker tables: one goroutine per table wraps the pure
// engine of internal/poker with seats, timers, the scoreboard and persistence.
package table

import (
	"errors"
	"fmt"
	"time"
)

// BlindLevel is a small/big blind pair a table can be created with.
type BlindLevel struct {
	Small int64
	Big   int64
}

// Rules are the server-wide values of every table (RF-042).
type Rules struct {
	TurnTime         time.Duration
	ReserveTime      time.Duration
	ShowdownPause    time.Duration
	StartingStackBB  int64
	BlindOptions     []BlindLevel
	MinSeats         int
	MaxSeats         int
	TimeoutsToSitOut int
	IdleClose        time.Duration
}

// DefaultRules returns the values of the spec.
func DefaultRules() Rules {
	return Rules{
		TurnTime:         20 * time.Second,
		ReserveTime:      30 * time.Second,
		ShowdownPause:    3 * time.Second,
		StartingStackBB:  100,
		BlindOptions:     []BlindLevel{{10, 20}, {25, 50}, {50, 100}, {100, 200}},
		MinSeats:         2,
		MaxSeats:         6,
		TimeoutsToSitOut: 2,
		IdleClose:        30 * time.Minute,
	}
}

// Validate reports the first invalid value.
func (r Rules) Validate() error {
	for name, d := range map[string]time.Duration{
		"turn time": r.TurnTime, "reserve time": r.ReserveTime,
		"showdown pause": r.ShowdownPause, "idle close": r.IdleClose,
	} {
		if d <= 0 {
			return fmt.Errorf("rules: %s must be positive, got %s", name, d)
		}
	}
	switch {
	case r.StartingStackBB <= 0:
		return errors.New("rules: starting stack in big blinds must be positive")
	case r.TimeoutsToSitOut <= 0:
		return errors.New("rules: timeouts to sit out must be positive")
	case r.MinSeats < 2:
		return errors.New("rules: min seats must be at least 2")
	case r.MaxSeats > 9:
		return errors.New("rules: max seats must be at most 9")
	case r.MinSeats > r.MaxSeats:
		return errors.New("rules: min seats must not exceed max seats")
	case len(r.BlindOptions) == 0:
		return errors.New("rules: at least one blind option is needed")
	}
	for _, b := range r.BlindOptions {
		if b.Small <= 0 || b.Small > b.Big {
			return fmt.Errorf("rules: invalid blinds %d/%d", b.Small, b.Big)
		}
	}
	return nil
}

// StartingStack is the stack of a new buy-in at a table with bigBlind.
func (r Rules) StartingStack(bigBlind int64) int64 {
	return r.StartingStackBB * bigBlind
}
