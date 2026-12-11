package appmanager

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"itsy/internal/appapi"
	"itsy/internal/appbundle"
)

func TestManagedLifecycle(t *testing.T) {
	if !appbundle.Available() {
		if os.Getenv("ITSY_REQUIRE_APP_BUNDLE") == "1" {
			t.Fatal("missing bundle")
		}
		t.Skip("requires scripts/build.sh")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first, err := Start(ctx, Spec{Name: "contact", Bundle: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Start(ctx, Spec{Name: "contact", Bundle: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if !first.Ready() || !second.Ready() {
		t.Fatal("one-shot binary app should be immediately ready")
	}
	bundles.Lock()
	refs, path := bundles.refs, bundles.path
	bundles.Unlock()
	if refs != 2 {
		t.Fatal("executable not shared", refs)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0500 {
		t.Fatal("private executable", err)
	}
	env, status, email, err := first.Request(ctx, appapi.Mount{Name: "contact", Path: "/contact"}, "POST", "/contact", "", map[string]any{
		"name":    "Visitor",
		"email":   "visitor@example.test",
		"message": "Hello",
	}, "")
	if err != nil || status != 200 || env.Redirect != "thank-you" || email == nil || email.Email != "visitor@example.test" {
		t.Fatalf("unexpected contact result: status=%d env=%+v email=%+v err=%v", status, env, email, err)
	}
	first.Close()
	if first.Ready() || !second.Ready() {
		t.Fatal("closing one app affected another")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("executable removed while in use")
	}
	second.Close()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("executable not cleaned up", err)
	}
	bundles.Lock()
	refs = bundles.refs
	bundles.Unlock()
	if refs != 0 {
		t.Fatal("bundle ref leak")
	}
}

// TestFreezeExecutableIdentity proves a custom executable is launched only from
// a private frozen copy that matches the identity recorded at load, and that a
// file changed after validation is rejected.
func TestFreezeExecutableIdentity(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "app")
	body := []byte("#!/bin/sh\nexit 0\n")
	if err := os.WriteFile(src, body, 0500); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	spec := Spec{Name: "demo", Executable: src, Hash: sum, Size: int64(len(body))}
	frozen, release, err := executableFor(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if frozen == src {
		t.Fatal("launched the source path instead of a frozen copy")
	}
	info, err := os.Stat(frozen)
	if err != nil || info.Mode().Perm() != 0500 {
		t.Fatalf("frozen mode %v %v", info, err)
	}
	got, err := os.ReadFile(frozen)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatal("frozen bytes differ")
	}
	release()
	if _, err := os.Stat(frozen); !os.IsNotExist(err) {
		t.Fatal("frozen copy not cleaned up")
	}

	if err := os.Chmod(src, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("#!/bin/sh\nexit 1\n"), 0500); err != nil {
		t.Fatal(err)
	}
	if _, rel, err := executableFor(context.Background(), spec); err == nil {
		rel()
		t.Fatal("an executable changed after validation was accepted")
	}
}

func TestOneShotBinaryExecution(t *testing.T) {
	writeScript := func(body string) Spec {
		t.Helper()
		dir := t.TempDir()
		src := filepath.Join(dir, "demo")
		raw := []byte(body)
		if err := os.WriteFile(src, raw, 0500); err != nil {
			t.Fatal(err)
		}
		return Spec{Name: "demo", Executable: src, Hash: sha256.Sum256(raw), Size: int64(len(raw))}
	}

	t.Run("success and stdin payload", func(t *testing.T) {
		spec := writeScript("#!/bin/sh\nread line\nprintf '{\"status\":200,\"data\":{\"seen\":%s}}' \"$line\"\n")
		m, err := Start(context.Background(), spec, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer m.Close()
		env, status, email, err := m.Request(context.Background(), appapi.Mount{Name: "demo", Path: "/demo"}, "POST", "/demo/item", "a=1", map[string]any{"x": "y"}, "session-token-0123456789abcdef")
		if err != nil || status != 200 || email != nil {
			t.Fatalf("got status=%d env=%+v email=%+v err=%v", status, env, email, err)
		}
		seen, ok := env.Data["seen"].(map[string]any)
		if !ok || seen["method"] != "POST" || seen["path"] != "/item" || seen["query"] != "a=1" || seen["session"] != "session-token-0123456789abcdef" {
			t.Fatalf("unexpected stdin payload: %+v", env.Data)
		}
	})

	t.Run("custom binary cannot request email capability", func(t *testing.T) {
		spec := writeScript("#!/bin/sh\ncat >/dev/null\nprintf '{\"status\":200,\"redirect\":\"done\",\"email\":{\"name\":\"A\",\"email\":\"a@b.test\",\"message\":\"hi\"}}'\n")
		m, err := Start(context.Background(), spec, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer m.Close()
		if _, status, _, err := m.Request(context.Background(), appapi.Mount{Name: "demo", Path: "/demo"}, "POST", "/demo", "", map[string]any{}, ""); err != appapi.ErrUnavailable || status != 503 {
			t.Fatalf("custom app email capability accepted: status=%d err=%v", status, err)
		}
	})

	t.Run("non-zero exit fails closed", func(t *testing.T) {
		spec := writeScript("#!/bin/sh\nprintf '{\"data\":{\"ok\":true}}'\nexit 1\n")
		m, err := Start(context.Background(), spec, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer m.Close()
		if _, status, _, err := m.Request(context.Background(), appapi.Mount{Name: "demo", Path: "/demo"}, "GET", "/demo", "", nil, ""); err != appapi.ErrUnavailable || status != 503 {
			t.Fatalf("non-zero exit accepted: status=%d err=%v", status, err)
		}
	})

	t.Run("stdout overflow aborts cleanly", func(t *testing.T) {
		spec := writeScript("#!/bin/sh\ndd if=/dev/zero bs=65536 count=20 2>/dev/null | tr '\\0' 'a'\n")
		m, err := Start(context.Background(), spec, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer m.Close()
		if _, status, _, err := m.Request(context.Background(), appapi.Mount{Name: "demo", Path: "/demo"}, "GET", "/demo", "", nil, ""); err != appapi.ErrUnavailable || status != 503 {
			t.Fatalf("oversized stdout accepted: status=%d err=%v", status, err)
		}
	})

	t.Run("timeout kills slow binary", func(t *testing.T) {
		spec := writeScript("#!/bin/sh\nsleep 5\n")
		m, err := Start(context.Background(), spec, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer m.Close()
		m.timeout = 80 * time.Millisecond
		start := time.Now()
		if _, status, _, err := m.Request(context.Background(), appapi.Mount{Name: "demo", Path: "/demo"}, "GET", "/demo", "", nil, ""); err != appapi.ErrUnavailable || status != 503 {
			t.Fatalf("timeout not enforced: status=%d err=%v", status, err)
		}
		if time.Since(start) > 2*time.Second {
			t.Fatalf("slow binary not killed promptly: %s", time.Since(start))
		}
	})
}

func TestExternalHTTPServiceLifecycle(t *testing.T) {
	const token = "external-service-token-0123456789abcdef"
	var handshakes atomic.Int32
	var online atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "unauthorized", 401)
			return
		}
		if !online.Load() {
			http.Error(w, "starting", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == appapi.HandshakePath {
			handshakes.Add(1)
			_ = json.NewEncoder(w).Encode(appapi.Identity{Name: "remote", Version: "1.0.0", Protocol: appapi.Version})
			return
		}
		io.WriteString(w, `{"data":{"session":"`+r.Header.Get(appapi.SessionHeader)+`","path":"`+r.URL.Path+`"}}`)
	}))
	defer srv.Close()

	// Start while upstream is still unavailable; Start succeeds and Request
	// lazily completes the handshake once the upstream comes online.
	m, err := Start(context.Background(), Spec{Name: "remote", URL: srv.URL, Token: token}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	mount := appapi.Mount{Name: "remote", Path: "/remote"}
	if _, status, _, err := m.Request(context.Background(), mount, "GET", "/remote", "", nil, ""); err != appapi.ErrUnavailable || status != 503 {
		t.Fatalf("offline upstream accepted: status=%d err=%v", status, err)
	}

	online.Store(true)
	env, status, _, err := m.Request(context.Background(), mount, "GET", "/remote/status", "", nil, "session-token-0123456789abcdef")
	if err != nil || status != 200 || env.Data["path"] != "/status" || env.Data["session"] != "session-token-0123456789abcdef" {
		t.Fatalf("lazy handshake failed: status=%d env=%+v err=%v", status, env, err)
	}
	if handshakes.Load() != 1 {
		t.Fatalf("expected 1 successful handshake, got %d", handshakes.Load())
	}
	if _, status, _, err := m.Request(context.Background(), mount, "GET", "/remote/status", "", nil, ""); err != nil || status != 200 {
		t.Fatalf("second request failed: status=%d err=%v", status, err)
	}
	if handshakes.Load() != 1 {
		t.Fatalf("handshake should be cached while healthy, got %d", handshakes.Load())
	}
}

func TestPrepareStorageIsPrivate(t *testing.T) {
	anchor := t.TempDir()
	runtimeRoot := filepath.Join(anchor, "itsy", "runtime")
	storage := filepath.Join(runtimeRoot, "apps", "demo")
	if err := prepareStorage(Spec{Name: "demo", RuntimeRoot: runtimeRoot, Storage: storage}); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{runtimeRoot, filepath.Join(runtimeRoot, "apps"), storage} {
		info, err := os.Stat(dir)
		if err != nil || info.Mode().Perm() != 0700 {
			t.Fatalf("storage mode %v %v", dir, err)
		}
	}
}

func TestPrepareStorageRejectsSymlinkedAncestor(t *testing.T) {
	anchor := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(anchor, "itsy")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	runtimeRoot := filepath.Join(anchor, "itsy", "runtime")
	storage := filepath.Join(runtimeRoot, "apps", "demo")
	if err := prepareStorage(Spec{Name: "demo", RuntimeRoot: runtimeRoot, Storage: storage}); err == nil {
		t.Fatal("symlinked ancestor accepted")
	}
	if _, err := os.Stat(filepath.Join(outside, "runtime")); !os.IsNotExist(err) {
		t.Fatal("state was created through the symlink")
	}
}

func TestPrepareStorageRejectsPermissiveDirs(t *testing.T) {
	anchor := t.TempDir()
	runtimeRoot := filepath.Join(anchor, "itsy", "runtime")
	storage := filepath.Join(runtimeRoot, "apps", "demo")
	if err := os.MkdirAll(storage, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(runtimeRoot, 0755); err != nil {
		t.Fatal(err)
	}
	if err := prepareStorage(Spec{Name: "demo", RuntimeRoot: runtimeRoot, Storage: storage}); err == nil {
		t.Fatal("permissive runtime directory accepted")
	}
	if info, err := os.Stat(runtimeRoot); err == nil && info.Mode().Perm() != 0755 {
		t.Fatal("existing user directory was chmodded")
	}
}

func TestPrepareStorageRejectsWritableContainer(t *testing.T) {
	anchor := t.TempDir()
	if err := os.Mkdir(filepath.Join(anchor, "itsy"), 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(anchor, "itsy"), 0777); err != nil {
		t.Fatal(err)
	}
	runtimeRoot := filepath.Join(anchor, "itsy", "runtime")
	storage := filepath.Join(runtimeRoot, "apps", "demo")
	if err := prepareStorage(Spec{Name: "demo", RuntimeRoot: runtimeRoot, Storage: storage}); err == nil {
		t.Fatal("world-writable container accepted")
	}
}

func TestFreezeExecutableRejectsHardlink(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "app")
	body := []byte("#!/bin/sh\nexit 0\n")
	if err := os.WriteFile(src, body, 0500); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(src, filepath.Join(dir, "second")); err != nil {
		t.Skipf("hardlinks unavailable: %v", err)
	}
	sum := sha256.Sum256(body)
	spec := Spec{Name: "demo", Executable: src, Hash: sum, Size: int64(len(body))}
	if frozen, release, err := executableFor(context.Background(), spec); err == nil {
		release()
		t.Fatalf("hardlinked executable frozen at %s", frozen)
	}
}
