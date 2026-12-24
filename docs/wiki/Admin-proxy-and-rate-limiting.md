# Reverse proxy, rate limiting and trusted proxies

The app speaks plain HTTP on port 8080. Serve it over HTTPS through a reverse proxy: installing the app and studying offline need HTTPS (or `http://localhost`); over plain HTTP the site works as before, without a service worker ([Install as an app and study offline](Install-and-offline)), and browsers may withhold other secure-context features from other devices.

## What the proxy must do

- Pass the `Authorization` header.
- **Not cache** `/service-worker.js`, `/manifest.webmanifest` or anything under `/api/`. The server sets `Cache-Control` on the static files (`no-cache` for the worker and the manifest, `no-store` for `index.html`, a year for hashed assets), but most API responses carry none, so a proxy that applies a default cache to `/api/` would serve one user's data to another.
- Allow request bodies of at least **130 MB**: pack uploads and personal restores go up to 128 MiB.
- Allow a read timeout of at least **180 seconds**: an AI review can take up to 170 s.
- qinqin closes a connection that takes more than 10 s to send its request headers and a keep-alive connection idle for **125 seconds**. Keep the proxy's idle keep-alive towards qinqin shorter than that (Caddy's default is 2 minutes; nginx `keepalive_timeout` in an `upstream` block defaults to 60 s), so the proxy closes idle connections first.
- No WebSocket is used.

