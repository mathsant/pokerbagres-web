package table

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

// The recap of the night (spec 015): playful awards shown when a private table
// closes. The table keeps a few numbers at the end of each hand and stores them
// with its state; names and hand ranks are worked out when the recap is built.

// NightStats is what a table keeps of the hands that ended. It is stored as
// JSON and never leaves the server: players are ids here.
type NightStats struct {
	Hands      int                     `json:"hands"`
	AllIns     map[account.GuestID]int `json:"allIns,omitempty"` // hands, by player
	BiggestPot *NotableHand            `json:"biggestPot,omitempty"`
	BadBeat    *NotableHand            `json:"badBeat,omitempty"`
}

// NotableHand is a hand worth telling. It only has cards that the showdown
// opened to everyone. It never changes once made.
type NotableHand struct {
	Amount  int64    `json:"amount"`
	Board   []string `json:"board,omitempty"` // empty without a showdown
	Winners []HandOf `json:"winners"`
	Loser   *HandOf  `json:"loser,omitempty"` // only of a bad beat
}

// HandOf is a player and the cards they showed, if any, in short form.
type HandOf struct {
	Player account.GuestID `json:"id"`
	Cards  []string        `json:"cards,omitempty"`
}

// clone lets the table go on while the store writes.
func (n *NightStats) clone() *NightStats {
	if n == nil {
		return nil
	}
	c := *n
	c.AllIns = maps.Clone(n.AllIns)
	return &c
}

// record adds a hand that ended, seen as someone with no cards sees it, so
// that a folded hand cannot get in. dealtTo is who played each seat.
func (n *NightStats) record(v poker.PlayerView, dealtTo []account.GuestID) {
	r := v.Result
	if n == nil || r == nil || len(r.Pots) == 0 {
		return
	}
	n.Hands++
	var allIn []int
	for _, a := range v.History {
		if a.Type == poker.AllIn && !slices.Contains(allIn, a.Seat) {
			allIn = append(allIn, a.Seat)
		}
	}
	for _, s := range allIn {
		if n.AllIns == nil {
			n.AllIns = map[account.GuestID]int{}
		}
		n.AllIns[dealtTo[s]]++
	}

	shown := map[int][]string{}
	for _, sh := range r.Shown {
		shown[sh.Seat] = shortCards(sh.HoleCards)
	}
	handsOf := func(pots []poker.PotResult) (hands []HandOf, seats []int) {
		for _, p := range pots {
			for _, w := range p.Winners {
				if !slices.Contains(seats, w.Seat) {
					seats = append(seats, w.Seat)
					hands = append(hands, HandOf{Player: dealtTo[w.Seat], Cards: shown[w.Seat]})
				}
			}
		}
		return hands, seats
	}
	var board []string
	if len(r.Shown) > 0 {
		board = shortCards(v.Board)
	}
	var amount int64
	for _, p := range r.Pots {
		amount += p.Amount
	}
	winners, winnerSeats := handsOf(r.Pots)
	if n.BiggestPot == nil || amount > n.BiggestPot.Amount {
		n.BiggestPot = &NotableHand{Amount: amount, Board: board, Winners: winners}
	}
	for _, sh := range r.Shown {
		if slices.Contains(winnerSeats, sh.Seat) {
			continue
		}
		if n.BadBeat != nil && eval.Compare(sh.Rank, *n.BadBeat.Loser.rank(n.BadBeat.Board)) <= 0 {
			continue
		}
		// Everyone at the showdown is in the main pot, so its winners beat
		// whoever got nothing.
		beatenBy, _ := handsOf(r.Pots[:1])
		n.BadBeat = &NotableHand{
			Amount: amount, Board: board, Winners: beatenBy,
			Loser: &HandOf{Player: dealtTo[sh.Seat], Cards: shown[sh.Seat]},
		}
	}
}

// rank is the best hand of h with board; nil when it was not shown.
func (h HandOf) rank(board []string) *eval.HandRank {
	if len(h.Cards) == 0 {
		return nil
	}
	r := eval.Evaluate(slices.Concat(cardsFrom(h.Cards), cardsFrom(board)))
	return &r
}

func shortCards(cs []card.Card) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.String()
	}
	return out
}

// cardsFrom reads what shortCards wrote.
func cardsFrom(short []string) []card.Card {
	var out []card.Card
	for _, s := range short {
		if c, err := card.Parse(s); err == nil {
			out = append(out, c)
		}
	}
	return out
}

// AwardKind names an award of the recap.
type AwardKind string

