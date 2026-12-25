package lobby

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// Result is how a tournament went, or goes.
type Result struct {
	Code        string
	BuyIn       int64
	Seats       int
	Status      tournament.Status
	Prizes      []int64
	WinningHand *tournament.WinningHand // nil when it was not shown
	Players     []ResultPlayer          // still playing first, then by position
}

// ResultPlayer has Position 0 while playing, and when it was cancelled.
type ResultPlayer struct {
	Nickname string
	Deleted  bool // the account was deleted; Nickname is ""
	Position int
	Prize    int64
	Refund   int64
	You      bool
	HandsWon *int // nil when the table did not count them
}

// Result returns the tournament of a table to someone who played it.
func (l *Lobby) Result(ctx context.Context, code string, you wallet.AccountID) (Result, error) {
	t, err := l.q.GetTournamentResult(ctx, db.GetTournamentResultParams{Code: code, AccountID: int64(you)})
	if errors.Is(err, pgx.ErrNoRows) {
		return Result{}, ErrNotFound
	}
	if err != nil {
		return Result{}, fmt.Errorf("get result: %w", err)
	}
	var s tournament.Structure
	if err := json.Unmarshal(t.Structure, &s); err != nil {
		return Result{}, fmt.Errorf("structure of the tournament: %w", err)
	}
	r := Result{
		Code: code, BuyIn: t.BuyIn, Seats: int(t.SeatCount), Status: tournament.Status(t.Status),
		Prizes: s.PrizesFor(t.BuyIn, int(t.SeatCount)),
	}
	if t.WinningHand != nil {
		if err := json.Unmarshal(t.WinningHand, &r.WinningHand); err != nil {
			return Result{}, fmt.Errorf("winning hand: %w", err)
		}
	}
	rows, err := l.q.ListTournamentResults(ctx, t.ID)
	if err != nil {
		return Result{}, fmt.Errorf("list result: %w", err)
	}
	for _, p := range rows {
		rp := ResultPlayer{
			Nickname: p.Nickname, Deleted: p.Anonymized, Position: int(p.Position.Int16),
			Prize: p.Prize, Refund: p.Refund, You: p.AccountID == int64(you),
		}
		if p.HandsCounted {
			n := int(p.HandsWon)
			rp.HandsWon = &n
		}
		if rp.Deleted {
			rp.Nickname = ""
		}
		r.Players = append(r.Players, rp)
	}
	return r, nil
}
