package table

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

// EntryKind is the type of a scoreboard ledger entry.
type EntryKind string

const (
	BuyIn   EntryKind = "buy_in"   // a stack received
	CashOut EntryKind = "cash_out" // final stack of someone who left
)

// LedgerEntry is one immutable line of the table ledger (R4).
type LedgerEntry struct {
	Seq       int64
	Guest     account.GuestID
	Kind      EntryKind
	Amount    int64
	CreatedAt time.Time
}

// ScoreRow is one person on the scoreboard.
type ScoreRow struct {
	Nickname string
	BuyIns   int
	Stack    int64
	Net      int64
	Seated   bool
}

// buildScoreboard computes net = stack + Σcash_out − Σbuy_in per player,
// sorted by net (highest first), then by nickname.
func buildScoreboard(players []*Player, ledger []LedgerEntry) []ScoreRow {
	byGuest := make(map[account.GuestID]*ScoreRow, len(players))
	rows := make([]ScoreRow, 0, len(players))
	for _, p := range players {
		row := ScoreRow{Nickname: p.Nickname, Seated: p.Seat >= 0}
		if p.Seat >= 0 {
			row.Stack = p.Stack
			row.Net = p.Stack
		}
		rows = append(rows, row)
	}
	for i, p := range players {
		byGuest[p.Guest] = &rows[i]
	}
	for _, e := range ledger {
		r, ok := byGuest[e.Guest]
		if !ok {
			continue
		}
		switch e.Kind {
		case BuyIn:
			r.BuyIns++
			r.Net -= e.Amount
		case CashOut:
			r.Net += e.Amount
		}
	}
	slices.SortFunc(rows, func(a, b ScoreRow) int {
		if c := cmp.Compare(b.Net, a.Net); c != 0 {
			return c
		}
		return cmp.Compare(a.Nickname, b.Nickname)
	})
	return rows
}

// checkConservation verifies Σ stacks + pot = Σ buy_in − Σ cash_out (RF-041).
func checkConservation(stacks []int64, pot int64, ledger []LedgerEntry) error {
	var held, issued int64
	for _, s := range stacks {
		held += s
	}
	held += pot
	for _, e := range ledger {
		switch e.Kind {
		case BuyIn:
			issued += e.Amount
		case CashOut:
			issued -= e.Amount
		}
	}
	if held != issued {
		return fmt.Errorf("table: chips not conserved: held %d, issued %d", held, issued)
	}
	return nil
}
