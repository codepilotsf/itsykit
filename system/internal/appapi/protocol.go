// Package appapi implements the internal ItsyKit App Protocol foundation.
// It does not discover, launch, or publicly mount services.
package appapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"itsy/internal/formguard"
)

// Version is the current ItsyKit App Protocol. Older protocol versions are
// rejected explicitly rather than adapted.
const Version = 3
const FormLimit = 32 << 10
const RequestLimit = 6*FormLimit + (8 << 10)
const ResponseLimit = 1 << 20
const HandshakeLimit = 4 << 10
const HandshakePath = "/_itsy/handshake"

// App-owned session bridge. ItsyKit reads its own per-site/per-app cookie and
// forwards the opaque token as trusted transport metadata; it never forwards a
// browser Cookie or Authorization header. Token length and lifetime are bounded.
const (
	SessionHeader   = "X-Itsy-Session"
	SessionTokenMin = 16
	SessionTokenMax = 512
	SessionMaxAge   = 30 * 24 * 60 * 60 // seconds
)

// SessionDirective is the validated instruction an app gives ItsyKit for its
// browser cookie. Present is false when the app omitted the key entirely.
type SessionDirective struct {
	Present bool
	Clear   bool
	Token   string
	MaxAge  int
}

// EmailIntent is the bundled Contact app's declarative email delivery request.
// It is accepted only from the bundled Contact executable and never from custom
// binaries or external HTTP services.
type EmailIntent struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

// BinaryRequest is the single JSON object written to a local app binary's stdin.
type BinaryRequest struct {
	Name    string         `json:"name"`
	Method  string         `json:"method"`
	Path    string         `json:"path"`
	Query   string         `json:"query,omitempty"`
	Fields  map[string]any `json:"fields,omitempty"`
	Session string         `json:"session,omitempty"`
	Storage string         `json:"storage,omitempty"`
}

// ValidSessionToken bounds token length and restricts it to cookie-safe
// printable ASCII so it can travel in a header and a Set-Cookie value unchanged.
func ValidSessionToken(token string) bool {
	if len(token) < SessionTokenMin || len(token) > SessionTokenMax {
		return false
	}
	for i := 0; i < len(token); i++ {
		c := token[i]
		if c < 0x21 || c > 0x7e {
			return false
		}
		switch c {
		case ';', ',', '"', '\\', ' ':
			return false
		}
	}
	return true
}

// ValidateEndpoint checks that an external HTTP service URL is an origin without
// credentials, path, query or fragment, using HTTPS or an explicit loopback IP.
func ValidateEndpoint(endpoint string) (*url.URL, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return nil, fmt.Errorf("app URL must be a service origin without credentials, path, query or fragment")
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "https" && !(u.Scheme == "http" && ip != nil && ip.IsLoopback()) {
		return nil, fmt.Errorf("app URL requires HTTPS or an explicit loopback IP")
	}
	return u, nil
}

// ValidToken validates an external HTTP service bearer token.
func ValidToken(token string) bool {
	return len(token) >= 32 && len(token) <= 256 && strings.IndexFunc(token, func(r rune) bool { return r < 33 || r > 126 }) < 0
}

var envName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

// ValidEnv validates an environment name used in app source maps and deploy
// branch settings (for example dev, staging, qa, preview, production).
func ValidEnv(name string) bool {
	return envName.MatchString(name)
}

// ValidPackageName validates a local app package directory name under
// itsy/apps/<name>/.
func ValidPackageName(name string) bool {
	return len(name) <= 64 && appName.MatchString(name)
}

// DefaultTokenEnv returns the environment variable name for an external
// app's bearer token, e.g. ITSY_APP_TOKEN_BOOKING.
func DefaultTokenEnv(name string) string {
	return "ITSY_APP_TOKEN_" + strings.ToUpper(name)
}

type Identity struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Protocol int    `json:"protocol"`
}

