package table

import (
	"context"
	"errors"
	"slices"
	"sync"
)

// memStore is an in-memory Store for unit tests. It records every saved
// snapshot and can be told to fail.
type memStore struct {
	mu     sync.Mutex
	nextID int64
	tables map[string]*Snapshot
	saves  []Snapshot
	fail   bool
}

func newMemStore() *memStore { return &memStore{tables: map[string]*Snapshot{}} }

var errStoreDown = errors.New("memstore: simulated failure")

func (m *memStore) setFail(fail bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fail = fail
}

func (m *memStore) CreateTable(_ context.Context, t NewTable) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return 0, errStoreDown
	}
	if _, ok := m.tables[t.Code]; ok {
		return 0, ErrCodeTaken
	}
	m.nextID++
	m.tables[t.Code] = &Snapshot{Table: TableRecord{
		ID: m.nextID, Code: t.Code, Name: t.Name, SmallBlind: t.SmallBlind, BigBlind: t.BigBlind,
		SeatCount: t.SeatCount, Host: t.Host, Status: TableOpen, DealerSeat: -1,
		Creator: t.Creator, Public: t.Public, CreatorAddress: t.CreatorAddress,
	}}
	return m.nextID, nil
}

func (m *memStore) SaveBetweenHands(_ context.Context, s Snapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return errStoreDown
	}
	m.saves = append(m.saves, cloneSnapshot(s))
	cur, ok := m.tables[s.Table.Code]
	if !ok {
		return errors.New("memstore: unknown table")
	}
	cur.Table = s.Table
	cur.Players = slices.Clone(s.Players)
	for _, e := range s.Ledger {
		if !slices.ContainsFunc(cur.Ledger, func(x LedgerEntry) bool { return x.Seq == e.Seq }) {
			cur.Ledger = append(cur.Ledger, e)
		}
	}
	return nil
}

func (m *memStore) LoadOpenTables(_ context.Context) ([]Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Snapshot
	for _, s := range m.tables {
		if s.Table.Status == TableOpen {
			out = append(out, cloneSnapshot(*s))
		}
	}
	slices.SortFunc(out, func(a, b Snapshot) int { return int(a.Table.ID - b.Table.ID) })
	return out, nil
}

func (m *memStore) LoadTable(_ context.Context, code string) (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.tables[code]
	if !ok {
		return Snapshot{}, ErrNotFound
	}
	return cloneSnapshot(*s), nil
}

func (m *memStore) savesCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.saves)
}

func (m *memStore) lastSave() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.saves[len(m.saves)-1]
}

func cloneSnapshot(s Snapshot) Snapshot {
	s.Players = slices.Clone(s.Players)
	s.Ledger = slices.Clone(s.Ledger)
	return s
}
