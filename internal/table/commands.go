package table

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// Errors of the table API (contracts/table-api.md). None of them carries a
// card. Engine errors (poker.Err*) are passed through unchanged.
var (
	ErrNotFound        = errors.New("table: not found")
	ErrClosed          = errors.New("table: closed")
	ErrTableFull       = errors.New("table: full")
	ErrNicknameTaken   = errors.New("table: nickname taken")
	ErrInvalidNickname = errors.New("table: invalid nickname")
	ErrRemoved         = errors.New("table: removed by the host")
	ErrNotSeated       = errors.New("table: not seated")
	ErrStale           = errors.New("table: stale action")
	ErrNotHost         = errors.New("table: only the host may do this")
	ErrNotAllowedNow   = errors.New("table: not allowed now")
	ErrInvalidSeat     = errors.New("table: invalid seat")
)

// Command is a request from a seated player. ActionSeq must equal the
// stateSeq of the last view the player saw (R7).
type Command interface{ actionSeq() int64 }

// PlayerAction applies a poker action for the player to act.
type PlayerAction struct {
	ActionSeq int64
	Action    poker.Action
}

// SitBack brings a sitting-out player into the next hand.
type SitBack struct{ ActionSeq int64 }

// Rebuy gives a busted player a new starting stack.
// Amount is what a wallet table takes from the wallet; others ignore it.
type Rebuy struct {
	ActionSeq int64
	Amount    int64
}

// Leave frees the seat; during a hand the player folds on their turn.
type Leave struct{ ActionSeq int64 }

// RemovePlayer is the host taking the player at Seat off the table for good.
type RemovePlayer struct {
	ActionSeq int64
	Seat      int
}

// CloseTable is the host closing the table.
type CloseTable struct{ ActionSeq int64 }

func (c PlayerAction) actionSeq() int64 { return c.ActionSeq }
func (c SitBack) actionSeq() int64      { return c.ActionSeq }
func (c Rebuy) actionSeq() int64        { return c.ActionSeq }
func (c Leave) actionSeq() int64        { return c.ActionSeq }
func (c RemovePlayer) actionSeq() int64 { return c.ActionSeq }
func (c CloseTable) actionSeq() int64   { return c.ActionSeq }

// Outbound is a message the table sends to one connection: TableView, Reaction,
// Closed, Removed or SeatLost.
type Outbound interface{ isOutbound() }

// Closed is sent to everyone when the table closes; the connection ends after it.
type Closed struct {
	Scoreboard []ScoreRow
	Recap      *Recap // nil when there is none
}

// Removed is sent to a removed player; the connection ends after it.
type Removed struct{}

func (TableView) isOutbound() {}
func (Closed) isOutbound()    {}
func (Removed) isOutbound()   {}

// Sit seats g in the first free seat with a starting stack. A guest already
// seated gets their seat back, with no new stack.
func (t *Table) Sit(ctx context.Context, g account.GuestID, nickname string) (seat int, err error) {
	err = t.exec(ctx, func() error {
		seat, err = t.sit(g, nickname)
		return err
	})
	return seat, err
}

func (t *Table) sit(g account.GuestID, nickname string) (int, error) {
	if t.status == TableClosed {
		return 0, ErrClosed
	}
	if t.tour != nil {
		return 0, ErrTournamentTable
	}
	if t.wallet {
		return 0, ErrAccountRequired
	}
	p := t.player(g)
	if p != nil && p.Status == StatusRemoved {
		return 0, ErrRemoved
	}
	if p != nil && p.Seat >= 0 {
		return p.Seat, nil
	}
	if p != nil && p.Status == StatusWaiting {
		return -1, nil
	}
	if t.match != nil {
		return 0, ErrMatchStarted
	}
	nick, key, err := NormalizeNickname(nickname)
	if err != nil {
		return 0, err
	}
	if t.public && NewBlockedTerms(t.rules.BlockedTerms).Match(nick) {
		return 0, ErrBlockedNickname
	}
	seat := slices.Index(t.seats, nil)
	if seat < 0 && !t.canWait() {
		return 0, ErrTableFull
	}
	for _, s := range t.players {
		if (s.Seat >= 0 || s.Status == StatusWaiting) && s.NicknameKey == key {
			return 0, ErrNicknameTaken
		}
	}
	if t.public {
		// Last check: from here on nothing refuses the seat.
		if err := t.index.claimSeat(g, t.code, t.name, t.public); err != nil {
			return 0, err
		}
	}
	if p == nil {
		p = &Player{Guest: g}
		t.players = append(t.players, p)
	}
	p.Nickname, p.NicknameKey = nick, key
	if seat >= 0 {
		t.seatPerson(p, seat, t.rules.StartingStack(t.bigBlind))
	} else {
		// Full, with bots: wait for a bot's seat (spec 003, RF-021).
		t.enqueue(p)
		t.seatWaiting()
	}
	t.save()
	t.changed()
	t.maybeStartHand()
	return p.Seat, nil
}

