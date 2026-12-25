package main

import (
	"maps"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/league"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func base() map[string]string {
	return map[string]string{"DATABASE_URL": "postgres://x", "GUEST_COOKIE_SECRET": "0123456789abcdef0123456789abcdef"}
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := loadConfig(env(base()))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" || cfg.SecureCookie {
		t.Fatalf("addr %q secure %v", cfg.Addr, cfg.SecureCookie)
	}
	def := table.DefaultRules()
	if cfg.Rules.TurnTime != def.TurnTime || len(cfg.Rules.BlindOptions) != 4 || cfg.Rules.IdleClose != def.IdleClose {
		t.Fatalf("rules = %+v", cfg.Rules)
	}
	if cfg.Rules.PublicTables || cfg.ClientIPHeader != "" {
		t.Fatalf("public tables %v, client ip header %q", cfg.Rules.PublicTables, cfg.ClientIPHeader)
	}
}

func TestLoadConfigNoRebuy(t *testing.T) {
	m := base()
	m["NO_REBUY_LEVEL_TIME"], m["NO_REBUY_START_DELAY"], m["NO_REBUY_AWAY_TIME"] = "1m", "3s", "2s"
	m["NO_REBUY_BLINDS"] = "1/2,2/4;5/10"
	cfg, err := loadConfig(env(m))
	if err != nil {
		t.Fatal(err)
	}
	r := cfg.Rules
	want := [][]table.BlindLevel{{{Small: 1, Big: 2}, {Small: 2, Big: 4}}, {{Small: 5, Big: 10}}}
	if r.MatchLevelTime != time.Minute || r.MatchStartDelay != 3*time.Second || r.MatchAwayTime != 2*time.Second || !reflect.DeepEqual(r.MatchLevels, want) {
		t.Fatalf("rules = %+v", r)
	}
}

func TestLoadConfigPublicTables(t *testing.T) {
	m := base()
	m["PUBLIC_TABLES"] = "true"
	m["PUBLIC_TABLES_PER_GUEST"] = "2"
	m["PUBLIC_TABLES_PER_ADDRESS"] = "7"
	m["PUBLIC_ABSENCE_LIMIT"] = "30s"
	m["PUBLIC_IDLE_CLOSE"] = "40s"
	m["BLOCKED_TERMS"] = "droga, cão sarnento"
	m["CLIENT_IP_HEADER"] = "True-Client-IP"
	cfg, err := loadConfig(env(m))
	if err != nil {
		t.Fatal(err)
	}
	r := cfg.Rules
	if !r.PublicTables || r.PublicTablesPerGuest != 2 || r.PublicTablesPerAddress != 7 ||
		r.PublicAbsenceLimit != 30*time.Second || r.PublicIdleClose != 40*time.Second {
		t.Fatalf("rules = %+v", r)
	}
	if len(r.BlockedTerms) != 2 || r.BlockedTerms[1] != "cão sarnento" {
		t.Fatalf("blocked terms = %q", r.BlockedTerms)
	}
	if cfg.ClientIPHeader != "True-Client-IP" {
		t.Fatalf("client ip header = %q", cfg.ClientIPHeader)
	}
	m["PUBLIC_TABLES"] = "false"
	if cfg, err := loadConfig(env(m)); err != nil || cfg.Rules.PublicTables {
		t.Fatalf("false: %v, %v", cfg.Rules.PublicTables, err)
	}
}

