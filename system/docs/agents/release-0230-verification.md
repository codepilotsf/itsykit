# ItsyKit 0.23.0 release verification

Published December 5, 2026 from immutable tag `v0.23.0`
(`32c81393f19fd6e99601dcd150442b97d1a95105`, source archive SHA-256
`f9030925ffa80c015c2061556c52b955547b38415d4df2a5b25342617ec1e229`).
Website channel advance commit: `e609b60a54806e8aca5621603d14168c209336b4`.

## Summary of 0.23.0 changes

- Bundles Prewind 1.3.1 locally in `site/css/prewind-1.3.1.css` for generated
  sites and the public website, removing the runtime `unpkg.com` stylesheet
  dependency.
- Completes ItsyKit branding (`itsykit.dev`, 8-bit wordmark/mark/favicons,
  GitHub repository references) across CLI, server, starter templates and
  framework documentation; archives 0.13.0 to 0.21.0 release summaries into
  `docs/agents/release-history.md` and removes superseded handoff files.
- Ships systemd socket activation (retaining HTTP/HTTPS listeners across
  deployments and server upgrades) and declarative per-branch `domain_redirects`
  under deployment protocol 30 (app protocol remains 2).

## Build provenance and checksums

Built with Go 1.26.9 (`CGO_ENABLED=0`, `-trimpath`) on Kirin (`linux/amd64`):

- Native Linux AMD64 (`scripts/release.sh server amd64` and
  `scripts/release.sh client amd64`): full `go test ./...`, `go test -race ./...`,
  `go vet ./...`, `FLEA_REQUIRE_APP_BUNDLE=1`, `FLEA_REQUIRE_BUNDLE=1`, and
  fresh-site `new`/`status` smoke checks passed.
- macOS ARM64 (`itsy-darwin-arm64`): cross-compiled on Kirin (`GOOS=darwin
  GOARCH=arm64`) with matching `darwin-arm64` Contact bundle and identical
  embedded Linux servers while `seans-macbook-air-m5` was initially asleep.
  Once awake, native Mac ARM64 (`Go 1.27.1`) verified anonymous HTTPS install
  from `https://itsykit.dev/install.sh`, SHA-256 match, `codesign --verify
  --verbose=2` (`valid on disk`, `satisfies its Designated Requirement`),
  `itsy new` + `prewind-1.3.1.css` + `itsy status`, already-current `itsy update`,
  `0.22.0` -> `0.23.0` self-update, and normal Mac CLI update
  (`/Users/sean/.local/bin/itsy`, prior `0.22.0` backed up under
  `/Users/sean/itsyweb-releases/0.23.0/before/`). On native Mac `go test ./...`,
  all packages passed except two Linux systemd socket-activation subprocess tests
  in `internal/host` (`TestActivatedConnectionsSurviveRestart` and
  `TestActivatedHTTPOnlyRejectsHTTPS`); production Linux servers passed full
  `internal/host` normal and `-race` tests.

Published immutable download hashes (`https://itsykit.dev/releases/0.23.0/SHA256SUMS`):

```text
5ba9ce192d40c5b72e6875cb1c654aaa7d7e96d8c9121397d1640b54d6087b0b  itsy-darwin-arm64
4dec45aae1c9af064950a59b0e45a46bfdac798bb2d845650cba089b6768c6ec  itsy-linux-amd64
5ba9ce192d40c5b72e6875cb1c654aaa7d7e96d8c9121397d1640b54d6087b0b  flea-darwin-arm64
4dec45aae1c9af064950a59b0e45a46bfdac798bb2d845650cba089b6768c6ec  flea-linux-amd64
```

Embedded Linux servers:

- `itsy-server-linux-amd64`: `33591feddc046edef9ae4d9275dd732081ad5c16cf2c73dbd93f992d0485d11e`
- `itsy-server-linux-arm64`: `4bc30050fb8db0eaaf0d7d20f922d1afc44b8399c8d336f54d57253a82cb744f`

