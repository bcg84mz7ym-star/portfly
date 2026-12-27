package main

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"testing"
)

func TestPortSelection(t *testing.T) {
	for _, tc := range []struct {
		m portMode
		s string
		p []uint16
	}{{standard, "", []uint16{22, 80, 443, 3389, 8080, 8443}}, {custom, "10443,18080,10443", []uint16{10443, 18080}}, {both, "443,10443", []uint16{22, 80, 443, 3389, 8080, 8443, 10443}}} {
		got, e := selectPorts(tc.m, tc.s)
		if e != nil || !slices.Equal(got, tc.p) {
			t.Fatal(got, e)
		}
	}
	for _, s := range []string{"", "1-2", "80,", "1,,2", "0", "65536", "+1", "80 81"} {
		if _, e := selectPorts(custom, s); e == nil {
			t.Fatal(s)
		}
	}
}
func TestInvalidSelectionDoesNotResolveOrDial(t *testing.T) {
	m := initial()
	m.mode = both
	m.fields = [2]string{"homelab", "80,100-101"}
	m.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		t.Fatal("unexpected DNS")
		return nil, nil
	}
	m.dial = func(context.Context, netip.AddrPort) error { t.Fatal("unexpected dial"); return nil }
	if m.key("enter") != nil || m.key("c") != nil || m.screen != "home" || m.err == "" {
		t.Fatal(m)
	}
}
func TestAllModesDispatchExactlyTheirPreview(t *testing.T) {
	for _, tc := range []struct {
		m    portMode
		text string
		want []uint16
	}{
		{standard, "unused", []uint16{22, 80, 443, 3389, 8080, 8443}},
		{custom, "443,80,443", []uint16{443, 80}},
		{both, "443,10443", []uint16{22, 80, 443, 3389, 8080, 8443, 10443}},
	} {
		m := initial()
		m.mode = tc.m
		m.fields = [2]string{"127.0.0.1", tc.text}
		var tried []uint16
		m.dial = func(_ context.Context, ep netip.AddrPort) error {
			if !ep.Addr().IsLoopback() {
				t.Fatal(ep)
			}
			tried = append(tried, ep.Port())
			return nil
		}
		m.key("enter")
		if !slices.Equal(m.ports, tc.want) || !m.confirmationFits() {
			t.Fatal(m.View())
		}
		for cmd := m.key("c"); cmd != nil; cmd = m.accept(cmd()) {
		}
		if !slices.Equal(tried, tc.want) || m.done != len(tc.want) || m.result != "Complete" {
			t.Fatal(tried, m.result)
		}
	}
}
func TestSequentialPinnedPortsAndCancellation(t *testing.T) {
	m := initial()
	m.mode = custom
	m.fields = [2]string{"homelab", "80,443,8080"}
	m.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.IPv6Loopback()}, nil
	}
	var tried []string
	m.dial = func(_ context.Context, ep netip.AddrPort) error { tried = append(tried, ep.String()); return nil }
	m.accept(m.key("enter")())
	m.key("j")
	m.key("enter")
	for _, s := range []string{"[::1]", "80, 443, 8080"} {
		if !strings.Contains(m.View(), s) {
			t.Fatal(m.View())
		}
	}
	if m.key("enter") != nil || len(tried) != 0 {
		t.Fatal(tried)
	}
	c := m.key("c")
	next := m.accept(c())
	if !slices.Equal(tried, []string{"[::1]:80"}) {
		t.Fatal(tried)
	}
	m.key("esc")
	m.accept(next())
	if len(tried) != 1 || m.results[0] != "Connected" || m.results[1] != "" {
		t.Fatal(tried, m.results)
	}
	if v := m.View(); !strings.Contains(v, "2 unchecked") || !strings.Contains(v, "Unchecked") {
		t.Fatal(v)
	}
}
