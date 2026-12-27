package main

import (
	"context"
	"io"
	"net"
	"net/netip"
	"syscall"
	"testing"
	"time"
)

func TestCandidates(t *testing.T) {
	v := candidates([]netip.Addr{netip.MustParseAddr("::ffff:127.0.0.1"), netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("::1"), netip.MustParseAddr("ff02::1"), netip.MustParseAddr("fe80::1")})
	if len(v) != 2 || v[0].String() != "127.0.0.1" || v[1].String() != "::1" {
		t.Fatal(v)
	}
}
func TestOutcomes(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{{nil, "Connected"}, {context.Canceled, "Cancelled"}, {context.DeadlineExceeded, "Timed out"}, {syscall.ECONNREFUSED, "Refused"}, {io.ErrUnexpectedEOF, "Error"}} {
		if got := outcome(c.err); got != c.want {
			t.Fatal(got, c.want)
		}
	}
}
func TestNativeRefusal(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	ep := netip.MustParseAddrPort(l.Addr().String())
	if e = l.Close(); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e = dialOnce(ctx, ep); outcome(e) != "Refused" {
		t.Fatalf("want Refused, got %s (%v)", outcome(e), e)
	}
}

func TestLoopbackNoPayload(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "[::1]"} {
		t.Run(host, func(t *testing.T) {
			l, e := net.Listen("tcp", host+":0")
			if e != nil {
				t.Fatal(e)
			}
			defer l.Close()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if e := dialOnce(ctx, netip.MustParseAddrPort(l.Addr().String())); e != nil {
				t.Fatal(e)
			}
			l.(*net.TCPListener).SetDeadline(time.Now().Add(time.Second))
			c, e := l.Accept()
			if e != nil {
				t.Fatal(e)
			}
			defer c.Close()
			c.SetReadDeadline(time.Now().Add(time.Second))
			if n, e := c.Read(make([]byte, 1)); n != 0 || e != io.EOF {
				t.Fatal(n, e)
			}
		})
	}
}
