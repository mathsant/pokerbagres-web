package tournament

import (
	"errors"
	"fmt"
	"time"
)

// BlindLevel is the blinds of one level.
type BlindLevel struct {
	Small int64
	Big   int64
}

// Offer is a kind of tournament on the menu: there is always one open.
type Offer struct {
	BuyIn int64
	Seats int
}

// Structure is how a tournament is played. It is stored with each tournament
// when the first player enters, so a new configuration never changes one that
// has people in it.
type Structure struct {
	StartingStack int64
	Levels        []BlindLevel // then the blinds double
	LevelTime     time.Duration
	// Prizes has, by number of players, the percentage of each paid place.
	Prizes map[int][]int64

	StartDelay  time.Duration // from full to the first hand
	ResumeDelay time.Duration // from a restart of the server to the next hand
	AwayTime    time.Duration // turn of someone who is away
	QueueGrace  time.Duration // disconnected for this long, out of the queue
}

// Config is what the server offers. The zero Enabled keeps it all off.
type Config struct {
	Enabled bool
	Menu    []Offer
	Structure
}

// DefaultConfig returns the values of the spec, turned off.
func DefaultConfig() Config {
	return Config{
		Menu: []Offer{{500, 2}, {1000, 4}, {1000, 6}, {5000, 6}},
		Structure: Structure{
			StartingStack: 1500,
			Levels:        []BlindLevel{{10, 20}, {15, 30}, {25, 50}, {50, 100}, {75, 150}, {100, 200}, {150, 300}, {200, 400}},
			LevelTime:     5 * time.Minute,
			Prizes:        map[int][]int64{2: {100}, 3: {100}, 4: {65, 35}, 5: {65, 35}, 6: {50, 30, 20}},
			StartDelay:    10 * time.Second,
			ResumeDelay:   30 * time.Second,
			AwayTime:      time.Second,
			QueueGrace:    2 * time.Minute,
		},
	}
}

const (
	minSeats = 2
	maxSeats = 6 // the most a table screen shows
	// maxChips keeps the sums and percentages far from overflowing.
	maxChips = 1_000_000_000
)

// Validate reports the first invalid value.
func (c Config) Validate() error {
	if len(c.Menu) == 0 {
		return errors.New("tournament: the menu needs at least one tournament")
	}
	seen := map[Offer]bool{}
	for _, o := range c.Menu {
		switch {
		case o.BuyIn <= 0 || o.BuyIn > maxChips:
			return fmt.Errorf("tournament: invalid buy-in %d", o.BuyIn)
		case o.Seats < minSeats || o.Seats > maxSeats:
			return fmt.Errorf("tournament: %d seats, want %d to %d", o.Seats, minSeats, maxSeats)
		case seen[o]:
			return fmt.Errorf("tournament: %dx%d is twice on the menu", o.BuyIn, o.Seats)
		case len(c.Prizes[o.Seats]) == 0:
			return fmt.Errorf("tournament: no prizes for %d players", o.Seats)
		}
		seen[o] = true
	}
	return c.validate()
}

func (s Structure) validate() error {
	switch {
	case s.StartingStack <= 0 || s.StartingStack > maxChips:
		return errors.New("tournament: invalid starting stack")
	case len(s.Levels) == 0:
		return errors.New("tournament: at least one blind level is needed")
	case s.LevelTime <= 0 || s.StartDelay <= 0 || s.ResumeDelay <= 0 || s.AwayTime <= 0 || s.QueueGrace <= 0:
		return errors.New("tournament: times must be positive")
	}
	last := BlindLevel{}
	for _, b := range s.Levels {
		if b.Small <= 0 || b.Small > b.Big || b.Big <= last.Big || b.Big > maxChips {
			return fmt.Errorf("tournament: invalid blind level %d/%d", b.Small, b.Big)
		}
		last = b
	}
	for players, shares := range s.Prizes {
		sum, prev := int64(0), int64(100)
		for _, p := range shares {
			if p <= 0 || p > prev {
				return fmt.Errorf("tournament: prizes for %d players must be positive and never grow", players)
			}
			sum, prev = sum+p, p
		}
		if sum != 100 || len(shares) > players {
			return fmt.Errorf("tournament: prizes for %d players must add up to 100 in at most %d places", players, players)
		}
	}
	return nil
}
