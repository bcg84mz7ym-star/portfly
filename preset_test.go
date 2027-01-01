package main

import (
	"strings"
	"testing"
)

func TestSetupPresetUsesCanonicalOrder(t *testing.T) {
	m := initial()
	if !strings.Contains(m.View(), "Preset: 22, 80, 443, 3389, 8080, 8443") {
		t.Fatal(m.View())
	}
	saved := standardPorts
	t.Cleanup(func() { standardPorts = saved })
	standardPorts[0], standardPorts[1] = standardPorts[1], standardPorts[0]
	if !strings.Contains(m.View(), "Preset: 80, 22, 443, 3389, 8080, 8443") {
		t.Fatal(m.View())
	}
}
