# Historical release status (0.13.0 to 0.21.0)

Archived from [next-steps.md](next-steps.md) to keep active priorities concise. Dated rollout records remain unchanged as historical evidence.

## ItsyWeb 0.21.0 rollout (November 14, 2026)

The Kirin CLI and shared server now run 0.21.0, with deployment protocol 29.
The native Linux tests, race checks, vet, browser checks and bundled builds passed.
Local projects use `itsy.config.json` and `itsy/`; existing names remain supported.
Live content, recorded runtime/session state and host policies are preserved.
See [the rollout receipt](release-0210-verification.md) for exact source, sites,
checks and remaining V1 acceptance limits.

Public 0.21.0 is published from immutable `v0.21.0`. Native Mac/Linux build,
full tests/race/vet/browser, public install/reinstall and both legacy updater steps
passed. All 22 hosted sites use the new filenames; all 34 HTTPS hosts pass.
Customer designs, live content, sessions and host policies are preserved. Atlas
uses its existing preview alias without DNS changes. Naves and current Kent
source were brought from the Mac. Normal Mac/Kirin CLIs are updated.

Keep remaining V1 acceptance work distinct from this completed rename. Native
ARM64 server, clean-Mac/notarization, native installer packaging and real-email
acceptance remain open. Tag pipeline 843 awaits runners; native manual checks
are recorded in the receipt.

## Previous release status (November 9, 2026)

Public 0.20.5 and normal Kirin/Mac CLIs use the approved navy-on-light branding.
The public website has light header/footer/admin surfaces and matching icons.
Native Linux/Mac and public install/update checks passed. Content, host policy
and other sites are preserved. The compatible server remains 0.20.3. See
[verification](release-0205-verification.md); existing platform limits remain.

## Previous release status (November 9, 2026)

Public 0.20.4 and normal Kirin/Mac CLIs include the fixed white-on-navy icons.
Native release and public install/update checks passed on both platforms.
Website icons match the header in all browser themes; content, host policies and
other sites are preserved. The compatible shared server remains 0.20.3. See
[verification](release-0204-verification.md). Existing platform limits remain.

## Previous release status (November 9, 2026)

Public 0.20.3, the shared server and normal Kirin/Mac CLIs use the approved
filled Little Skip branding. Native Linux/Mac checks and public install/update
checks passed. All 29 HTTPS hostnames retain their expected responses and
indexing headers; live content and host policies are preserved. The independent
Cubitalk deployment during this rollout was left intact. See
[verification](release-0203-verification.md). Protocols remain 28 and 2; existing
native ARM64, clean-Mac/notarization, packaging and real-email limits remain.

## Previous release status (November 2, 2026)

Public 0.20.2, the shared server and normal Kirin/Mac CLIs are updated with the
approved Little Skip/Nunito branding. Native Linux AMD64 and Mac ARM64 release
checks, downloaded-artifact smoke, public install/reinstall/update and
desktop/mobile branding verification passed. All 24 HTTPS names remain healthy;
live CMS content and the other 17 sites are preserved. See
[release verification](release-0202-verification.md). Protocols remain 28 and 2.
Customer logos and active development jobs were not replaced. Asahi stays retired.
Existing native ARM64, clean-Mac/notarization, installer and real-email limits
remain open.

## Previous release status (November 2, 2026)

Public 0.20.1, the shared server and normal Kirin/Mac CLIs are updated, retaining
protocol 28 and app protocol 2. Native Linux AMD64 and Mac ARM64 full tests,
race, vet, bundled builds, artifact smoke and public install/reinstall/update
checks passed. All 24 HTTPS hosts are healthy; all live content and the other
17 sites' source hashes are preserved. See [release verification](release-0201-verification.md).
Asahi is decommissioned and excluded from future rollouts. Native ARM64 server execution, clean-Mac/notarization,
native installer packaging and real email acceptance remain unverified.

## Previous release status (October 30, 2026)

Public 0.20.0 and the shared server are deployed with protocol 28. Native Linux
AMD64 and Mac ARM64 full tests, race, vet, bundled builds, exact redirect/SEO
artifact smoke and public install/reinstall/update checks passed. The website
channel/docs and normal Kirin/Mac CLIs are updated. All 23 HTTPS hosts are healthy;
live content and 16 unaffected sites' source hashes are preserved. No existing
site was opted into SEO automatically. See [release verification](release-0200-verification.md).
Native ARM64 server execution, clean-Mac/notarization, actual email and hosted
crawler acceptance remain unverified.

## Theme removal follow-up

