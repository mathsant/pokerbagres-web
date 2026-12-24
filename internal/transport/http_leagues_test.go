package transport

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/league"
)

// leaguesOn turns the leagues on, with the Sit & Go still off.
func (s *accountServer) leaguesOn(t *testing.T) {
	t.Helper()
	cfg := league.DefaultConfig()
	cfg.Enabled = true
	cfg.Structure.StartDelay = 50 * time.Millisecond
	s.deps.Leagues = league.New(s.pool, cfg, s.reg, s.deps.Presence, s.deps.Log)
	s.deps.Leagues.Open()
	t.Cleanup(s.deps.Leagues.Close)
	s.handler = Router(s.deps)
}

func (s *accountServer) league(t *testing.T, c *http.Client, id int64) (l League) {
	t.Helper()
	if st := call(t, c, "GET", fmt.Sprintf("%s/api/leagues/%d", s.URL, id), nil, &l); st != 200 {
		t.Fatalf("league: %d", st)
	}
	return l
}

func does(t *testing.T, c *http.Client, method, url string, body any, status int) {
	t.Helper()
	if st := call(t, c, method, url, body, nil); st != status {
		t.Fatalf("%s %s: %d, want %d", method, url, st, status)
	}
}

func TestLeaguesOff(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	for _, r := range [][2]string{
		{"GET", ""},
		{"POST", ""},
		{"GET", "/1"},
		{"GET", "/invites/ABCDEFGH"},
		{"POST", "/invites/ABCDEFGH"},
		{"POST", "/1/invite"},
		{"DELETE", "/1/members/1"},
		{"POST", "/1/seasons"},
		{"DELETE", "/1/seasons/current"},
		{"POST", "/1/matches"},
		{"DELETE", "/1/matches/1"},
		{"PUT", "/1/matches/1/presence"},
		{"DELETE", "/1/matches/1/presence"},
		{"GET", "/results/ABCDEFGH"},
	} {
		wantError(t, ana, r[0], s.URL+"/api/leagues"+r[1], nil, 403, "leagues_disabled")
	}
	var cfg ConfigResponse
	if call(t, ana, "GET", s.URL+"/api/config", nil, &cfg); cfg.Leagues {
		t.Error("the config says they are on")
	}
	if s.me(t, ana).LeagueMatch != nil {
		t.Error("in a match while off")
	}
}

