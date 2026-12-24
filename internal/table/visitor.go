package table

import (
	"context"
	"strconv"
	"strings"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// accountPrefix marks the id of an account at a wallet table. Like "bot:", it
// has a ':', which no guest cookie can carry (research W1).
const accountPrefix = "acct:"

// AccountPlayer is the id under which an account sits at wallet tables, the
// same in every browser.
func AccountPlayer(id wallet.AccountID) account.GuestID {
	return account.GuestID(accountPrefix + strconv.FormatInt(int64(id), 10))
}

// accountOf is the inverse of AccountPlayer; ok is false for guests and bots.
func accountOf(g account.GuestID) (id wallet.AccountID, ok bool) {
	s, ok := strings.CutPrefix(string(g), accountPrefix)
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	return wallet.AccountID(n), err == nil && n > 0
}

// Visitor is who makes a request: a browser, perhaps with an account open.
type Visitor struct {
	Guest   account.GuestID
	Account wallet.AccountID
}

// WhoIs returns the id by which this table knows v: the account at wallet
// tables and tournaments, "" without one, and the browser at the others. It only reads what
// never changes, so any goroutine may call it.
func (t *Table) WhoIs(v Visitor) account.GuestID {
	if !t.forAccounts() {
		return v.Guest
	}
	if v.Account == 0 {
		return ""
	}
	return AccountPlayer(v.Account)
}

// Wallet reports whether the table is played with wallet chips.
func (t *Table) Wallet() bool { return t.wallet }

// ForAccounts reports whether people sit with their accounts, not with their
// browsers: at wallet tables and tournaments.
func (t *Table) ForAccounts() bool { return t.forAccounts() }

func (t *Table) forAccounts() bool { return t.wallet || t.tour != nil }

// CheckOtherSeat returns SeatedElsewhereError when v is at another public
// table under their other identity: browser and account are one person
// (spec 006, RF-031).
func (r *Registry) CheckOtherSeat(t *Table, v Visitor) error {
	if !t.public {
		return nil
	}
	other := v.Guest
	if !t.wallet {
		if v.Account == 0 {
			return nil
		}
		other = AccountPlayer(v.Account)
	}
	return r.index.publicSeat(other, t.code)
}

// ForgetAccount takes the nickname of a deleted account out of the tables
// that are running. The stored rows are already erased.
func (r *Registry) ForgetAccount(ctx context.Context, id wallet.AccountID) {
	r.mu.Lock()
	var tables []*Table
	for _, t := range r.tables {
		if t.forAccounts() {
			tables = append(tables, t)
		}
	}
	r.mu.Unlock()
	for _, t := range tables {
		_ = t.exec(ctx, func() error { // a closed table has nothing to forget
			if p := t.player(AccountPlayer(id)); p != nil {
				p.Nickname, p.NicknameKey, p.anonymized = "-", "-", true
				t.changed()
			}
			return nil
		})
	}
}
