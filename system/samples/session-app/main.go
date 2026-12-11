// Command session-app is an independent, standard-library example of a local
// one-shot ItsyKit app that owns its own server-side sessions. It is not part
// of ItsyKit and imports no ItsyKit package. Build the binary for your target
// platform, place it under itsy/apps/session/ with app.json, and register it
// under apps.session.
//
// ItsyKit runs this binary per request with one JSON object on stdin and reads
// one JSON response object from stdout. No port, HTTP server, bearer token, or
// background daemon is needed. The browser's opaque session token arrives in
// req.Session and is updated via the response's `session` field.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const (
	defaultTTL  = 3600
	maxSessions = 1000
	maxInput    = 256 << 10
)

type request struct {
	Name    string         `json:"name"`
	Method  string         `json:"method"`
	Path    string         `json:"path"`
	Query   string         `json:"query"`
	Fields  map[string]any `json:"fields"`
	Session string         `json:"session"`
	Storage string         `json:"storage"`
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer) error {
	var req request
	decoder := json.NewDecoder(io.LimitReader(in, maxInput))
	if err := decoder.Decode(&req); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected one JSON object")
	}
	if req.Path != "/" || req.Query != "" {
		return writeJSON(out, 503, map[string]any{"error": "Unsupported request."})
	}
	return withStore(req.Storage, func(s *store) error {
		switch req.Method {
		case "GET":
			body := map[string]any{"data": map[string]any{"authenticated": s.valid(req.Session)}}
			if req.Session != "" && !s.valid(req.Session) {
				// Clear an expired or revoked cookie with an explicit null.
				body["session"] = nil
			}
			return writeJSON(out, 200, body)
		case "POST":
			return handlePost(out, s, req)
		default:
			return writeJSON(out, 503, map[string]any{"error": "Use GET or POST."})
		}
	})
}

func handlePost(out io.Writer, s *store, req request) error {
	for name, value := range req.Fields {
		if _, ok := value.(string); !ok {
			return writeJSON(out, 422, map[string]any{"invalid": map[string]string{name: "Use a single text value."}})
		}
		if name == "_csrf" {
			return fmt.Errorf("CSRF belongs to ItsyKit")
		}
	}
	action, _ := req.Fields["action"].(string)
	switch action {
	case "login", "login-short":
		ttl := defaultTTL
		if action == "login-short" {
			ttl = 1
		}
		token, err := s.create(ttl)
		if err != nil {
			return writeJSON(out, 503, map[string]any{"error": "Could not start a session."})
		}
		return writeJSON(out, 200, map[string]any{
			"data":    map[string]any{"authenticated": true},
			"session": map[string]any{"token": token, "max_age": ttl},
		})
	case "rotate":
		if !s.valid(req.Session) {
			return writeJSON(out, 200, map[string]any{"data": map[string]any{"authenticated": false}, "session": nil})
		}
		if err := s.drop(req.Session); err != nil {
			return writeJSON(out, 503, map[string]any{"error": "Could not rotate the session."})
		}
		token, err := s.create(defaultTTL)
		if err != nil {
			return writeJSON(out, 503, map[string]any{"error": "Could not rotate the session."})
		}
		return writeJSON(out, 200, map[string]any{
			"data":    map[string]any{"authenticated": true},
			"session": map[string]any{"token": token, "max_age": defaultTTL},
		})
	case "logout":
		if err := s.drop(req.Session); err != nil {
			return writeJSON(out, 503, map[string]any{"error": "Could not end the session."})
		}
		return writeJSON(out, 200, map[string]any{"data": map[string]any{"authenticated": false}, "session": nil})
	default:
		return writeJSON(out, 422, map[string]any{
			"data":    req.Fields,
			"invalid": map[string]string{"action": "Use login, rotate or logout."},
		})
	}
}

// store is the app's own session database: a small JSON file under the private
// storage directory ItsyKit supplies. Concurrent one-shot invocations coordinate
// with an exclusive file lock on .sessions.lock.
//
// NOTE: the "login" action is a demonstration only. It performs no credential
// check and must never be treated as real authentication.
type store struct {
	path   string
	tokens map[string]int64 // token -> unix expiry
}

func withStore(dir string, fn func(*store) error) error {
	if dir != "" {
		lockFile, err := os.OpenFile(filepath.Join(dir, ".sessions.lock"), os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			return err
		}
		defer lockFile.Close()
		if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX); err != nil {
			return err
		}
		defer syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
	}
	s, err := openStore(dir)
	if err != nil {
		return err
	}
	return fn(s)
}

func openStore(dir string) (*store, error) {
	s := &store{tokens: map[string]int64{}}
	if dir == "" {
		return s, nil
	}
	s.path = filepath.Join(dir, "sessions.json")
	data, err := os.ReadFile(s.path)
	if err == nil {
		if err := json.Unmarshal(data, &s.tokens); err != nil {
			return nil, fmt.Errorf("session store is unreadable")
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("session store is unreadable")
	}
	s.expire()
	return s, nil
}

func (s *store) expire() {
	now := time.Now().Unix()
	for token, expiry := range s.tokens {
		if expiry <= now {
			delete(s.tokens, token)
		}
	}
}

func (s *store) save() error {
	if s.path == "" {
		return nil
	}
	data, err := json.Marshal(s.tokens)
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	f, err := os.CreateTemp(dir, ".sessions-")
	if err != nil {
		return err
	}
	temp := f.Name()
	defer os.Remove(temp)
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(temp, s.path); err != nil {
		return err
	}
	directory, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}

func (s *store) create(ttl int) (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw[:])
	s.expire()
	if len(s.tokens) >= maxSessions {
		return "", fmt.Errorf("session store is full")
	}
	s.tokens[token] = time.Now().Add(time.Duration(ttl) * time.Second).Unix()
	if err := s.save(); err != nil {
		delete(s.tokens, token)
		return "", err
	}
	return token, nil
}

func (s *store) valid(token string) bool {
	if token == "" {
		return false
	}
	s.expire()
	_, ok := s.tokens[token]
	return ok
}

func (s *store) drop(token string) error {
	if token == "" {
		return nil
	}
	previous, ok := s.tokens[token]
	if !ok {
		return nil
	}
	delete(s.tokens, token)
	if err := s.save(); err != nil {
		s.tokens[token] = previous
		return err
	}
	return nil
}

func writeJSON(out io.Writer, status int, body map[string]any) error {
	body["status"] = status
	return json.NewEncoder(out).Encode(body)
}
