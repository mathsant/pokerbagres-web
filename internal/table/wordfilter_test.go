package table

import "testing"

func TestBlockedTerms(t *testing.T) {
	b := NewBlockedTerms([]string{"droga", "cão sarnento", "cu"})
	tests := []struct {
		text string
		want bool
	}{
		{"droga", true},
		{"DROGA", true},
		{"Drógà", true},
		{"drooogaa", true},
		{"dr0g4", true},
		{"dr0g@", true},
		{"d r o g a", true},
		{"d.r.o.g.a", true},
		{"d-r_o*g a", true},
		{"que droga", true},
		{"eu d r o g a", true},
		{"_droga_", true},
		{"dro ga", true}, // the whole text, without the separators
		{"cao sarnento", true},
		{"caosarnento", true},
		{"o cão sarnento", true},
		{"cu", true},
		// Common words that contain a term are fine (RF-019).
		{"drogaria", false},
		{"Cuca", false},
		{"cuidado", false},
		{"Escudo", false},
		{"cão", false},
		{"Matheus", false},
		{"Zé 10", false},
		{"", false},
		{"🐟", false},
	}
	for _, tt := range tests {
		if got := b.Match(tt.text); got != tt.want {
			t.Errorf("Match(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}

// The embedded list must not refuse the names the game itself uses, nor
// everyday nicknames.
func TestDefaultBlockedTerms(t *testing.T) {
	b := NewBlockedTerms(DefaultBlockedTerms())
	if len(DefaultBlockedTerms()) == 0 {
		t.Fatal("empty default list")
	}
	fine := append([]string{
		"Matheus", "Ana", "Bia", "Caio", "Duda", "Cuca", "Pintado", "Piaba", "Mesa de terça",
		"Sexta sem lei", "Mesa do Pescador", "Os Reis do Blefe", "Computador", "Paulo", "Peixe",
	}, DefaultRules().BotNames...)
	for _, s := range fine {
		if b.Match(s) {
			t.Errorf("%q refused by the default list", s)
		}
	}
	for _, term := range DefaultBlockedTerms() {
		if !b.Match(term) {
			t.Errorf("term %q does not match itself", term)
		}
	}
}
