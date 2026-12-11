package site

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"itsy/internal/appapi"
)

// BasicAuthCredentials holds plaintext HTTP Basic Auth credentials for one
// environment.
type BasicAuthCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func decodeBasicAuth(raw json.RawMessage) (map[string]BasicAuthCredentials, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, fmt.Errorf("basic_auth must be an object keyed by environment")
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, fmt.Errorf("basic_auth must be an object keyed by environment")
	}
	result := map[string]BasicAuthCredentials{}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("basic_auth is invalid")
		}
		env, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("basic_auth is invalid")
		}
		if _, dup := result[env]; dup {
			return nil, fmt.Errorf("basic_auth has duplicate environment %q", env)
		}
		if !appapi.ValidEnv(env) {
			return nil, fmt.Errorf("basic_auth environment %q must be lowercase letters, digits, hyphens or underscores", env)
		}
		var rawEntry json.RawMessage
		if err := dec.Decode(&rawEntry); err != nil {
			return nil, fmt.Errorf("basic_auth.%s must be an object with username and password", env)
		}
		cred, err := decodeBasicAuthEntry(rawEntry)
		if err != nil {
			return nil, fmt.Errorf("basic_auth.%s: %w", env, err)
		}
		result[env] = cred
	}
	if endTok, err := dec.Token(); err != nil || endTok != json.Delim('}') {
		return nil, fmt.Errorf("basic_auth is invalid")
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("basic_auth is invalid")
	}
	return result, nil
}

func decodeBasicAuthEntry(raw json.RawMessage) (BasicAuthCredentials, error) {
	var cred BasicAuthCredentials
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return cred, fmt.Errorf("must be an object with username and password")
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return cred, fmt.Errorf("must be an object with username and password")
	}
	seen := map[string]bool{}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return cred, fmt.Errorf("invalid credentials object")
		}
		key, ok := keyTok.(string)
		if !ok || seen[key] || (key != "username" && key != "password") {
			return cred, fmt.Errorf("must contain only username and password")
		}
		seen[key] = true
		var val string
		if err := dec.Decode(&val); err != nil {
			return cred, fmt.Errorf("%s must be a string", key)
		}
		if key == "username" {
			cred.Username = val
		} else {
			cred.Password = val
		}
	}
	if endTok, err := dec.Token(); err != nil || endTok != json.Delim('}') {
		return cred, fmt.Errorf("invalid credentials object")
	}
	if _, err := dec.Token(); err != io.EOF {
		return cred, fmt.Errorf("invalid credentials object")
	}
	if !seen["username"] || !seen["password"] {
		return cred, fmt.Errorf("username and password are required")
	}
	if cred.Username == "" || !utf8.ValidString(cred.Username) || strings.ContainsRune(cred.Username, ':') || strings.IndexFunc(cred.Username, unicode.IsControl) >= 0 {
		return cred, fmt.Errorf("username must be non-empty text without ':' or control characters")
	}
	if cred.Password == "" || !utf8.ValidString(cred.Password) || strings.IndexFunc(cred.Password, unicode.IsControl) >= 0 {
		return cred, fmt.Errorf("password must be non-empty text without control characters")
	}
	return cred, nil
}

func basicAuthRealm(p *Project) string {
	raw := "Restricted"
	if p != nil {
		if name, ok := p.App["site_name"].(string); ok && strings.TrimSpace(name) != "" {
			raw = strings.TrimSpace(name)
		}
	}
	var b strings.Builder
	for _, r := range raw {
		if r == '"' || r == '\\' || unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	if b.Len() == 0 {
		return "Restricted"
	}
	return b.String()
}

func (p *Project) basicAuthCredentials() (BasicAuthCredentials, bool) {
	if p == nil || len(p.BasicAuth) == 0 {
		return BasicAuthCredentials{}, false
	}
	cred, ok := p.BasicAuth[p.Env]
	return cred, ok
}

func checkBasicAuth(w http.ResponseWriter, r *http.Request, p *Project) bool {
	cred, required := p.basicAuthCredentials()
	if !required {
		return true
	}
	user, pass, ok := r.BasicAuth()
	userMatch := subtle.ConstantTimeCompare([]byte(user), []byte(cred.Username))
	passMatch := subtle.ConstantTimeCompare([]byte(pass), []byte(cred.Password))
	if ok && (userMatch&passMatch) == 1 {
		return true
	}
	w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Basic realm="%s", charset="UTF-8"`, basicAuthRealm(p)))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
	return false
}

// RequireBasicAuth wraps next with this site's active environment basic_auth
// check, if configured.
func (s *Server) RequireBasicAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		p := s.project
		s.mu.RUnlock()
		if !checkBasicAuth(w, r, p) {
			return
		}
		next.ServeHTTP(w, r)
	})
}