func TestLeagueHTTP(t *testing.T) {
	s := newAccountServer(t)
	s.leaguesOn(t)
	ana, bia, caio, guest := s.player(t, "Ana"), s.player(t, "Bia"), s.player(t, "Caio"), s.client(t)
	api := s.URL + "/api/leagues"

	wantError(t, guest, "GET", api, nil, 401, "signed_out")
	wantError(t, guest, "POST", api, CreateLeagueRequest{Name: "Liga", Matches: 1}, 401, "signed_out")
	wantError(t, ana, "POST", api, CreateLeagueRequest{Matches: 1}, 400, "invalid_league_name")
	wantError(t, ana, "POST", api, CreateLeagueRequest{Name: "Liga", Matches: 31}, 400, "invalid_match_count")
	var ref LeagueRef
	if st := call(t, ana, "POST", api, CreateLeagueRequest{Name: "Liga", Matches: 1}, &ref); st != 201 {
		t.Fatalf("create: %d", st)
	}
	l := s.league(t, ana, ref.ID)
	invite, one := api+"/invites/"+l.InviteCode, fmt.Sprintf("%s/%d", api, ref.ID)

	var inv LeagueInvite
	if st := call(t, guest, "GET", invite, nil, &inv); st != 200 || inv != (LeagueInvite{Name: "Liga", Members: 1}) {
		t.Fatalf("invite: %d %+v", st, inv)
	}
	wantError(t, guest, "POST", invite, nil, 401, "signed_out")
	wantError(t, bia, "GET", api+"/invites/x", nil, 404, "league_invite_not_found")
	wantError(t, bia, "GET", one, nil, 404, "league_not_found")
	wantError(t, bia, "GET", api+"/x", nil, 404, "league_not_found")
	does(t, bia, "POST", invite, nil, 200)

	at := time.Now().Add(time.Hour).UTC().Truncate(time.Minute)
	match := MatchRequest{StartsAt: at.Format(time.RFC3339)}
	member := func(i int) string { return fmt.Sprintf("%s/members/%d", one, l.Members[i].ID) }
	for _, r := range []struct {
		method, url string
		body        any
	}{
		{"POST", one + "/invite", nil},
		{"DELETE", member(0), nil},
		{"POST", one + "/seasons", SeasonRequest{Matches: 2}},
		{"DELETE", one + "/seasons/current", nil},
		{"POST", one + "/matches", match},
		{"DELETE", one + "/matches/1", nil},
	} {
		wantError(t, guest, r.method, r.url, r.body, 401, "signed_out")
		wantError(t, caio, r.method, r.url, r.body, 404, "league_not_found")
		wantError(t, bia, r.method, r.url, r.body, 403, "not_organizer")
	}
	for _, bad := range []string{"", "amanhã", "2020-01-01T00:00:00Z"} {
		wantError(t, ana, "POST", one+"/matches", MatchRequest{StartsAt: bad}, 400, "invalid_match_time")
	}
	does(t, ana, "POST", one+"/matches", match, 204)
	wantError(t, ana, "POST", one+"/matches", MatchRequest{StartsAt: at.Add(time.Hour).Format(time.RFC3339)}, 409, "season_full")
	wantError(t, ana, "POST", one+"/seasons", SeasonRequest{Matches: 2}, 409, "season_running")

	l = s.league(t, bia, ref.ID)
	if len(l.Matches) != 1 || l.Matches[0].StartsAt != match.StartsAt || l.Matches[0].Seats != 6 || l.WinBonus != 3 || l.CanSchedule || l.IsOrganizer {
		t.Fatalf("league = %+v", l)
	}
	presence := fmt.Sprintf("%s/matches/%d/presence", one, l.Matches[0].ID)
	wantError(t, caio, "PUT", presence, nil, 404, "league_not_found")
	does(t, bia, "PUT", presence, nil, 204)
	if m := s.league(t, bia, ref.ID).Matches[0]; !m.IsGoing || !slices.Equal(m.Confirmed, []string{"Bia"}) {
		t.Errorf("match = %+v", m)
	}
	does(t, bia, "DELETE", presence, nil, 204)
	var list LeagueList
	if call(t, bia, "GET", api, nil, &list); len(list.Leagues) != 1 || *list.Leagues[0].NextMatchAt != match.StartsAt {
		t.Errorf("list = %+v", list)
	}
	does(t, ana, "DELETE", strings.TrimSuffix(presence, "/presence"), nil, 204)
	wantError(t, bia, "PUT", presence, nil, 409, "match_not_open")

	// Lists are never null, and nothing tells who is behind a nickname.
	_, body := raw(t, bia, "GET", one, nil)
	for _, bad := range []string{`"members":null`, `"matches":null`, `"champions":null`, "@example.com", "account", "email"} {
		if strings.Contains(body, bad) {
			t.Errorf("the league has %q: %s", bad, body)
		}
	}
	does(t, ana, "DELETE", one+"/seasons/current", nil, 204)
	wantError(t, ana, "DELETE", one+"/seasons/current", nil, 409, "season_over")
	does(t, ana, "POST", one+"/seasons", SeasonRequest{Matches: 2}, 204)

	does(t, ana, "DELETE", member(1), nil, 204)
	wantError(t, bia, "GET", one, nil, 404, "league_not_found")
	wantError(t, bia, "POST", invite, nil, 404, "league_invite_not_found")
}

