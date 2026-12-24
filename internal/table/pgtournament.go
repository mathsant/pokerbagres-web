package table

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

const chipKindTournament = "tournament"

// OpenTournamentTable stores, within the caller's transaction, the table of a
// tournament that is about to start, with the players in the order of the
// seats. Registry.StartTournament runs it after the commit.
func OpenTournamentTable(ctx context.Context, q *db.Queries, name string, s tournament.Structure, players []wallet.AccountID) (code string, id int64, err error) {
	if code, err = freeCode(ctx, q); err != nil {
		return "", 0, err
	}
	blinds := s.Blinds(0)
	id, err = q.CreateTable(ctx, db.CreateTableParams{
		Code: code, Name: name, SmallBlind: blinds.Small, BigBlind: blinds.Big,
		SeatCount: int16(len(players)), Visibility: visibility(false), ChipKind: chipKindTournament,
	})
	if err != nil {
		return "", 0, fmt.Errorf("create table: %w", err)
	}
	// The first hand moves the button from a random seat: still random.
	if err := q.UpdateTable(ctx, db.UpdateTableParams{
		ID: id, DealerSeat: int16(rand.IntN(len(players))), Status: string(TableOpen),
	}); err != nil {
		return "", 0, err
	}
	for seat, p := range players {
		a, err := q.GetAccount(ctx, int64(p))
		if err != nil {
			return "", 0, fmt.Errorf("get account: %w", err)
		}
		if err := q.UpsertTablePlayer(ctx, db.UpsertTablePlayerParams{
			TableID: id, GuestID: string(AccountPlayer(p)),
			Nickname: a.Nickname.String, NicknameKey: a.NicknameKey.String, Seat: pgtype.Int2{Int16: int16(seat), Valid: true},
			Stack: s.StartingStack, Status: string(StatusActive), SatSeq: int64(seat + 1),
		}); err != nil {
			return "", 0, err
		}
	}
	return code, id, nil
}

// freeCode draws an invite code no table uses. A repeated one inside the
// transaction would end it.
func freeCode(ctx context.Context, q *db.Queries) (string, error) {
	for {
		code := NewCode()
		_, err := q.GetTableByCode(ctx, code)
		if errors.Is(err, pgx.ErrNoRows) {
			return code, nil
		}
		if err != nil {
			return "", err
		}
	}
}

// saveTournament writes the tournament within the transaction of its table
// and pays the prizes of who just ended.
func saveTournament(ctx context.Context, q *db.Queries, r TournamentRecord) error {
	var prizes []wallet.Posting
	for _, e := range r.Entries {
		id, ok := accountOf(e.Player)
		if !ok {
			return fmt.Errorf("entry %d of a tournament has no account", e.ID)
		}
		if e.Unpaid && e.Prize > 0 {
			prizes = append(prizes, wallet.Posting{
				Account: id, Kind: wallet.TournamentPrize, Amount: e.Prize, TournamentID: r.ID,
				Key: fmt.Sprintf("tournament:prize:%d", e.ID), At: e.EndedAt,
			})
		}
	}
	// Accounts are locked before anything else, as at wallet tables.
	if err := wallet.Post(ctx, q, prizes); err != nil {
		return err
	}
	for _, e := range r.Entries {
		if !e.Unpaid {
			continue
		}
		if err := q.EndTournamentPlayer(ctx, db.EndTournamentPlayerParams{
			ID: e.ID, Position: pgtype.Int2{Int16: int16(e.Position), Valid: true}, Prize: e.Prize, EndedAt: timestamptz(&e.EndedAt),
		}); err != nil {
			return err
		}
	}
	var hand []byte
	if r.WinningHand != nil {
		var err error
		if hand, err = json.Marshal(r.WinningHand); err != nil {
			return err
		}
	}
	return q.SaveTournament(ctx, db.SaveTournamentParams{
		ID: r.ID, Status: string(r.Status), LevelElapsedMs: r.Elapsed.Milliseconds(), WinningHand: hand,
		FinishedAt: pgtype.Timestamptz{Time: r.FinishedAt, Valid: !r.FinishedAt.IsZero()},
	})
}

func (s *PgStore) loadTournament(ctx context.Context, tableID int64) (*TournamentRecord, error) {
	row, err := s.q.GetTournamentByTable(ctx, pgtype.Int8{Int64: tableID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("get tournament: %w", err)
	}
	r := &TournamentRecord{
		ID: row.ID, BuyIn: row.BuyIn, Status: tournament.Status(row.Status),
		Elapsed: time.Duration(row.LevelElapsedMs) * time.Millisecond, FinishedAt: row.FinishedAt.Time.UTC(),
	}
	if err := json.Unmarshal(row.Structure, &r.Structure); err != nil {
		return nil, fmt.Errorf("structure of the tournament: %w", err)
	}
	if row.WinningHand != nil {
		if err := json.Unmarshal(row.WinningHand, &r.WinningHand); err != nil {
			return nil, fmt.Errorf("winning hand: %w", err)
		}
	}
	players, err := s.q.ListTournamentPlayers(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("list tournament players: %w", err)
	}
	for _, p := range players {
		r.Entries = append(r.Entries, TournamentEntry{
			ID: p.ID, Player: AccountPlayer(wallet.AccountID(p.AccountID)), Position: int(p.Position.Int16),
			Prize: p.Prize, EndedAt: p.EndedAt.Time.UTC(),
		})
	}
	return r, nil
}
