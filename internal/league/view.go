package league

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// Summary is one league of an account.
type Summary struct {
	ID      int64
	Name    string
	Members int
	NextAt  time.Time // of the next match; zero with none
}

// View is what a member sees of a league. A Nickname is "" when the account
// was deleted.
type View struct {
	ID         int64
	Name       string
	InviteCode string
	Organizer  bool // you are
	Members    []Member

	Season    int32
	WinBonus  int // points of the winner besides one for each opponent
	Matches   int
	Played    int
	Over      bool
	CanAdd    bool      // the season has room for another match
	Champions []string  // once over
	Missed    time.Time // of the last match, when not enough people came
	Ranking   []RankingRow
	Open      []OpenMatch
	Winners   []Winner // newest first
	Past      []PastSeason
}

// Member of a league. ID is of the membership, not of the account.
type Member struct {
	ID        int64
	Nickname  string
	Organizer bool
	You       bool
}

// RankingRow is a Row with the name of the player.
type RankingRow struct {
	Row
	Nickname string
	You      bool
}

// OpenMatch is to come, or being played when Code is not empty.
type OpenMatch struct {
	ID         int64
	StartsAt   time.Time
	WaitsUntil time.Time // not zero once it is time and people are missing
	Code       string
	Confirmed  []string
	Seats      int
	Going      bool // you confirmed
}

// Winner of one match.
type Winner struct {
	Code     string
	At       time.Time
	Nickname string
}

// PastSeason has more than one champion when they tie in everything.
type PastSeason struct {
	Number    int32
	Champions []string
}

// List returns the leagues of an account.
func (s *Service) List(ctx context.Context, you wallet.AccountID) ([]Summary, error) {
	rows, err := s.q.ListAccountLeagues(ctx, int64(you))
	if err != nil {
		return nil, fmt.Errorf("list leagues: %w", err)
	}
	list := make([]Summary, len(rows))
	for i, r := range rows {
		list[i] = Summary{ID: r.ID, Name: r.Name, Members: int(r.Members), NextAt: r.NextMatchAt.Time}
	}
	return list, nil
}

// View returns a league to a member.
func (s *Service) View(ctx context.Context, you wallet.AccountID, leagueID int64) (View, error) {
	l, err := s.q.GetLeague(ctx, leagueID)
	if errors.Is(err, pgx.ErrNoRows) {
		return View{}, ErrNotFound
	}
	if err != nil {
		return View{}, fmt.Errorf("get league: %w", err)
	}
	members, err := s.q.ListLeagueMembers(ctx, leagueID)
	if err != nil {
		return View{}, fmt.Errorf("list members: %w", err)
	}
	if !slices.ContainsFunc(members, func(m db.ListLeagueMembersRow) bool { return m.AccountID == int64(you) }) {
		return View{}, ErrNotFound
	}
	v := View{ID: l.ID, Name: l.Name, InviteCode: l.InviteCode, Organizer: organizes(l, you)}
	names := map[int64]string{}
	ids := make([]int64, len(members))
	for i, m := range members {
		ids[i], names[m.AccountID] = m.AccountID, m.Nickname.String
		v.Members = append(v.Members, Member{
			ID: m.ID, Nickname: m.Nickname.String,
			Organizer: organizes(l, wallet.AccountID(m.AccountID)), You: m.AccountID == int64(you),
		})
	}
	seasons, err := s.q.ListSeasons(ctx, leagueID)
	if err != nil {
		return View{}, fmt.Errorf("list seasons: %w", err)
	}
	finishes, err := s.q.ListLeagueFinishes(ctx, leagueID)
	if err != nil {
		return View{}, fmt.Errorf("list finishes: %w", err)
	}

	now := seasons[0]
	matches := map[int64][]Match{} // by season
	last := int64(0)
	for _, f := range finishes {
		names[f.AccountID] = f.Nickname.String
		if f.TournamentID != last {
			last = f.TournamentID
			matches[f.SeasonID] = append(matches[f.SeasonID], nil)
		}
		of := matches[f.SeasonID]
		of[len(of)-1] = append(of[len(of)-1], Finish{Player: f.AccountID, Position: int(f.Position.Int16)})
		if f.SeasonID == now.ID && f.Position.Int16 == 1 {
			v.Winners = append(v.Winners, Winner{Code: f.Code, At: f.StartsAt.Time, Nickname: f.Nickname.String})
		}
	}
	slices.Reverse(v.Winners)
	v.WinBonus = int(now.WinBonus)
	v.Season, v.Matches, v.Played, v.Over = now.Number, int(now.Matches), int(now.Played), isOver(now)
	v.CanAdd = !v.Over && now.Played+now.Running+now.Scheduled < int64(now.Matches)
	for _, r := range Ranking(matches[now.ID], ids, int(now.WinBonus)) {
		v.Ranking = append(v.Ranking, RankingRow{Row: r, Nickname: names[r.Player], You: r.Player == int64(you)})
	}
	champions := func(season db.ListSeasonsRow) (nicknames []string) {
		if len(matches[season.ID]) == 0 {
			return nil
		}
		for _, r := range Ranking(matches[season.ID], nil, int(season.WinBonus)) {
			if r.Position == 1 {
				nicknames = append(nicknames, names[r.Player])
			}
		}
		return nicknames
	}
	if v.Over {
		v.Champions = champions(now)
	}
	for _, p := range seasons[1:] {
		v.Past = append(v.Past, PastSeason{Number: p.Number, Champions: champions(p)})
	}
	if v.Over {
		return v, nil
	}
	if v.Open, err = s.openMatches(ctx, now.ID, you); err != nil {
		return View{}, err
	}
	m, err := s.q.GetLastMatch(ctx, now.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return View{}, fmt.Errorf("get last match: %w", err)
	}
	if m.Status == statusMissed {
		v.Missed = m.StartsAt.Time
	}
	return v, nil
}

