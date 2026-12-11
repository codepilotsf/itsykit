package appapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

var ErrUnavailable = fmt.Errorf("This app is temporarily unavailable. Please try again later.")
var totalCalls = make(chan struct{}, 64)

// AcquireGlobalSlot reserves one of the process-wide 64 in-flight app calls so
// local one-shot binaries and external HTTP services share one concurrency bound.
func AcquireGlobalSlot() (func(), bool) {
	select {
	case totalCalls <- struct{}{}:
		return func() { <-totalCalls }, true
	default:
		return nil, false
	}
}

type Client struct {
	base                      url.URL
	name, token               string
	http                      *http.Client
	slots                     chan struct{}
	ready                     atomic.Bool
	handshakeMu               sync.Mutex
	timeout, handshakeTimeout time.Duration
}

// New accepts an administrator-provisioned service origin, never visitor data.
// Credentials are supplied separately, not included in URLs or site JSON.
func New(endpoint, name, token string) (*Client, error) {
	u, err := ValidateEndpoint(endpoint)
	if err != nil {
		return nil, err
	}
	if !ValidName(name) || !ValidToken(token) {
		return nil, fmt.Errorf("app name or private credential is invalid")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DisableCompression = true
	transport.MaxConnsPerHost = 4
	transport.MaxIdleConnsPerHost = 4
	transport.MaxResponseHeaderBytes = 16 << 10
	return &Client{base: *u, name: name, token: token, slots: make(chan struct{}, 4), timeout: 15 * time.Second, handshakeTimeout: 2 * time.Second, http: &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (c *Client) Close() { c.ready.Store(false); c.http.CloseIdleConnections() }

func (c *Client) Ready() bool { return c.ready.Load() }

// EnsureReady verifies the remote service handshake if not yet ready.
// Concurrent callers serialize on handshakeMu so startup or recovery does not
// stampede the upstream service.
func (c *Client) EnsureReady(ctx context.Context) error {
	if c.ready.Load() {
		return nil
	}
	c.handshakeMu.Lock()
	defer c.handshakeMu.Unlock()
	if c.ready.Load() {
		return nil
	}
	return c.Handshake(ctx)
}

func (c *Client) call(ctx context.Context, method, route, query string, payload []byte, limit int64, timeout time.Duration, sessionToken string) (int, []byte, error) {
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	default:
		return 0, nil, ErrUnavailable
	}
	releaseGlobal, ok := AcquireGlobalSlot()
	if !ok {
		return 0, nil, ErrUnavailable
	}
	defer releaseGlobal()
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	u := c.base
	u.Path = route
	u.RawQuery = query
	var body io.Reader
	// Use a non-rewindable reader: the transport must not retry a POST.
	if payload != nil {
		body = io.LimitReader(bytes.NewReader(payload), int64(len(payload)))
	}
	r, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return 0, nil, ErrUnavailable
	}
	r.Header.Set("Authorization", "Bearer "+c.token)
	r.Header.Set("Accept", "application/json")
	// The app's own opaque session token rides as trusted metadata, never as a
	// browser Cookie or Authorization header, and only when it is well formed.
	if ValidSessionToken(sessionToken) {
		r.Header.Set(SessionHeader, sessionToken)
	}
	if payload != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(r)
	if err != nil {
		// Require a fresh handshake after a transport error so a restarted or
		// replaced upstream service is re-verified before serving requests.
		c.ready.Store(false)
		return 0, nil, ErrUnavailable
	}
	defer response.Body.Close()
	kind, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || kind != "application/json" || response.Header.Get("Content-Encoding") != "" {
		return 0, nil, ErrUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return 0, nil, ErrUnavailable
	}
	return response.StatusCode, data, nil
}

func (c *Client) Handshake(ctx context.Context) error {
	_, err := c.HandshakeIdentity(ctx)
	return err
}

// HandshakeIdentity verifies and returns the running service's declared
// identity.
func (c *Client) HandshakeIdentity(ctx context.Context) (Identity, error) {
	c.ready.Store(false)
	status, body, err := c.call(ctx, "GET", HandshakePath, "", nil, HandshakeLimit, c.handshakeTimeout, "")
	var identity Identity
	if err != nil || status != 200 || decode(body, &identity) != nil || identity.Name != c.name || identity.Protocol != Version || identity.Version == "" {
		return Identity{}, ErrUnavailable
	}
	c.ready.Store(true)
	return identity, nil
}

// Request returns only validated envelopes and mount-confined redirects.
func (c *Client) Request(ctx context.Context, mount Mount, method, publicPath, query string, fields map[string]any) (Envelope, int, error) {
	return c.RequestWithSession(ctx, mount, method, publicPath, query, fields, "")
}

// RequestWithSession is Request plus the app-owned session token read from
// ItsyKit's own cookie. The token is validated again here before it is forwarded.
func (c *Client) RequestWithSession(ctx context.Context, mount Mount, method, publicPath, query string, fields map[string]any, sessionToken string) (Envelope, int, error) {
	var empty Envelope
	if !ValidSessionToken(sessionToken) {
		sessionToken = ""
	}
	if !c.ready.Load() || mount.Name != c.name || len(query) > FormLimit || (method != "GET" && method != "POST") {
		return empty, 503, ErrUnavailable
	}
	route, err := mount.ServicePath(publicPath)
	if err != nil {
		return empty, 503, ErrUnavailable
	}
	var payload []byte
	if method == "POST" {
		payload, err = MarshalFields(fields)
		if err != nil {
			return empty, 503, ErrUnavailable
		}
	} else if fields != nil {
		return empty, 503, ErrUnavailable
	}
	status, body, err := c.call(ctx, method, route, query, payload, ResponseLimit, c.timeout, sessionToken)
	var envelope Envelope
	if err != nil || decode(body, &envelope) != nil {
		return empty, 503, ErrUnavailable
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal(body, &raw) != nil {
		return empty, 503, ErrUnavailable
	}
	if err := ValidateEnvelope(raw, envelope, status, mount, method); err != nil {
		return empty, 503, ErrUnavailable
	}
	return envelope, status, nil
}
