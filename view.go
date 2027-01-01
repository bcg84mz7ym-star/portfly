package main

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strconv"
	"strings"
)

func (m model) style(s, code string) string {
	if m.plain {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

const (
	bold    = "1"
	grey    = "38;5;249"
	inverse = "7"
)

func (m model) field(i int, label string) string {
	s := m.fields[i]
	mark := "  "
	if i == m.focus {
		mark = "> "
		p := m.caret
		start := max(0, p-(m.w-len(label)-6))
		s = s[start:p] + "|" + s[p:]
	}
	return ansi.Truncate(mark+label+": "+s, m.w, "")
}
func wrapLines(s string, w int) []string { return strings.Split(ansi.Wrap(s, w, ""), "\n") }
func (m model) layoutFits() bool         { return m.w >= 32 && m.h >= 12 }

const confirmFooter = "c connect\nEsc back   ? help   q quit"

func (m model) header() string {
	mark, sep := "╲●╱", " · "
	if m.ascii {
		mark, sep = `\o/`, " - "
	}
	if m.w < 60 {
		mark = ""
	} else {
		mark = m.style(mark, grey) + "  "
	}
	return mark + m.style("portfly", bold) + m.style(sep+"Live TCP check", grey)
}

func (m model) endpointLine() string {
	ip := m.endpoint.String()
	if m.endpoint.Is6() {
		ip = "[" + ip + "]"
	}
	return "IP: " + ip
}
func portList(ports []uint16) string {
	items := make([]string, len(ports))
	for i, p := range ports {
		items[i] = strconv.Itoa(int(p))
	}
	return strings.Join(items, ", ")
}

func (m model) selectionLines() []string {
	return wrapLines(fmt.Sprintf("%s ports (%d): %s", modeNames[m.mode], len(m.ports), portList(m.ports)), m.w)
}
func (m model) confirmationFits() bool {
	if !m.layoutFits() || !m.endpoint.IsValid() || len(m.ports) == 0 {
		return false
	}
	rows := append(wrapLines(m.endpointLine(), m.w), m.selectionLines()...)
	for _, row := range rows {
		if ansi.StringWidth(row) > m.w {
			return false
		}
	}
	return 2+len(rows)+len(wrapLines(confirmFooter, m.w)) <= m.h
}
func (m model) View() string {
	if m.w < 1 || m.h < 1 {
		return ""
	}
	if !m.layoutFits() || (m.screen == "confirm" && !m.confirmationFits()) {
		return ansi.Truncate("Resize terminal; Esc back, Ctrl+C quits", m.w, "")
	}
	var lines []string
	add := func(s string) { lines = append(lines, wrapLines(s, m.w)...) }
	add(m.header())
	add("")
	footer := "Esc back   ? help   q quit"
	if m.endpoint.IsValid() && m.screen != "home" && m.screen != "choose" {
		add(m.style(m.endpointLine(), bold))
	}
	if m.screen == "dial" || m.screen == "review" {
		label := "Checking"
		if m.screen == "review" {
			label = m.result
		}
		add(m.style(fmt.Sprintf("%s: %d/%d completed, %d unchecked", label, m.done, len(m.ports), len(m.ports)-m.done), bold))
	}
	if m.help {
		add(m.style("KEYBOARD HELP", bold))
		switch m.screen {
		case "confirm":
			lines = append(lines, m.selectionLines()...)
			add("Close help, then press c to connect.")
		case "choose":
			add("j/k or arrows select an IP. Enter continues. Esc goes back.")
		case "dial", "resolve":
			add("Esc cancels. No application payload is sent.")
		case "review":
			add("j/k or arrows scroll. n starts over. Esc edits the selection.")
		}
		footer = "? close help   q quit"
	} else {
		switch m.screen {
		case "home":
			add(m.field(0, "Target"))
			mode := "  Mode: " + modeNames[m.mode]
			if m.focus == 2 {
				mode = m.style("> Mode: "+modeNames[m.mode], inverse)
			}
			add(mode)
			if m.mode != standard {
				add(m.field(1, "Custom ports"))
			} else {
				add("  Preset: " + portList(standardPorts[:]))
			}
			if m.err != "" {
				add(m.err)
			} else {
				add("One authorized host. Custom: comma-separated ports only.")
			}
			footer = "Tab field   Enter next   Ctrl+C quit"
			if m.focus == 2 {
				footer = "Space/Arrows change mode\nTab field   Enter next   Ctrl+C quit"
			}
		case "resolve":
			add("Resolving name. No TCP attempt yet.")
			footer = "Esc cancel   ? help   q quit"
		case "choose":
			add(fmt.Sprintf("Choose IP address (%d/%d)", m.choice+1, len(m.ips)))
			footer = "j/k select   Enter next\nEsc back   ? help   q quit"
			var ips []string
			for _, p := range m.ips {
				ips = append(ips, p.String())
			}
			lines = m.viewport(lines, footer, ips, m.choice, m.choice)
		case "confirm":
			lines = append(lines, m.selectionLines()...)
			add("Only check hosts you are authorized to test.")
			footer = confirmFooter
		case "dial", "review":

			if !m.endpoint.IsValid() {
				add("Lookup cancelled. No TCP attempt made.")
			} else if m.result == "Cancelled" {
				add("Unchecked: no completed result.")
			}
			if m.w < 60 {
				add(m.style("Timeout/refusal: not proof.\nNo payload sent.", grey))
			} else {
				add(m.style("Timeout or refusal is not proof of blocking. No payload sent.", grey))
			}
			add(m.style("PORT      OUTCOME", grey))
			footer = "j/k scroll   Esc cancel   ? help   q quit"
			if m.screen == "review" {
				footer = "j/k scroll   n new   Esc edit\n? help   q quit"
			}
			rows := make([]string, len(m.ports))
			for i, p := range m.ports {
				result := m.results[i]
				if result == "" {
					result = "Unchecked"
					if m.screen == "dial" && i == m.done {
						result = "Checking"
					}
				}
				rows[i] = fmt.Sprintf("TCP %-5d %s", p, result)
			}
			lines = m.viewport(lines, footer, rows, m.offset, -1)
		}
	}
	tail := wrapLines(footer, m.w)
	n := m.h - len(tail)
	for len(lines) < n {
		lines = append(lines, "")
	}
	for i := range tail {
		tail[i] = m.style(tail[i], grey)
	}
	return strings.Join(append(lines[:n], tail...), "\n")
}
func (m model) viewport(lines []string, footer string, rows []string, index, selected int) []string {
	room := m.h - len(lines) - len(wrapLines(footer, m.w))
	if room <= 0 || len(rows) == 0 {
		return lines
	}
	// Fill upward from the selection/offset when enough rows fit above it.
	start := min(index, len(rows)-1)
	end := start
	used := 0
	for end < len(rows) {
		prefix := ""
		if end == selected {
			prefix = "> "
		}
		n := len(wrapLines(prefix+rows[end], m.w))
		if used+n > room {
			break
		}
		used += n
		end++
	}
	for start > 0 {
		n := len(wrapLines(rows[start-1], m.w))
		if used+n > room {
			break
		}
		used += n
		start--
	}
	for j := start; j < end; j++ {
		s := rows[j]
		if j == selected {
			s = m.style("> "+s, inverse)
		}
		lines = append(lines, wrapLines(s, m.w)...)
	}
	return lines
}
