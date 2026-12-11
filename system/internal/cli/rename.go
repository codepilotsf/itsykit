package cli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"itsy/internal/buildinfo"
)

// RunExecutable dispatches the CLI and keeps the read-only version probe used
// by released Itsy updaters when verifying a staged candidate binary.
func RunExecutable(ctx context.Context, executable string, args []string, out, errOut io.Writer) int {
	name := filepath.Base(executable)
	if strings.HasPrefix(name, ".itsy-update-") && len(args) == 1 && args[0] == "version" {
		fmt.Fprintln(out, "ItsyWeb "+buildinfo.Version)
		return 0
	}
	return Run(ctx, args, out, errOut)
}
