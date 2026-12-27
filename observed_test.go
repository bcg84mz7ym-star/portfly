package main

import (
	"strings"
	"testing"
)

func TestConfirmationHasNoExpectationsAction(t *testing.T) {
	m := initial()
	m.fields[0] = "127.0.0.1"
	m.key("enter")
	if cmd := m.key("e"); cmd != nil || m.screen != "confirm" {
		t.Fatal("e changed confirmation")
	}
	if v := m.View(); strings.Contains(strings.ToLower(v), "expectation") || !strings.Contains(v, "c connect") {
		t.Fatal(v)
	}
}