func TestLoadConfigOverrides(t *testing.T) {
	m := base()
	m["ADDR"] = ":9000"
	m["TURN_TIME"] = "5s"
	m["BLIND_OPTIONS"] = "1/2, 5/10"
	m["MAX_SEATS"] = "9"
	m["PRIVATE_TABLES_PER_ADDRESS"] = "3"
	m["RECAP_MIN_HANDS"] = "4"
	m["COOKIE_SECURE"] = "true"
	m["DEAL_GRACE"] = "0s"
	m["FOLD_PAUSE"] = "1s"
	m["SHOWDOWN_PAUSE"] = "2s"
	m["RUNOUT_STREET_PAUSE"] = "500ms"
	m["REACTION_INTERVAL"] = "4s"
	m["BOT_THINK_MIN"] = "200ms"
	m["BOT_THINK_MAX"] = "400ms"
	m["BOT_STACK_BB"] = "50"
	// 9 seats need 9 bot names.
	m["BOT_NAMES"] = "Ana, Bia, Caio, Duda, Edu, Fê, Gui, Hugo, Iara"
	cfg, err := loadConfig(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9000" || cfg.Rules.TurnTime != 5*time.Second || cfg.Rules.MaxSeats != 9 || cfg.Rules.PrivateTablesPerAddress != 3 || !cfg.SecureCookie {
		t.Fatalf("cfg = %+v", cfg)
	}
	r := cfg.Rules
	if r.BotThinkMin != 200*time.Millisecond || r.BotThinkMax != 400*time.Millisecond || r.BotStackBB != 50 {
		t.Fatalf("bot rules = %v %v %d", r.BotThinkMin, r.BotThinkMax, r.BotStackBB)
	}
	if r.RecapMinHands != 4 {
		t.Fatalf("recap min hands = %d", r.RecapMinHands)
	}
	if r.DealGrace != 0 || r.FoldPause != time.Second || r.ShowdownPause != 2*time.Second ||
		r.RunoutStreetPause != 500*time.Millisecond || r.ReactionInterval != 4*time.Second {
		t.Fatalf("pace rules = %+v", r)
	}
	if len(r.BotNames) != 9 || r.BotNames[5] != "Fê" {
		t.Fatalf("bot names = %q", r.BotNames)
	}
	if b := cfg.Rules.BlindOptions; len(b) != 2 || b[1] != (table.BlindLevel{Small: 5, Big: 10}) {
		t.Fatalf("blinds = %+v", b)
	}
}

func TestLoadConfigAccounts(t *testing.T) {
	cfg, err := loadConfig(env(base()))
	if err != nil || cfg.Rules.Accounts || cfg.Wallet != wallet.DefaultConfig() || cfg.SessionDuration != 30*24*time.Hour ||
		cfg.Google.Issuer != "https://accounts.google.com" {
		t.Fatalf("defaults = %+v, %v", cfg, err)
	}
	on := func(change map[string]string) (config, error) {
		m := base()
		m["ACCOUNTS"] = "true"
		m["GOOGLE_CLIENT_ID"], m["GOOGLE_CLIENT_SECRET"] = "id", "secret"
		m["GOOGLE_REDIRECT_URL"] = "https://site.example/api/auth/google/callback"
		maps.Copy(m, change)
		return loadConfig(env(m))
	}
	cfg, err = on(map[string]string{
		"WALLET_BUY_IN_MIN_BB": "20", "WALLET_BUY_IN_MAX_BB": "200", "WALLET_RETURN_WINDOW": "1m", "WALLET_ABSENCE_LIMIT": "2m",
		"WELCOME_CHIPS": "100", "REFILL_CHIPS": "200", "REFILL_INTERVAL": "3s", "SESSION_DURATION": "1h", "OIDC_ISSUER": "http://localhost:9",
	})
	if err != nil {
		t.Fatal(err)
	}
	r := cfg.Rules
	if !r.Accounts || r.WalletBuyInMinBB != 20 || r.WalletBuyInMaxBB != 200 || r.WalletReturnWindow != time.Minute || r.WalletAbsenceLimit != 2*time.Minute {
		t.Fatalf("rules = %+v", r)
	}
	if cfg.Wallet != (wallet.Config{Welcome: 100, Refill: 200, RefillInterval: 3 * time.Second}) || cfg.SessionDuration != time.Hour {
		t.Fatalf("wallet = %+v, session %s", cfg.Wallet, cfg.SessionDuration)
	}
	if g := cfg.Google; g.ClientID != "id" || g.ClientSecret != "secret" || g.Issuer != "http://localhost:9" || g.RedirectURL == "" {
		t.Fatalf("google = %+v", g)
	}
	for key, bad := range map[string][]string{
		"GOOGLE_CLIENT_ID":     {""},
		"GOOGLE_CLIENT_SECRET": {""},
		"GOOGLE_REDIRECT_URL":  {"", "/callback", "https://site.example/other"},
		"OIDC_ISSUER":          {"http://evil.example", "http://localhost.evil.example", "accounts.google.com"},
	} {
		for _, v := range bad {
			if _, err := on(map[string]string{key: v}); err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("%s=%q: %v", key, v, err)
			}
		}
	}
}

