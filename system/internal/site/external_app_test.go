package site

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"itsy/internal/appapi"
)

func TestAppSourceValidation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings string
		env      string
		valid    bool
	}{
		{"loopback url string", `"apps":{"api":{"path":"/api","source":"http://127.0.0.1:5000"}}`, "dev", true},
		{"https url string", `"apps":{"api":{"path":"/api","source":"https://api.example.test"}}`, "production", true},
		{"env map matches dev", `"apps":{"api":{"path":"/api","source":{"dev":"http://127.0.0.1:5000","staging":"https://staging.example.test","production":"https://api.example.test"}}}`, "dev", true},
		{"env map matches staging", `"apps":{"api":{"path":"/api","source":{"dev":"http://127.0.0.1:5000","staging":"https://staging.example.test","production":"https://api.example.test"}}}`, "staging", true},
		{"env map missing active env", `"apps":{"api":{"path":"/api","source":{"dev":"http://127.0.0.1:5000","production":"https://api.example.test"}}}`, "qa", false},
		{"missing source on custom app", `"apps":{"api":{"path":"/api"}}`, "dev", false},
		{"null source", `"apps":{"api":{"path":"/api","source":null}}`, "dev", false},
		{"empty source string", `"apps":{"api":{"path":"/api","source":""}}`, "dev", false},
		{"empty source object", `"apps":{"api":{"path":"/api","source":{}}}`, "dev", false},
		{"duplicate env key", `"apps":{"api":{"path":"/api","source":{"dev":"http://127.0.0.1:5000","dev":"http://127.0.0.1:5001"}}}`, "dev", false},
		{"invalid env key", `"apps":{"api":{"path":"/api","source":{"DEV":"http://127.0.0.1:5000"}}}`, "dev", false},
		{"non-string env value", `"apps":{"api":{"path":"/api","source":{"dev":123}}}`, "dev", false},
		{"insecure remote http", `"apps":{"api":{"path":"/api","source":"http://api.example.test"}}`, "dev", false},
		{"localhost hostname rejected", `"apps":{"api":{"path":"/api","source":"http://localhost:5000"}}`, "dev", false},
		{"url with path rejected", `"apps":{"api":{"path":"/api","source":"https://api.example.test/v1"}}`, "dev", false},
		{"url with credentials rejected", `"apps":{"api":{"path":"/api","source":"https://user:pass@api.example.test"}}`, "dev", false},
		{"invalid package name", `"apps":{"api":{"path":"/api","source":"../escape"}}`, "dev", false},
		{"old mount key rejected", `"apps":{"api":{"mount":"/api","source":"https://api.example.test"}}`, "dev", false},
		{"old url key rejected", `"apps":{"api":{"path":"/api","url":"https://api.example.test"}}`, "dev", false},
		{"old dev_url key rejected", `"apps":{"api":{"path":"/api","source":"https://api.example.test","dev_url":"http://127.0.0.1:5000"}}`, "dev", false},
		{"old token_env key rejected", `"apps":{"api":{"path":"/api","source":"https://api.example.test","token_env":"CUSTOM"}}`, "dev", false},
		{"blog with source", `"apps":{"blog":{"path":"/api","source":"blog"}}`, "dev", false},
		{"contact with source", `"apps":{"contact":{"path":"/api","source":"contact","email":{"to":"owner@example.test"}}}`, "dev", false},
		{"custom app with email", `"apps":{"api":{"path":"/api","source":"http://127.0.0.1:5000","email":{"to":"owner@example.test"}}}`, "dev", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t)
			put(t, root, "api/index.html", `<p>{api.data.message}</p>`)
			put(t, root, "itsy.config.json", `{"app":{"site_name":"Test"},`+tc.settings+`}`)
			_, err := LoadEnv(root, tc.env)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v", tc.valid, err)
			}
		})
	}
}

