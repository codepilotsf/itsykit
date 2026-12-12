# ItsyKit apps

An app adds dynamic behavior to an ItsyKit site at a public URL mount. ItsyKit
owns the public page, the HTML form, CSRF protection, redirects, flash, session
cookies, template rendering and email delivery. The app owns its own logic and
validates its own fields.

ItsyKit App Protocol (version 3) supports two app backends behind the same HTML
template contract:

- **Local binary app:** Build a native executable, place a validated
  package under `itsy/apps/<package>/`, and set `apps.<name>.source` to
  `"<package>"`. ItsyKit runs the binary on demand per request, passes one JSON
  object on `stdin`, reads one JSON response on `stdout`, and lets the process
  exit. No port, HTTP server, bearer token, or idle daemon is needed.
- **JSON API service:** Set `apps.<name>.source` to an HTTP/HTTPS origin
  (for example `http://127.0.0.1:5000` for a local Python, Rails, Node or Go
  service, or `https://api.example.com` for a remote API). ItsyKit authenticates
  with a bearer token from `ITSY_APP_TOKEN_<UPPERCASE_NAME>`, verifies
  `GET /_itsy/handshake`, and forwards requests over HTTP.
- **Per-environment sources:** `source` can also be a JSON object mapping
  environment names (`"dev"`, `"staging"`, `"qa"`, `"production"`, etc.) to
  local package names or URLs. `itsy dev` runs as `"dev"`; a deployed site runs
  as its `deploy.branches.<branch>.env` (default `"production"`).

Contact ships bundled as a local binary app and is enabled only by
`apps.contact`. Blog is a built-in core content app enabled by `apps.blog`.

Proposed future app work lives in [planning/apps.md](agents/planning/apps.md) and
must not be read as shipped behavior.

## Contents

