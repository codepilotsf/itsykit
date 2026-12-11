package host

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostPerEnvironmentBasicAuth(t *testing.T) {
	dir := t.TempDir()
	writeSite := func(name string) (string, string) {
		root := filepath.Join(dir, name, "releases", "r1")
		contentFile := filepath.Join(dir, name, "content", "snips.json")
		files := map[string]string{
			"itsy.config.json": `{
  "app": {"site_name": "Preview"},
  "admin": {"emails": ["owner@example.test"]},
  "basic_auth": {
    "staging": {"username": "preview", "password": "secret"}
  }
}`,
			"site/index.html":   "<h1>{app.site_name}</h1>",
			"site/css/main.css": "body { color: black; }",
			"itsy/snips.json":   `{}`,
		}
		for path, body := range files {
			file := filepath.Join(root, path)
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(body), 0644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.MkdirAll(filepath.Dir(contentFile), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(contentFile, []byte(`{}`), 0600); err != nil {
			t.Fatal(err)
		}
		return root, contentFile
	}
	stagingRoot, stagingContent := writeSite("demo-staging")
	prodRoot, prodContent := writeSite("demo")

	data, err := json.Marshal(Config{
		Listen: "127.0.0.1:8080",
		Sites: map[string]string{
			"staging.example.test": stagingRoot,
			"prod.example.test":    prodRoot,
		},
		Content: map[string]string{
			"staging.example.test": stagingContent,
			"prod.example.test":    prodContent,
		},
		SiteEnvs: map[string]string{
			"demo-staging": "staging",
			"demo":         "production",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "server.json")
	if err := os.WriteFile(cfgPath, data, 0644); err != nil {
		t.Fatal(err)
	}
	_, handler, err := Load(cfgPath, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}

	req := func(host, path, user, pass string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = host
		if user != "" || pass != "" {
			r.SetBasicAuth(user, pass)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}

	// Staging blocks pages, assets, and /admin without valid credentials.
	for _, path := range []string{"/", "/css/main.css", "/admin"} {
		w := req("staging.example.test", path, "", "")
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("staging %s without auth: got %d", path, w.Code)
		}
		if !strings.HasPrefix(w.Header().Get("WWW-Authenticate"), "Basic ") {
			t.Fatalf("staging %s missing Basic challenge: %q", path, w.Header().Get("WWW-Authenticate"))
		}
		w = req("staging.example.test", path, "preview", "wrong")
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("staging %s wrong password: got %d", path, w.Code)
		}
	}

	// Staging allows pages, assets, and /admin with valid credentials.
	if w := req("staging.example.test", "/", "preview", "secret"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Preview") {
		t.Fatalf("staging / with valid auth: %d %q", w.Code, w.Body.String())
	}
	if w := req("staging.example.test", "/css/main.css", "preview", "secret"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "color: black") {
		t.Fatalf("staging asset with valid auth: %d", w.Code)
	}
	if w := req("staging.example.test", "/admin", "preview", "secret"); w.Code == http.StatusUnauthorized {
		t.Fatalf("staging /admin with valid auth still returned 401")
	}

	// Health endpoint remains accessible on the staging host without auth.
	if w := req("staging.example.test", HealthPath, "", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"ready"`) {
		t.Fatalf("staging health endpoint blocked: %d %q", w.Code, w.Body.String())
	}

	// Production host has no basic_auth entry and stays publicly accessible.
	if w := req("prod.example.test", "/", "", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Preview") {
		t.Fatalf("production / should be public: %d", w.Code)
	}
}
