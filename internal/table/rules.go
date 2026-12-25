// Package table runs live poker tables: one goroutine per table wraps the pure
// engine of internal/poker with seats, timers, the scoreboard and persistence.
package table

import (
	"errors"
	"fmt"
	"time"
)

// BlindLevel is a small/big blind pair a table can be created with.
type BlindLevel struct {
	Small int64
	Big   int64
}

// Rules are the server-wide values of every table (RF-042).
type Rules struct {
	TurnTime      time.Duration
	ReserveTime   time.Duration
	DealGrace     time.Duration // before the clock of the first turn after new cards
	FoldPause     time.Duration // between hands when everyone else folded
	ShowdownPause time.Duration // between hands after a showdown
	// RunoutStreetPause is added to ShowdownPause for each street dealt after
	// the last action, with everyone all-in.
	RunoutStreetPause time.Duration
	ReactionInterval  time.Duration // least time between two reactions of a person
	StartingStackBB   int64
	BlindOptions      []BlindLevel
	MinSeats          int
	MaxSeats          int
	TimeoutsToSitOut  int
	IdleClose         time.Duration
	// RecapMinHands is the least hands of a night with a recap (spec 015).
	RecapMinHands int
	// PrivateTablesPerAddress is how many private tables an internet address
	// may create in an hour.
	PrivateTablesPerAddress int

	// Bots (spec 003).
	BotThinkMin time.Duration // a bot acts between these two after its turn starts
	BotThinkMax time.Duration
	BotStackBB  int64    // stack of each bot buy-in, in big blinds
	BotNames    []string // nicknames drawn for new bots

	// Public tables (spec 005).
	PublicTables           bool          // off: none can be listed or created
	PublicTablesPerGuest   int           // open public tables a guest may have created
	PublicTablesPerAddress int           // and all the guests of an internet address
	PublicAbsenceLimit     time.Duration // an absent person loses the seat after this
	PublicIdleClose        time.Duration // like IdleClose, for public tables
	BlockedTerms           []string      // refused in nicknames and names of public tables

	// Accounts and tables played with wallet chips (spec 006).
	Accounts           bool // off: wallet tables cannot be created, and close at start
	WalletBuyInMinBB   int64
	WalletBuyInMaxBB   int64
	WalletReturnWindow time.Duration // who comes back within it brings the stack they left with
	WalletAbsenceLimit time.Duration // like PublicAbsenceLimit, for private wallet tables

	// Tables without rebuy (spec 017).
	MatchLevels     [][]BlindLevel // each scale starts at the blinds of the tables that use it
	MatchLevelTime  time.Duration
	MatchStartDelay time.Duration // a full public table starts after this
	MatchAwayTime   time.Duration // turn of someone who is away
}

// DefaultRules returns the values of the spec.
func DefaultRules() Rules {
	return Rules{
		TurnTime:          20 * time.Second,
		ReserveTime:       30 * time.Second,
		DealGrace:         2500 * time.Millisecond,
		FoldPause:         3 * time.Second,
		ShowdownPause:     7500 * time.Millisecond,
		RunoutStreetPause: 2500 * time.Millisecond,
		ReactionInterval:  3 * time.Second,
		StartingStackBB:   100,
		BlindOptions:      []BlindLevel{{10, 20}, {25, 50}, {50, 100}, {100, 200}},
		MinSeats:          2,
		MaxSeats:          6,
		TimeoutsToSitOut:  2,
		IdleClose:         30 * time.Minute,
		RecapMinHands:     10,

		PrivateTablesPerAddress: 20,

		BotThinkMin: 1 * time.Second,
		BotThinkMax: 4 * time.Second,
		BotStackBB:  100,
		BotNames:    []string{"Traíra", "Dourado", "Piaba", "Pintado", "Lambari", "Cascudo", "Tucunaré", "Surubim"},

		PublicTablesPerGuest:   1,
		PublicTablesPerAddress: 5,
		PublicAbsenceLimit:     5 * time.Minute,
		PublicIdleClose:        5 * time.Minute,
		BlockedTerms:           DefaultBlockedTerms(),

		WalletBuyInMinBB:   40,
		WalletBuyInMaxBB:   100,
		WalletReturnWindow: 30 * time.Minute,
		WalletAbsenceLimit: 30 * time.Minute,

		MatchLevels: [][]BlindLevel{
			{{10, 20}, {15, 30}, {25, 50}, {50, 100}, {75, 150}, {100, 200}, {150, 300}, {200, 400}},
			{{25, 50}, {40, 80}, {60, 120}, {125, 250}, {190, 380}, {250, 500}, {375, 750}, {500, 1000}},
			{{50, 100}, {75, 150}, {125, 250}, {250, 500}, {375, 750}, {500, 1000}, {750, 1500}, {1000, 2000}},
			{{100, 200}, {150, 300}, {250, 500}, {500, 1000}, {750, 1500}, {1000, 2000}, {1500, 3000}, {2000, 4000}},
		},
		MatchLevelTime:  5 * time.Minute,
		MatchStartDelay: 10 * time.Second,
		MatchAwayTime:   1 * time.Second,
	}
}

