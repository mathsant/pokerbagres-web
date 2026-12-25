package table

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

// Errors of public tables (spec 005).
var (
	ErrPublicDisabled    = errors.New("table: public tables are off")
	ErrGuestTableLimit   = errors.New("table: guest has too many open public tables")
	ErrAddressTableLimit = errors.New("table: address has too many open public tables")
	ErrBlockedName       = errors.New("table: name not allowed")
	ErrBlockedNickname   = errors.New("table: nickname not allowed")
)

// SeatedElsewhereError refuses a seat to someone who already has one, or
// waits for one, at another public table, or another wallet table.
type SeatedElsewhereError struct{ Code, Name string }

func (e SeatedElsewhereError) Error() string {
	return fmt.Sprintf("table: already at table %s", e.Code)
}

// Listing is one row of the list of open public tables. It carries no
// nickname, guest id or card.
type Listing struct {
	Code       string
	Name       string
	SmallBlind int64
	BigBlind   int64
	SeatCount  int
	People     int // seated, connected or not
	Bots       int
	Wallet     bool // played with wallet chips, by accounts only
	CanSit     bool // a seat is free, or a bot can give one up
	NoRebuy    bool
	// MatchStarted: at a table without rebuy, no one enters any more.
	MatchStarted bool

	id int64 // newer tables have higher ids
}

// publicIndex is what spans the public tables of this process: the limits of
// open tables, where each person sits, and the list (spec 005, research P1 and
// P2). Tables call it from their goroutines, so its methods never call a table.
type publicIndex struct {
	mu        sync.Mutex
	byCreator map[account.GuestID]int
	byAddress map[string]int
	seatOf    map[account.GuestID]seatClaim
	listings  map[string]Listing
}

func newPublicIndex() *publicIndex {
	return &publicIndex{
		byCreator: map[account.GuestID]int{},
		byAddress: map[string]int{},
		seatOf:    map[account.GuestID]seatClaim{},
		listings:  map[string]Listing{},
	}
}

// reserve counts one more open table, or refuses it. Checking and counting
// under one lock keeps simultaneous requests within the limits.
func (x *publicIndex) reserve(creator account.GuestID, address string, r Rules) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	switch {
	case x.byCreator[creator] >= r.PublicTablesPerGuest:
		return ErrGuestTableLimit
	case address != "" && x.byAddress[address] >= r.PublicTablesPerAddress:
		return ErrAddressTableLimit
	}
	x.count(creator, address, 1)
	return nil
}

// add counts a table loaded from the store, whatever the limits are now.
func (x *publicIndex) add(creator account.GuestID, address string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.count(creator, address, 1)
}

// release gives back what reserve or add counted.
func (x *publicIndex) release(creator account.GuestID, address string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.count(creator, address, -1)
}

func (x *publicIndex) count(creator account.GuestID, address string, n int) {
	if x.byCreator[creator] += n; x.byCreator[creator] <= 0 {
		delete(x.byCreator, creator)
	}
	if address == "" {
		return
	}
	if x.byAddress[address] += n; x.byAddress[address] <= 0 {
		delete(x.byAddress, address)
	}
}

// seatClaim is the table where someone sits, or waits.
type seatClaim struct {
	SeatedElsewhereError
	public bool
}

// claimSeat makes the table code the only one of g, among public tables for a
// guest and among wallet tables for an account.
func (x *publicIndex) claimSeat(g account.GuestID, code, name string, public bool) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	if at, ok := x.seatOf[g]; ok && at.Code != code {
		return at.SeatedElsewhereError
	}
	x.seatOf[g] = seatClaim{SeatedElsewhereError{Code: code, Name: name}, public}
	return nil
}

// publicSeat returns SeatedElsewhereError when g is at a public table other
// than code.
func (x *publicIndex) publicSeat(g account.GuestID, code string) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	if at, ok := x.seatOf[g]; ok && at.public && at.Code != code {
		return at.SeatedElsewhereError
	}
	return nil
}

// freeSeat undoes claimSeat, unless g has moved to another table.
func (x *publicIndex) freeSeat(g account.GuestID, code string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.seatOf[g].Code == code {
		delete(x.seatOf, g)
	}
}

// setListing updates the row of a table; nil takes it off the list.
func (x *publicIndex) setListing(code string, l *Listing) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if l == nil {
		delete(x.listings, code)
		return
	}
	x.listings[code] = *l
}

// list returns the rows in the order of RF-013: tables where one can sit
// first, then more people, then newer.
func (x *publicIndex) list() []Listing {
	x.mu.Lock()
	out := make([]Listing, 0, len(x.listings))
	for _, l := range x.listings {
		out = append(out, l)
	}
	x.mu.Unlock()
	slices.SortFunc(out, func(a, b Listing) int {
		if a.CanSit != b.CanSit {
			if a.CanSit {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(b.People, a.People), cmp.Compare(b.id, a.id))
	})
	return out
}