func TestExternalHTTPAppRoundTripAcrossEnvironments(t *testing.T) {
	const prodToken = "prod-external-app-token-0123456789abcdef"
	const stagingToken = "staging-external-token-0123456789abcdef0"
	const devToken = "dev-external-app-token-0123456789abcdef0"
	const sessionVal = "session-token-0123456789abcdef"

	newService := func(expectedToken, label string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+expectedToken {
				http.Error(w, "unauthorized", 401)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == appapi.HandshakePath {
				_ = json.NewEncoder(w).Encode(appapi.Identity{Name: "booking", Version: "1.0.0", Protocol: appapi.Version})
				return
			}
			if r.Method == "GET" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{
						"label":   label,
						"session": r.Header.Get(appapi.SessionHeader),
					},
				})
				return
			}
			var fields map[string]any
			if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
				http.Error(w, "bad json", 400)
				return
			}
			name, _ := fields["name"].(string)
			if name == "" {
				w.WriteHeader(422)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data":    fields,
					"invalid": map[string]string{"name": "Enter a name."},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"redirect": "done",
				"flash":    map[string]string{"notice": "Booked for " + name + " (" + label + ")"},
				"session":  map[string]any{"token": sessionVal, "max_age": 300},
			})
		}))
	}

	prodSrv := newService(prodToken, "prod")
	defer prodSrv.Close()
	stagingSrv := newService(stagingToken, "staging")
	defer stagingSrv.Close()
	devSrv := newService(devToken, "dev")
	defer devSrv.Close()

	root := fixture(t)
	put(t, root, "itsy.config.json", `{"app":{"site_name":"Test"},"apps":{"booking":{"path":"/booking","source":{"dev":"`+devSrv.URL+`","staging":"`+stagingSrv.URL+`","production":"`+prodSrv.URL+`"}}}}`)
	put(t, root, "booking/index.html", `<p id="label">{booking.data.label}</p><p id="sess">{booking.data.session}</p><p id="err">{booking.invalid.name}</p><form method="post" action="/booking">{csrf}<input name="name"></form>`)
	put(t, root, "booking/done.html", `<p>{booking.flash.notice}</p>`)
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("ITSY_APP_TOKEN_BOOKING="+devToken+"\n"), 0600); err != nil {
		t.Fatal(err)
	}

	// Dev server loads with env="dev" and reads .env when env var is unset.
	t.Setenv("ITSY_APP_TOKEN_BOOKING", "")
	os.Unsetenv("ITSY_APP_TOKEN_BOOKING")
	devProject := mustLoad(t, root)
	devServer := NewServer(devProject)
	stopDev := devServer.StartApps(context.Background(), nil, nil)
	defer stopDev()

	getReq := httptest.NewRequest("GET", "http://127.0.0.1:3000/booking", nil)
	getReq.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	devServer.ServeHTTP(w, getReq)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `<p id="label">dev</p>`) {
		t.Fatalf("dev GET failed: %d %s", w.Code, w.Body.String())
	}
	formCookie := w.Result().Cookies()[0]
	csrf := formToken(w.Body.String())

	postReq := httptest.NewRequest("POST", "http://127.0.0.1:3000/booking", strings.NewReader(url.Values{"_csrf": {csrf}, "name": {"Sam"}}.Encode()))
	postReq.RemoteAddr = "127.0.0.1:12345"
	postReq.Header.Set("Origin", "http://127.0.0.1:3000")
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postReq.AddCookie(formCookie)
	pw := httptest.NewRecorder()
	devServer.ServeHTTP(pw, postReq)
	if pw.Code != 303 || pw.Header().Get("Location") != "/booking/done" {
		t.Fatalf("dev POST failed: %d %s", pw.Code, pw.Body.String())
	}

	// Staging environment picks the staging URL from the same source map.
	t.Setenv("ITSY_APP_TOKEN_BOOKING", stagingToken)
	stagingProject, err := LoadEnv(root, "staging")
	if err != nil {
		t.Fatal(err)
	}
	stagingServer := NewProductionServer(stagingProject, nil)
	stopStaging := stagingServer.StartApps(context.Background(), nil, nil)
	defer stopStaging()
	w = request(stagingServer, "GET", "https://staging.example.test/booking")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `<p id="label">staging</p>`) {
		t.Fatalf("staging GET failed: %d %s", w.Code, w.Body.String())
	}

	// Production server ignores .env and picks the production URL.
	os.Unsetenv("ITSY_APP_TOKEN_BOOKING")
	prodProject, err := LoadEnv(root, "production")
	if err != nil {
		t.Fatal(err)
	}
	prodServer := NewProductionServer(prodProject, nil)
	stopProdNoToken := prodServer.StartApps(context.Background(), nil, nil)
	if w = request(prodServer, "GET", "https://example.test/booking"); w.Code != 503 {
		t.Fatalf("production must not read .env token: got %d", w.Code)
	}
	if home := request(prodServer, "GET", "https://example.test/"); home.Code != 200 {
		t.Fatalf("missing external app token broke ordinary page: %d", home.Code)
	}
	stopProdNoToken()

	t.Setenv("ITSY_APP_TOKEN_BOOKING", prodToken)
	stopProd := prodServer.StartApps(context.Background(), nil, nil)
	defer stopProd()
	w = request(prodServer, "GET", "https://example.test/booking")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `<p id="label">prod</p>`) {
		t.Fatalf("prod GET failed: %d %s", w.Code, w.Body.String())
	}
	authReq := httptest.NewRequest("GET", "https://example.test/booking", nil)
	authReq.AddCookie(&http.Cookie{Name: "__Host-itsy-session-booking", Value: sessionVal})
	aw := httptest.NewRecorder()
	prodServer.ServeHTTP(aw, authReq)
	if aw.Code != 200 || !strings.Contains(aw.Body.String(), `<p id="sess">`+sessionVal+`</p>`) {
		t.Fatalf("prod session forwarding failed: %d %s", aw.Code, aw.Body.String())
	}
}

