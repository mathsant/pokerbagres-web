package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/table"
)

// config is everything the server reads from the environment (R12).
type config struct {
	Addr         string
	DatabaseURL  string
	CookieSecret []byte
	SecureCookie bool // Secure attribute of the guest cookie; true behind HTTPS
	Rules        table.Rules
}

const minSecretLen = 32

// loadConfig reads the environment through getenv (os.Getenv in main) and
// fails with a clear message on the first invalid value.
func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		Addr:         getenv("ADDR"),
		DatabaseURL:  getenv("DATABASE_URL"),
		CookieSecret: []byte(getenv("GUEST_COOKIE_SECRET")),
		SecureCookie: getenv("COOKIE_SECURE") == "true",
		Rules:        table.DefaultRules(),
	}
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.DatabaseURL == "" {
		return config{}, errors.New("config: DATABASE_URL is required")
	}
	if len(cfg.CookieSecret) < minSecretLen {
		return config{}, fmt.Errorf("config: GUEST_COOKIE_SECRET must have at least %d characters", minSecretLen)
	}

	r := &cfg.Rules
	durations := []struct {
		key string
		dst *time.Duration
	}{
		{"TURN_TIME", &r.TurnTime},
		{"RESERVE_TIME", &r.ReserveTime},
		{"DEAL_GRACE", &r.DealGrace},
		{"FOLD_PAUSE", &r.FoldPause},
		{"SHOWDOWN_PAUSE", &r.ShowdownPause},
		{"RUNOUT_STREET_PAUSE", &r.RunoutStreetPause},
		{"REACTION_INTERVAL", &r.ReactionInterval},
		{"IDLE_CLOSE", &r.IdleClose},
		{"BOT_THINK_MIN", &r.BotThinkMin},
		{"BOT_THINK_MAX", &r.BotThinkMax},
	}
	for _, d := range durations {
		if v := getenv(d.key); v != "" {
			parsed, err := time.ParseDuration(v)
			if err != nil {
				return config{}, fmt.Errorf("config: %s=%q is not a duration such as 20s: %w", d.key, v, err)
			}
			*d.dst = parsed
		}
	}
	ints := []struct {
		key string
		dst *int
	}{
		{"MIN_SEATS", &r.MinSeats}, {"MAX_SEATS", &r.MaxSeats}, {"TIMEOUTS_TO_SIT_OUT", &r.TimeoutsToSitOut},
	}
	for _, i := range ints {
		if v := getenv(i.key); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				return config{}, fmt.Errorf("config: %s=%q is not a whole number", i.key, v)
			}
			*i.dst = n
		}
	}
	int64s := []struct {
		key string
		dst *int64
	}{
		{"STARTING_STACK_BB", &r.StartingStackBB}, {"BOT_STACK_BB", &r.BotStackBB},
	}
	for _, i := range int64s {
		if v := getenv(i.key); v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return config{}, fmt.Errorf("config: %s=%q is not a whole number", i.key, v)
			}
			*i.dst = n
		}
	}
	if v := getenv("BOT_NAMES"); v != "" {
		var names []string
		for n := range strings.SplitSeq(v, ",") {
			names = append(names, strings.TrimSpace(n))
		}
		r.BotNames = names
	}
	if v := getenv("BLIND_OPTIONS"); v != "" {
		blinds, err := parseBlinds(v)
		if err != nil {
			return config{}, err
		}
		r.BlindOptions = blinds
	}
	if err := r.Validate(); err != nil {
		return config{}, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}

// parseBlinds reads "10/20,25/50".
func parseBlinds(v string) ([]table.BlindLevel, error) {
	var out []table.BlindLevel
	for part := range strings.SplitSeq(v, ",") {
		small, big, ok := strings.Cut(strings.TrimSpace(part), "/")
		s, err1 := strconv.ParseInt(small, 10, 64)
		b, err2 := strconv.ParseInt(big, 10, 64)
		if !ok || err1 != nil || err2 != nil {
			return nil, fmt.Errorf("config: BLIND_OPTIONS=%q must look like 10/20,25/50", v)
		}
		out = append(out, table.BlindLevel{Small: s, Big: b})
	}
	return out, nil
}
