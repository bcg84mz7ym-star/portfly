package main

import "testing"

func TestInputRequiresOneTargetAndPort(t *testing.T) {
	for _, host := range []string{"", " ", "https://localhost", "localhost:80", "127.0.0.1/32", "a,b", "a b", "-bad.test", "bad_.test", "999.999.999.999", "::", "224.0.0.1", "ff02::1", "255.255.255.255", "[::1]", "a..b"} {
		if _, _, err := parseInput(host, "80"); err == nil {
			t.Errorf("accepted target %q", host)
		}
	}
	for _, port := range []string{"", " ", "0", "65536", "-1", "+80", "80,81", "80-81", "1 2", "http", "0x50"} {
		if _, _, err := parseInput("localhost", port); err == nil {
			t.Errorf("accepted port %q", port)
		}
	}
	for _, host := range []string{"127.0.0.1", "::1", "192.168.1.2", "fe80::1%eth0", "public.example.", "homelab", "8.8.8.8"} {
		for _, port := range []string{"1", "65535", "00443"} {
			if h, p, err := parseInput(host, port); err != nil || h != host || p < 1 {
				t.Errorf("%q %q: %q %d %v", host, port, h, p, err)
			}
		}
	}
}
