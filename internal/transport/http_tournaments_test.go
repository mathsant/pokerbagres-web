package transport

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/tournament/lobby"
)

// sitAndGoOn turns the Sit & Go on, with the times that change makes.
func (s *accountServer) sitAndGoOn(t *testing.T, change func(*tournament.Config)) {
	t.Helper()
	cfg := tournament.DefaultConfig()
	cfg.Enabled = true
	if change != nil {
		change(&cfg)
	}
	s.deps.Lobby = lobby.New(s.pool, cfg, s.reg, s.deps.Presence, s.deps.Log)
	if err := s.deps.Lobby.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.deps.Lobby.Close)
	s.handler = Router(s.deps)
}

func (s *accountServer) open(t *testing.T, buyIn int64, seats int) OpenTournament {
	t.Helper()
	var list SitAndGoList
	if st := call(t, s.client(t), "GET", s.URL+"/api/sit-and-go", nil, &list); st != 200 {
		t.Fatalf("list: %d", st)
	}
	i := slices.IndexFunc(list.Tournaments, func(o OpenTournament) bool { return o.BuyIn == buyIn && o.Seats == seats })
	if i < 0 {
		t.Fatalf("no %dx%d in %+v", buyIn, seats, list)
	}
	return list.Tournaments[i]
}

func (s *accountServer) entry(id int64) string {
	return fmt.Sprintf("%s/api/sit-and-go/%d/entry", s.URL, id)
}

func (s *accountServer) join(t *testing.T, c *http.Client, id int64) Me {
	t.Helper()
	var me Me
	if st := call(t, c, "POST", s.entry(id), nil, &me); st != 200 {
		t.Fatalf("join: %d", st)
	}
	return me
}

func (s *accountServer) dialMe(t *testing.T, c *http.Client) *wsClient {
	t.Helper()
	conn, err := dialPath(t, s.testServer, c, "/ws/me")
	if err != nil {
		t.Fatal(err)
	}
	return &wsClient{t: t, conn: conn}
}

func TestSitAndGoOff(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	for _, r := range [][2]string{
		{"GET", "/api/sit-and-go"},
		{"POST", "/api/sit-and-go/1/entry"},
		{"DELETE", "/api/sit-and-go/1/entry"},
		{"GET", "/api/sit-and-go/results/ABCDEFGH"},
	} {
		wantError(t, ana, r[0], s.URL+r[1], nil, 403, "sit_and_go_disabled")
	}
	var cfg ConfigResponse
	if call(t, ana, "GET", s.URL+"/api/config", nil, &cfg); cfg.SitAndGo {
		t.Error("the config says it is on")
	}
	if s.me(t, ana).SitAndGo != nil {
		t.Error("in a tournament while off")
	}
	if st := s.dialMe(t, ana).closeStatus(); st != closeNotFound {
		t.Errorf("socket closed with %d", st)
	}
}

func TestSitAndGoQueueHTTP(t *testing.T) {
	s := newAccountServer(t)
	s.sitAndGoOn(t, nil)
	ana, guest := s.player(t, "Ana"), s.client(t)

	var list SitAndGoList
	if st := call(t, guest, "GET", s.URL+"/api/sit-and-go", nil, &list); st != 200 || len(list.Tournaments) != 4 ||
		list.StartingStack != 1500 || len(list.Levels) != 8 || list.LevelTimeMs != 300000 || list.Tournaments[1].FirstPrize != 2600 {
		t.Fatalf("list: %d %+v", st, list)
	}
	four, six := s.open(t, 1000, 4), s.open(t, 5000, 6)
	wantError(t, guest, "POST", s.entry(four.ID), nil, 401, "signed_out")
	wantError(t, guest, "GET", s.URL+"/api/sit-and-go/results/ABCDEFGH", nil, 401, "signed_out")
	wantError(t, ana, "POST", s.URL+"/api/sit-and-go/x/entry", nil, 400, "invalid_request")
	wantError(t, ana, "POST", s.entry(9999), nil, 409, "tournament_full")

	for range 2 {
		if me := s.join(t, ana, four.ID); me.Balance != 14000 || me.SitAndGo == nil || *me.SitAndGo != (MySitAndGo{ID: four.ID, BuyIn: 1000, Seats: 4, Occupied: 1}) {
			t.Fatalf("me = %+v", me)
		}
	}
	if _, body := raw(t, guest, "GET", s.URL+"/api/sit-and-go", nil); strings.Contains(body, "Ana") {
		t.Errorf("the list has nicknames: %s", body)
	}
	wantError(t, ana, "POST", s.entry(six.ID), nil, 409, "in_tournament")
	wantError(t, ana, "PATCH", s.URL+"/api/account", NicknameRequest{Nickname: "Outra"}, 409, "in_tournament")
	wantError(t, ana, "DELETE", s.URL+"/api/account", DeleteAccountRequest{Confirm: true}, 409, "in_tournament")
	for range 2 {
		var me Me
		if st := call(t, ana, "DELETE", s.entry(four.ID), nil, &me); st != 200 || me.Balance != 15000 || me.SitAndGo != nil {
			t.Fatalf("leave: %d %+v", st, me)
		}
	}
	call(t, ana, "POST", s.URL+"/api/wallet/refill", nil, nil)
	if _, err := s.pool.Exec(t.Context(), `UPDATE tournaments SET buy_in = 90000 WHERE id = $1`, six.ID); err != nil {
		t.Fatal(err)
	}
	wantError(t, ana, "POST", s.entry(six.ID), nil, 409, "insufficient_funds")
}

