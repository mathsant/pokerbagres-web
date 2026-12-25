package main

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/league"
	"github.com/mathsant/pokerbagres-web/internal/mail"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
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
	// PublicURL is the address people use, as https://host, for the image in the
	// preview of a shared link; empty leaves the image out.
	PublicURL string
	Rules     table.Rules

	// Accounts; used only when Rules.Accounts is on.
	Wallet          wallet.Config
	SessionDuration time.Duration
	// Google is on when it has a credential; without one, PasswordLogin must be on.
	Google account.GoogleConfig

	// PasswordLogin lets people sign in with email and password too. It has no
	// effect with accounts off.
	PasswordLogin bool
	Passwords     account.PasswordConfig
	Mail          mail.Config

	// Tournament is the Sit & Go. It has no effect with accounts off.
	Tournament tournament.Config
	// League is the leagues, with the matches of the Sit & Go, on or off. It
	// has no effect with accounts off.
	League league.Config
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
		Tournament: tournament.DefaultConfig(),
		League:     league.DefaultConfig(),
		Passwords:  account.DefaultPasswordConfig(),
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
	publicURL, err := parsePublicURL(getenv("PUBLIC_URL"))
	if err != nil {
		return config{}, err
	}
	cfg.PublicURL = publicURL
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
		{"NO_REBUY_LEVEL_TIME", &r.MatchLevelTime},
		{"NO_REBUY_START_DELAY", &r.MatchStartDelay},
		{"NO_REBUY_AWAY_TIME", &r.MatchAwayTime},
		{"REFILL_INTERVAL", &cfg.Wallet.RefillInterval},
		{"SESSION_DURATION", &cfg.SessionDuration},
		{"EMAIL_CODE_TTL", &cfg.Passwords.CodeTTL},
		{"EMAIL_CODE_INTERVAL", &cfg.Passwords.CodeInterval},
		{"SIGNUP_TTL", &cfg.Passwords.SignupTTL},
		{"LOGIN_LOCK", &cfg.Passwords.LoginLock},
		{"SIT_AND_GO_LEVEL_TIME", &cfg.Tournament.LevelTime},
		{"SIT_AND_GO_START_DELAY", &cfg.Tournament.StartDelay},
		{"SIT_AND_GO_RESUME_DELAY", &cfg.Tournament.ResumeDelay},
		{"SIT_AND_GO_AWAY_TIME", &cfg.Tournament.AwayTime},
		{"SIT_AND_GO_QUEUE_GRACE", &cfg.Tournament.QueueGrace},
		{"LEAGUE_START_GRACE", &cfg.League.StartGrace},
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
		{"RECAP_MIN_HANDS", &r.RecapMinHands},
		{"PRIVATE_TABLES_PER_ADDRESS", &r.PrivateTablesPerAddress},
		{"PUBLIC_TABLES_PER_GUEST", &r.PublicTablesPerGuest},
		{"PUBLIC_TABLES_PER_ADDRESS", &r.PublicTablesPerAddress},
		{"EMAIL_CODE_ATTEMPTS", &cfg.Passwords.CodeAttempts},
		{"EMAIL_CODES_PER_EMAIL", &cfg.Passwords.CodesPerEmail},
		{"EMAIL_CODES_PER_ADDRESS", &cfg.Passwords.CodesPerAddress},
		{"SIGNUPS_PER_ADDRESS", &cfg.Passwords.SignupsPerAddress},
		{"LOGIN_ATTEMPTS", &cfg.Passwords.LoginAttempts},
		{"LEAGUE_MATCH_SEATS", &cfg.League.Seats},
		{"LEAGUE_MAX_MEMBERS", &cfg.League.MaxMembers},
		{"LEAGUES_PER_ACCOUNT", &cfg.League.MaxLeagues},
		{"LEAGUE_WIN_BONUS", &cfg.League.WinBonus},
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
		{"SIT_AND_GO_STACK", &cfg.Tournament.StartingStack},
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
		"PUBLIC_TABLES": &r.PublicTables, "ACCOUNTS": &r.Accounts, "PASSWORD_LOGIN": &cfg.PasswordLogin, "EMAIL_CONFIRMATION": &cfg.Passwords.Confirm,
		"SIT_AND_GO": &cfg.Tournament.Enabled, "LEAGUES": &cfg.League.Enabled,
	} {
		switch v := getenv(key); v {
		case "":
		case "true", "false":
			*dst = v == "true"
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
		blinds, err := parseBlinds("BLIND_OPTIONS", v)
		if err != nil {
			return config{}, err
		}
		r.BlindOptions = blinds
	}
	if v := getenv("NO_REBUY_BLINDS"); v != "" {
		r.MatchLevels = nil
		for scale := range strings.SplitSeq(v, ";") {
			blinds, err := parseBlinds("NO_REBUY_BLINDS", scale)
			if err != nil {
				return config{}, err
			}
			r.MatchLevels = append(r.MatchLevels, blinds)
		}
	}
	if err := loadTournament(getenv, &cfg.Tournament); err != nil {
		return config{}, err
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
	if err := cfg.Tournament.Validate(); err != nil {
		return config{}, fmt.Errorf("config: %w", err)
	}
	if err := cfg.League.Validate(); err != nil {
		return config{}, fmt.Errorf("config: %w", err)
	}
	cfg.League.Structure = cfg.Tournament.Structure
	cfg.League.Enabled = cfg.League.Enabled && r.Accounts
	cfg.Tournament.Enabled = cfg.Tournament.Enabled && r.Accounts
	cfg.PasswordLogin = cfg.PasswordLogin && r.Accounts
	if cfg.PasswordLogin && cfg.Passwords.Confirm {
		if _, err := mail.NewSMTP(cfg.Mail); err != nil {
			return config{}, fmt.Errorf("config: PASSWORD_LOGIN=true needs a mail service, or EMAIL_CONFIRMATION=false: %w", err)
		}
	}
	if cfg.SessionDuration <= 0 {
		return config{}, errors.New("config: SESSION_DURATION must be positive")
	}
	if cfg.Google.Issuer == "" {
		cfg.Google.Issuer = account.GoogleIssuer
	}
	if r.Accounts && !googleOn(cfg.Google) && !cfg.PasswordLogin {
		return config{}, errors.New("config: ACCOUNTS=true needs a way to sign in: GOOGLE_CLIENT_ID and the other GOOGLE_ values, or PASSWORD_LOGIN=true")
	}
	if r.Accounts && googleOn(cfg.Google) {
		if err := checkGoogle(cfg.Google); err != nil {
			return config{}, err
		}
	}
	return cfg, nil
}

// parsePublicURL accepts only an origin, and http only on localhost: a wrong
// address would publish previews with a broken image.
func parsePublicURL(v string) (string, error) {
	if v == "" {
		return "", nil
	}
	origin := strings.TrimSuffix(v, "/")
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.Scheme+"://"+u.Host != origin ||
		u.Scheme != "https" && (u.Scheme != "http" || !isLocal(u)) {
		return "", errors.New("config: PUBLIC_URL must be the address of the site, as https://example.com, with no path")
	}
	return origin, nil
}

func isLocal(u *url.URL) bool {
	return u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
}

// googleOn reports whether any part of the credential was given: a missing part
// is then a mistake, not a choice. The redirect URL alone is no credential.
func googleOn(g account.GoogleConfig) bool {
	return g.ClientID != "" || g.ClientSecret != ""
}

// checkGoogle stops a server where the way in with Google could not work, or
// where a fake Google could be reached over the network.
func checkGoogle(g account.GoogleConfig) error {
	if g.ClientID == "" {
		return errors.New("config: GOOGLE_CLIENT_ID is required to sign in with Google")
	}
	if g.ClientSecret == "" {
		return errors.New("config: GOOGLE_CLIENT_SECRET is required to sign in with Google")
	}
	const callback = "/api/auth/google/callback"
	if u, err := url.Parse(g.RedirectURL); err != nil || u.Host == "" || u.Path != callback {
		return fmt.Errorf("config: GOOGLE_REDIRECT_URL must be the address of the site followed by %s", callback)
	}
	u, err := url.Parse(g.Issuer)
	if err != nil || u.Host == "" || u.Scheme != "https" && (u.Scheme != "http" || !isLocal(u)) {
		return errors.New("config: OIDC_ISSUER must use https, except on localhost")
	}
	return nil
}

// loadTournament reads the lists of the Sit & Go: the menu as "500x2,1000x4",
// the blinds, and the prizes as "2:100,4:65/35".
func loadTournament(getenv func(string) string, c *tournament.Config) error {
	if v := getenv("SIT_AND_GO_MENU"); v != "" {
		c.Menu = nil
		for _, part := range splitList(v) {
			buyIn, seats, ok := strings.Cut(part, "x")
			b, err1 := strconv.ParseInt(buyIn, 10, 64)
			s, err2 := strconv.Atoi(seats)
			if !ok || err1 != nil || err2 != nil {
				return fmt.Errorf("config: SIT_AND_GO_MENU=%q must look like 500x2,1000x4", v)
			}
			c.Menu = append(c.Menu, tournament.Offer{BuyIn: b, Seats: s})
		}
	}
	if v := getenv("SIT_AND_GO_BLINDS"); v != "" {
		blinds, err := parseBlinds("SIT_AND_GO_BLINDS", v)
		if err != nil {
			return err
		}
		c.Levels = nil
		for _, b := range blinds {
			c.Levels = append(c.Levels, tournament.BlindLevel(b))
		}
	}
	if v := getenv("SIT_AND_GO_PRIZES"); v != "" {
		c.Prizes = map[int][]int64{}
		for _, part := range splitList(v) {
			players, shares, ok := strings.Cut(part, ":")
			n, err := strconv.Atoi(players)
			for share := range strings.SplitSeq(shares, "/") {
				p, err2 := strconv.ParseInt(share, 10, 64)
				c.Prizes[n] = append(c.Prizes[n], p)
				err = errors.Join(err, err2)
			}
			if !ok || err != nil {
				return fmt.Errorf("config: SIT_AND_GO_PRIZES=%q must look like 2:100,4:65/35", v)
			}
		}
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
func parseBlinds(key, v string) ([]table.BlindLevel, error) {
	var out []table.BlindLevel
	for part := range strings.SplitSeq(v, ",") {
		small, big, ok := strings.Cut(strings.TrimSpace(part), "/")
		s, err1 := strconv.ParseInt(small, 10, 64)
		b, err2 := strconv.ParseInt(big, 10, 64)
		if !ok || err1 != nil || err2 != nil {
			return nil, fmt.Errorf("config: %s=%q must look like 10/20,25/50", key, v)
		}
		out = append(out, table.BlindLevel{Small: s, Big: b})
	}
	return out, nil
}