1. [What an app is](#what-an-app-is)
2. [Support at a glance](#support-at-a-glance)
3. [Enable Contact](#enable-contact)
4. [The Contact form and templates](#the-contact-form-and-templates)
5. [Two boundaries: browser form and app call](#two-boundaries-browser-form-and-app-call)
6. [Local binary apps](#local-binary-apps)
7. [JSON API services](#json-api-services-and-per-environment-sources)
8. [Response envelope](#response-envelope)
9. [Status codes and browser outcomes](#status-codes-and-browser-outcomes)
10. [Redirects, mounts and flash](#redirects-mounts-and-flash)
11. [Manifest, version and protocol](#manifest-version-and-protocol)
12. [App-owned sessions](#app-owned-sessions)
13. [Limits](#limits)

## What an app is

Three roles, and only one of them knows the other two:

- **The visitor** sees an ordinary HTML page and submits an ordinary form.
- **ItsyKit** serves the page, checks CSRF and Origin, passes a small JSON
  request to the app (over `stdin` for local binaries or HTTP for external
  services), receives a small JSON response back, then renders the page,
  redirects, updates cookies or shows an error. ItsyKit never runs app business
  logic.
- **The app** receives JSON, decides what to do, and returns JSON. It does not
  render pages and does not send email itself.

An app is not a general application framework, a database or a job queue. ItsyKit
keeps public pages static and sends only the data an app needs. Values returned
by an app are request-local: they are never written into the published site or
compiled as template source.

App responses are bound under the app's name. Contact mounted at `/contact`
returns values under `contact.data.*`, `contact.invalid.*`, `contact.error` and
`contact.flash.*`.

## Support at a glance

| Capability | Status today |
| --- | --- |
| Contact app: bundled local binary app, deliver one email | Shipped |
| Contact mount path, recipient and optional sender | Shipped |
| ItsyKit App Protocol v3 (`itsy` wire identifiers) | Shipped |
| Custom local binary apps under `itsy/apps/<package>/` (`source`) | Shipped |
| External HTTP/HTTPS services via `apps.<name>.source` (string or env map) | Shipped |
| App-owned server-side sessions (`session`, `X-Itsy-Session`) | Shipped |
| Public SDK or importable helper package | Not available |
| Package registry or automatic downloads | Not supported |
| Database, storage or uploads provided by ItsyKit | Not part of the contract |

## Enable Contact

Contact sends a visitor's message to one email address. It has no database,
inbox, uploads, automatic replies or delivery queue.

Merge this into `itsy.config.json`, preserving your other settings:

```json
{
  "apps": {
    "contact": {
      "path": "/contact",
      "email": {"to": "owner@example.com"}
    }
  }
}
```

- `path` is required and must be a canonical public path below the site root,
  for example `/contact` or `/deep/contact`. It cannot be `/`, cannot overlap an
  asset or another app path, and cannot conflict with `/admin`, `/_itsy` or
  `/releases`.
- `email.to` is required and must be one email address.
- `email.from` is optional and overrides the server's default sender. It must be
  authorized by your mail provider.
- Credentials never belong here.

Create the app's pages at the mount and a mount-relative `thank-you` page:

- `site/contact/index.html`
- `site/contact/thank-you.html`

Do not also create `site/contact.html`. `itsy new --starter` includes both
pages but leaves `apps` disabled until you choose a recipient. Remove the
`apps.contact` entry to disable the app. Restart dev after changing app
settings; deployment activates production settings.

`dev.email_preview` opens local submissions as private browser previews without
sending. For real delivery, turn preview off and run `itsy email`. Production
requires HTTPS and a configured provider. Provider acceptance does not guarantee
inbox delivery.

## The Contact form and templates

Use an ordinary HTML form that posts to the configured Contact path:

```html
<form method="post" action="/contact">
  {#if contact.error}<p role="alert">{contact.error}</p>{/if}
  <label>Name <input name="name" required maxlength="100"
    value="{contact.data.name}" aria-describedby="name-feedback"></label>
  <p id="name-feedback">{contact.invalid.name}</p>
  <label>Email <input name="email" type="email" required maxlength="254"
    value="{contact.data.email}" aria-describedby="email-feedback"></label>
  <p id="email-feedback">{contact.invalid.email}</p>
  <label>Message <textarea name="message" required maxlength="5000"
    aria-describedby="message-feedback">{contact.data.message}</textarea></label>
  <p id="message-feedback">{contact.invalid.message}</p>
  <div hidden><label>Leave empty <input name="website" tabindex="-1"
    autocomplete="off"></label></div>
  <button type="submit">Send message</button>
</form>
```

ItsyKit inserts the hidden `_csrf` input when it renders an HTML form that posts to a configured app. GET forms and forms with an external submission destination do not receive a token. ItsyKit checks the visitor
cookie, the token and the exact Origin before forwarding, then removes `_csrf`
from the JSON. Tokens expire after 24 hours or a full ItsyKit restart; reload an
expired form. Template reloads keep tokens valid. Admin forms keep their own
unchanged protection.

Contact's fields:

| Field | Rule |
| --- | --- |
| `name` | Required string, trimmed, up to 100 characters, no control characters |
| `email` | Required string, trimmed, one plain email address, up to 254 characters |
| `message` | Required string, trimmed, up to 5,000 characters, no NUL |
| `website` | Optional spam trap, never redisplayed |

Fields must be valid UTF-8 and single strings. Unknown or repeated fields fail
validation. A filled spam trap with otherwise valid fields follows the success
flow without sending mail. Forms are URL-encoded and bounded to 32 KiB; there
are no uploads, no query-supplied form settings and no nested field decoding.

At a nested mount such as `/deep/contact`, use the matching pages and form
action. Success always goes to `/deep/contact/thank-you`, not `/thank-you`.
Destinations are app behavior, not configuration and not visitor input.

The site's private `mailers/contact.email.html` and `.email.txt` render the
message. They receive `email.name`, `email.address`, `email.message` and public
`app.*` values. They cannot choose recipient, sender, subject or Reply-To.

## Two boundaries: browser form and app call

Keep these two boundaries separate:

1. **Browser to ItsyKit.** The visitor requests a page or submits an HTML form.
   ItsyKit checks CSRF, Origin, method, content type, size and (for Contact) the
   rate limit. ItsyKit never sends the browser's cookies or `Authorization`
   header to the app.
2. **ItsyKit to app.** ItsyKit strips the mount from the path, removes `_csrf`,
   and sends the request JSON either to a local binary's `stdin` or to an
   external HTTP service.

| Browser request | App call | Result |
| --- | --- | --- |
| `GET /contact` | none | Render the empty form |
| `POST /contact` | `POST /` | Validate and attempt delivery |
| `GET /contact/thank-you` | none | Render the thank-you page and any flash |
| `GET /contact/list` | none | `404`; Contact only mounts the form and thank-you |

Contact's two read-only pages are fixed in ItsyKit and never invoke the binary,
and only Contact's mount accepts a `POST`. A custom app (local binary or
external HTTP service) may read on `GET`: any page that exists below its mount
invokes the app with the request method and query so the app can render state
(for example, whether a session is signed in). `HEAD` is passed to the app as
`GET` and the browser receives headers only. A `GET` on a path with no template
page is `404`.

Mount stripping is generic: the mount itself maps to `/` and descendant paths
keep their suffix. `GET /articles?page=2` passes path `/` and query `page=2`,
preserving repeated parameters. ItsyKit matches mounts on path-segment
boundaries, so `/articles` never captures `/articles-extra`.

Form encoding rules (for `POST`):

- Browser forms must be `application/x-www-form-urlencoded`. A query string on a
  `POST` is rejected with `400`.
- `_csrf` belongs to ItsyKit. It is verified and removed, never forwarded.
- A name submitted once becomes a JSON string. A name submitted more than once
  becomes an array of strings.
- A submitted empty field stays `""`. A missing field or unchecked checkbox is
  absent.
- Field names are literal (`address.city` and `items[0]` stay those exact keys).
- Values are always strings or arrays of strings; ItsyKit never coerces types.
- Form fields JSON is bounded to 192 KiB (six times the 32 KiB form limit).

## Local binary apps

Any `apps.<name>` entry other than `blog` or `contact` requires `path` and
`source`. When `source` (or the active environment's value in a `source` object)
is a package name rather than a URL, ItsyKit loads the **local binary app**
packaged under `itsy/apps/<package>/`.

Runtime storage is always scoped by the site's app key `<name>`
(`itsy/runtime/apps/<name>/`), so `<name>` and `<package>` do not have to match
and the same local binary can serve multiple app paths with separate storage
and session cookies.

ItsyKit never starts an idle background process and opens no port for local
binaries. At startup (`itsy dev` or production host startup), ItsyKit validates
and freezes the verified executable copy and prepares the private `Storage`
directory. The executable receives no command-line arguments after its name.
On each request, ItsyKit runs the binary with:

- Stripped environment: `LANG=C` only.
- Working directory: the private frozen executable directory.
- `stderr`: discarded (so private payloads never enter logs).
- `stdin`: one JSON object (`BinaryRequest`), bounded to 200 KiB:

```json
{
  "name": "session",
  "method": "POST",
  "path": "/",
  "fields": {"action": "login"},
  "session": "<opaque-token-if-present>",
  "storage": "/abs/path/to/itsy/runtime/apps/session"
}
```

- `name`: configured app name.
- `method`: `"GET"` or `"POST"` (`HEAD` arrives as `"GET"`).
- `path`: mount-stripped route, e.g. `"/"` or `"/profile"`.
- `query`: raw query string without `?`, omitted when empty.
- `fields`: flat form-fields object on `POST`, omitted when empty and on `GET`.
- `session`: opaque browser session token if present and valid, omitted otherwise.
- `storage`: absolute path to the private `0700` runtime storage directory
  (`<site>/itsy/runtime/apps/<name>/` in development,
  `<data>/sites/<name>/itsy/runtime/apps/<name>/` in production). Survives
  deployments; excluded from releases and site backups.

The binary writes **one JSON response object** to `stdout` (bounded to 1 MiB)
and exits with status `0`:

```json
{
  "status": 200,
  "data": {"message": "Hello, Sam"}
}
```

- `status` is optional and defaults to `200` when omitted. If provided, it must
  be a bare integer `200`, `422` or `503`.
- All other keys follow the standard [Response envelope](#response-envelope).
- A non-zero exit code, timeout (15 seconds), oversized `stdout` (> 1 MiB), or
  malformed JSON is treated as a generic `503` unavailable error.
- Because concurrent requests invoke separate OS processes, use file locking
  (such as `flock` or SQLite) when mutating files in `storage`.

### Minimal local binary example (Go)

```go
package main

import (
	"encoding/json"
	"os"
)

type request struct {
	Method string         `json:"method"`
	Path   string         `json:"path"`
	Fields map[string]any `json:"fields"`
}

func main() {
	var req request
	if err := json.NewDecoder(os.Stdin).Decode(&req); err != nil {
		os.Exit(1)
	}
	if req.Method == "GET" {
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
			"status": 200,
			"data":   map[string]any{"greeting": "Ready"},
		})
		return
	}
	name, _ := req.Fields["name"].(string)
	if name == "" {
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
			"status":  422,
			"data":    map[string]any{"name": name},
			"invalid": map[string]string{"name": "Enter your name."},
		})
		return
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
		"status":   200,
		"redirect": "thank-you",
		"flash":    map[string]string{"notice": "Thanks, " + name + "."},
	})
}
```

For a fuller runnable sample with persistent app-owned sessions and file
locking, see [`samples/session-app`](../samples/session-app).

### Packaging and validation rules

Place the compiled native binaries and `app.json` under `itsy/apps/<package>/`:

```text
itsy/apps/example/app.json
itsy/apps/example/example-darwin-arm64
itsy/apps/example/example-linux-amd64
```

```json
{
  "apps": {
    "example": {
      "path": "/example",
      "source": "example"
    }
  }
}
```

At load time, ItsyKit enforces:

- `app.json` must be one JSON object (max 64 KiB) with exact keys `name`,
  `version`, `protocol` (`3`) and `executable`, with no duplicate, trailing,
  unknown or case-variant fields.
- `name` must match the source package directory and follow `^[a-z][a-z0-9_]*$`.
  The configured app key must also avoid
  reserved template namespaces (`app`, `page`, `snip`, `data`, `media`, `videos`,
  `admin`, `csrf`).
- `executable` maps `<goos>-<goarch>` to one confined basename in the same
  directory (never `app.json`, `data`, dotfiles, or paths containing `/`/`..`).
- `app.json` and every declared executable must be a single-link regular file
  (no symlinks or hardlinks). The running platform's binary must be executable
  and carry a valid native binary header (ELF on Linux, Mach-O on macOS).
- At startup, ItsyKit re-opens the executable confined, verifies its size and
  SHA-256 against the load-time digest, and copies it to a private `0500` file
  before execution.
- Production sites with local custom binaries require a managed content snapshot
  (so `storage` lives outside immutable releases).

## JSON API services and per-environment sources

To connect an app path to a service already running on a port (a local Python,
Rails, Node or Go server, or a remote HTTPS API), set `source` to an origin URL
in `itsy.config.json`:

```json
{
  "apps": {
    "booking": {
      "path": "/booking",
      "source": "https://api.example.com"
    }
  }
}
```

To use different sources across environments (including mixing local binaries
and external URLs), pass an object keyed by environment name:

```json
{
  "apps": {
    "booking": {
      "path": "/booking",
      "source": {
        "dev": "http://127.0.0.1:5000",
        "staging": "booking_staging",
        "qa": "https://qa-api.example.com",
        "production": "https://api.example.com"
      }
    }
  }
}
```

- **Environment selection:** `itsy dev` always runs as `"dev"`. A deployed site
  runs as its `deploy.branches.<branch>.env` (default `"production"` when
  omitted), stored per site in `server.json`. If `source` is an object and the
  active environment is missing, loading and deployment fail clearly.
- **URL rules:** Every URL source must be a bare origin (`scheme://host[:port]`)
  with no userinfo, path, query or fragment. It must use `https://`, or `http://`
  with an explicit loopback IP (`127.0.0.1` or `[::1]`). Plain `http://localhost`
  or non-loopback `http://` is rejected.
- **Bearer token:** Tokens never go in `itsy.config.json`. ItsyKit reads the
  token (32 to 256 printable ASCII characters) from
  `ITSY_APP_TOKEN_<UPPERCASE_NAME>` (for example `ITSY_APP_TOKEN_BOOKING`). Set
  it in `.env` or your shell environment for `itsy dev`, and in the server
  environment in production (production never reads `.env`). Process environment
  variables take precedence over `.env` in dev.
- External HTTP apps do not use `itsy/apps/<package>/` and do not require local
  managed storage.

### HTTP wire contract

ItsyKit calls external services over HTTP/HTTPS with these rules:

- **Authorization.** Every ItsyKit-to-service call carries
  `Authorization: Bearer <token>`. Browser cookies and `Authorization` headers
  are never forwarded.
- **Handshake.** Before forwarding requests (and after any transport error),
  ItsyKit calls `GET /_itsy/handshake` with `Authorization: Bearer <token>`. The
  service must authenticate the bearer token first and reply `200` with
  `Content-Type: application/json` and:
  ```json
  {"name": "booking", "version": "1.0.0", "protocol": 3}
  ```
  `name` must match the configured app, `protocol` must equal `3`, and `version`
  must be non-empty. If the external service starts after ItsyKit, ItsyKit
  verifies the handshake lazily on the next request.
- **Request body.** `POST` requests send `Content-Type: application/json` with
  the flat form-fields object directly (no request wrapper):
  ```json
  {"name": "Alex", "email": "alex@example.com"}
  ```
  `GET` requests carry no body and preserve the mount-stripped path and query.
- **Session header.** If the visitor has a valid app session cookie, ItsyKit
  sends the opaque token in `X-Itsy-Session`.
- **Content type and redirects.** Responses must use
  `Content-Type: application/json` with no `Content-Encoding`. Upstream HTTP
  redirects are not followed.
- **No POST retries.** Request bodies are sent non-rewindably so the HTTP
  transport never retries a `POST`.

### Minimal external HTTP service example (Go)

```go
package main

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	token := os.Getenv("ITSY_APP_TOKEN_BOOKING")
	if len(token) < 32 {
		log.Fatal("set ITSY_APP_TOKEN_BOOKING to at least 32 characters")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/_itsy/handshake", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r, token) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"name": "booking", "version": "0.1.0", "protocol": 3,
		})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r, token) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, map[string]any{
				"data": map[string]any{"status": "Open"},
			})
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var fields map[string]any
		if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		name, _ := fields["name"].(string)
		if name == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"data":    map[string]any{"name": name},
				"invalid": map[string]string{"name": "Enter your name."},
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"redirect": "thank-you",
			"flash":    map[string]string{"notice": "Booked for " + name + "."},
		})
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:5000", mux))
}

func authorized(r *http.Request, token string) bool {
	got := []byte(r.Header.Get("Authorization"))
	want := []byte("Bearer " + token)
	return subtle.ConstantTimeCompare(got, want) == 1
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
```

## Response envelope

Both local binaries and external HTTP services return **one JSON object**. These
six envelope keys are shared by both transports (local binaries also accept the
optional `status` integer):

| Key | JSON type | Purpose | Template path |
| --- | --- | --- | --- |
| `data` | object | App-owned values | `<app>.data.*` |
| `invalid` | object of string to string | Validation messages per field | `<app>.invalid.*` |
| `error` | string | One operational failure message | `<app>.error` |
| `flash` | object of string to string | Temporary messages | `<app>.flash.*` |
| `redirect` | string | Mount-relative destination | Not exposed to templates |
| `session` | object or `null` | App-owned browser cookie instruction | Not exposed to templates |

Rules for the envelope:

- The body must be a single JSON object. Empty bodies, `null`, arrays or
  trailing tokens are invalid.
- Unknown keys are invalid, including case variants like `DATA`.
- An explicit `null` for any envelope key is invalid, except `session: null` on
  a `200` response (which clears the cookie).
- `invalid` and `flash` values must be strings. Inside `data`, any JSON is
  allowed, including nested objects, arrays, numbers, booleans and `null`.
- `flash`, serialized, must be at most 4,096 bytes.
- Duplicate JSON keys are invalid.
- Nesting is limited to 64 levels.
- Total response size is bounded to 1 MiB.

## Status codes and browser outcomes

ItsyKit accepts three application statuses and maps everything else to a safe
unavailable result. The envelope must match the status:

| Status | Envelope requirement | Meaning |
| --- | --- | --- |
| `200` | no `invalid`, no `error` | Success or an app-rendered read |
| `422` | at least one `invalid`, no `error` | Validation failure |
| `503` | an `error`, no `invalid` | Operational failure |

Any other status, malformed body, unknown envelope key, wrong content type,
non-zero exit or transport error is replaced by a generic `503` with the message
"This app is temporarily unavailable. Please try again later." No upstream
diagnostic is shown to the visitor.

Browser outcomes:

- `GET`/`HEAD` on Contact's read-only routes renders the page with `200` without
  invoking the binary.
- A successful `POST` returning `redirect` becomes a browser `303` to the
  destination, with flash stored for the next render.
- A `422` re-renders the same page with status `422`.
- A `503` re-renders the page with status `503` and `<app>.error`.
- Form failures before any app call use `400`, `403`, `405` or `415`.
- Contact rate limiting returns `429` with `Retry-After: 900`.

## Redirects, mounts and flash

- `redirect` is a **mount-relative** path. `"thank-you"` at mount `/contact`
  becomes `/contact/thank-you`. A leading `/`, a full URL, `..`, an encoded
  traversal, a query string or a fragment is rejected. The destination page must
  exist in the site, and `redirect` is only honored on a `POST` returning `200`.
- Flash is private and bound to the visitor, host, app and destination. It uses
  `__Host-itsy-flash-<app>` in production (and a site-scoped dev cookie in
  development). It is consumed only by a successful `GET` render, expires after
  five minutes or restart, and is capped at 256 messages per site.
- App pages are served `Cache-Control: private, no-store`. App values are
  escaped as values and never compiled as template source.

## Manifest, version and protocol

- **Protocol** is the wire contract, an integer. The current ItsyKit App
  Protocol is `3` (v1 and v2 are rejected; there is no fallback).
- **App version** is the app's own release string, for example `0.1.0`.
- **Manifest** (`itsy/apps/<name>/app.json`) describes a local binary package:

```json
{
  "name": "session",
  "version": "0.1.0",
  "protocol": 3,
  "executable": {
    "darwin-arm64": "session-darwin-arm64",
    "linux-amd64": "session-linux-amd64"
  }
}
```

## App-owned sessions

The app owns session storage, authentication, expiry, revocation and token
generation. ItsyKit adds no session database and keeps no app session data. It
bridges the browser and the app:

- On each request, ItsyKit reads its own per-site, per-app cookie and forwards
  the opaque token to the app (`req.Session` in `stdin` for local binaries, or
  the `X-Itsy-Session` header for external HTTP services). It never forwards a
  browser `Cookie` or `Authorization` header, and the token is never put into
  templates, logs, URLs or public JSON.
- The app's response may include `session`:

| `session` value | Effect |
| --- | --- |
| omitted | Leave the cookie unchanged |
| `null` | Clear the cookie |
| `{"token":"<opaque>","max_age":<seconds>}` | Set or rotate the cookie |

Rules ItsyKit enforces before changing any cookie:

- `session` is accepted only on a `200` response. On `422` or `503` it is a
  service failure and no cookie changes.
- `token` is a JSON string of 16 to 512 bytes from cookie-safe printable ASCII
  (no spaces, `;`, `,`, `"` or `\`).
- `max_age` is a bare JSON integer from `1` to `2592000` (30 days).
- The object has exactly `token` and `max_age`, spelled exactly that way.

ItsyKit owns the cookie name and attributes. In production the name is
`__Host-itsy-session-<app>` with `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`
and no `Domain`; in trusted HTTP development a site-specific name
(`itsy_dev_session_<site>_<app>`) is used so two sites on one loopback host
never share a cookie. Malformed or duplicate cookies fail closed and forward no
token. An app session never grants ItsyKit admin or editor access.

## Limits

- **Bounds:** POST form 32 KiB; form fields JSON 192 KiB; binary stdin request
  200 KiB; handshake response 4 KiB; app response 1 MiB; flash 4,096 bytes.
- **Deadlines:** Handshake 2 seconds; ordinary app call (binary or HTTP) 15
  seconds.
- **Concurrency:** At most 4 calls in flight per app and 64 across the ItsyKit
  process (shared across local binaries and external HTTP apps). Excess calls
  fail immediately with the generic `503` unavailable result.
- **Isolation:** Local binary confinement and stripped environment are not an OS
  sandbox. Loopback HTTP is not an OS sandbox against other processes running as
  the same user.
- **Storage and backups:** Local app `storage` is excluded from releases and
  site backups; back it up separately.
- **Email:** Only the bundled Contact app can request email delivery through
  ItsyKit's site-bound capability. Custom binaries and external HTTP apps cannot
  emit email delivery requests.

For the bundled Contact app's operational contract, see
[Contact](../apps/contact/README.md).
