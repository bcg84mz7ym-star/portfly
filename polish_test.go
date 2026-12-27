package main

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestPolishedHeader(t *testing.T) {
	m := initial()
	m.plain = true
	m.ascii = true
	if v := m.View(); !strings.Contains(v, `\o/`) || strings.Contains(v, "\x1b") {
		t.Fatal(v)
	}
	m.ascii = false
	if !strings.Contains(m.View(), "╲●╱") {
		t.Fatal(m.View())
	}
	m.w = 40
	v := m.View()
	if strings.Contains(v, "╲●╱") {
		t.Fatal(v)
	}
}
func TestProgressAndFooterStayVisibleWithHelp(t *testing.T) {
	m := initial()
	m.fields[0] = "127.0.0.1"
	m.key("enter")
	m.screen = "dial"
	m.help = true
	for _, w := range []int{32, 40, 80, 120} {
		m.w = w
		m.h = 12
		v := ansi.Strip(m.View())
		lines := strings.Split(v, "\n")
		if !strings.Contains(v, "0/6 completed") || !strings.Contains(v, "IP: 127.0.0.1") || !strings.Contains(lines[len(lines)-1], "q quit") || len(lines) != m.h {
			t.Fatal(v)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > w {
				t.Fatal(line)
			}
		}
	}
}
