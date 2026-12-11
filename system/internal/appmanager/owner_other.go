//go:build !unix

package appmanager

import (
	"io/fs"
	"os/exec"
	"time"
)

// ownedByService has no portable notion of ownership outside POSIX systems.
func ownedByService(fs.FileInfo) bool { return true }

func prepareCommand(cmd *exec.Cmd) {
	cmd.WaitDelay = 500 * time.Millisecond
}
