package main

import (
	"context"
	tea "github.com/charmbracelet/bubbletea"
	"net"
	"net/netip"
	"os"
	"time"
)

type model struct {
	screen                     string
	w, h, focus, caret, choice int
	fields                     [2]string
	err, result                string
	help, plain, ascii         bool
	mode                       portMode
	ports                      []uint16
	results                    []string
	done, offset               int
	ips                        []netip.Addr
	endpoint                   netip.Addr
	gen                        uint64
	cancel                     context.CancelFunc
	lookup                     func(context.Context, string, string) ([]netip.Addr, error)
	dial                       func(context.Context, netip.AddrPort) error
}
type reply struct {
	gen uint64
	ips []netip.Addr
	err error
}

func initial() model {
	_, plain := os.LookupEnv("NO_COLOR")
	l := os.Getenv("LC_ALL")
	if l == "" {
		l = os.Getenv("LC_CTYPE")
	}
	if l == "" {
		l = os.Getenv("LANG")
	}
	return model{screen: "home", w: 80, h: 24, plain: plain || os.Getenv("TERM") == "dumb", ascii: os.Getenv("PORTFLY_ASCII") == "1" || l == "C" || l == "POSIX", lookup: net.DefaultResolver.LookupNetIP, dial: dialOnce}
}
func (m model) Init() tea.Cmd { return nil }
func (m *model) stop() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.gen++
}
func (m *model) begin(s string) context.Context {
	m.stop()
	ctx, c := context.WithTimeout(context.Background(), 5*time.Second)
	m.cancel = c
	m.screen = s
	return ctx
}
func (m *model) validate() tea.Cmd {
	host, e := parseHost(m.fields[0])
	if e != nil {
		m.err = e.Error()
		return nil
	}
	ports, e := selectPorts(m.mode, m.fields[1])
	if e != nil {
		m.err = e.Error()
		return nil
	}
	m.err = ""
	m.ports = ports
	m.results = make([]string, len(ports))
	m.done, m.offset = 0, 0
	m.ips = nil
	m.result = ""
	m.endpoint = netip.Addr{}
	if ip, e := netip.ParseAddr(host); e == nil {
		m.pin(ip.Unmap())
		return nil
	}
	ctx := m.begin("resolve")
	lookup, g := m.lookup, m.gen
	return func() tea.Msg { ips, e := lookup(ctx, "ip", host); return reply{g, ips, e} }
}
func (m *model) pin(ip netip.Addr) { m.endpoint = ip; m.screen = "confirm" }
func (m *model) nextDial() tea.Cmd {
	ctx := m.begin("dial")
	dial, ep, g := m.dial, netip.AddrPortFrom(m.endpoint, m.ports[m.done]), m.gen
	return func() tea.Msg {
		if e := ctx.Err(); e != nil {
			return reply{gen: g, err: e}
		}
		return reply{gen: g, err: dial(ctx, ep)}
	}
}
func (m *model) accept(msg tea.Msg) tea.Cmd {
	r, ok := msg.(reply)
	if !ok || r.gen != m.gen {
		return nil
	}
	switch m.screen {
	case "resolve":
		m.stop()
		m.help = false
		m.ips = candidates(r.ips)
		m.choice = 0
		if r.err != nil {
			m.screen = "home"
			m.err = "Name lookup failed: " + outcome(r.err) + ". Check Target; no TCP attempt made."
		} else if len(m.ips) == 0 {
			m.screen = "home"
			m.err = "No eligible addresses returned; no TCP attempt made."
		} else if len(m.ips) == 1 {
			m.pin(m.ips[0])
		} else {
			m.screen = "choose"
		}
	case "dial":
		m.stop()
		m.help = false
		m.results[m.done] = outcome(r.err)
		m.done++
		if m.done < len(m.ports) {
			return m.nextDial()
		}
		m.result = "Complete"
		m.screen = "review"
	}
	return nil
}
func (m *model) key(s string) tea.Cmd {
	if s == "ctrl+c" || (s == "q" && (m.screen != "home" || m.focus == 2)) {
		m.stop()
		return tea.Quit
	}
	if !m.layoutFits() && s != "esc" {
		return nil
	}
	if m.screen == "home" {
		switch s {
		case "enter":
			return m.validate()
		case "tab", "shift+tab":
			step := 1
			if s == "shift+tab" {
				step = 2
			}
			for {
				m.focus = (m.focus + 3 - step) % 3
				if m.focus != 1 || m.mode != standard {
					break
				}
			}
			if m.focus < 2 {
				m.caret = len(m.fields[m.focus])
			}
		case "left", "right", " ", "space":
			if m.focus == 2 {
				step := portMode(1)
				if s == "left" {
					step = 2
				}
				m.mode = (m.mode + step) % 3
			}
		}
		return nil
	}
	if s == "?" {
		m.help = !m.help
		return nil
	}
	if s == "esc" {
		if m.screen == "dial" || m.screen == "resolve" {
			m.stop()
			m.screen = "review"
			m.result = "Cancelled"
			m.help = false
			return nil
		}
		if m.help {
			m.help = false
			return nil
		}
		if m.screen == "confirm" && len(m.ips) > 1 {
			m.screen = "choose"
		} else {
			m.screen = "home"
		}
		return nil
	}
	if m.help {
		return nil
	}
	switch m.screen {
	case "choose":
		switch s {
		case "up", "k":
			m.choice = max(0, m.choice-1)
		case "down", "j":
			m.choice = min(len(m.ips)-1, m.choice+1)
		case "enter":
			m.pin(m.ips[m.choice])
		}
	case "confirm":
		if s == "c" && m.confirmationFits() {
			return m.nextDial()
		}
	case "dial", "review":
		if s == "j" || s == "down" {
			m.offset = min(max(0, len(m.ports)-1), m.offset+1)
		}
		if s == "k" || s == "up" {
			m.offset = max(0, m.offset-1)
		}
		if s == "n" && m.screen == "review" {
			n := initial()
			n.gen = m.gen + 1
			n.w, n.h = m.w, m.h
			n.lookup, n.dial = m.lookup, m.dial
			*m = n
		}
	}
	return nil
}
func (m *model) edit(k tea.KeyMsg) {
	v := m.fields[m.focus]
	i := m.caret
	switch k.Type {
	case tea.KeyHome, tea.KeyCtrlA:
		i = 0
	case tea.KeyEnd, tea.KeyCtrlE:
		i = len(v)
	case tea.KeyLeft:
		i = max(0, i-1)
	case tea.KeyRight:
		i = min(len(v), i+1)
	case tea.KeyCtrlU:
		v = ""
		i = 0
	case tea.KeyBackspace:
		if i > 0 {
			v = v[:i-1] + v[i:]
			i--
		}
	case tea.KeyDelete:
		if i < len(v) {
			v = v[:i] + v[i+1:]
		}
	case tea.KeyRunes, tea.KeySpace:
		for _, r := range k.Runes {
			if (r < 32 || r > 126) && k.Paste {
				r = '?'
			}
			if r >= 32 && r <= 126 {
				v = v[:i] + string(r) + v[i:]
				i++
			}
		}
	}
	m.fields[m.focus] = v
	m.caret = i
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var c tea.Cmd
	switch x := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = x.Width, x.Height
	case tea.KeyMsg:
		if x.Paste && (m.screen != "home" || m.focus == 2) {
			break
		}
		if m.layoutFits() && m.screen == "home" && m.focus < 2 && x.Type != tea.KeyEnter && x.Type != tea.KeyTab && x.Type != tea.KeyShiftTab && x.Type != tea.KeyCtrlC {
			m.edit(x)
		} else {
			c = m.key(x.String())
		}
	case reply:
		c = m.accept(x)
	}
	return m, c
}