func TestLoadConfigPasswordLogin(t *testing.T) {
	cfg, err := loadConfig(env(base()))
	if err != nil || cfg.PasswordLogin || cfg.Passwords != account.DefaultPasswordConfig() {
		t.Fatalf("defaults = %+v, %v", cfg, err)
	}
	m := base()
	m["PASSWORD_LOGIN"] = "true"
	if cfg, err := loadConfig(env(m)); err != nil || cfg.PasswordLogin {
		t.Fatalf("with accounts off: %v, %v", cfg.PasswordLogin, err)
	}
	m["ACCOUNTS"] = "true"
	m["GOOGLE_CLIENT_ID"], m["GOOGLE_CLIENT_SECRET"] = "id", "secret"
	m["GOOGLE_REDIRECT_URL"] = "https://site.example/api/auth/google/callback"
	if _, err := loadConfig(env(m)); err == nil || !strings.Contains(err.Error(), "SMTP_ADDR") {
		t.Fatalf("no mail service: %v", err)
	}
	maps.Copy(m, map[string]string{
		"SMTP_ADDR": "smtp.example.com:587", "SMTP_USER": "u", "SMTP_PASSWORD": "p", "MAIL_FROM": "PokerBagres <no-reply@example.com>",
		"EMAIL_CODE_TTL": "1m", "EMAIL_CODE_INTERVAL": "2s", "SIGNUP_TTL": "3m", "LOGIN_LOCK": "4m", "EMAIL_CODE_ATTEMPTS": "5",
		"EMAIL_CODES_PER_EMAIL": "6", "EMAIL_CODES_PER_ADDRESS": "7", "SIGNUPS_PER_ADDRESS": "8", "LOGIN_ATTEMPTS": "9",
	})
	cfg, err = loadConfig(env(m))
	want := account.PasswordConfig{
		Confirm: true,
		CodeTTL: time.Minute, CodeInterval: 2 * time.Second, SignupTTL: 3 * time.Minute, LoginLock: 4 * time.Minute,
		CodeAttempts: 5, CodesPerEmail: 6, CodesPerAddress: 7, SignupsPerAddress: 8, LoginAttempts: 9,
	}
	if err != nil || !cfg.PasswordLogin || cfg.Passwords != want || cfg.Mail.Addr != "smtp.example.com:587" {
		t.Fatalf("cfg = %+v, %v", cfg, err)
	}
}

func TestLoadConfigAccountsWithoutGoogle(t *testing.T) {
	m := base()
	m["ACCOUNTS"] = "true"
	m["GOOGLE_REDIRECT_URL"] = "http://localhost:5173/api/auth/google/callback" // left as in .env.example
	if _, err := loadConfig(env(m)); err == nil || !strings.Contains(err.Error(), "PASSWORD_LOGIN") {
		t.Fatalf("no way to sign in: %v", err)
	}
	maps.Copy(m, map[string]string{
		"PASSWORD_LOGIN": "true", "SMTP_ADDR": "smtp.example.com:2587", "SMTP_USER": "u", "SMTP_PASSWORD": "p", "MAIL_FROM": "no-reply@example.com",
	})
	cfg, err := loadConfig(env(m))
	if err != nil || !cfg.Rules.Accounts || !cfg.PasswordLogin || googleOn(cfg.Google) {
		t.Fatalf("only email: %+v, %v", cfg, err)
	}
	for _, k := range []string{"SMTP_ADDR", "SMTP_USER", "SMTP_PASSWORD", "MAIL_FROM"} {
		delete(m, k)
	}
	if _, err := loadConfig(env(m)); err == nil || !strings.Contains(err.Error(), "EMAIL_CONFIRMATION") {
		t.Fatalf("no mail service: %v", err)
	}
	m["EMAIL_CONFIRMATION"] = "false"
	if cfg, err := loadConfig(env(m)); err != nil || !cfg.PasswordLogin || cfg.Passwords.Confirm {
		t.Fatalf("no confirmation: %+v, %v", cfg, err)
	}
	m["GOOGLE_CLIENT_ID"] = "id" // half a credential is a mistake
	if _, err := loadConfig(env(m)); err == nil || !strings.Contains(err.Error(), "GOOGLE_CLIENT_SECRET") {
		t.Fatalf("no secret: %v", err)
	}
}

