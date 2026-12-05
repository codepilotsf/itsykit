# ItsyKit 0.23.1 release verification

Published December 5, 2026 from immutable tag `v0.23.1`
(`1041d36690fd7cdbfaef3d9f66fa7182e2bc3157`, source archive SHA-256
`4d1ca16af35ff6d0e38883eb58dfe26fc8eb822bb61a11fd786c8b3ace9586fe`).

## Summary of 0.23.1 changes

- Splits socket-activation listener validation into `activation_linux.go`
  (`SO_ACCEPTCONN == 1`) and `activation_other.go` (`SO_TYPE == SOCK_STREAM`)
  so `internal/host` socket-activation tests pass natively on macOS as well as
  Linux without relaxing Linux systemd validation.
- Builds and verifies both Apple Silicon macOS (`Go 1.27.1`) and x86-64 Linux
  (`Go 1.26.9`) natively from the same tagged source archive.

## Build provenance and checksums

- Native Linux AMD64 (`scripts/release.sh server amd64` and `client amd64`, Go
  1.26.9): full `go test ./...`, `go test -race ./...`, `go vet ./...`,
  `FLEA_REQUIRE_APP_BUNDLE=1`, `FLEA_REQUIRE_BUNDLE=1`, and fresh-site smoke
  checks passed.
- Native macOS ARM64 (`scripts/release.sh client arm64`, Go 1.27.1 on
  `seans-macbook-air-m5`): full `go test ./...`, `go test -race ./...`,
  `go vet ./...`, `FLEA_REQUIRE_APP_BUNDLE=1`, `FLEA_REQUIRE_BUNDLE=1`,
  `codesign --verify --verbose=2` (`valid on disk`, `satisfies its Designated
  Requirement`), and fresh-site smoke checks passed.

Published immutable download hashes (`https://itsykit.dev/releases/0.23.1/SHA256SUMS`):

```text
afe9dc872407a9f944615ba31fb5580c9c331469755a6109382ac9508e02ddee  itsy-darwin-arm64
3dd05fce747b4df785234e4f1b8c9b79da62af603f34146e1a2ec5d592ac979d  itsy-linux-amd64
afe9dc872407a9f944615ba31fb5580c9c331469755a6109382ac9508e02ddee  flea-darwin-arm64
3dd05fce747b4df785234e4f1b8c9b79da62af603f34146e1a2ec5d592ac979d  flea-linux-amd64
```

Embedded Linux servers:

- `itsy-server-linux-amd64`: `98f0d6cda0ae0a06e1e8dc094a9a41f98af508b45839869b268c015979d5d4af`
- `itsy-server-linux-arm64`: `a68cb043dc9ea61951bba6c39ba2cd5b88aef2e3adcaa5b3edbeb32c60d15cb7`

## Server rollout, real email check, and site deployments

- Published `/var/lib/flea/downloads/itsykit/0.23.1/` atomically under
  `/etc/flea/deploy.lock`, validated with `GOMEMLIMIT=320MiB`, restarted `flea`,
  and verified all four anonymous HTTPS downloads against `SHA256SUMS`.
- Upgraded `root@itsykit.dev` via `itsy update-server` to `ItsyKit 0.23.1`
  (`FLEA_DEPLOY=30`, SHA-256 `98f0d6cda0ae0a06e1e8dc094a9a41f98af508b45839869b268c015979d5d4af`,
  `flea.service` and `flea.socket` active, no pending journals).
- Real outbound Resend Contact email check (`scripts/contact-email-check`) ran
  on `root@itsykit.dev` in an unprivileged hardened transient systemd unit
  (`DynamicUser=yes`, `PrivateTmp=yes`, `ProtectSystem=strict`, `MemoryMax=192M`,
  `EnvironmentFile=/etc/flea/mail.env`, sending from `hello@itsykit.dev` to
  `sean@codepilot.com`): one email accepted by Resend, Contact returned 303,
  thank-you flash rendered (`366ms`, `15.1M` peak RAM), temporary directory removed.
- Reconciled and deployed the 4 remaining unpkg-importing hosted sites with
  vendored `prewind-1.3.1.css`:
  - `battertonbrokerage-main` (`battertonbrokerage.com`): `20261205-190237-72b24f2c97dc7e36c61eb1fd`
  - `codepilot-site-4-main` (`site-4.codepilot.com`): `20261205-190323-f03914f379b0d519ae43c36c`
  - `codepilot-website-main` (`codepilot.itsykit.dev`): `20261205-190408-30ee27de931f163bf2cf9db0`
  - `gestalt-haus-preview` (`preview.gh.itsykit.dev`): `20261205-190448-9e419426ef61e9a2bcd7ff96`

## Remaining hardware/credential limits

- **macOS Developer ID signing & Apple notarization**: `seans-macbook-air-m5` has
  `Developer ID Application: Codepilot, Inc (4P6DK7UMT8)`, but `codesign` returned
  `errSecInternalComponent` because the macOS login keychain is locked over
  non-interactive SSH, and no `notarytool` keychain profile is configured. The
  Mac binary retains Go's verified ad-hoc signature; interactive login-keychain
  signing, notarization, and clean-Mac Gatekeeper testing require interactive
  macOS credentials.
- **Native ARM64 Linux server acceptance**: No ARM64 Linux host is currently
  reachable (no ARM64 Linux host is configured); ARM64 Linux server binaries are
  cross-compiled from Linux AMD64.
- **Inbox receipt**: Resend provider acceptance passed; visual mailbox check of
  the test message in `sean@codepilot.com` requires the recipient's mail client.
- **`kingfloyds-main`**: Hosted at `kingfloyds.itsykit.dev` and still references
  `unpkg.com/prewindcss@1.3.1`, but its ItsyKit site repository was not found in
  Kirin's `~/Projects/` or `~/Worktrees/` (`~/Projects/king-floyds` is a Shopify
  theme checkout).
