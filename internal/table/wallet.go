package table

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// Tables played with wallet chips (spec 006). These chips last, so the table
// waits for the store where an ordinary one goes on: nobody plays with chips
// whose buy-in is not confirmed, and no hand starts over an unsaved result.

var (
	ErrAccountsDisabled = errors.New("table: accounts are off")
	ErrAccountRequired  = errors.New("table: this table is only for accounts")
	ErrBotsNotAllowed   = errors.New("table: no bots at a wallet table")
	ErrInvalidBuyIn     = errors.New("table: invalid buy-in")
	// ErrTryAgain: the store did not answer. Repeating the request is safe.
	ErrTryAgain = errors.New("table: not saved yet, try again")

	errAccountSeated  = errors.New("table: account seated at another wallet table")
	errAccountChanged = errors.New("table: account nickname changed")
)

// ReturnStackError refuses less than the stack someone left with a while ago.
type ReturnStackError struct {
	Min int64
	For time.Duration // how long the rule still holds
}

func (e ReturnStackError) Error() string {
	return fmt.Sprintf("table: must bring back at least %d", e.Min)
}

// retryInterval is the wait between attempts to save a wallet table.
const retryInterval = 2 * time.Second

// BuyInLimits is how much someone may bring now.
type BuyInLimits struct {
	Min, Max int64
	// ReturnFor > 0: Min is the stack they left with, for this long.
	ReturnFor time.Duration
}

// buyInLimits returns the limits for p, nil for someone new.
func (t *Table) buyInLimits(p *Player) BuyInLimits {
	l := BuyInLimits{Min: t.rules.WalletBuyInMinBB * t.bigBlind, Max: t.rules.WalletBuyInMaxBB * t.bigBlind}
	if t.noRebuy {
		stack := t.rules.StartingStack(t.stakes().Big) // everyone starts equal
		return BuyInLimits{Min: stack, Max: stack}
	}
	if p == nil || p.Seat >= 0 || p.leftStack < l.Min {
		return l
	}
	if left := time.Until(p.leftAt.Add(t.rules.WalletReturnWindow)); left > 0 {
		l.Min, l.Max, l.ReturnFor = p.leftStack, max(l.Max, p.leftStack), left
	}
	return l
}

func (l BuyInLimits) check(amount int64) error {
	switch {
	case l.ReturnFor > 0 && amount < l.Min:
		return ReturnStackError{Min: l.Min, For: l.ReturnFor}
	case amount < l.Min || amount > l.Max:
		return ErrInvalidBuyIn
	}
	return nil
}

// buyIn is a buy-in sent to the store with no answer yet. There is at most one
// per table, so a refusal is always about it.
type buyIn struct {
	player *Player
	seq    int64 // of its ledger entry
	undo   func()
}

// SitWithWallet seats an account in the first free seat with amount taken from
// its wallet: both happen or neither. Someone already seated gets their seat
// back and pays nothing.
func (t *Table) SitWithWallet(ctx context.Context, id wallet.AccountID, nickname string, amount int64) (seat int, err error) {
	err = t.exec(ctx, func() error {
		seat, err = t.sitWithWallet(id, nickname, amount)
		return err
	})
	return seat, err
}

func (t *Table) sitWithWallet(id wallet.AccountID, nickname string, amount int64) (int, error) {
	if t.status == TableClosed || t.closing {
		return 0, ErrClosed
	}
	if !t.wallet {
		return 0, ErrNotAllowedNow
	}
	g := AccountPlayer(id)
	p := t.player(g)
	if p != nil && p.Status == StatusRemoved {
		return 0, ErrRemoved
	}
	if t.unsaved {
		// Maybe the store is back: this may be the repeat of a lost answer.
		buying := t.buying != nil && t.buying.player == p
		if err := t.retrySave(); err != nil && buying {
			return 0, err
		}
		if t.unsaved {
			return 0, ErrTryAgain
		}
	}
	if p != nil && p.Seat >= 0 {
		return p.Seat, nil
	}
	if t.match != nil {
		return 0, ErrMatchStarted
	}
	nick, key, err := NormalizeNickname(nickname)
	if err != nil {
		return 0, err
	}
	seat := slices.Index(t.seats, nil)
	if seat < 0 {
		return 0, ErrTableFull
	}
	if err := t.buyInLimits(p).check(amount); err != nil {
		return 0, err
	}
	if err := t.index.claimSeat(g, t.code, t.name, t.public); err != nil {
		return 0, err
	}
	isNew, host := p == nil, t.host
	if isNew {
		p = &Player{Guest: g, Seat: -1}
		t.players = append(t.players, p)
	}
	was := struct {
		nick, key string
		status    PlayerStatus
		satSeq    int64
		lostSeat  bool
	}{p.Nickname, p.NicknameKey, p.Status, p.SatSeq, p.lostSeat}
	p.Nickname, p.NicknameKey = nick, key
	t.seatPerson(p, seat, amount)
	err = t.confirm(p, func() {
		for c := range t.conns {
			if c.guest == g {
				t.dropConn(c) // on reconnecting they learn they are not seated
			}
		}
		t.seats[p.Seat] = nil
		p.Seat, p.Stack = -1, 0
		p.Nickname, p.NicknameKey, p.Status, p.SatSeq, p.lostSeat = was.nick, was.key, was.status, was.satSeq, was.lostSeat
		if t.host == g && host != g {
			t.host = host
			if !t.hostSeated() {
				t.passHost()
			}
		}
		if isNew {
			t.players = slices.DeleteFunc(t.players, func(x *Player) bool { return x == p })
		}
		t.index.freeSeat(g, t.code)
	})
	if err != nil {
		return 0, err
	}
	return p.Seat, nil
}

