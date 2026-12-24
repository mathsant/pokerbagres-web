package league

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// Status of a match, as stored. Whether a started one goes on, ended or was
// cancelled is the status of its tournament.
const (
	statusScheduled = "scheduled"
	statusStarted   = "started"
	statusMissed    = "missed"
	statusCancelled = "cancelled"
)

const (
	maxAhead  = 365 * 24 * time.Hour
	lateLimit = time.Hour // of the server coming back: later, the match is off

	opTimeout = 10 * time.Second // of a round of the scheduler
	longWait  = time.Minute      // between rounds with nothing due
	shortWait = time.Second      // with a match waiting for people
)

// Schedule marks a match, to the minute. Asking twice makes one.
func (s *Service) Schedule(ctx context.Context, by wallet.AccountID, leagueID int64, at time.Time) error {
	at = at.UTC().Truncate(time.Minute)
	err := s.organize(ctx, by, leagueID, func(q *db.Queries) error {
		if now := time.Now(); !at.After(now) || at.After(now.Add(maxAhead)) {
			return ErrInvalidTime
		}
		season, err := lastSeason(ctx, q, leagueID)
		if err != nil {
			return err
		}
		if isOver(season) {
			return ErrSeasonOver
		}
		open, err := q.ListOpenMatches(ctx, season.ID)
		if err != nil {
			return err
		}
		for _, m := range open {
			if m.Status == statusScheduled && m.StartsAt.Time.Equal(at) {
				return nil
			}
		}
		if season.Played+int64(len(open)) >= int64(season.Matches) {
			return ErrSeasonFull
		}
		return q.ScheduleMatch(ctx, db.ScheduleMatchParams{SeasonID: season.ID, StartsAt: timestamptz(at), CreatedAt: timestamptz(time.Now())})
	})
	if err == nil {
		s.poke()
	}
	return err
}

// CancelMatch calls off a match that did not start.
func (s *Service) CancelMatch(ctx context.Context, by wallet.AccountID, leagueID, matchID int64) error {
	return s.organize(ctx, by, leagueID, func(q *db.Queries) error {
		if err := scheduled(ctx, q, leagueID, matchID); err != nil {
			return err
		}
		return q.SetMatchStatus(ctx, db.SetMatchStatusParams{ID: matchID, Status: statusCancelled})
	})
}

// Confirm says whether the member will play a match. Saying it again changes
// nothing.
func (s *Service) Confirm(ctx context.Context, by wallet.AccountID, leagueID, matchID int64, going bool) error {
	return s.change(ctx, by, leagueID, func(q *db.Queries, _ db.League) error {
		if err := scheduled(ctx, q, leagueID, matchID); err != nil {
			return err
		}
		if !going {
			return q.Unconfirm(ctx, db.UnconfirmParams{MatchID: matchID, AccountID: int64(by)})
		}
		rows, err := q.ListConfirmations(ctx, []int64{matchID})
		if err != nil {
			return err
		}
		if slices.ContainsFunc(rows, func(r db.ListConfirmationsRow) bool { return r.AccountID == int64(by) }) {
			return nil
		}
		if len(rows) >= s.cfg.Seats {
			return ErrMatchFull
		}
		return q.Confirm(ctx, db.ConfirmParams{MatchID: matchID, AccountID: int64(by), ConfirmedAt: timestamptz(time.Now())})
	})
}

// scheduled refuses a match that is not still to start. The caller holds the
// league.
func scheduled(ctx context.Context, q *db.Queries, leagueID, matchID int64) error {
	m, err := q.GetMatch(ctx, db.GetMatchParams{ID: matchID, LeagueID: leagueID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMatchNotOpen
	}
	if err != nil {
		return err
	}
	if m.Status != statusScheduled {
		return ErrMatchNotOpen
	}
	return nil
}

// Open starts the scheduler: call it after Registry.Load.
func (s *Service) Open() {
	ctx, stop := context.WithCancel(context.Background())
	s.stop = stop
	go s.run(ctx)
}

// Close ends the scheduler and waits for it. Call it only after Open.
func (s *Service) Close() {
	s.stop()
	<-s.done
}

// poke makes the scheduler look again now.
func (s *Service) poke() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// run starts the matches whose time has come. One goroutine does it for every
// league, so a match never starts twice.
func (s *Service) run(ctx context.Context) {
	defer close(s.done)
	var unopened []opened // tables stored but not running yet
	for {
		wait, err := s.round(ctx, &unopened)
		if err != nil && ctx.Err() == nil {
			s.log.Error("start matches", "error", err)
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return // the next start of the server loads the tables
		case <-s.wake:
			timer.Stop()
		case <-timer.C:
		}
	}
}

// opened is the table of a match that just started.
type opened struct {
	code    string
	players []wallet.AccountID
}

// round looks once at every match that is due, and says when to look again.
func (s *Service) round(ctx context.Context, unopened *[]opened) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	due, err := s.q.ListDueMatches(ctx, timestamptz(time.Now()))
	if err != nil {
		return shortWait, fmt.Errorf("list due matches: %w", err)
	}
	var failed error
	waiting := false
	for _, m := range due {
		o, settled, err := s.settle(ctx, m)
		if o != nil {
			// Even on error: the answer to the commit may be what was lost.
			*unopened = append(*unopened, *o)
		}
		failed = errors.Join(failed, err)
		waiting = waiting || !settled
	}
	*unopened = slices.DeleteFunc(*unopened, func(o opened) bool {
		err := s.reg.StartTournament(ctx, o.code)
		if err != nil && !errors.Is(err, table.ErrNotFound) {
			failed = errors.Join(failed, err)
			return false
		}
		s.presence.Notify(o.players)
		return true
	})
	if waiting || failed != nil || len(*unopened) > 0 {
		return shortWait, failed
	}
	next, err := s.q.NextMatchAt(ctx, timestamptz(time.Now()))
	if err != nil {
		return shortWait, fmt.Errorf("next match: %w", err)
	}
	if next.Valid {
		return min(longWait, max(0, time.Until(next.Time))), nil
	}
	return longWait, nil
}

