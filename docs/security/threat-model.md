# qinqin threat model

The basis for the independent security review of v0.10.0 (#330) and for every later one ([v0.13's, #424](review-v0.13.md); [v0.14's](review-v0.14.md)). It names what an attacker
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
earlier version kept there (`qinqin.token`) moves to the cookie once (`docs/contracts/auth/session-cookie.json`). Two
optional native helpers run as child processes of the server, never inside it: Tesseract for text recognition
(`server/internal/journal/ocr.go`) and the natural voice's speech engine (`speech-engine/`, record
[0012](../architecture/0012-server-speech-engine.md)). PDFs and videos are opened in the browser and never uploaded; a
photo or a scanned page sent for a lookup is kept only for the request (`server/internal/recognize`; Tesseract reads
it on standard input, `server/internal/journal/ocr.go`). Both helpers run as their own user (uid 10002) through a
launcher the root entry step starts (`server/cmd/qinqin/helper.go`, `server/internal/helperproc`); the speech engine
gets its pack's files as descriptors the server opened (`server/internal/speech/engine/packfiles.go`). A speaking take
sent to be transcribed (#430, `server/internal/hearing`) is kept only for the request as well: a WAV checked by its
header and passed to the chosen AI provider, never parsed further and run through no helper.

## Assets

| Asset | Where it lives | Why it matters |
|---|---|---|
| Accounts and credentials | `users.hash` (argon2id), `mfa_totp` (sealed), `mfa_recovery_codes` (SHA-256 of 80-bit random codes), `passkeys` (public keys), `oidc_links`, `registration_requests` | Taking over an account, above all an administrator's |
| Sessions and tokens | `sessions.token_hash`, `sessions.old_token_hash`, `access_tokens.token_hash` (SHA-256), the web's session cookie and `qinqin.sessionKey` (a legacy `qinqin.token` until it moves), the service worker's API cache | A live bearer token, or a cookie with its key, is the account |
| Single-use credentials | `invites`, `password_resets`, `auth_challenges` (SHA-256), download tickets in a path | Invite links create accounts; reset links and codes take them over |
| Study data | Workspaces, cards, review events, notes, own sentences, stats, the search index of own texts | Private by default; personal exports and restores move all of it (a restore applies the group permissions the routes apply, #330 review authz-1) |
| Journals and shared content | Journal entries (draft photos under `/data/journal/<user>/`), shared journal entries and comments, shared library books (`/data/books/<user>/`), shared notes and decks, corrections, challenges, the weekly group board, the activity feed, friends, avatars | Personal writing; shared items cross from one user to others and are rendered in their browsers |
| AI keys and provider credentials | `ai_keys.ciphertext` (sealed, bound to user, provider and a custom endpoint's address); admin-registered custom endpoints | Cost and access at a third party in the user's name; a custom endpoint is an outbound target an admin chooses |
| Release signing | The Android release keystore, on the owner's machine only (GitHub holds no signing secret); the image is signed keyless by the release workflow | A stolen keystore signs an APK that updates every installed shell |
| Server secrets | `QINQIN_SECRET` (+ `_PREVIOUS`); the SMTP password, OIDC client secrets, the S3/WebDAV credential, the VAPID private key and the AI key the server provides to members (#342) (sealed, `server/internal/atrest/inventory.go`); `QINQIN_UPDATE_URL`, `QINQIN_UPDATE_PROVIDER_TOKEN`, `QINQIN_UPDATE_TOKEN`, `QINQIN_METRICS_TOKEN` (environment only) | Each opens a door outside qinqin: the mailbox, the identity provider, the backup bucket, the Docker host, the administrator's AI account (spending it is capped by the monthly budgets, #342) |
| Device-side data | The Android shell's saved server and widget counts (`SharedPreferences`, private to the app), its WebView's session cookie and session key; the add-on's settings, its access token among them (`storage.local`, which web pages cannot read; never sent to the content script) | A token on a device is the account until revoked |
| Server-made content | The natural voice's clip cache (keys are an HMAC under `QINQIN_SECRET`), AI voice clips per user (`server/internal/aispeech`), client error reports (scrubbed, at most 2 KB, `server/internal/clienterror`), announcements | Clips and reports must not leak who asked for what; announcements reach every user's screen |
| Backups | Server archives (database with hashes and sealed values, avatars, books, packs, audio), `qinqin backup` output, off-site `.age` archives and their wrapped key, personal exports, `backups/pre-restore/` | A server archive plus `QINQIN_SECRET` is everything |
| The server host | The container (the server runs as the unprivileged uid 10001 inside it, #574), the data volume, the network position (LAN, cloud metadata), CPU, memory and disk | SSRF, resource exhaustion and code execution all end here |

## Actors

| Actor | Can do | Wants |
|---|---|---|
| Anonymous | Public routes (`access: public` in `docs/contracts/auth/permissions.json`): sign-in, registration (when open), reset, invites, the pack and credit lists the Sources page shows, stroke and font files, `/healthz`, `/api/version`, the web app's files, CSP reports (the dictionary reads need a session) | An account, enumeration, a denial of service, a way past the sign-in throttles |
| Signed-in user | `user`/`session` routes for their own data; personal access tokens (`qq_pat_…`, `read`/`write`); uploads (epub, text, photos, avatar, own theme, personal restore); sync pushes | Another user's data, workspace or group, an admin route, more storage or CPU than the quotas allow |
| Group admin | `group-admin` routes of their own groups (#313): members, group permissions (#319), classes, removing shared books, challenges, their group's report queue (a hide they make is their group's; their unhide lifts only that, never a server admin's or another group's hide, #330 review authz-3) | Members' data beyond what the group shows, another group, server-admin powers |
| Server administrator | Admin routes: users, settings, packs and dictionaries, AI endpoints, SMTP, OIDC, off-site backup, updates, maintenance, the audit log | Trusted with the server, not with users' plain-text secrets (sealed) or the host (no Docker socket); a stolen admin session is the attacker this protects against |
| A malicious file | A pack, a Yomitan dictionary, an epub, a text or subtitle file, a fetched web page or news feed (RSS/Atom XML), an image, an SVG picture in an images pack, a theme, a personal backup | Code execution, a zip bomb, path traversal, stored XSS (the v0.8.0 finding came through an images pack), memory or CPU exhaustion |
| A malicious author of shared content | Writes a shared journal entry, comment, correction, shared note, book, deck, challenge, display name or avatar | Script in other readers' browsers, harassment past a block, reaching people the contact rule keeps away |
| A malicious web page | Runs beside the browser add-on's content script on any page the learner visits | Drive the add-on to send text with the learner's token, read what it shows |
| Another app on the phone | Sends intents to the shell's exported components (share, text selection, the launcher, widget updates) | Change the saved server, push content into the shell, read the widget's data |
| A compromised dependency or image | Go modules, npm packages (web, add-on, Android shell), the Gradle wrapper, base images, GitHub Actions | Code in the build, the image or the browser |
| A network attacker | Sees or alters traffic between client and proxy, or between the server and an outbound target | Tokens in transit, a downgrade to HTTP, a forged answer from a provider |
| A malicious identity provider | An OIDC service an admin configured, or one that was compromised | Account takeover through a crafted ID token or an email claim matching another account, SSRF through discovery; with an admin group rule (#379), administrator rights for an account it signs up |
| A malicious outbound endpoint | An AI provider or custom endpoint, a mail server, an S3/WebDAV target, a push service, a site the text import fetches | Huge or slow answers, redirects into the LAN, secrets echoed into logs |

## Trust boundaries

1. **Browser ↔ server.** Everything under `/api/` is untrusted input, and every answer is rendered by a browser that
   holds the session. Since #377 a script on the origin can read only the session key, not the cookie half, so XSS no
   longer hands over a token to take away; it still acts as the user for as long as the page is open (and, in the
   Android shell, reaches the native bridge), which is why the CSP and Trusted Types (#326) stay the main control. The
   cookie counts only together with its key in the `X-Qinqin-Csrf` header, without `Authorization`, and never on a
   request the browser marks same-site or cross-site (`server/internal/api/sessioncookie.go`).
   CORS is closed except for the add-on's origins (`server/internal/api/cors.go`, `QINQIN_EXTENSION_ORIGINS`) and the
   Android app's bundled web app (`http://<name>.localhost`, `server/internal/api/appcors.go`, `QINQIN_APP_ORIGINS`, #456),
   which gets CORS without credentials: no cookie crosses, so a request from that origin carries a bearer token or
   is anonymous. Any page served at a name under `localhost` (a developer's own machine) can read what an anonymous client
   can read already, and nothing more without a token.
2. **Android WebView shell bridge.** The shell loads the server's origin and exposes Capacitor plugins (`ShellPlugin`,
   `FilesPlugin`, `SharePlugin`, `PrintPlugin`, `SpeechPlugin`, `NotificationsPlugin` in
   `apps/android/android/app/src/main/java/qinqin/shell/`) to that origin and the bundled first-run page only; other
   hosts open in the system browser; `setServer` and `retry` work only from the first-run page
   (`docs/architecture/0010-android-shell-and-native-bridge.md`). An XSS on the server's origin reaches the rest. Other
   apps on the phone reach the shell only through its exported entry points (`AndroidManifest.xml`: the launcher, text
   shared to it, the text-selection lookup and the home-screen widget provider); the widget keeps only
   numbers, a workspace name and two instants (`WidgetStore.java`). On Android 17 a server on the home network needs
   the local network permission (`LocalNetwork.java`, #459).
3. **Server ↔ outbound.** AI providers and custom endpoints, web push services, the mail server, OIDC discovery, keys
   and token endpoints, S3/WebDAV off-site targets, the reader's URL import and news feeds (a feed, the feed a page announces and an
   item's page, each through the URL import's guard) and the Aozora/Gutenberg sources, the
   update provider (Portainer webhook, Watchtower, the host agent's directory) and the release check against
   `api.github.com`, and the speech packs an administrator asks the server to download (`server/internal/fetchpack`,
   every file pinned by URL, size and SHA-256). There are no user-configurable webhooks.
4. **Uploads and parsers.** Every byte of a file, an archive member or a fetched page until it has passed the intake
   and its parser.
5. **Admin-only surfaces.** `admin` routes; the CLI inside the container (`qinqin secret`, `recover`, `adduser`,
   `backup`, `maintenance`, `doctor`); the metrics listener; the update provider and the host agent.
6. **Group boundaries.** Between groups, between a group's members and its group admins, and between the social
   features' participants (blocks, the contact rule `directContact`).
7. **The service worker cache.** API answers cached in the browser, partitioned per credential; offline data on a
   shared device.
8. **Server ↔ host.** The container, its data volume and its environment; the Docker socket is never mounted.
9. **Server ↔ native helpers.** Tesseract and the speech engine are native code that reads input a user chose: a photo
   the server has already decoded and re-encoded as JPEG (`server/internal/journal/image.go`), and text of at most 200
   code points. Each runs as its own process with a timeout and a concurrency limit and a minimal environment; the
   speech engine talks over capped stdin/stdout frames only (`server/internal/speech/engine`). Both run as their own
   user (uid 10002) through a launcher, with no access to `/data` or the server's process; the speech engine reads its
   pack through descriptors the server hands it. Both share the container's network. The speech engine also hands
   that text to espeak-ng (a C library, loaded at run time for the Piper voices of German, English, Spanish, Portuguese and Russian), and a Piper
   voice's model and config come from a fetched pack (pinned by SHA-256; the config is parsed and capped by the Go
   server, `server/internal/speech/piper`, before any id reaches the engine).
10. **Server ↔ AI providers as content.** A provider's answer is untrusted data, and the text that goes into a prompt
   (the learner's own writing, a fetched page, a book) can steer it (prompt injection). The model has no tools and no
   actions: every text answer is decoded into a fixed shape (the provider's structured output, or the strict decoder
   of `server/internal/ai/jsonreply.go` for the OpenAI-compatible and Gemini adapters) and shown as text; AI voice
   answers are audio clips stored per user (`server/internal/aispeech`).
11. **Build and release.** Dependencies, base images and GitHub Actions enter the build; CI publishes the image to
   `ghcr.io/elaktrato/qinqin`.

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
| OIDC (#337) | Strict issuer; no account found or linked by email; links made only by the signed-in user; qinqin's own second step unless the admin trusts the service's; guarded client; group claims (#379) grant only through an allow-list of exact values the admin set (re-authenticated), only when an account is made, and an approval never grants admin | `server/internal/auth/oidc.go`, `oidc_groups.go`, `server/internal/api/oidc.go`, `oidc_client.go` |
| GitHub, Discord, X (#343) | The OIDC flow's rules with fixed endpoints and issuer (no discovery, nothing an admin types reaches the network); PKCE S256 and state; the subject is the provider's numeric account id; the email counts as verified only where the provider says so; the access token reads the account and is revoked at once; no group rules. A confirmation through them proves control of the provider account, not a fresh sign-in (no auth_time), so it never counts as the second step, even for a trusted provider | `server/internal/auth/oidc_kinds.go`, `server/internal/api/oauth_adapters.go` |
| Browser headers (#326) | A strict CSP (SvelteKit's start-up script by hash, no inline script or eval, `frame-ancestors 'none'`, Trusted Types with a `default` policy that allows almost nothing); a nothing-allowed CSP on API answers; `nosniff`, `no-referrer`, COOP/CORP, `Permissions-Policy`; HSTS when `QINQIN_PUBLIC_URL` is https; violations logged | `server/internal/secheaders`, `docs/contracts/headers/`, `apps/web/src/lib/security/trustedTypes.ts` |
| Supply chain (#327) | `go mod verify`, `govulncheck`, `npm audit` with registry signatures, licence checks, the Gradle wrapper check, Trivy on the image; actions pinned to commits, base images to digests; Dependabot; SBOMs and provenance on release images; dated exceptions | `.github/workflows/security.yml`, `build.yml`, `.github/dependabot.yml`, `.github/vulnerability-exceptions.json` |
| Code scanning | CodeQL on the Go server, the TypeScript and JavaScript, and the Android shell's Java, on every pull request and push and weekly | `.github/workflows/codeql.yml`, `.github/codeql/codeql-config.yml` |
| Secrets at rest (#328) | Every secret-looking column classified (a test fails otherwise); AES-256-GCM sealing bound to the row; `qinqin secret status/rotate/forget-unreadable`; umask 077 and a tightened data directory; secrets never in API answers, the audit log or log lines (tested) | `server/internal/atrest`, `server/internal/secretbox`, `server/cmd/qinqin/secret.go`, `perms.go` |
| Backups | The server backup download behind the password and second step, through a single-use ticket; personal exports hold no secrets (tested); off-site archives encrypted with age to a key only the admin's passphrase opens | `server/internal/backup`, `server/internal/offsite`, `server/internal/api/handlers_backup.go`, `handlers_admin_offsite.go` |
| Social safety (#329) | Two-way silent blocks; `safety.CanInteract` before any person reaches another; the contact rule; reports and moderation; per-feature budgets | `server/internal/safety`, `server/internal/api/safety_social.go`, `handlers_safety.go`, `docs/contracts/safety/` |
| Quotas (#317) | Per-user storage quotas by category, refused before writing, a personal restore's books included (#330 review uploads-2); orphan sweeps | `server/internal/storage`, `server/internal/api/handlers_storage_quotas.go`, `docs/contracts/storage/` |
| Outbound request guard | `netguard`: link-local, metadata, unspecified and multicast never; loopback and private only with the feature's `QINQIN_*_ALLOW_PRIVATE`; the dialled address checked after DNS; redirects checked or not followed; no environment proxy where it would bypass the check; push always on the strict policy | `server/internal/netguard`, `server/internal/ai/netguard.go`, `server/internal/library/textimport/fetch.go` (also news feeds, `server/internal/library/feeds`), `server/internal/library/sources`, `server/internal/webpush/send.go`, `server/internal/offsite/target.go`, `server/internal/update/trigger.go`, `server/internal/mail/send.go`, `server/internal/api/oidc_client.go`, `server/internal/fetchpack`, `server/cmd/qinqin/*_env.go` |
| Client addresses | `X-Forwarded-For` believed only from trusted proxies (`QINQIN_TRUSTED_PROXIES`; the compose file trusts none by default, because Docker's userland proxy makes outside clients look private), walked from the right; addresses only as hashed in-memory limiter keys | `server/internal/api/client_ip.go` |
| Metrics | A separate listener, off by default, a token required off loopback, no labels a request can choose freely | `server/internal/metrics`, `server/internal/config/config.go` (the checks), `server/cmd/qinqin/metrics_env.go` |
| Update path | The container never gets the Docker socket; the host agent treats the shared directory as hostile (no symlink is followed, the request is moved into a root-only directory first) and verifies the image's cosign signature before it changes anything, when cosign is installed (#582); provider secrets from the environment only; applying needs the password, the second step and a recent backup (or a recorded skip) | `server/internal/update`, `server/internal/api/handlers_update_apply.go`, `deploy/host-agent/` |
| Maintenance | A read-only mode that still lets sign-out, revocation, blocks and moderation through | `server/internal/maintenance`, `docs/contracts/maintenance/` |
| Service worker | The API cache partitioned by SHA-256 of the request's credential (the `Authorization` value or the session key); other partitions deleted at sign-in, all at sign-out after marking them so the worker refills none, a 401 deletes the partition; lookup rows scrubbed before caching; `no-store` answers never cached | `apps/web/src/service-worker/index.ts`, `apps/web/src/lib/pwa/sw/`, `docs/contracts/pwa/` |

## Threats by boundary

The threats each boundary has to stop, by STRIDE (**S**poofing, **T**ampering, **R**epudiation, **I**nformation
disclosure, **D**enial of service, **E**levation of privilege), the control that stops each one, and what is left.
"Left" is what remains: a risk the project accepts ([Accepted risks](#accepted-risks)), planned hardening with its
issue, ground a review focus area covers, something [out of scope](#out-of-scope), or none. A threat that has no
control is a vulnerability and is reported privately ([`SECURITY.md`](../../SECURITY.md)), never added here.

### 1. Browser ↔ server

| | Threat | Control | Left |
|---|---|---|---|
| S | Guessing or replaying a password, a second-step code or a reset link | argon2id, layered sign-in throttles, per-user code budgets, TOTP replay refusal, single-use hashed links | A reused password on an account without a second step (accepted) |
| S | Cross-site request forgery with the session cookie | `SameSite=Strict`; the cookie counts only with its key in `X-Qinqin-Csrf`, never with `Authorization` or on a request marked same-site or cross-site | none |
| S | A stolen personal access token | Stored as SHA-256; `read` or `write` scope and an optional workspace limit; refused on account, admin, backup, AI and journal routes; revocable | Its scope until revoked (accepted) |
| T | Changing another user's object through an id in the path or body | The route table's `owner`, 404 for another user's object, `TestAuthorizationMatrix` | Routes the matrix does not walk (focus area 1) |
| R | An admin or group admin denies a change | The audit log (`auth_audit`, `server/internal/auth/audit.go`): actor, action and target, with a detail vocabulary that cannot hold a secret; every write route declared admin or group-admin in the route table reaches a row or names why it needs none (`server/internal/api/audit_sweep_test.go`, #583) | Group admins' homework and challenge settings, and a group admin's power inside a plain user route (removing a member's challenge), are not recorded (accepted: they stay inside the group); an administrator with database access can edit the log (accepted) |
| I | Script in another user's browser through shared content (stored XSS) | No HTML sink for user content, strict CSP, Trusted Types, SVG rebuilt from an allowlist | Focus area 4 |
| S | A reset or confirmation link in a mail points at an attacker's host (Host header poisoning) | Mail links are built from the public address in the mail settings (`server/internal/mail/settings.go`), never from the request | none |
| S | A web page drives the browser add-on to act with the learner's token | Only trusted pointer events look up; the token is used only by the add-on's own pages (background and frame), is never sent to the content script, and sits in `storage.local`, which web pages cannot read (content scripts could; ours never does); frame keys on the add-on's own frames | Focus area 4 |
| I | Enumerating accounts through sign-in, registration, reset or address change | The same answer for known and unknown addresses | Registration says when a username is taken (accepted) |
| I | Fingerprinting the release to pick a known bug | `GET /api/version` names the release, commit and build date only to a full session; a signed-out answer has `app`, `contract` and `bridge` only (contract 210) | The contract number, which a client needs, narrows the release down; the web app's files differ between releases (accepted) |
| D | Exhausting CPU or disk through sign-in, uploads, AI or speech | Rate limits, the hash gate, quotas, per-user AI and speech budgets, the speech queue | Volumetric DoS (out of scope) |
| E | A plain member reaching admin or group-admin routes; a token reaching account routes | Access levels in the route table, `tokengate.go`, re-authentication for changes that lower protection | none |

### 2. Android shell and device

| | Threat | Control | Left |
|---|---|---|---|
| S | Another origin calls the native plugins | Plugins answer only the server's origin, the bundled first-run page and, for a plain-http server, the web app bundled in the APK at the server's own name under `localhost` (#456; it cannot call setServer); other hosts open in the system browser | What script on the origin can do once there (accepted) |
| T | A plain-http network rewrites the web app | For a plain-http server the shell runs the web app built into the APK (signed with the app), with a meta CSP and Trusted Types like the server's; only API answers cross the network | API answers on a hostile home network (accepted, as above) |
| T | Another app changes the saved server or injects a route | Only the first-run page may `setServer`; the change-server shortcut targets an activity that is not exported; notification taps come only through the app's own `PendingIntent` | none |
| I | Another app, a backup or a device transfer reads the widget, the saved server or the session | `SharedPreferences` private to the app; cloud backup off (`android:allowBackup="false"`) and, from Android 12, every domain excluded from cloud backup and device-to-device transfer (`apps/android/android/app/src/main/res/xml/data_extraction_rules.xml`, #581); the widget holds no card, word or session | A rooted phone, or someone with the unlocked phone (out of scope) |
| I | Plain HTTP to a server on the internet | Plain HTTP accepted only for a private host, on the first-run screen and again natively (`ServerStore.isAllowedOrigin`) | A hostile home network on plain HTTP (accepted: the self-hoster's TLS choice) |
| S | A forged certificate for the server | The system trust store, and CAs the person installed on the phone (for a home-lab CA) | A CA the person installed is trusted (accepted) |
| D | Shared text floods the shell | A short queue of shared items (`IncomingStore.java`), handed to the web app, which validates them like any input | none |

### 3. Server ↔ outbound

| | Threat | Control | Left |
|---|---|---|---|
| S | A forged answer from a provider, the update source or a pack download | Pack downloads over HTTPS only and pinned by SHA-256; the strict OIDC issuer and ID token checks | A target an admin configures without TLS (accepted); a compromised third party itself (out of scope) |
| I | SSRF into the LAN or cloud metadata through a URL import, a news feed, AI endpoint, OIDC discovery, push or off-site target | `netguard` on every outbound client whose target a user or an admin chooses (the release check goes only to `api.github.com`), checked after DNS and on every redirect; private ranges only behind a per-feature switch | The private reach an admin turns on with `QINQIN_*_ALLOW_PRIVATE` (accepted) |
| S | A malicious identity provider takes over an account (an email claim that matches another account) | No account is found or linked by email; a link is made only by the signed-in user; qinqin's own second step unless the admin trusts the service's | An identity provider the admin trusts for the second step (accepted) |
| I | Prompts and a key reach a third party | Each user's key goes only to its own provider; a custom endpoint is registered by an admin and bound into the sealed key | Prompts sent to an endpoint the admin chose (accepted) |
| I | Secrets echoed into logs or answers | Secrets sealed at rest and kept out of answers, the audit log and logs (tested) | none |
| D | Huge or slow answers | Size caps and deadlines in each client | Focus area 5 |

### 4. Uploads and parsers

| | Threat | Control | Left |
|---|---|---|---|
| T | Path traversal or links in an archive | The intake's zip checks, `O_EXCL` staging, display-only names | none |
| E | Code execution through a parser | Pure-Go parsers fuzzed in CI (`fuzz.yml`); the only native parsers run as child processes (boundary 9) | Native helper bugs (boundary 9, accepted) |
| E | A crafted PDF, epub or subtitle file runs script on the app's origin (in the browser, where the session key and the Android bridge are) | pdf.js without system fonts, font faces or XFA and with page and image caps (`apps/web/src/lib/features/reader/pdf/pdfjs.ts`); the CSP with no eval; Trusted Types; no HTML sink for file content | Focus area 4 |
| D | Zip bombs, decompression and pixel bombs | Caps while reading, decoded-byte caps for images (`server/internal/imaging`), deadlines | none |
| D | A recording sent to be transcribed (#430) is huge or not what it claims | The intake's `hearing` rule (481,024 bytes, WAV by content) and `hearing.CheckWAV` (PCM, mono, 16 kHz, 0.3 to 15 s, every chunk inside the body) before any provider call; for a spoken conversation reply (`POST /api/hearing/transcribe`) the `transcribe` rule (1,921,024 bytes) and `hearing.CheckSpokenWAV` (the same format, at most 60 s), on the same lane (120 an hour, one in flight); the samples are never decoded on the server | none |
| E | An admin's legal page (#339) runs script for every visitor, signed in or not | The Markdown is parsed into a tree and drawn as text, never as HTML (`apps/web/src/lib/branding/markdown.ts`); a link keeps only an `http:`, `https:`, `mailto:` or same-site address; the logo is redrawn as a PNG (`server/internal/branding/logo.go`) and served with `nosniff` | none |
| I | A pack or theme serves script | Recorded content types, `nosniff`, the API's nothing-allowed CSP, SVG rebuilt from an allowlist | Focus area 2 |

### 5. Admin-only surfaces

| | Threat | Control | Left |
|---|---|---|---|
| S | A stolen admin session performs destructive changes | Password and second step again for backups, updates and changes that lower protection | What needs no re-authentication, until the session is revoked (accepted) |
| T | The container writes a request the host agent misreads | The host agent moves the request into a root-only directory first and follows no name the container controls | none |
| I | The metrics listener leaks data | Off by default, token off loopback, no free-form labels | none |
| I | A server archive is downloaded by someone else | Password and second step, then a single-use download ticket | none |
| S | A leaked problem-report reader key (`qq_prk_…`) | Stored as SHA-256 and shown once; reaches only `/api/problem-reports/reader…` (list reports without the reporter, email addresses replaced; set status, issue address and note); wrong keys spend the client address's sign-in budget; revocable at once; every change it makes is audited | It can read and re-mark the reports until revoked (accepted) |
| I | A person's report reaches a public issue with personal details | The form asks for none; diagnostics are opt-in, in closed forms with scrubbed error messages and no account, address or study content; the export and the reader key never name the reporter and replace email addresses; the export renders everything people wrote as inert text | What a person writes in their own words besides email addresses (accepted: the form tells them a report may become public) |
| T | An off-site archive is replaced or rolled back in the bucket | The archive is encrypted with age to the admin's key; the target is trusted to keep what it stores | A party with write access to the bucket (accepted: age gives confidentiality, not authorship) |

### 6. Group boundaries and social features

| | Threat | Control | Left |
|---|---|---|---|
| I | Shared text stays readable after its author leaves the group or unfriends | A group share counts only while the author is an active member (`journalshare`); unfriending ends direct shares | A deck published to the group stays (accepted) |
| I | A former member keeps reading a group's shares | A viewer sees a group's shares and decks only while an active member | Copies of a shared deck a member already imported (accepted) |
| E | A group admin reaches members' private data or another group | Group routes 404 to non-members; group-admin scope limited to the group; hides scoped to the group | none |
| D | Harassment past a block | Two-way silent blocks, `safety.CanInteract` before every contact, reports and per-feature budgets | none |

### 7. Service worker cache

| | Threat | Control | Left |
|---|---|---|---|
| I | The next user of a shared device reads the previous user's cached answers | The cache partitioned per credential, marked and deleted at sign-out, other partitions dropped at sign-in | Offline data until sign-out on a device the user leaves signed in (accepted) |

### 8. Server ↔ host

| | Threat | Control | Left |
|---|---|---|---|
| E | A code execution in the server takes the host | The server drops from root to uid 10001 before any command runs (`server/cmd/qinqin/runas.go`); no Docker socket, `no-new-privileges`, no published metrics port | A container the admin keeps on root (an empty `QINQIN_RUN_AS`), and the container's root while the entry step hands the data over (accepted, see below) |
| I | Other host users read the data volume | umask 077, the data directory and backups tightened at start | The self-hoster's host (out of scope) |

### 9. Server ↔ native helpers

| | Threat | Control | Left |
|---|---|---|---|
| E | A crafted image or text exploits Tesseract or the speech engine | Separate processes; both run as uid 10002 (unreadable binaries, launcher kills its user's processes outside active runs whenever a run ends; the server stops if the launcher ends); Tesseract only sees a JPEG the server encoded itself; the speech engine gets input from at most 200 code points of normalised text, only the ONNX Runtime library path in its environment and its pack as descriptors, never a path into `/data` | Both share the network, files everyone may read (a secret mounted world-readable) and, while runs overlap, each other's runs: a speech engine that runs for minutes beside a photo's Tesseract (accepted, #574) |
| D | A helper hangs or eats memory | Timeouts, concurrency limits, the speech queue, idle unload | none |

### 10. AI providers as content

| | Threat | Control | Left |
|---|---|---|---|
| T | Prompt injection in a fetched page or a book steers the model's answer | No tools or actions; strict JSON decoding into fixed shapes; answers shown as text, never as HTML | A misleading explanation or correction for the learner who sent the text (accepted) |
| I | A learner's key leaks or is used by another user | Keys sealed and bound to user, provider and endpoint; never in answers or logs; AI routes refuse access tokens | none |
| D | Running up the key owner's bill | Per-user AI limits (`server/internal/ai/limiter.go`; transcriptions of a take, #430, on their own lane of 120 an hour) | none |
| I | A learner's voice reaches a third party | A take is sent only when the learner presses **Check if it was understood**, or **Stop and write it down** on a spoken conversation reply, after the page named the provider and model; only the recording and the language go out (never the target text), to the person's own provider or the server's; nothing is stored or logged (`server/internal/api/handlers_hearing.go`) | The provider's own retention of the recording (the learner's choice of provider, accepted) |
| I | The sound of an audio or video file reaches a third party (automatic subtitles) | Sent only after the learner chose **Write them automatically** on the video page, which names the provider and model first; only pieces of at most 30 s of sound and the language go out, nothing is stored or logged; the route is gated by `uploadTexts` and has its own hourly lane (450) | The provider's own retention of the pieces (the learner's choice of provider, accepted) |
| T | A transcription steers the page | The answer is cleaned (`hearing.Clean`, `hearing.CleanSpoken`, `hearing.CleanPiece`) and shown as text; a check's only feeds a comparison; a spoken conversation reply only fills the message field, which the learner reads and sends as their own message (never sent by itself), so it reaches the partner's prompt only as typed text would; a subtitle piece's text only becomes lines of a video text the learner imports | none |

### 11. Build and release

| | Threat | Control | Left |
|---|---|---|---|
| T | A compromised dependency, base image or action puts code in the image or the browser | Actions pinned to commits and base images to digests; `go mod verify`, `npm audit` with registry signatures, the Gradle wrapper check; Dependabot; `scripts/workflows.test.mjs` | A malicious release no scanner knows yet, past Dependabot's cooldown (accepted) |
| T | A workflow is turned against the repository (script injection, broad tokens) | No `${{ }}` inside `run:`, `permissions:` on every job (`scripts/workflows.test.mjs`) | Focus area 5 |
| I | A known vulnerability ships | `govulncheck`, `npm audit` and Trivy gate CI; exceptions are dated (`.github/vulnerability-exceptions.json`) | A finding with no fix yet, under a dated exception (accepted) |
| R | Nobody can tell what went into a release | SBOMs and provenance on release images | none |
| S | A tampered Android APK | Built and signed with the release key on the owner's machine, uploaded to a draft release and published by hand ([`docs/release-checklist.md`](../release-checklist.md)) | One machine holds the key (accepted) |
| S | A tampered add-on zip | Built by CI and attached with `SHA256SUMS` in the same release | The checksums prove integrity, not authorship (accepted) |
| S | A tampered image in the registry or a moved tag | Release images signed with Sigstore cosign by digest ([hardening guide](../wiki/Admin-hardening.md)) | Portainer, Watchtower and a host agent without cosign update by tag, unverified (accepted) |

## Accepted risks

Decisions the project made on purpose. A change to one of them is a change to this model.

- **The container starts as root.** The image has no `USER`, so that the binary can hand an older install's data
  directory to uid 10001 (#574); it does that, then drops to that user for good before it parses a flag or reads a
  request, `docker compose exec` commands too. Until then it reads only its environment, `/proc/self/mountinfo` and
  `status`, the mode bits of the `QINQIN_*_FILE` files (links followed), and the listings and owners of the directories it hands over, each held open as an `os.Root` (no link is
  followed, even one swapped in mid-walk; no entry on another mount (by statx mount id, per entry through the directory's handle; by mountinfo path and
  device on kernels before 5.8) is changed or entered; a file with several hard links is changed only when all of them are inside; a backup or agent directory is
  changed only when neither it nor a directory above it is a link or another user's, and inside the data directory
  only through an `os.Root` on it). A data directory below a directory that is a link or not root's stops the command. An empty `QINQIN_RUN_AS`
  keeps uid 0, and so does a container without CAP_SETUID until uid 10001 owns the data directory (then it stops); the hand-over runs only while root owns the data
  directory (no process of the new user has run), and a reason to stop it then keeps uid 0; once uid 10001 owns the
  data directory no root start walks it again, and every start drops (or, without the capabilities, refuses).
  Files a host keeps in the backup directory stay root's, but uid 10001 owns that directory and can rename or
  delete them. A root-owned file a running uid 10001 process swaps for a hard link between the
  check and the chown is handed over; hosts keep `fs.protected_hardlinks=1` (the default), which stops that user from
  linking a file it does not own.
  `docker compose exec qinqin sh` is still a root shell. The [hardening guide](../wiki/Admin-hardening.md) still
  recommends user-namespace remapping or rootless Docker, which also make the start step's root unprivileged.
- **Script on the origin acts as the user.** The session key in `localStorage` means a script running on the origin can
  make requests while the page is open, and in the Android shell call the native bridge, though it cannot carry the
  session away. The CSP, Trusted Types and the rule of no HTML sinks for user content are what keep script off the
  origin; getting script there is a vulnerability.
- **Unkeyed manifest in personal exports.** The SHA-256 sums prove integrity, not authenticity; a restore re-validates
  every entry under the routes' rules instead.
- **Feature switches are not access control.** Account and workspace switches (`docs/contracts/features/`) only hide a
  feature in the client; the server keeps accepting its data. Group permissions are the server-enforced control.
- **Frozen shared decks.** A deck published to a group stays after its author leaves; it is a copy, not live text. A
  copy a member imported stays theirs after they leave.
- **The second step is optional.** An account without one falls to a reused password; the throttles slow guessing,
  not a known password. An administrator can require a second step.
- **Re-authentication covers changes that lower protection, not every change.** A stolen admin session can act until
  it is revoked.
- **Taken usernames are visible at registration.** Usernames must be unique, so registration says when one is taken;
  email addresses are never revealed.
- **Offline data on a signed-in device.** The service worker cache stays until sign-out.
- **The native helpers share one user.** Tesseract and the speech engine both run as uid 10002 (`QINQIN_HELPER_AS`)
  with no access to `/data` or the server's process, but share the container's network and each other: a speech engine
  stays up between clips (until `QINQIN_SPEECH_IDLE`), so code execution in one can reach a run of the other while both
  are up (a photo's text, a clip's text, the speech pack's files). When a run ends the launcher kills its user's
  processes outside the active runs' process groups (each run is a session of its own, so no process of another run
  can join one). Their binaries are unreadable to that user, so neither attaches to the other.
- **Private reach is the admin's choice.** `QINQIN_*_ALLOW_PRIVATE` lets one feature's outbound requests reach the LAN.
- **An identity provider the admin trusts for the second step.** When the admin trusts a service's own second step,
  that service's sign-in is enough.
- **An access token is good for its scope until revoked.** It is hashed, scoped and kept off sensitive routes, not
  bound to a device.
- **A problem-report reader key is good until revoked.** It is hashed and limited to reading the reports and setting
  their status, issue address and note; it is not bound to a program or an address.
- **Supply-chain zero-days.** Dependabot updates below a major version are merged automatically after a cooldown when
  CI passes; a malicious release nobody has flagged yet can get in. Unfixable findings ship under dated exceptions.
- **Outbound targets without TLS.** An administrator may point a custom AI endpoint or the update provider's webhook at
  a LAN address without TLS, and may send mail without TLS to any mail server (only sign-in credentials need TLS);
  mail then carries reset links and codes in clear.
- **The Android release key lives on one machine.** It never reaches GitHub, so CI cannot leak it; losing or leaking
  that machine's keystore is the owner's risk to manage.
- **Add-on checksums are not signatures.** `SHA256SUMS` sits in the same release as the zips it describes.
- **Updates by tag are verified only by the host agent with cosign.** The host agent checks the cosign signature of the
  image it updates to (the release workflow at that tag, or main for `latest`) when cosign is installed on the host,
  then pulls and starts the verified digest; without cosign it updates unverified unless `VERIFY_SIGNATURE=require`.
  `latest` accepts any signed build of `main`, so a moved `latest` can go back to an older one, and a request (which
  the container writes) may name any older signed release. Portainer, Watchtower
  and a `docker compose pull` by hand take the tag without a check. The hardening guide shows how to verify an image by hand.
- **The administrator is trusted with the server.** They can read and change the database and the audit log, but not
  sealed secrets without `QINQIN_SECRET` or off-site archives without the passphrase.
- **A user-installed CA on Android.** The shell trusts CAs the person installed, so a server with a home-lab CA can be
  reached; such a CA is the person's own choice and needs a screen lock.
- **Off-site storage is trusted to keep archives.** age keeps an archive secret from the bucket, not tamper-proof.
- **Custom AI endpoints.** Prompts and the user's key go to the endpoint an administrator registered.
- **Prompt injection changes only the answer.** With no tools and fixed answer shapes, steered output is limited to
  wrong learning content for the person who sent the text.
- **Plain HTTP behind the proxy.** The server listens on plain HTTP; TLS is the self-hoster's reverse proxy. HSTS is
  sent when `QINQIN_PUBLIC_URL` is https. The Android shell allows plain HTTP to a server on a private network, where
  a hostile home network can read it.

## Keeping this model current

This document is part of the code: a change that adds or moves a boundary updates it in the same pull request. That
means a change that adds

- an outbound client whose target a user or an admin chooses (it must go through `netguard` and be listed in boundary
  3, the controls table and focus area 5),
- a parser, an upload route or a native helper (boundary 4 or 9, and the intake's coverage test),
- an exported Android component or a native plugin method (boundary 2),
- a new kind of shared content or a social feature (boundary 6),
- a new secret or credential (the assets table and `server/internal/atrest/inventory.go`),
- or a new actor, such as a webhook or a public route that accepts content.

The pull request template asks about it. `apps/web/tests/repo/securityDocs.test.ts` keeps every full repository path
this page names (one that starts at a top-level folder) pointing at a file that exists. Each independent review (#330,
#424) starts from this page and updates it with what it found.

## In scope

- The server (`server/`), the CLI commands in the image, the Docker image and `docker-compose.yml`, the host agent
  (`deploy/host-agent/`).
- The web app (`apps/web`) with its service worker, the browser add-on (`apps/extension`) and the Android shell
  (`apps/android`) as far as it exposes native features to web content.
- Every file format the server accepts or fetches, bundled packs included: a pack is untrusted input even when an
  administrator installs it.
- The CI workflows in `.github/workflows` and the release path: the image on `ghcr.io/elaktrato/qinqin`, the Android
  APK and the add-on zips.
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
- Self-builds with changed code or with build arguments other than the documented `WITH_*` switches, and forks.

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
  `corrections`, `challenges`, `groupboard`, `activityfeed`, `friends`, and `server/internal/safety` (`CanInteract`, blocks).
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
  images pack), `server/internal/imaging`, `server/internal/avatar`, the server logo (`server/internal/branding/logo.go`).
- Reader input: `server/internal/library/epub`, `server/internal/library/textimport` (`html.go`, `subtitles.go`,
  `decode.go`, `fetch.go`), `server/internal/library/sources`.
- Personal restore (`server/internal/backup/restore.go`, `handlers_backup_restore.go`): a personal archive is
  untrusted input from its own user. The manifest's SHA-256 sums are unkeyed (integrity, not authenticity), which
  is accepted because the restore re-validates every entry and applies the routes' rules (group permissions, the
  books quota); there is no MAC (#330 review). Themes
  (`server/internal/themes`), journal photos and OCR (`server/internal/journal/ocr.go`) and the
  speech engine (`server/internal/speech/engine`), the server's only child processes (boundary 9).
- Sync pushes as a parser of client data: `server/internal/sync`.

### 3. Accounts, sessions and cryptography

Can anyone take over an account, keep a session they should have lost, or read a secret?

- Sign-in, sessions and tokens: `server/internal/auth` (`session.go`, `tokens.go`, `password.go`,
  `password_policy.go`, `principal.go`), `server/internal/api/authlimit.go`, `client_ip.go`,
  `server/internal/ratelimit`.
- Second factors and recovery: `auth/mfa.go`, `totp.go`, `passkeys.go`, `challenges.go`, `resets.go`, `invites.go`,
  `registrations.go`, `recover.go`; `api/handlers_login_mfa.go`, `handlers_reset.go`, `passkeys.go`.
- OIDC: `auth/oidc.go`, `auth/oidc_kinds.go`, `api/oidc.go`, `oidc_admin.go`, `oidc_client.go`, `oauth_adapters.go` (#343).
- Admin re-authentication and bulk actions: `admin_reauth_rules.go`, `auth/bulk.go`, `handlers_admin_users.go`.
- Sealing and rotation: `server/internal/secretbox`, `server/internal/atrest`, `server/cmd/qinqin/secret.go`; the
  off-site key wrapping in `server/internal/offsite`; download tickets in `handlers_backup.go`.

### 4. The web client

Can content reach script, or a token leave the browser?

- The token: `apps/web/src/lib/api/client.ts`, `apps/web/src/lib/auth/auth.svelte.ts`.
- The CSP and Trusted Types: `server/internal/secheaders/secheaders.go`, `report.go`,
  `apps/web/src/lib/security/trustedTypes.ts`, `apps/web/src/hooks.client.ts`, `docs/contracts/headers/policy.json`.
- Rendering of shared and pack content: shared journal entries and comments, shared notes, corrections, books in the
  reader, display names, pictures (`apps/web/src/lib/api/svg.ts`, `images.ts`), imported themes, the server's legal
  pages (`apps/web/src/lib/branding/markdown.ts`, `Markdown.svelte`).
- Files parsed in the browser: PDFs (`apps/web/src/lib/features/reader/pdf/pdfjs.ts`), videos and subtitles
  (`apps/web/src/lib/features/reader/video/video.ts`), text imports (`apps/web/src/lib/features/reader/textImport.ts`).
- The service worker: `apps/web/src/service-worker/index.ts`, `apps/web/src/lib/pwa/sw/` (`partition.ts`, `scrub.ts`,
  `strategies.ts`, `lifecycle.ts`); sign-out and account switches on a shared device.
- The Android bridge: `apps/android/android/app/src/main/java/qinqin/shell/` (`ShellPlugin.java`, `FilesPlugin.java`,
  `SharePlugin.java`, `ShellWebViewClient.java`, `MainActivity.java`, `BundleMode.java`), `apps/android/src/firstrun/`,
  `apps/web/scripts/android-bundle.mjs` (the bundled page's CSP),
  `docs/architecture/0010-android-shell-and-native-bridge.md`.
- The browser add-on and CORS: `apps/extension/src/background.ts`, `apps/web/src/lib/features/reader/addon/`
  (`pageAgent.ts`, `worker.ts`, `frameHost.svelte.ts`), `server/internal/api/cors.go`, `appcors.go`.

### 5. Infrastructure

Is the shipped deployment safe by default, and can the server be turned against its own network?

- Image and compose: `Dockerfile` (starts as root and drops to uid 10001, `server/cmd/qinqin/runas.go`; `apk upgrade`; pinned digests), `docker-compose.yml`
  (`no-new-privileges`, no metrics port published, no Docker socket), `scripts/dockerfile.test.mjs`.
- CI and release: `.github/workflows/*.yml`, `.github/dependabot.yml`, `.github/vulnerability-exceptions.json`,
  `scripts/workflows.test.mjs`, `scripts/vuln-gate.test.mjs`.
- The update path: `server/internal/update` (`check.go`, `provider.go`, `trigger.go`), `handlers_update_apply.go`,
  `deploy/host-agent/qinqin-update.sh` (runs as root on the host and reads a request file the container writes; it
  moves the request out of the shared directory before reading it and never follows a name the container controls,
  `scripts/update-agent.test.mjs`).
- Backups: `server/internal/backup`, `server/internal/offsite`, `server/cmd/qinqin/backup.go`, `backup_decrypt.go`.
- Outbound requests and their size caps and deadlines: `server/internal/netguard` and every client on it (AI
  `server/internal/ai/netguard.go`, push `server/internal/webpush/send.go`, mail `server/internal/mail/send.go`, OIDC
  `server/internal/api/oidc_client.go`, off-site `server/internal/offsite/target.go`, URL import
  `server/internal/library/textimport/fetch.go`, the sources client `server/internal/library/sources/sources.go`, the
  update provider `server/internal/update/trigger.go`, speech pack downloads `server/internal/fetchpack`), and the
  switches, read once by `server/internal/config` and used by `server/cmd/qinqin/*_env.go`.
- Listeners and exposure: `server/cmd/qinqin/main.go` (server timeouts), `metrics_env.go`, `/healthz`,
  `/api/version`, `perms.go` (umask and data directory modes).
