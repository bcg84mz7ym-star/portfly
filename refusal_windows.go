package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"syscall"
)

func connectionRefused(err error) bool {
	return errors.Is(err, windows.WSAECONNREFUSED) || errors.Is(err, syscall.ECONNREFUSED)
}
