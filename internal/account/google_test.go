package account

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account/googletest"
)

func fakeGoogle(t *testing.T) (*googletest.Issuer, *Google) {
	t.Helper()
	var h http.Handler
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { h.ServeHTTP(w, r) }))
	t.Cleanup(srv.Close)
	iss := googletest.New(srv.URL)
	h = iss.Handler()
	return iss, NewGoogle(GoogleConfig{ClientID: "me", ClientSecret: "s", RedirectURL: "http://site/back", Issuer: srv.URL})
}

func begin(t *testing.T, g *Google, person string) (Attempt, url.Values) {
	t.Helper()
	page, a, err := g.Begin(t.Context(), "/m/ABCDEFGH")
	if err != nil {
		t.Fatal(err)
	}
	back, err := googletest.SignIn(page, person)
	if err != nil {
		t.Fatal(err)
	}
	return a, back
}

func TestGoogle(t *testing.T) {
	_, g := fakeGoogle(t)
	a, back := begin(t, g, "ana")
	if a.ReturnTo != "/m/ABCDEFGH" {
		t.Fatalf("return to %q", a.ReturnTo)
	}
	who, err := g.Finish(t.Context(), a, back)
	if err != nil || who != (Identity{Subject: "google-ana", Email: "ana@example.com", Verified: true}) {
		t.Fatalf("identity = %+v, %v", who, err)
	}
	if _, err := g.Finish(t.Context(), a, back); !errors.Is(err, ErrLoginInvalid) {
		t.Fatalf("same answer again: %v", err)
	}
	a, back = begin(t, g, "")
	if _, err := g.Finish(t.Context(), a, back); !errors.Is(err, ErrLoginCancelled) {
		t.Fatalf("cancelled: %v", err)
	}
}

func TestGoogleRefusals(t *testing.T) {
	set := func(k string, v any) func(map[string]any) { return func(c map[string]any) { c[k] = v } }
	tests := map[string]struct {
		tamper   func(map[string]any)
		wrongKey bool
		change   func(*Attempt, url.Values)
	}{
		"nonce":        {tamper: set("nonce", "other")},
		"audience":     {tamper: set("aud", "other")},
		"issuer":       {tamper: set("iss", "https://evil.example")},
		"expired":      {tamper: set("exp", time.Now().Add(-time.Hour).Unix())},
		"no email":     {tamper: set("email", "")},
		"signature":    {wrongKey: true},
		"state":        {change: func(_ *Attempt, q url.Values) { q.Set("state", "other") }},
		"no attempt":   {change: func(a *Attempt, q url.Values) { *a = Attempt{}; q.Del("state") }},
		"verifier":     {change: func(a *Attempt, _ url.Values) { a.Verifier = "other" }},
		"forged code":  {change: func(_ *Attempt, q url.Values) { q.Set("code", "other") }},
		"google error": {change: func(_ *Attempt, q url.Values) { q.Set("error", "server_error") }},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			iss, g := fakeGoogle(t)
			iss.Tamper, iss.WrongKey = tt.tamper, tt.wrongKey
			a, back := begin(t, g, "ana")
			if tt.change != nil {
				tt.change(&a, back)
			}
			if _, err := g.Finish(t.Context(), a, back); !errors.Is(err, ErrLoginInvalid) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

// Google down is noticed at login, and the next attempt tries again.
func TestGoogleDown(t *testing.T) {
	g := NewGoogle(GoogleConfig{Issuer: "http://127.0.0.1:1"})
	for range 2 {
		if _, _, err := g.Begin(t.Context(), "/"); err == nil {
			t.Fatal("login began with no Google")
		}
	}
}

func TestSafeReturnTo(t *testing.T) {
	for in, want := range map[string]string{
		"/": "/", "/new": "/new", "/tables": "/tables", "/wallet": "/wallet", "/m/7K2QM9XA": "/m/7K2QM9XA", "/sit-and-go": "/sit-and-go", "/sit-and-go/7K2QM9XA": "/sit-and-go/7K2QM9XA", "/sit-and-go/../api": "/",
		"/league": "/league", "/league/12": "/league/12", "/league/invite/7K2QM9XA": "/league/invite/7K2QM9XA", "/league/result/7K2QM9XA": "/league/result/7K2QM9XA",
		"/league/invite": "/", "/league/../api": "/",
		"": "/", "//evil.example": "/", "https://evil.example": "/", `/\evil.example`: "/", "/m/../api": "/", "/m/A\n": "/",
	} {
		if got := SafeReturnTo(in); got != want {
			t.Errorf("SafeReturnTo(%q) = %q, want %q", in, got, want)
		}
	}
}
