//go:build windows

package controllers_test

import (
	"errors"
	"syscall"
)

// wsaeconnrefused (WSAECONNREFUSED / 10061) is the Winsock error code returned on Windows
// for a refused connection; syscall.ECONNREFUSED is a synthetic APPLICATION_ERROR value there.
const wsaeconnrefused = syscall.Errno(10061)

func isConnRefused(err error) bool {
	return errors.Is(err, wsaeconnrefused)
}
