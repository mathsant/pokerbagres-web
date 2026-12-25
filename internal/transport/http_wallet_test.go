package transport

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mathsant/pokerbagres-web/internal/table"
)

func TestRefill(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	url := s.URL + "/api/wallet/refill"
	wantError(t, s.client(t), "POST", url, nil, 401, "signed_out")
	wantError(t, ana, "POST", url, nil, 409, "refill_not_ready")
	if r := s.me(t, ana).Refill; r.Amount != 15000 || r.IntervalMs != 4*3600*1000 || r.AvailableInMs != r.IntervalMs {
		t.Fatalf("refill = %+v", r)
	}
	s.advance(4 * time.Hour)
	if r := s.me(t, ana).Refill; r.AvailableInMs != 0 {
		t.Fatalf("after 4h = %+v", r)
	}
	var me Me
	if st := call(t, ana, "POST", url, nil, &me); st != 200 || me.Balance != 30000 || me.Refill.AvailableInMs != me.Refill.IntervalMs {
		t.Fatalf("collect: %d %+v", st, me)
	}
	wantError(t, ana, "POST", url, nil, 409, "refill_not_ready")
}

func TestEntriesPages(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	url := s.URL + "/api/wallet/entries"
	wantError(t, s.client(t), "GET", url, nil, 401, "signed_out")
	wantError(t, ana, "GET", url+"?before=x", nil, 400, "invalid_request")
	for range 30 {
		s.advance(4 * time.Hour)
		if st := call(t, ana, "POST", s.URL+"/api/wallet/refill", nil, nil); st != 200 {
			t.Fatalf("refill: %d", st)
		}
	}
	var p WalletEntriesResponse
	if st := call(t, ana, "GET", url, nil, &p); st != 200 || len(p.Entries) != 30 || p.NextBefore == nil || p.Entries[0].Seq != 31 || p.Entries[0].Kind != "refill" {
		t.Fatalf("first page: %d %+v", st, p)
	}
	var last WalletEntriesResponse
	call(t, ana, "GET", fmt.Sprintf("%s?before=%d", url, *p.NextBefore), nil, &last)
	if len(last.Entries) != 1 || last.NextBefore != nil || last.Entries[0].Kind != "welcome" || last.Entries[0].BalanceAfter != 15000 {
		t.Fatalf("last page: %+v", last)
	}
	// Someone else sees only their own.
	var other WalletEntriesResponse
	if call(t, s.player(t, "Bia"), "GET", url, nil, &other); len(other.Entries) != 1 {
		t.Fatalf("Bia sees %d entries", len(other.Entries))
	}
}

// Chips are not worth money: nothing buys, sells, transfers or withdraws
// them. A new route has to be added here on purpose.
func TestRoutes(t *testing.T) {
	want := []string{
		"DELETE /api/account",
		"DELETE /api/auth/email",
		"DELETE /api/leagues/{id}/matches/{item}",
		"DELETE /api/leagues/{id}/matches/{item}/presence",
		"DELETE /api/leagues/{id}/members/{item}",
		"DELETE /api/leagues/{id}/seasons/current",
		"DELETE /api/sit-and-go/{id}/entry",
		"GET /api/auth/email",
		"GET /api/auth/google",
		"GET /api/auth/google/callback",
		"GET /api/config",
		"GET /api/leagues",
		"GET /api/leagues/invites/{code}",
		"GET /api/leagues/results/{code}",
		"GET /api/leagues/{id}",
		"GET /api/me",
		"GET /api/sit-and-go",
		"GET /api/sit-and-go/results/{code}",
		"GET /api/tables",
		"GET /api/tables/{code}",
		"GET /api/wallet/entries",
		"GET /healthz",
		"GET /ws/me",
		"GET /ws/tables/{code}",
		"PATCH /api/account",
		"POST /api/account",
		"POST /api/auth/email/confirm",
		"POST /api/auth/email/create-password",
		"POST /api/auth/email/resend",
		"POST /api/auth/email/reset",
		"POST /api/auth/email/signup",
		"POST /api/auth/logout",
		"POST /api/auth/password",
		"POST /api/leagues",
		"POST /api/leagues/invites/{code}",
		"POST /api/leagues/{id}/invite",
		"POST /api/leagues/{id}/matches",
		"POST /api/leagues/{id}/seasons",
		"POST /api/sit-and-go/{id}/entry",
		"POST /api/tables",
		"POST /api/tables/{code}/seat",
		"POST /api/tables/{code}/start",
		"POST /api/wallet/refill",
		"PUT /api/account/password",
		"PUT /api/leagues/{id}/matches/{item}/presence",
	}
	h := Router(Deps{Rules: table.DefaultRules(), Log: discard})
	var got []string
	err := chi.Walk(h.(chi.Routes), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		got = append(got, method+" "+strings.TrimSuffix(route, "/"))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("routes = %q", got)
	}
}