## Server rollout, public channel and site deployments

- Published `/var/lib/flea/downloads/itsykit/0.23.0/` atomically under
  `/etc/flea/deploy.lock`, validated with `GOMEMLIMIT=320MiB`, restarted
  `flea.service`, and verified all four anonymous HTTPS downloads against
  `SHA256SUMS` plus unchanged `0.22.0/SHA256SUMS`.
- Upgraded `root@itsykit.dev` via `itsy update-server` to `ItsyKit 0.23.0`
  (`FLEA_DEPLOY=30`, SHA-256 `33591feddc046edef9ae4d9275dd732081ad5c16cf2c73dbd93f992d0485d11e`).
  `flea.service` and `flea.socket` are active; no pending recovery journals.
- Deployed product websites sequentially from `e609b60a`:
  - `itsy-web` (`itsykit.dev`, `itsyweb.dev`, `itsy.itsykit.dev`): `20261205-013751-081007d1eb824b94d944fdff`
  - `itsykit-website-main` (`itsykit.dev`, `www.itsykit.dev`): `20261205-013832-31bb8660bddbd5475613580d`
- Updated and deployed all 12 clean dev-server sites with vendored Prewind 1.3.1
  (including reconciling the 8 previously un-converted local checkouts against
  their verified 0.22.0 HTML conversions):
  - `batterton` (`preview` -> `preview.battertonbrokerage.com`): `20261205-013933-451aaad25167470a2c06340a`
  - `codepilot-website` (`staging` -> `staging.codepilot.com`): `20261205-014021-9bad917a20294e9232b997f6`
  - `skyline` (`main` -> `skyline.itsykit.dev`): `20261205-014104-a6692edb09033cfb548cf99f`
  - `sunlux` (`main` -> `sunlux.itsykit.dev`): `20261205-014157-02a0cda1ddf829ccbfe757ac`
  - `atlas` (`main` -> `atlas.itsykit.dev`): `20261205-182241-940b9165518eb437287a0a06`
  - `codepilot-site-1` (`main` -> `site-1.codepilot.com`): `20261205-182324-27c3befc4acddd119f99fec4`
  - `codepilot-site-3` (`main` -> `site-3.codepilot.com`): `20261205-182410-2432bbb24e006d580177f8f7`
  - `codepilot-site-5` (`main` -> `site-5.codepilot.com`): `20261205-182454-56d7576a272d70c8dd498297`
  - `gestalt-haus` (`main` -> `gh.itsykit.dev`): `20261205-182543-42cf2a0abe53ed6beafe435b`
  - `kent-matheson` (`main` -> `kent.itsykit.dev`): `20261205-182633-95627abba3c03c8e6d739fe3`
  - `naves` (`main` -> `naves.itsykit.dev`): `20261205-182715-c418f65d1ef9a0dd169a8a1e`
  - `t3docs` (`main` -> `t3docs.codepilot.com`): `20261205-182759-9a8ebaa0bb315fbdc27d08af`
- Public Linux verification passed in an isolated temp HOME: fresh install via
  `https://itsykit.dev/install.sh`, checksum match, `itsy new` + `prewind-1.3.1.css`
  + `itsy status`, `itsy update` already-current check, and `0.22.0` -> `0.23.0`
  self-update. Kirin's normal CLI (`/home/sean/.local/bin/itsy`) updated to
  `0.23.0` with prior `0.22.0` backed up under `/home/sean/itsyweb-releases/0.23.0/before/`.

## Remaining limits

- `itsy-darwin-arm64` was cross-compiled on Linux AMD64 (Go 1.26.9) rather than
  built on a Mac runner, though its downloaded bytes passed native Mac ARM64
  `codesign --verify`, fresh install, update, and CLI smoke checks.
- Clean-machine Mac notarization, native ARM64 Linux server acceptance, and real
  outbound Resend email delivery remain outside these checks.
