package main

import (
	"context"
	"errors"
	"net"
	"net/netip"
)

func candidates(ips []netip.Addr) []netip.Addr {
	var out []netip.Addr
	seen := map[netip.Addr]bool{}
	for _, p := range ips {
		p = p.Unmap()
		if eligible(p) && !seen[p] {
			out = append(out, p)
			seen[p] = true
		}
	}
	return out
}
func dialOnce(ctx context.Context, p netip.AddrPort) error {
	d := net.Dialer{}
	network := "tcp6"
	if p.Addr().Is4() {
		network = "tcp4"
	}
	c, e := d.DialContext(ctx, network, p.String())
	if e != nil {
		return e
	}
	_ = c.Close()
	return nil
}
func outcome(e error) string {
	var n net.Error
	switch {
	case e == nil:
		return "Connected"
	case errors.Is(e, context.Canceled):
		return "Cancelled"
	case errors.Is(e, context.DeadlineExceeded), errors.As(e, &n) && n.Timeout():
		return "Timed out"
	case connectionRefused(e):
		return "Refused"
	default:
		return "Error"
	}
}