func (s *Service) openMatches(ctx context.Context, seasonID int64, you wallet.AccountID) ([]OpenMatch, error) {
	rows, err := s.q.ListOpenMatches(ctx, seasonID)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	confirmed, err := s.q.ListConfirmations(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list confirmations: %w", err)
	}
	var list []OpenMatch
	for _, r := range rows {
		m := OpenMatch{ID: r.ID, StartsAt: r.StartsAt.Time, Code: r.Code.String, Seats: s.cfg.Seats}
		if r.Status == statusScheduled && !time.Now().Before(m.StartsAt) {
			m.WaitsUntil = s.waitsUntil(m.StartsAt)
		}
		for _, c := range confirmed {
			if c.MatchID == r.ID {
				m.Confirmed = append(m.Confirmed, c.Nickname.String)
				m.Going = m.Going || c.AccountID == int64(you)
			}
		}
		list = append(list, m)
	}
	return list, nil
}

// Result is how a match went, or goes.
type Result struct {
	Code        string
	LeagueID    int64 // 0 for who is no longer a member
	League      string
	StartsAt    time.Time
	Status      tournament.Status
	WinningHand *tournament.WinningHand // nil when it was not shown
	Players     []ResultPlayer          // still playing first, then by position
	Absent      []string                // confirmed and did not come
}

// ResultPlayer has Position 0 while playing, and when it was cancelled.
type ResultPlayer struct {
	Nickname string
	Position int
	Points   int
	You      bool
	HandsWon *int // nil when the table did not count them
}

// Result returns a match, by the code of its table, to a member of the league
// or someone who played it.
func (s *Service) Result(ctx context.Context, you wallet.AccountID, code string) (Result, error) {
	m, err := s.q.GetMatchByCode(ctx, db.GetMatchByCodeParams{Code: code, AccountID: int64(you)})
	if errors.Is(err, pgx.ErrNoRows) {
		return Result{}, ErrNotFound
	}
	if err != nil {
		return Result{}, fmt.Errorf("get match: %w", err)
	}
	r := Result{Code: code, League: m.Name, StartsAt: m.StartsAt.Time, Status: tournament.Status(m.Status)}
	if m.IsMember {
		r.LeagueID = m.LeagueID
	}
	if m.WinningHand != nil {
		if err := json.Unmarshal(m.WinningHand, &r.WinningHand); err != nil {
			return Result{}, fmt.Errorf("winning hand: %w", err)
		}
	}
	rows, err := s.q.ListTournamentResults(ctx, m.TournamentID.Int64)
	if err != nil {
		return Result{}, fmt.Errorf("list result: %w", err)
	}
	positions := make([]int, len(rows))
	for i, p := range rows {
		positions[i] = int(p.Position.Int16)
	}
	for i, p := range rows {
		rp := ResultPlayer{Nickname: p.Nickname, Position: positions[i], You: p.AccountID == int64(you)}
		if p.HandsCounted {
			n := int(p.HandsWon)
			rp.HandsWon = &n
		}
		if p.Anonymized {
			rp.Nickname = ""
		}
		// Who is out already has the points: the ones still in end ahead.
		if rp.Position > 0 && r.Status != tournament.Cancelled {
			rp.Points = Points(positions, rp.Position, int(m.WinBonus))
		}
		r.Players = append(r.Players, rp)
	}
	absent, err := s.q.ListAbsent(ctx, m.ID)
	if err != nil {
		return Result{}, fmt.Errorf("list absent: %w", err)
	}
	for _, a := range absent {
		r.Absent = append(r.Absent, a.String)
	}
	return r, nil
}

// ActiveMatch is a match the account still plays.
type ActiveMatch struct{ Code, League string }

// Active returns the newest one, or nil.
func (s *Service) Active(ctx context.Context, you wallet.AccountID) (*ActiveMatch, error) {
	m, err := s.q.GetActiveMatch(ctx, int64(you))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("active match: %w", err)
	}
	return &ActiveMatch{Code: m.Code, League: m.Name}, nil
}
