package main

import (
	"strings"
)

type portMode int

const (
	standard portMode = iota
	custom
	both
)

var modeNames = [...]string{"Standard", "Custom", "Both"}
var standardPorts = [...]uint16{22, 80, 443, 3389, 8080, 8443}

func selectPorts(mode portMode, text string) ([]uint16, error) {
	var out []uint16
	seen := map[uint16]bool{}
	add := func(p uint16) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	if mode != custom {
		for _, p := range standardPorts {
			add(p)
		}
	}
	if mode != standard {
		for _, s := range strings.Split(text, ",") {
			p, e := parsePort(s)
			if e != nil {
				return nil, e
			}
			add(p)
		}
	}
	return out, nil
}
