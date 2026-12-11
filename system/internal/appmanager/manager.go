// Package appmanager executes local one-shot app binaries and manages external
// HTTP app clients. Loading/validating a Project never calls it; only actual
// dev/host startup may prepare or invoke an app.
package appmanager

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"itsy/internal/appapi"
	"itsy/internal/appbundle"
	"itsy/internal/sitefiles"
)

// A single verified Contact executable inode is shared by every site in this process.
var bundles struct {
	sync.Mutex
	dir, path string
	refs      int
}

// Spec describes one configured app.
//
// When URL is empty, the app is a local one-shot binary: Bundle selects the
// embedded Contact executable; otherwise Executable is an already-confined
// absolute path whose validated content identity (Hash, Size) is re-checked
// when it is frozen for execution. RuntimeRoot is the trusted per-site runtime
// anchor; Storage is the app-owned private directory beneath it passed to the
// binary in each stdin request.
//
// When URL is non-empty, the app is an external HTTP service authenticated with
// Token and verified via GET /_itsy/handshake.
type Spec struct {
	Name        string
	Executable  string
	Bundle      bool
	RuntimeRoot string
	Storage     string
	Hash        [32]byte
	Size        int64
	URL         string
	Token       string
}

func acquire(ctx context.Context) (string, func(), error) {
	bundles.Lock()
	defer bundles.Unlock()
	if bundles.refs == 0 {
		dir, err := os.MkdirTemp("", "itsy-contact-")
		if err != nil {
			return "", nil, err
		}
		name := filepath.Join(dir, "contact")
		if err := appbundle.Extract(ctx, name); err != nil {
			os.Remove(dir)
			return "", nil, err
		}
		bundles.dir, bundles.path = dir, name
	}
	bundles.refs++
	return bundles.path, func() {
		bundles.Lock()
		defer bundles.Unlock()
		bundles.refs--
		if bundles.refs == 0 {
			os.Remove(bundles.path)
			os.Remove(bundles.dir)
			bundles.path, bundles.dir = "", ""
		}
	}, nil
}

// executableFor returns the confined executable for a spec and a release func.
// A custom executable is re-opened through a confined root, verified against the
// identity recorded at load time, and copied to a private 0500 file; only the
// frozen copy is ever executed, so a parent-directory or file swap after
// validation cannot change what runs.
func executableFor(ctx context.Context, spec Spec) (string, func(), error) {
	if spec.Bundle {
		return acquire(ctx)
	}
	dir, err := os.MkdirTemp("", "itsy-app-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	frozen, err := freezeExecutable(spec, dir)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return frozen, cleanup, nil
}

func freezeExecutable(spec Spec, dir string) (string, error) {
	root, err := os.OpenRoot(filepath.Dir(spec.Executable))
	if err != nil {
		return "", fmt.Errorf("%s executable is unavailable", spec.Name)
	}
	defer root.Close()
	base := filepath.Base(spec.Executable)
	info, err := root.Lstat(base)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return "", fmt.Errorf("%s executable is not a runnable regular file", spec.Name)
	}
	source, err := root.Open(base)
	if err != nil {
		return "", fmt.Errorf("%s executable is unavailable", spec.Name)
	}
	defer source.Close()
	actual, err := source.Stat()
	if err != nil || !os.SameFile(info, actual) || !actual.Mode().IsRegular() || actual.Size() != spec.Size {
		return "", fmt.Errorf("%s executable changed after validation", spec.Name)
	}
	// A hardlinked executable could be rewritten through its other name after
	// the identity check, so it is rejected on the frozen copy as well as at
	// load. The confined root above prevents a parent-directory swap.
	if sitefiles.Hardlinked(info) || sitefiles.Hardlinked(actual) {
		return "", fmt.Errorf("%s executable must have a single link", spec.Name)
	}
	frozen := filepath.Join(dir, "app")
	target, err := os.OpenFile(frozen, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o500)
	if err != nil {
		return "", fmt.Errorf("%s executable could not be prepared", spec.Name)
	}
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(target, h), io.LimitReader(source, spec.Size+1))
	syncErr := target.Sync()
	closeErr := target.Close()
	if copyErr != nil || syncErr != nil || closeErr != nil || n != spec.Size {
		return "", fmt.Errorf("%s executable could not be prepared", spec.Name)
	}
	if !bytes.Equal(h.Sum(nil), spec.Hash[:]) {
		return "", fmt.Errorf("%s executable changed after validation", spec.Name)
	}
	return frozen, nil
}

