package table

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const maxNicknameRunes = 12

// NormalizeNickname trims s and checks its length. key is the form used to
// compare nicknames: no case, no accents, same for composed and decomposed
// text (R10).
func NormalizeNickname(s string) (nickname, key string, err error) {
	nickname = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(nickname); n == 0 || n > maxNicknameRunes {
		return "", "", ErrInvalidNickname
	}
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	stripped, _, err := transform.String(t, nickname)
	if err != nil {
		return "", "", ErrInvalidNickname
	}
	return nickname, strings.ToLower(stripped), nil
}

// AccountNickname checks the nickname of an account. It shows at any table,
// so the blocked terms always count.
func (r Rules) AccountNickname(s string) (nick, key string, err error) {
	nick, key, err = NormalizeNickname(s)
	if err == nil && NewBlockedTerms(r.BlockedTerms).Match(nick) {
		err = ErrBlockedNickname
	}
	return nick, key, err
}