// seatPerson gives p the empty seat with a new stack.
func (t *Table) seatPerson(p *Player, seat int, stack int64) {
	p.Seat, p.Status, p.TimeoutsInARow = seat, StatusActive, 0
	p.Stack = stack
	t.seats[seat] = p
	t.addEntry(p.Guest, BuyIn, p.Stack)
	p.SatSeq = t.entrySeq
	p.lostSeat = false
	if t.public && !t.hostSeated() {
		t.host = p.Guest
	}
}

// Connect registers a connection of g. The first message on the channel is
// g's whole view. The channel is closed when the table drops the connection;
// call the returned func when the client goes away.
func (t *Table) Connect(ctx context.Context, g account.GuestID) (<-chan Outbound, func(), error) {
	var c *conn
	err := t.exec(ctx, func() error {
		p := t.player(g)
		switch {
		case p != nil && p.Status == StatusRemoved:
			return ErrRemoved
		case p == nil || (p.Seat < 0 && p.Status != StatusWaiting && !t.watches(p)):
			return ErrNotSeated
		}
		c = &conn{guest: g, out: make(chan Outbound, outboundBuffer)}
		t.conns[c] = struct{}{}
		p.connections++
		t.resetIdleTimer()
		c.out <- t.buildView(g) // empty queue: cannot block
		if p.connections == 1 {
			t.broadcastExcept(c) // "connected" changed for the others; not a game change
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	disconnect := func() {
		t.post(func() {
			if _, ok := t.conns[c]; !ok {
				return
			}
			t.dropConn(c)
			if p := t.player(g); p != nil && p.connections == 0 {
				t.broadcast()
			}
		})
	}
	return c.out, disconnect, nil
}

func (t *Table) broadcastExcept(skip *conn) {
	for c := range t.conns {
		if c != skip {
			t.send(c, t.buildView(c.guest))
		}
	}
}

// Do runs a command of g. On error nothing changes: no new stateSeq, no view,
// nothing saved.
func (t *Table) Do(ctx context.Context, g account.GuestID, c Command) error {
	return t.exec(ctx, func() error { return t.do(g, c) })
}

func (t *Table) do(g account.GuestID, c Command) error {
	if t.status == TableClosed {
		return ErrClosed
	}
	p := t.player(g)
	if t.tour != nil {
		switch c.(type) {
		case PlayerAction, SitBack, Leave:
		default:
			return ErrNotAllowedNow // no host, no bots and no more chips
		}
	}
	if t.match != nil {
		switch c.(type) {
		case Rebuy, AddBot:
			return ErrNotAllowedNow
		}
	}
	if t.wallet {
		switch c.(type) {
		case AddBot, SetBotLevel, RemoveBot, KeepBot:
			return ErrBotsNotAllowed
		}
	}
	if t.public {
		switch c.(type) {
		case RemovePlayer, CloseTable:
			return ErrNotAllowedInPublic
		}
	}
	// The host keeps their powers after leaving (spec, edge cases).
	hostCommand := false
	switch c.(type) {
	case RemovePlayer, CloseTable, StartMatch, AddBot, SetBotLevel, RemoveBot, KeepBot:
		hostCommand = true
	}
	if hostCommand && g != t.host {
		return ErrNotHost
	}
	// Someone waiting for a bot's seat may only leave the queue.
	_, leave := c.(Leave)
	waitingLeaves := leave && p != nil && p.Status == StatusWaiting
	if !hostCommand && !waitingLeaves && (p == nil || p.Seat < 0) {
		return ErrNotSeated
	}
	if c.actionSeq() != t.stateSeq {
		return ErrStale
	}
	switch c := c.(type) {
	case PlayerAction:
		return t.doAction(p, c)
	case SitBack:
		return t.doSitBack(p)
	case Rebuy:
		if t.wallet {
			return t.doWalletRebuy(p, c.Amount)
		}
		return t.doRebuy(p)
	case Leave:
		if t.tour != nil {
			return t.goAway(p)
		}
		return t.doLeave(p)
	case RemovePlayer:
		return t.doRemove(c.Seat)
	case CloseTable:
		t.requestClose()
		return nil
	case StartMatch:
		return t.doStartMatch()
	case AddBot:
		return t.doAddBot(c)
	case SetBotLevel:
		return t.doSetBotLevel(c)
	case RemoveBot:
		return t.doRemoveBot(c)
	case KeepBot:
		return t.doKeepBot(c)
	}
	return ErrNotAllowedNow
}

func (t *Table) doAction(p *Player, c PlayerAction) error {
	if t.hand == nil {
		return poker.ErrHandFinished
	}
	if err := t.hand.Apply(p.Seat, c.Action); err != nil {
		return err
	}
	t.handStats.actedInTime[p.Guest] = true
	t.log.Info("action", "hand_seq", t.handSeq, "seat", p.Seat, "action_type", string(c.Action.Type))
	t.afterAction()
	return nil
}

func (t *Table) doRebuy(p *Player) error {
	if p.Status != StatusBusted {
		return ErrNotAllowedNow
	}
	p.Stack = t.rules.StartingStack(t.bigBlind)
	p.Status, p.TimeoutsInARow = StatusActive, 0
	t.addEntry(p.Guest, BuyIn, p.Stack)
	t.save()
	t.changed()
	t.maybeStartHand()
	return nil
}

func (t *Table) doSitBack(p *Player) error {
	if p.Status != StatusSittingOut {
		return ErrNotAllowedNow
	}
	p.Status, p.TimeoutsInARow = StatusActive, 0
	t.save()
	t.changed()
	t.maybeStartHand()
	return nil
}

// doLeave frees the seat now, or at the end of the hand if p is in it; in
// that case p folds as soon as it is their turn.
func (t *Table) doLeave(p *Player) error {
	if p.Status == StatusWaiting {
		t.dequeue(p)
		p.Status = StatusLeft
		if t.public {
			t.index.freeSeat(p.Guest, t.code)
		}
		t.save()
		t.changed()
		return nil
	}
	if p.unconfirmed {
		return ErrTryAgain
	}
	if p.leaveAfterHand {
		return ErrNotAllowedNow
	}
	if t.inRunningHand(p) {
		p.leaveAfterHand = true
		if t.clock != nil && t.clock.seat == p.Seat {
			t.autoAct(poker.Action{Type: poker.Fold})
			return nil
		}
		t.changed()
		return nil
	}
	t.eliminate(p, OutLeft)
	t.unseat(p, StatusLeft)
	t.seatWaiting()
	t.save()
	t.changed()
	t.maybeStartHand()
	return nil
}

func (t *Table) doRemove(seat int) error {
	if seat < 0 || seat >= len(t.seats) || t.seats[seat] == nil {
		return ErrInvalidSeat
	}
	p := t.seats[seat]
	if p.Guest == t.host || p.removeAfterHand || p.isBot() { // a bot goes by RemoveBot
		return ErrInvalidSeat
	}
	if p.unconfirmed {
		return ErrTryAgain
	}
	if t.wallet && t.inRunningHand(p) {
		// Folding them could win the host a pot of chips that last: they play
		// the hand out (spec 006, RF-035).
		p.removeAfterHand = true
		t.changed()
		return nil
	}
	if t.inRunningHand(p) {
		p.leaveAfterHand, p.removeAfterHand = true, true
		if t.clock != nil && t.clock.seat == p.Seat {
			t.autoAct(poker.Action{Type: poker.Fold})
			return nil
		}
		t.changed()
		return nil
	}
	t.eliminate(p, OutRemoved)
	t.unseat(p, StatusRemoved)
	t.seatWaiting()
	t.save()
	t.changed()
	t.maybeStartHand()
	return nil
}

// unseat frees p's seat and books the stack as a cash-out. Removed players
// are told and disconnected.
func (t *Table) unseat(p *Player, status PlayerStatus) {
	t.addEntry(p.Guest, CashOut, p.Stack)
	if t.wallet {
		p.leftAt, p.leftStack = time.Now().UTC().Truncate(time.Microsecond), p.Stack
	}
	t.seats[p.Seat] = nil
	p.Seat, p.Stack, p.Status = -1, 0, status
	p.leaveAfterHand, p.removeAfterHand, p.exitAfterHand = false, false, false
	if status == StatusRemoved {
		t.endConns(p, Removed{})
	}
	if (t.public || t.wallet) && !p.isBot() {
		t.leftSeat(p)
	}
}

// endConns sends a last message to every connection of p and drops them.
func (t *Table) endConns(p *Player, m Outbound) {
	for c := range t.conns {
		if c.guest == p.Guest {
			t.send(c, m)
			t.dropConn(c)
		}
	}
}

func (t *Table) inRunningHand(p *Player) bool {
	return t.phase == PhasePlaying && p.Seat >= 0 && t.dealt[p.Seat]
}
