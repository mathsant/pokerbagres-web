package table

import "slices"

// A person who finds the table full of people and bots waits for a bot's
// seat (spec 003, research B8). Waiting people have no seat, no chips and no
// ledger entries; they get a seat between hands, the bot that sat last
// leaving to make room.

// canWait reports whether one more person may wait: each waiting person needs
// a seat that is empty or held by a bot.
func (t *Table) canWait() bool {
	free := 0
	for _, p := range t.seats {
		if p == nil || p.isBot() {
			free++
		}
	}
	return len(t.waiting) < free
}

// canSit reports whether one more person may ask for a seat.
func (t *Table) canSit() bool {
	return t.match == nil && (slices.Contains(t.seats, nil) || t.canWait())
}

// enqueue puts p at the end of the queue.
func (t *Table) enqueue(p *Player) {
	p.Seat, p.Stack, p.Status = -1, 0, StatusWaiting
	t.waiting = append(t.waiting, p)
}

// dequeue takes p out of the queue, keeping the order of the others.
func (t *Table) dequeue(p *Player) {
	t.waiting = slices.DeleteFunc(t.waiting, func(w *Player) bool { return w == p })
}

// seatWaiting seats the waiting people, in order of arrival, in empty seats or
// in the seats of the bots that are not in the running hand, the bot that sat
// last leaving first. Who is left waits for the end of the hand.
func (t *Table) seatWaiting() {
	for len(t.waiting) > 0 {
		seat := slices.Index(t.seats, nil)
		if seat < 0 {
			b := t.lastBotIn(func(p *Player) bool { return !t.inRunningHand(p) })
			if b == nil {
				return
			}
			seat = b.Seat
			t.unseat(b, StatusLeft)
		}
		p := t.waiting[0]
		t.waiting = t.waiting[1:]
		t.seatPerson(p, seat, t.rules.StartingStack(t.bigBlind))
	}
}

// lastBotIn returns the seated bot with the highest SatSeq among those ok
// accepts, or nil.
func (t *Table) lastBotIn(ok func(*Player) bool) *Player {
	var last *Player
	for _, p := range t.seats {
		if p != nil && p.isBot() && ok(p) && (last == nil || p.SatSeq > last.SatSeq) {
			last = p
		}
	}
	return last
}

// yieldingBots returns the bots that will give up their seats at the end of
// the hand to the people waiting, beyond those already leaving.
func (t *Table) yieldingBots() map[*Player]bool {
	k := len(t.waiting)
	for _, p := range t.seats {
		if p == nil || p.exitAfterHand {
			k--
		}
	}
	out := map[*Player]bool{}
	for ; k > 0; k-- {
		b := t.lastBotIn(func(p *Player) bool { return !p.exitAfterHand && !out[p] })
		if b == nil {
			break
		}
		out[b] = true
	}
	return out
}