// prepareStorage creates the app's private storage at the only supported
// layout, <runtime>/apps/<name>, pinned to a trusted anchor so a symlinked
// ancestor cannot redirect state outside the site. Existing runtime and app
// directories must be private and service-owned; a directory this call did not
// create is never chmodded, it is rejected.
func prepareStorage(spec Spec) error {
	if spec.Storage == "" {
		return nil
	}
	if !filepath.IsAbs(spec.Storage) || !filepath.IsAbs(spec.RuntimeRoot) {
		return fmt.Errorf("%s storage path must be absolute", spec.Name)
	}
	anchor := filepath.Dir(filepath.Dir(spec.RuntimeRoot))
	container := filepath.Base(filepath.Dir(spec.RuntimeRoot))
	if container != "itsy" || filepath.Clean(spec.RuntimeRoot) != filepath.Join(anchor, container, "runtime") {
		return fmt.Errorf("%s storage path is not the managed runtime", spec.Name)
	}
	if filepath.Clean(spec.Storage) != filepath.Join(spec.RuntimeRoot, "apps", spec.Name) {
		return fmt.Errorf("%s storage path is outside the app runtime", spec.Name)
	}
	info, err := os.Lstat(anchor)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s storage anchor is unavailable", spec.Name)
	}
	root, err := os.OpenRoot(anchor)
	if err != nil {
		return fmt.Errorf("%s storage is unavailable", spec.Name)
	}
	defer root.Close()
	// container is the administrator-owned container; runtime, apps and the app
	// leaf must be private and owned by this service user. Each component is
	// checked through the confined root, which never follows a link outside.
	parts := []struct {
		name    string
		private bool
	}{
		{container, false},
		{"runtime", true},
		{"apps", true},
		{spec.Name, true},
	}
	relative := ""
	for _, part := range parts {
		relative = filepath.Join(relative, part.name)
		existing, statErr := root.Lstat(relative)
		switch {
		case statErr == nil:
			if !existing.IsDir() || existing.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("%s storage is not a real directory", spec.Name)
			}
			if part.private {
				if existing.Mode().Perm()&0o077 != 0 || !ownedByService(existing) {
					return fmt.Errorf("%s storage is not a private service directory", spec.Name)
				}
			} else if existing.Mode().Perm()&0o022 != 0 {
				return fmt.Errorf("%s storage is writable by other users", spec.Name)
			}
		case os.IsNotExist(statErr):
			if err := root.Mkdir(relative, 0o700); err != nil {
				return fmt.Errorf("%s storage directory is unavailable", spec.Name)
			}
			// Set the mode explicitly so a restrictive umask cannot leave the
			// service user without access to a directory this call created.
			if err := root.Chmod(relative, 0o700); err != nil {
				return fmt.Errorf("%s storage directory is unavailable", spec.Name)
			}
		default:
			return fmt.Errorf("%s storage is unavailable", spec.Name)
		}
	}
	return nil
}

// Manager runs either a local one-shot binary or an external HTTP app client.
type Manager struct {
	mu         sync.RWMutex
	closed     bool
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	name       string
	executable string
	storage    string
	allowEmail bool
	slots      chan struct{}
	timeout    time.Duration
	release    func()
	client     *appapi.Client
}

// Start prepares a local binary (without launching any idle process) or
// initializes an external HTTP client.
func Start(ctx context.Context, spec Spec, logger *log.Logger) (*Manager, error) {
	if !appapi.ValidName(spec.Name) {
		return nil, fmt.Errorf("invalid app name")
	}
	runCtx, cancel := context.WithCancel(ctx)
	if spec.URL != "" {
		client, err := appapi.New(spec.URL, spec.Name, spec.Token)
		if err != nil {
			cancel()
			return nil, err
		}
		m := &Manager{
			ctx:    runCtx,
			cancel: cancel,
			name:   spec.Name,
			client: client,
		}
		// Warm the handshake asynchronously so startup never blocks on an
		// external service that starts after ItsyKit.
		m.wg.Add(1)
		go func() {
			defer m.wg.Done()
			if err := client.EnsureReady(runCtx); err != nil && runCtx.Err() == nil && logger != nil {
				logger.Printf("%s is not reachable yet; ItsyKit will verify it on request.", spec.Name)
			}
		}()
		return m, nil
	}
	if err := prepareStorage(spec); err != nil {
		cancel()
		return nil, err
	}
	executable, release, err := executableFor(ctx, spec)
	if err != nil {
		cancel()
		return nil, err
	}
	return &Manager{
		ctx:        runCtx,
		cancel:     cancel,
		name:       spec.Name,
		executable: executable,
		storage:    spec.Storage,
		allowEmail: spec.Bundle,
		slots:      make(chan struct{}, 4),
		timeout:    15 * time.Second,
		release:    release,
	}, nil
}

