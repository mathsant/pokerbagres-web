// Package tournament has the rules of the Sit & Go: blind levels, prizes and
// places. It is pure, like internal/poker: the table and the lobby bring the
// clock and the database.
package tournament

import (
	"cmp"
	"slices"
	"time"
)

// Status is where a tournament is.
type Status string

const (
	Waiting   Status = "waiting"  // seats free: people come and go
	Starting  Status = "starting" // full, before the end of the first hand
	Running   Status = "running"
	Paused    Status = "paused" // everyone left in it is away
	Finished  Status = "finished"
	Cancelled Status = "cancelled"
)

// WinningHand is the hand that won the tournament, when it was shown.
type WinningHand struct {
	Category string
	Ranks    []string
}

// maxBigBlind stops the doubling long after every stack is smaller than a
// blind, so that it never overflows.
const maxBigBlind = int64(1) << 40

// Level returns the index of the level after elapsed of play, from 0, and how
// long it still lasts.
func (s Structure) Level(elapsed time.Duration) (level int, left time.Duration) {
	level = int(elapsed / s.LevelTime)
	return level, time.Duration(level+1)*s.LevelTime - elapsed
}

// Blinds returns the blinds of a level. After the last one of the structure
// they double at each level.
func (s Structure) Blinds(level int) BlindLevel {
	if level < len(s.Levels) {
		return s.Levels[level]
	}
	b := s.Levels[len(s.Levels)-1]
	for i := len(s.Levels); i <= level && b.Big < maxBigBlind; i++ {
		b.Small, b.Big = b.Small*2, b.Big*2
	}
	return b
}

// PrizesFor splits the sum of the buy-ins, first place first. The chips that
// do not divide go to the first place, so the sum is always exact.
func (s Structure) PrizesFor(buyIn int64, players int) []int64 {
	pool := buyIn * int64(players)
	shares := s.Prizes[players]
	out := make([]int64, len(shares))
	rest := pool
	for i, percent := range shares {
		out[i] = pool * percent / 100
		rest -= out[i]
	}
	if len(out) > 0 {
		out[0] += rest
	}
	return out
}

// Stake is a player with the chips they had when it mattered: at the start of
// the hand that knocked them out, or at a cancellation.
type Stake struct {
	Seat  int
	Stack int64
}

// Place is how a player ended. Players who tie have the same Position.
type Place struct {
	Seat     int
	Position int
	Prize    int64
}

// leftOf is how many seats after the dealer a seat is, 0 being the next one.
func leftOf(dealer, seat, seats int) int {
	return (seat - dealer - 1 + seats) % seats
}

// Places ranks the players knocked out in one hand, with ahead players still
// in: who began it with more chips is higher. Equal stacks share the position
// and the prizes of the places they take, the odd chips going to the one
// closest to the left of the dealer.
func Places(out []Stake, ahead int, prizes []int64, dealer, seats int) []Place {
	out = slices.Clone(out)
	slices.SortFunc(out, func(a, b Stake) int {
		return cmp.Or(cmp.Compare(b.Stack, a.Stack), cmp.Compare(leftOf(dealer, a.Seat, seats), leftOf(dealer, b.Seat, seats)))
	})
	places := make([]Place, 0, len(out))
	for i := 0; i < len(out); {
		tied := 1
		for i+tied < len(out) && out[i+tied].Stack == out[i].Stack {
			tied++
		}
		var sum int64
		for p := ahead + i; p < ahead+i+tied && p < len(prizes); p++ {
			sum += prizes[p]
		}
		each := sum / int64(tied)
		for k := range tied {
			pl := Place{Seat: out[i+k].Seat, Position: ahead + i + 1, Prize: each}
			if k == 0 {
				pl.Prize += sum - each*int64(tied)
			}
			places = append(places, pl)
		}
		i += tied
	}
	return places
}

// ShareUnpaid splits what was not paid when a tournament is cancelled, equally
// among the players still in. The odd chips go to the one with most chips and,
// if tied, to the closest to the left of the dealer. It returns the amounts by
// seat.
func ShareUnpaid(total int64, in []Stake, dealer, seats int) map[int]int64 {
	shares := make(map[int]int64, len(in))
	if len(in) == 0 {
		return shares
	}
	first := slices.MinFunc(in, func(a, b Stake) int {
		return cmp.Or(cmp.Compare(b.Stack, a.Stack), cmp.Compare(leftOf(dealer, a.Seat, seats), leftOf(dealer, b.Seat, seats)))
	})
	each := total / int64(len(in))
	for _, p := range in {
		shares[p.Seat] = each
	}
	shares[first.Seat] += total - each*int64(len(in))
	return shares
}