// TestSourceDecouplesSiteNameFromLocalPackage proves a site app key (and its
// path, storage, and cookie) can point to a differently named local binary
// package, and mix local binaries with URLs across environments.
func TestSourceDecouplesSiteNameFromLocalPackage(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the sample custom app")
	}
	exe := buildSessionApp(t)
	root := fixture(t)
	put(t, root, "itsy.config.json", `{"app":{"site_name":"Test"},"apps":{"portal":{"path":"/members","source":{"dev":"session_pkg","production":"https://portal.example.test"}}}}`)
	put(t, root, "itsy/apps/session_pkg/app.json", `{"name":"session_pkg","version":"0.1.0","protocol":3,"executable":{"`+runtime.GOOS+"-"+runtime.GOARCH+`":"session"}}`)
	copyExecutable(t, exe, filepath.Join(root, "itsy", "apps", "session_pkg", "session"))
	put(t, root, "members/index.html", `<p id="state">{portal.data.authenticated}</p><form method="post" action="/members">{csrf}<input name="action" value="login"></form>`)

	// Dev resolves to the local package "session_pkg", but storage is scoped to "portal".
	devProj, err := LoadEnv(root, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if !devProj.HasLocalCustomApps() {
		t.Fatal("dev should resolve portal to a local package")
	}
	if got, want := devProj.appPackages["portal"].Storage, filepath.Join(root, "itsy", "runtime", "apps", "portal"); got != want {
		t.Fatalf("storage = %q, want %q", got, want)
	}

	s := NewProductionServer(devProj, nil)
	stop := s.StartApps(context.Background(), nil, nil)
	defer stop()

	w := request(s, "GET", "https://example.test/members")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `<p id="state">false</p>`) {
		t.Fatalf("initial GET failed: %d %s", w.Code, w.Body.String())
	}
	formCookie := w.Result().Cookies()[0]
	csrf := formToken(w.Body.String())
	postReq := httptest.NewRequest("POST", "https://example.test/members", strings.NewReader(url.Values{"_csrf": {csrf}, "action": {"login"}}.Encode()))
	postReq.Header.Set("Origin", "https://example.test")
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postReq.AddCookie(formCookie)
	pw := httptest.NewRecorder()
	s.ServeHTTP(pw, postReq)
	if pw.Code != 200 || cookieNamed(pw, "__Host-itsy-session-portal") == nil {
		t.Fatalf("decoupled app login failed: %d cookies=%v body=%s", pw.Code, pw.Result().Cookies(), pw.Body.String())
	}

	// Production resolves the same app to the HTTPS URL (no local package needed).
	prodProj, err := LoadEnv(root, "production")
	if err != nil {
		t.Fatal(err)
	}
	if prodProj.HasLocalCustomApps() {
		t.Fatal("production should resolve portal to an external URL, not a local package")
	}
}
