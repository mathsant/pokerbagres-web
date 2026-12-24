package table

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// The table of a Sit & Go (spec 008) or of a match of a league (spec 009),
// which has no buy-in and so no prizes. It is an ordinary table with a fixed set
// of players: the blinds go up, whoever runs out of chips is out, and the last
// one wins. The queue and the buy-ins are in internal/tournament/lobby. Like a
// wallet table, it waits for the store: prizes are paid in the same
// transaction that saves the hand.

// ErrTournamentTable refuses a seat at the table of a tournament.
var ErrTournamentTable = errors.New("table: people enter a tournament by its queue")

// TournamentRecord is the stored state of the tournament of a table.
type TournamentRecord struct {
	ID          int64
	BuyIn       int64
	Structure   tournament.Structure
	Status      tournament.Status
	Elapsed     time.Duration // of play, which sets the level
	WinningHand *tournament.WinningHand
	FinishedAt  time.Time
	Entries     []TournamentEntry
	// Fresh: just filled up, not loaded after a restart. Not stored.
	Fresh bool
}

// TournamentEntry is one player of a tournament.
type TournamentEntry struct {
	ID       int64
	Player   account.GuestID
	Position int // 0 while playing
	Prize    int64
	EndedAt  time.Time
	// Unpaid: ended, and the prize was not saved yet. Not stored.
	Unpaid bool
}

// tourney is the live state of the tournament.
type tourney struct {
	id        int64
	buyIn     int64
	structure tournament.Structure
	prizes    []int64
	entries   []TournamentEntry

	level        int           // of the running hand, or of the next one
	elapsed      time.Duration // until clockSince
	clockSince   time.Time     // zero while the blinds clock is stopped
	holdFor      time.Duration // wait before the first hand
	holdUntil    time.Time
	holdTimer    *time.Timer
	paused       bool // everyone left is away
	finished     bool
	finishedAt   time.Time
	winningHand  *tournament.WinningHand
	justFinished []wallet.AccountID // sent to onEnded after the next save
}

func newTourney(r TournamentRecord) *tourney {
	hold := r.Structure.ResumeDelay
	if r.Fresh {
		hold = r.Structure.StartDelay
	}
	return &tourney{
		id: r.ID, buyIn: r.BuyIn, structure: r.Structure, entries: slices.Clone(r.Entries),
		prizes: r.Structure.PrizesFor(r.BuyIn, len(r.Entries)), elapsed: r.Elapsed, holdFor: hold,
		paused: r.Status == tournament.Paused, finished: r.Status == tournament.Finished,
		finishedAt: r.FinishedAt, winningHand: r.WinningHand,
	}
}

// league reports whether it is a match of a league.
func (u *tourney) league() bool { return u.buyIn == 0 }

func (u *tourney) record(handSeq int64) *TournamentRecord {
	r := &TournamentRecord{
		ID: u.id, BuyIn: u.buyIn, Structure: u.structure, Status: tournament.Running,
		Elapsed: u.played(), WinningHand: u.winningHand, FinishedAt: u.finishedAt, Entries: slices.Clone(u.entries),
	}
	switch {
	case u.finished:
		r.Status = tournament.Finished
	case u.paused:
		r.Status = tournament.Paused
	case handSeq == 0:
		r.Status = tournament.Starting
	}
	return r
}

// played is the time on the blinds clock.
func (u *tourney) played() time.Duration {
	if u.clockSince.IsZero() {
		return u.elapsed
	}
	return u.elapsed + time.Since(u.clockSince)
}

func (u *tourney) startClock() {
	if u.clockSince.IsZero() {
		u.clockSince = time.Now()
	}
}

func (u *tourney) stopClock() {
	u.elapsed, u.clockSince = u.played(), time.Time{}
}

func (u *tourney) entry(g account.GuestID) *TournamentEntry {
	for i := range u.entries {
		if u.entries[i].Player == g {
			return &u.entries[i]
		}
	}
	return nil
}

// setLevel brings the blinds to the level of now. It only runs between hands.
func (t *Table) setLevel() {
	t.tour.level, _ = t.tour.structure.Level(t.tour.played())
	b := t.tour.structure.Blinds(t.tour.level)
	t.smallBlind, t.bigBlind = b.Small, b.Big
}

// holdFirstHand gives people time to reach the table, when it starts and
// after a restart.
func (t *Table) holdFirstHand() {
	if t.tour == nil || t.status != TableOpen {
		return
	}
	t.tour.holdUntil = time.Now().Add(t.tour.holdFor)
	t.tour.holdTimer = t.afterFunc(t.tour.holdFor, func() {
		t.tour.holdUntil = time.Time{}
		t.maybeStartHand()
	})
}

// tournamentReady reports whether the next hand may start, and keeps the
// blinds clock: it runs between the first hand and the end, except while
// everyone left is away. A match of a league goes on even then: with nothing
// at stake, the blinds end it rather than hold the season (spec 009, RF-016).
func (t *Table) tournamentReady() bool {
	u := t.tour
	if u.finished || !u.holdUntil.IsZero() {
		return false
	}
	someone := slices.ContainsFunc(t.seats, func(p *Player) bool {
		return t.canPlay(p) && p.Status == StatusActive
	})
	if !someone && !u.league() {
		if !u.paused {
			u.paused = true
			u.stopClock()
			t.log.Info("tournament paused", "hand_seq", t.handSeq)
			t.save()
			t.changed()
		}
		return false
	}
	u.paused = false
	u.startClock()
	t.setLevel()
	return true
}