// Validate reports the first invalid value.
func (r Rules) Validate() error {
	for name, d := range map[string]time.Duration{
		"turn time": r.TurnTime, "reserve time": r.ReserveTime,
		"fold pause": r.FoldPause, "showdown pause": r.ShowdownPause, "idle close": r.IdleClose,
		"reaction interval": r.ReactionInterval, "public absence limit": r.PublicAbsenceLimit,
		"public idle close": r.PublicIdleClose, "wallet return window": r.WalletReturnWindow,
		"wallet absence limit": r.WalletAbsenceLimit, "match level time": r.MatchLevelTime,
		"match start delay": r.MatchStartDelay, "match away time": r.MatchAwayTime,
	} {
		if d <= 0 {
			return fmt.Errorf("rules: %s must be positive, got %s", name, d)
		}
	}
	switch {
	case r.DealGrace < 0:
		return errors.New("rules: deal grace must not be negative")
	case r.RunoutStreetPause < 0:
		return errors.New("rules: runout street pause must not be negative")
	case r.StartingStackBB <= 0:
		return errors.New("rules: starting stack in big blinds must be positive")
	case r.PrivateTablesPerAddress <= 0:
		return errors.New("rules: private tables per address must be positive")
	case r.RecapMinHands <= 0:
		return errors.New("rules: recap min hands must be positive")
	case r.TimeoutsToSitOut <= 0:
		return errors.New("rules: timeouts to sit out must be positive")
	case r.MinSeats < 2:
		return errors.New("rules: min seats must be at least 2")
	case r.MaxSeats > 9:
		return errors.New("rules: max seats must be at most 9")
	case r.MinSeats > r.MaxSeats:
		return errors.New("rules: min seats must not exceed max seats")
	case r.WalletBuyInMinBB <= 0 || r.WalletBuyInMaxBB < r.WalletBuyInMinBB:
		return errors.New("rules: wallet buy-in must have 0 < min <= max")
	case len(r.BlindOptions) == 0:
		return errors.New("rules: at least one blind option is needed")
	}
	for _, b := range r.BlindOptions {
		if b.Small <= 0 || b.Small > b.Big {
			return fmt.Errorf("rules: invalid blinds %d/%d", b.Small, b.Big)
		}
	}
	if err := r.validateMatch(); err != nil {
		return err
	}
	if err := r.validatePublic(); err != nil {
		return err
	}
	return r.validateBots()
}

func (r Rules) validateMatch() error {
	for _, scale := range r.MatchLevels {
		if len(scale) == 0 {
			return errors.New("rules: a scale of blinds is empty")
		}
		var last BlindLevel
		for _, b := range scale {
			if b.Small <= 0 || b.Small > b.Big || b.Small < last.Small || b.Big <= last.Big {
				return fmt.Errorf("rules: invalid blinds %d/%d in a scale", b.Small, b.Big)
			}
			last = b
		}
	}
	return nil
}

func (r Rules) validatePublic() error {
	switch {
	case r.PublicTablesPerGuest <= 0:
		return errors.New("rules: public tables per guest must be positive")
	case r.PublicTablesPerAddress <= 0:
		return errors.New("rules: public tables per address must be positive")
	}
	for _, t := range r.BlockedTerms {
		if len(filterWords(t, true)) == 0 {
			return fmt.Errorf("rules: blocked term %q has no letters", t)
		}
	}
	return nil
}

func (r Rules) validateBots() error {
	switch {
	case r.BotThinkMin <= 0:
		return errors.New("rules: bot think min must be positive")
	case r.BotThinkMin > r.BotThinkMax:
		return errors.New("rules: bot think min must not exceed max")
	case r.BotThinkMax >= r.TurnTime:
		return errors.New("rules: bot think max must be below the turn time")
	case r.BotStackBB <= 0:
		return errors.New("rules: bot stack in big blinds must be positive")
	case len(r.BotNames) < r.MaxSeats:
		// Every seat may hold a bot or a person using a bot name.
		return fmt.Errorf("rules: need at least %d bot names, got %d", r.MaxSeats, len(r.BotNames))
	}
	keys := make(map[string]bool, len(r.BotNames))
	for _, n := range r.BotNames {
		_, key, err := NormalizeNickname(n)
		if err != nil {
			return fmt.Errorf("rules: invalid bot name %q", n)
		}
		if keys[key] {
			return fmt.Errorf("rules: bot name %q repeats another", n)
		}
		keys[key] = true
	}
	return nil
}

// BotStack is the stack of a bot buy-in at a table with bigBlind.
func (r Rules) BotStack(bigBlind int64) int64 {
	return r.BotStackBB * bigBlind
}

// StartingStack is the stack of a new buy-in at a table with bigBlind.
func (r Rules) StartingStack(bigBlind int64) int64 {
	return r.StartingStackBB * bigBlind
}
