package transport

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/league"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

var errLeaguesDisabled = errors.New("transport: the leagues are off")

// leagueRoutes are the routes under /api/leagues.
func (s *server) leagueRoutes(r chi.Router) {
	r.Use(s.needLeagues)
	r.Get("/invites/{code}", s.leagueInvite)
	r.Post("/invites/{code}", s.joinLeague)
	r.Get("/results/{code}", s.leagueResult)
	r.Get("/", s.listLeagues)
	r.Post("/", s.createLeague)
	r.Route("/{id}", func(r chi.Router) {
		r.Get("/", s.getLeague)
		r.Post("/invite", s.inLeague(func(r *http.Request, by wallet.AccountID, id int64) error {
			return s.Leagues.ChangeInvite(r.Context(), by, id)
		}))
		r.Delete("/members/{item}", s.inLeagueItem(s.removeMember))
		r.Post("/seasons", s.startSeason)
		r.Delete("/seasons/current", s.inLeague(func(r *http.Request, by wallet.AccountID, id int64) error {
			return s.Leagues.EndSeason(r.Context(), by, id)
		}))
		r.Post("/matches", s.scheduleMatch)
		r.Delete("/matches/{item}", s.inLeagueItem(s.Leagues.CancelMatch))
		r.Put("/matches/{item}/presence", s.inLeagueItem(func(ctx context.Context, by wallet.AccountID, id, match int64) error {
			return s.Leagues.Confirm(ctx, by, id, match, true)
		}))
		r.Delete("/matches/{item}/presence", s.inLeagueItem(func(ctx context.Context, by wallet.AccountID, id, match int64) error {
			return s.Leagues.Confirm(ctx, by, id, match, false)
		}))
	})
}

