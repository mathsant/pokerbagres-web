package account

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var (
	// ErrLoginCancelled: the person gave up on Google's page.
	ErrLoginCancelled = errors.New("account: login cancelled")
	// ErrLoginInvalid: a forged, repeated or expired attempt, or a refusal of Google.
	ErrLoginInvalid = errors.New("account: invalid login")
)

// GoogleConfig is the credential of the site at Google.
type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Issuer       string // https://accounts.google.com, or a fake one in tests
}

// GoogleIssuer is the real one.
const GoogleIssuer = "https://accounts.google.com"

// Google signs people in with OpenID Connect: code flow with state, nonce and
// PKCE (research W8).
type Google struct {
	cfg    GoogleConfig
	client *http.Client

	mu       sync.Mutex
	provider *oidc.Provider
}

// NewGoogle returns a Google. It does not call Google until the first login:
// the site starts without it.
func NewGoogle(cfg GoogleConfig) *Google {
	return &Google{cfg: cfg, client: &http.Client{Timeout: 10 * time.Second}}
}

// Attempt is what the way back has to match. It travels in a sealed cookie.
type Attempt struct {
	State    string `json:"s"`
	Nonce    string `json:"n"`
	Verifier string `json:"p"`
	ReturnTo string `json:"r"`
}

// Identity is all we keep from Google.
type Identity struct {
	Subject string `json:"s"`
	Email   string `json:"e"`
	// Verified: Google says that the email is theirs. Only then may it create
	// an account or open the one that has the same email.
	Verified bool `json:"v"`
}

// LogValue keeps personal data out of logs.
func (Identity) LogValue() slog.Value { return slog.StringValue("[redacted]") }

func (g *Google) setup(ctx context.Context) (context.Context, *oidc.Provider, *oauth2.Config, error) {
	ctx = oidc.ClientContext(ctx, g.client)
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.provider == nil {
		p, err := oidc.NewProvider(ctx, g.cfg.Issuer)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("google discovery: %w", err)
		}
		g.provider = p
	}
	return ctx, g.provider, &oauth2.Config{
		ClientID: g.cfg.ClientID, ClientSecret: g.cfg.ClientSecret, RedirectURL: g.cfg.RedirectURL,
		Endpoint: g.provider.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "email"},
	}, nil
}

// Begin returns the address of Google's page and the attempt to keep.
func (g *Google) Begin(ctx context.Context, returnTo string) (string, Attempt, error) {
	_, _, cfg, err := g.setup(ctx)
	if err != nil {
		return "", Attempt{}, err
	}
	a := Attempt{
		State: rand.Text(), Nonce: rand.Text(), Verifier: oauth2.GenerateVerifier(), ReturnTo: SafeReturnTo(returnTo),
	}
	return cfg.AuthCodeURL(a.State, oidc.Nonce(a.Nonce), oauth2.S256ChallengeOption(a.Verifier)), a, nil
}

// Finish checks the way back from Google and returns who signed in.
func (g *Google) Finish(ctx context.Context, a Attempt, back url.Values) (Identity, error) {
	if a.State == "" || !equal(back.Get("state"), a.State) {
		return Identity{}, ErrLoginInvalid
	}
	if e := back.Get("error"); e != "" {
		if e == "access_denied" {
			return Identity{}, ErrLoginCancelled
		}
		return Identity{}, ErrLoginInvalid
	}
	ctx, provider, cfg, err := g.setup(ctx)
	if err != nil {
		return Identity{}, err
	}
	// Errors of the libraries may quote the answer of Google: they are not
	// passed on, so nothing personal reaches a log.
	token, err := cfg.Exchange(ctx, back.Get("code"), oauth2.VerifierOption(a.Verifier))
	if err != nil {
		return Identity{}, ErrLoginInvalid
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}).Verify(ctx, raw)
	if err != nil || !equal(id.Nonce, a.Nonce) { // go-oidc leaves the nonce to us
		return Identity{}, ErrLoginInvalid
	}
	var claims struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	}
	if err := id.Claims(&claims); err != nil || claims.Email == "" || id.Subject == "" {
		return Identity{}, ErrLoginInvalid
	}
	return Identity{Subject: id.Subject, Email: claims.Email, Verified: claims.Verified}, nil
}

func equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

var returnPaths = regexp.MustCompile(`^/(new|tables|wallet|sit-and-go(/[0-9A-Za-z]+)?|m/[0-9A-Za-z]+|league(/([0-9]+|(invite|result)/[0-9A-Za-z]+))?)?$`)

// SafeReturnTo accepts only pages of this site, and gives "/" for the rest.
func SafeReturnTo(path string) string {
	if returnPaths.MatchString(path) {
		return path
	}
	return "/"
}
