package lobby

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
)

// CancelAll ends every tournament of the Sit & Go, or every match of the
// leagues, when the server starts with them off, before the tables are loaded.
// Who is in a queue gets the buy-in back; who still plays shares what was not
// paid, which is nothing in a league. Each tournament is one
// transaction, so a crash in the middle only leaves the rest for next time.
func CancelAll(ctx context.Context, pool *pgxpool.Pool, leagues bool, log *slog.Logger) error {
	q := db.New(pool)
	ids, err := q.ListActiveTournaments(ctx, leagues)
	if err != nil {
		return fmt.Errorf("list tournaments: %w", err)
	}
	for _, id := range ids {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return cancel(ctx, q.WithTx(tx), id) })
		if err != nil {
			return fmt.Errorf("cancel tournament %d: %w", id, err)
		}
	}
	if len(ids) > 0 {
		log.Info("tournaments cancelled: turned off", "leagues", leagues, "count", len(ids))
	}
	return nil
}

func cancel(ctx context.Context, q *db.Queries, id int64) error {
	t, err := q.LockTournament(ctx, id)
	if err != nil {
		return err
	}
	players, err := q.ListTournamentPlayers(ctx, id)
	if err != nil {
		return err
	}
	now := timestamptz(time.Now())
	if !t.TableID.Valid {
		for _, p := range players {
			if err := refund(ctx, q, t, p, t.BuyIn); err != nil {
				return err
			}
			if err := q.DeleteTournamentPlayer(ctx, p.ID); err != nil {
				return err
			}
		}
		return q.CancelTournament(ctx, db.CancelTournamentParams{ID: id, FinishedAt: now})
	}

	dealer, err := q.CloseTournamentTable(ctx, db.CloseTournamentTableParams{ID: t.TableID.Int64, ClosedAt: now})
	if err != nil {
		return err
	}
	rows, err := q.ListTablePlayers(ctx, t.TableID.Int64)
	if err != nil {
		return err
	}
	stacks := map[int]int64{}
	for _, r := range rows {
		stacks[int(r.Seat.Int16)] = r.Stack
	}
	unpaid := t.BuyIn * int64(len(players))
	var in []tournament.Stake
	for _, p := range players {
		unpaid -= p.Prize
		if !p.EndedAt.Valid {
			seat := int(p.Seat.Int16)
			in = append(in, tournament.Stake{Seat: seat, Stack: stacks[seat]})
		}
	}
	shares := tournament.ShareUnpaid(unpaid, in, int(dealer), int(t.SeatCount))
	for _, p := range players {
		if p.EndedAt.Valid {
			continue
		}
		share := shares[int(p.Seat.Int16)]
		if share > 0 {
			if err := refund(ctx, q, t, p, share); err != nil {
				return err
			}
		}
		if err := q.EndTournamentPlayer(ctx, db.EndTournamentPlayerParams{ID: p.ID, Refund: share, EndedAt: now}); err != nil {
			return err
		}
	}
	return q.CancelTournament(ctx, db.CancelTournamentParams{ID: id, FinishedAt: now})
}
