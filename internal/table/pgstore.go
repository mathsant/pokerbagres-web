package table

import (
	"context"
	"encoding/json"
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
	"github.com/mathsant/pokerbagres-web/internal/wallet"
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
	night, err := nightJSON(t.night())
	if err != nil {
		return 0, err
	}
	id, err := s.q.CreateTable(ctx, db.CreateTableParams{
		Code: t.Code, Name: t.Name, SmallBlind: t.SmallBlind, BigBlind: t.BigBlind,
		SeatCount: int16(t.SeatCount), HostGuestID: string(t.Host),
		Visibility: visibility(t.Public), CreatorGuestID: string(t.Creator),
		CreatorAddress: pgtype.Text{String: t.CreatorAddress, Valid: t.CreatorAddress != ""},
		ChipKind:       chipKind(t.Wallet), RevealHands: t.RevealHands, NightStats: night, NoRebuy: t.NoRebuy,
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
	night, err := nightJSON(snap.Night)
	if err != nil {
		return err
	}
	match, err := matchJSON(snap.Match)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		t := snap.Table
		if t.Wallet {
			// First, so accounts are always locked before rows of players:
			// deleting an account does the same.
			if err := moveWalletChips(ctx, q, snap); err != nil {
				return err
			}
		}
		if snap.Tournament != nil {
			if err := saveTournament(ctx, q, *snap.Tournament); err != nil {
				return err
			}
		}
		if err := q.UpdateTable(ctx, db.UpdateTableParams{
			ID: t.ID, DealerSeat: int16(t.DealerSeat), HandSeq: t.HandSeq,
			Status: string(t.Status), ClosedAt: timestamptz(t.ClosedAt), HostGuestID: string(t.Host),
			Closing: t.Closing, NightStats: night, MatchState: match,
			FirstHandAt: pgtype.Timestamptz{Time: t.FirstHandAt, Valid: !t.FirstHandAt.IsZero()},
		}); err != nil {
			return err
		}
		if err := q.ClearTableSeats(ctx, t.ID); err != nil {
			return err
		}
		for _, p := range snap.Players {
			seat := pgtype.Int2{Int16: int16(p.Seat), Valid: p.Seat >= 0}
			acct, isAccount := accountOf(p.Guest)
			if err := q.UpsertTablePlayer(ctx, db.UpsertTablePlayerParams{
				TableID: t.ID, GuestID: string(p.Guest), Nickname: p.Nickname, NicknameKey: p.NicknameKey,
				Seat: seat, Stack: p.Stack, Status: string(p.Status), TimeoutsInARow: int16(p.TimeoutsInARow),
				BotLevel: pgtype.Text{String: string(p.BotLevel), Valid: p.BotLevel != ""},
				SatSeq:   p.SatSeq, ExitAfterHand: p.ExitAfterHand, Played: p.Played,
				AccountID: pgtype.Int8{Int64: int64(acct), Valid: isAccount && t.Wallet},
				LeftAt:    pgtype.Timestamptz{Time: p.LeftAt, Valid: !p.LeftAt.IsZero()}, LeftStack: p.LeftStack,
				HandsWon: int32(p.HandsWon),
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
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "table_players_account_seat_idx" {
		return errAccountSeated
	}
	if err != nil {
		return fmt.Errorf("save table: %w", err)
	}
	return nil
}

// moveWalletChips books in the wallets the entries of the table ledger not
// booked yet: a buy-in leaves the wallet, a cash-out comes back. This is the
// only place where chips cross between the two (research W3).
func moveWalletChips(ctx context.Context, q *db.Queries, snap Snapshot) error {
	var postings []wallet.Posting
	for _, e := range snap.Ledger {
		id, ok := accountOf(e.Guest)
		if !ok {
			return fmt.Errorf("entry %d of a wallet table has no account", e.Seq)
		}
		p := wallet.Posting{
			Account: id, Kind: wallet.TableCashOut, Amount: e.Amount, TableID: snap.Table.ID,
			Key: fmt.Sprintf("table:%d:%d", snap.Table.ID, e.Seq), At: e.CreatedAt,
		}
		if e.Kind == BuyIn {
			p.Kind, p.Amount = wallet.TableBuyIn, -e.Amount
		}
		if p.Amount != 0 {
			postings = append(postings, p)
		}
	}
	if err := wallet.Post(ctx, q, postings); err != nil {
		return err
	}
	// The accounts are locked now: the nickname read before the buy-in must
	// still be theirs.
	for _, e := range snap.Ledger {
		if e.Kind != BuyIn {
			continue
		}
		id, _ := accountOf(e.Guest)
		a, err := q.GetAccount(ctx, int64(id))
		if err != nil {
			return err
		}
		for _, p := range snap.Players {
			if p.Guest == e.Guest && p.NicknameKey != a.NicknameKey.String {
				return errAccountChanged
			}
		}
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
		CreatorAddress: r.CreatorAddress.String, Wallet: r.ChipKind == chipKind(true), Closing: r.Closing,
		RevealHands: r.RevealHands, NoRebuy: r.NoRebuy, CreatedAt: r.CreatedAt.Time.UTC(),
	}}
	if r.NightStats != nil {
		if err := json.Unmarshal(r.NightStats, &snap.Night); err != nil {
			return Snapshot{}, fmt.Errorf("read night stats: %w", err)
		}
	}
	if r.MatchState != nil {
		if err := json.Unmarshal(r.MatchState, &snap.Match); err != nil {
			return Snapshot{}, fmt.Errorf("read match: %w", err)
		}
	}
	if r.FirstHandAt.Valid {
		snap.Table.FirstHandAt = r.FirstHandAt.Time.UTC()
	}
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
			LeftStack: p.LeftStack, Anonymized: p.Anonymized, HandsWon: int(p.HandsWon),
		})
		if p.LeftAt.Valid {
			snap.Players[len(snap.Players)-1].LeftAt = p.LeftAt.Time.UTC()
		}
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
	if r.ChipKind == chipKindTournament {
		if snap.Tournament, err = s.loadTournament(ctx, r.ID); err != nil {
			return Snapshot{}, err
		}
	}
	return snap, nil
}

// nightJSON is the stored form of n: null when the table keeps no night.
func nightJSON(n *NightStats) ([]byte, error) {
	if n == nil {
		return nil, nil
	}
	b, err := json.Marshal(n)
	if err != nil {
		return nil, fmt.Errorf("write night stats: %w", err)
	}
	return b, nil
}

// matchJSON is the stored form of m: null until the match starts.
func matchJSON(m *MatchRecord) ([]byte, error) {
	if m == nil {
		return nil, nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("write match: %w", err)
	}
	return b, nil
}

// visibility is the stored form of Public.
func visibility(public bool) string {
	if public {
		return "public"
	}
	return "private"
}

// chipKind is the stored form of Wallet.
func chipKind(wallet bool) string {
	if wallet {
		return "wallet"
	}
	return "table"
}

func timestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}
