package table

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/db"
)

// PgStore is the Store over PostgreSQL. Callers bound each call with a
// context timeout (the table uses saveTimeout).
type PgStore struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

// NewPgStore returns a Store using pool.
func NewPgStore(pool *pgxpool.Pool) *PgStore {
	return &PgStore{pool: pool, q: db.New(pool)}
}

const uniqueViolation = "23505"

func (s *PgStore) CreateTable(ctx context.Context, t NewTable) (int64, error) {
	id, err := s.q.CreateTable(ctx, db.CreateTableParams{
		Code: t.Code, Name: t.Name, SmallBlind: t.SmallBlind, BigBlind: t.BigBlind,
		SeatCount: int16(t.SeatCount), HostGuestID: string(t.Host),
		Visibility: visibility(t.Public), CreatorGuestID: string(t.Creator),
		CreatorAddress: pgtype.Text{String: t.CreatorAddress, Valid: t.CreatorAddress != ""},
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return 0, ErrCodeTaken
	}
	if err != nil {
		return 0, fmt.Errorf("create table: %w", err)
	}
	return id, nil
}

// SaveBetweenHands writes the snapshot in one transaction. Seats are cleared
// first so a seat or nickname that changed hands does not trip the unique
// indexes while the players are written one by one.
func (s *PgStore) SaveBetweenHands(ctx context.Context, snap Snapshot) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		t := snap.Table
		if err := q.UpdateTable(ctx, db.UpdateTableParams{
			ID: t.ID, DealerSeat: int16(t.DealerSeat), HandSeq: t.HandSeq,
			Status: string(t.Status), ClosedAt: timestamptz(t.ClosedAt), HostGuestID: string(t.Host),
		}); err != nil {
			return err
		}
		if err := q.ClearTableSeats(ctx, t.ID); err != nil {
			return err
		}
		for _, p := range snap.Players {
			seat := pgtype.Int2{Int16: int16(p.Seat), Valid: p.Seat >= 0}
			if err := q.UpsertTablePlayer(ctx, db.UpsertTablePlayerParams{
				TableID: t.ID, GuestID: string(p.Guest), Nickname: p.Nickname, NicknameKey: p.NicknameKey,
				Seat: seat, Stack: p.Stack, Status: string(p.Status), TimeoutsInARow: int16(p.TimeoutsInARow),
				BotLevel: pgtype.Text{String: string(p.BotLevel), Valid: p.BotLevel != ""},
				SatSeq:   p.SatSeq, ExitAfterHand: p.ExitAfterHand, Played: p.Played,
			}); err != nil {
				return err
			}
		}
		for _, e := range snap.Ledger {
			if err := q.InsertLedgerEntry(ctx, db.InsertLedgerEntryParams{
				TableID: t.ID, Seq: e.Seq, GuestID: string(e.Guest), Kind: string(e.Kind),
				Amount: e.Amount, CreatedAt: timestamptz(&e.CreatedAt),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("save table: %w", err)
	}
	return nil
}

func (s *PgStore) LoadOpenTables(ctx context.Context) ([]Snapshot, error) {
	rows, err := s.q.ListOpenTables(ctx)
	if err != nil {
		return nil, fmt.Errorf("list open tables: %w", err)
	}
	out := make([]Snapshot, 0, len(rows))
	for _, r := range rows {
		snap, err := s.load(ctx, r)
		if err != nil {
			return nil, err
		}
		out = append(out, snap)
	}
	return out, nil
}

func (s *PgStore) LoadTable(ctx context.Context, code string) (Snapshot, error) {
	r, err := s.q.GetTableByCode(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return Snapshot{}, ErrNotFound
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("get table: %w", err)
	}
	return s.load(ctx, r)
}

func (s *PgStore) load(ctx context.Context, r db.Table) (Snapshot, error) {
	snap := Snapshot{Table: TableRecord{
		ID: r.ID, Code: r.Code, Name: r.Name, SmallBlind: r.SmallBlind, BigBlind: r.BigBlind,
		SeatCount: int(r.SeatCount), Host: account.GuestID(r.HostGuestID), Status: TableStatus(r.Status),
		DealerSeat: int(r.DealerSeat), HandSeq: r.HandSeq,
		Creator: account.GuestID(r.CreatorGuestID), Public: r.Visibility == visibility(true),
		CreatorAddress: r.CreatorAddress.String,
	}}
	if r.ClosedAt.Valid {
		at := r.ClosedAt.Time.UTC()
		snap.Table.ClosedAt = &at
	}
	players, err := s.q.ListTablePlayers(ctx, r.ID)
	if err != nil {
		return Snapshot{}, fmt.Errorf("list players: %w", err)
	}
	for _, p := range players {
		seat := -1
		if p.Seat.Valid {
			seat = int(p.Seat.Int16)
		}
		snap.Players = append(snap.Players, PlayerRecord{
			Guest: account.GuestID(p.GuestID), Nickname: p.Nickname, NicknameKey: p.NicknameKey,
			Seat: seat, Stack: p.Stack, Status: PlayerStatus(p.Status), TimeoutsInARow: int(p.TimeoutsInARow),
			BotLevel: bot.Level(p.BotLevel.String), SatSeq: p.SatSeq, ExitAfterHand: p.ExitAfterHand, Played: p.Played,
		})
	}
	entries, err := s.q.ListLedgerEntries(ctx, r.ID)
	if err != nil {
		return Snapshot{}, fmt.Errorf("list ledger: %w", err)
	}
	for _, e := range entries {
		snap.Ledger = append(snap.Ledger, LedgerEntry{
			Seq: e.Seq, Guest: account.GuestID(e.GuestID), Kind: EntryKind(e.Kind),
			Amount: e.Amount, CreatedAt: e.CreatedAt.Time.UTC(),
		})
	}
	return snap, nil
}

// visibility is the stored form of Public.
func visibility(public bool) string {
	if public {
		return "public"
	}
	return "private"
}

func timestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}
