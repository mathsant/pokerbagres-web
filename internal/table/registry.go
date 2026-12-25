package table

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// Errors of Registry.Create.
var (
	ErrInvalidName   = errors.New("table: invalid name")
	ErrInvalidBlinds = errors.New("table: invalid blinds")
	ErrInvalidSeats  = errors.New("table: invalid seat count")
	ErrInvalidBots   = errors.New("table: invalid bot count")
	// ErrRevealNotAllowed refuses opening the hands at a public or wallet table.
	ErrRevealNotAllowed = errors.New("table: hands are revealed only at private tables")
)

const (
	maxNameRunes   = 24
	createAttempts = 5
)

// CreateConfig is what the host chooses when creating a table.
type CreateConfig struct {
	Name       string
	SmallBlind int64
	BigBlind   int64
	Seats      int
	Bots       int       // 0..Seats-1, seated in the first seats
	BotLevel   bot.Level // required when Bots > 0
	Public     bool      // open to anyone, on the list of public tables
	Wallet     bool      // played with wallet chips, by accounts only
	// RevealHands opens the cards of everyone when a hand ends; only at a
	// private table with table chips.
	RevealHands bool
	NoRebuy     bool   // who runs out of chips is out, and the last one wins
	Address     string // of who creates a public table; "" is not limited
}

// Summary is what an invite shows (contracts/http-api.md). For a closed table
// it carries the final scoreboard.
type Summary struct {
	Code          string
	Name          string
	SmallBlind    int64
	BigBlind      int64
	SeatCount     int
	Occupied      int
	StartingStack int64
	Public        bool
	Wallet        bool
	RevealHands   bool        // the cards of everyone open when a hand ends
	NoRebuy       bool        // who runs out of chips is out
	MatchStarted  bool        // at such a table: no one enters any more
	CanStart      bool        // you may start its match now
	Tournament    bool        // no one sits here: people enter by the queue
	League        bool        // Tournament of a league
	BuyIn         BuyInLimits // of you, at a wallet table
	HostNickname  *string     // nil when the host is not seated, and at public tables
	CanSit        bool        // a seat is free, or a bot can give one up
	ReplacesBot   bool        // CanSit with no free seat: sits in a bot's place
	Players       []SummaryPlayer
	You           SummaryYou
	Closed        bool
	Scoreboard    []ScoreRow // only when Closed
	Recap         *Recap     // only when Closed, and nil when there is none
}

// SummaryPlayer is one seated player of a summary.
type SummaryPlayer struct {
	Seat     int
	Nickname string
	IsBot    bool
}

// SummaryYou tells the client whether to show the join page or the table.
type SummaryYou struct {
	IsHost  bool
	Seated  bool
	Waiting bool
	Removed bool
	// LostSeat: lost the seat for being absent, and has not sat again.
	LostSeat bool
	// Position in the match of a table without rebuy; 0 = not out of it.
	Position int
}

// Registry owns the open tables of this process. Its mutex guards only the
// map; the state of each table belongs to that table's goroutine (R1).
type Registry struct {
	store   Store
	rules   Rules
	shuffle Shuffler
	log     *slog.Logger
	newCode func() string
	index   *publicIndex
	onEnded func([]wallet.AccountID)

	mu     sync.Mutex
	tables map[string]*Table
}

// NewRegistry returns an empty registry; call Load to start the stored tables.
func NewRegistry(store Store, rules Rules, shuffle Shuffler, log *slog.Logger) *Registry {
	return &Registry{
		store: store, rules: rules, shuffle: shuffle, log: log, newCode: NewCode,
		tables: map[string]*Table{}, index: newPublicIndex(),
	}
}

// Load starts a goroutine for every open table in the store (server start).
// The hand that was running when the process stopped is gone: stacks are those
// of its start (R3).
func (r *Registry) Load(ctx context.Context) error {
	snaps, err := r.store.LoadOpenTables(ctx)
	if err != nil {
		return fmt.Errorf("load tables: %w", err)
	}
	for _, s := range snaps {
		why := ""
		switch {
		case s.Table.Public && !r.rules.PublicTables:
			why = "public tables are off"
		case s.Table.Wallet && !r.rules.Accounts:
			why = "accounts are off"
		case s.Table.Closing:
			why = "closing was asked before the restart"
		case s.Tournament != nil && s.Tournament.Status == tournament.Finished:
			why = "the tournament ended before the restart"
		}
		if why != "" {
			if err := r.closeStored(ctx, s, why); err != nil {
				return err
			}
			continue
		}
		if s.Table.Public {
			r.index.add(s.Table.Creator, s.Table.CreatorAddress)
		}
		if s.Table.Public || s.Table.Wallet {
			for _, p := range s.Players {
				if p.BotLevel == "" && (p.Seat >= 0 || p.Status == StatusWaiting) {
					// Never refused: sit already kept each person at one table.
					_ = r.index.claimSeat(p.Guest, s.Table.Code, s.Table.Name, s.Table.Public)
				}
			}
		}
		r.run(s)
	}
	r.log.Info("tables loaded", "count", len(snaps))
	return nil
}

