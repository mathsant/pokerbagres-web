package account

import (
	"errors"
	"testing"
	"time"
)

func TestSeal(t *testing.T) {
	now, secret := time.Unix(1000, 0), []byte("secret")
	s, err := Seal("login", Attempt{State: "abc"}, now.Add(time.Minute), secret)
	if err != nil {
		t.Fatal(err)
	}
	var a Attempt
	if err := Open("login", s, &a, now, secret); err != nil || a.State != "abc" {
		t.Fatalf("open = %+v, %v", a, err)
	}
	guest := Sign("guest", secret)
	for name, open := range map[string]func() error{
		"another purpose": func() error { return Open("signup", s, &a, now, secret) },
		"another secret":  func() error { return Open("login", s, &a, now, []byte("x")) },
		"expired":         func() error { return Open("login", s, &a, now.Add(time.Minute), secret) },
		"changed":         func() error { return Open("login", "x"+s, &a, now, secret) },
		"guest cookie":    func() error { return Open("login", guest, &a, now, secret) },
		"empty":           func() error { return Open("login", "", &a, now, secret) },
	} {
		if err := open(); !errors.Is(err, ErrInvalidSeal) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Verify(s, secret); err == nil {
		t.Error("a sealed value passes for a guest cookie")
	}
}
