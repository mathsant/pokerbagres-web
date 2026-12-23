package account

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)}
}

func TestWindow(t *testing.T) {
	c := newFakeClock()
	w := newWindow(3, time.Hour, time.Minute, c.now)
	take := func(key string, want time.Duration, ok bool) {
		t.Helper()
		if wait, got := w.take(key); got != ok || wait != want {
			t.Fatalf("take = %v, %v; want %v, %v", wait, got, want, ok)
		}
	}
	take("a", 0, true)
	take("b", 0, true)
	c.t = c.t.Add(20 * time.Second)
	take("a", 40*time.Second, false)
	c.t = c.t.Add(40 * time.Second)
	take("a", 0, true)
	w.giveBack("a") // the email could not be sent
	take("a", 0, true)
	c.t = c.t.Add(time.Minute)
	take("a", 0, true)
	if !w.full("a") || w.full("b") {
		t.Fatal("wrong count")
	}
	c.t = c.t.Add(time.Minute)
	take("a", 0, false) // the limit, not the interval
	c.t = c.t.Add(58 * time.Minute)
	take("a", 0, true) // the first one left the window
	c.t = c.t.Add(2 * time.Hour)
	take("c", 0, true)
	if len(w.taken) != 1 {
		t.Fatalf("%d keys kept", len(w.taken))
	}
}

func TestThrottle(t *testing.T) {
	c := newFakeClock()
	th := newThrottle(5, 15*time.Minute, c.now)
	for i := range 5 {
		if wait := th.begin("a"); wait != 0 {
			t.Fatalf("try %d waits %v", i, wait)
		}
	}
	if wait := th.begin("a"); wait != 15*time.Minute {
		t.Fatalf("sixth waits %v", wait)
	}
	if th.begin("b") != 0 {
		t.Fatal("another email is locked")
	}
	c.t = c.t.Add(14 * time.Minute)
	if wait := th.begin("a"); wait != time.Minute {
		t.Fatalf("after 14 min waits %v", wait)
	}
	c.t = c.t.Add(time.Minute)
	for range 4 { // starts from zero
		if th.begin("a") != 0 {
			t.Fatal("still locked")
		}
	}
	th.clear("a")
	for range 5 {
		if th.begin("a") != 0 {
			t.Fatal("a success did not clear the count")
		}
	}
	th.clear("a")
	th.begin("a")
	th.giveBack("a")
	if len(th.tries) != 1 { // b
		t.Fatalf("%d keys kept", len(th.tries))
	}
	c.t = c.t.Add(25 * time.Hour)
	th.begin("c")
	if len(th.tries) != 1 {
		t.Fatalf("%d old keys kept", len(th.tries))
	}
}

func TestThrottleAtOnce(t *testing.T) {
	th := newThrottle(5, time.Minute, newFakeClock().now)
	var passed atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if th.begin("a") == 0 {
				passed.Add(1)
			}
		})
	}
	wg.Wait()
	if passed.Load() != 5 {
		t.Fatalf("%d guesses at once", passed.Load())
	}
}
