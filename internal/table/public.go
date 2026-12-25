package table

import "errors"

// Rules of public tables (spec 005): the host is whoever has been seated
// longest, absent people lose their seats, which also happens at wallet
// tables, and the table closes soon after everyone is gone. All of it runs on the table goroutine.

// ErrNotAllowedInPublic refuses removing people and closing the table, which
// no one may do to strangers (RF-021).
var ErrNotAllowedInPublic = errors.New("table: not allowed at a public table")

// SeatLost is sent to someone who lost the seat for being absent; the
// connection ends after it.
type SeatLost struct{}

func (SeatLost) isOutbound() {}

// passHost gives the bots to the person seated for the longest time, when the
// host's seat is freed. With no one seated the host stays until someone sits.
func (t *Table) passHost() {
	var next *Player
	for _, p := range t.seats {
		if p != nil && !p.isBot() && (next == nil || p.SatSeq < next.SatSeq) {
			next = p
		}
	}
	if next != nil {
		t.host = next.Guest
	}
}

// hostSeated reports whether the host has a seat.
func (t *Table) hostSeated() bool {
	p := t.player(t.host)
	return p != nil && p.Seat >= 0
}

// absent: sitting out, out of chips or disconnected.
func (p *Player) absent() bool {
	return p.Status == StatusSittingOut || p.Status == StatusBusted || p.connections == 0
}

// syncPresence brings the timers and the list row of a public table in line
// with who is here. It runs after every visible change and every connection
// that comes or goes. A private wallet table only has the absence timers, and
// other private tables have nothing.
func (t *Table) syncPresence() {
	if !t.public && !t.wallet || t.status != TableOpen {
		return
	}
	for _, p := range t.seats {
		if p != nil && !p.isBot() {
			t.syncAbsence(p)
		}
	}

	if !t.public {
		return
	}
	t.syncMatchStart()
	present, listed := false, false
	for _, p := range t.players {
		if p.isBot() || p.connections == 0 {
			continue
		}
		listed = listed || p.Seat >= 0
		present = present || p.Seat >= 0 || p.Status == StatusWaiting || t.watches(p)
	}
	switch {
	case present:
		t.stopIdleTimer()
	case t.idleTimer == nil:
		seq := t.idleSeq
		t.idleTimer = t.afterFunc(t.rules.PublicIdleClose, func() {
			if seq == t.idleSeq && t.status == TableOpen {
				t.requestClose()
			}
		})
	}

	if !listed {
		t.index.setListing(t.code, nil)
		return
	}
	stakes := t.stakes()
	l := Listing{
		Code: t.code, Name: t.name, SmallBlind: stakes.Small, BigBlind: stakes.Big,
		SeatCount: t.seatCount, CanSit: t.canSit(), Wallet: t.wallet,
		NoRebuy: t.noRebuy, MatchStarted: t.match != nil, id: t.id,
	}
	for _, p := range t.seats {
		switch {
		case p == nil:
		case p.isBot():
			l.Bots++
		default:
			l.People++
		}
	}
	t.index.setListing(t.code, &l)
}

// syncAbsence starts the timer of p when they become absent and stops it when
// they are back. Going from one kind of absence to another keeps it running.
func (t *Table) syncAbsence(p *Player) {
	if !p.absent() || p.unconfirmed || t.match != nil { // a match has its own rule (spec 017)
		p.stopAbsentTimer()
		return
	}
	if p.absentTimer != nil {
		return
	}
	p.absentSeq++
	seq := p.absentSeq
	limit := t.rules.PublicAbsenceLimit
	if !t.public {
		limit = t.rules.WalletAbsenceLimit
	}
	p.absentTimer = t.afterFunc(limit, func() {
		if seq == p.absentSeq && p.Seat >= 0 {
			t.loseSeat(p)
		}
	})
}

func (p *Player) stopAbsentTimer() {
	p.absentSeq++ // a timer that already fired is ignored
	if p.absentTimer != nil {
		p.absentTimer.Stop()
		p.absentTimer = nil
	}
}

// loseSeat takes the seat of someone absent for too long, as if they had
// asked to leave: during a hand they fold and go at its end.
func (t *Table) loseSeat(p *Player) {
	if p.leaveAfterHand {
		return // already leaving
	}
	p.lostSeat = true
	if err := t.doLeave(p); err != nil {
		t.log.Error("lose seat", "hand_seq", t.handSeq, "seat", p.Seat, "error", err)
	}
}

// leftSeat runs when p's seat at a public or wallet table is freed.
func (t *Table) leftSeat(p *Player) {
	p.stopAbsentTimer()
	if t.wallet {
		// Only when their chips are back in the wallet may they sit elsewhere.
		t.freeOnSave = append(t.freeOnSave, p.Guest)
	} else {
		t.index.freeSeat(p.Guest, t.code)
	}
	if t.public && p.Guest == t.host {
		t.passHost()
	}
	if p.lostSeat {
		t.endConns(p, SeatLost{})
	}
}

// closePublic takes a closed public table out of the index.
func (t *Table) closePublic() {
	for _, p := range t.players {
		if !p.isBot() {
			p.stopAbsentTimer()
			if !t.wallet { // see leftSeat
				t.index.freeSeat(p.Guest, t.code)
			}
		}
	}
	t.index.setListing(t.code, nil)
	t.index.release(t.creator, t.creatorAddress)
}
