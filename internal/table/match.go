package table

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
)

// The match of a table without rebuy (spec 017). The host starts it, and from
// then on no one enters: the blinds go up, whoever runs out of chips or leaves
// is out with a place, and the last one wins. Unlike a tournament it has no
// queue and no prizes, and the chips someone leaves with are cashed out as at
// any other table.

var (
	ErrMatchStarted     = errors.New("table: the match has started")
	ErrNotEnoughPlayers = errors.New("table: not enough players to start")
)

// StartMatch is the host starting the match.
type StartMatch struct{ ActionSeq int64 }

func (c StartMatch) actionSeq() int64 { return c.ActionSeq }

// OutReason is why someone is out of a match.
type OutReason string

const (
	OutBusted  OutReason = "busted"
	OutLeft    OutReason = "left"
	OutRemoved OutReason = "removed"
)

// MatchRecord is the stored state of a match, kept as JSON. It never leaves
// the server: players are ids here. The levels and times are the ones of when
// it started.
type MatchRecord struct {
	Levels    []BlindLevel  `json:"levels"`
	LevelTime time.Duration `json:"levelTime"`
	AwayTime  time.Duration `json:"awayTime"`
	StartedAt time.Time     `json:"startedAt"`
	Elapsed   time.Duration `json:"elapsed"` // of play, which sets the level
	Paused    bool          `json:"paused,omitempty"`
	Finished  bool          `json:"finished,omitempty"`
	Players   []MatchEntry  `json:"players"`
}

// MatchEntry is a person or bot who was seated when the match started.
type MatchEntry struct {
	Player   account.GuestID `json:"id"`
	Position int             `json:"position,omitempty"` // 0 while playing
	Reason   OutReason       `json:"reason,omitempty"`   // "" for who was still in at the end
	EndedAt  time.Time       `json:"endedAt,omitzero"`
}

// match is the live state. A nil match has not started.
type match struct {
	blindsClock

	startedAt  time.Time
	paused     bool // every person left is away
	finished   bool
	players    []MatchEntry
	closeTimer *time.Timer // while paused: closes the table if no one is back
}

func newMatch(r MatchRecord) *match {
	m := &match{
		blindsClock: blindsClock{
			structure: tournament.Structure{LevelTime: r.LevelTime, AwayTime: r.AwayTime},
			elapsed:   r.Elapsed,
		},
		startedAt: r.StartedAt, paused: r.Paused, finished: r.Finished, players: slices.Clone(r.Players),
	}
	for _, b := range r.Levels {
		m.structure.Levels = append(m.structure.Levels, tournament.BlindLevel(b))
	}
	return m
}

func (m *match) record() *MatchRecord {
	r := &MatchRecord{
		LevelTime: m.structure.LevelTime, AwayTime: m.structure.AwayTime, StartedAt: m.startedAt,
		Elapsed: m.played(), Paused: m.paused, Finished: m.finished, Players: slices.Clone(m.players),
	}
	for _, b := range m.structure.Levels {
		r.Levels = append(r.Levels, BlindLevel(b))
	}
	return r
}

func (m *match) entry(g account.GuestID) *MatchEntry {
	if m == nil {
		return nil
	}
	for i := range m.players {
		if m.players[i].Player == g {
			return &m.players[i]
		}
	}
	return nil
}

// position is the place of g; 0 while they play, or when they never did.
func (m *match) position(g account.GuestID) int {
	if e := m.entry(g); e != nil {
		return e.Position
	}
	return 0
}

// playing is how many are still in.
func (m *match) playing() int {
	n := 0
	for _, e := range m.players {
		if e.Position == 0 {
			n++
		}
	}
	return n
}

func (m *match) stopCloseTimer() {
	if m.closeTimer != nil {
		m.closeTimer.Stop()
		m.closeTimer = nil
	}
}

// matchScale is the blinds of a match that starts at b. With no scale for b
// they double at each level.
func (r Rules) matchScale(b BlindLevel) []BlindLevel {
	for _, scale := range r.MatchLevels {
		if scale[0] == b {
			return scale
		}
	}
	return []BlindLevel{b}
}

// stakes is the blinds the table was created with, whatever the level now.
func (t *Table) stakes() BlindLevel {
	if t.match != nil {
		return BlindLevel(t.match.structure.Levels[0])
	}
	return BlindLevel{Small: t.smallBlind, Big: t.bigBlind}
}

// watches reports whether p is out of the match and may still follow it.
func (t *Table) watches(p *Player) bool {
	return p.Status != StatusRemoved && t.match.position(p.Guest) > 0
}

// StartMatch starts the match for someone who may not be connected: the host
// of a private table does not need a seat.
func (t *Table) StartMatch(ctx context.Context, g account.GuestID) error {
	return t.exec(ctx, func() error {
		switch {
		case t.status == TableClosed:
			return ErrClosed
		case t.tour != nil:
			return ErrNotAllowedNow
		case g != t.host:
			return ErrNotHost
		}
		return t.doStartMatch()
	})
}

