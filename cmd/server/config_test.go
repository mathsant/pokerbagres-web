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
	cfg, err := loadConfig(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9000" || cfg.Rules.TurnTime != 5*time.Second || cfg.Rules.MaxSeats != 9 || !cfg.SecureCookie {
		t.Fatalf("cfg = %+v", cfg)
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
		{"MIN_SEATS", "x", "MIN_SEATS"},
		{"BLIND_OPTIONS", "10-20", "BLIND_OPTIONS"},
		{"BLIND_OPTIONS", "20/10", "invalid blinds"},
		{"MAX_SEATS", "12", "max seats"},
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