// The page of who confirmed hears that the match began; the wallets stay.
func TestLeagueMatchPlayed(t *testing.T) {
	s := newAccountServer(t)
	s.leaguesOn(t)
	ana, bia, caio, duda := s.player(t, "Ana"), s.player(t, "Bia"), s.player(t, "Caio"), s.player(t, "Duda")
	var ref LeagueRef
	call(t, ana, "POST", s.URL+"/api/leagues", CreateLeagueRequest{Name: "Liga dos Bagres", Matches: 2}, &ref)
	one := fmt.Sprintf("%s/api/leagues/%d", s.URL, ref.ID)
	for _, c := range []*http.Client{bia, caio} {
		does(t, c, "POST", s.URL+"/api/leagues/invites/"+s.league(t, ana, ref.ID).InviteCode, nil, 200)
	}
	does(t, ana, "POST", one+"/matches", MatchRequest{StartsAt: time.Now().Add(time.Hour).Format(time.RFC3339)}, 204)
	presence := fmt.Sprintf("%s/matches/%d/presence", one, s.league(t, ana, ref.ID).Matches[0].ID)
	does(t, ana, "PUT", presence, nil, 204)
	does(t, bia, "PUT", presence, nil, 204)

	match := func(w *wsClient) map[string]any {
		t.Helper()
		m, _ := w.read()
		got, _ := m["leagueMatch"].(map[string]any)
		if m["type"] != "my_sit_and_go" || m["sitAndGo"] != nil {
			t.Fatalf("message = %v", m)
		}
		return got
	}
	if _, err := s.pool.Exec(t.Context(), `UPDATE league_matches SET starts_at = now()`); err != nil {
		t.Fatal(err)
	}
	pageA := s.dialMe(t, ana)
	if m := match(pageA); m != nil {
		t.Fatalf("before the start: %v", m)
	}
	pageB := s.dialMe(t, bia)
	_ = match(pageB)
	// The scheduler sleeps until the time it had read. Marking a match wakes it.
	does(t, ana, "POST", one+"/matches", MatchRequest{StartsAt: time.Now().Add(2 * time.Hour).Format(time.RFC3339)}, 204)

	m := match(pageA)
	if m == nil || m["league"] != "Liga dos Bagres" {
		t.Fatalf("started: %v", m)
	}
	code := m["code"].(string)
	if me := s.me(t, bia); me.LeagueMatch == nil || me.LeagueMatch.Code != code || me.SitAndGo != nil {
		t.Errorf("me = %+v", me)
	}
	wantError(t, ana, "PATCH", s.URL+"/api/account", NicknameRequest{Nickname: "Outra"}, 409, "in_tournament")
	if st := (&wsClient{t: t, conn: mustDial(t, s.testServer, caio, code)}).closeStatus(); st != closeNotSeated {
		t.Errorf("the socket of who does not play closed with %d", st)
	}
	var res LeagueResult
	if st := call(t, caio, "GET", s.URL+"/api/leagues/results/"+code, nil, &res); st != 200 || res.Status != "playing" {
		t.Errorf("result meanwhile: %d %+v", st, res)
	}

	done := make(chan struct{})
	play := func(c *http.Client) {
		defer func() { done <- struct{}{} }()
		w := dial(t, s.testServer, c, code)
		for {
			m, _ := w.read()
			if m["type"] == "table_closed" {
				return
			}
			if m["type"] != "table_state" {
				continue
			}
			if tour := m["tournament"].(map[string]any); tour["isLeague"] != true {
				t.Errorf("tournament = %v", tour)
			}
			legal, _ := m["you"].(map[string]any)["legal"].(map[string]any)
			if legal == nil {
				continue
			}
			action := "all_in"
			if !slices.Contains(legal["types"].([]any), any("all_in")) {
				action = "call"
			}
			w.send(ClientMessage{Type: "player_action", ActionSeq: seq(m), Action: action})
		}
	}
	go play(ana)
	go play(bia)
	<-done
	<-done

	if st := call(t, caio, "GET", s.URL+"/api/leagues/results/"+code, nil, &res); st != 200 || res.Status != "finished" || res.LeagueID != ref.ID ||
		res.WinningHand == nil || len(res.Players) != 2 || res.Players[0].Position != 1 || res.Players[0].Points != 4 || res.Players[1].Points != 0 {
		t.Fatalf("result: %d %+v", st, res)
	}
	wantError(t, duda, "GET", s.URL+"/api/leagues/results/"+code, nil, 404, "league_not_found")
	wantError(t, ana, "GET", s.URL+"/api/tables/"+code, nil, 410, "league_match_over")
	does(t, ana, "DELETE", one+"/seasons/current", nil, 204)
	l := s.league(t, caio, ref.ID)
	if !l.IsOver || l.Played != 1 || len(l.Champions) != 1 || l.Champions[0] != res.Players[0].Nickname || len(l.Winners) != 1 || l.Winners[0].Code != code {
		t.Errorf("league = %+v", l)
	}
	if r := l.Ranking; len(r) != 3 || r[0].Points != 4 || r[0].Wins != 1 || !slices.Equal(r[0].Last, []int{1}) {
		t.Errorf("ranking = %+v", r)
	}
	for _, c := range []*http.Client{ana, bia} {
		if me := s.me(t, c); me.Balance != 15000 || me.LeagueMatch != nil {
			t.Errorf("after the match: %+v", me)
		}
	}
	if m := match(pageA); m != nil {
		t.Errorf("after the end: %v", m)
	}
	logs := s.logs.String()
	for _, secret := range []string{"example.com", "Ana", "Bia", "acct:", "Bagres"} {
		if strings.Contains(logs, secret) {
			t.Errorf("the log has %q:\n%s", secret, logs)
		}
	}
}
