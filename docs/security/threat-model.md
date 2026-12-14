# qinqin threat model

The basis for the independent security review of v0.10.0 (#330) and for every later one ([v0.13's, #424](review-v0.13.md)). It names what an attacker
wants, who the attackers are, where data crosses a trust boundary, which controls already stand there (with pointers
into the code), and where each reviewer starts. Reporting a vulnerability: [`SECURITY.md`](../../SECURITY.md). Hardening
an instance: the wiki page [Hardening a server](../wiki/Admin-hardening.md).

## The system in one paragraph

One container (`Dockerfile`, `docker-compose.yml`): a Go server (`server/cmd/qinqin`, `server/internal/...`) with one
SQLite database and a data directory under `/data`, serving the SvelteKit web app (`apps/web`, embedded through
`server/internal/webdist`) and the JSON API under `/api/` on plain HTTP port 8080. TLS ends at a reverse proxy run by
the self-hoster. Clients are browsers (with a service worker), the Android shell (`apps/android`, a Capacitor WebView
that loads the server's own web app), the browser add-on (`apps/extension`) and scripts with personal access tokens.
Authentication is a bearer token (`Authorization: Bearer`) for scripts, the add-on and API clients. Since #377 the web
app's session is split: an `HttpOnly`, `SameSite=Strict` cookie holds one half of the token and the page keeps the
other half, the session key, in `localStorage` (`qinqin.sessionKey`, `apps/web/src/lib/api/client.ts`); a token an
earlier version kept there (`qinqin.token`) moves to the cookie once (`docs/contracts/auth/session-cookie.json`).

## Assets

| Asset | Where it lives | Why it matters |
|---|---|---|
| Accounts and credentials | `users.hash` (argon2id), `mfa_totp` (sealed), `mfa_recovery_codes` (SHA-256 of 80-bit random codes), `passkeys` (public keys), `oidc_links`, `registration_requests` | Taking over an account, above all an administrator's |
| Sessions and tokens | `sessions.token_hash`, `sessions.old_token_hash`, `access_tokens.token_hash` (SHA-256), the web's session cookie and `qinqin.sessionKey` (a legacy `qinqin.token` until it moves), the service worker's API cache | A live bearer token, or a cookie with its key, is the account |
| Single-use credentials | `invites`, `password_resets`, `auth_challenges` (SHA-256), download tickets in a path | Invite links create accounts; reset links and codes take them over |
| Study data | Workspaces, cards, review events, notes, own sentences, stats, the search index of own texts | Private by default; personal exports and restores move all of it (a restore applies the group permissions the routes apply, #330 review authz-1) |
| Journals and shared content | Journal entries (draft photos under `/data/journal/<user>/`), shared journal entries and comments, shared library books (`/data/books/<user>/`), shared notes and decks, corrections, challenges, the activity feed, friends, avatars | Personal writing; shared items cross from one user to others and are rendered in their browsers |
| AI keys and provider credentials | `ai_keys.ciphertext` (sealed, bound to user, provider and a custom endpoint's address); admin-registered custom endpoints | Cost and access at a third party in the user's name; a custom endpoint is an outbound target an admin chooses |
| Server secrets | `QINQIN_SECRET` (+ `_PREVIOUS`); the SMTP password, OIDC client secrets, the S3/WebDAV credential and the VAPID private key (sealed, `server/internal/atrest/inventory.go`); `QINQIN_UPDATE_URL`, `QINQIN_UPDATE_PROVIDER_TOKEN`, `QINQIN_UPDATE_TOKEN`, `QINQIN_METRICS_TOKEN` (environment only) | Each opens a door outside qinqin: the mailbox, the identity provider, the backup bucket, the Docker host |
| Backups | Server archives (database with hashes and sealed values, avatars, books, packs, audio), `qinqin backup` output, off-site `.age` archives and their wrapped key, personal exports, `backups/pre-restore/` | A server archive plus `QINQIN_SECRET` is everything |
| The server host | The container (the image runs as root inside it), the data volume, the network position (LAN, cloud metadata), CPU, memory and disk | SSRF, resource exhaustion and code execution all end here |

## Actors

| Actor | Can do | Wants |
|---|---|---|
| Anonymous | Public routes (`access: public` in `docs/contracts/auth/permissions.json`): sign-in, registration (when open), reset, invites, lookups and segmentation, `/healthz`, `/api/version`, the web app's files, CSP reports | An account, enumeration, a denial of service, a way past the sign-in throttles |
| Signed-in user | `user`/`session` routes for their own data; personal access tokens (`qq_pat_…`, `read`/`write`); uploads (epub, text, photos, avatar, own theme, personal restore); sync pushes | Another user's data, workspace or group, an admin route, more storage or CPU than the quotas allow |
| Group admin | `group-admin` routes of their own groups (#313): members, group permissions (#319), classes, removing shared books, challenges, their group's report queue (a hide they make is their group's; their unhide lifts only that, never a server admin's or another group's hide, #330 review authz-3) | Members' data beyond what the group shows, another group, server-admin powers |
| Server administrator | Admin routes: users, settings, packs and dictionaries, AI endpoints, SMTP, OIDC, off-site backup, updates, maintenance, the audit log | Trusted with the server, not with users' plain-text secrets (sealed) or the host (no Docker socket); a stolen admin session is the attacker this protects against |
| A malicious file | A pack, a Yomitan dictionary, an epub, a text or subtitle file, a fetched web page, an image, an SVG picture in an images pack, a theme, a personal backup | Code execution, a zip bomb, path traversal, stored XSS (the v0.8.0 finding came through an images pack), memory or CPU exhaustion |
| A malicious author of shared content | Writes a shared journal entry, comment, correction, shared note, book, deck, challenge, display name or avatar | Script in other readers' browsers, harassment past a block, reaching people the contact rule keeps away |
| A compromised dependency or image | Go modules, npm packages (web, add-on, Android shell), the Gradle wrapper, base images, GitHub Actions | Code in the build, the image or the browser |
| A network attacker | Sees or alters traffic between client and proxy, or between the server and an outbound target | Tokens in transit, a downgrade to HTTP, a forged answer from a provider |
| A malicious identity provider | An OIDC service an admin configured, or one that was compromised | Account takeover through a crafted ID token or an email claim matching another account, SSRF through discovery |
| A malicious outbound endpoint | An AI provider or custom endpoint, a mail server, an S3/WebDAV target, a push service, a site the text import fetches | Huge or slow answers, redirects into the LAN, secrets echoed into logs |

## Trust boundaries

1. **Browser ↔ server.** Everything under `/api/` is untrusted input, and every answer is rendered by a browser that
   holds a bearer token in `localStorage`. XSS therefore equals session theft, which is why the CSP and Trusted Types
   (#326) matter more here than in a cookie app. CORS is closed except for the add-on's origins
   (`server/internal/api/cors.go`, `QINQIN_EXTENSION_ORIGINS`).
2. **Android WebView shell bridge.** The shell loads the server's origin and exposes Capacitor plugins (`ShellPlugin`,
   `FilesPlugin`, `SharePlugin`, `SpeechPlugin`, `NotificationsPlugin` in
   `apps/android/android/app/src/main/java/qinqin/shell/`) to that origin and the bundled first-run page only; other
   hosts open in the system browser; `setServer` and `retry` work only from the first-run page
   (`docs/architecture/0010-android-shell-and-native-bridge.md`). An XSS on the server's origin reaches the rest.
3. **Server ↔ outbound.** AI providers and custom endpoints, web push services, the mail server, OIDC discovery, keys
   and token endpoints, S3/WebDAV off-site targets, the reader's URL import and the Aozora/Gutenberg sources, the
   update provider (Portainer webhook, Watchtower, the host agent's directory) and the release check against
   `api.github.com`. There are no user-configurable webhooks.
4. **Uploads and parsers.** Every byte of a file, an archive member or a fetched page until it has passed the intake
   and its parser.
5. **Admin-only surfaces.** `admin` routes; the CLI inside the container (`qinqin secret`, `recover`, `adduser`,
   `backup`, `maintenance`, `doctor`); the metrics listener; the update provider and the host agent.
6. **Group boundaries.** Between groups, between a group's members and its group admins, and between the social
   features' participants (blocks, the contact rule `directContact`).
7. **The service worker cache.** API answers cached in the browser, partitioned per credential; offline data on a
   shared device.
8. **Server ↔ host.** The container, its data volume and its environment; the Docker socket is never mounted.

## Existing controls

| Area | Control | Where |
|---|---|---|
| Authorization (#323) | Every route is one row of the route table with `access`, a token rule and `owner`; the generated permission table fails CI when a route is missing; another user's object or workspace answers 404, never 403; `TestAuthorizationMatrix` walks every object and workspace route as a second user, her tokens and an admin | `server/internal/api/api.go`, `docs/contracts/auth/permissions.json`, `server/internal/api/permissions_test.go`, `authz_matrix_test.go`, `authz_findings_test.go` |
| Groups (#313, #319) | Group routes answer 404 to non-members (server admins included), 403 to plain members on group-admin routes; group permission keys resolved in one place | `server/internal/groups`, `server/internal/permissions`, `docs/contracts/groups/`, `docs/contracts/group-permissions/` |
| Access tokens | `qq_pat_` tokens only on rows that declare token use (`403 token_not_allowed` before the lookup), never on account, admin, backup, AI or journal routes; scope and workspace limits | `server/internal/api/tokengate.go`, `server/internal/auth/tokens.go`, `docs/contracts/auth/tokens-routes.json` |
| Upload intake (#324) | One intake for every upload: the cap enforced while reading, the type sniffed from the content, form-field limits, deadlines (60 s idle, 2–30 min total), `O_EXCL` 0600 staging files, display-only file names; every zip checked for bombs, unsafe names, duplicates and links; a coverage test fails for a route that bypasses it; a fuzz test per parser | `server/internal/intake`, `docs/contracts/uploads/`, `.github/workflows/fuzz.yml` |
| Pictures | Pack SVGs parsed and rebuilt against an element and attribute allowlist on the server and again in the client, never through `innerHTML` | `server/internal/images/svg.go`, `apps/web/src/lib/api/svg.ts`, `docs/contracts/images/` |
| Session cookie (#377) | Cookie and key are each half of the token, useless alone; the cookie counts only without `Authorization` and not from another site; the move of a legacy bearer replaces the token in place and keeps only the old token's SHA-256 as the row's pending old token: a bearer only, retired by the new cookie's first request (no time window), ended with the session, by every credential revocation and by a password change, so a move whose answer is lost neither signs out nor leaves a second live cookie token | `server/internal/api/sessioncookie.go`, `server/internal/auth/session_cookie.go`, `session.go`, `docs/contracts/auth/session-cookie.json`, `docs/superpowers/plans/2026-12-07-377-cookie-move-race.md` |
| Accounts and sessions (#325, #316) | argon2id; session tokens of 256 random bits stored as SHA-256, idle 90 days, absolute 365 days; enumeration-safe registration, reset and address change; TOTP with replay refusal, recovery codes, passkeys, emailed codes; re-authentication for admin changes that lower protection; the password policy; layered sign-in throttles with a hash gate | `server/internal/auth`, `server/internal/api/authlimit.go`, `admin_reauth_rules.go`, `server/internal/ratelimit`, `docs/contracts/auth/` |
| OIDC (#337) | Strict issuer; no account found or linked by email; links made only by the signed-in user; qinqin's own second step unless the admin trusts the service's; guarded client | `server/internal/auth/oidc.go`, `server/internal/api/oidc.go`, `oidc_client.go` |
| Browser headers (#326) | A strict CSP (SvelteKit's start-up script by hash, no inline script or eval, `frame-ancestors 'none'`, Trusted Types with a `default` policy that allows almost nothing); a nothing-allowed CSP on API answers; `nosniff`, `no-referrer`, COOP/CORP, `Permissions-Policy`; HSTS when `QINQIN_PUBLIC_URL` is https; violations logged | `server/internal/secheaders`, `docs/contracts/headers/`, `apps/web/src/lib/security/trustedTypes.ts` |
| Supply chain (#327) | `go mod verify`, `govulncheck`, `npm audit` with registry signatures, licence checks, the Gradle wrapper check, Trivy on the image; actions pinned to commits, base images to digests; Dependabot; SBOMs and provenance on release images; dated exceptions | `.github/workflows/security.yml`, `build.yml`, `.github/dependabot.yml`, `.github/vulnerability-exceptions.json` |
| Secrets at rest (#328) | Every secret-looking column classified (a test fails otherwise); AES-256-GCM sealing bound to the row; `qinqin secret status/rotate/forget-unreadable`; umask 077 and a tightened data directory; secrets never in API answers, the audit log or log lines (tested) | `server/internal/atrest`, `server/internal/secretbox`, `server/cmd/qinqin/secret.go`, `perms.go` |
| Backups | The server backup download behind the password and second step, through a single-use ticket; personal exports hold no secrets (tested); off-site archives encrypted with age to a key only the admin's passphrase opens | `server/internal/backup`, `server/internal/offsite`, `server/internal/api/handlers_backup.go`, `handlers_admin_offsite.go` |
| Social safety (#329) | Two-way silent blocks; `safety.CanInteract` before any person reaches another; the contact rule; reports and moderation; per-feature budgets | `server/internal/safety`, `server/internal/api/safety_social.go`, `handlers_safety.go`, `docs/contracts/safety/` |
| Quotas (#317) | Per-user storage quotas by category, refused before writing, a personal restore's books included (#330 review uploads-2); orphan sweeps | `server/internal/storage`, `server/internal/api/handlers_storage_quotas.go`, `docs/contracts/storage/` |
| Outbound request guard | `netguard`: link-local, metadata, unspecified and multicast never; loopback and private only with the feature's `QINQIN_*_ALLOW_PRIVATE`; the dialled address checked after DNS; redirects checked or not followed; no environment proxy where it would bypass the check; push always on the strict policy | `server/internal/netguard`, `server/internal/ai/netguard.go`, `server/internal/library/textimport/fetch.go`, `server/internal/library/sources`, `server/internal/webpush/send.go`, `server/internal/offsite/target.go`, `server/internal/update/trigger.go`, `server/cmd/qinqin/*_env.go` |
| Client addresses | `X-Forwarded-For` believed only from trusted proxies (`QINQIN_TRUSTED_PROXIES`; the compose file trusts none by default, because Docker's userland proxy makes outside clients look private), walked from the right; addresses only as hashed in-memory limiter keys | `server/internal/api/client_ip.go` |
| Metrics | A separate listener, off by default, a token required off loopback, no labels a request can choose freely | `server/internal/metrics`, `server/internal/config/config.go` (the checks), `server/cmd/qinqin/metrics_env.go` |
| Update path | The container never gets the Docker socket; the host agent treats the shared directory as hostile (no symlink is followed, the request is moved into a root-only directory first); provider secrets from the environment only; applying needs the password, the second step and a recent backup (or a recorded skip) | `server/internal/update`, `server/internal/api/handlers_update_apply.go`, `deploy/host-agent/` |
| Maintenance | A read-only mode that still lets sign-out, revocation, blocks and moderation through | `server/internal/maintenance`, `docs/contracts/maintenance/` |
| Service worker | The API cache partitioned by SHA-256 of the `Authorization` value; other partitions deleted at sign-in, all at sign-out, a 401 deletes the partition; lookup rows scrubbed before caching; `no-store` answers never cached | `apps/web/src/service-worker.ts`, `apps/web/src/lib/pwa/sw/`, `docs/contracts/pwa/` |

## In scope

- The server (`server/`), the CLI commands in the image, the Docker image and `docker-compose.yml`, the host agent
  (`deploy/host-agent/`).
- The web app (`apps/web`) with its service worker, the browser add-on (`apps/extension`) and the Android shell
  (`apps/android`) as far as it exposes native features to web content.
- Every file format the server accepts or fetches, bundled packs included: a pack is untrusted input even when an
  administrator installs it.
- The CI workflows in `.github/workflows` and the release path to `ghcr.io/elaktrato/qinqin`.
- The defaults an instance gets from the compose file and the documented configuration.

## Out of scope

- The self-hoster's reverse proxy, TLS setup, host operating system and Docker daemon, beyond what the documentation
  tells them to do.
- An administrator who abuses their legitimate powers (they can read the database; they cannot open sealed secrets
  without `QINQIN_SECRET` or off-site backups without the passphrase). Taking over an admin account is in scope.
- Someone who already holds `QINQIN_SECRET`, the data volume or a shell in the container.
- Third-party services themselves (AI, identity, mail, push, S3/WebDAV) beyond how qinqin talks to them.
- A compromised client device or browser; physical access to an unlocked phone.
- Volumetric denial of service; resource caps the self-hoster leaves off (`mem_limit`, `cpus`).
- Licence questions of data packs (`docs/sources.md`).
- Self-builds with changed code or build arguments, and forks.

## Focus areas for the review

Five reviewers, each with its own focus and without the others' conclusions (#330). Each finding is verified (a
reproducer or a failing test), fixed with a regression test, and listed in the handoff with its severity.

### 1. Authorization and isolation

Can anyone reach data or actions the permission table says they cannot?

- The route table and its middleware: `server/internal/api/api.go` (access levels, `owner`), `tokengate.go`,
  `docs/contracts/auth/permissions.json`. Check that each row's `owner` matches what the handler really does.
- What the matrix does not walk: `authz_matrix_test.go`, `authz_findings_test.go` (rows with `owner` `self`, `shared`,
  `group`, `ticket`; routes whose ids sit in the body, such as sync in `server/internal/sync` and
  `POST /api/events/batch`).
- Groups and group admins: `server/internal/groups`, `server/internal/permissions`, `handlers_groups.go`,
  `server/internal/classes`.
- Sharing and the social features: `server/internal/journalshare`, `libraryshare`, `sharednotes`, `shareddecks`,
  `corrections`, `challenges`, `activityfeed`, `friends`, and `server/internal/safety` (`CanInteract`, blocks).
- Cross-user leaks through search (`server/internal/search`) and personal export and restore
  (`server/internal/backup`).
- Maintenance mode's allow list (`server/internal/maintenance`) as a bypass.

### 2. Uploads and parsers

Can a file make the server crash, hang, write outside its directory, or serve script?

- The intake and its coverage rule: `server/internal/intake` (`receive.go`, `zip.go`, `sniff.go`, `name.go`,
  `coverage_test.go`), `server/internal/api/uploads.go`.
- Packs and dictionaries: `server/internal/pack`, `packs`, `dict`, `yomitan`, `lemmapack`, `datapkg`, `fonts`;
  `handlers_packs.go`, `handlers_packs_install.go`.
- Pictures: `server/internal/images/svg.go` and `apps/web/src/lib/api/svg.ts` (the v0.8.0 stored XSS came from an
  images pack), `server/internal/imaging`, `server/internal/avatar`.
- Reader input: `server/internal/library/epub`, `server/internal/library/textimport` (`html.go`, `subtitles.go`,
  `decode.go`, `fetch.go`), `server/internal/library/sources`.
- Personal restore (`server/internal/backup/restore.go`, `handlers_backup_restore.go`): a personal archive is
  untrusted input from its own user. The manifest's SHA-256 sums are unkeyed (integrity, not authenticity), which
  is accepted because the restore re-validates every entry and applies the routes' rules (group permissions, the
  books quota); there is no MAC (#330 review). Themes
  (`server/internal/themes`), journal photos and OCR (`server/internal/journal/ocr.go`, the server's only
  `exec.Command`).
- Sync pushes as a parser of client data: `server/internal/sync`.

### 3. Accounts, sessions and cryptography

Can anyone take over an account, keep a session they should have lost, or read a secret?

- Sign-in, sessions and tokens: `server/internal/auth` (`session.go`, `tokens.go`, `password.go`,
  `password_policy.go`, `principal.go`), `server/internal/api/authlimit.go`, `client_ip.go`,
  `server/internal/ratelimit`.
- Second factors and recovery: `auth/mfa.go`, `totp.go`, `passkeys.go`, `challenges.go`, `resets.go`, `invites.go`,
  `registrations.go`, `recover.go`; `api/handlers_login_mfa.go`, `handlers_reset.go`, `passkeys.go`.
- OIDC: `auth/oidc.go`, `api/oidc.go`, `oidc_admin.go`, `oidc_client.go`.
- Admin re-authentication and bulk actions: `admin_reauth_rules.go`, `auth/bulk.go`, `handlers_admin_users.go`.
- Sealing and rotation: `server/internal/secretbox`, `server/internal/atrest`, `server/cmd/qinqin/secret.go`; the
  off-site key wrapping in `server/internal/offsite`; download tickets in `handlers_backup.go`.

### 4. The web client

Can content reach script, or a token leave the browser?

- The token: `apps/web/src/lib/api/client.ts`, `apps/web/src/lib/auth/auth.svelte.ts`.
- The CSP and Trusted Types: `server/internal/secheaders/secheaders.go`, `report.go`,
  `apps/web/src/lib/security/trustedTypes.ts`, `apps/web/src/hooks.client.ts`, `docs/contracts/headers/policy.json`.
- Rendering of shared and pack content: shared journal entries and comments, shared notes, corrections, books in the
  reader, display names, pictures (`apps/web/src/lib/api/svg.ts`, `images.ts`), imported themes.
- The service worker: `apps/web/src/service-worker.ts`, `apps/web/src/lib/pwa/sw/` (`partition.ts`, `scrub.ts`,
  `strategies.ts`, `lifecycle.ts`); sign-out and account switches on a shared device.
- The Android bridge: `apps/android/android/app/src/main/java/qinqin/shell/` (`ShellPlugin.java`, `FilesPlugin.java`,
  `SharePlugin.java`, `ShellWebViewClient.java`, `MainActivity.java`), `apps/android/src/firstrun/`,
  `docs/architecture/0010-android-shell-and-native-bridge.md`.
- The browser add-on and CORS: `apps/extension/src/background.ts`, `server/internal/api/cors.go`.

### 5. Infrastructure

Is the shipped deployment safe by default, and can the server be turned against its own network?

- Image and compose: `Dockerfile` (runs as root; `apk upgrade`; pinned digests), `docker-compose.yml`
  (`no-new-privileges`, no metrics port published, no Docker socket), `scripts/dockerfile.test.mjs`.
- CI and release: `.github/workflows/*.yml`, `.github/dependabot.yml`, `.github/vulnerability-exceptions.json`,
  `scripts/workflows.test.mjs`, `scripts/vuln-gate.test.mjs`.
- The update path: `server/internal/update` (`check.go`, `provider.go`, `trigger.go`), `handlers_update_apply.go`,
  `deploy/host-agent/qinqin-update.sh` (runs as root on the host and reads a request file the container writes; it
  moves the request out of the shared directory before reading it and never follows a name the container controls,
  `scripts/update-agent.test.mjs`).
- Backups: `server/internal/backup`, `server/internal/offsite`, `server/cmd/qinqin/backup.go`, `backup_decrypt.go`.
- Outbound requests: `server/internal/netguard` and every client on it (AI `server/internal/ai/netguard.go`, push
  `server/internal/webpush/send.go`, mail `server/internal/mail/send.go`, OIDC `server/internal/api/oidc_client.go`,
  off-site `server/internal/offsite/target.go`, URL import `server/internal/library/textimport/fetch.go`, the sources
  client `server/internal/library/sources/sources.go`, the update provider `server/internal/update/trigger.go`), and
  the switches, read once by `server/internal/config` and used by `server/cmd/qinqin/*_env.go`.
- Listeners and exposure: `server/cmd/qinqin/main.go` (server timeouts), `metrics_env.go`, `/healthz`,
  `/api/version`, `perms.go` (umask and data directory modes).
