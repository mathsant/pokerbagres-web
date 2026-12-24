// Package league keeps the leagues of friends: members, seasons, scheduled
// matches and the ranking. A match is a tournament with no buy-in, played at
// the table of the Sit & Go (spec 009).
package league

import (
	"cmp"
	"slices"
)

// Finish is where one player ended a match. Players who tie share a Position.
type Finish struct {
	Player   int64
	Position int
}

// Match is how one match ended.
type Match []Finish

// Row is one line of the ranking of a season.
type Row struct {
	Player   int64
	Position int // shared by who ties in everything
	Points   int
	Wins     int
	Played   int
	Last     []int // up to three positions, newest first

	finishes map[int]int // how many times in each position
}

const lastShown = 3

// Points is one for each opponent who ended behind, and winBonus more for the
// winner.
func Points(positions []int, position, winBonus int) int {
	n := 0
	for _, p := range positions {
		if p > position {
			n++
		}
	}
	if position == 1 {
		n += winBonus
	}
	return n
}

// Ranking orders everyone who played one of the matches, oldest first, and the
// members who did not. Points decide, then wins, then second places, and so on.
func Ranking(matches []Match, members []int64, winBonus int) []Row {
	var rows []*Row
	byPlayer := map[int64]*Row{}
	row := func(player int64) *Row {
		r := byPlayer[player]
		if r == nil {
			r = &Row{Player: player, finishes: map[int]int{}}
			byPlayer[player] = r
			rows = append(rows, r)
		}
		return r
	}
	worst := 1
	for _, m := range slices.Backward(matches) {
		positions := make([]int, len(m))
		for i, f := range m {
			positions[i] = f.Position
			worst = max(worst, f.Position)
		}
		for _, f := range m {
			r := row(f.Player)
			r.Points += Points(positions, f.Position, winBonus)
			r.Played++
			r.finishes[f.Position]++
			if len(r.Last) < lastShown {
				r.Last = append(r.Last, f.Position)
			}
		}
	}
	for _, m := range members {
		row(m)
	}

	compare := func(a, b *Row) int {
		c := cmp.Compare(b.Points, a.Points)
		for p := 1; c == 0 && p <= worst; p++ {
			c = cmp.Compare(b.finishes[p], a.finishes[p])
		}
		return c
	}
	slices.SortFunc(rows, func(a, b *Row) int {
		return cmp.Or(compare(a, b), cmp.Compare(a.Player, b.Player))
	})
	out := make([]Row, len(rows))
	for i, r := range rows {
		r.Wins = r.finishes[1]
		r.Position = i + 1
		if i > 0 && compare(rows[i-1], r) == 0 {
			r.Position = rows[i-1].Position
		}
		out[i] = *r
	}
	return out
}
