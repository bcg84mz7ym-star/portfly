package main

import "testing"

func TestParseHost(t *testing.T) {
	for _, host := range []string{"", " ", "https://localhost", "localhost:80", "127.0.0.1/32", "a,b", "a b", "-bad.test", "bad_.test", "999.999.999.999", "::", "224.0.0.1", "ff02::1", "255.255.255.255", "[::1]", "a..b"} {
		if _, err := parseHost(host); err == nil {
			t.Errorf("accepted target %q", host)
		}
	}
	for _, host := range []string{"127.0.0.1", "::1", "192.168.1.2", "fe80::1%eth0", "public.example.", "homelab", "8.8.8.8"} {
		if h, err := parseHost(host); err != nil || h != host {
			t.Errorf("%q: %q %v", host, h, err)
		}
	}
}

func TestParsePort(t *testing.T) {
	for _, port := range []string{"", " ", "0", "65536", "-1", "+80", "80,81", "80-81", "1 2", "http", "0x50"} {
		if _, err := parsePort(port); err == nil {
			t.Errorf("accepted port %q", port)
		}
	}
	for port, want := range map[string]uint16{"1": 1, "65535": 65535, "00443": 443} {
		if got, err := parsePort(port); err != nil || got != want {
			t.Errorf("%q: %d %v", port, got, err)
		}
	}
}
