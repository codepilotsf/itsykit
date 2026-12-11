//go:build unix

package appmanager

import (
	"io/fs"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// ownedByService reports whether an existing storage directory belongs to the
// account running the server, so another user cannot inject or read app state.
// A root process may service any directory; it is not the untrusted case.
func ownedByService(info fs.FileInfo) bool {
	if os.Geteuid() == 0 {
		return true
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return true
	}
	return int(st.Uid) == os.Geteuid()
}

// prepareCommand isolates the one-shot child in its own process group so a
// timeout or stdout overflow terminates the child and any descendants promptly.
func prepareCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 500 * time.Millisecond
}