// needLeagues refuses the routes of the leagues while they are off.
func (s *server) needLeagues(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Leagues == nil {
			s.writeError(w, errLeaguesDisabled)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// pathID reads a number of the path, answering 404 when it is not one.
func (s *server) pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil {
		s.writeError(w, league.ErrNotFound)
		return 0, false
	}
	return id, true
}

// inLeague is a request about a league that answers nothing.
func (s *server) inLeague(do func(r *http.Request, by wallet.AccountID, id int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, ok := s.mustSignIn(w, r)
		if !ok {
			return
		}
		id, ok := s.pathID(w, r, "id")
		if !ok {
			return
		}
		if err := do(r, a.ID, id); err != nil {
			s.writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// inLeagueItem is inLeague about one member or match of it.
func (s *server) inLeagueItem(do func(ctx context.Context, by wallet.AccountID, id, item int64) error) http.HandlerFunc {
	return s.inLeague(func(r *http.Request, by wallet.AccountID, id int64) error {
		item, err := strconv.ParseInt(chi.URLParam(r, "item"), 10, 64)
		if err != nil {
			return league.ErrNotFound
		}
		return do(r.Context(), by, id, item)
	})
}

func (s *server) removeMember(ctx context.Context, by wallet.AccountID, id, member int64) error {
	return s.Leagues.RemoveMember(ctx, by, id, member)
}

func (s *server) startSeason(w http.ResponseWriter, r *http.Request) {
	var req SeasonRequest
	if !decode(w, r, &req) {
		return
	}
	s.inLeague(func(r *http.Request, by wallet.AccountID, id int64) error {
		return s.Leagues.StartSeason(r.Context(), by, id, req.Matches)
	})(w, r)
}

func (s *server) scheduleMatch(w http.ResponseWriter, r *http.Request) {
	var req MatchRequest
	if !decode(w, r, &req) {
		return
	}
	s.inLeague(func(r *http.Request, by wallet.AccountID, id int64) error {
		at, err := time.Parse(time.RFC3339, req.StartsAt)
		if err != nil {
			return league.ErrInvalidTime
		}
		return s.Leagues.Schedule(r.Context(), by, id, at)
	})(w, r)
}

func (s *server) listLeagues(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	list, err := s.Leagues.List(r.Context(), a.ID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := LeagueList{Leagues: []LeagueSummary{}}
	for _, l := range list {
		resp.Leagues = append(resp.Leagues, LeagueSummary{ID: l.ID, Name: l.Name, Members: l.Members, NextMatchAt: isoTime(l.NextAt)})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) createLeague(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	var req CreateLeagueRequest
	if !decode(w, r, &req) {
		return
	}
	id, err := s.Leagues.Create(r.Context(), a.ID, req.Name, req.Matches)
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, LeagueRef{ID: id})
}

// leagueInvite answers to anyone with the link, with an account or not.
func (s *server) leagueInvite(w http.ResponseWriter, r *http.Request) {
	a, _, err := s.signedIn(w, r)
	if err != nil {
		s.writeError(w, err)
		return
	}
	code, err := table.ParseCode(chi.URLParam(r, "code"))
	if err != nil {
		s.writeError(w, league.ErrInviteNotFound)
		return
	}
	inv, err := s.Leagues.Invite(r.Context(), code, a.ID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, LeagueInvite{Name: inv.Name, Members: inv.Members, LeagueID: inv.LeagueID})
}

func (s *server) joinLeague(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	code, err := table.ParseCode(chi.URLParam(r, "code"))
	if err != nil {
		s.writeError(w, league.ErrInviteNotFound)
		return
	}
	id, err := s.Leagues.Join(r.Context(), a.ID, code)
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, LeagueRef{ID: id})
}

func (s *server) getLeague(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}
	v, err := s.Leagues.View(r.Context(), a.ID, id)
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := League{
		ID: v.ID, Name: v.Name, InviteCode: v.InviteCode, IsOrganizer: v.Organizer,
		Season: v.Season, WinBonus: v.WinBonus, SeasonMatches: v.Matches, Played: v.Played, IsOver: v.Over, CanSchedule: v.CanAdd,
		Champions: orEmpty(v.Champions), MissedAt: isoTime(v.Missed),
		Members: []LeagueMember{}, Ranking: []RankingRow{}, Matches: []LeagueMatch{}, Winners: []MatchWinner{}, PastSeasons: []PastSeason{},
	}
	for _, m := range v.Members {
		resp.Members = append(resp.Members, LeagueMember{ID: m.ID, Nickname: m.Nickname, IsOrganizer: m.Organizer, IsYou: m.You})
	}
	for _, r := range v.Ranking {
		resp.Ranking = append(resp.Ranking, RankingRow{
			Position: r.Position, Nickname: r.Nickname, Wins: r.Wins, Last: orEmpty(r.Last), Points: r.Points, IsYou: r.You,
		})
	}
	for _, m := range v.Open {
		resp.Matches = append(resp.Matches, LeagueMatch{
			ID: m.ID, StartsAt: *isoTime(m.StartsAt), WaitsUntil: isoTime(m.WaitsUntil), Code: m.Code,
			Confirmed: orEmpty(m.Confirmed), Seats: m.Seats, IsGoing: m.Going,
		})
	}
	for _, w := range v.Winners {
		resp.Winners = append(resp.Winners, MatchWinner{Code: w.Code, PlayedAt: *isoTime(w.At), Nickname: w.Nickname})
	}
	for _, p := range v.Past {
		resp.PastSeasons = append(resp.PastSeasons, PastSeason{Number: p.Number, Champions: orEmpty(p.Champions)})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) leagueResult(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	code, err := table.ParseCode(chi.URLParam(r, "code"))
	if err != nil {
		s.writeError(w, league.ErrNotFound)
		return
	}
	res, err := s.Leagues.Result(r.Context(), a.ID, code)
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := LeagueResult{
		Code: res.Code, LeagueID: res.LeagueID, League: res.League, StartsAt: *isoTime(res.StartsAt), Status: resultStatus(res.Status),
		WinningHand: winningHand(res.WinningHand), Players: []LeagueResultPlayer{}, Absent: orEmpty(res.Absent),
	}
	for _, p := range res.Players {
		resp.Players = append(resp.Players, LeagueResultPlayer{Nickname: p.Nickname, Position: p.Position, Points: p.Points, IsYou: p.You, HandsWon: p.HandsWon})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) myLeagueMatch(ctx context.Context, a account.Account) (*MyLeagueMatch, error) {
	if s.Leagues == nil {
		return nil, nil
	}
	m, err := s.Leagues.Active(ctx, a.ID)
	if err != nil || m == nil {
		return nil, err
	}
	return &MyLeagueMatch{Code: m.Code, League: m.League}, nil
}

// resultStatus joins every status before the end.
func resultStatus(s tournament.Status) string {
	if s == tournament.Finished || s == tournament.Cancelled {
		return string(s)
	}
	return "playing"
}

func winningHand(h *tournament.WinningHand) *WinningHand {
	if h == nil {
		return nil
	}
	return &WinningHand{Category: h.Category, Ranks: h.Ranks}
}

// isoTime is null for no time.
func isoTime(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

// orEmpty makes a list that is never null in JSON.
func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}
