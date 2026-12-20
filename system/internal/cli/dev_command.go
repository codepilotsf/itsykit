package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"itsy/internal/contact"
	"itsy/internal/devaccess"
	"itsy/internal/mailer"
	"itsy/internal/mailpreview"
	"itsy/internal/site"
)

func runDev(ctx context.Context, args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("dev", flag.ContinueOnError)
	flags.SetOutput(errOut)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: itsy dev [options]\n\nStart the local development server from your site folder.\nAsks for a site name once, then offers optional admin setup.\nNew sites preview email in your browser without sending.\nChanges reload automatically.\nStarts at port 3000 and tries the next port if it is occupied.\n\nOptions")
		flags.PrintDefaults()
		fmt.Fprintln(flags.Output())
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		flags.SetOutput(out)
	}
	port := flags.Int("port", 3000, "fixed HTTP port (0 selects an available port)")
	var lan bool
	flags.BoolVar(&lan, "lan", false, "enable full development access on a trusted private/Tailscale IPv4 network (HTTP)")
	flags.BoolVar(&lan, "l", false, "same as --lan")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *port < 0 || *port > 65535 {
		fmt.Fprint(errOut, usage)
		return 2
	}
	automaticPort := true
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			automaticPort = false
		}
	})
	ctx, unlock, err := beginDevelopment(ctx, ".", out)
	if err != nil {
		return commandFailure(errOut, err)
	}
	defer unlock()
	p, err := site.LoadDev(ctx, ".")
	if err != nil {
		return commandFailure(errOut, err)
	}
	changed, offered, err := prepareDevOwner(ctx, p, os.Stdin, out, devTerminal(ctx, os.Stdin))
	if err != nil {
		return commandFailure(errOut, err)
	}
	if changed {
		p, err = site.LoadDev(ctx, ".")
		if err != nil {
			return commandFailure(errOut, err)
		}
	}
	if err := prepareLocalSessions(ctx, p); err != nil {
		return commandFailure(errOut, err)
	}
	mailSettings, err := mailer.LocalSettings(".")
	if err != nil {
		return commandFailure(errOut, err)
	}
	var sender mailer.Sender
	if mailSettings.Validate() == nil {
		sender = mailer.NewResend(mailSettings)
	}
	bindHost := "127.0.0.1"
	var lanAddresses, lanHostnames []string
	if lan {
		lanAddresses, err = devLANAddresses()
		if err != nil {
			return commandFailure(errOut, err)
		}
		lanHostnames, err = devLANHostnames()
		if err != nil {
			return commandFailure(errOut, err)
		}
		bindHost = "0.0.0.0"
	}
	listener, err := listenDev(ctx, bindHost, *port, automaticPort, out, (&net.ListenConfig{}).Listen)
	if err != nil {
		return commandFailure(errOut, err)
	}
	boundPort := listener.Addr().(*net.TCPAddr).Port
	logger := log.New(errOut, "", 0)
	var preview *mailpreview.Preview
	var previewSender mailer.Sender
	if p.Dev.EmailPreview {
		name := mailSettings.Name
		if name == "" {
			name = fmt.Sprint(p.App["site_name"])
		}
		previewOrigin := fmt.Sprintf("http://127.0.0.1:%d", boundPort)
		preview, err = mailpreview.New(previewOrigin, name, mailSettings.From, logger)
		if err != nil {
			listener.Close()
			return commandFailure(errOut, err)
		}
		previewSender, sender = preview, preview
		logger.Print("Email preview is on. Messages open in your browser and are not sent.")
	}
	for _, warning := range p.Warnings {
		logger.Printf("Warning: %s", warning)
	}
	handler := site.NewServer(p, logger)
	stopApps := handler.StartApps(ctx, sender, &contact.Budget{})
	defer stopApps()
	httpHandler := handler.RequireBasicAuth(devAdmin(p.Root, fmt.Sprint(p.App["site_name"]), handler, logger, previewSender))
	if len(p.Admin.Emails) == 0 && !offered {
		logger.Print("Admin sign-in isn't set up. Run itsy admin when you're ready.")
	}
	if len(p.Admin.Emails) > 0 && sender == nil {
		logger.Print("Admin sign-in needs email setup. Run itsy email.")
	}
	if _, contactEnabled := p.Apps["contact"]; contactEnabled && sender == nil {
		logger.Print("Contact forms need email setup. Run itsy email, then restart dev.")
	}
	if preview != nil {
		next := httpHandler
		httpHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, mailpreview.Path) {
				preview.ServeHTTP(w, r)
			} else {
				next.ServeHTTP(w, r)
			}
		})
	}
	if lan {
		httpHandler = devaccess.WrapLAN(httpHandler, lanAddresses, lanHostnames, boundPort)
	}
	server := &http.Server{Handler: httpHandler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second}
	watchCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	watchDone := make(chan error, 1)
	go func() { watchDone <- handler.Watch(watchCtx, p.Root, logger) }()
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	localAddress := fmt.Sprintf("localhost:%d", boundPort)
	fmt.Fprintf(out, "\nWebsite  http://%s\nSign in  http://%s/admin\n", localAddress, localAddress)
	if lan {
		for _, address := range lanAddresses {
			base := fmt.Sprintf("http://%s:%d", address, boundPort)
			fmt.Fprintf(out, "\nNetwork  %s\nSign in  %s/admin\n", base, base)
		}
		for _, name := range lanHostnames {
			fmt.Fprintf(out, "\nHostname http://%s:%d\n", name, boundPort)
		}
		fmt.Fprintln(out, "\nLAN mode uses unencrypted HTTP. Use only on a trusted network; do not forward this port.")
		if preview != nil {
			fmt.Fprintln(out, "Email previews open on this computer. Use the code on your other device.")
		}
	}
	fmt.Fprintln(out, "\nPress Ctrl-C to stop.")
	select {
	case err := <-watchDone:
		server.Close()
		<-done
		if err != nil {
			return commandFailure(errOut, err)
		}
		return 0
	case <-ctx.Done():
		shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if errors.Is(context.Cause(ctx), errDevReplaced) {
			// Do not release the site lock while an old request could still
			// be saving content. The replacement caller has its own timeout.
			shutdownCtx = context.Background()
		}
		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
		}
		<-done
	case err := <-done:
		cancel()
		<-watchDone
		if err != http.ErrServerClosed {
			return commandFailure(errOut, err)
		}
		return 0
	}
	cancel()
	<-watchDone
	fmt.Fprintln(out, "Stopped.")
	return 0
}