const (
	AwardShark      AwardKind = "shark"       // won the most
	AwardCatfish    AwardKind = "catfish"     // lost the most
	AwardATM        AwardKind = "atm"         // took more chips the most times
	AwardAllInKing  AwardKind = "all_in_king" // went all-in in the most hands
	AwardBiggestPot AwardKind = "biggest_pot"
	AwardBadBeat    AwardKind = "bad_beat" // strongest hand to lose a showdown
)

// Recap is the night of a closed table. An award nobody earned is left out.
type Recap struct {
	TableName string
	StartedAt time.Time
	Hands     int
	Awards    []Award
}

// Award is one title and who took it: several people when tied.
type Award struct {
	Kind    AwardKind
	Value   int64 // net chips, times, hands or pot; 0 for a bad beat
	Players []AwardPlayer
	Board   []card.Card // only of a hand that went to the showdown
	// BeatenBy is who won against a bad beat.
	BeatenBy []AwardPlayer
}

// AwardPlayer is someone in an award, with their hand if the showdown opened it.
type AwardPlayer struct {
	Nickname  string
	IsBot     bool
	Deleted   bool // the account was deleted; Nickname is ""
	HoleCards []card.Card
	Rank      *eval.HandRank
}

// recap builds the recap; nil while the table is open, after a short night, or
// at a table that does not keep the night.
func (t *Table) recap() *Recap {
	n := t.night
	if t.status != TableClosed || n == nil || n.Hands < t.rules.RecapMinHands {
		return nil
	}
	r := &Recap{TableName: t.name, StartedAt: t.createdAt, Hands: n.Hands}
	add := func(a Award) {
		if len(a.Players) > 0 {
			r.Awards = append(r.Awards, a)
		}
	}
	board := t.scoreboard()
	add(topRows(AwardShark, board, func(s ScoreRow) int64 { return s.Net }))
	catfish := topRows(AwardCatfish, board, func(s ScoreRow) int64 { return -s.Net })
	catfish.Value = -catfish.Value
	add(catfish)
	add(topRows(AwardATM, board, func(s ScoreRow) int64 { return int64(s.BuyIns - 1) }))

	king := Award{Kind: AwardAllInKing}
	for _, p := range t.players { // in this order, so that ties always come the same way
		switch times := int64(n.AllIns[p.Guest]); {
		case times == 0 || times < king.Value:
		case times > king.Value:
			king.Value, king.Players = times, []AwardPlayer{awardPlayer(p)}
		default:
			king.Players = append(king.Players, awardPlayer(p))
		}
	}
	slices.SortFunc(king.Players, byNickname)
	add(king)

	if h := n.BiggestPot; h != nil {
		add(Award{Kind: AwardBiggestPot, Value: h.Amount, Players: t.withHands(h.Winners, h.Board), Board: cardsFrom(h.Board)})
	}
	if h := n.BadBeat; h != nil {
		add(Award{
			Kind: AwardBadBeat, Players: t.withHands([]HandOf{*h.Loser}, h.Board), Board: cardsFrom(h.Board),
			BeatenBy: t.withHands(h.Winners, h.Board),
		})
	}
	return r
}

// topRows gives an award to the rows with the highest value above zero.
func topRows(kind AwardKind, rows []ScoreRow, value func(ScoreRow) int64) Award {
	a := Award{Kind: kind}
	for _, s := range rows {
		a.Value = max(a.Value, value(s))
	}
	for _, s := range rows {
		if a.Value > 0 && value(s) == a.Value {
			a.Players = append(a.Players, AwardPlayer{Nickname: s.Nickname, IsBot: s.IsBot, Deleted: s.Deleted})
		}
	}
	slices.SortFunc(a.Players, byNickname)
	return a
}

func (t *Table) withHands(hands []HandOf, board []string) []AwardPlayer {
	var out []AwardPlayer
	for _, h := range hands {
		p := t.player(h.Player)
		if p == nil {
			continue
		}
		a := awardPlayer(p)
		a.HoleCards, a.Rank = cardsFrom(h.Cards), h.rank(board)
		out = append(out, a)
	}
	return out
}

func awardPlayer(p *Player) AwardPlayer {
	if p.anonymized {
		return AwardPlayer{IsBot: p.isBot(), Deleted: true}
	}
	return AwardPlayer{Nickname: p.Nickname, IsBot: p.isBot()}
}

// byNickname puts deleted accounts last.
func byNickname(a, b AwardPlayer) int {
	switch {
	case a.Deleted != b.Deleted && a.Deleted:
		return 1
	case a.Deleted != b.Deleted:
		return -1
	}
	return cmp.Compare(a.Nickname, b.Nickname)
}
