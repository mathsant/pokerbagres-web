package table

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

// Errors of Registry.Create.
var (
	ErrInvalidName   = errors.New("table: invalid name")
	ErrInvalidBlinds = errors.New("table: invalid blinds")
	ErrInvalidSeats  = errors.New("table: invalid seat count")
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
	HostNickname  *string // nil when the host is not seated
	Players       []SummaryPlayer
	You           SummaryYou
	Closed        bool
	Scoreboard    []ScoreRow // only when Closed
}

// SummaryPlayer is one seated player of a summary.
type SummaryPlayer struct {
	Seat     int
	Nickname string
}

// SummaryYou tells the client whether to show the join page or the table.
type SummaryYou struct {
	IsHost  bool
	Seated  bool
	Removed bool
}

// Registry owns the open tables of this process. Its mutex guards only the
// map; the state of each table belongs to that table's goroutine (R1).
type Registry struct {
	store   Store
	rules   Rules
	shuffle Shuffler
	log     *slog.Logger
	newCode func() string

	mu     sync.Mutex
	tables map[string]*Table
}

// NewRegistry returns an empty registry; call Load to start the stored tables.
func NewRegistry(store Store, rules Rules, shuffle Shuffler, log *slog.Logger) *Registry {
	return &Registry{
		store: store, rules: rules, shuffle: shuffle, log: log, newCode: NewCode,
		tables: map[string]*Table{},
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
		r.run(s)
	}
	r.log.Info("tables loaded", "count", len(snaps))
	return nil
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
	for range createAttempts {
		nt := NewTable{
			Code: r.newCode(), Name: name, SmallBlind: cfg.SmallBlind, BigBlind: cfg.BigBlind,
			SeatCount: cfg.Seats, Host: host,
		}
		id, err := r.store.CreateTable(ctx, nt)
		if errors.Is(err, ErrCodeTaken) {
			continue
		}
		if err != nil {
			return "", err
		}
		r.run(Snapshot{Table: TableRecord{
			ID: id, Code: nt.Code, Name: nt.Name, SmallBlind: nt.SmallBlind, BigBlind: nt.BigBlind,
			SeatCount: nt.SeatCount, Host: host, Status: TableOpen, DealerSeat: -1,
		}})
		return nt.Code, nil
	}
	return "", errors.New("table: could not draw a free invite code")
}

// run starts the goroutine of a table and adds it to the map. Tables live
// until they close or Shutdown, not as long as a request.
func (r *Registry) run(s Snapshot) {
	t := newTable(s, r.rules, r.shuffle, r.store, r.log)
	t.onClosed = r.forget
	r.mu.Lock()
	r.tables[t.code] = t
	r.mu.Unlock()
	t.start(context.Background())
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

// Summary describes the table for you. It works for closed tables too.
func (r *Registry) Summary(ctx context.Context, code string, you account.GuestID) (Summary, error) {
	r.mu.Lock()
	t, ok := r.tables[code]
	r.mu.Unlock()
	if ok {
		var s Summary
		err := t.exec(ctx, func() error {
			s = t.summary(you)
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
	return storedSummary(snap, you, r.rules), nil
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
	s := Summary{
		Code: t.code, Name: t.name, SmallBlind: t.smallBlind, BigBlind: t.bigBlind,
		SeatCount: t.seatCount, StartingStack: t.rules.StartingStack(t.bigBlind),
		You: SummaryYou{IsHost: you == t.host},
	}
	for seat, p := range t.seats {
		if p == nil {
			continue
		}
		s.Occupied++
		s.Players = append(s.Players, SummaryPlayer{Seat: seat, Nickname: p.Nickname})
		if p.Guest == t.host {
			nick := p.Nickname
			s.HostNickname = &nick
		}
	}
	if p := t.player(you); p != nil {
		s.You.Seated = p.Seat >= 0
		s.You.Removed = p.Status == StatusRemoved
	}
	return s
}

// storedSummary describes a table from the store (a closed one).
func storedSummary(snap Snapshot, you account.GuestID, rules Rules) Summary {
	t := newTable(snap, rules, nil, nil, slog.New(slog.DiscardHandler))
	s := t.summary(you)
	if t.status == TableClosed {
		s.Closed = true
		s.Scoreboard = t.scoreboard()
	}
	return s
}