// closeStored closes a table that is not running, before the server listens:
// its kind was turned off, or its host had asked for it. Unlike closeTable it
// reports a failed write, because going on would leave the table open in the
// store.
func (r *Registry) closeStored(ctx context.Context, s Snapshot, why string) error {
	t := newTable(s, r.rules, r.shuffle, r.store, r.log)
	t.settleClose()
	if err := r.store.SaveBetweenHands(ctx, t.snapshot()); err != nil {
		return fmt.Errorf("close stored table: %w", err)
	}
	t.log.Info("table closed at start", "why", why)
	return nil
}

// PublicTables lists the public tables with someone connected, in the order
// to show them, or returns ErrPublicDisabled.
func (r *Registry) PublicTables() ([]Listing, error) {
	if !r.rules.PublicTables {
		return nil, ErrPublicDisabled
	}
	return r.index.list(), nil
}

// Create stores a new table whose host is the given guest. The host does not sit.
func (r *Registry) Create(ctx context.Context, host account.GuestID, cfg CreateConfig) (string, error) {
	name := strings.TrimSpace(cfg.Name)
	if n := utf8.RuneCountInString(name); n == 0 || n > maxNameRunes {
		return "", ErrInvalidName
	}
	if !slices.Contains(r.rules.BlindOptions, BlindLevel{Small: cfg.SmallBlind, Big: cfg.BigBlind}) {
		return "", ErrInvalidBlinds
	}
	if cfg.Seats < r.rules.MinSeats || cfg.Seats > r.rules.MaxSeats {
		return "", ErrInvalidSeats
	}
	if cfg.Bots < 0 || cfg.Bots >= cfg.Seats {
		return "", ErrInvalidBots
	}
	if cfg.Bots > 0 {
		if _, err := bot.ParseLevel(string(cfg.BotLevel)); err != nil {
			return "", err
		}
	}
	if cfg.RevealHands && (cfg.Public || cfg.Wallet) {
		return "", ErrRevealNotAllowed
	}
	if cfg.Wallet {
		if !r.rules.Accounts {
			return "", ErrAccountsDisabled
		}
		if _, ok := accountOf(host); !ok {
			return "", ErrAccountRequired
		}
		if cfg.Bots > 0 {
			return "", ErrBotsNotAllowed
		}
	}
	address := ""
	if cfg.Public {
		if !r.rules.PublicTables {
			return "", ErrPublicDisabled
		}
		if NewBlockedTerms(r.rules.BlockedTerms).Match(name) {
			return "", ErrBlockedName
		}
		address = cfg.Address
		if err := r.index.reserve(host, address, r.rules); err != nil {
			return "", err
		}
	}
	code, err := r.create(ctx, host, name, address, cfg)
	if code == "" && cfg.Public {
		r.index.release(host, address) // nothing was created
	}
	return code, err
}

// create stores and starts a table whose configuration was checked. The code
// is empty only when no table was created.
func (r *Registry) create(ctx context.Context, host account.GuestID, name, address string, cfg CreateConfig) (string, error) {
	for range createAttempts {
		nt := NewTable{
			Code: r.newCode(), Name: name, SmallBlind: cfg.SmallBlind, BigBlind: cfg.BigBlind,
			SeatCount: cfg.Seats, Host: host,
			Creator: host, Public: cfg.Public, Wallet: cfg.Wallet, CreatorAddress: address,
			RevealHands: cfg.RevealHands, NoRebuy: cfg.NoRebuy,
		}
		id, err := r.store.CreateTable(ctx, nt)
		if errors.Is(err, ErrCodeTaken) {
			continue
		}
		if err != nil {
			return "", err
		}
		t := r.run(Snapshot{Table: TableRecord{
			ID: id, Code: nt.Code, Name: nt.Name, SmallBlind: nt.SmallBlind, BigBlind: nt.BigBlind,
			SeatCount: nt.SeatCount, Host: host, Status: TableOpen, DealerSeat: -1,
			Creator: host, Public: nt.Public, Wallet: nt.Wallet, CreatorAddress: nt.CreatorAddress,
			RevealHands: nt.RevealHands, NoRebuy: nt.NoRebuy, CreatedAt: time.Now().UTC(),
		}, Night: nt.night()})
		if cfg.Bots > 0 {
			// The bots sit through the table goroutine, before the code is
			// returned: the first summary already shows them.
			err := t.exec(ctx, func() error {
				for seat := range cfg.Bots {
					t.seatBot(seat, cfg.BotLevel)
				}
				t.save()
				t.changed()
				return nil
			})
			if err != nil {
				return nt.Code, err
			}
		}
		return nt.Code, nil
	}
	return "", errors.New("table: could not draw a free invite code")
}