// waitsUntil is the end of the time a match waits for who confirmed. After a
// restart it begins again: nobody could be connected.
func (s *Service) waitsUntil(startsAt time.Time) time.Time {
	from := startsAt
	if s.startedAt.After(from) {
		from = s.startedAt
	}
	return from.Add(s.cfg.StartGrace)
}

// settle starts a match that is due, calls it off, or leaves it waiting.
func (s *Service) settle(ctx context.Context, m db.ListDueMatchesRow) (o *opened, settled bool, err error) {
	if s.startedAt.After(m.StartsAt.Time.Add(lateLimit)) {
		return nil, true, s.miss(ctx, m)
	}
	confirmed, err := s.confirmed(ctx, s.q, m.ID)
	if err != nil {
		return nil, false, err
	}
	var present []wallet.AccountID
	for _, id := range confirmed {
		if s.presence.Connected(id) {
			present = append(present, id)
		}
	}
	over := !time.Now().Before(s.waitsUntil(m.StartsAt.Time))
	switch {
	case len(present) >= minPlayers && (over || len(present) == len(confirmed)):
		return s.start(ctx, m, confirmed, present)
	case over:
		return nil, true, s.miss(ctx, m)
	}
	return nil, false, nil
}

// confirmed is in the order they confirmed.
func (s *Service) confirmed(ctx context.Context, q *db.Queries, matchID int64) ([]wallet.AccountID, error) {
	rows, err := q.ListConfirmations(ctx, []int64{matchID})
	if err != nil {
		return nil, fmt.Errorf("list confirmations: %w", err)
	}
	ids := make([]wallet.AccountID, len(rows))
	for i, r := range rows {
		ids[i] = wallet.AccountID(r.AccountID)
	}
	return ids, nil
}

// errChanged: who confirmed changed since it was read; the next round decides.
var errChanged = errors.New("league: confirmations changed")

// start turns the players into the table of a tournament with no buy-in.
func (s *Service) start(ctx context.Context, m db.ListDueMatchesRow, confirmed, players []wallet.AccountID) (*opened, bool, error) {
	code := ""
	err := s.tx(ctx, func(q *db.Queries) error {
		// Nobody can delete the account, nor change the nickname, meanwhile.
		for _, id := range slices.Sorted(slices.Values(players)) {
			if _, err := wallet.Lock(ctx, q, id); errors.Is(err, wallet.ErrAccountGone) {
				return errChanged
			} else if err != nil {
				return err
			}
		}
		if _, err := q.LockLeague(ctx, m.LeagueID); err != nil {
			return err
		}
		if err := scheduled(ctx, q, m.LeagueID, m.ID); err != nil {
			return errChanged
		}
		now, err := s.confirmed(ctx, q, m.ID)
		if err != nil {
			return err
		}
		if !slices.Equal(now, confirmed) {
			return errChanged
		}
		structure := s.cfg.structureFor(len(players))
		stored, err := json.Marshal(structure)
		if err != nil {
			return err
		}
		tableCode, tableID, err := table.OpenTournamentTable(ctx, q, m.Name, structure, players)
		if err != nil {
			return err
		}
		at := timestamptz(time.Now())
		id, err := q.CreateMatchTournament(ctx, db.CreateMatchTournamentParams{
			SeatCount: int16(len(players)), Structure: stored, TableID: pgtype.Int8{Int64: tableID, Valid: true}, CreatedAt: at,
		})
		if err != nil {
			return fmt.Errorf("create tournament: %w", err)
		}
		for seat, p := range players {
			if err := q.EnterMatchTournament(ctx, db.EnterMatchTournamentParams{
				TournamentID: id, AccountID: int64(p), Seat: pgtype.Int2{Int16: int16(seat), Valid: true}, JoinedAt: at,
			}); err != nil {
				return fmt.Errorf("enter tournament: %w", err)
			}
		}
		code = tableCode
		return q.SetMatchStatus(ctx, db.SetMatchStatusParams{
			ID: m.ID, Status: statusStarted, TournamentID: pgtype.Int8{Int64: id, Valid: true},
		})
	})
	if errors.Is(err, errChanged) {
		return nil, false, nil
	}
	if code == "" {
		return nil, false, err
	}
	s.log.Info("match started", "match", m.ID, "players", len(players), "absent", len(confirmed)-len(players))
	return &opened{code: code, players: players}, err == nil, err
}

// miss calls off a match for lack of people.
func (s *Service) miss(ctx context.Context, m db.ListDueMatchesRow) error {
	return s.tx(ctx, func(q *db.Queries) error {
		if _, err := q.LockLeague(ctx, m.LeagueID); err != nil {
			return err
		}
		if err := scheduled(ctx, q, m.LeagueID, m.ID); errors.Is(err, ErrMatchNotOpen) {
			return nil
		} else if err != nil {
			return err
		}
		s.log.Info("match missed", "match", m.ID)
		return q.SetMatchStatus(ctx, db.SetMatchStatusParams{ID: m.ID, Status: statusMissed})
	})
}
