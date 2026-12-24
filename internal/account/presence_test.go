package account

import (
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

func TestPresence(t *testing.T) {
	p := NewPresence()
	var seen []bool
	p.OnChange(func(id wallet.AccountID) { seen = append(seen, p.Connected(id)) })

	one, stopOne := p.Watch(1)
	two, stopTwo := p.Watch(1)
	other, stopOther := p.Watch(2)
	defer stopOther()
	p.Notify([]wallet.AccountID{1, 3})
	p.Notify([]wallet.AccountID{1}) // does not block with the first one unread
	for i, c := range []<-chan struct{}{one, two} {
		select {
		case <-c:
		default:
			t.Errorf("page %d was not woken", i)
		}
	}
	select {
	case <-other:
		t.Error("the page of another account was woken")
	default:
	}

	stopOne()
	if !p.Connected(1) {
		t.Error("gone with a page still open")
	}
	stopTwo()
	if p.Connected(1) || !p.Connected(2) || p.Connected(3) {
		t.Error("wrong accounts connected")
	}
	if want := []bool{true, true, false}; !slices.Equal(seen, want) {
		t.Errorf("changes = %v, want %v", seen, want)
	}
}
