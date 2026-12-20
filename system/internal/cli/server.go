package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"itsy/internal/setup"
)

const serverUsage = `Usage: itsy server list [ssh-target]
       itsy server remove [ssh-target] [site-name]
       itsy server indexing [ssh-target] <hostname> <noindex|allow>

Inspect or configure sites installed on an ItsyKit server over SSH. No local site,
Git repository or saved deployment settings are required. Omit the SSH target to
be asked for the server login.

  list     List sites with their HTTPS and HTTP domains and redirects.
  remove   Unregister one site's hostnames. Keeps every release, content file,
           media file, session and certificate on disk. Omit the site name to
           choose from the managed sites installed on the server. Requires typing
           the exact site name. Removal restarts the shared service, so other
           sites are briefly unavailable; when no HTTPS hostnames remain it
           disables automatic HTTPS while cached certificates stay on disk.
           Retained content is not restored automatically by redeploying the
           same name; back up or pull the site first if a later deployment must
           keep it.

  indexing Set one registered hostname to noindex, nofollow or add no restriction.
           Keeps website files unchanged. Requires typing the exact hostname and
           restarts the shared service. Policies survive deploy, sync and rollback.

All commands reject servers running an older ItsyKit protocol; update the
server first. Nothing is deleted or pruned.

`

// runServer handles server-wide site administration over an SSH target. The
// target and site name may be given explicitly; otherwise they are prompted for.
func runServer(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(out, serverUsage)
		return 0
	}
	switch args[0] {
	case "indexing":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprint(out, serverUsage)
			return 0
		}
		if len(args) != 3 && len(args) != 4 {
			fmt.Fprintln(errOut, "Usage: itsy server indexing [ssh-target] <hostname> <noindex|allow>")
			return 2
		}
		target := ""
		if len(args) == 4 {
			target = args[1]
		}
		if err := setup.ServerIndexing(ctx, target, args[len(args)-2], args[len(args)-1], in, out, errOut); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "list":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprint(out, serverUsage)
			return 0
		}
		if len(args) > 2 || (len(args) == 2 && strings.HasPrefix(args[1], "-")) {
			fmt.Fprintln(errOut, "Usage: itsy server list [ssh-target]")
			return 2
		}
		target := ""
		if len(args) == 2 {
			target = args[1]
		}
		if err := setup.ServerList(ctx, target, in, out, errOut); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "remove":
		if len(args) >= 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprint(out, serverUsage)
			return 0
		}
		if len(args) == 3 && (args[2] == "--help" || args[2] == "-h") {
			fmt.Fprint(out, serverUsage)
			return 0
		}
		if len(args) > 3 || (len(args) >= 2 && strings.HasPrefix(args[1], "-")) || (len(args) == 3 && strings.HasPrefix(args[2], "-")) {
			fmt.Fprintln(errOut, "Usage: itsy server remove [ssh-target] [site-name]")
			return 2
		}
		target, name := "", ""
		if len(args) >= 2 {
			target = args[1]
		}
		if len(args) == 3 {
			name = args[2]
		}
		if err := setup.ServerRemove(ctx, target, name, in, out, errOut); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	default:
		fmt.Fprint(errOut, serverUsage)
		return 2
	}
}
