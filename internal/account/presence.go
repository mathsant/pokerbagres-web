package account

import (
	"sync"

	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// Presence knows which accounts have a page of the site connected, and wakes
// those pages when something of the account changes. It is safe for concurrent
// use.
type Presence struct {
	mu       sync.Mutex
	watchers map[wallet.AccountID]map[*watcher]struct{}
	onChange []func(id wallet.AccountID)
}

type watcher struct{ changed chan struct{} }

// NewPresence returns a Presence with nobody connected.
func NewPresence() *Presence {
	return &Presence{watchers: map[wallet.AccountID]map[*watcher]struct{}{}}
}

// OnChange calls f after an account connects its first page or loses the last
// one. f must ask Connected which it was: another change may have come since.
// Call it before Watch.
func (p *Presence) OnChange(f func(id wallet.AccountID)) { p.onChange = append(p.onChange, f) }

// Watch reports that a page of the account is connected, until stop is called.
// changed receives something after each Notify.
func (p *Presence) Watch(id wallet.AccountID) (changed <-chan struct{}, stop func()) {
	w := &watcher{changed: make(chan struct{}, 1)}
	p.mu.Lock()
	first := len(p.watchers[id]) == 0
	if first {
		p.watchers[id] = map[*watcher]struct{}{}
	}
	p.watchers[id][w] = struct{}{}
	p.mu.Unlock()
	if first {
		p.tell(id)
	}
	return w.changed, func() {
		p.mu.Lock()
		delete(p.watchers[id], w)
		last := len(p.watchers[id]) == 0
		if last {
			delete(p.watchers, id)
		}
		p.mu.Unlock()
		if last {
			p.tell(id)
		}
	}
}

func (p *Presence) tell(id wallet.AccountID) {
	for _, f := range p.onChange {
		f(id)
	}
}

// Connected reports whether some page of the account is open.
func (p *Presence) Connected(id wallet.AccountID) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.watchers[id]) > 0
}

// Notify wakes the pages of these accounts. A page that did not read the last
// signal yet needs no other one.
func (p *Presence) Notify(ids []wallet.AccountID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, id := range ids {
		for w := range p.watchers[id] {
			select {
			case w.changed <- struct{}{}:
			default:
			}
		}
	}
}
