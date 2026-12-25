package table

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

// ReactionKind is one of a closed list: people cannot send free text.
type ReactionKind string

var reactionKinds = []ReactionKind{"clap", "laugh", "surprise", "cry", "fire", "fish"}

// Errors of React.
var (
	ErrInvalidReaction = errors.New("table: invalid reaction")
	ErrReactionLimit   = errors.New("table: too many reactions")
)

// Reaction is sent to everyone at the table. It is never stored.
type Reaction struct {
	Seat int
	Kind ReactionKind
}

func (Reaction) isOutbound() {}

// React shows a reaction of g to everyone. It is not a Command: it does not
// change the table, so it carries no ActionSeq and gives no new state
// (spec 004, research E6).
func (t *Table) React(ctx context.Context, g account.GuestID, k ReactionKind) error {
	return t.exec(ctx, func() error { return t.react(g, k) })
}

func (t *Table) react(g account.GuestID, k ReactionKind) error {
	p := t.player(g)
	switch {
	case p == nil || p.Seat < 0:
		return ErrNotSeated
	case (t.tour != nil || t.match != nil) && p.Status == StatusBusted:
		return ErrNotAllowedNow // who is out only watches
	case !slices.Contains(reactionKinds, k):
		return ErrInvalidReaction
	case !p.lastReaction.IsZero() && time.Since(p.lastReaction) < t.rules.ReactionInterval:
		return ErrReactionLimit
	}
	p.lastReaction = time.Now()
	for c := range t.conns {
		t.send(c, Reaction{Seat: p.Seat, Kind: k})
	}
	return nil
}
