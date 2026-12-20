package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"itsy/internal/buildinfo"
	"itsy/internal/mailer"
	"itsy/internal/selfupdate"
	"itsy/internal/setup"
	"itsy/internal/site"
	"itsy/internal/sitefiles"
)

const usage = `_________
 ItsyKit
‾‾‾‾‾‾‾‾‾
Small websites. Plain HTML. Optional Blog.

Usage
  itsy <command>

Build your site
  new <directory>  Create a new site
  reset            Reset this local site to a clean start
  dev              Start the local development server
  status           Show local and remote site status
  admin [email]    Add an admin who can edit content
  email            Set up email delivery

Publish your site
  pull             Bring live Blog content and media into your local site
  setup            Install ItsyKit on your server
  deploy           Publish the current Git branch
  rollback         Restore previous code, keeping live content
  backup           Download a complete site backup
  restore          Restore a site backup after confirmation
  update-server    Update the server without resetting sites
  https            Configure HTTPS for your site
  server           List or remove sites on a server over SSH

Other commands
  update           Update this CLI and its bundled servers
  version          Show the installed version
  help             Show this help

Get started
  itsy new my-site
  cd my-site
  itsy dev

Command details
  itsy <command> --help

`

// Run returns 0 on success, 1 on project/runtime failure, 2 on usage errors.
func Run(ctx context.Context, args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return 0
	}
	switch args[0] {
	case "update":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprint(out, "Usage: itsy update\n\nDownload and verify the latest CLI from itsykit.dev.\nUpdates this executable and its bundled servers, without changing remote servers.\nNo site folder is required.\n\n")
			return 0
		}
		if len(args) != 1 {
			fmt.Fprintln(errOut, "Usage: itsy update")
			return 2
		}
		if err := selfupdate.Run(ctx, buildinfo.Version, out); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "update-server":
		flags := flag.NewFlagSet("update-server", flag.ContinueOnError)
		flags.SetOutput(errOut)
		recover := flags.Bool("recover", false, "restore executable after an interrupted upgrade")
		flags.Usage = func() {
			fmt.Fprint(out, "Usage: itsy update-server [--recover]\n\nUpdate this branch's server using the bundled executable. All its sites\nrestart briefly. Configuration, credentials and site data are preserved.\nNo automatic format migration or service-unit changes.\n\n")
		}
		if err := flags.Parse(args[1:]); err != nil {
			if err == flag.ErrHelp {
				return 0
			}
			return 2
		}
		if flags.NArg() != 0 {
			return 2
		}
		terminal := false
		if file, ok := out.(*os.File); ok {
			terminal = devTerminal(ctx, file)
		}
		if err := setup.Upgrade(ctx, ".", *recover, os.Stdin, out, errOut, terminal); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "backup", "restore":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprintf(out, "Usage: itsy %s <backup-file>\n\nUse this branch's saved destination. Backups include code, Blog content and CSS,\nnot credentials, certificates or sessions. Restore replaces live site data\nafter confirmation. Backup refuses to overwrite an existing file.\n\n", args[0])
			return 0
		}
		if len(args) != 2 || strings.HasPrefix(args[1], "-") {
			fmt.Fprintf(errOut, "Usage: itsy %s <backup-file>\n", args[0])
			return 2
		}
		var err error
		if args[0] == "backup" {
			err = setup.Backup(ctx, ".", args[1], os.Stdin, out, errOut)
		} else {
			err = setup.Restore(ctx, ".", args[1], os.Stdin, out, errOut)
		}
		if err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "rollback":
		flags := flag.NewFlagSet("rollback", flag.ContinueOnError)
		flags.SetOutput(errOut)
		list := flags.Bool("list", false, "list retained releases")
		flags.Usage = func() {
			fmt.Fprint(out, "Usage: itsy rollback [--list] [release-id]\n\nRestore previous code for this branch. Keep live Blog content. Styles come from the selected release.\nWithout an ID, use the preceding release. Confirmation is required.\n\n")
		}
		if err := flags.Parse(args[1:]); err != nil {
			if err == flag.ErrHelp {
				return 0
			}
			return 2
		}
		if flags.NArg() > 1 {
			return 2
		}
		target := ""
		if flags.NArg() == 1 {
			target = flags.Arg(0)
		}
		if err := setup.Rollback(ctx, ".", target, *list, os.Stdin, out, errOut); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "email":
		if len(args) >= 2 && args[1] == "preview" {
			if len(args) != 3 || (args[2] != "sign-in" && args[2] != "contact") {
				fmt.Fprintln(errOut, "Usage: itsy email preview <sign-in|contact>")
				return 2
			}
			p, err := site.Load(".")
			if err != nil {
				return commandFailure(errOut, err)
			}
			message, err := p.RenderEmail(args[2], map[string]string{"code": "123456", "host": "localhost", "name": "Joe Appleseed", "address": "joe@example.com", "message": "Hello! I'd like to learn more about your services."})
			if err != nil {
				return commandFailure(errOut, err)
			}
			fmt.Fprint(out, message.HTML)
			return 0
		}
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprintln(out, "Usage: itsy email\n       itsy email preview <sign-in|contact>\n\nSet up Resend delivery, or print a sample HTML email without sending it.\nTemplates live in mailers/. Setup saves credentials in .env.\nContact settings need a dev restart.")
			fmt.Fprintln(out)
			return 0
		}
		if len(args) != 1 {
			fmt.Fprintln(errOut, "Usage: itsy email")
			return 2
		}
		if err := setup.Email(ctx, ".", os.Stdin, out); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "admin":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprintln(out, "Usage: itsy admin [email]\n\nAdd an admin and set up email if needed. Local access updates automatically.\nView or remove admins in admin.emails in itsy.config.json.\nCommit and deploy to apply live changes. No invitation is sent.")
			fmt.Fprintln(out)
			return 0
		}
		if len(args) > 2 || (len(args) == 2 && strings.HasPrefix(args[1], "-")) {
			fmt.Fprintln(errOut, "Usage: itsy admin [email]")
			return 2
		}
		email := ""
		if len(args) == 2 {
			email = args[1]
		} else {
			var err error
			email, err = setup.Prompt(ctx, os.Stdin, out, "Admin email address")
			if err != nil {
				return commandFailure(errOut, err)
			}
		}
		if err := ctx.Err(); err != nil {
			return commandFailure(errOut, err)
		}
		email, added, err := site.AddAdmin(".", email)
		if err != nil {
			return commandFailure(errOut, err)
		}
		if added {
			fmt.Fprintf(out, "\nAdded %s to %s.\n", email, sitefiles.ResolveAt(".", sitefiles.ConfigName))
		} else {
			fmt.Fprintf(out, "\n%s already has admin access in this site's configuration. Nothing changed.\n", email)
		}
		settings, err := mailer.LocalSettings(".")
		if err != nil {
			return commandFailure(errOut, err)
		}
		dev, err := site.ReadDevSettings(".")
		if err != nil {
			return commandFailure(errOut, err)
		}
		if !dev.EmailPreview && settings.Validate() != nil {
			fmt.Fprintln(out, "\nEmail needs setting up.")
			if err := setup.Email(ctx, ".", os.Stdin, out); err != nil {
				return commandFailure(errOut, err)
			}
		}
		fmt.Fprintln(out, "\nSign in at /admin. Local access updates automatically.\nFor the live site, commit and run itsy deploy.")
		return 0
	case "version", "--version":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprintln(out, "Usage: itsy version\n\nShow the installed version.")
			fmt.Fprintln(out)
			return 0
		}
		fmt.Fprintln(out, "ItsyKit "+buildinfo.Version)
		return 0
	case "pull":
		flags := flag.NewFlagSet("pull", flag.ContinueOnError)
		flags.SetOutput(errOut)
		flags.Usage = func() {
			fmt.Fprintln(flags.Output(), "Usage: itsy pull\n\nPull live Blog content and media into your local site. Stop dev first.\nReview and commit changes afterwards. Configuration and sessions stay local.")
			fmt.Fprintln(flags.Output())
		}
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			flags.SetOutput(out)
		}
		if e := flags.Parse(args[1:]); e != nil {
			if e == flag.ErrHelp {
				return 0
			}
			return 2
		}
		if flags.NArg() != 0 {
			return commandFailure(errOut, fmt.Errorf("unexpected pull arguments"))
		}
		if e := setup.Pull(ctx, ".", os.Stdin, out, errOut); e != nil {
			return commandFailure(errOut, e)
		}
		return 0
	case "deploy", "https":
		var s setup.DeploySettings
		flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
		flags.SetOutput(errOut)
		flags.Usage = func() {
			fmt.Fprintf(flags.Output(), "Usage: itsy %s [options]\n\nConfigure the current Git branch's destination and publish it.\nUse -configure to edit saved settings in itsy.config.json.\nDeployment requires a clean, committed Git repository.\n\nOptions\n", args[0])
			flags.PrintDefaults()
			fmt.Fprintln(flags.Output())
		}
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			flags.SetOutput(out)
		}
		flags.StringVar(&s.Target, "target", s.Target, "SSH target (user@host or SSH alias)")
		flags.StringVar(&s.Domain, "domain", s.Domain, "comma-separated hostnames or HTTP IPv4 addresses")
		flags.StringVar(&s.Name, "name", s.Name, "stable site identifier (suggested from directory and branch)")
		flags.BoolVar(&s.HTTPS, "https", s.HTTPS, "enable automatic HTTPS")
		flags.StringVar(&s.Email, "email", s.Email, "Let's Encrypt contact email")
		flags.BoolVar(&s.AgreeTOS, "agree-tos", s.AgreeTOS, "accept Let's Encrypt terms: https://letsencrypt.org/repository/")
		flags.BoolVar(&s.WWWRedirect, "www-redirect", true, "redirect WWW to the primary domain")
		configure := flags.Bool("configure", false, "confirm and save changes to this branch's deployment settings")
		withContent := flags.Bool("with-content", false, "also publish reviewed Blog changes (pull first)")
		expectedIPs := flags.String("expected-ips", "", "expected DNS destination IPs for NAT or proxy setups")
		if err := flags.Parse(args[1:]); err != nil {
			if err == flag.ErrHelp {
				return 0
			}
			return 2
		}
		if flags.NArg() != 0 {
			fmt.Fprint(errOut, usage)
			return 2
		}
		provided := map[string]bool{}
		flags.Visit(func(f *flag.Flag) {
			if f.Name != "configure" && f.Name != "with-content" {
				provided[f.Name] = true
			}
		})
		if *expectedIPs != "" {
			for _, ip := range strings.Split(*expectedIPs, ",") {
				s.ExpectedIPs = append(s.ExpectedIPs, strings.TrimSpace(ip))
			}
		}
		s, err := setup.SelectDeployment(ctx, ".", s, provided, *configure, args[0] == "https", os.Stdin, out)
		if err != nil {
			return commandFailure(errOut, err)
		}
		s.WithContent = *withContent
		if args[0] == "https" && *withContent {
			return commandFailure(errOut, fmt.Errorf("use these options with itsy deploy"))
		}
		if err := setup.Deploy(ctx, ".", s, args[0] == "https", os.Stdin, out, errOut); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "setup":
		flags := flag.NewFlagSet("setup", flag.ContinueOnError)
		flags.SetOutput(errOut)
		flags.Usage = func() {
			fmt.Fprintln(flags.Output(), "Usage: itsy setup\n\nInstall ItsyKit on your server over SSH.\nYou will be asked for the server address.")
			fmt.Fprintln(flags.Output())
		}
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			flags.SetOutput(out)
		}
		if err := flags.Parse(args[1:]); err != nil {
			if err == flag.ErrHelp {
				return 0
			}
			return 2
		}
		if flags.NArg() != 0 {
			fmt.Fprint(errOut, usage)
			return 2
		}
		if err := setup.Run(ctx, os.Stdin, out, errOut); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "server":
		return runServer(ctx, args[1:], os.Stdin, out, errOut)
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return 0
	case "new":
		return runNew(ctx, args[1:], out, errOut)
	case "reset":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprintln(out, "Usage: itsy reset\n\nReset this local site to a clean layout and homepage.\nReplaces content, uploads, customizations and settings after confirmation.\nKeeps Git history and a private sibling backup. Never changes the remote site.")
			fmt.Fprintln(out)
			return 0
		}
		if len(args) != 1 {
			return 2
		}
		root, err := os.Getwd()
		if err != nil {
			return commandFailure(errOut, err)
		}
		if err = resetSite(root, os.Stdin, out); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "status":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprintln(out, "Usage: itsy status\n\nShow local validation and Git state, then check this branch's saved remote.\nCompares deployed code and Blog content over SSH.\nRun this command from your site folder.")
			fmt.Fprintln(out)
			return 0
		}
		if len(args) != 1 {
			fmt.Fprint(errOut, usage)
			return 2
		}
		p, err := site.Load(".")
		if err != nil {
			return commandFailure(errOut, err)
		}
		terminal := false
		if file, ok := out.(*os.File); ok {
			terminal = devTerminal(ctx, file)
		}
		if err = setup.Status(ctx, p, os.Stdin, out, errOut, terminal); err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case "dev":
		return runDev(ctx, args[1:], out, errOut)
	default:
		fmt.Fprint(errOut, usage)
		return 2
	}
}

func commandFailure(errOut io.Writer, err error) int {
	fmt.Fprintln(errOut, "itsy:", err)
	return 1
}
