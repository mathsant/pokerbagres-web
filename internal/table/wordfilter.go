package table

import (
	_ "embed"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

//go:embed blocked_terms.txt
var blockedTermsFile string

// DefaultBlockedTerms returns the embedded list.
func DefaultBlockedTerms() []string {
	var out []string
	for line := range strings.Lines(blockedTermsFile) {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

// BlockedTerms finds offensive words in the names of public tables (spec 005,
// RF-018). A term only matches a whole word or the whole text, so common words
// that contain one are fine.
type BlockedTerms struct{ terms [][]string } // words of each term, normalized

// NewBlockedTerms prepares terms for Match. Terms with no letters are ignored.
func NewBlockedTerms(terms []string) BlockedTerms {
	var b BlockedTerms
	for _, t := range terms {
		if w := filterWords(t, true); len(w) > 0 {
			b.terms = append(b.terms, w)
		}
	}
	return b
}

// Match reports whether s has a blocked term.
func (b BlockedTerms) Match(s string) bool {
	// Digits are read as letters ("dr0ga") and as separators ("droga123").
	return b.match(filterWords(s, true)) || b.match(filterWords(s, false))
}

func (b BlockedTerms) match(words []string) bool {
	joined := squeeze(strings.Join(words, ""))
	spelled := spelledOut(words)
	for _, term := range b.terms {
		whole := squeeze(strings.Join(term, ""))
		if joined == whole || containsWords(words, term) {
			return true
		}
		for _, s := range spelled {
			if strings.Contains(s, whole) {
				return true
			}
		}
	}
	return false
}

func containsWords(words, term []string) bool {
	for i := 0; i+len(term) <= len(words); i++ {
		if slices.Equal(words[i:i+len(term)], term) {
			return true
		}
	}
	return false
}

// spelledOut joins the runs of single letters: "eu d r o g a" gives "droga".
func spelledOut(words []string) []string {
	var out []string
	run := ""
	for _, w := range append(slices.Clone(words), "") {
		if len([]rune(w)) == 1 {
			run += w
			continue
		}
		if len([]rune(run)) > 1 {
			out = append(out, squeeze(run))
		}
		run = ""
	}
	return out
}

var lookalikes = map[rune]rune{
	'0': 'o', '1': 'i', '3': 'e', '4': 'a', '5': 's', '7': 't', '@': 'a', '$': 's',
}

// filterWords splits s into lower-case words with no accents and no repeated
// letters. digits says whether digits stand for the letters they look like;
// otherwise they separate words.
func filterWords(s string, digits bool) []string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	stripped, _, err := transform.String(t, s)
	if err != nil {
		stripped = s
	}
	in := []rune(strings.ToLower(stripped))
	out := make([]rune, len(in))
	for i, r := range in {
		letter, similar := lookalikes[r]
		switch {
		case unicode.IsLetter(r):
			out[i] = r
		case similar && (digits || !unicode.IsDigit(r)):
			out[i] = letter
		case r == '!' && i+1 < len(in) && unicode.IsLetter(in[i+1]):
			out[i] = 'i' // inside a word; at its end it is just punctuation
		default:
			out[i] = ' '
		}
	}
	words := strings.Fields(string(out))
	for i, w := range words {
		words[i] = squeeze(w)
	}
	return words
}

// squeeze turns each run of a letter into one.
func squeeze(s string) string {
	return string(slices.Compact([]rune(s)))
}