Before updating older site sources, remove their obsolete Theme toolbar button
while preserving custom layouts. Existing hosted toolbar partials have not been
rewritten by the shared executable rollout. Native host indexing shipped in 0.19.0 / protocol 27.
Shared-server upgrade, live header isolation and the separately deployed CodePilot
consumer cleanup are verified. See [release evidence](release-0190-verification.md)
and the [rollback procedure](../host-indexing.md#codepilot-rollout-and-rollback).
Hub branch workflow verification remains a separate task. Theme removal is included in
public 0.15.1. Native AMD64 build/full-suite, clean-Mac and notarization
acceptance remain open.

## Previous release status (October 24, 2026)

### Public 0.19.0

Published from `da7d0c7` / immutable `v0.19.0`, merged as `a6bab4e` through MR !18.
Native Linux AMD64 and Mac ARM64 full tests, race, vet, bundled builds and exact
artifact smoke passed. Both platforms passed public install/reinstall/update
checks, and normal Kirin/Mac CLIs are updated with matching public hashes.
The shared server is 0.19.0 / protocol 27, with only staging.codepilot.com set to
noindex. Its native header remains after the consumer flag/meta cleanup and two
normal deployments; all 21 HTTPS hosts are healthy, all live content hashes and
13 unaffected roots/source hashes are preserved. Public website/docs/channel
show 0.19.0. See [verification and limits](release-0190-verification.md).


### Public 0.18.0

0.18.0 is published from `7ab8f6e` / immutable `v0.18.0`, merged as `f02af1d`.
It adds creation in existing empty directories and discontinues Linux ARM64 CLI
downloads. Native Mac ARM64 and Linux AMD64 full tests, vet, race, bundled builds,
public installer/reinstaller and 0.17.0-to-0.18.0 updater checks pass.

Both CLIs retain the cross-compiled ARM64 server; native ARM64 server acceptance
was not run and is recorded separately. Production remains 0.17.0 / protocol 26;
this CLI feature required no executable server upgrade. Website `1c786f2`,
activation `20261021-174934-4dbfcc67281f82d2e68b36a4`, advances the public channel
and docs. All 19 HTTPS hosts are healthy, all editable-content hashes are
preserved, and recovery is clear. Old published ARM64 downloads remain available.

Native AMD64 build/full-suite acceptance now passes for 0.18.0. Native ARM64
server execution, clean-Mac, notarization and real email remain unverified.
See [release verification](release-0180-verification.md).

## Previous release status (October 18, 2026)

### Public 0.17.0

Public 0.17.0 is published from `main` `fe15b8934165a90390c8bd4ff88cc5e9c9e0d753`
/ immutable `v0.17.0`. It adds custom managed apps and app-owned sessions, with
deployment protocol 26 and app wire protocol 2. Website source `115a73c`,
activation `20261018-195731-803d4f4dc7db80fad2a5fd8a`.

The public installer is byte-identical to canonical and passed fresh install,
reinstall, update from public 0.16.1 and already-current checks on Mac ARM64,
native Asahi ARM64 and native AMD64 as `nobody`. All installed hashes match the
published manifest. The shared server completed supported `update-server` to
0.17.0 / protocol 26; all 18 HTTPS hosts return 200 and routing, editable content
and deployed source hashes are unchanged. Memory target, swap and recovery state
are clear. Normal Mac and Asahi CLIs report 0.17.0 with matching hashes.

The sample app ran under a private transient TLS namespace with production
hardening using the exact artifact; this is not a claim that a customer custom
app is deployed in production. Native AMD64 full-suite/build, clean-Mac,
notarization and real email acceptance remain open. See
[release verification](release-0170-verification.md).

The integrated custom apps are described in [custom apps
integration](custom-apps-integration.md); preserved pre-reconcile source remains
on `archive/custom-apps-before-reconcile-20261018` and in the private backup.

### Public 0.16.1

Public 0.16.1, the shared server and installed Mac/Linux CLIs are verified.
The literal-brace fix is on `release/0.16.1` / immutable `v0.16.1` (`57d8378`),
based on published 0.16.0. All 18 configured HTTPS hosts are healthy; content
hashes are preserved and recovery is clear. Native Mac/ARM64 Linux full tests,
vet, race and bundled builds passed, plus native artifact/install/update smoke
on all advertised platforms. Native AMD64 full-suite/build, clean-Mac and
notarization remain open. See [release evidence](release-0161-verification.md).
The older dirty local framework checkout and unrelated main skill work are
preserved. No source merge into main is implied by the release branch/tag.

## Historical release status (October 13, 2026)

- Public 0.16.0 is published from `1c85aae` / `v0.16.0`; website `a49e002`,
  activation `20261013-221944-d1f6169314346e36fd5ab5c7`. Linux ARM64 and M5 Mac
  normal CLIs are installed from the verified public bytes. Includes detected
  hostnames/Tailscale peers in LAN mode, automatic default dev-port selection
  and server-update progress. Host/port, peer, Origin, CSRF and session checks
  remain intact. Native Mac/ARM64 Linux full tests, vet, race and bundled builds,
  relevant named-host/preview browser race checks and public install/update
  checks passed. Actual M5-to-asahi access and wrong Host/port rejection passed.
  All 12 HTTPS domains are healthy, content/media/CSS and the latest unrelated
  deployments are preserved. Server stays 0.15.1 / protocol 25; recovery is clear.
  Native AMD64 build/full-suite, clean-Mac/notarization and a pre-existing
  navigation browser timing check under race remain open. See
  [release evidence](release-016-verification.md). Draft MR 8 records integration;
  no source branches were merged into main.

- Public 0.15.1 is published from source/tag `d5958ac` / `v0.15.1`; website
  `d6cd9c9`, activation `20261013-213030-9a92d56ccb61b7b62b20a800`.
  The installer/update channel and download links agree. Native Mac/ARM64 Linux
  full tests, race, vet and bundled builds passed. Public install/reinstall,
  update from 0.13.0, already-current and fresh-site/dev checks passed on all
  three platforms. AMD64 was cross-compiled and smoke-tested unprivileged;
  native AMD64 build/full-suite, clean-Mac and notarization remain open.
  Server remains 0.15.1 / protocol 25; all eleven HTTPS domains are healthy,
  content/media/CSS and unrelated deployments are preserved, recovery is clear.
  No source merges occurred. See [release evidence](release-0151-verification.md).

- Private Blog rollout 0.15.0 / protocol 25 completed from `e690ab7`; the matching
  local Linux ARM64 CLI is installed. Seven backups and the old executable remain
  at `/var/backups/flea-blog-015-20261013`. All eleven HTTPS homepages are healthy,
  configuration/content/media/CSS fingerprints match, and recovery is clear.
  [MR 6](https://gitlab.codepilot.com/sean-schertell/flea/-/merge_requests/6) is
  draft/open; that private rollout did not merge, tag or publish public artifacts.
  Its public channel was 0.13.0; the subsequent 0.15.1 publication is recorded above. See [Blog verification](blog-verification.md). Existing sites need
  explicit Blog template/config adoption; custom layouts were not changed.


- Private shared-server rollout 0.14.0 / protocol 24 completed October 13 from
  framework `beb87ab`; the local Linux ARM64 CLI is also 0.14.0. The source branch
  is integrated into main through MR 5. During that private rollout, public downloads
  stayed on 0.13.0 and no release tag or artifacts were published. The owner approved one-time removal
  of 11 obsolete theme mappings across seven sites after verifying every saved
  theme matched source CSS. Root-only backups retain the original config,
  executable and seven site backups in
  `/var/backups/flea-theme-removal-014-20261013`. The standard `flea update-server`
  path completed, active binary hash matches the verified bundle, all eleven
  HTTPS hostnames respond successfully, content/CSS hashes and routing/TLS/release/
  download/commit mappings are preserved, and recovery journals are clear.
  Full tests/vet/race, bundled build, selected Chrome editor/media/reload/LAN
  checks and fresh-site checks passed on native Linux ARM64. Staging tests used
  a task-local SHA-256 adapter for absent shasum. Live email and interactive
  production admin editing were not exercised in this rollout.

- Version 0.13.0 is published: framework `bd668a1`, tag `v0.13.0`; website
  `1f8d4bf`, activation `20261012-182752-488ee26bcaf1fb17ddf715ec`. Status now
  prints local information first and automatically compares the current branch's
  saved deployment with terminal progress. Native ARM64 Linux/Mac full checks
  and public install/reinstall/update, initial-commit and dev smoke checks on all
  three platforms passed. Content/themes and routing are preserved, all hosted
  domains healthy and recovery clear. Shared server stays `0.9.0-rc.1` / protocol
  23. Native AMD64 full-suite/build, clean-Mac/notarization and native CI setup
  remain open; tag pipeline 358 is pending. Release verification was manual.

- Version 0.12.0 is published: framework `a227ff4`, tag `v0.12.0`; website
  `6ebdb00`, activation `20261012-174635-ec70336ae4e81090c4bc0c21`. Linux ARM64
  now has a public CLI. Native ARM64 Linux/Mac full checks and public installation,
  reinstall, update, initial-commit and dev smoke checks on all three platforms
  passed. All six sites are healthy; content/themes preserved and recovery clear.
  Shared server stays `0.9.0-rc.1` / protocol 23. Native AMD64 build/full-suite,
  clean-Mac/notarization and native CI runner setup remain open. Tag pipeline
  357 is pending; this release used manual verification.

- Version 0.11.0 is published from framework `9759a51`, tag `v0.11.0`; website
  `26ed807`, activation `20261012-164409-6fcf3b6569f135a51848d882`. Public Mac ARM64
  and unprivileged Linux AMD64 install/reinstall/update, initial-commit and dev
  smoke checks passed. All six sites are healthy, live content/themes preserved;
  shared server remains `0.9.0-rc.1` / protocol 23. Mac full checks passed; AMD64
  was cross-compiled and smoke-tested natively. Native AMD64 full-suite/build,
  clean-Mac and notarization remain open. Linux ARM64 CLI support is excluded.
  Tag pipeline 356 remains pending because native runner tags are not configured;
  this release used manual verification.

- Version 0.10.0 is published. Framework `d6a7f7c`, tag `v0.10.0`; website
  `b95eabb`, activation `20261005-203837-d9261af00e49e2d96f2fd52f`. The CLI
  renames `flea server sites` to `flea server list` and prompts for the server
  login when the SSH target is omitted. Public Mac/Linux hashes, fresh install,
  reinstall, 0.9.0-to-0.10.0 update and already-current checks passed on Mac ARM64
  and native unprivileged Linux AMD64. All four sites are healthy, content and
  themes preserved and recovery clear; the shared server remains `0.9.0-rc.1` /
  protocol 23. Native Linux full-suite, clean-Mac and notarization remain open.

- Private server rollout `0.9.0-rc.1` completed October 5, 2026 from framework
  `3447cb7`, using the standard bundled build. The shared server runs protocol
  23; Atlas `b2f768a` and website `7ef4e6e` are deployed with Contact. Bookworm
  is unregistered with files retained. All remaining sites are healthy, content
  and themes preserved, and recovery clear. Contact CSRF/validation/no-email
  success checks passed; real delivery was not tested in this rollout. Public
  downloads and the installed CLI remain 0.8.1; no RC tag or artifacts published.
  See the deployment runbook for activation IDs and recovery evidence.

- Version 0.8.1 is published. Framework `209b5d3`, tag `v0.8.1`; website
  `9fd1397`, activation `20261003-230705-de4bfab5fbec8834e722a460`.
  Runtime/media ignore rules append only when missing, preserving existing bytes.
  Package/full tests, vet, bundled build and repeated dev-start checks passed.
  Public Mac/Linux hashes, fresh installs, reinstalls and updates from 0.8.0 passed;
  Sean's installed CLI is the public 0.8.1 binary. The shared server remains 0.8.0.
  Existing distribution acceptance limits and Bookworm toolbar caveat below remain.

- Version 0.8.0 is published. Framework `c8a1d96`, tag `v0.8.0`; website
  `3188000`, activation `20261003-171440-ca76afb853e32d0d0309c6ea`.
  The sliding edit row and Theme panel passed browser and reduced-motion checks.
  Public Mac/Linux downloads, fresh installs and updates from 0.7.1 passed.
  Naves and Kent received toolbar-only deployments, preserving live content/theme.
  Bookworm was excluded at Sean's request: its public pages work, but the old
  toolbar remains incompatible with the shared 0.8.0 editor. Update its partial
  before using that editor again. Existing distribution acceptance limits remain.

- Version 0.7.1 is published: website, download links, update channel and shared
  server executable agree. Public Mac/Linux checksums, fresh installs and updates
  from 0.7.0 passed, with Linux checks running unprivileged. Local tests, vet,
  bundled build and fresh-site validation passed. Routine HTTPS progress was
  verified during the real deployment; certificate checks remain unchanged.
- Versioned downloads now stream from a separate administrator-owned disk store,
  preserving all old URLs and hashes. Website assets fell from 247.7 MiB to
  0.63 MiB; the final archive upload was 575 KB. Keep the 256 MiB archive limit.
  Follow docs/agents/download-hosting.md; back up the store independently of site backups.
- The 1 GB host needed Sean's approved `GOMEMLIMIT=320MiB` service override to
  complete activation. The 0.6.1 upgrade additionally needed an approved 1 GB
  swap file, persisted in /etc/fstab. Apply the memory target to separate upgrade
  and deployment processes too. Preserve these settings during maintenance. Native
  Linux full-suite/build verification, clean-machine Mac acceptance and
  notarization remain open; this is still a test release.
- The older sprint notes below predate the published website and 0.5.0 downloads.
  Use `website/RELEASES.md` at the repository root for recorded publication evidence;
  do not treat the earlier "hosting pending" notes as current release status.