// startAwayTurn is the turn of someone who is away: short, then the table
// checks or folds for them.
func (t *Table) startAwayTurn(c *ActionClock, grace time.Duration) {
	c.turnEndsAt = c.graceEndsAt.Add(t.tour.structure.AwayTime)
	seq := c.turnSeq
	c.timer = t.afterFunc(grace+t.tour.structure.AwayTime, func() {
		if t.clock == c && c.turnSeq == seq && c.seat >= 0 {
			t.autoAct(t.checkOrFold())
		}
	})
}

// goAway is leaving the table of a tournament: the chips stay and keep paying
// blinds, and the player may come back while they last.
func (t *Table) goAway(p *Player) error {
	if p.Status != StatusActive {
		return nil // away or out already
	}
	p.Status = StatusSittingOut
	t.save()
	if t.phase == PhasePlaying && t.clock != nil && t.clock.seat == p.Seat {
		t.autoAct(t.checkOrFold())
		return nil
	}
	t.changed()
	return nil
}

// settleTournament takes out who ended the hand with no chips, with their
// place and prize, and ends the tournament when one player is left.
func (t *Table) settleTournament(r poker.HandResult) {
	u := t.tour
	var out []tournament.Stake
	var left []*Player
	for s, p := range t.seats {
		switch {
		case p == nil:
		case p.Stack > 0:
			left = append(left, p)
		case t.dealt[s]:
			out = append(out, tournament.Stake{Seat: s, Stack: t.startStacks[s]})
		}
	}
	places := tournament.Places(out, len(left), u.prizes, t.dealerSeat, t.seatCount)
	if len(left) == 1 {
		w := left[0]
		places = append(places, tournament.Place{Seat: w.Seat, Position: 1, Prize: u.prizes[0]})
		u.stopClock()
		u.finished, u.finishedAt = true, time.Now().UTC()
		for _, sh := range r.Shown {
			if sh.Seat == w.Seat {
				u.winningHand = &tournament.WinningHand{Category: sh.Rank.Category.String()}
				for _, rk := range sh.Rank.Ranks {
					u.winningHand.Ranks = append(u.winningHand.Ranks, card.Card{Rank: rk}.String()[:1])
				}
			}
		}
	}
	for _, pl := range places {
		p := t.seats[pl.Seat]
		e := u.entry(p.Guest)
		e.Position, e.Prize, e.EndedAt, e.Unpaid = pl.Position, pl.Prize, time.Now().UTC(), true
		if id, ok := accountOf(p.Guest); ok {
			u.justFinished = append(u.justFinished, id)
		}
		t.log.Info("tournament player ended", "hand_seq", t.handSeq, "seat", pl.Seat, "position", pl.Position)
	}
}

// tournamentSaved runs after each stored snapshot: who ended is paid now.
func (t *Table) tournamentSaved() {
	if t.tour == nil {
		return
	}
	for i := range t.tour.entries {
		t.tour.entries[i].Unpaid = false
	}
	if ids := t.tour.justFinished; len(ids) > 0 && t.onEnded != nil {
		go t.onEnded(ids) // it may take a while, and the table does not wait
	}
	t.tour.justFinished = nil
}

// TournamentView is what the table shows of its tournament.
type TournamentView struct {
	League       bool // a match of a league: Prizes means nothing
	Level        int
	Next         tournament.BlindLevel
	NextIn       time.Duration // 0: from the next hand
	ClockRunning bool
	StartsIn     time.Duration // wait before the next hand; 0 = none
	Paused       bool
	Prizes       []int64
	Standings    []Standing
}

// Standing is one player: Position is 0 while they play.
type Standing struct {
	Nickname string
	Deleted  bool // the account was deleted; Nickname is ""
	Stack    int64
	Away     bool
	Position int
	Prize    int64
	You      bool
}

func (t *Table) tournamentView(g account.GuestID) *TournamentView {
	u := t.tour
	v := &TournamentView{
		Level: u.level, Next: u.structure.Blinds(u.level + 1), ClockRunning: !u.clockSince.IsZero(),
		League: u.league(), Paused: u.paused, Prizes: slices.Clone(u.prizes),
	}
	if now, left := u.structure.Level(u.played()); now > u.level {
		v.Next = u.structure.Blinds(now)
	} else {
		v.NextIn = left
	}
	if !u.holdUntil.IsZero() {
		v.StartsIn = max(0, time.Until(u.holdUntil))
	}
	for _, e := range u.entries {
		p := t.player(e.Player)
		if p == nil {
			continue
		}
		s := Standing{
			Nickname: p.Nickname, Deleted: p.anonymized, Stack: p.Stack, Away: p.Status == StatusSittingOut,
			Position: e.Position, Prize: e.Prize, You: p.Guest == g,
		}
		if p.anonymized {
			s.Nickname = ""
		}
		v.Standings = append(v.Standings, s)
	}
	slices.SortStableFunc(v.Standings, func(a, b Standing) int {
		return cmp.Or(cmp.Compare(a.Position, b.Position), cmp.Compare(b.Stack, a.Stack))
	})
	return v
}

// OnTournamentEnd sets who is told, on another goroutine, of the accounts that
// ended a tournament. Call it before Load.
func (r *Registry) OnTournamentEnd(f func([]wallet.AccountID)) { r.onEnded = f }

// StartTournament runs the table of a tournament that just filled up, already
// in the store.
func (r *Registry) StartTournament(ctx context.Context, code string) error {
	r.mu.Lock()
	_, running := r.tables[code]
	r.mu.Unlock()
	if running {
		return nil
	}
	s, err := r.store.LoadTable(ctx, code)
	if err != nil {
		return fmt.Errorf("start tournament: %w", err)
	}
	if s.Tournament == nil || s.Table.Status != TableOpen {
		return fmt.Errorf("start tournament: %w", ErrNotFound)
	}
	s.Tournament.Fresh = true
	r.run(s)
	return nil
}
