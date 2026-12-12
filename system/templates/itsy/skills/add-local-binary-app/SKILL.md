---
name: add-local-binary-app
description: Build, package and verify a custom local binary app in an ItsyKit site using App Protocol 3. Use for native executables that receive form submissions or render page data on demand.
---

# Add a local binary app

Inspect the site's config, page routes and existing app packages. Choose a free
app key and mount. The delivery checker in the public guide registers the `routes`
package at `/delivery` and exposes its results under `delivery`.

## Package and mount

1. Keep source outside `site/` and the runtime package. Build a native executable
   for each development and server OS/architecture. For a standalone Go file,
   run `mkdir -p itsy/apps/routes`, then
   `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o itsy/apps/routes/routes-linux-amd64 ./routes.go`.
   Adapt the target for the machine that will run it.
2. Put this manifest in `itsy/apps/routes/app.json`. Set its name to the package
   directory, even when the configured app key differs. Use exactly these keys,
   a printable version (1–64 bytes), and a platform-to-basename map containing
   only files you supply. Use regular files with a single link and executable
   permissions on each binary.

   ```json
   {"name":"routes","version":"0.1.0","protocol":3,"executable":{"linux-amd64":"routes-linux-amd64"}}
   ```
3. Merge `{"path":"/delivery","source":"routes"}` into `apps.delivery` in
   `itsy.config.json`. Create `site/delivery/index.html` and a page for each GET
   route. Use a URL-encoded form with `method="post" action="/delivery"`. Itsy inserts its hidden field automatically.
   On 0.24.0 or earlier, include `{csrf}` inside the form. Display escaped values such as `{delivery.data.message}` and
   `{delivery.invalid.zip}`.

## Implement the executable

Each request starts a fresh process with no command-line arguments after the
executable name. Its working directory contains Itsy's frozen copy. The
environment contains only `LANG=C`. Read one UTF-8 JSON object from stdin
(up to 200 KiB), write one JSON object to stdout and exit 0 within 15 seconds.
Use stdout only for the response. Itsy discards stderr.

```json
{"name":"delivery","method":"POST","path":"/","fields":{"zip":"02139"},"storage":"/private/path/to/delivery"}
```

- `name` is the configured app key. `method` is GET or POST (HEAD arrives as
  GET). `path` starts at the mount, so `/delivery/details` arrives as `/details`.
- An optional `query` contains the raw GET query without its question mark.
  POST URLs must omit the query. The form body limit is 32 KiB.
- `fields` contains submitted strings or arrays of strings for repeated names.
  Itsy checks and removes its CSRF field. Treat missing `fields` as empty.
  An explicitly submitted blank field is an empty string.
- Optional `session` is the visitor's opaque app token. Look up and validate
  the app-owned session before using it. Persist mutable state under the supplied
  `storage` directory. Coordinate concurrent processes with transactions or
  file locking. Site backups exclude this directory. The delivery checker reads
  `days.json` here on each valid POST. For example, `{"02139":"Thursdays"}`
  assigns that ZIP code to the Thursday route. Provision the file on each site.

### Return a result

| Outcome | Example stdout |
| --- | --- |
| Render a page (default status 200) | `{"data":{"message":"We deliver to 02139 on Thursdays."}}` |
| Report invalid form fields | `{"status":422,"invalid":{"zip":"Enter a five-digit ZIP code."}}` |
| Report a temporary failure | `{"status":503,"error":"We can't check delivery right now."}` |
| Redirect after a successful POST | `{"redirect":"thanks","flash":{"notice":"Saved."}}` |

Use only these exact top-level keys: `status` (integer 200, 422 or 503),
`data` (object of JSON values), `invalid` and `flash` (objects of string
messages), `error` and `redirect` (strings), and `session`. A 422 requires
field errors and a 503 requires a nonempty error message. Omit both on success. Redirects must name a clean mount-relative path such as `thanks`.
Create its destination page. Flash is limited to 4 KiB.

Only a 200 response can set a session with
`"session":{"token":"<opaque cookie-safe token>","max_age":86400}` or clear it
with `"session":null`. Omit the key to keep the current cookie. Generate a
random token (16–512 cookie-safe ASCII characters) and set an integer lifetime
of 1–2592000 seconds. The app owns expiry and revocation.

Keep output within 1 MiB. Duplicate keys, unknown keys, trailing output,
timeouts and nonzero exits produce a generic unavailable response.

## Verify through the site

Pipe representative GET and POST objects into the executable and inspect stdout.
Run `itsy status`, then start `itsy dev` and open the mount. Submit the actual
form with valid and invalid input and check the rendered values. Restart dev
after rebuilding a binary or changing its configuration. The worked example
is in the [Local binary apps guide](https://itsykit.dev/docs/apps/local-binaries).
