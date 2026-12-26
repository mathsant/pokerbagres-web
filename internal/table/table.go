package table

import (
	"context"
	crand "crypto/rand"
	"encoding/binary"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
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
	// StatusWaiting is a person with no seat yet, who takes a bot's seat
	// between hands (research B8).
	StatusWaiting PlayerStatus = "waiting"
)

// Player is one person or bot who sat at the table, and one scoreboard row.
type Player struct {
	Guest          account.GuestID // for a bot, a synthetic "bot:" id
	Nickname       string
	NicknameKey    string
	Seat           int   // -1 when left, removed or waiting
	Stack          int64 // while a hand runs: the stack at its start
	Status         PlayerStatus
	TimeoutsInARow int
	Bot            *BotInfo // nil for a person
	SatSeq         int64    // seq of the buy-in that seated the player (research B9)
	Played         bool     // dealt into at least one hand (research B10)
	HandsWon       int      // hands with a share of a pot

	connections     int  // open WebSocket connections
	leaveAfterHand  bool // leave asked during a hand
	removeAfterHand bool // removal asked during a hand
	exitAfterHand   bool // bot removed during a hand: plays it out, then leaves

	lastReaction time.Time // last accepted reaction; not stored

	// Public tables only; none of it is stored.
	absentTimer *time.Timer // running while the person is absent
	absentSeq   int64
	lostSeat    bool // lost the seat for being absent, until they sit again

	// Wallet tables only.
	leftAt      time.Time // when the seat was last freed, and the stack taken
	leftStack   int64
	unconfirmed bool // the buy-in has no answer from the store yet; not stored

	anonymized bool // the account was deleted
}

// BotInfo is what makes a player a bot.
type BotInfo struct {
	Level     bot.Level // level of the running hand
	nextLevel bot.Level // set during a hand, applied at its end; "" = no change
}

// level returns the level the bot will have after the running hand.
func (b *BotInfo) level() bot.Level {
	if b.nextLevel != "" {
		return b.nextLevel
	}
	return b.Level
}

