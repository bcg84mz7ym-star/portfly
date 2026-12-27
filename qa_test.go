package main

import (
	"context"
	"errors"
	tea "github.com/charmbracelet/bubbletea"
	"net/netip"
	"strings"
	"testing"
)

func TestDialRequiresDistinctVisibleConfirmation(t *testing.T) {
	m := initial()
	m.mode = custom
	m.fields = [2]string{"127.0.0.1", "80"}
	calls := 0
	m.dial = func(_ context.Context, _ netip.AddrPort) error { calls++; return nil }
	m.key("enter")
	if cmd := m.key("enter"); cmd != nil {
		t.Fatal("queued Enter authorized a dial")
	}
	for _, size := range [][2]int{{0, 0}, {31, 24}, {80, 11}} {
		m.w, m.h = size[0], size[1]
		if m.key("c") != nil || m.screen != "confirm" {
			t.Fatalf("hidden endpoint could be dialed at %v", size)
		}
	}
	m.w, m.h = 80, 24
	if !strings.Contains(m.View(), "IP: 127.0.0.1") {
		t.Fatal(m.View())
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}, Paste: true}); cmd != nil {
		t.Fatal("paste authorized a dial")
	}
	cmd := m.key("c")
	if cmd == nil || m.key("c") != nil {
		t.Fatal("expected exactly one dial command")
	}
	m.accept(cmd())
	if calls != 1 {
		t.Fatal(calls)
	}
}

func TestLookupFailureExitsHelp(t *testing.T) {
	for _, lookupErr := range []error{errors.New("no name"), nil} {
		m := initial()
		m.mode = custom
		m.fields = [2]string{"homelab", "80"}
		m.lookup = func(context.Context, string, string) ([]netip.Addr, error) { return nil, lookupErr }
		cmd := m.key("enter")
		m.key("?")
		m.accept(cmd())
		if m.screen != "home" || m.help || m.err == "" || !strings.Contains(m.View(), m.err) {
			t.Fatalf("error not shown: %q", m.View())
		}
	}
}
