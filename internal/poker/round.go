package poker

// progress moves the hand forward until someone has to act or it ends:
// it closes finished streets, returns uncalled bets, deals the next cards,
// runs the board out when betting is over and settles the hand.
func (h *Hand) progress() {
	for {
		if h.inHand() == 1 {
			h.returnUncalled()
			h.finishUncontested()
			return
		}
		if seat := h.nextToAct(); seat >= 0 {
			h.toAct = seat
			return
		}
		h.toAct = -1
		h.returnUncalled()
		if h.street == River {
			h.showdown()
			return
		}
		if h.ableToBet() <= 1 {
			h.cardsExposed = true
		}
		h.dealNextStreet()
	}
}

// inHand counts players who have not folded.
func (h *Hand) inHand() int {
	n := 0
	for _, s := range h.order {
		if !h.players[s].folded {
			n++
		}
	}
	return n
}

// ableToBet counts players who have not folded and still have chips.
func (h *Hand) ableToBet() int {
	n := 0
	for _, s := range h.order {
		if p := h.players[s]; !p.folded && !p.allIn {
			n++
		}
	}
	return n
}

// nextToAct returns the next seat clockwise from lastActor that still has to
// act in this street, or -1 if the street is over.
func (h *Hand) nextToAct() int {
	able := h.ableToBet()
	n := len(h.players)
	for k := 1; k <= n; k++ {
		p := h.players[(h.lastActor+k)%n]
		if p == nil || p.folded || p.allIn {
			continue
		}
		if p.streetBet < h.currentBet || (!p.hasActed && able > 1) {
			return p.seat
		}
	}
	return -1
}

// returnUncalled gives back the part of the largest bet in this street that
// no one else matched.
func (h *Hand) returnUncalled() {
	var top *player
	var second int64
	for _, s := range h.order {
		p := h.players[s]
		switch {
		case top == nil || p.streetBet > top.streetBet:
			if top != nil {
				second = top.streetBet
			}
			top = p
		case p.streetBet > second:
			second = p.streetBet
		}
	}
	extra := top.streetBet - second
	if extra <= 0 {
		return
	}
	top.stack += extra
	top.streetBet -= extra
	top.totalContributed -= extra
	top.allIn = false
	h.refund = &Refund{Seat: top.seat, Amount: extra}
}

// dealNextStreet burns a card, opens the flop, turn or river and resets the betting.
func (h *Hand) dealNextStreet() {
	for _, s := range h.order {
		p := h.players[s]
		p.streetBet = 0
		p.hasActed = false
	}
	h.street++
	h.currentBet = 0
	h.lastRaiseSize = h.bigBlind
	h.lastActor = h.dealer
	h.draw() // burn
	cards := 1
	if h.street == Flop {
		cards = 3
	}
	for range cards {
		h.board = append(h.board, h.draw())
	}
}
