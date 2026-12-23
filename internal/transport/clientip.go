package transport

import (
	"net/http"
	"net/netip"
	"strings"
)

// clientAddress is who the limit of public tables per address counts: the
// address in header, when the proxy in front of the server sets one, or that
// of the connection (spec 005, research P9). A missing or invalid header falls
// back to the connection, which behind a proxy is shared by everyone: the
// limit gets stricter, never looser.
//
// Never use X-Forwarded-For here: the client controls its first value.
func clientAddress(r *http.Request, header string) string {
	if header != "" {
		if a, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get(header))); err == nil {
			return limitKey(a)
		}
	}
	ap, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	return limitKey(ap.Addr())
}

// limitKey counts IPv6 by /64: one home gets that many addresses.
func limitKey(a netip.Addr) string {
	a = a.Unmap().WithZone("")
	if a.Is4() {
		return a.String()
	}
	p, err := a.Prefix(64)
	if err != nil {
		return a.String()
	}
	return p.String()
}