// From the queue to the wallet: who waits hears it, plays, and sees the result.
func TestSitAndGoPlayed(t *testing.T) {
	s := newAccountServer(t)
	s.sitAndGoOn(t, func(c *tournament.Config) { c.StartDelay = 50 * time.Millisecond })
	ana, bia, caio := s.player(t, "Ana"), s.player(t, "Bia"), s.player(t, "Caio")
	two := s.open(t, 500, 2)

	mine := func(w *wsClient) map[string]any {
		t.Helper()
		m, _ := w.read()
		if m["type"] != "my_sit_and_go" {
			t.Fatalf("message = %v", m)
		}
		in, _ := m["sitAndGo"].(map[string]any)
		return in
	}
	page := s.dialMe(t, ana)
	if in := mine(page); in != nil {
		t.Fatalf("before joining: %v", in)
	}
	s.join(t, ana, two.ID)
	if in := mine(page); in["code"] != "" || in["occupied"] != float64(1) {
		t.Fatalf("waiting: %v", in)
	}
	code := s.join(t, bia, two.ID).SitAndGo.Code
	if in := mine(page); code == "" || in["code"] != code {
		t.Fatalf("started: %v, want code %s", in, code)
	}
	wantError(t, ana, "DELETE", s.entry(two.ID), nil, 409, "tournament_started")
	wantError(t, caio, "POST", s.entry(two.ID), nil, 409, "tournament_full")

	// The table is only for its players.
	var sum TableSummary
	if st := call(t, caio, "GET", s.URL+"/api/tables/"+code, nil, &sum); st != 200 || sum.ChipKind != "tournament" || sum.CanSit || sum.You.Seated {
		t.Fatalf("summary: %d %+v", st, sum)
	}
	wantError(t, caio, "POST", s.URL+"/api/tables/"+code+"/seat", SeatRequest{Nickname: "Caio"}, 409, "tournament_table")
	if st := (&wsClient{t: t, conn: mustDial(t, s.testServer, caio, code)}).closeStatus(); st != closeNotSeated {
		t.Errorf("a stranger's socket closed with %d", st)
	}
	if st := (&wsClient{t: t, conn: mustDial(t, s.testServer, s.client(t), code)}).closeStatus(); st != closeSignedOut {
		t.Errorf("a guest's socket closed with %d", st)
	}
	wantError(t, caio, "GET", s.URL+"/api/sit-and-go/results/"+code, nil, 404, "result_not_found")

	done := make(chan struct{})
	play := func(c *http.Client) {
		defer func() { done <- struct{}{} }()
		w := dial(t, s.testServer, c, code)
		for {
			m, body := w.read()
			if m["type"] == "table_closed" {
				return
			}
			if strings.Contains(body, "acct:") || strings.Contains(body, "@example.com") || strings.Contains(body, "balance") {
				t.Errorf("the table shows account data: %s", body)
			}
			if m["type"] != "table_state" {
				continue
			}
			if tour := m["tournament"].(map[string]any); tour["level"] != float64(1) || len(tour["standings"].([]any)) != 2 {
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

	var res SitAndGoResult
	if st := call(t, ana, "GET", s.URL+"/api/sit-and-go/results/"+code, nil, &res); st != 200 || res.Status != "finished" ||
		res.WinningHand == nil || len(res.Players) != 2 || res.Players[0].Position != 1 || res.Players[0].Prize != 1000 || res.Players[1].Position != 2 {
		t.Fatalf("result: %d %+v", st, res)
	}
	winner, loser := ana, bia
	if !res.Players[0].IsYou {
		winner, loser = bia, ana
	}
	if me := s.me(t, winner); me.Balance != 15500 || me.SitAndGo != nil {
		t.Errorf("winner: %+v", me)
	}
	if me := s.me(t, loser); me.Balance != 14500 || me.SitAndGo != nil {
		t.Errorf("loser: %+v", me)
	}
	var page1 WalletEntriesResponse
	call(t, winner, "GET", s.URL+"/api/wallet/entries", nil, &page1)
	if e := page1.Entries[0]; e.Kind != "tournament_prize" || e.Amount != 1000 || e.ResultCode != code || e.TableName != "" {
		t.Errorf("entry = %+v", e)
	}
	wantError(t, ana, "GET", s.URL+"/api/tables/"+code, nil, 410, "tournament_over")

	if in := mine(page); in != nil {
		t.Errorf("after the end: %v", in)
	}
	call(t, ana, "POST", s.URL+"/api/auth/logout", nil, nil)
	if st := page.closeStatus(); st != closeSignedOut {
		t.Errorf("after signing out the page closed with %d", st)
	}
	logs := s.logs.String()
	for _, secret := range []string{"example.com", "Ana", "Bia", "acct:", "15500", "14500"} {
		if strings.Contains(logs, secret) {
			t.Errorf("the log has %q:\n%s", secret, logs)
		}
	}
}
