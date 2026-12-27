package main

import (
	"golang.org/x/sys/windows"
	"net"
	"os"
	"syscall"
	"testing"
)

func TestWrappedWinsockRefusal(t *testing.T) {
	err := &net.OpError{Op: "dial", Err: &os.SyscallError{Syscall: "connect", Err: syscall.Errno(windows.WSAECONNREFUSED)}}
	if got := outcome(err); got != "Refused" {
		t.Fatalf("want Refused, got %s", got)
	}
}
