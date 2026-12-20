// Command session-app is an independent, standard-library example of a local
// binary app that owns its own server-side sessions. It is not part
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
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const (
	defaultTTL = 3600
	maxInput   = 256 << 10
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

func writeJSON(out io.Writer, status int, body map[string]any) error {
	body["status"] = status
	return json.NewEncoder(out).Encode(body)
}
