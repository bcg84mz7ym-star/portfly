package main

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

func eligible(ip netip.Addr) bool {
	if !ip.IsValid() {
		return false
	}
	ip = ip.Unmap()
	return !ip.IsUnspecified() && !ip.IsMulticast() && ip.String() != "255.255.255.255" && (!ip.Is6() || !ip.IsLinkLocalUnicast() || ip.Zone() != "")
}

func parseInput(host, port string) (string, uint16, error) {
	p, err := parsePort(port)
	if err != nil {
		return "", 0, err
	}
	host, err = parseHost(host)
	return host, p, err
}

func parsePort(port string) (uint16, error) {
	port = strings.TrimSpace(port)
	p, err := strconv.ParseUint(port, 10, 16)
	if err != nil || p == 0 || strings.Trim(port, "0123456789") != "" {
		return 0, fmt.Errorf("enter comma-separated TCP ports (1-65535); no ranges")
	}
	return uint16(p), nil
}

func parseHost(host string) (string, error) {
	host = strings.TrimSpace(host)
	bad := fmt.Errorf("enter an IPv4/IPv6 address or hostname, without a URL or port")
	if ip, err := netip.ParseAddr(host); err == nil {
		if !eligible(ip) {
			return "", fmt.Errorf("use a unicast address; link-local IPv6 needs an interface zone")
		}
		for _, c := range ip.Zone() {
			if !alnum(c) && !strings.ContainsRune("_.-", c) {
				return "", bad
			}
		}
		return host, nil
	}
	name := strings.TrimSuffix(host, ".")
	if len(name) > 253 || strings.Trim(name, "0123456789.") == "" {
		return "", bad
	}
	for _, label := range strings.Split(name, ".") {
		if len(label) == 0 || len(label) > 63 || !alnum(rune(label[0])) || !alnum(rune(label[len(label)-1])) {
			return "", bad
		}
		for _, c := range label {
			if !alnum(c) && c != '-' {
				return "", bad
			}
		}
	}
	return host, nil
}
func alnum(c rune) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' }
