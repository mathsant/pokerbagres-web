package league

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

var (
	// ErrNotFound: no such league, or not for this account.
	ErrNotFound       = errors.New("league: not found")
	ErrNotOrganizer   = errors.New("league: only the organizer may do this")
	ErrInvalidName    = errors.New("league: invalid name")
	ErrInvalidCount   = errors.New("league: invalid number of matches")
	ErrInvalidTime    = errors.New("league: invalid time of a match")
	ErrInviteNotFound = errors.New("league: no such invite")
	ErrLeagueFull     = errors.New("league: full")
	ErrTooManyLeagues = errors.New("league: the account is in too many leagues")
	ErrSeasonFull     = errors.New("league: every match of the season is scheduled")
	ErrSeasonOver     = errors.New("league: the season is over")
	ErrSeasonRunning  = errors.New("league: the season is not over")
	ErrMatchRunning   = errors.New("league: a match is being played")
	ErrMatchFull      = errors.New("league: the match is full")
	ErrMatchNotOpen   = errors.New("league: the match is not open")
)

const (
	maxNameRunes = 24
	maxMatches   = 30 // of a season
)

// Service keeps the leagues in the database and starts the matches when their
// time comes. It is safe for concurrent use.
//
// Transactions lock accounts first, in ascending order, then the league.
type Service struct {
	pool     *pgxpool.Pool
	q        *db.Queries
	cfg      Config
	reg      *table.Registry
	presence *account.Presence
	log      *slog.Logger

	startedAt time.Time // of the server: absent people get time to come back
	wake      chan struct{}
	stop      context.CancelFunc // set by Open
	done      chan struct{}
}

// New returns a Service. Open starts the matches.
func New(pool *pgxpool.Pool, cfg Config, reg *table.Registry, presence *account.Presence, log *slog.Logger) *Service {
	return &Service{
		pool: pool, q: db.New(pool), cfg: cfg, reg: reg, presence: presence, log: log,
		startedAt: time.Now(), wake: make(chan struct{}, 1), done: make(chan struct{}),
	}
}

// Create makes a league with its first season. The account is its organizer.
func (s *Service) Create(ctx context.Context, by wallet.AccountID, name string, matches int) (id int64, err error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n == 0 || n > maxNameRunes {
		return 0, ErrInvalidName
	}
	if matches < 1 || matches > maxMatches {
		return 0, ErrInvalidCount
	}
	err = s.tx(ctx, func(q *db.Queries) error {
		if err := s.checkLeagues(ctx, q, by); err != nil {
			return err
		}
		code, err := newInvite(ctx, q)
		if err != nil {
			return err
		}
		now := timestamptz(time.Now())
		id, err = q.CreateLeague(ctx, db.CreateLeagueParams{
			Name: name, InviteCode: code, OrganizerID: pgtype.Int8{Int64: int64(by), Valid: true}, CreatedAt: now,
		})
		if err != nil {
			return err
		}
		if _, err := q.JoinLeague(ctx, db.JoinLeagueParams{LeagueID: id, AccountID: int64(by), JoinedAt: now}); err != nil {
			return err
		}
		return s.createSeason(ctx, q, id, 1, matches)
	})
	return id, err
}

// checkLeagues holds the account and refuses one more league over the limit.
func (s *Service) checkLeagues(ctx context.Context, q *db.Queries, id wallet.AccountID) error {
	if _, err := wallet.Lock(ctx, q, id); err != nil {
		return err
	}
	n, err := q.CountAccountLeagues(ctx, int64(id))
	if err != nil {
		return err
	}
	if n >= int64(s.cfg.MaxLeagues) {
		return ErrTooManyLeagues
	}
	return nil
}

func (s *Service) createSeason(ctx context.Context, q *db.Queries, leagueID int64, number int32, matches int) error {
	return q.CreateSeason(ctx, db.CreateSeasonParams{
		LeagueID: leagueID, Number: number, Matches: int32(matches), WinBonus: int32(s.cfg.WinBonus), StartedAt: timestamptz(time.Now()),
	})
}

// newInvite draws a code no league uses.
func newInvite(ctx context.Context, q *db.Queries) (string, error) {
	for {
		code := table.NewCode()
		_, err := q.GetLeagueByInvite(ctx, code)
		if errors.Is(err, pgx.ErrNoRows) {
			return code, nil
		}
		if err != nil {
			return "", err
		}
	}
}

// Invite is what an invite shows. LeagueID is 0 for who is not a member.
type Invite struct {
	Name     string
	Members  int
	LeagueID int64
}

// Invite describes the league of a code; you is 0 with no account.
func (s *Service) Invite(ctx context.Context, code string, you wallet.AccountID) (Invite, error) {
	l, err := s.q.GetLeagueByInvite(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !l.OrganizerID.Valid {
		return Invite{}, ErrInviteNotFound
	}
	if err != nil {
		return Invite{}, fmt.Errorf("get invite: %w", err)
	}
	n, err := s.q.CountLeagueMembers(ctx, l.ID)
	if err != nil {
		return Invite{}, fmt.Errorf("count members: %w", err)
	}
	in, err := s.q.IsLeagueMember(ctx, db.IsLeagueMemberParams{LeagueID: l.ID, AccountID: int64(you)})
	if err != nil {
		return Invite{}, fmt.Errorf("find member: %w", err)
	}
	inv := Invite{Name: l.Name, Members: int(n)}
	if in {
		inv.LeagueID = l.ID
	}
	return inv, nil
}

// Join makes the account a member. Joining again changes nothing.
func (s *Service) Join(ctx context.Context, by wallet.AccountID, code string) (id int64, err error) {
	err = s.tx(ctx, func(q *db.Queries) error {
		limit := s.checkLeagues(ctx, q, by)
		if limit != nil && !errors.Is(limit, ErrTooManyLeagues) {
			return limit
		}
		found, err := q.GetLeagueByInvite(ctx, code)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInviteNotFound
		}
		if err != nil {
			return err
		}
		l, err := q.LockLeague(ctx, found.ID)
		if err != nil {
			return err
		}
		if l.InviteCode != code || !l.OrganizerID.Valid { // changed meanwhile
			return ErrInviteNotFound
		}
		id = l.ID
		in, err := q.IsLeagueMember(ctx, db.IsLeagueMemberParams{LeagueID: id, AccountID: int64(by)})
		if err != nil || in {
			return err
		}
		if limit != nil {
			return limit
		}
		n, err := q.CountLeagueMembers(ctx, id)
		if err != nil {
			return err
		}
		if n >= int64(s.cfg.MaxMembers) {
			return ErrLeagueFull
		}
		_, err = q.JoinLeague(ctx, db.JoinLeagueParams{LeagueID: id, AccountID: int64(by), JoinedAt: timestamptz(time.Now())})
		return err
	})
	return id, err
}

