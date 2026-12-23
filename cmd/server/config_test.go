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
