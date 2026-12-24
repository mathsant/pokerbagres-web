package league

import (
	"errors"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/tournament"
)

// Config is how the leagues work. The zero Enabled keeps them off.
type Config struct {
	Enabled bool
	// StartGrace is how long a match waits for who confirmed and is not there.
	StartGrace time.Duration
	Seats      int // most players in a match
	MaxMembers int // of a league
	MaxLeagues int // of an account
	WinBonus   int // points of the winner besides one for each opponent
	// Structure is the one of the Sit & Go. Its prizes are not used.
	Structure tournament.Structure
}

// DefaultConfig returns the values of the spec, turned off.
func DefaultConfig() Config {
	return Config{
		StartGrace: 10 * time.Minute, Seats: 6, MaxMembers: 30, MaxLeagues: 10, WinBonus: 3,
		Structure: tournament.DefaultConfig().Structure,
	}
}

const (
	minPlayers = 2
	maxSeats   = 6 // the most a table screen shows
)

// Validate reports the first invalid value.
func (c Config) Validate() error {
	switch {
	case c.StartGrace <= 0:
		return errors.New("league: the start grace must be positive")
	case c.Seats < minPlayers || c.Seats > maxSeats:
		return errors.New("league: a match needs 2 to 6 seats")
	case c.MaxMembers < minPlayers || c.MaxLeagues < 1:
		return errors.New("league: the limits of members and leagues are too low")
	case c.WinBonus < 0:
		return errors.New("league: the bonus of the winner cannot be negative")
	}
	return nil
}

// structureFor is how a match with so many players is played: the winner takes
// a prize of nothing.
func (c Config) structureFor(players int) tournament.Structure {
	s := c.Structure
	s.Prizes = map[int][]int64{players: {100}}
	return s
}
