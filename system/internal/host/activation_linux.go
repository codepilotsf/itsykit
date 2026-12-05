//go:build linux

package host

import (
	"fmt"
	"syscall"
)

func checkListeningSocket(fd int) error {
	accepting, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_ACCEPTCONN)
	if err != nil {
		return err
	}
	if accepting != 1 {
		return fmt.Errorf("descriptor is not listening")
	}
	return nil
}
