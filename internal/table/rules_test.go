package table

import (
	"testing"
	"time"
)

func TestRulesValidate(t *testing.T) {
	def := DefaultRules()
	if err := def.Validate(); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	if def.PublicTables {
		t.Fatal("public tables are on by default")
	}
	if def.PublicTablesPerGuest != 1 || def.PublicTablesPerAddress != 5 ||
		def.PublicAbsenceLimit != 5*time.Minute || def.PublicIdleClose != 5*time.Minute {
		t.Fatalf("public defaults = %+v", def)
	}
	if def.Accounts || def.WalletBuyInMinBB != 40 || def.WalletBuyInMaxBB != 100 ||
		def.WalletReturnWindow != 30*time.Minute || def.WalletAbsenceLimit != 30*time.Minute {
		t.Fatalf("wallet defaults = %+v", def)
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
		{"match level time zero", func(r *Rules) { r.MatchLevelTime = 0 }},
		{"match start delay zero", func(r *Rules) { r.MatchStartDelay = 0 }},
		{"match away time zero", func(r *Rules) { r.MatchAwayTime = 0 }},
		{"match scale empty", func(r *Rules) { r.MatchLevels = [][]BlindLevel{{}} }},
		{"match scale going down", func(r *Rules) { r.MatchLevels = [][]BlindLevel{{{20, 40}, {10, 20}}} }},
		{"timeouts zero", func(r *Rules) { r.TimeoutsToSitOut = 0 }},
		{"bot think min zero", func(r *Rules) { r.BotThinkMin = 0 }},
		{"bot think min above max", func(r *Rules) { r.BotThinkMin, r.BotThinkMax = 3*time.Second, 2*time.Second }},
		{"bot think max not below turn time", func(r *Rules) { r.BotThinkMax = r.TurnTime }},
		{"bot stack zero", func(r *Rules) { r.BotStackBB = 0 }},
		{"fewer bot names than seats", func(r *Rules) { r.BotNames = r.BotNames[:r.MaxSeats-1] }},
		{"bot name too long", func(r *Rules) { r.BotNames = append(r.BotNames, "Tucunaréaçuzão") }},
		{"public tables per guest zero", func(r *Rules) { r.PublicTablesPerGuest = 0 }},
		{"public tables per address zero", func(r *Rules) { r.PublicTablesPerAddress = 0 }},
		{"private tables per address zero", func(r *Rules) { r.PrivateTablesPerAddress = 0 }},
		{"public absence limit zero", func(r *Rules) { r.PublicAbsenceLimit = 0 }},
		{"public idle close zero", func(r *Rules) { r.PublicIdleClose = 0 }},
		{"wallet minimum zero", func(r *Rules) { r.WalletBuyInMinBB = 0 }},
		{"wallet maximum below minimum", func(r *Rules) { r.WalletBuyInMaxBB = 39 }},
		{"wallet return window zero", func(r *Rules) { r.WalletReturnWindow = 0 }},
		{"wallet absence limit zero", func(r *Rules) { r.WalletAbsenceLimit = 0 }},
		{"blocked term with no letters", func(r *Rules) { r.BlockedTerms = []string{"ok", " - "} }},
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
