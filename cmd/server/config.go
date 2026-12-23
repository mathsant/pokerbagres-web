package main

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/mail"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// config is everything the server reads from the environment (R12).
type config struct {
	Addr         string
	DatabaseURL  string
	CookieSecret []byte
	SecureCookie bool // Secure attribute of the guest cookie; true behind HTTPS
	// ClientIPHeader is the header where the proxy in front of the server puts
	// the client address; empty uses the address of the connection.
	ClientIPHeader string
	Rules          table.Rules

	// Accounts; used only when Rules.Accounts is on.
	Wallet          wallet.Config
	SessionDuration time.Duration
	Google          account.GoogleConfig

	// PasswordLogin lets people sign in with email and password too. It has no
	// effect with accounts off.
	PasswordLogin bool
	Passwords     account.PasswordConfig
	Mail          mail.Config
}

const minSecretLen = 32

// loadConfig reads the environment through getenv (os.Getenv in main) and
// fails with a clear message on the first invalid value.
func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		Addr:           getenv("ADDR"),
		DatabaseURL:    getenv("DATABASE_URL"),
		CookieSecret:   []byte(getenv("GUEST_COOKIE_SECRET")),
		SecureCookie:   getenv("COOKIE_SECURE") == "true",
		ClientIPHeader: getenv("CLIENT_IP_HEADER"),
		Rules:          table.DefaultRules(),

		Wallet:          wallet.DefaultConfig(),
		SessionDuration: 30 * 24 * time.Hour,
		Google: account.GoogleConfig{
			ClientID: getenv("GOOGLE_CLIENT_ID"), ClientSecret: getenv("GOOGLE_CLIENT_SECRET"),
			RedirectURL: getenv("GOOGLE_REDIRECT_URL"), Issuer: getenv("OIDC_ISSUER"),
		},
		Passwords: account.DefaultPasswordConfig(),
		Mail: mail.Config{
			Addr: getenv("SMTP_ADDR"), User: getenv("SMTP_USER"), Password: getenv("SMTP_PASSWORD"), From: getenv("MAIL_FROM"),
		},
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
		{"PUBLIC_ABSENCE_LIMIT", &r.PublicAbsenceLimit},
		{"PUBLIC_IDLE_CLOSE", &r.PublicIdleClose},
		{"WALLET_RETURN_WINDOW", &r.WalletReturnWindow},
		{"WALLET_ABSENCE_LIMIT", &r.WalletAbsenceLimit},
		{"REFILL_INTERVAL", &cfg.Wallet.RefillInterval},
		{"SESSION_DURATION", &cfg.SessionDuration},
		{"EMAIL_CODE_TTL", &cfg.Passwords.CodeTTL},
		{"EMAIL_CODE_INTERVAL", &cfg.Passwords.CodeInterval},
		{"SIGNUP_TTL", &cfg.Passwords.SignupTTL},
		{"LOGIN_LOCK", &cfg.Passwords.LoginLock},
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
		{"MIN_SEATS", &r.MinSeats},
		{"MAX_SEATS", &r.MaxSeats},
		{"TIMEOUTS_TO_SIT_OUT", &r.TimeoutsToSitOut},
		{"PUBLIC_TABLES_PER_GUEST", &r.PublicTablesPerGuest},
		{"PUBLIC_TABLES_PER_ADDRESS", &r.PublicTablesPerAddress},
		{"EMAIL_CODE_ATTEMPTS", &cfg.Passwords.CodeAttempts},
		{"EMAIL_CODES_PER_EMAIL", &cfg.Passwords.CodesPerEmail},
		{"EMAIL_CODES_PER_ADDRESS", &cfg.Passwords.CodesPerAddress},
		{"SIGNUPS_PER_ADDRESS", &cfg.Passwords.SignupsPerAddress},
		{"LOGIN_ATTEMPTS", &cfg.Passwords.LoginAttempts},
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
		{"STARTING_STACK_BB", &r.StartingStackBB},
		{"BOT_STACK_BB", &r.BotStackBB},
		{"WALLET_BUY_IN_MIN_BB", &r.WalletBuyInMinBB},
		{"WALLET_BUY_IN_MAX_BB", &r.WalletBuyInMaxBB},
		{"WELCOME_CHIPS", &cfg.Wallet.Welcome},
		{"REFILL_CHIPS", &cfg.Wallet.Refill},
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
	for key, dst := range map[string]*bool{
		"PUBLIC_TABLES": &r.PublicTables, "ACCOUNTS": &r.Accounts, "PASSWORD_LOGIN": &cfg.PasswordLogin,
	} {
		switch v := getenv(key); v {
		case "", "false":
		case "true":
			*dst = true
		default:
			return config{}, fmt.Errorf("config: %s=%q must be true or false", key, v)
		}
	}
	if v := getenv("BOT_NAMES"); v != "" {
		r.BotNames = splitList(v)
	}
	if v := getenv("BLOCKED_TERMS"); v != "" {
		r.BlockedTerms = splitList(v)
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
	if err := cfg.Wallet.Validate(); err != nil {
		return config{}, fmt.Errorf("config: %w", err)
	}
	if err := cfg.Passwords.Validate(); err != nil {
		return config{}, fmt.Errorf("config: %w", err)
	}
	cfg.PasswordLogin = cfg.PasswordLogin && r.Accounts
	if cfg.PasswordLogin {
		if _, err := mail.NewSMTP(cfg.Mail); err != nil {
			return config{}, fmt.Errorf("config: PASSWORD_LOGIN=true needs a mail service: %w", err)
		}
	}
	if cfg.SessionDuration <= 0 {
		return config{}, errors.New("config: SESSION_DURATION must be positive")
	}
	if cfg.Google.Issuer == "" {
		cfg.Google.Issuer = account.GoogleIssuer
	}
	if r.Accounts {
		if err := checkGoogle(cfg.Google); err != nil {
			return config{}, err
		}
	}
	return cfg, nil
}

// checkGoogle stops a server with accounts on where nobody could sign in, or
// where a fake Google could be reached over the network.
func checkGoogle(g account.GoogleConfig) error {
	if g.ClientID == "" {
		return errors.New("config: GOOGLE_CLIENT_ID is required when ACCOUNTS=true")
	}
	if g.ClientSecret == "" {
		return errors.New("config: GOOGLE_CLIENT_SECRET is required when ACCOUNTS=true")
	}
	const callback = "/api/auth/google/callback"
	if u, err := url.Parse(g.RedirectURL); err != nil || u.Host == "" || u.Path != callback {
		return fmt.Errorf("config: GOOGLE_REDIRECT_URL must be the address of the site followed by %s", callback)
	}
	u, err := url.Parse(g.Issuer)
	if err != nil || u.Host == "" || u.Scheme != "https" && (u.Scheme != "http" || u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1") {
		return errors.New("config: OIDC_ISSUER must use https, except on localhost")
	}
	return nil
}

// splitList reads "a, b,c".
func splitList(v string) []string {
	var out []string
	for s := range strings.SplitSeq(v, ",") {
		out = append(out, strings.TrimSpace(s))
	}
	return out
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
