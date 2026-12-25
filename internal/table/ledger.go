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
	IsBot    bool
	Deleted  bool // the account was deleted; Nickname is ""
	Position int  // in the match of a table without rebuy; 0 = still playing, or no match
	HandsWon int  // hands with a share of a pot, or NotCounted
}

// buildScoreboard computes net = stack + Σcash_out − Σbuy_in per player,
// sorted by net (highest first), then by nickname. Rows with nothing to show
// are left out, and their net is always 0 (spec 003, research B10): a bot
// that left without playing a hand, and a person still waiting for a seat.
func buildScoreboard(players []*Player, ledger []LedgerEntry) []ScoreRow {
	all := make([]ScoreRow, len(players))
	byGuest := make(map[account.GuestID]*ScoreRow, len(players))
	for i, p := range players {
		all[i] = ScoreRow{Nickname: p.Nickname, Seated: p.Seat >= 0, IsBot: p.isBot(), HandsWon: p.HandsWon}
		if p.anonymized {
			all[i].Nickname, all[i].Deleted = "", true
		}
		if p.Seat >= 0 {
			all[i].Stack = p.Stack
			all[i].Net = p.Stack
		}
		byGuest[p.Guest] = &all[i]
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
	rows := make([]ScoreRow, 0, len(all))
	for i, p := range players {
		switch {
		case p.isBot() && !p.Played && p.Seat < 0:
		case all[i].BuyIns == 0:
		default:
			rows = append(rows, all[i])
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