func TestLoadConfigSitAndGo(t *testing.T) {
	cfg, err := loadConfig(env(base()))
	if err != nil || !reflect.DeepEqual(cfg.Tournament, tournament.DefaultConfig()) || cfg.Tournament.Enabled {
		t.Fatalf("defaults = %+v, %v", cfg.Tournament, err)
	}
	m := base()
	m["SIT_AND_GO"] = "true"
	if cfg, err = loadConfig(env(m)); err != nil || cfg.Tournament.Enabled {
		t.Fatalf("on without accounts: %v, %v", cfg.Tournament.Enabled, err)
	}
	maps.Copy(m, map[string]string{
		"ACCOUNTS": "true", "GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "secret",
		"GOOGLE_REDIRECT_URL": "https://site.example/api/auth/google/callback",
		"SIT_AND_GO_MENU":     "200x3, 300x4", "SIT_AND_GO_STACK": "99", "SIT_AND_GO_BLINDS": "1/2,2/4", "SIT_AND_GO_LEVEL_TIME": "1s",
		"SIT_AND_GO_PRIZES": "3:100,4:70/30", "SIT_AND_GO_START_DELAY": "2s", "SIT_AND_GO_RESUME_DELAY": "3s",
		"SIT_AND_GO_AWAY_TIME": "4s", "SIT_AND_GO_QUEUE_GRACE": "5s",
	})
	want := tournament.Config{
		Enabled: true, Menu: []tournament.Offer{{BuyIn: 200, Seats: 3}, {BuyIn: 300, Seats: 4}},
		Structure: tournament.Structure{
			StartingStack: 99, Levels: []tournament.BlindLevel{{Small: 1, Big: 2}, {Small: 2, Big: 4}}, LevelTime: time.Second,
			Prizes: map[int][]int64{3: {100}, 4: {70, 30}}, StartDelay: 2 * time.Second, ResumeDelay: 3 * time.Second,
			AwayTime: 4 * time.Second, QueueGrace: 5 * time.Second,
		},
	}
	if cfg, err = loadConfig(env(m)); err != nil || !reflect.DeepEqual(cfg.Tournament, want) {
		t.Fatalf("got %+v, %v", cfg.Tournament, err)
	}
}

