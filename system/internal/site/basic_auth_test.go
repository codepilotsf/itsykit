package site

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBasicAuthValidation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings string
		valid    bool
	}{
		{"empty object", `"basic_auth":{}`, true},
		{"per-env credentials", `"basic_auth":{"staging":{"username":"preview","password":"secret"},"qa":{"username":"qa","password":"pass:word"}}`, true},
		{"null rejected", `"basic_auth":null`, false},
		{"flat object rejected", `"basic_auth":{"username":"u","password":"p"}`, false},
		{"invalid env key", `"basic_auth":{"STAGING":{"username":"u","password":"p"}}`, false},
		{"duplicate env key", `"basic_auth":{"staging":{"username":"u","password":"p"},"staging":{"username":"u2","password":"p2"}}`, false},
		{"missing password", `"basic_auth":{"staging":{"username":"u"}}`, false},
		{"missing username", `"basic_auth":{"staging":{"password":"p"}}`, false},
		{"empty username", `"basic_auth":{"staging":{"username":"","password":"p"}}`, false},
		{"empty password", `"basic_auth":{"staging":{"username":"u","password":""}}`, false},
		{"colon in username", `"basic_auth":{"staging":{"username":"a:b","password":"p"}}`, false},
		{"control char in password", `"basic_auth":{"staging":{"username":"u","password":"p\n"}}`, false},
		{"extra field", `"basic_auth":{"staging":{"username":"u","password":"p","realm":"x"}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t)
			put(t, root, "itsy.config.json", `{"app":{"site_name":"Test"},`+tc.settings+`}`)
			_, err := Load(root)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v", tc.valid, err)
			}
		})
	}
}

func TestBasicAuthPerEnvironmentEnforcement(t *testing.T) {
	root := fixture(t)
	put(t, root, "itsy.config.json", `{"app":{"site_name":"Preview Site"},"basic_auth":{"staging":{"username":"preview","password":"secret"}}}`)

	// Production has no basic_auth entry and remains open.
	prodProj, err := LoadEnv(root, "production")
	if err != nil {
		t.Fatal(err)
	}
	prod := NewProductionServer(prodProj, nil)
	if w := request(prod, "GET", "https://example.test/"); w.Code != 200 {
		t.Fatalf("production should be open: %d", w.Code)
	}

	// Staging requires the configured username and password on pages and assets.
	stagingProj, err := LoadEnv(root, "staging")
	if err != nil {
		t.Fatal(err)
	}
	staging := NewProductionServer(stagingProj, nil)

	for _, path := range []string{"/", "/css/main.css"} {
		w := request(staging, "GET", "https://staging.example.test"+path)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s without creds = %d, want 401", path, w.Code)
		}
		if hdr := w.Header().Get("WWW-Authenticate"); !strings.Contains(hdr, `Basic realm="Preview Site"`) {
			t.Fatalf("unexpected WWW-Authenticate: %q", hdr)
		}
	}

	// Wrong password fails.
	badReq := httptest.NewRequest("GET", "https://staging.example.test/", nil)
	badReq.SetBasicAuth("preview", "wrong")
	w := httptest.NewRecorder()
	staging.ServeHTTP(w, badReq)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password = %d, want 401", w.Code)
	}

	// Valid credentials succeed.
	goodReq := httptest.NewRequest("GET", "https://staging.example.test/", nil)
	goodReq.SetBasicAuth("preview", "secret")
	w = httptest.NewRecorder()
	staging.ServeHTTP(w, goodReq)
	if w.Code != http.StatusOK {
		t.Fatalf("valid credentials = %d, want 200", w.Code)
	}

	// RequireBasicAuth also gates wrapped handlers (such as /admin).
	wrapped := staging.RequireBasicAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	adminReq := httptest.NewRequest("GET", "https://staging.example.test/admin", nil)
	w = httptest.NewRecorder()
	wrapped.ServeHTTP(w, adminReq)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("wrapped admin without creds = %d, want 401", w.Code)
	}
	adminReq.SetBasicAuth("preview", "secret")
	w = httptest.NewRecorder()
	wrapped.ServeHTTP(w, adminReq)
	if w.Code != http.StatusOK {
		t.Fatalf("wrapped admin with creds = %d, want 200", w.Code)
	}
}