func (p *Player) isBot() bool { return p.Bot != nil }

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
	host       account.GuestID // changes only at public tables
	status     TableStatus

	public         bool
	creator        account.GuestID
	creatorAddress string // only for the limit of public tables; never logged
	index          *publicIndex

	wallet      bool        // played with wallet chips; never changes
	revealHands bool        // opens the cards of everyone when a hand ends; never changes
	night       *NightStats // kept for the recap; nil where there is none
	createdAt   time.Time
	firstHandAt time.Time         // zero before the first hand
	uncounted   bool              // hands ended here before they were counted (spec 019)
	closing     bool              // closes when the running hand ends
	unsaved     bool              // the last save has no answer: retrying, no new hand
	buying      *buyIn            // the one buy-in being saved
	freeOnSave  []account.GuestID // seats to give back once the save is confirmed
	retryTimer  *time.Timer
	idSecret    string // see publicID; "" at tables for anyone

	tour *tourney // nil except at the table of a tournament

	noRebuy    bool        // who runs out of chips is out; never changes
	match      *match      // nil until the match of such a table starts
	startsAt   time.Time   // when a full public table starts its match; zero = not counting
	startTimer *time.Timer // running until startsAt

	dealerSeat int
	players    []*Player // join order; includes who left (scoreboard rows)
	waiting    []*Player // people waiting for a bot's seat, in order of arrival
	seats      []*Player // len seatCount; nil = empty

	hand  *poker.Hand
	dealt []bool // seats dealt into the current hand
	// dealtTo is who got the cards of each seat: a seat may change hands
	// during the pause, and the cards belong to the person (research E9).
	dealtTo     []account.GuestID
	startStacks []int64 // by seat, at the start of the hand
	boardSeen   int     // board cards when the last turn started
	handSeq     int64
	stateSeq    int64
	entrySeq    int64
	ledger      []LedgerEntry
	pending     []LedgerEntry
	phase       Phase
	clock       *ActionClock
	handStats   handStats

	conns      map[*conn]struct{}
	idleTimer  *time.Timer
	idleSeq    int64
	pauseTimer *time.Timer

	rules    Rules
	shuffle  Shuffler
	botRand  *rand.Rand // bot think times and decisions; only this goroutine uses it
	decide   func(poker.PlayerView, bot.Level, *rand.Rand) poker.Action
	store    Store
	log      *slog.Logger
	onClosed func(code string)
	// onEnded tells which accounts just ended a tournament, once stored.
	onEnded func([]wallet.AccountID)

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
		id:             s.Table.ID,
		code:           s.Table.Code,
		name:           s.Table.Name,
		smallBlind:     s.Table.SmallBlind,
		bigBlind:       s.Table.BigBlind,
		seatCount:      s.Table.SeatCount,
		host:           s.Table.Host,
		status:         s.Table.Status,
		public:         s.Table.Public,
		creator:        s.Table.Creator,
		creatorAddress: s.Table.CreatorAddress,
		index:          newPublicIndex(), // the registry sets its own
		wallet:         s.Table.Wallet,
		revealHands:    s.Table.RevealHands,
		noRebuy:        s.Table.NoRebuy,
		night:          s.Night.clone(),
		createdAt:      s.Table.CreatedAt,
		firstHandAt:    s.Table.FirstHandAt,
		uncounted:      s.Table.FirstHandAt.IsZero() && s.Table.HandSeq > 0,
		closing:        s.Table.Closing,
		dealerSeat:     s.Table.DealerSeat,
		handSeq:        s.Table.HandSeq,
		seats:          make([]*Player, s.Table.SeatCount),
		ledger:         append([]LedgerEntry(nil), s.Ledger...),
		phase:          PhaseWaiting,
		conns:          map[*conn]struct{}{},
		rules:          rules,
		shuffle:        shuffle,
		botRand:        newBotRand(),
		decide:         bot.Decide,
		store:          store,
		log:            log.With("table_code", s.Table.Code),
		cmds:           make(chan func()),
		done:           make(chan struct{}),
	}
	if s.Tournament != nil {
		t.tour = newTourney(*s.Tournament)
	}
	if s.Match != nil {
		t.match = newMatch(*s.Match)
	}
	if t.forAccounts() {
		t.idSecret = crand.Text()
	}
	for _, r := range s.Players {
		p := &Player{
			Guest: r.Guest, Nickname: r.Nickname, NicknameKey: r.NicknameKey,
			Seat: r.Seat, Stack: r.Stack, Status: r.Status, TimeoutsInARow: r.TimeoutsInARow,
			SatSeq: r.SatSeq, Played: r.Played, exitAfterHand: r.ExitAfterHand,
			leftAt: r.LeftAt, leftStack: r.LeftStack, anonymized: r.Anonymized, HandsWon: r.HandsWon,
		}
		if r.BotLevel != "" {
			p.Bot = &BotInfo{Level: r.BotLevel}
		}
		t.players = append(t.players, p)
		if p.Seat >= 0 && p.Seat < len(t.seats) {
			t.seats[p.Seat] = p
		}
		if p.Status == StatusWaiting {
			t.waiting = append(t.waiting, p)
		}
	}
	for _, e := range t.ledger {
		t.entrySeq = max(t.entrySeq, e.Seq)
	}
	if t.status == TableClosed {
		t.phase = PhaseClosed
	}
	if t.tour != nil {
		t.setLevel(&t.tour.blindsClock)
	}
	if t.match != nil {
		t.setLevel(&t.match.blindsClock)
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
	t.finishLoad()
	t.resetIdleTimer()
	t.holdFirstHand()
	t.maybeStartHand()
	for t.status != TableClosed || t.unsaved {
		select {
		case <-ctx.Done():
			return
		case f := <-t.cmds:
			f()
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
	for _, tm := range []*time.Timer{t.idleTimer, t.pauseTimer, t.retryTimer, t.startTimer} {
		if tm != nil {
			tm.Stop()
		}
	}
	for _, p := range t.players {
		p.stopAbsentTimer()
	}
	if t.tour != nil && t.tour.holdTimer != nil {
		t.tour.holdTimer.Stop()
	}
	if t.match != nil {
		t.match.stopCloseTimer()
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
	t.syncPresence()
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
	stakes := t.stakes()
	s := Snapshot{
		Table: TableRecord{
			ID: t.id, Code: t.code, Name: t.name, SmallBlind: stakes.Small, BigBlind: stakes.Big,
			SeatCount: t.seatCount, Host: t.host, Status: t.status, DealerSeat: t.dealerSeat, HandSeq: t.handSeq,
			Creator: t.creator, Public: t.public, CreatorAddress: t.creatorAddress,
			Wallet: t.wallet, Closing: t.closing, RevealHands: t.revealHands, NoRebuy: t.noRebuy, CreatedAt: t.createdAt,
			FirstHandAt: t.firstHandAt,
		},
		Night:  t.night.clone(),
		Ledger: append([]LedgerEntry(nil), t.pending...),
	}
	if t.status == TableClosed {
		now := time.Now().UTC()
		s.Table.ClosedAt = &now
		s.Table.CreatorAddress = ""
	}
	for _, p := range t.players {
		r := PlayerRecord{
			Guest: p.Guest, Nickname: p.Nickname, NicknameKey: p.NicknameKey, Seat: p.Seat,
			Stack: p.Stack, Status: p.Status, TimeoutsInARow: p.TimeoutsInARow,
			SatSeq: p.SatSeq, Played: p.Played, ExitAfterHand: p.exitAfterHand,
			LeftAt: p.leftAt, LeftStack: p.leftStack, Anonymized: p.anonymized, HandsWon: p.HandsWon,
		}
		if p.Bot != nil {
			// What the bot will be after the running hand: a crash annuls the
			// hand, so the pending change must survive it (research B11).
			r.BotLevel = p.Bot.level()
		}
		s.Players = append(s.Players, r)
	}
	if t.tour != nil {
		s.Tournament = t.tour.record(t.handSeq)
	}
	if t.match != nil {
		s.Match = t.match.record()
	}
	return s
}

// save writes the snapshot. On failure the state stays in memory and the
// pending entries are written by the next save (R3): the table never stops
// because of the database. Wallet tables and tournaments wait for it instead:
// see saveWallet.
func (t *Table) save() {
	if t.forAccounts() {
		_ = t.saveWallet()
		return
	}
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
	if t.match != nil {
		return t.withHandsWon(t.matchScoreboard())
	}
	return t.withHandsWon(buildScoreboard(t.players, t.ledger))
}

// newBotRand returns a generator seeded from crypto/rand (research B4). Tests
// replace Table.botRand with a fixed seed.
func newBotRand() *rand.Rand {
	var b [16]byte
	if _, err := crand.Read(b[:]); err != nil {
		panic("table: crypto/rand failed: " + err.Error())
	}
	return rand.New(rand.NewPCG(binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:])))
}