type Envelope struct {
	Data     map[string]any    `json:"data,omitempty"`
	Invalid  map[string]string `json:"invalid,omitempty"`
	Error    string            `json:"error,omitempty"`
	Flash    map[string]string `json:"flash,omitempty"`
	Redirect string            `json:"redirect,omitempty"`
	Session  json.RawMessage   `json:"session,omitempty"`
}

// SessionDirective validates the app's session instruction. Omission leaves the
// cookie unchanged; an explicit null clears it; an object must contain exactly a
// valid opaque token and a bounded integer max_age in seconds.
func (e Envelope) SessionDirective() (SessionDirective, error) {
	raw := bytes.TrimSpace(e.Session)
	if len(raw) == 0 {
		return SessionDirective{}, nil
	}
	if string(raw) == "null" {
		return SessionDirective{Present: true, Clear: true}, nil
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := checkJSON(d, 0); err != nil {
		return SessionDirective{}, fmt.Errorf("invalid session object")
	}
	if _, err := d.Token(); err != io.EOF {
		return SessionDirective{}, fmt.Errorf("invalid session object")
	}
	// Field names are exact and case-sensitive: the documented contract is
	// `token` and `max_age`, and no aliases are accepted.
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil || len(body) != 2 {
		return SessionDirective{}, fmt.Errorf("invalid session object")
	}
	tokenRaw, ok := body["token"]
	if !ok {
		return SessionDirective{}, fmt.Errorf("invalid session object")
	}
	ageRaw, ok := body["max_age"]
	if !ok {
		return SessionDirective{}, fmt.Errorf("invalid session object")
	}
	var token string
	if len(tokenRaw) == 0 || tokenRaw[0] != '"' || json.Unmarshal(tokenRaw, &token) != nil || !ValidSessionToken(token) {
		return SessionDirective{}, fmt.Errorf("invalid session token")
	}
	// max_age must be a bare JSON integer, never a quoted string.
	if len(ageRaw) == 0 || !bareInteger.Match(ageRaw) {
		return SessionDirective{}, fmt.Errorf("invalid session lifetime")
	}
	age, err := strconv.ParseInt(string(ageRaw), 10, 32)
	if err != nil || age < 1 || age > SessionMaxAge {
		return SessionDirective{}, fmt.Errorf("invalid session lifetime")
	}
	return SessionDirective{Present: true, Token: token, MaxAge: int(age)}, nil
}

var bareInteger = regexp.MustCompile(`^-?[0-9]+$`)

// Values is a fresh top-level map. Nothing is merged into the shared Project.
func (e Envelope) Values() map[string]any {
	invalid := make(map[string]any, len(e.Invalid))
	for k, v := range e.Invalid {
		invalid[k] = v
	}
	flash := make(map[string]any, len(e.Flash))
	for k, v := range e.Flash {
		flash[k] = v
	}
	return map[string]any{"data": e.Data, "invalid": invalid, "error": e.Error, "flash": flash}
}

type Mount struct{ Name, Path string }

var appName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// ValidName reserves every built-in template namespace so an app name can never
// shadow a core template value. The built-in Blog global is guarded separately:
// apps.blog selects the bundled Blog app, so no custom package can take that
// name, and blog is a valid app name for mount validation.
func ValidName(name string) bool {
	return len(name) <= 64 && appName.MatchString(name) && !strings.Contains(" app page snip data media videos admin csrf ", " "+name+" ")
}

func publicPath(value string) bool {
	if value == "" || !strings.HasPrefix(value, "/") || path.Clean(value) != value || strings.ContainsAny(value, "\\%?#") || strings.IndexFunc(value, unicode.IsSpace) >= 0 || strings.IndexFunc(value, unicode.IsControl) >= 0 || !utf8.ValidString(value) {
		return false
	}
	for _, part := range strings.Split(value, "/") {
		if strings.HasPrefix(part, ".") || strings.HasPrefix(part, "_") || strings.Contains(strings.ToLower(part), ".html") {
			return false
		}
	}
	return true
}

func under(value, mount string) bool { return value == mount || strings.HasPrefix(value, mount+"/") }

// ValidateMounts permits site-owned pages beneath a mount, but never assets or
// core routes. core contains any additional host-owned routes (e.g. downloads).
func ValidateMounts(mounts []Mount, assets, core []string) error {
	names := map[string]bool{}
	for i, m := range mounts {
		if !ValidName(m.Name) || names[m.Name] {
			return fmt.Errorf("app names must be unique and must not use a reserved template namespace")
		}
		names[m.Name] = true
		if m.Path == "/" || !publicPath(m.Path) {
			return fmt.Errorf("app mount must be a canonical public path below the site root")
		}
		for _, reserved := range append([]string{"/admin", "/_itsy"}, core...) {
			if under(m.Path, reserved) || under(reserved, m.Path) {
				return fmt.Errorf("app mount conflicts with a core route")
			}
		}
		for _, asset := range assets {
			if under(asset, m.Path) || under(m.Path, asset) {
				return fmt.Errorf("app mount conflicts with an asset")
			}
		}
		for _, previous := range mounts[:i] {
			if under(m.Path, previous.Path) || under(previous.Path, m.Path) {
				return fmt.Errorf("app mounts overlap")
			}
		}
	}
	return nil
}

func (m Mount) ServicePath(public string) (string, error) {
	if err := ValidateMounts([]Mount{m}, nil, nil); err != nil {
		return "", err
	}
	if !publicPath(public) || !under(public, m.Path) {
		return "", fmt.Errorf("route is outside the app mount")
	}
	if public == m.Path {
		return "/", nil
	}
	return strings.TrimPrefix(public, m.Path), nil
}

// Redirects are descendants of the configured mount, never origin-relative or
// external URLs. Encoded traversal, query strings and fragments are rejected.
func (m Mount) Redirect(destination string) (string, error) {
	if destination == "" || strings.HasPrefix(destination, "/") {
		return "", fmt.Errorf("redirect must be mount-relative")
	}
	if !publicPath("/" + destination) {
		return "", fmt.Errorf("invalid redirect")
	}
	if err := ValidateMounts([]Mount{m}, nil, nil); err != nil {
		return "", err
	}
	return m.Path + "/" + destination, nil
}

type RequestError struct {
	Status  int
	Message string
}

func (e *RequestError) Error() string { return e.Message }

// DecodeForm keeps query values separate, removes only ItsyKit's verified field,
// and otherwise preserves literal names, empty strings, and repeated values.
func DecodeForm(w http.ResponseWriter, r *http.Request, guard *formguard.Guard) (map[string]any, error) {
	if r.Method != http.MethodPost {
		return nil, &RequestError{405, "Use POST to submit this form."}
	}
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || kind != "application/x-www-form-urlencoded" {
		return nil, &RequestError{415, "Use a standard form without file uploads."}
	}
	r.Body = http.MaxBytesReader(w, r.Body, FormLimit)
	// Never trust a previously merged Form supplied by another layer.
	r.Form, r.PostForm = nil, nil
	if err := r.ParseForm(); err != nil {
		return nil, &RequestError{400, "The form is too large or invalid."}
	}
	if guard == nil || guard.Verify(r, r.PostForm) != nil {
		return nil, &RequestError{403, formguard.ErrInvalid.Error()}
	}
	fields := make(map[string]any, len(r.PostForm))
	for name, values := range r.PostForm {
		if name == formguard.Field {
			continue
		}
		if !utf8.ValidString(name) {
			return nil, &RequestError{400, "Form fields must use valid UTF-8."}
		}
		for _, value := range values {
			if !utf8.ValidString(value) {
				return nil, &RequestError{400, "Form fields must use valid UTF-8."}
			}
		}
		if len(values) == 1 {
			fields[name] = values[0]
		} else {
			fields[name] = append([]string(nil), values...)
		}
	}
	return fields, nil
}

// MarshalFields validates and serializes the flat form fields object.
func MarshalFields(fields map[string]any) ([]byte, error) {
	if fields == nil {
		fields = map[string]any{}
	}
	if _, exists := fields["_csrf"]; exists {
		return nil, ErrUnavailable
	}
	for _, value := range fields {
		switch value.(type) {
		case string, []string:
		default:
			return nil, ErrUnavailable
		}
	}
	payload, err := json.Marshal(fields)
	if err != nil || len(payload) > 6*FormLimit {
		return nil, ErrUnavailable
	}
	return payload, nil
}

// ValidateEnvelope enforces the status and envelope invariants shared by both
// HTTP service responses and one-shot local binary responses.
func ValidateEnvelope(raw map[string]json.RawMessage, envelope Envelope, status int, mount Mount, method string) error {
	for key, value := range raw {
		if key == "session" || key == "status" || key == "email" {
			continue
		}
		if string(bytes.TrimSpace(value)) == "null" {
			return ErrUnavailable
		}
		if key == "flash" && len(value) > 4096 {
			return ErrUnavailable
		}
		if key == "redirect" {
			if _, err := mount.Redirect(envelope.Redirect); err != nil || status != 200 || method != "POST" {
				return ErrUnavailable
			}
		}
	}
	if status != 200 && status != 422 && status != 503 {
		return ErrUnavailable
	}
	directive, err := envelope.SessionDirective()
	if err != nil || (directive.Present && status != 200) {
		return ErrUnavailable
	}
	if (status == 200 && (len(envelope.Invalid) != 0 || envelope.Error != "")) ||
		(status == 422 && (len(envelope.Invalid) == 0 || envelope.Error != "")) ||
		(status == 503 && (envelope.Error == "" || len(envelope.Invalid) != 0)) {
		return ErrUnavailable
	}
	return nil
}

// DecodeBinaryResponse strictly decodes and validates a one-shot local binary's
// stdout JSON response. allowEmail is true only for the bundled Contact app.
func DecodeBinaryResponse(body []byte, mount Mount, method string, allowEmail bool) (Envelope, int, *EmailIntent, error) {
	var empty Envelope
	trimmed := bytes.TrimSpace(body)
	if !utf8.Valid(body) || len(trimmed) == 0 || trimmed[0] != '{' {
		return empty, 503, nil, ErrUnavailable
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	if err := checkJSON(d, 0); err != nil {
		return empty, 503, nil, ErrUnavailable
	}
	if _, err := d.Token(); err != io.EOF {
		return empty, 503, nil, ErrUnavailable
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return empty, 503, nil, ErrUnavailable
	}
	allowed := map[string]bool{
		"status": true, "data": true, "invalid": true,
		"error": true, "flash": true, "redirect": true, "session": true,
	}
	if allowEmail {
		allowed["email"] = true
	}
	status := 200
	var emailIntent *EmailIntent
	envelopeRaw := make(map[string]json.RawMessage, len(raw))
	for key, value := range raw {
		if !allowed[key] {
			return empty, 503, nil, ErrUnavailable
		}
		if key == "status" {
			clean := bytes.TrimSpace(value)
			if len(clean) == 0 || !bareInteger.Match(clean) {
				return empty, 503, nil, ErrUnavailable
			}
			parsed, err := strconv.Atoi(string(clean))
			if err != nil || (parsed != 200 && parsed != 422 && parsed != 503) {
				return empty, 503, nil, ErrUnavailable
			}
			status = parsed
			continue
		}
		if key == "email" {
			intent, err := decodeEmailIntent(value)
			if err != nil {
				return empty, 503, nil, ErrUnavailable
			}
			emailIntent = intent
			continue
		}
		envelopeRaw[key] = value
	}
	if emailIntent != nil && (status != 200 || method != "POST") {
		return empty, 503, nil, ErrUnavailable
	}
	// Re-encode only the envelope keys so decode checks strict types cleanly.
	envBytes, err := json.Marshal(envelopeRaw)
	if err != nil {
		return empty, 503, nil, ErrUnavailable
	}
	var envelope Envelope
	if err := decode(envBytes, &envelope); err != nil {
		return empty, 503, nil, ErrUnavailable
	}
	if err := ValidateEnvelope(raw, envelope, status, mount, method); err != nil {
		return empty, 503, nil, ErrUnavailable
	}
	return envelope, status, emailIntent, nil
}

func decodeEmailIntent(raw json.RawMessage) (*EmailIntent, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, fmt.Errorf("invalid email intent")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil || len(fields) != 3 {
		return nil, fmt.Errorf("invalid email intent")
	}
	var intent EmailIntent
	for _, key := range []string{"name", "email", "message"} {
		v, ok := fields[key]
		clean := bytes.TrimSpace(v)
		if !ok || len(clean) == 0 || clean[0] != '"' {
			return nil, fmt.Errorf("invalid email intent")
		}
		var text string
		if err := json.Unmarshal(clean, &text); err != nil {
			return nil, fmt.Errorf("invalid email intent")
		}
		switch key {
		case "name":
			intent.Name = text
		case "email":
			intent.Email = text
		case "message":
			intent.Message = text
		}
	}
	return &intent, nil
}

// Walk once to reject duplicate keys and excessive nesting before decoding
// typed protocol values. encoding/json alone silently accepts duplicate keys.
func checkJSON(d *json.Decoder, depth int) error {
	if depth > 64 {
		return fmt.Errorf("JSON nesting exceeds the limit")
	}
	t, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	if delim != '{' && delim != '[' {
		return fmt.Errorf("invalid JSON")
	}
	seen := map[string]bool{}
	for d.More() {
		if delim == '{' {
			key, err := d.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok || seen[name] {
				return fmt.Errorf("duplicate JSON field")
			}
			seen[name] = true
		}
		if err := checkJSON(d, depth+1); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}

func decode(body []byte, target any) error {
	trimmed := strings.TrimSpace(string(body))
	if !utf8.Valid(body) || len(trimmed) == 0 || trimmed[0] != '{' {
		return fmt.Errorf("expected a JSON object")
	}
	d := json.NewDecoder(strings.NewReader(string(body)))
	d.UseNumber()
	if err := checkJSON(d, 0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("expected one JSON object")
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return err
	}
	allowed := map[string]bool{}
	switch target.(type) {
	case *Identity:
		for _, key := range []string{"name", "version", "protocol"} {
			allowed[key] = true
		}
		if len(raw) != 3 {
			return fmt.Errorf("missing handshake fields")
		}
	case *Envelope:
		for _, key := range []string{"data", "invalid", "error", "flash", "redirect", "session"} {
			allowed[key] = true
		}
	default:
		return fmt.Errorf("unsupported protocol object")
	}
	for key, value := range raw {
		if !allowed[key] {
			return fmt.Errorf("invalid protocol field")
		}
		// An explicit null is the documented way to clear an app session, so it
		// is validated by SessionDirective rather than rejected here.
		if key == "session" {
			continue
		}
		if string(value) == "null" {
			return fmt.Errorf("invalid protocol field")
		}
		if key == "invalid" || key == "flash" {
			var messages map[string]json.RawMessage
			if err := json.Unmarshal(value, &messages); err != nil {
				return err
			}
			for _, message := range messages {
				if len(message) == 0 || message[0] != '"' {
					return fmt.Errorf("messages must be strings")
				}
			}
		}
	}
	d = json.NewDecoder(strings.NewReader(string(body)))
	d.UseNumber()
	d.DisallowUnknownFields()
	return d.Decode(target)
}
