package table

import (
	"testing"
	"time"
)

func TestRulesValidate(t *testing.T) {
	if err := DefaultRules().Validate(); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	tests := []struct {
		name   string
		change func(*Rules)
	}{
		{"turn time zero", func(r *Rules) { r.TurnTime = 0 }},
		{"reserve negative", func(r *Rules) { r.ReserveTime = -time.Second }},
		{"deal grace negative", func(r *Rules) { r.DealGrace = -1 }},
		{"fold pause zero", func(r *Rules) { r.FoldPause = 0 }},
		{"runout street pause negative", func(r *Rules) { r.RunoutStreetPause = -1 }},
		{"reaction interval zero", func(r *Rules) { r.ReactionInterval = 0 }},
		{"showdown pause zero", func(r *Rules) { r.ShowdownPause = 0 }},
		{"idle close zero", func(r *Rules) { r.IdleClose = 0 }},
		{"stack zero", func(r *Rules) { r.StartingStackBB = 0 }},
		{"min seats 1", func(r *Rules) { r.MinSeats = 1 }},
		{"max seats 10", func(r *Rules) { r.MaxSeats = 10 }},
		{"min above max", func(r *Rules) { r.MinSeats, r.MaxSeats = 5, 4 }},
		{"no blinds", func(r *Rules) { r.BlindOptions = nil }},
		{"small above big", func(r *Rules) { r.BlindOptions = []BlindLevel{{Small: 30, Big: 20}} }},
		{"small zero", func(r *Rules) { r.BlindOptions = []BlindLevel{{Small: 0, Big: 20}} }},
		{"timeouts zero", func(r *Rules) { r.TimeoutsToSitOut = 0 }},
		{"bot think min zero", func(r *Rules) { r.BotThinkMin = 0 }},
		{"bot think min above max", func(r *Rules) { r.BotThinkMin, r.BotThinkMax = 3*time.Second, 2*time.Second }},
		{"bot think max not below turn time", func(r *Rules) { r.BotThinkMax = r.TurnTime }},
		{"bot stack zero", func(r *Rules) { r.BotStackBB = 0 }},
		{"fewer bot names than seats", func(r *Rules) { r.BotNames = r.BotNames[:r.MaxSeats-1] }},
		{"bot name too long", func(r *Rules) { r.BotNames = append(r.BotNames, "Tucunaréaçuzão") }},
		{"bot names with the same key", func(r *Rules) { r.BotNames = append(r.BotNames, "TRAIRA") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := DefaultRules()
			tt.change(&r)
			if err := r.Validate(); err == nil {
				t.Fatal("Validate accepted invalid rules")
			}
		})
	}
}

func TestStartingStack(t *testing.T) {
	if got := DefaultRules().StartingStack(50); got != 5000 {
		t.Fatalf("StartingStack(50) = %d, want 5000", got)
	}
}

func TestBotStack(t *testing.T) {
	if got := DefaultRules().BotStack(50); got != 5000 {
		t.Fatalf("BotStack(50) = %d, want 5000", got)
	}
}
