# Session app

An independent, standard-library example of a local one-shot ItsyKit app that
owns its own server-side sessions. It imports no ItsyKit package and is not part
of the ItsyKit binary. Use it to see and exercise the full local-binary
contract: `stdin`/`stdout` JSON, form fields, private `storage`, and the
`session` cookie bridge.

> The `login` action is a demonstration only. It performs no credential check and
> must never be treated as real authentication.

## What it does

- `GET /` returns `{"status":200,"data":{"authenticated":true|false}}` for the
  browser's opaque token read from `req.Session`. An expired or unknown token is
  cleared with `"session": null`.
- `POST /` accepts a flat JSON object in `req.Fields` with an `action` field:
  - `login` sets a session with `max_age` 3600.
  - `login-short` sets a one-second session (for expiry checks).
  - `rotate` revokes the current token and issues a new one.
  - `logout` clears the session with `session: null`.
  - anything else returns `422` with a field message.
- Sessions persist to `sessions.json` in the private `storage` directory ItsyKit
  passes in each request, coordinated across concurrent one-shot invocations
  with an exclusive `flock` on `.sessions.lock`. Expiry is enforced by the app,
  not by ItsyKit. Writes are durable and fail closed: if the store cannot be
  written, the request fails with `503` instead of silently dropping the change.
  The store is bounded to 1000 live sessions.

The token appears only in the `session` value ItsyKit consumes; it is never
placed in `data`, templates, URLs or logs.

## Execution contract

ItsyKit executes the binary on demand per request (no port, no HTTP server, no
background daemon):

- `stdin`: one JSON object with `name`, `method`, `path`, `query`, `fields`,
  `session`, and `storage`.
- `stdout`: one JSON response object with `status` (`200`, `422`, or `503`) and
  envelope keys (`data`, `invalid`, `error`, `flash`, `redirect`, `session`).
- Environment: `LANG=C` only; `stderr` is discarded.

## Build and register

A package declares one executable per platform, keyed `<goos>-<goarch>`. Build
for every platform you run (your development host and the server), then place
the manifest and the built files under the site:

```sh
go build -o /path/to/site/itsy/apps/session/session-darwin-arm64 ./samples/session-app   # your Mac
GOOS=linux GOARCH=amd64 go build -o /path/to/site/itsy/apps/session/session-linux-amd64 ./samples/session-app
```

```text
site/itsy/apps/session/app.json
site/itsy/apps/session/session-darwin-arm64
site/itsy/apps/session/session-linux-amd64
```

The manifest lists exactly the platforms you built:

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

Enable it in the site's `itsy.config.json`:

```json
{
  "apps": {
    "session": {"path": "/session", "source": "session"}
  }
}
```

Create `site/session/index.html`. A form posts to `/session` and includes
`{csrf}`; page values use `{session.data.*}` and `{session.invalid.*}`. Restart
`itsy dev` after rebuilding the binary.

The manifest is validated at load. ItsyKit rejects a mismatched name or
protocol, a non-executable, symlinked or hardlinked file, a file that is not a
native binary for its declared platform, a path that escapes the package,
unknown manifest fields, and a package that does not provide an executable for
the running platform. The deployment preflight checks the immutable staged
snapshot and rejects a package that does not provide the server's platform, or
provides a mislabeled one, before anything is uploaded.

## Notes

- App storage lives in ItsyKit's private per-site runtime directory (beside
  admin sessions), outside every immutable release, and is excluded from
  releases and backups. Back it up yourself.
- Concurrent one-shot invocations share the `storage` directory, so coordinate
  writes with file locking or SQLite.
- An app session never grants ItsyKit admin or editor access.
