package table

import (
	"context"
	"log/slog"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// TableStatus is open until the table closes, for good.
type TableStatus string

const (
	TableOpen   TableStatus = "open"
	TableClosed TableStatus = "closed"
)

// Phase is what the table is doing now.
type Phase string

const (
	PhaseWaiting       Phase = "waiting"        // fewer than 2 players can play
	PhasePlaying       Phase = "playing"        // a hand is running
	PhaseShowdownPause Phase = "showdown_pause" // the result is on screen
	PhaseClosed        Phase = "closed"
)

// PlayerStatus is the state of one person at the table (data-model.md).
type PlayerStatus string

const (
	StatusActive     PlayerStatus = "active"
	StatusSittingOut PlayerStatus = "sitting_out"
	StatusBusted     PlayerStatus = "busted"
	StatusLeft       PlayerStatus = "left"
	StatusRemoved    PlayerStatus = "removed"
)

// Player is one person who sat at the table, and one scoreboard row.
type Player struct {
	Guest          account.GuestID
	Nickname       string
	NicknameKey    string
	Seat           int   // -1 when left or removed
	Stack          int64 // while a hand runs: the stack at its start
	Status         PlayerStatus
	TimeoutsInARow int

	connections     int  // open WebSocket connections
	leaveAfterHand  bool // leave asked during a hand
	removeAfterHand bool // removal asked during a hand
}

// Table is one live table. Its state belongs to the goroutine started by
// start: every method sends a function to that goroutine through cmds and
// waits for the answer, so nothing outside reads or changes the state.
type Table struct {
	id         int64
	code       string
	name       string
	smallBlind int64
	bigBlind   int64
	seatCount  int
	host       account.GuestID
	status     TableStatus

	dealerSeat int
	players    []*Player // join order; includes who left (scoreboard rows)
	seats      []*Player // len seatCount; nil = empty

	hand      *poker.Hand
	dealt     []bool // seats dealt into the current hand
	handSeq   int64
	stateSeq  int64
	entrySeq  int64
	ledger    []LedgerEntry
	pending   []LedgerEntry
	phase     Phase
	clock     *ActionClock
	handStats handStats

	conns      map[*conn]struct{}
	idleTimer  *time.Timer
	idleSeq    int64
	pauseTimer *time.Timer

	rules    Rules
	shuffle  Shuffler
	store    Store
	log      *slog.Logger
	onClosed func(code string)

	cmds   chan func()
	done   chan struct{}
	cancel context.CancelFunc
}

// conn is one WebSocket connection of a player.
type conn struct {
	guest account.GuestID
	out   chan Outbound
}

// outboundBuffer is the size of each connection's queue (R8).
const outboundBuffer = 16

// saveTimeout bounds each between-hands write (R3).
const saveTimeout = 5 * time.Second

// newTable rebuilds a table from its stored snapshot. It does not start the
// goroutine.
func newTable(s Snapshot, rules Rules, shuffle Shuffler, store Store, log *slog.Logger) *Table {
	t := &Table{
		id:         s.Table.ID,
		code:       s.Table.Code,
		name:       s.Table.Name,
		smallBlind: s.Table.SmallBlind,
		bigBlind:   s.Table.BigBlind,
		seatCount:  s.Table.SeatCount,
		host:       s.Table.Host,
		status:     s.Table.Status,
		dealerSeat: s.Table.DealerSeat,
		handSeq:    s.Table.HandSeq,
		seats:      make([]*Player, s.Table.SeatCount),
		ledger:     append([]LedgerEntry(nil), s.Ledger...),
		phase:      PhaseWaiting,
		conns:      map[*conn]struct{}{},
		rules:      rules,
		shuffle:    shuffle,
		store:      store,
		log:        log.With("table_code", s.Table.Code),
		cmds:       make(chan func()),
		done:       make(chan struct{}),
	}
	for _, r := range s.Players {
		p := &Player{
			Guest: r.Guest, Nickname: r.Nickname, NicknameKey: r.NicknameKey,
			Seat: r.Seat, Stack: r.Stack, Status: r.Status, TimeoutsInARow: r.TimeoutsInARow,
		}
		t.players = append(t.players, p)
		if p.Seat >= 0 && p.Seat < len(t.seats) {
			t.seats[p.Seat] = p
		}
	}
	for _, e := range t.ledger {
		t.entrySeq = max(t.entrySeq, e.Seq)
	}
	if t.status == TableClosed {
		t.phase = PhaseClosed
	}
	return t
}

// start runs the table goroutine until ctx is cancelled or the table closes.
func (t *Table) start(ctx context.Context) {
	ctx, t.cancel = context.WithCancel(ctx)
	go t.run(ctx)
}

func (t *Table) run(ctx context.Context) {
	defer close(t.done)
	defer t.stopTimers()
	// Before any command: a loaded table deals at once, so the first one to
	// connect after a restart already sees the new hand.
	t.resetIdleTimer()
	t.maybeStartHand()
	for {
		select {
		case <-ctx.Done():
			return
		case f := <-t.cmds:
			f()
			if t.status == TableClosed {
				return
			}
		}
	}
}

// stop ends the goroutine without saving anything and waits for it.
func (t *Table) stop() {
	t.cancel()
	<-t.done
}

// exec runs fn on the table goroutine and returns its error. It returns
// ErrClosed when the goroutine is gone.
func (t *Table) exec(ctx context.Context, fn func() error) error {
	res := make(chan error, 1)
	select {
	case t.cmds <- func() { res <- fn() }:
	case <-t.done:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}
	return <-res // fn already ran: the loop runs what it receives at once
}

// post queues fn for the goroutine without waiting. Timers use it; when the
// table is gone, fn is dropped.
func (t *Table) post(fn func()) {
	go func() {
		select {
		case t.cmds <- fn:
		case <-t.done:
		}
	}()
}

// afterFunc is time.AfterFunc whose callback runs on the table goroutine.
func (t *Table) afterFunc(d time.Duration, fn func()) *time.Timer {
	return time.AfterFunc(d, func() {
		select {
		case t.cmds <- fn:
		case <-t.done:
		}
	})
}

func (t *Table) stopTimers() {
	for _, tm := range []*time.Timer{t.idleTimer, t.pauseTimer} {
		if tm != nil {
			tm.Stop()
		}
	}
	if t.clock != nil {
		t.clock.stop()
	}
}

func (t *Table) player(g account.GuestID) *Player {
	for _, p := range t.players {
		if p.Guest == g {
			return p
		}
	}
	return nil
}

// changed marks a visible change: new stateSeq and a view to every connection.
func (t *Table) changed() {
	t.stateSeq++
	t.broadcast()
}

func (t *Table) broadcast() {
	for c := range t.conns {
		t.send(c, t.buildView(c.guest))
	}
}

// send never blocks the table: a full queue drops the connection, and the
// client reconnects and gets the whole state (R8).
func (t *Table) send(c *conn, m Outbound) {
	select {
	case c.out <- m:
	default:
		t.dropConn(c)
	}
}

func (t *Table) dropConn(c *conn) {
	if _, ok := t.conns[c]; !ok {
		return
	}
	delete(t.conns, c)
	close(c.out)
	if p := t.player(c.guest); p != nil {
		p.connections--
	}
	t.resetIdleTimer()
}

// snapshot is the state to store: stacks at the start of the running hand,
// so a crash annuls it (R3).
func (t *Table) snapshot() Snapshot {
	s := Snapshot{
		Table: TableRecord{
			ID: t.id, Code: t.code, Name: t.name, SmallBlind: t.smallBlind, BigBlind: t.bigBlind,
			SeatCount: t.seatCount, Host: t.host, Status: t.status, DealerSeat: t.dealerSeat, HandSeq: t.handSeq,
		},
		Ledger: append([]LedgerEntry(nil), t.pending...),
	}
	if t.status == TableClosed {
		now := time.Now().UTC()
		s.Table.ClosedAt = &now
	}
	for _, p := range t.players {
		s.Players = append(s.Players, PlayerRecord{
			Guest: p.Guest, Nickname: p.Nickname, NicknameKey: p.NicknameKey, Seat: p.Seat,
			Stack: p.Stack, Status: p.Status, TimeoutsInARow: p.TimeoutsInARow,
		})
	}
	return s
}

// save writes the snapshot. On failure the state stays in memory and the
// pending entries are written by the next save (R3): the table never stops
// because of the database.
func (t *Table) save() {
	ctx, cancel := context.WithTimeout(context.Background(), saveTimeout)
	defer cancel()
	if err := t.store.SaveBetweenHands(ctx, t.snapshot()); err != nil {
		t.log.Error("save table", "hand_seq", t.handSeq, "error", err)
		return
	}
	t.pending = nil
}

func (t *Table) addEntry(g account.GuestID, kind EntryKind, amount int64) {
	t.entrySeq++
	e := LedgerEntry{Seq: t.entrySeq, Guest: g, Kind: kind, Amount: amount, CreatedAt: time.Now().UTC()}
	t.ledger = append(t.ledger, e)
	t.pending = append(t.pending, e)
}

func (t *Table) scoreboard() []ScoreRow {
	return buildScoreboard(t.players, t.ledger)
}
