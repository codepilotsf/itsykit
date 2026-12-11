# Contact

Send a visitor's message to one email address using an ordinary HTML form.
Contact uses the ItsyKit App Protocol (version 3). It runs as a bundled local
one-shot binary with no database, inbox, uploads, automatic replies, persistent
daemon or open port. Admin sign-in and editing remain in ItsyKit core.

This is the included app's operational contract. For the general app model,
local one-shot binaries, external HTTP services, and app-owned sessions, see
[ItsyKit apps](../../docs/apps.md).

## Enable it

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

`email.to` is required. Optional `email.from` overrides the server's default
sender, for example `support@example.com`; the address must be authorized by
Resend. The visitor's address is Reply-To only. Credentials never belong here.
Remove the `apps.contact` entry to disable the app. No `{app ...}` tag is needed.

Create `site/contact/index.html` and `site/contact/thank-you.html`, using your
normal layout. `itsy new example --starter` includes both, but leaves apps
disabled until you choose a recipient. Do not also create `site/contact.html`.
Restart dev after changing app settings; deployment activates production settings.
Configure Contact under `apps.contact` with `path` and `email`.

With `dev.email_preview` on, local submissions open as private browser previews
without being sent. For real delivery, turn preview off and run `itsy email`.
Production requires HTTPS and Resend. Provider acceptance does not guarantee
inbox delivery. Local tests/previews do not establish real delivery acceptance.

## Form

```html
<form method="post" action="/contact">
  {csrf}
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

`{csrf}` writes the whole hidden `_csrf` input. ItsyKit does not scan forms or
inject it automatically. It checks the visitor cookie, token and exact Origin
before invoking Contact, then removes `_csrf` from the JSON. Tokens expire after
24 hours or a full ItsyKit restart; reload an expired form. Template reloads
keep tokens valid. Admin forms have their own unchanged protection.

| Field | Rule |
| --- | --- |
| `name` | Required string, trimmed, up to 100 characters, no control characters |
| `email` | Required string, trimmed, one plain email address, up to 254 characters |
| `message` | Required string, trimmed, up to 5,000 characters, no NUL |
| `website` | Optional spam trap, never redisplayed |

Fields must be valid UTF-8 and scalar strings. Unknown or repeated fields fail
validation. A filled spam trap with otherwise valid fields follows the success
flow without sending mail. URL-encoded forms only, bounded to 32 KiB; no uploads,
query-supplied form settings or nested field decoding.

## Routes and JSON

| Browser request | Binary call | Result |
| --- | --- | --- |
| `GET /contact` | None | Render empty form |
| `POST /contact` | `POST /` via `stdin` | Validate and attempt delivery |
| `GET /contact/thank-you` | None | Render thank-you and available flash |

`HEAD` renders without a body and never consumes flash. Other routes below this
mount return `404`. Read-only Contact pages never execute the binary.

At mount `/deep/contact`, use the corresponding templates and form action.
Success always goes to `/deep/contact/thank-you`, not `/thank-you`. Destinations
are app behavior, not expressions in config and not selected by visitor input.

On `POST`, ItsyKit passes one JSON object on `stdin`:

```json
{"name":"contact","method":"POST","path":"/","fields":{"name":"Alex","email":"alex@example.com","message":"Hello","website":""}}
```

On valid non-spam submission, Contact writes one JSON object to `stdout`:

```json
{"status":200,"redirect":"thank-you","flash":{"notice":"Your message was sent."},"email":{"name":"Alex","email":"alex@example.com","message":"Hello"}}
```

For a spam-trap submission, Contact omits `email` and returns the same `200`
redirect and flash.

ItsyKit delivers the validated email through its own site-bound capability, then
turns the `200` response into a browser `303`. The thank-you page may display
`{contact.flash.notice}` alongside a static acknowledgment. Flash is private,
bound to the visitor, host, app and destination, and consumed only by a
successful `GET` render. Failed renders, `HEAD` and unrelated pages do not
consume it. It expires after five minutes or restart. Storage is capped at 256
messages/site; when full, success still redirects without flash. Concurrent tabs
share one app flash cookie (`__Host-itsy-flash-contact` in production): the last
response cookie wins. These pages are `private, no-store`.

Validation returns status `422`, with named messages and safe values:

```json
{"status":422,"data":{"name":"Alex","email":"invalid","message":"Hello"},"invalid":{"email":"Enter a valid email address."}}
```

ItsyKit re-renders the same page with status `422`. Operational delivery
failures return `503` and an `error` string. ItsyKit preserves bounded
`name`/`email`/`message` fields; it never redisplays spam traps, provider errors
or credentials. App data is escaped as values, never compiled as template
source.

## Email and process boundaries

ItsyKit renders the site's private `mailers/contact.email.html` and `.email.txt`.
They receive `email.name`, `email.address`, `email.message` and public `app.*`
values. They cannot select recipients, sender, subject or Reply-To.

The build bundles a separate Contact executable for its own platform. ItsyKit
extracts one checksum-verified private copy (`0500`) shared by its enabled sites
and executes it on demand only when a `POST` arrives. There is no persistent
background Contact process, no open port, no VPS compiler and no per-site
executable copy. The child receives `LANG=C` only, no provider environment and
no network listener; `stderr` is discarded. Normal shutdown removes the
extracted executable once all sites release it.

ItsyKit enforces the site-bound email capability directly after Contact returns
a validated `email` intent: the intent must match the currently admitted
submission exactly and is single-use. Custom binaries and external HTTP apps
cannot use the `email` capability field.

Limits are three valid submissions/IP/site/15 minutes, 20/site/hour, one active
submission/site, and a shared four active sends/200 sends per server hour. At
most 1,024 IP buckets/site are retained. Site/IP admission failures return `429`;
unavailable global delivery capacity returns a safe `503`. Aliases share limits;
forwarded headers never select the IP. Limits reset on ItsyKit restart. Login
mail has separate limits but shares provider quota. Delivery has a 10-second
deadline and binary execution has a 15-second deadline. Bodies, responses and
concurrent calls are bounded; there is no queue. Processes are not OS sandboxes.
