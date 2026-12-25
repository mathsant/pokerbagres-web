// Package tabletest has test helpers for packages that use internal/table.
package tabletest

import (
	"context"
	"slices"
	"sync"

	"github.com/mathsant/pokerbagres-web/internal/table"
)

// MemStore is an in-memory table.Store for tests of other packages.
type MemStore struct {
	mu     sync.Mutex
	nextID int64
	tables map[string]*table.Snapshot
}

// NewMemStore returns an empty store.
func NewMemStore() *MemStore { return &MemStore{tables: map[string]*table.Snapshot{}} }

func (m *MemStore) CreateTable(_ context.Context, t table.NewTable) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tables[t.Code]; ok {
		return 0, table.ErrCodeTaken
	}
	m.nextID++
	m.tables[t.Code] = &table.Snapshot{Table: table.TableRecord{
		ID: m.nextID, Code: t.Code, Name: t.Name, SmallBlind: t.SmallBlind, BigBlind: t.BigBlind,
		SeatCount: t.SeatCount, Host: t.Host, Status: table.TableOpen, DealerSeat: -1,
		Creator: t.Creator, Public: t.Public, CreatorAddress: t.CreatorAddress, Wallet: t.Wallet, NoRebuy: t.NoRebuy,
	}}
	return m.nextID, nil
}

func (m *MemStore) SaveBetweenHands(_ context.Context, s table.Snapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur := m.tables[s.Table.Code]
	cur.Table, cur.Tournament, cur.Night, cur.Match = s.Table, s.Tournament, s.Night, s.Match
	cur.Players = slices.Clone(s.Players)
	for _, e := range s.Ledger {
		if !slices.ContainsFunc(cur.Ledger, func(x table.LedgerEntry) bool { return x.Seq == e.Seq }) {
			cur.Ledger = append(cur.Ledger, e)
		}
	}
	return nil
}

func (m *MemStore) LoadOpenTables(context.Context) ([]table.Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []table.Snapshot
	for _, s := range m.tables {
		if s.Table.Status == table.TableOpen {
			out = append(out, clone(*s))
		}
	}
	return out, nil
}

func (m *MemStore) LoadTable(_ context.Context, code string) (table.Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.tables[code]
	if !ok {
		return table.Snapshot{}, table.ErrNotFound
	}
	return clone(*s), nil
}

func clone(s table.Snapshot) table.Snapshot {
	s.Players = slices.Clone(s.Players)
	s.Ledger = slices.Clone(s.Ledger)
	return s
}