// doWalletRebuy brings more chips from the wallet to someone who has none left.
func (t *Table) doWalletRebuy(p *Player, amount int64) error {
	if t.unsaved {
		return ErrTryAgain
	}
	if p.Status != StatusBusted || t.closing {
		return ErrNotAllowedNow
	}
	if err := t.buyInLimits(p).check(amount); err != nil {
		return err
	}
	timeouts := p.TimeoutsInARow
	p.Stack, p.Status, p.TimeoutsInARow = amount, StatusActive, 0
	t.addEntry(p.Guest, BuyIn, amount)
	return t.confirm(p, func() {
		p.Stack, p.Status, p.TimeoutsInARow = 0, StatusBusted, timeouts
	})
}

// confirm saves the buy-in just made in memory, the last entry of the ledger.
// A refusal undoes it. With no answer the seat is held, out of play, until a
// retry gets one, and ErrTryAgain is returned.
func (t *Table) confirm(p *Player, undo func()) error {
	p.unconfirmed = true
	t.buying = &buyIn{player: p, seq: t.entrySeq, undo: undo}
	err := t.saveWallet()
	if err != nil && !t.unsaved {
		return err // refused: nothing changed
	}
	t.changed()
	t.maybeStartHand()
	return err
}

// saveWallet writes the snapshot, moving chips between seats and wallets in
// the same transaction. With no answer from the store it returns ErrTryAgain
// and repeats the same write until there is one: the entries have unique keys,
// so it does not matter whether an earlier attempt went through (research W4).
func (t *Table) saveWallet() error {
	ctx, cancel := context.WithTimeout(context.Background(), saveTimeout)
	defer cancel()
	err := t.store.SaveBetweenHands(ctx, t.snapshot())
	if refusal := asRefusal(err); refusal != nil && t.buying != nil {
		t.undoBuyIn()
		if t.unsaved {
			_ = t.saveWallet() // the rest still has to be written
		}
		return refusal
	}
	if err != nil {
		t.log.Error("save table", "hand_seq", t.handSeq, "error", err)
		t.unsaved = true
		if t.retryTimer != nil {
			t.retryTimer.Stop()
		}
		t.retryTimer = t.afterFunc(retryInterval, func() { _ = t.retrySave() })
		return ErrTryAgain
	}
	t.pending, t.unsaved = nil, false
	if t.buying != nil {
		t.buying.player.unconfirmed = false
		t.buying = nil
	}
	for _, g := range t.freeOnSave {
		t.index.freeSeat(g, t.code)
	}
	t.freeOnSave = nil
	t.tournamentSaved()
	return nil
}

// asRefusal returns the error to give for a buy-in that the store refused for
// good, or nil when err is something else.
func asRefusal(err error) error {
	switch {
	case errors.Is(err, wallet.ErrInsufficientFunds):
		return wallet.ErrInsufficientFunds
	case errors.Is(err, wallet.ErrAccountGone), errors.Is(err, errAccountChanged):
		return ErrAccountRequired // whoever asked is no longer who they were
	case errors.Is(err, errAccountSeated):
		return ErrNotAllowedNow // the index refuses it first, with the table
	}
	return nil
}

func (t *Table) undoBuyIn() {
	b := t.buying
	t.buying = nil
	b.player.unconfirmed = false
	b.undo()
	isIt := func(e LedgerEntry) bool { return e.Seq == b.seq }
	t.ledger = slices.DeleteFunc(t.ledger, isIt)
	t.pending = slices.DeleteFunc(t.pending, isIt)
}

// retrySave repeats an unanswered save and, once answered, moves the table on.
func (t *Table) retrySave() error {
	if !t.unsaved {
		return nil
	}
	err := t.saveWallet()
	if t.unsaved {
		return err
	}
	if t.status == TableClosed {
		t.finishClose()
		return err
	}
	if t.closing && t.phase == PhaseWaiting {
		t.requestClose()
		return err
	}
	t.changed()
	t.maybeStartHand()
	return err
}

// requestClose closes the table now or, with a hand running over wallet
// chips, when the result has been shown: closing must not void a pot someone
// is losing (spec 006, RF-035).
func (t *Table) requestClose() {
	if t.wallet && (t.phase == PhasePlaying || t.phase == PhaseShowdownPause || t.buying != nil) {
		if !t.closing {
			t.closing = true
			t.save()
			t.changed()
		}
		return
	}
	t.closeTable()
}
