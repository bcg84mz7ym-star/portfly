package main

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestViewExactEndpoint(t *testing.T) {
	m := initial()
	m.ascii = true
	m.plain = true
	m.fields = [2]string{"2001:4860:4860::8888", "443"}
	m.mode = custom
	m.key("enter")
	for _, width := range []int{40, 80, 120} {
		m.w = width
		v := m.View()
		for _, s := range []string{"[2001:4860:4860::8888]", "Custom ports (1): 443", "c connect"} {
			if !strings.Contains(v, s) {
				t.Fatal(v)
			}
		}
		for _, line := range strings.Split(v, "\n") {
			if ansi.StringWidth(line) > width {
				t.Fatal(line)
			}
			for _, r := range line {
				if r > 127 || r == 27 {
					t.Fatal(line)
				}
			}
		}
	}
	m.screen = "review"
	m.result = "Complete"
	m.results[0] = "Timed out"
	m.done = 1
	if !strings.Contains(m.View(), "Timed out") || !strings.Contains(m.View(), "not proof of blocking") {
		t.Fatal(m.View())
	}
}
