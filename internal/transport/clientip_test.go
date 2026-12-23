package transport

import (
	"net/http/httptest"
	"testing"
)

func TestClientAddress(t *testing.T) {
	tests := []struct {
		name, header, value, remote, want string
	}{
		{"connection", "", "", "203.0.113.7:5000", "203.0.113.7"},
		{"header", "True-Client-IP", "198.51.100.9", "10.0.0.1:80", "198.51.100.9"},
		{"header with spaces", "True-Client-IP", " 198.51.100.9 ", "10.0.0.1:80", "198.51.100.9"},
		{"header missing", "True-Client-IP", "", "10.0.0.1:80", "10.0.0.1"},
		{"header invalid", "True-Client-IP", "not an ip", "10.0.0.1:80", "10.0.0.1"},
		{"IPv6 counts the /64", "True-Client-IP", "2001:db8:1:2:aaaa::1", "10.0.0.1:80", "2001:db8:1:2::/64"},
		{"same /64", "True-Client-IP", "2001:db8:1:2:bbbb::2", "10.0.0.1:80", "2001:db8:1:2::/64"},
		{"IPv4 in IPv6", "", "", "[::ffff:203.0.113.7]:5000", "203.0.113.7"},
		{"IPv6 with zone", "", "", "[fe80::1%eth0]:5000", "fe80::/64"},
		{"no address", "", "", "pipe", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/api/tables", nil)
			r.RemoteAddr = tt.remote
			// The client controls the first value of this one: never trusted.
			r.Header.Set("X-Forwarded-For", "1.2.3.4")
			if tt.header == "" {
				r.Header.Set("True-Client-IP", "1.2.3.4") // not configured: ignored
			} else if tt.value != "" {
				r.Header.Set(tt.header, tt.value)
			}
			if got := clientAddress(r, tt.header); got != tt.want {
				t.Fatalf("address = %q, want %q", got, tt.want)
			}
		})
	}
}