func (t *Table) doStartMatch() error {
	switch {
	case !t.noRebuy || t.closing:
		return ErrNotAllowedNow
	case t.match != nil:
		return ErrMatchStarted
	case t.unsaved:
		return ErrTryAgain
	case !t.enoughPlayers():
		return ErrNotEnoughPlayers
	}
	t.beginMatch()
	return nil
}

func (t *Table) canStartMatch(g account.GuestID) bool {
	return t.noRebuy && t.match == nil && g == t.host && t.status == TableOpen && !t.closing && !t.unsaved && t.enoughPlayers()
}

func (t *Table) beginMatch() {
	r := MatchRecord{
		Levels: t.rules.matchScale(t.stakes()), LevelTime: t.rules.MatchLevelTime, AwayTime: t.rules.MatchAwayTime,
		StartedAt: time.Now().UTC(),
	}
	for _, p := range t.seats {
		if p != nil {
			r.Players = append(r.Players, MatchEntry{Player: p.Guest})
		}
	}
	t.match = newMatch(r)
	t.log.Info("match started", "players", len(r.Players))
	t.save()
	t.changed()
	t.maybeStartHand()
}

// syncMatchStart counts down to the match of a public table while every seat
// is taken. It runs after every visible change.
func (t *Table) syncMatchStart() {
	ready := t.noRebuy && t.match == nil && !t.unsaved && !t.closing &&
		!slices.Contains(t.seats, nil) && t.enoughPlayers()
	switch {
	case !ready && t.startTimer != nil:
		t.startTimer.Stop()
		t.startTimer, t.startsAt = nil, time.Time{}
	case ready && t.startTimer == nil:
		at := time.Now().Add(t.rules.MatchStartDelay)
		t.startsAt = at
		t.startTimer = t.afterFunc(t.rules.MatchStartDelay, func() {
			if t.startsAt.Equal(at) && t.doStartMatch() == nil {
				t.log.Info("match started by itself")
			}
		})
	}
}

// matchReady reports whether the next hand may start, and keeps the blinds
// clock: it runs from the start to the end, except while every person left is
// away. It closes the table of a match that ended.
func (t *Table) matchReady() bool {
	m := t.match
	if m == nil {
		return false
	}
	if m.finished {
		t.requestClose()
		return false
	}
	someone := slices.ContainsFunc(t.seats, func(p *Player) bool {
		return t.canPlay(p) && !p.isBot() && p.Status == StatusActive
	})
	if !someone {
		if m.closeTimer == nil { // also after a restart
			limit := t.rules.IdleClose
			if t.public {
				limit = t.rules.PublicIdleClose
			}
			var timer *time.Timer
			timer = t.afterFunc(limit, func() {
				if m.closeTimer == timer && t.status == TableOpen {
					t.requestClose()
				}
			})
			m.closeTimer = timer
		}
		if !m.paused {
			m.paused = true
			m.stopClock()
			t.log.Info("match paused", "hand_seq", t.handSeq)
			t.save()
			t.changed()
		}
		return false
	}
	m.stopCloseTimer()
	m.paused = false
	m.startClock()
	t.setLevel(&m.blindsClock)
	return true
}

// settleMatch gives a place to everyone who goes out with the hand that just
// ended: who asked to leave, or was removed, with the chips they still have,
// and below them who has none.
func (t *Table) settleMatch() {
	var leaving, busted []tournament.Stake
	for s, p := range t.seats {
		switch {
		case p == nil || t.match.position(p.Guest) > 0:
		case p.Stack == 0:
			p.Status = StatusBusted // bots too
			busted = append(busted, tournament.Stake{Seat: s, Stack: t.startStacks[s]})
		case p.leaveAfterHand || p.removeAfterHand || p.exitAfterHand:
			leaving = append(leaving, tournament.Stake{Seat: s, Stack: p.Stack})
		}
	}
	ahead := t.match.playing() - len(leaving) - len(busted)
	t.place(leaving, ahead, func(p *Player) OutReason {
		if p.leaveAfterHand && !p.removeAfterHand {
			return OutLeft
		}
		return OutRemoved
	})
	t.place(busted, ahead+len(leaving), func(*Player) OutReason { return OutBusted })
	t.finishMatch()
}

// eliminate takes p out of the match with no hand running. It does nothing
// before the start, nor to who is already out.
func (t *Table) eliminate(p *Player, why OutReason) {
	if t.match == nil || t.match.position(p.Guest) > 0 {
		return
	}
	t.place([]tournament.Stake{{Seat: p.Seat}}, t.match.playing()-1, func(*Player) OutReason { return why })
	t.finishMatch()
}

// place ranks who goes out together, with ahead players still in.
func (t *Table) place(out []tournament.Stake, ahead int, why func(*Player) OutReason) {
	for _, pl := range tournament.Places(out, ahead, nil, t.dealerSeat, t.seatCount) {
		p := t.seats[pl.Seat]
		e := t.match.entry(p.Guest)
		e.Position, e.Reason, e.EndedAt = pl.Position, why(p), time.Now().UTC()
		t.log.Info("match player out", "hand_seq", t.handSeq, "seat", pl.Seat, "position", pl.Position, "why", string(e.Reason))
	}
}