// run starts the goroutine of a table and adds it to the map. Tables live
// until they close or Shutdown, not as long as a request.
func (r *Registry) run(s Snapshot) *Table {
	t := newTable(s, r.rules, r.shuffle, r.store, r.log)
	t.onClosed = r.forget
	t.index, t.onEnded = r.index, r.onEnded
	r.mu.Lock()
	r.tables[t.code] = t
	r.mu.Unlock()
	t.start(context.Background())
	return t
}

// forget drops a closed table from the map. It runs on the table goroutine.
func (r *Registry) forget(code string) {
	r.mu.Lock()
	delete(r.tables, code)
	r.mu.Unlock()
}

// Get returns the open table with code, or ErrNotFound / ErrClosed.
func (r *Registry) Get(ctx context.Context, code string) (*Table, error) {
	r.mu.Lock()
	t, ok := r.tables[code]
	r.mu.Unlock()
	if ok {
		return t, nil
	}
	s, err := r.store.LoadTable(ctx, code)
	if err != nil {
		return nil, err
	}
	if s.Table.Status == TableClosed {
		return nil, ErrClosed
	}
	return nil, ErrNotFound
}

// Summary describes the table for a guest. It works for closed tables too.
func (r *Registry) Summary(ctx context.Context, code string, you account.GuestID) (Summary, error) {
	return r.SummaryFor(ctx, code, Visitor{Guest: you})
}

// SummaryFor is Summary for someone who may have an account.
func (r *Registry) SummaryFor(ctx context.Context, code string, v Visitor) (Summary, error) {
	r.mu.Lock()
	t, ok := r.tables[code]
	r.mu.Unlock()
	if ok {
		var s Summary
		err := t.exec(ctx, func() error {
			s = t.summary(t.WhoIs(v))
			return nil
		})
		if !errors.Is(err, ErrClosed) {
			return s, err
		}
	}
	snap, err := r.store.LoadTable(ctx, code)
	if err != nil {
		return Summary{}, err
	}
	return storedSummary(snap, v, r.rules), nil
}

// Shutdown stops every table goroutine without touching what is stored.
func (r *Registry) Shutdown(_ context.Context) {
	r.mu.Lock()
	tables := make([]*Table, 0, len(r.tables))
	for _, t := range r.tables {
		tables = append(tables, t)
	}
	r.tables = map[string]*Table{}
	r.mu.Unlock()
	for _, t := range tables {
		t.stop()
	}
}

// summary runs on the table goroutine.
func (t *Table) summary(you account.GuestID) Summary {
	stakes := t.stakes()
	s := Summary{
		Code: t.code, Name: t.name, SmallBlind: stakes.Small, BigBlind: stakes.Big,
		SeatCount: t.seatCount, StartingStack: t.rules.StartingStack(stakes.Big),
		Public: t.public, Wallet: t.wallet, Tournament: t.tour != nil, League: t.tour != nil && t.tour.league(),
		RevealHands: t.revealHands, NoRebuy: t.noRebuy, MatchStarted: t.match != nil, CanStart: t.canStartMatch(you),
		You: SummaryYou{IsHost: you == t.host},
	}
	for seat, p := range t.seats {
		if p == nil {
			continue
		}
		s.Occupied++
		s.Players = append(s.Players, SummaryPlayer{Seat: seat, Nickname: p.Nickname, IsBot: p.isBot()})
		if p.Guest == t.host && !t.public {
			nick := p.Nickname
			s.HostNickname = &nick
		}
	}
	if p := t.player(you); p != nil {
		s.You.Seated = p.Seat >= 0
		s.You.Waiting = p.Status == StatusWaiting
		s.You.Removed = p.Status == StatusRemoved
		s.You.LostSeat = p.lostSeat && p.Status == StatusLeft
		s.You.Position = t.match.position(you)
	}
	if t.wallet {
		s.BuyIn = t.buyInLimits(t.player(you))
	}
	s.CanSit = t.canSit() && !t.closing && t.tour == nil
	s.ReplacesBot = s.CanSit && s.Occupied == t.seatCount
	if t.status == TableClosed {
		s.Closed = true
		s.Scoreboard, s.Recap = t.scoreboard(), t.recap()
	}
	return s
}

// storedSummary describes a table from the store (a closed one).
func storedSummary(snap Snapshot, v Visitor, rules Rules) Summary {
	t := newTable(snap, rules, nil, nil, slog.New(slog.DiscardHandler))
	return t.summary(t.WhoIs(v))
}
