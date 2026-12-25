package table

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// Commands of the host to manage bots (contracts/ws-protocol.md). Each change
// that touches a bot in the running hand waits for its end (research B7).

// AddBot seats a bot of Level in the empty Seat; it plays from the next hand.
type AddBot struct {
	ActionSeq int64
	Seat      int
	Level     bot.Level
}

// SetBotLevel changes the level of the bot at Seat, from the next hand.
type SetBotLevel struct {
	ActionSeq int64
	Seat      int
	Level     bot.Level
}

// RemoveBot takes the bot at Seat off the table: at once between hands, at
// the end of the hand when it is in one.
type RemoveBot struct {
	ActionSeq int64
	Seat      int
}

// KeepBot undoes a RemoveBot before the hand ends.
type KeepBot struct {
	ActionSeq int64
	Seat      int
}

func (c AddBot) actionSeq() int64      { return c.ActionSeq }
func (c SetBotLevel) actionSeq() int64 { return c.ActionSeq }
func (c RemoveBot) actionSeq() int64   { return c.ActionSeq }
func (c KeepBot) actionSeq() int64     { return c.ActionSeq }

func (t *Table) doAddBot(c AddBot) error {
	if c.Seat < 0 || c.Seat >= len(t.seats) || t.seats[c.Seat] != nil {
		return ErrInvalidSeat
	}
	if _, err := bot.ParseLevel(string(c.Level)); err != nil {
		return err
	}
	t.seatBot(c.Seat, c.Level)
	t.save()
	t.changed()
	t.maybeStartHand()
	return nil
}

// seatBot puts a new bot in seat, with its buy-in.
func (t *Table) seatBot(seat int, level bot.Level) *Player {
	name, key := t.freeBotName()
	stack := t.rules.BotStack(t.bigBlind)
	if t.noRebuy {
		stack = t.rules.StartingStack(t.bigBlind) // everyone starts equal
	}
	p := &Player{
		Guest: t.newBotID(), Nickname: name, NicknameKey: key, Seat: seat,
		Stack: stack, Status: StatusActive, Bot: &BotInfo{Level: level},
	}
	t.players = append(t.players, p)
	t.seats[seat] = p
	t.addEntry(p.Guest, BuyIn, p.Stack)
	p.SatSeq = t.entrySeq
	t.log.Info("bot added", "seat", seat, "bot_level", string(level))
	return p
}

// freeBotName draws a name whose key nobody seated or waiting uses. Rules
// guarantee one is left (research B13).
func (t *Table) freeBotName() (name, key string) {
	used := map[string]bool{}
	for _, p := range t.players {
		if p.Seat >= 0 || p.Status == StatusWaiting {
			used[p.NicknameKey] = true
		}
	}
	type option struct{ name, key string }
	var free []option
	for _, n := range t.rules.BotNames {
		nick, k, err := NormalizeNickname(n)
		if err == nil && !used[k] {
			free = append(free, option{nick, k})
		}
	}
	if len(free) == 0 {
		// Cannot happen with valid rules; a unique fallback keeps the table going.
		n := fmt.Sprintf("Bot %d", len(t.players)+1)
		return n, n
	}
	o := free[t.botRand.IntN(len(free))]
	return o.name, o.key
}

// newBotID returns a synthetic guest id; ':' is not in the cookie alphabet,
// so it never matches a person (research B6).
func (t *Table) newBotID() account.GuestID {
	return account.GuestID(fmt.Sprintf("bot:%016x%016x", t.botRand.Uint64(), t.botRand.Uint64()))
}

// botAt returns the bot at seat, or ErrInvalidSeat.
func (t *Table) botAt(seat int) (*Player, error) {
	if seat < 0 || seat >= len(t.seats) || t.seats[seat] == nil || !t.seats[seat].isBot() {
		return nil, ErrInvalidSeat
	}
	return t.seats[seat], nil
}

