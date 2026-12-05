//go:build !linux

package host

import (
	"fmt"
	"syscall"
)

func checkListeningSocket(fd int) error {
	// Non-Linux platforms (such as macOS) do not implement SO_ACCEPTCONN;
	// verify the descriptor is a stream socket and let net.FileListener
	// validate listener state during local tests.
	kind, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_TYPE)
	if err != nil {
		return err
	}
	if kind != syscall.SOCK_STREAM {
		return fmt.Errorf("descriptor is not a stream socket")
	}
	return nil
}