// ChangeInvite makes the old invite useless.
func (s *Service) ChangeInvite(ctx context.Context, by wallet.AccountID, leagueID int64) error {
	return s.organize(ctx, by, leagueID, func(q *db.Queries) error { return changeInvite(ctx, q, leagueID) })
}

func changeInvite(ctx context.Context, q *db.Queries, leagueID int64) error {
	code, err := newInvite(ctx, q)
	if err != nil {
		return err
	}
	return q.SetLeagueInvite(ctx, db.SetLeagueInviteParams{ID: leagueID, InviteCode: code})
}

// RemoveMember takes out a member, whose points stay. Anyone may take out
// themselves; the organizer, anyone, and then the invite changes too.
func (s *Service) RemoveMember(ctx context.Context, by wallet.AccountID, leagueID, memberID int64) error {
	return s.change(ctx, by, leagueID, func(q *db.Queries, l db.League) error {
		members, err := q.ListLeagueMembers(ctx, leagueID)
		if err != nil {
			return err
		}
		for _, m := range members {
			if m.ID != memberID {
				continue
			}
			own := m.AccountID == int64(by)
			if !own && !organizes(l, by) {
				return ErrNotOrganizer
			}
			if err := q.LeaveLeagues(ctx, db.LeaveLeaguesParams{
				AccountID: m.AccountID, LeagueID: pgtype.Int8{Int64: leagueID, Valid: true}, Now: timestamptz(time.Now()),
			}); err != nil {
				return err
			}
			if own {
				return nil
			}
			return changeInvite(ctx, q, leagueID)
		}
		if !organizes(l, by) {
			return ErrNotOrganizer
		}
		return nil // gone already
	})
}

// StartSeason opens the next season, from zero, once the last one is over.
func (s *Service) StartSeason(ctx context.Context, by wallet.AccountID, leagueID int64, matches int) error {
	return s.organize(ctx, by, leagueID, func(q *db.Queries) error {
		if matches < 1 || matches > maxMatches {
			return ErrInvalidCount
		}
		last, err := lastSeason(ctx, q, leagueID)
		if err != nil {
			return err
		}
		if !isOver(last) {
			return ErrSeasonRunning
		}
		return s.createSeason(ctx, q, leagueID, last.Number+1, matches)
	})
}

// EndSeason ends the season before its last match.
func (s *Service) EndSeason(ctx context.Context, by wallet.AccountID, leagueID int64) error {
	return s.organize(ctx, by, leagueID, func(q *db.Queries) error {
		last, err := lastSeason(ctx, q, leagueID)
		switch {
		case err != nil:
			return err
		case isOver(last):
			return ErrSeasonOver
		case last.Running > 0:
			return ErrMatchRunning
		}
		if err := q.CancelScheduledMatches(ctx, last.ID); err != nil {
			return err
		}
		return q.EndSeason(ctx, db.EndSeasonParams{ID: last.ID, EndedAt: timestamptz(time.Now())})
	})
}

func lastSeason(ctx context.Context, q *db.Queries, leagueID int64) (db.ListSeasonsRow, error) {
	seasons, err := q.ListSeasons(ctx, leagueID)
	if err != nil {
		return db.ListSeasonsRow{}, fmt.Errorf("list seasons: %w", err)
	}
	return seasons[0], nil // every league is created with one
}

// isOver needs nothing written when the last match ends.
func isOver(s db.ListSeasonsRow) bool { return s.EndedAt.Valid || s.Played >= int64(s.Matches) }

func organizes(l db.League, id wallet.AccountID) bool {
	return l.OrganizerID.Valid && l.OrganizerID.Int64 == int64(id)
}

// change runs f holding the league, for a member of it.
func (s *Service) change(ctx context.Context, by wallet.AccountID, leagueID int64, f func(*db.Queries, db.League) error) error {
	return s.tx(ctx, func(q *db.Queries) error {
		l, err := q.LockLeague(ctx, leagueID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		in, err := q.IsLeagueMember(ctx, db.IsLeagueMemberParams{LeagueID: leagueID, AccountID: int64(by)})
		if err != nil {
			return err
		}
		if !in {
			return ErrNotFound
		}
		return f(q, l)
	})
}

// organize is change for what only the organizer does.
func (s *Service) organize(ctx context.Context, by wallet.AccountID, leagueID int64, f func(*db.Queries) error) error {
	return s.change(ctx, by, leagueID, func(q *db.Queries, l db.League) error {
		if !organizes(l, by) {
			return ErrNotOrganizer
		}
		return f(q)
	})
}

func (s *Service) tx(ctx context.Context, f func(*db.Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return f(s.q.WithTx(tx)) })
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}
