package account

import (
	"slices"
	"sync"
	"time"
)

// The limits live in memory: there is one process, and the network addresses
// they count must not reach the disk (spec 007, research E6).

// window allows max events per key in any span, at least gap apart.
type window struct {
	max       int
	span, gap time.Duration
	now       func() time.Time

	mu    sync.Mutex
	taken map[string][]time.Time
	swept time.Time
}

func newWindow(most int, span, gap time.Duration, now func() time.Time) *window {
	return &window{max: most, span: span, gap: gap, now: now, taken: map[string][]time.Time{}, swept: now()}
}

// take counts one event. When it is refused, wait is how long until the gap
// ends, or 0 when the window is full.
func (w *window) take(key string) (wait time.Duration, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.now()
	if now.Sub(w.swept) >= w.span {
		for k := range w.taken {
			w.recent(k, now)
		}
		w.swept = now
	}
	events := w.recent(key, now)
	if len(events) >= w.max {
		return 0, false
	}
	if n := len(events); n > 0 && now.Sub(events[n-1]) < w.gap {
		return w.gap - now.Sub(events[n-1]), false
	}
	w.taken[key] = append(events, now)
	return 0, true
}

// giveBack undoes the last take: what it was for did not happen.
func (w *window) giveBack(key string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if events := w.taken[key]; len(events) > 1 {
		w.taken[key] = events[:len(events)-1]
	} else {
		delete(w.taken, key)
	}
}

// Limiter is a window for the limits of other packages.
type Limiter struct{ w *window }

// NewLimiter allows most events per key in any span.
func NewLimiter(most int, span time.Duration, now func() time.Time) *Limiter {
	return &Limiter{newWindow(most, span, 0, now)}
}

// Take counts one event, or reports false when the key has no more.
func (l *Limiter) Take(key string) bool {
	_, ok := l.w.take(key)
	return ok
}

// GiveBack undoes the last Take of the key: what it was for did not happen.
func (l *Limiter) GiveBack(key string) { l.w.giveBack(key) }

func (w *window) full(key string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.recent(key, w.now())) >= w.max
}

// recent drops what left the window. Call it with the mutex held.
func (w *window) recent(key string, now time.Time) []time.Time {
	events := slices.DeleteFunc(w.taken[key], func(t time.Time) bool { return now.Sub(t) >= w.span })
	if len(events) == 0 {
		delete(w.taken, key)
		return nil
	}
	w.taken[key] = events
	return events
}

// forgetTries is when a count of wrong passwords with no lock is dropped.
const forgetTries = 24 * time.Hour

// throttle locks a key for a while after max failures in a row.
type throttle struct {
	max  int
	lock time.Duration
	now  func() time.Time

	mu    sync.Mutex
	tries map[string]tries
	swept time.Time
}

type tries struct {
	n    int
	last time.Time
}

func newThrottle(most int, lock time.Duration, now func() time.Time) *throttle {
	return &throttle{max: most, lock: lock, now: now, tries: map[string]tries{}, swept: now()}
}

// begin counts a try before it is checked, so many at once cannot pass the
// limit, and returns 0, or returns how long the key is still locked. A try
// that succeeds must be followed by clear.
func (h *throttle) begin(key string) (wait time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.now()
	if now.Sub(h.swept) >= time.Hour {
		for k, t := range h.tries {
			if now.Sub(t.last) >= max(forgetTries, h.lock) {
				delete(h.tries, k)
			}
		}
		h.swept = now
	}
	t := h.tries[key]
	if t.n >= h.max {
		if wait := h.lock - now.Sub(t.last); wait > 0 {
			return wait
		}
		t.n = 0
	}
	h.tries[key] = tries{n: t.n + 1, last: now}
	return 0
}

// giveBack undoes one begin: the password could not be checked.
func (h *throttle) giveBack(key string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if t := h.tries[key]; t.n > 1 {
		t.n--
		h.tries[key] = t
	} else {
		delete(h.tries, key)
	}
}

func (h *throttle) clear(key string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.tries, key)
}