// Ready reports whether the manager is active (and, for external HTTP apps, has
// completed a handshake).
func (m *Manager) Ready() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.closed || m.ctx.Err() != nil {
		return false
	}
	if m.client != nil {
		return m.client.Ready()
	}
	return m.executable != ""
}

// Close cancels in-flight work, waits for active executions to exit, and cleans
// up any frozen executable or idle HTTP connections.
func (m *Manager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	client := m.client
	release := m.release
	m.release = nil
	m.mu.Unlock()
	m.cancel()
	if client != nil {
		client.Close()
	}
	m.wg.Wait()
	if release != nil {
		release()
	}
}

// Request invokes either the external HTTP service or the local one-shot binary
// and returns a strictly validated response envelope.
func (m *Manager) Request(ctx context.Context, mount appapi.Mount, method, publicPath, query string, fields map[string]any, sessionToken string) (appapi.Envelope, int, *appapi.EmailIntent, error) {
	var empty appapi.Envelope
	m.mu.RLock()
	if m.closed || m.ctx.Err() != nil {
		m.mu.RUnlock()
		return empty, 503, nil, appapi.ErrUnavailable
	}
	m.wg.Add(1)
	m.mu.RUnlock()
	defer m.wg.Done()

	callCtx, stop := mergeContext(ctx, m.ctx)
	defer stop()

	if m.client != nil {
		if err := m.client.EnsureReady(callCtx); err != nil {
			return empty, 503, nil, appapi.ErrUnavailable
		}
		env, status, err := m.client.RequestWithSession(callCtx, mount, method, publicPath, query, fields, sessionToken)
		return env, status, nil, err
	}
	return m.execBinary(callCtx, mount, method, publicPath, query, fields, sessionToken)
}

func (m *Manager) execBinary(ctx context.Context, mount appapi.Mount, method, publicPath, query string, fields map[string]any, sessionToken string) (appapi.Envelope, int, *appapi.EmailIntent, error) {
	var empty appapi.Envelope
	if !appapi.ValidSessionToken(sessionToken) {
		sessionToken = ""
	}
	if mount.Name != m.name || len(query) > appapi.FormLimit || (method != "GET" && method != "POST") {
		return empty, 503, nil, appapi.ErrUnavailable
	}
	route, err := mount.ServicePath(publicPath)
	if err != nil {
		return empty, 503, nil, appapi.ErrUnavailable
	}
	var cleanFields map[string]any
	if method == "POST" {
		if _, err := appapi.MarshalFields(fields); err != nil {
			return empty, 503, nil, appapi.ErrUnavailable
		}
		if fields == nil {
			cleanFields = map[string]any{}
		} else {
			cleanFields = fields
		}
	} else if fields != nil {
		return empty, 503, nil, appapi.ErrUnavailable
	}
	reqBytes, err := json.Marshal(appapi.BinaryRequest{
		Name:    m.name,
		Method:  method,
		Path:    route,
		Query:   query,
		Fields:  cleanFields,
		Session: sessionToken,
		Storage: m.storage,
	})
	if err != nil || len(reqBytes) > appapi.RequestLimit {
		return empty, 503, nil, appapi.ErrUnavailable
	}
	select {
	case m.slots <- struct{}{}:
		defer func() { <-m.slots }()
	default:
		return empty, 503, nil, appapi.ErrUnavailable
	}
	releaseGlobal, ok := appapi.AcquireGlobalSlot()
	if !ok {
		return empty, 503, nil, appapi.ErrUnavailable
	}
	defer releaseGlobal()

	execCtx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()
	out := &limitedBuffer{limit: appapi.ResponseLimit, cancel: cancel}
	cmd := exec.CommandContext(execCtx, m.executable)
	prepareCommand(cmd)
	cmd.Env = []string{"LANG=C"}
	cmd.Dir = filepath.Dir(m.executable)
	cmd.Stdin = bytes.NewReader(reqBytes)
	cmd.Stdout = out
	// Discard child stderr so private payloads are never written to logs.
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil || out.overflow {
		return empty, 503, nil, appapi.ErrUnavailable
	}
	return appapi.DecodeBinaryResponse(out.buf.Bytes(), mount, method, m.allowEmail)
}

func mergeContext(reqCtx, mgrCtx context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(reqCtx)
	stop := context.AfterFunc(mgrCtx, cancel)
	return ctx, func() {
		stop()
		cancel()
	}
}

type limitedBuffer struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
	cancel   context.CancelFunc
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if l.overflow {
		return 0, io.ErrShortWrite
	}
	if l.buf.Len()+len(p) > l.limit {
		l.overflow = true
		if l.cancel != nil {
			l.cancel()
		}
		return 0, io.ErrShortWrite
	}
	return l.buf.Write(p)
}
