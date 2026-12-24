package league

import (
	"slices"
	"testing"
)

func TestPoints(t *testing.T) {
	tests := []struct {
		name      string
		positions []int
		want      []int
	}{
		{"two", []int{1, 2}, []int{4, 0}},
		{"three", []int{2, 1, 3}, []int{1, 5, 0}},
		{"four", []int{1, 2, 3, 4}, []int{6, 2, 1, 0}},
		{"five", []int{5, 4, 3, 2, 1}, []int{0, 1, 2, 3, 7}},
		{"six", []int{1, 2, 3, 4, 5, 6}, []int{8, 4, 3, 2, 1, 0}},
		{"tied second of four", []int{1, 2, 2, 4}, []int{6, 1, 1, 0}},
		{"tied last of three", []int{1, 2, 2}, []int{5, 0, 0}},
		{"three out in the last hand", []int{1, 2, 2, 2, 5, 6}, []int{8, 2, 2, 2, 1, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i, pos := range tt.positions {
				if got := Points(tt.positions, pos, 3); got != tt.want[i] {
					t.Errorf("position %d: %d points, want %d", pos, got, tt.want[i])
				}
			}
		})
	}
}

// match has the players in the order they finished, with no ties.
func match(players ...int64) Match {
	m := Match{}
	for i, p := range players {
		m = append(m, Finish{Player: p, Position: i + 1})
	}
	return m
}

func TestRanking(t *testing.T) {
	type place struct {
		player   int64
		position int
	}
	tests := []struct {
		name    string
		matches []Match
		members []int64
		want    []place
	}{
		{"nobody played", nil, []int64{7, 8}, []place{{7, 1}, {8, 1}}},
		{"points", []Match{match(1, 2, 3), match(1, 3, 2, 4)}, nil, []place{{1, 1}, {2, 2}, {3, 2}, {4, 4}}},
		// 1 and 2 have four points: 1 won, 2 was second of six.
		{"points, then the best places", []Match{match(1, 9), match(8, 2, 5, 6, 7, 4)}, nil, []place{
			{8, 1},
			{1, 2},
			{2, 3},
			{5, 4},
			{6, 5},
			{7, 6},
			{9, 7}, // second of two
			{4, 8}, // sixth
		}},
		{"a member who never played is last", []Match{match(1, 2, 3)}, []int64{1, 2, 3, 4}, []place{{1, 1}, {2, 2}, {3, 3}, {4, 4}}},
		{"who left the league stays", []Match{match(1, 2)}, []int64{2}, []place{{1, 1}, {2, 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []place
			for _, r := range Ranking(tt.matches, tt.members, 3) {
				got = append(got, place{r.Player, r.Position})
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// Same points and wins: the second places decide, then the third ones.
func TestRankingCountback(t *testing.T) {
	// 1: second of three (1 point). 2: third of four (1 point).
	rows := Ranking([]Match{match(8, 1, 9), match(8, 9, 2, 7)}, nil, 3)
	i := slices.IndexFunc(rows, func(r Row) bool { return r.Player == 1 })
	j := slices.IndexFunc(rows, func(r Row) bool { return r.Player == 2 })
	if rows[i].Points != 1 || rows[j].Points != 1 || rows[i].Position >= rows[j].Position {
		t.Errorf("rows = %+v", rows)
	}
}

func TestRankingRow(t *testing.T) {
	rows := Ranking([]Match{match(1, 2), match(2, 3, 1), match(2, 1), match(3, 4, 2, 1)}, nil, 3)
	i := slices.IndexFunc(rows, func(r Row) bool { return r.Player == 1 })
	r := rows[i]
	if r.Points != 4+0+0+0 || r.Wins != 1 || r.Played != 4 || !slices.Equal(r.Last, []int{4, 2, 3}) {
		t.Errorf("row = %+v", r)
	}
}
