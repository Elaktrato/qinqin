# Environment variables

Set them in a `.env` file next to `docker-compose.yml`, in the shell, or (Portainer) in the stack's Environment variables. `docker-compose.yml` passes every server variable below to the container. It does not pass `QINQIN_PACKS` (the image sets it), the command-line `QINQIN_PASSWORD` or `TESSDATA_PREFIX`: set those yourself where you need them (for example `docker compose exec -e QINQIN_PASSWORD=...`).

## Stack variables (read by Docker Compose)

| Variable | Meaning |
|---|---|
| `QINQIN_IMAGE` | The image to run. Default `ghcr.io/elaktrato/qinqin:latest`; for production pin a release such as `ghcr.io/elaktrato/qinqin:v0.6.0` ([Deploying](Admin-deploying#release-images-and-versions)). The compose file also passes it into the container, so Settings → Admin → Updates knows which tag runs |
| `QINQIN_PORT` | The published host port. Default 8080 (the container always listens on 8080); `127.0.0.1:8080` publishes it on loopback only |
| `QINQIN_DATA_VOLUME` | Default `qinqin-data`, a named volume that works everywhere, Portainer included. A value starting with `./` or `/` bind-mounts that host directory instead: `./data` (next to the compose file; plain compose only, a relative path is unreliable in Portainer; also the way to keep an old quick-start install) or an absolute path such as `/srv/qinqin/data`. The directory must be writable by root, the user the image runs as |

## Server variables

| Variable | Meaning |
|---|---|
| `QINQIN_SECRET` | 32 random bytes, base64 (standard or URL alphabet, padded or not); generate with `head -c 32 /dev/urandom \| base64`. Seals the users' AI keys, the SMTP password, the authenticator (TOTP) secrets, the web push key and the off-site backup credential ([Secrets at rest](Admin-secrets)). Optional: empty means AI keys, authenticator apps and a stored mail password are unavailable, and the rest works (no weak default key is ever used). Never written to `/data`: back it up separately. Details: [AI providers and offline OCR](Admin-AI-and-OCR#the-server-secret) |
| `QINQIN_SECRET_PREVIOUS` | Only while rotating: the old secret, for one restart or for `qinqin secret rotate` ([Secrets at rest, rotation and backups](Admin-secrets#checking-and-rotating-qinqin_secret)). An invalid value is ignored with a log line |
| `QINQIN_TOKEN_DAYS` | Lifetime in days of a [personal access token](API-Access-tokens) whose creator names none, and the app's preselected choice. Default 90 (1 to `QINQIN_TOKEN_MAX_DAYS`) |
| `QINQIN_TOKEN_MAX_DAYS` | The longest lifetime of an access token in days, 1 to 365 (default 365). Lowering it also shortens older tokens at the next start, to their creation plus this many days |
| `QINQIN_BOOTSTRAP_ADMIN` | Username of the bootstrap administrator, created at a start while the instance has no users, before the port opens; that admin must set a new password at the first sign-in. Empty: `admin`. `off` (any case): no administrator is created; create one with `qinqin adduser --admin`, and until then registration stays closed. Look-alikes (`false`, `none`, `disabled`, `disable`, `no`, `0`, `n`, `nobody`, `null`) stop the server with a hint to use `off`. Ignored once users exist, so it can stay set; a start then logs only when no active administrator exists, naming the fix. See [Deploying](Admin-deploying#the-bootstrap-administrator) |
| `QINQIN_BOOTSTRAP_PASSWORD` | That admin's initial password (the password policy: at least 12 characters with a number, both letter cases and a special character, not the username and, when a list is installed, not a common password). Empty: four groups of five random characters are generated and printed **once** in the container log (`bootstrap: initial password ...`); there is no fixed default. A supplied password is never logged; remove it from the stack after the first sign-in. Ignored (with a log line) while `QINQIN_BOOTSTRAP_ADMIN` is `off` |
| `QINQIN_COMMON_PASSWORDS_FILE` | Path to a common-password list for the password policy (#316): one password per line, plain text or gzip, at most 64 MiB. Unset (the default): no list, and the "not a common password" rule is skipped (none ships with qinqin; see [Email and security](Admin-email-and-security)). A set path that cannot be read stops the server, `qinqin adduser` and `qinqin recover` |
| `QINQIN_PUBLIC_URL` | Optional: the address people use to reach the server, such as `https://qinqin.example.org` (no path, query or login). Passkeys are bound to its host name; without it they use the public address of Admin → Email, and without either they are off. Sign-in services (OpenID Connect) need it: their redirect URI is built from it. A malformed value stops the start. An `https://` address also turns on `Strict-Transport-Security` (one year, this host only; [Security headers](Admin-proxy-and-rate-limiting#security-headers)). See [Email, two-step sign-in and security](Admin-email-and-security#passkeys) |
| `QINQIN_VAPID_SUBJECT` | Optional contact for web push (the VAPID `sub` claim push services may use): `mailto:you@example.org` or an https address. Default: the project page. The push key itself is made on first use and sealed with `QINQIN_SECRET`; see [Reminders](Reminders#for-administrators) |
| `QINQIN_UPDATE_TOKEN` | Optional GitHub token (no scopes) for the release check of Settings → Admin → Updates, for servers whose shared address hits GitHub's anonymous rate limit. Sent only to `api.github.com`; never stored or shown. See [Updates and the release check](Admin-updates) |
| `QINQIN_UPDATE_PROVIDER` | How Settings → Admin → Updates applies an update: empty or `manual` (default: the page shows the steps), `portainer` (a stack webhook), `watchtower` (its HTTP API) or `agent` (a systemd unit on the host). qinqin never gets the Docker socket. Anything else shows as "not usable" on the page. See [Updates and the release check](Admin-updates#applying-an-update) |
| `QINQIN_UPDATE_URL` | The Portainer webhook URL, or Watchtower's address. **A secret** (a webhook URL holds its token): never shown, logged or stored. `https://`; `http://` only with `QINQIN_UPDATE_ALLOW_PRIVATE` and only to a private address. Or `QINQIN_UPDATE_URL_FILE`, the path of a file (a Docker secret) holding it |
| `QINQIN_UPDATE_PROVIDER_TOKEN` | Watchtower's API token (`--http-api-token`). A secret like the URL; or `QINQIN_UPDATE_PROVIDER_TOKEN_FILE` |
| `QINQIN_UPDATE_ALLOW_PRIVATE` | `1` or `true`: the update provider may be on loopback or a private network (a Watchtower sidecar, Portainer on the LAN). Off by default; cloud-metadata and link-local addresses are never allowed |
| `QINQIN_UPDATE_AGENT_DIR` | The host agent's shared directory (`agent` only), an absolute path inside the container. Default `/data/updates` |
| `QINQIN_TRUSTED_PROXIES` | Which peers may tell the server a client's address through `X-Forwarded-For` (sign-in limits are per client). `none`: ignore the header (the default of `docker-compose.yml`, right when nothing reverse-proxies to qinqin). `private`: the private networks (a proxy on a Docker or LAN network; **set it behind such a proxy**, with the port on loopback or unpublished). Or a comma list of CIDRs and addresses (one proxy, a CDN's ranges), which may include `private`. Empty without the compose file: the private networks. See [Reverse proxy, rate limiting and trusted proxies](Admin-proxy-and-rate-limiting) |
| `QINQIN_EXTENSION_ORIGINS` | Which browser add-on addresses get CORS answers on the routes that take an access token ([Browser add-on](Browser-Add-on#for-server-operators-allowing-the-add-on-cors)). Unset or blank: the qinqin add-on in Chromium browsers, `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg`. `none` (any case): no add-on. Or a comma list of exact addresses, `chrome-extension://` and 32 letters a–p or `moz-extension://` and a lower-case UUID (Firefox: each installation has its own; the add-on's options page shows it), replacing the default. Anything else stops the server at start |
| `QINQIN_SMTP_ALLOW_PRIVATE` | `1` or `true`: the mail server may be on loopback or a private network (a relay container, a LAN host). Off by default; cloud-metadata and link-local addresses are never allowed |
| `QINQIN_OIDC_ALLOW_PRIVATE` | `1` or `true`: sign-in services (OpenID Connect, #337) may be reached at loopback or private addresses (a Keycloak, Authentik or Authelia on your LAN). Off by default; cloud-metadata and link-local addresses are never allowed. See [Email, two-step sign-in and security](Admin-email-and-security#sign-in-services-openid-connect) |
| `QINQIN_IMPORT_ALLOW_PRIVATE` | `1` or `true`: the reader's text import may fetch web pages from loopback or a private network (an intranet wiki). Off by default; cloud-metadata and link-local addresses are never allowed |
| `QINQIN_BACKUP_LOCAL_DIR` | The directory the off-site backups' **local** target writes to (#233): an absolute path to an existing directory **outside** the data directory, typically a mounted NAS share or a second disk (`- /mnt/nas/qinqin:/backups` in compose and `QINQIN_BACKUP_LOCAL_DIR=/backups`). Unset: the local target is not offered. Only the operator sets it, never the web form ([Backup and recovery](Admin-backup-and-recovery#off-site-backups)) |
| `QINQIN_BACKUP_ALLOW_PRIVATE` | `1` or `true`: the off-site backup target (S3 endpoint, WebDAV folder) may be on loopback or a private network (a LAN MinIO or Nextcloud). Off by default; cloud-metadata and link-local addresses are never allowed. HTTPS is required either way |
| `QINQIN_AI_PROVIDERS` | Comma list of the AI providers users may choose: `anthropic`, `openai`, `gemini`, `deepseek`, `mistral`, `xai`, `groq`, `openrouter` and `custom` (admin-registered endpoints). Empty: all. An unknown id is ignored with a log line. A provider left out keeps its users' stored keys, shown "Turned off by the server" with only Remove, and a selection on it reads as unavailable |
| `QINQIN_AI_ALLOW_PRIVATE` | `1` or `true`: administrators may register custom AI endpoints on loopback and private addresses (Ollama on your LAN). Off by default; enable it only if you trust every administrator, since their endpoints can then reach your network |
| `QINQIN_AI_PROVIDER` | Legacy. Unset: real providers, all allowed (subject to `QINQIN_AI_PROVIDERS`). `anthropic` means `QINQIN_AI_PROVIDERS=anthropic` (a log line says so), so an upgrade never sends text to a provider you did not allow. `fake` is for testing only: a deterministic provider that replaces every adapter, never contacts an AI service, and shows "Test provider — no real AI" in the app. Anything else disables AI |
| `QINQIN_TESSERACT` | Path of the `tesseract` binary for offline photo reading. Empty: `tesseract` from `PATH` (the image has one). `TESSDATA_PREFIX` is passed through to it |
| `QINQIN_MAINTENANCE` | `on` starts the server in maintenance (read-only) whatever the database says; only removing it and restarting ends it. `off` or empty: the database's switch decides. Any other value stops the start. See [Maintenance mode](Admin-maintenance) |
| `QINQIN_MAINTENANCE_MESSAGE` | The message the banner shows while `QINQIN_MAINTENANCE` forces maintenance on (at most 500 characters) |
| `QINQIN_METRICS_ADDR` | `host:port` of a separate listener for Prometheus metrics, for example `127.0.0.1:9090`. Empty (the default): metrics are off. Never served on the app's port. An address other than loopback needs `QINQIN_METRICS_TOKEN` or `QINQIN_METRICS_TOKEN_FILE`, or the server does not start. See [Metrics](Admin-metrics) |
| `QINQIN_METRICS_TOKEN` | The bearer token a scrape must send, at least 32 printable characters (`head -c 32 /dev/urandom \| base64`). Optional on loopback, required on any other address ([Metrics](Admin-metrics)) |
| `QINQIN_METRICS_TOKEN_FILE` | The same token read from a file, such as a Docker secret; set this or `QINQIN_METRICS_TOKEN`, not both ([Metrics](Admin-metrics)) |
| `QINQIN_AUTO_SEED` | `0`, `false` or `off` (any case) stops the first start of a fresh instance from installing the bundled packs; the demo pack `es-demo` is never installed this way. Default on: it runs once, on a fresh instance with no pack installed. `qinqin seed` still works ([Deploying](Admin-deploying#the-auto-seed-on-the-first-start)) |

## Set by the image

You normally leave these alone.

| Variable | Meaning |
|---|---|
| `QINQIN_DATA` | The data directory: `/data` in the image and the compose file. It is also the default of every command's `--data`; without it the default is `./data` |
| `QINQIN_PACKS` | The pack roots `qinqin seed` reads, comma-separated. The image sets `/opt/qinqin/packs,/opt/qinqin/audio,/opt/qinqin/strokes`; the server also reads them at start (to install the stroke data when none is installed, and to compare stored pack terms with the manifests). Without it the default is `plugins/data` plus `plugins/data-audio`, `plugins/data-strokes` and `plugins/data-local`, each when it exists |

## Command-line only

| Variable | Meaning |
|---|---|
| `QINQIN_PASSWORD` | Read by `qinqin adduser` and `qinqin recover` as the password; when it is empty they read one line of standard input |
| `QINQIN_BACKUP_PASSPHRASE` | Read by `qinqin backup-decrypt` (never by the server): the backup passphrase, so a restore script need not type it; when it is empty it reads one line of standard input |

`qinqin serve` also takes `--addr` (listen address, default `:8080`) and `--data`. The commands are listed in [Backup, recovery and the command line](Admin-backup-and-recovery#the-command-line).

Variables only tests read exist in the code (`QINQIN_REAL_DATA_TESTS`, `QINQIN_REQUIRE_TESSERACT`, `QINQIN_BIG_TESTS`, `QINQIN_PERF_BUDGET_MS`, `UPDATE_ROUTES_FIXTURE`, `UPDATE_TOKEN_ROUTES_FIXTURE`; see [Development](Development)); do not set them in production.

## What happens when a value is wrong

- A malformed `QINQIN_TRUSTED_PROXIES` stops the server at startup, as does an invalid `QINQIN_BOOTSTRAP_ADMIN` or `QINQIN_BOOTSTRAP_PASSWORD` while no user exists; the log says why.
- A missing or invalid `QINQIN_SECRET` does not stop the server: AI shows as disabled with the reason (log `AI keys cannot be stored: QINQIN_SECRET is not set` or `AI disabled: QINQIN_SECRET is not 32 bytes of base64`), authenticator apps and stored mail passwords are unavailable (recovery codes still work), and everything else works. A good one logs `AI: QINQIN_SECRET ok`.

Instance settings such as the registration mode, the email policy, two-step sign-in enforcement and SMTP live in the app (Settings → Admin), not in environment variables ([Users, registration and invites](Admin-users-and-registration), [Email, two-step sign-in and security](Admin-email-and-security)).