func (t *Table) doSetBotLevel(c SetBotLevel) error {
	p, err := t.botAt(c.Seat)
	if err != nil {
		return err
	}
	if _, err := bot.ParseLevel(string(c.Level)); err != nil {
		return err
	}
	if t.inRunningHand(p) {
		p.Bot.nextLevel = c.Level
		if c.Level == p.Bot.Level {
			p.Bot.nextLevel = ""
		}
	} else {
		p.Bot.Level, p.Bot.nextLevel = c.Level, ""
	}
	t.save()
	t.changed()
	return nil
}

func (t *Table) doRemoveBot(c RemoveBot) error {
	p, err := t.botAt(c.Seat)
	if err != nil {
		return err
	}
	if p.exitAfterHand {
		return ErrNotAllowedNow
	}
	if t.inRunningHand(p) {
		p.exitAfterHand = true
	} else {
		t.eliminate(p, OutRemoved)
		t.unseat(p, StatusLeft)
		t.seatWaiting()
	}
	t.save()
	t.changed()
	t.maybeStartHand()
	return nil
}

func (t *Table) doKeepBot(c KeepBot) error {
	p, err := t.botAt(c.Seat)
	if err != nil {
		return err
	}
	if !p.exitAfterHand {
		return ErrNotAllowedNow
	}
	p.exitAfterHand = false
	t.save()
	t.changed()
	return nil
}

// finishLoad applies what waited for the end of a hand that a crash annulled:
// bots marked to leave go, and waiting people take their seats (research B11).
// Levels need nothing: the snapshot holds the level of the next hand.
func (t *Table) finishLoad() {
	if t.status != TableOpen {
		return
	}
	changed := t.clearBusted()
	for _, p := range t.seats {
		if p != nil && p.exitAfterHand {
			t.eliminate(p, OutRemoved)
			t.unseat(p, StatusLeft)
			changed = true
		}
	}
	if len(t.waiting) > 0 {
		t.seatWaiting()
		changed = true
	}
	if changed {
		t.save()
	}
}

// applyBotChanges runs at the end of a hand: new levels, removals.
func (t *Table) applyBotChanges() {
	for _, p := range t.seats {
		if p == nil || p.Bot == nil {
			continue
		}
		if p.Bot.nextLevel != "" {
			p.Bot.Level, p.Bot.nextLevel = p.Bot.nextLevel, ""
		}
		if p.exitAfterHand {
			t.unseat(p, StatusLeft)
		}
	}
}

// runBot starts the decision of the bot p, whose turn seq just started on
// clock c (research B5). The decision runs on its own goroutine with a copy of
// the view and its own generator, so it never touches the table state; the
// action comes back through post after the grace and the think time. The turn
// clock keeps running: a bot that does not answer in time is handled like a person.
func (t *Table) runBot(p *Player, c *ActionClock, seq int64, grace time.Duration) {
	view := t.hand.View(p.Seat) // a copy: the same view a person in this seat gets
	level := p.Bot.Level
	rng := rand.New(rand.NewPCG(t.botRand.Uint64(), t.botRand.Uint64()))
	spread := t.rules.BotThinkMax - t.rules.BotThinkMin
	think := grace + t.rules.BotThinkMin + time.Duration(t.botRand.Int64N(int64(spread)+1))
	decide, done := t.decide, t.done
	start := time.Now()
	go func() {
		a := decide(view, level, rng)
		timer := time.NewTimer(max(0, think-time.Since(start)))
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-done:
			return
		}
		t.post(func() { t.onBotAction(c, seq, a) })
	}()
}

// onBotAction applies the action of a bot if its turn is still the same one.
func (t *Table) onBotAction(c *ActionClock, seq int64, a poker.Action) {
	if t.clock != c || c.turnSeq != seq || c.seat < 0 {
		return // an old turn: the clock already acted, or the hand is gone
	}
	seat := c.seat
	if err := t.hand.Apply(seat, a); err != nil {
		// Decide only returns legal actions; if that ever breaks, the table
		// acts as when the time runs out instead of stopping.
		t.log.Error("bot action", "hand_seq", t.handSeq, "seat", seat, "action_type", string(a.Type), "error", err)
		t.onReserveTimer(c, seq)
		return
	}
	t.log.Info("action", "hand_seq", t.handSeq, "seat", seat, "action_type", string(a.Type), "bot", true)
	t.afterAction()
}