func TestLoadConfigLeagues(t *testing.T) {
	cfg, err := loadConfig(env(base()))
	if err != nil || !reflect.DeepEqual(cfg.League, league.DefaultConfig()) || cfg.League.Enabled {
		t.Fatalf("defaults = %+v, %v", cfg.League, err)
	}
	m := base()
	m["LEAGUES"] = "true"
	if cfg, err = loadConfig(env(m)); err != nil || cfg.League.Enabled {
		t.Fatalf("on without accounts: %v, %v", cfg.League.Enabled, err)
	}
	maps.Copy(m, map[string]string{
		"ACCOUNTS": "true", "GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "secret",
		"GOOGLE_REDIRECT_URL": "https://site.example/api/auth/google/callback",
		"SIT_AND_GO_STACK":    "99", "LEAGUE_START_GRACE": "2s", "LEAGUE_MATCH_SEATS": "5", "LEAGUE_MAX_MEMBERS": "7",
		"LEAGUES_PER_ACCOUNT": "8", "LEAGUE_WIN_BONUS": "4",
	})
	want := league.Config{Enabled: true, StartGrace: 2 * time.Second, Seats: 5, MaxMembers: 7, MaxLeagues: 8, WinBonus: 4}
	want.Structure = tournament.DefaultConfig().Structure
	want.Structure.StartingStack = 99
	if cfg, err = loadConfig(env(m)); err != nil || cfg.Tournament.Enabled || !reflect.DeepEqual(cfg.League, want) {
		t.Fatalf("got %+v, %v", cfg.League, err)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	tests := []struct {
		key, value, want string
	}{
		{"DATABASE_URL", "", "DATABASE_URL"},
		{"GUEST_COOKIE_SECRET", "short", "GUEST_COOKIE_SECRET"},
		{"TURN_TIME", "abc", "TURN_TIME"},
		{"TURN_TIME", "0s", "turn time"},
		{"DEAL_GRACE", "-1s", "deal grace"},
		{"FOLD_PAUSE", "0s", "fold pause"},
		{"MIN_SEATS", "x", "MIN_SEATS"},
		{"BLIND_OPTIONS", "10-20", "BLIND_OPTIONS"},
		{"NO_REBUY_BLINDS", "10/20;x", "NO_REBUY_BLINDS"},
		{"NO_REBUY_LEVEL_TIME", "0s", "match level time"},
		{"BLIND_OPTIONS", "20/10", "invalid blinds"},
		{"MAX_SEATS", "12", "max seats"},
		{"MAX_SEATS", "9", "bot names"},
		{"BOT_THINK_MIN", "x", "BOT_THINK_MIN"},
		{"BOT_THINK_MAX", "30s", "bot think max"},
		{"BOT_STACK_BB", "x", "BOT_STACK_BB"},
		{"BOT_NAMES", "Ana,Bia", "bot names"},
		{"PUBLIC_TABLES", "yes", "PUBLIC_TABLES"},
		{"PUBLIC_TABLES_PER_GUEST", "0", "per guest"},
		{"PRIVATE_TABLES_PER_ADDRESS", "0", "private tables per address"},
		{"PUBLIC_ABSENCE_LIMIT", "x", "PUBLIC_ABSENCE_LIMIT"},
		{"BLOCKED_TERMS", "droga,,", "blocked term"},
		{"ACCOUNTS", "yes", "ACCOUNTS"},
		{"WALLET_BUY_IN_MAX_BB", "39", "wallet buy-in"},
		{"WALLET_ABSENCE_LIMIT", "0s", "wallet absence limit"},
		{"WELCOME_CHIPS", "0", "welcome chips"},
		{"REFILL_CHIPS", "x", "REFILL_CHIPS"},
		{"REFILL_INTERVAL", "4", "REFILL_INTERVAL"},
		{"SESSION_DURATION", "0s", "SESSION_DURATION"},
		{"PASSWORD_LOGIN", "yes", "PASSWORD_LOGIN"},
		{"SIT_AND_GO", "yes", "SIT_AND_GO"},
		{"SIT_AND_GO_MENU", "500", "SIT_AND_GO_MENU"},
		{"SIT_AND_GO_MENU", "500x7", "7 seats"},
		{"SIT_AND_GO_BLINDS", "10", "SIT_AND_GO_BLINDS"},
		{"SIT_AND_GO_PRIZES", "2=100", "SIT_AND_GO_PRIZES"},
		{"SIT_AND_GO_PRIZES", "2:100", "no prizes for 4 players"},
		{"SIT_AND_GO_STACK", "0", "starting stack"},
		{"SIT_AND_GO_LEVEL_TIME", "0s", "times must be positive"},
		{"LEAGUES", "yes", "LEAGUES"},
		{"LEAGUE_START_GRACE", "0s", "start grace"},
		{"LEAGUE_MATCH_SEATS", "7", "2 to 6 seats"},
		{"LEAGUE_MAX_MEMBERS", "1", "limits"},
		{"LEAGUE_WIN_BONUS", "-1", "bonus"},
		{"EMAIL_CODE_TTL", "2h", "email code ttl"},
		{"SIGNUPS_PER_ADDRESS", "0", "signups per address"},
	}
	for _, tt := range tests {
		m := base()
		m[tt.key] = tt.value
		_, err := loadConfig(env(m))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s=%q: err = %v, want mention of %q", tt.key, tt.value, err, tt.want)
		}
	}
}

func TestLoadConfigPublicURL(t *testing.T) {
	for in, want := range map[string]string{
		"":                             "",
		"https://pokerbagres.example":  "https://pokerbagres.example",
		"https://pokerbagres.example/": "https://pokerbagres.example",
		"http://localhost:8080":        "http://localhost:8080",
		"http://127.0.0.1:8080":        "http://127.0.0.1:8080",
	} {
		m := base()
		m["PUBLIC_URL"] = in
		cfg, err := loadConfig(env(m))
		if err != nil || cfg.PublicURL != want {
			t.Errorf("%q: %q, %v; want %q", in, cfg.PublicURL, err, want)
		}
	}
	for _, in := range []string{
		"pokerbagres.example", "http://pokerbagres.example", "ftp://pokerbagres.example", "https://", "https://:443",
		"https://pokerbagres.example/site", "https://pokerbagres.example?a=1", "https://pokerbagres.example/#a",
		"https://me:pw@pokerbagres.example", "https://poker bagres.example",
	} {
		m := base()
		m["PUBLIC_URL"] = in
		if _, err := loadConfig(env(m)); err == nil || !strings.Contains(err.Error(), "PUBLIC_URL") {
			t.Errorf("%q: error = %v", in, err)
		}
	}
}
