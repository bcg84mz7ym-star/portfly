package main

import (
	"context"
	tea "github.com/charmbracelet/bubbletea"
	"net/netip"
	"testing"
)

func TestConfirmationPinsOneEndpoint(t *testing.T) {
	m := initial()
	m.mode = custom
	m.fields = [2]string{"homelab", "00443"}
	m.lookup = func(ctx context.Context, network, host string) ([]netip.Addr, error) {
		if network != "ip" || host != "homelab" {
			t.Fatal(network, host)
		}
		return []netip.Addr{netip.MustParseAddr("192.168.1.3"), netip.IPv6Loopback()}, nil
	}
	calls := 0
	m.dial = func(_ context.Context, p netip.AddrPort) error {
		calls++
		if p.String() != "[::1]:443" {
			t.Fatal(p)
		}
		return nil
	}
	cmd := m.key("enter")
	m.accept(cmd())
	if m.screen != "choose" || calls != 0 {
		t.Fatal(m.screen, calls)
	}
	m.key("j")
	if c := m.key("enter"); c != nil || m.screen != "confirm" || calls != 0 {
		t.Fatal(m.screen, calls)
	}
	cmd = m.key("c")
	if m.key("c") != nil {
		t.Fatal("second attempt")
	}
	m.accept(cmd())
	if m.result != "Complete" || m.results[0] != "Connected" || calls != 1 {
		t.Fatal(m.result, calls)
	}
}
func TestCancelDNSRejectsLateResult(t *testing.T) {
	m := initial()
	m.mode = custom
	m.fields = [2]string{"homelab", "80"}
	m.lookup = func(ctx context.Context, _, _ string) ([]netip.Addr, error) {
		if ctx.Err() != context.Canceled {
			t.Fatal(ctx.Err())
		}
		return []netip.Addr{netip.IPv6Loopback()}, nil
	}
	cmd := m.key("enter")
	m.key("esc")
	m.accept(cmd())
	if m.screen != "review" || m.result != "Cancelled" || m.endpoint.IsValid() {
		t.Fatal(m)
	}
}
func TestCancelDialRejectsLateResult(t *testing.T) {
	m := initial()
	m.mode = custom
	m.fields = [2]string{"127.0.0.1", "80"}
	m.dial = func(ctx context.Context, _ netip.AddrPort) error {
		if ctx.Err() != context.Canceled {
			t.Fatal(ctx.Err())
		}
		return nil
	}
	m.key("enter")
	cmd := m.key("c")
	m.key("esc")
	m.key("n")
	m.accept(cmd())
	if m.screen != "home" || m.result != "" || m.fields[0] != "" {
		t.Fatal(m)
	}
}
func TestDirectConfirmationBackSkipsOldChooser(t *testing.T) {
	m := initial()
	m.ips = []netip.Addr{netip.IPv4Unspecified(), netip.IPv6Loopback()}
	m.mode = custom
	m.fields = [2]string{"127.0.0.1", "80"}
	m.key("enter")
	m.key("esc")
	if m.screen != "home" {
		t.Fatal(m.screen)
	}
}
func TestInputShortcutsArePrintable(t *testing.T) {
	m := initial()
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("qn?")})
	if next.(model).fields[0] != "qn?" {
		t.Fatal(next)
	}
}
