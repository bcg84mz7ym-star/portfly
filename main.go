package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"
)

func main() {
	m := initial()
	// Do not accept forward input until Bubble Tea reports the real size.
	m.w, m.h = 0, 0
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "portfly:", err)
		os.Exit(1)
	}
}
