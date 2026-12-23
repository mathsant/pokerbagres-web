package main

import (
	"strings"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/table"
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
	if cfg.Addr != ":9000" || cfg.Rules.TurnTime != 5*time.Second || cfg.Rules.MaxSeats != 9 || !cfg.SecureCookie {
		t.Fatalf("cfg = %+v", cfg)
	}
	r := cfg.Rules
	if r.BotThinkMin != 200*time.Millisecond || r.BotThinkMax != 400*time.Millisecond || r.BotStackBB != 50 {
		t.Fatalf("bot rules = %v %v %d", r.BotThinkMin, r.BotThinkMax, r.BotStackBB)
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
		{"BLIND_OPTIONS", "20/10", "invalid blinds"},
		{"MAX_SEATS", "12", "max seats"},
		{"MAX_SEATS", "9", "bot names"},
		{"BOT_THINK_MIN", "x", "BOT_THINK_MIN"},
		{"BOT_THINK_MAX", "30s", "bot think max"},
		{"BOT_STACK_BB", "x", "BOT_STACK_BB"},
		{"BOT_NAMES", "Ana,Bia", "bot names"},
		{"PUBLIC_TABLES", "yes", "PUBLIC_TABLES"},
		{"PUBLIC_TABLES_PER_GUEST", "0", "per guest"},
		{"PUBLIC_ABSENCE_LIMIT", "x", "PUBLIC_ABSENCE_LIMIT"},
		{"BLOCKED_TERMS", "droga,,", "blocked term"},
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
