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