**Compression** needs no proxy setting. The server sends the web app's files (the pages, scripts, styles and service worker) brotli- or gzip-compressed itself, whichever the browser accepts, with `Vary: Accept-Encoding` and a strong `ETag` (a reload gets `304 Not Modified`). It compresses only the web app's files and the large character lists; other API answers are sent as is. A proxy that compresses on its own (Caddy's `encode`, nginx `gzip on`) passes an already compressed answer through unchanged; let it keep `ETag` and `Vary`. Browsers ask for brotli only over HTTPS, so on plain HTTP they get gzip.

**Caddy** (its defaults are fine: no body limit, no response timeout):

```
qinqin.example.com {
    reverse_proxy qinqin:8080
}
```

**Traefik** labels (the container on the proxy's network; Traefik has no default body limit):

```yaml
labels:
  - traefik.enable=true
  - traefik.http.routers.qinqin.rule=Host(`qinqin.example.com`)
  - traefik.http.routers.qinqin.entrypoints=websecure
  - traefik.http.routers.qinqin.tls.certresolver=letsencrypt
  - traefik.http.services.qinqin.loadbalancer.server.port=8080
```

Raise the entrypoint's `respondingTimeouts.readTimeout` and `writeTimeout` if you set them below 180 s. Add `networks:` to the stack to join the proxy's network; `docker-compose.yml` does not.

**nginx:**

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    client_max_body_size 130m;
    proxy_read_timeout 180s;
    proxy_send_timeout 180s;
    # Optional: stream uploads instead of buffering them to disk first.
    # proxy_request_buffering off;
}
```

## The Android app

[The Android app](Android) loads your server's web app in a WebView, so what works in a browser works there. In addition:

- **A certificate chain Android trusts** (a public CA such as Let's Encrypt). The app uses the phone's system trust store and the certificates installed on the phone; a private CA must be installed on the phone, and a self-signed certificate is refused with a "not trusted" message unless it is installed on the phone. Serve the full chain.
- **`GET /api/version` must stay reachable without a sign-in** and without a redirect to another host: the app checks an address with it. A redirect to another host (for example `www.`) is reported and the new address offered.
- **Do not add framing or content-security headers of your own.** qinqin sets its own `Content-Security-Policy` and
  browser headers ([Security headers](#security-headers)); the shell injects its bridge through the WebView, not
  through the page, so the policy does not stop it. A second policy from the proxy is enforced *as well* and can only
  block more.
- **Cookies and the `Authorization` header** pass as for a browser; the app keeps the WebView's cookies.
- **The service worker** is served from `/` with scope `/` and `Cache-Control: no-cache`; do not cache it. It needs https (or `localhost`).
- **Uploads** (backups, photos, packs) use the limits above; the WebView sends them like a browser.
- **No WebSocket** is used.
- **Plain http on a home network** works for the app (with a warning on its first screen). There the app runs the web app built into it, which keeps its files and the learner's cards offline, and calls your server's API from an address of its own under `http://*.localhost` with a session token instead of the cookie (#456). The server answers those calls with CORS as long as `QINQIN_APP_ORIGINS` allows them (the default does; `none` turns it off, and the app then falls back to the server's own web app, online only). See [Plain-http servers: the built-in web app](Android#plain-http-servers-the-built-in-web-app).

## Security headers

qinqin sets these itself on every response (#326; the exact values are in `docs/contracts/headers/policy.json`).
Let them pass unchanged and do not add a second copy of any of them:

- **`Content-Security-Policy`:** the web app runs only its own scripts and styles (SvelteKit's start-up script is
  allowed by its hash, computed by the server from its own build), loads pictures and audio only from itself and
  `blob:`, talks only to its own origin, may not be framed, and uses Trusted Types. API answers get a policy that
  allows nothing. Browsers report violations to `POST /api/csp-report`; they appear in the server log as
  `csp: <directive> refused <what> on /<page>` (at most 30 lines a minute). A line there after an upgrade or with a
  new browser is worth a bug report.
- `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`,
  `Cross-Origin-Opener-Policy: same-origin`, `Cross-Origin-Resource-Policy: same-origin` and a `Permissions-Policy`
  that allows only the camera, the microphone (speaking practice), keeping the screen awake, the clipboard, sharing, full screen and passkeys.
- **`Strict-Transport-Security: max-age=31536000`** when `QINQIN_PUBLIC_URL` is an `https://` address, whatever the
  proxy forwards (behind a TLS proxy qinqin itself sees plain HTTP). Without it, or with an `http://` address, no
  HSTS is sent, so a plain-HTTP home server keeps working. It covers this host only (no `includeSubDomains`); once a
  browser has seen it, that browser uses HTTPS for the host for a year.
- **CORS** stays closed except for the browser add-on's origins (`QINQIN_EXTENSION_ORIGINS`, [Browser add-on](Browser-Add-on)) and the Android app's built-in web app on plain-http servers (`QINQIN_APP_ORIGINS`, without credentials; [Environment variables](Admin-environment-variables)).

## Trusted proxies and client addresses

Sign-in and registration are limited per client address, so the server must see the real address. It believes `X-Forwarded-For` only when the TCP peer is a trusted proxy, named by `QINQIN_TRUSTED_PROXIES`:

- **The image and `docker-compose.yml` set `none` unless you set the variable**: the header is ignored. Right for an install with no reverse proxy.
- **`private`**: the private networks a Docker or LAN proxy connects from (127.0.0.0/8, ::1, 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 100.64.0.0/10, 169.254.0.0/16, fc00::/7 and fe80::/10). This is also what the server trusts when it runs outside the image (the binary on its own) and the variable is empty.
- **A comma list** of CIDRs or addresses (your proxy's address, a CDN's ranges in front of it), which may include `private`. A bad value stops the server at startup.

**Behind a reverse proxy, set it**, or every person counts as the proxy's one address and shares one sign-in limit:

| Your proxy | Set |
|---|---|
| Caddy or Traefik in a container on qinqin's Docker network | `QINQIN_TRUSTED_PROXIES=private`, and remove the `ports:` entry (the proxy reaches `qinqin:8080` over the network) or publish on loopback |
| nginx or another proxy on the host, to `127.0.0.1:8080` | `QINQIN_TRUSTED_PROXIES=private` and `QINQIN_PORT=127.0.0.1:8080` (the port on loopback only) |
| A proxy on another machine of your LAN | its address, for example `QINQIN_TRUSTED_PROXIES=192.168.1.10` |

> **Why not trust private peers by default?** The compose file publishes the port on every interface. Docker passes outside IPv4 clients through with their own address, but its userland proxy (IPv6 clients of an IPv4-only container network, connections to the host's loopback, rootless Docker or Podman, Docker Desktop) and router port forwarding that masquerades connections make every client arrive from a private address, usually the bridge gateway. Trusting private peers there would let any client forge `X-Forwarded-For` and get a fresh per-client limit for every request. With `private` set, keep the port off the public interfaces (loopback or not published) so only your proxy arrives from a private address. The per-username limit and the hash gate hold either way.

The first time a forwarded header is honoured the server logs one line, `auth: honouring X-Forwarded-For from a trusted proxy; set QINQIN_TRUSTED_PROXIES=none if you have no reverse proxy`, so you can tell. With nothing trusted, the first forwarded header that arrives from a private-network peer logs `auth: ignoring X-Forwarded-For from a private-network peer; …`: if that peer is your proxy, set the variable as above. Addresses are used only as in-memory limiter keys (hashed with a per-process secret): never stored, never logged.

## Sign-in throttling

`POST /api/auth/login` and `/register` hash passwords with argon2id (64 MiB each), so they are limited. The limits live in memory; a restart clears them.

| Layer | Key | Rule |
|---|---|---|
| Client | address (IPv6 per /64) | burst 10, one more every 6 s; every attempt costs one |
| Pair | client and username | 5 failures free, then a lock of 60 s doubling to 15 min; a success clears it and marks the pair known-good for 30 days |
| Username | username, any client | burst 20 failures, one more per minute; a known-good pair is exempt |
| Hash gate | the server | at most min(4, CPUs) hashes at once, 3 s wait, then 503 |
| Sign-ups (`signup`, `signup-all`, #321) | address; the server | in the approval mode only, counted for sign-ups that would wait: 3 an hour per address, 30 an hour in all; at most 200 waiting (`503 queue_full`) |

Each table holds at most 65,536 keys, and the known-good marks live in their own table, so a flood of new failing keys cannot erase them. A locked key is refused (429 with `Retry-After`) before the password is checked, unknown usernames behave exactly like known ones, and an administrator creating users is not throttled. A distributed attack can keep an account refused for new devices and networks while it lasts; the owner's usual device keeps signing in. Errors of both routes are JSON `{"error", "message"}`: `rate_limited`, `busy`, `bad_credentials`, `registration_closed`, `username_taken`, `bad_request`, `too_large`. Client contract: `docs/contracts/auth/throttling.md`.

## Other limits

All in memory unless noted, per user unless noted.

| What | Limit |
|---|---|
| Wrong passwords where the app re-asks for one (change password, email, two-step changes, delete) | 5 per 15 minutes; a right password gives its attempt back |
| Wrong one-time codes (second step, sign-in by code, setup) | 10 per 15 minutes and 30 a day; an administrator's re-authentication codes have their own budget of the same size |
| Reset-link checks and uses | 10 per client, then one every 30 s |
| Reset requests and sign-in code requests | 5 an hour per identifier, 10 an hour per client |
| Code mails (verification, sign-in, second step) | 5 an hour; reset mails 3 an hour; beyond that silently not sent |
| Mail for the whole server | 200 an hour; test mails 10 an hour |
| Personal export (Download my data) | 6 an hour |
| Restore uploads | 5 an hour |
| Server backup | 1 a minute, one at a time |
| Personal access tokens | 120 requests at once, then one every half second, shared by all of a user's tokens; creating tokens 10, then one every 6 minutes |
| AI provider calls | 30 per rolling hour across all providers, one in flight (stored in the database); AI voice clips 200 an hour and transcriptions (**Check if it was understood**, #430) 120 an hour, each its own count; calls with the server's AI key also count against its monthly budgets ([AI provided by the server](Admin-AI-and-OCR#ai-provided-by-the-server)) |
| Natural voice | 120 new clips and 1,200 requests an hour, one request in flight, at most 16 waiting for 15 s each ([the natural voice](Admin-data-packs#server-admin--natural-voice)) |
| Journal photos | 30 uploads an hour, 10 pending; offline reads 60 an hour |
| Client error reports (`POST /api/client-errors`, #490) | 20 an hour per account (429 `rate_limited` with `Retry-After`); the app sends at most 5 a page load |
| Problem reports (`POST /api/problem-reports`) | 5 an hour per account (429 `rate_limited` with `Retry-After`); 20 waiting as new per person. Wrong reader keys spend the sign-in budget of the client address |
| Data package downloads | 2 at a time (429 `download_busy`, `Retry-After: 5`) |
| Staged pack uploads (admin) | 3 at a time for the server |
| Dictionary lookups and tap segmentation (`GET /api/lookup`, `GET /api/segment/at`, per address even when signed in) | 300 at once per client address, then 20 a second (429 `rate_limited` with `Retry-After`); a one-word search (`GET /api/search`) in a language with a lemma table or form index spends one too, unless it is in Chinese or Japanese, a character search, narrowed to a level list, or its hits written as typed already fill its limit, and with none left lists its plain hits instead of a 429 |
| Text segmentation (`POST /api/segment`) | 6 at a time per user (429 `rate_limited`, `Retry-After: 1`); each request also has a fixed work budget, after which the rest of the text is matched without deinflection |

Request body limits per route are on [API reference](API-Reference#request-body-limits).