// finishMatch ends the match when one player is left, or only bots: then the
// chips they have decide. The table closes when the result has been shown.
func (t *Table) finishMatch() {
	var left []tournament.Stake
	people := 0
	for s, p := range t.seats {
		if p == nil || t.match.position(p.Guest) > 0 {
			continue
		}
		left = append(left, tournament.Stake{Seat: s, Stack: p.Stack})
		if !p.isBot() {
			people++
		}
	}
	if t.match.finished || len(left) > 1 && people > 0 {
		return
	}
	t.place(left, 0, func(*Player) OutReason { return "" })
	t.match.stopClock()
	t.match.finished = true
}

// clearBusted frees the seats of who ran out of chips, once the hand has been
// shown, and reports whether there was any.
func (t *Table) clearBusted() bool {
	if t.match == nil {
		return false
	}
	found := false
	for _, p := range t.seats {
		if p != nil && p.Stack == 0 {
			t.unseat(p, StatusLeft)
			found = true
		}
	}
	return found
}

// matchScoreboard has one row for each player of the match: who still plays,
// by chips, then who is out, by position. Sitting and leaving before the start
// moves no chips, so it is not told. A match closed before its end has no
// winner, and goes by net as any other table.
func (t *Table) matchScoreboard() []ScoreRow {
	rows := make([]ScoreRow, 0, len(t.match.players))
	for _, e := range t.match.players {
		p := t.player(e.Player)
		if p == nil {
			continue
		}
		r := ScoreRow{
			Nickname: p.Nickname, BuyIns: 1, Stack: p.Stack, Net: p.Stack, Seated: p.Seat >= 0,
			IsBot: p.isBot(), Position: e.Position, HandsWon: p.HandsWon,
		}
		if p.anonymized {
			r.Nickname, r.Deleted = "", true
		}
		for _, l := range t.ledger {
			switch {
			case l.Guest != e.Player:
			case l.Kind == BuyIn:
				r.Net -= l.Amount
			default:
				r.Net += l.Amount
			}
		}
		rows = append(rows, r)
	}
	byNet := t.status == TableClosed && !t.match.finished
	slices.SortFunc(rows, func(a, b ScoreRow) int {
		if byNet {
			return cmp.Or(cmp.Compare(b.Net, a.Net), cmp.Compare(a.Nickname, b.Nickname))
		}
		return cmp.Or(cmp.Compare(a.Position, b.Position), cmp.Compare(b.Stack, a.Stack), cmp.Compare(a.Nickname, b.Nickname))
	})
	return rows
}

// MatchStatus is where the match of a table is.
type MatchStatus string

const (
	MatchWaiting  MatchStatus = "waiting"  // for the host to start
	MatchStarting MatchStatus = "starting" // a full public table is counting down
	MatchRunning  MatchStatus = "running"
	MatchPaused   MatchStatus = "paused" // every person left is away
	MatchFinished MatchStatus = "finished"
)

// MatchView is what one player sees of the match.
type MatchView struct {
	Status       MatchStatus
	CanStart     bool          // you may start it now
	StartsIn     time.Duration // while MatchStarting
	Level        int           // from 0
	Next         tournament.BlindLevel
	NextIn       time.Duration // 0: from the next hand
	ClockRunning bool
	PlayersLeft  int
	Players      int
	YourPosition int // 0 while you play
}

func (t *Table) matchView(g account.GuestID) *MatchView {
	m := t.match
	if m == nil {
		v := &MatchView{Status: MatchWaiting, CanStart: t.canStartMatch(g)}
		if !t.startsAt.IsZero() {
			v.Status, v.StartsIn = MatchStarting, max(0, time.Until(t.startsAt))
		}
		if scale := t.rules.matchScale(t.stakes()); len(scale) > 1 {
			v.Next = tournament.BlindLevel(scale[1])
		} else {
			v.Next = tournament.BlindLevel{Small: scale[0].Small * 2, Big: scale[0].Big * 2}
		}
		v.NextIn = t.rules.MatchLevelTime
		for _, p := range t.seats {
			if p != nil {
				v.Players++
			}
		}
		v.PlayersLeft = v.Players
		return v
	}
	v := &MatchView{
		Status: MatchRunning, Level: m.level, ClockRunning: !m.clockSince.IsZero(),
		PlayersLeft: m.playing(), Players: len(m.players), YourPosition: m.position(g),
	}
	v.Next, v.NextIn = m.next()
	switch {
	case m.finished:
		v.Status, v.PlayersLeft = MatchFinished, 0
		for _, e := range m.players {
			if e.Position == 1 { // several bots may tie
				v.PlayersLeft++
			}
		}
	case m.paused:
		v.Status = MatchPaused
	}
	return v
}
