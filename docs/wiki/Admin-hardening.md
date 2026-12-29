# Hardening a server

A checklist for running qinqin on the internet, with the reason for each step. The defaults of `docker-compose.yml`
are already the safe ones where qinqin can choose; the rest depends on your proxy, host and habits. What qinqin
protects and against whom: the [threat model](https://github.com/Elaktrato/qinqin/blob/develop/docs/security/threat-model.md);
reporting a vulnerability: [SECURITY.md](https://github.com/Elaktrato/qinqin/blob/develop/SECURITY.md).

## HTTPS and `QINQIN_PUBLIC_URL`

- **Serve qinqin over HTTPS only.** The app speaks plain HTTP on port 8080 and expects a reverse proxy to end TLS
  ([Reverse proxy, rate limiting and trusted proxies](Admin-proxy-and-rate-limiting)). The sign-in token travels with
  every request (the web app's session cookie, an app's or script's `Authorization` header); over plain HTTP anyone on
  the path can read it.
- **The session cookie** of the web app is `HttpOnly` and `SameSite=Strict`, so no script in the page can read it. It
  holds only half of the session; the page keeps the other half, so another service on the same host (cookies are
  shared across ports) cannot use what it sees. It is also `Secure` (named `__Host-qinqin_session`) when the
  request reached the site over https: TLS, a trusted proxy's `X-Forwarded-Proto: https`, the browser's `https://`
  origin, or the host of an `https://` `QINQIN_PUBLIC_URL`. On a plain-HTTP home server the cookie has no `Secure`
  (browsers would not keep it there), which is as exposed as the HTTP connection itself; on https, keep
  `QINQIN_PUBLIC_URL` set so browsers get `Strict-Transport-Security` and never fall back to HTTP.
- **Set `QINQIN_PUBLIC_URL`** to the address people type, for example `https://qinqin.example.org`. With an `https://`
  address the server sends `Strict-Transport-Security` (one year, this host only), so browsers stop trying HTTP.
  Passkeys and sign-in services (OpenID Connect) need it too, and Server admin → Health check warns when the address a
  request arrived at differs from it ([Health checks](Admin-health)).
- **Redirect HTTP to HTTPS at the proxy** and use a certificate chain phones trust (the [Android app](Android) uses the
  system trust store and certificates the person installed on the phone).

## The reverse proxy

- **Do not add security headers of your own.** qinqin sets its own `Content-Security-Policy`, `X-Frame-Options`,
  `Referrer-Policy`, `X-Content-Type-Options`, COOP, CORP, `Permissions-Policy` and HSTS
  ([Security headers](Admin-proxy-and-rate-limiting#security-headers)). A second CSP from the proxy is enforced as
  well and can only break the app; remove any `Content-Security-Policy` a proxy template adds for this host.
- **Do not cache `/api/`**, `/service-worker.js` or `/manifest.webmanifest`. Most API answers carry no
  `Cache-Control`, so a proxy cache could hand one person's data to another.
- **Forwarded headers.** Send `X-Forwarded-For` (nginx: `$proxy_add_x_forwarded_for`), plus `X-Forwarded-Proto` and
  `Host` or `X-Forwarded-Host`. The sign-in limits count per client address and believe `X-Forwarded-For` only from a
  trusted proxy; the Health page uses the other two to compare the address with `QINQIN_PUBLIC_URL`.
- **Trusted proxies.** The compose file trusts no forwarded header (`none`). Behind a proxy set
  `QINQIN_TRUSTED_PROXIES` to its address, or `private` for a proxy on the Docker network or the host, and then keep
  port 8080 off the public interfaces
  ([Trusted proxies and client addresses](Admin-proxy-and-rate-limiting#trusted-proxies-and-client-addresses)).
  Docker's userland proxy can make any outside client arrive from a private address, so with `private` and the port
  published on every interface a client could forge the header and get a fresh limit per request.
- **Rate limiting.** qinqin throttles sign-in, registration, codes, resets, mail, uploads, AI calls, lookups and
  segmentation itself, in memory ([Sign-in throttling](Admin-proxy-and-rate-limiting#sign-in-throttling),
  [Other limits](Admin-proxy-and-rate-limiting#other-limits)); a restart clears those counters. A proxy limit on
  `/api/auth/` is a useful second layer that survives restarts. Keep any limit on the rest of `/api/` generous:
  dictionary look-ups allow bursts of 300 per client and sync sends many requests after a device was offline.
- **Body size and timeouts**: at least 130 MB and 180 s, as on the proxy page; nothing tighter is needed for safety,
  since uploads have their own caps and deadlines ([Upload limits](Admin-upload-limits)).

## Post-quantum key exchange at the proxy

Everything between a browser or the Android app and qinqin is encrypted by your proxy's TLS, not by qinqin. Traffic
recorded today could be decrypted by a future quantum computer unless the key exchange is post-quantum; current Chrome,
Edge and Firefox already offer the hybrid **X25519MLKEM768** exchange, so a proxy that offers it too closes that gap.
The rest of qinqin's cryptography, and what is not quantum-safe yet: [Cryptography](Cryptography).

- **Caddy 2.10 or newer** offers X25519MLKEM768 by default. Leave `curves` out of your `tls` options, or list
  `x25519mlkem768` in it.
- **nginx or HAProxy** need **OpenSSL 3.5 or newer**, which offers X25519MLKEM768 by default. See what yours runs with
  `nginx -V 2>&1 | grep -i openssl` or `haproxy -vv | grep -i openssl` (distribution packages often use an older
  OpenSSL; the official images of newer releases bundle a newer one). If your configuration names curves, put the
  hybrid one first: nginx `ssl_ecdh_curve X25519MLKEM768:X25519:prime256v1;`, HAProxy (in `global`)
  `ssl-default-bind-curves X25519MLKEM768:X25519:P-256`.
- **Keep TLS 1.3 on.** The hybrid exchange exists only in TLS 1.3; a proxy limited to TLS 1.2 is classical only.
- **Check it** from a machine with OpenSSL 3.5 or newer:

  ```sh
  openssl s_client -connect qinqin.example.org:443 -groups X25519MLKEM768 </dev/null 2>&1 | grep -i 'negotiated'
  ```

  It prints `Negotiated TLS1.3 group: X25519MLKEM768` when the proxy offers it; a handshake failure means it does not.
  In Chrome or Edge, DevTools → Privacy and security (Security in older versions) shows the connection's key exchange
  for the page; `X25519MLKEM768` is the hybrid one.

Settings → Server admin → Health check and `qinqin doctor` check it for you (#449): the server makes a TLS handshake
with its public https address (`QINQIN_PUBLIC_URL`, else the public URL of the email settings), offering what a current
browser offers, and reports the key exchange the proxy chose: OK for TLS 1.3 with X25519MLKEM768 (or another ML-KEM
hybrid), a warning for a classical exchange or TLS 1.2, "not checked" without an https address or when the address
is on loopback or a private network (the server never connects there), and a warning with the reason when the server
cannot reach its own address (common where the server cannot resolve or route to its public name from inside; the
`openssl` check above still works from outside). See [Health checks](Admin-health).

## Accounts

- **The first administrator**: use the generated password from the log or `QINQIN_BOOTSTRAP_PASSWORD`, and **remove
  `QINQIN_BOOTSTRAP_PASSWORD` from the stack** after the first sign-in ([the bootstrap administrator](Admin-deploying#the-bootstrap-administrator)).
- **Give every administrator a second step**: an authenticator app or a passkey (Settings → Profile and sign-in). Admin changes
  that lower protection, the server backup and updates then ask for it. With email set up you can require two-step
  sign-in for everyone ([Email, two-step sign-in and security](Admin-email-and-security#two-step-sign-in)).
- **Registration** is closed by default; open it only as far as you need, or use invites or the approval mode
  ([Accounts and registration](Admin-users-and-registration)).

## `QINQIN_SECRET`

- **Set it** (`head -c 32 /dev/urandom | base64`): it seals AI keys, the server's own AI key, the SMTP password,
  authenticator secrets, the push key, sign-in service secrets and the off-site credential. Without it those features stay off.
- **Keep it out of the data volume and out of backups**: in a password manager or your deployment's secret store.
  Someone with a server backup *and* the secret has everything.
- **Check and rotate**: `qinqin secret status` counts the sealed values per secret; `qinqin secret rotate` re-seals
  them under a new one in one transaction (the secrets come from the environment, never arguments). Rotate when an
  administrator who knew it leaves or when it may have leaked
  ([Checking and rotating `QINQIN_SECRET`](Admin-secrets#checking-and-rotating-qinqin_secret)).
- Prefer the `_FILE` forms with Docker or Portainer secrets where they exist: `QINQIN_UPDATE_URL_FILE`,
  `QINQIN_UPDATE_PROVIDER_TOKEN_FILE`, `QINQIN_METRICS_TOKEN_FILE`.

## Backups

- **Off-site, encrypted.** Server admin → Backups → Off-site backups sends the whole server, encrypted with a key
  only your **backup passphrase** opens, to S3-compatible storage, WebDAV or a mounted directory on a schedule
  ([Off-site backups](Admin-backup-and-recovery#off-site-backups)). Neither the database nor `QINQIN_SECRET` can
  decrypt them. Keep the passphrase apart from the server.
- **Store backups off the host.** A backup on the same disk dies with it. `qinqin backup` from cron writes an
  unencrypted archive (readable by its owner only): move it off the host and store it like the secret, or encrypt it
  yourself.
- **Test the restore.** Use **Restore test** after setting up and now and then
  ([Restore test](Admin-backup-and-recovery#restore-test)); once in a while restore an archive onto a spare instance
  ([Restoring a server backup](Admin-backup-and-recovery#restoring-a-server-backup-offline)).
- **After restoring**, sign everyone out: a backup brings back sessions and tokens revoked after it was taken.

## Updates

- **Pin a release tag** in `QINQIN_IMAGE` (`ghcr.io/elaktrato/qinqin:v<version>`) and read the release notes before
  each upgrade ([Upgrading](Admin-upgrading)). Security fixes go into the newest release only.
- **The release check is off by default.** Tick Server admin → Updates → **Check for new releases** to be told about
  new versions; it sends only your server's address and a fixed user agent to `api.github.com`, when an administrator
  opens that page ([Updates and the release check](Admin-updates)). Or watch the repository's releases on GitHub.
- **Never give qinqin the Docker socket.** To apply updates from the app use a provider outside the container: a
  Portainer webhook, a Watchtower sidecar or the host agent ([Applying an update](Admin-updates#applying-an-update)).
  A Portainer webhook URL and a Watchtower token are secrets: pass them as files. Watchtower: use a maintained fork,
  give only it the socket, and run it with `--label-enable` so it updates only labelled containers. Leave
  `QINQIN_UPDATE_ALLOW_PRIVATE` off unless the provider is on your network.
- **Maintenance mode** before an update or a restore keeps writes out while you work
  ([Maintenance mode](Admin-maintenance)): `qinqin maintenance on --message "…"`, or `QINQIN_MAINTENANCE=on` for a
  restore by hand.
- **Verify the image** before you deploy it ([Verifying the image](#verifying-the-image)).

### Verifying the image

From v0.11.0 the release workflow signs every image it publishes with [Sigstore cosign](https://docs.sigstore.dev),
keyless (#450): there is no qinqin key to keep or leak. The signature's short-lived certificate names the workflow
that built the image (`build.yml` in `Elaktrato/qinqin`, at the release tag) and GitHub's sign-in service, and the
signature is recorded in Sigstore's public log (Rekor). It is made on the image's digest, never on a tag. Images
published before v0.11.0 are not signed.

Find the digest of the release (the registry page of the tag, or `docker buildx imagetools inspect
ghcr.io/elaktrato/qinqin:v<version>`, the `Digest:` line), then check it with a current cosign (version 3 or newer):

```sh
cosign verify ghcr.io/elaktrato/qinqin@sha256:<digest> \
  --certificate-identity-regexp '^https://github\.com/Elaktrato/qinqin/\.github/workflows/build\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

It prints the verified signature and exits with 0; anything else means the image was not built by qinqin's release
workflow from a release tag, so do not deploy it. To pin one release, name its tag exactly:
`--certificate-identity https://github.com/Elaktrato/qinqin/.github/workflows/build.yml@refs/tags/v<version>`.
Images built from `main` (`latest`) are signed too, with `@refs/heads/main` in place of the tag. Then deploy that
digest (`QINQIN_IMAGE=ghcr.io/elaktrato/qinqin@sha256:<digest>`), so what runs is what you checked; Server admin →
Updates treats a digest as a fixed pin, so you update by hand ([Updates and the release check](Admin-updates)). The
host update agent makes this check itself when cosign is installed on the host ([The host agent](Admin-updates#the-host-agent)).

The image's SPDX and CycloneDX SBOMs (also attached to the GitHub release) are attached to the same digest as signed
attestations: `cosign verify-attestation --type spdxjson` (or `--type cyclonedx`) with the same two certificate
options shows them.

## Metrics

Metrics are off unless `QINQIN_METRICS_ADDR` is set, and never served on the app's port. **Never publish the metrics
port** or route it through the public proxy: keep it on loopback, or on an internal Docker network shared only with
Prometheus, and set `QINQIN_METRICS_TOKEN_FILE` (the server refuses a non-loopback address without a token)
([Metrics](Admin-metrics)).

## Outbound requests

The server contacts other hosts only for features you use (AI, push, mail, sign-in services, off-site backups, the
reader's imports, the update provider and release check), and never reaches link-local or cloud-metadata addresses.
Each feature refuses loopback and private addresses unless its switch is on:

| Switch | Turn it on only when |
|---|---|
| `QINQIN_OIDC_ALLOW_PRIVATE` | your identity provider is on your LAN |
| `QINQIN_IMPORT_ALLOW_PRIVATE` | learners must import pages or read news feeds from an intranet. **Leave it off otherwise**: any signed-in user can ask the server to fetch a URL, and this lets them reach your network |
| `QINQIN_AI_ALLOW_PRIVATE` | an AI endpoint (Ollama) runs on your LAN, and you trust every administrator |
| `QINQIN_SMTP_ALLOW_PRIVATE` | the mail relay is in your LAN or stack |
| `QINQIN_BACKUP_ALLOW_PRIVATE` | the off-site target (MinIO, Nextcloud) is in your LAN |
| `QINQIN_UPDATE_ALLOW_PRIVATE` | the update provider (Watchtower, Portainer) is in your LAN or stack |

If the host can reach sensitive internal services, an egress firewall for the container adds a second layer.

**Speech packs** (the natural voice) are fetched only when an administrator presses Install in Server admin → Packs →
Available to install: never at start, never on a schedule, never because a learner asked for a clip. The download
goes to the pinned HTTPS addresses built into the server (Hugging Face and the jpreprocess release on GitHub), always
through the network guard (public addresses only, no switch to allow private ones, no proxy, at most 5 redirects),
stops at each file's pinned size and is refused on any checksum mismatch. `QINQIN_PACK_FETCH=off` removes even that;
`qinqin packs fetch` on another machine and `qinqin seed --packs` then install the packs
([the natural voice](Admin-data-packs#the-natural-voice-speech-packs)).

## The container and the host

- **The server's user.** The server runs as the unprivileged user `qinqin` (uid and gid 10001) inside the container
  (#574). The container starts as root only so that the binary can give root's files in the data directory to that
  user (an install from before the move to uid 10001, #574; no link is followed, no mount point below it changed or entered, no file with a
  hard link outside it changed), and of
  `QINQIN_BACKUP_LOCAL_DIR` and the host agent's shared directory only the directory itself and the `qinqin-backup-*`
  archives in the first, then it drops to that user for good before anything else; `docker compose exec qinqin qinqin
  <command>` drops too. Files you mount for the server (`QINQIN_*_FILE` secrets, a common-passwords list) must be
  readable by uid 10001; the log names one that is not. Make secrets readable by that user only (owner 10001, mode
  0400), not by everyone: text recognition and the speech engine run as another user (below), which can read what everyone can. A mount point below
  `/data` is not changed; the log names each one root owns. `QINQIN_RUN_AS` (`10001:10001` in the image) names the user;
  empty keeps root. A `cap_drop` must keep `CHOWN`, `SETUID` and `SETGID` (without them a first start stays on uid 0
  and says so, and a start after the hand-over refuses to run). The data directory must have only root's directories
  above it (`/data` in the image), and a backup or agent directory must not hold it. A `user:` override works if the data volume belongs to that user. A data directory that another
  non-root user owns (a bind mount owned by your own account, or one handed to an earlier `QINQIN_RUN_AS`) is not
  taken over: the server runs as that user (and its group) instead, and the log says so; it refuses to start, naming
  the file, while its database (written by root by an older image) belongs to another user, until you `chown -R` the
  directory on the host; other entries another user owns in it (a mount such as `backups/`) are only logged. A backup or agent directory
  that another non-root user owns is not taken over either, and neither is a directory named
  through a link or below a directory root does not own; the log says which `chown` moves it. The hand-over
  runs only while root owns the data directory (the first start): such a case, an unreadable secret or a hand-over
  that failed halfway keeps the server on uid 0 so that the install keeps working, and the next start tries again
  (a `docker compose exec` beside a server still on uid 0 stays on uid 0 too: restart the container to hand over).
  Once uid 10001 owns the data directory (a fresh volume starts that way), no root start walks it again (a file
  created as root later, by a backup restored as root or an older image run on the data, needs a `chown -R` by hand;
  while the database is one, the server refuses to start and names the `chown`); a root-owned backup or agent
  directory outside `/data` that you add later is still given to that user, the directory itself (old `qinqin-backup-*` archives in it stay root's; the log
  counts them and names the `chown` that makes them readable for a restore). Mount the host agent's share outside `/data`, as its
  README does. Every start then drops to that user, because root working in a directory that user controls could be
  steered by it. On the host, a bind-mounted data
  directory now belongs to uid 10001: keep no host account on that uid, or pick a free one with `QINQIN_RUN_AS` before the first start (changing it later
  needs a `chown -R` of the data directory on the host; until then the server runs as the directory's owner).
  Under rootless Docker or Podman the container's root is your own user, so the hand-over gives bind-mounted
  directories to one of your subordinate uids; set `QINQIN_RUN_AS=` there to keep them yours. The compose file sets `no-new-privileges` (dropping a user needs no
  new privilege) and mounts no Docker socket. For an unprivileged process on the host, run the container under
  Docker's user-namespace remapping or rootless Docker or Podman; with rootless networking keep `QINQIN_TRUSTED_PROXIES` at `none` or your proxy's exact address,
  since client addresses can then look private.
- **Files.** The server creates its files for its own user only and removes group and other access from the data
  directory, the database and `backups/` at start ([Files on disk](Admin-secrets#files-on-disk)). Keep the data volume
  and any bind-mounted backup directory unreadable to other host users.
- **The speech engine** (the natural voice, [record 0012](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0012-server-speech-engine.md))
  runs its native code (ONNX Runtime, the model parser) as a separate process, never inside the server. Like text
  recognition below it runs as the helpers' user, `qinqin-helper` (uid 10002, `QINQIN_HELPER_AS`, #622), through the
  same launcher, so an exploit in it cannot reach the data directory, the server's process or `QINQIN_SECRET`. The
  server starts it only when a learner asks for a clip, with an empty environment (only the ONNX Runtime library path),
  in `/`, and opens the installed pack's files for it: the engine gets them as open descriptors, never a path into the
  data directory. For that the server gives others read access to those files (and search access to the dictionary's
  folder) while the pack's own folder stays its alone, so no one reaches them by path. The binary is unreadable to that
  user (mode 0711), as Tesseract's is. A `QINQIN_SPEECH_ENGINE` or `ORT_DYLIB_PATH` you set must be usable by uid 10002
  (the image's own are); otherwise the log says so and the engine runs as the server's user. Give a binary of your own
  (engine or Tesseract) mode 0711, as the image does: the log warns about one that user can read, since the other
  helper could then attach to it. It opens no socket and listens on no port: standard input and output are its only channel, with every frame
  size-capped. A request is killed after 30 seconds, an idle language exits after `QINQIN_SPEECH_IDLE`, and the server
  kills every engine process when it stops. The text to speak never appears in a log, URL or error, and the clip cache
  holds no text and no account. Build with `--build-arg WITH_SPEECH=0` to leave the engine and its libraries out.
- **Text recognition** (Tesseract) is the other native helper. It runs as its own user, `qinqin-helper` (uid 10002,
  `QINQIN_HELPER_AS`): before the server drops to its user, a launcher starts as that user and runs Tesseract (and the
  speech engine) for it,
  so a photo that exploits Tesseract cannot reach the data directory, the server's process or its environment. The
  photo goes in on standard input (no temporary file) and the text comes back on standard output; the launcher runs
  only those binaries, with an empty environment but for `OMP_THREAD_LIMIT`, `TESSDATA_PREFIX` and `ORT_DYLIB_PATH` (the last fixed when
  the launcher starts, so the server cannot pick another library for the engine), each run in a session of its own, and no
  descriptor but its standard input and output (and, for the speech engine, the pack's files). The binary is unreadable to that user (mode 0711), so
  one run cannot attach to another, and when a run ends the launcher kills every other process of its user (outside
  the process groups of runs still active, such as a speech engine between clips, which it stops meanwhile; a sweep that
  does not settle ends those runs too), so nothing an exploited run left behind outlives it. If the launcher itself ends (something of its user killed it) or
  stops answering (stopped by a signal: 30 seconds after a cancelled read, or 5 seconds for a request it does not
  take), the server stops, so that the restart clears that user's processes. The helpers' uid must belong to nothing else:
  the launcher does not start while any process runs as that uid (the log says so). A `QINQIN_TESSERACT` or `TESSDATA_PREFIX` you set must be
  usable by uid 10002 (the image's own are); otherwise the log says so and Tesseract runs as the server's user. A
  launcher that fails to start is not used either. Without a root start, or with `QINQIN_HELPER_AS=` empty, Tesseract runs as
  the server's user. It reads only a JPEG the server has decoded and encoded again itself.
- **Resource caps** (`mem_limit`, `cpus` in the compose file) are commented out on purpose; set them once you know
  your instance's needs, after the first seed. The natural voice needs about 400 MB per loaded language
  ([Deploying](Admin-deploying#the-natural-voice)).
- Keep the host, Docker and the proxy updated; qinqin's image already takes the Alpine security fixes at build time.

## Never expose publicly

- **Port 8080 next to the proxy.** Publish it on loopback (`127.0.0.1:8080:8080`) or keep it on the proxy's network;
  a direct path skips HTTPS and, with `QINQIN_TRUSTED_PROXIES=private`, lets clients forge their address.
- **The metrics port** (`QINQIN_METRICS_ADDR`) and Prometheus.
- **The Docker socket**, Portainer's and Watchtower's APIs, and the host agent's shared directory
  (`QINQIN_UPDATE_AGENT_DIR`).
- **The data volume and backups**: `/data`, `/data/backups`, `QINQIN_BACKUP_LOCAL_DIR`, never served by a web server
  or shared readable.
- **The environment**: a `.env` file or stack variables holding `QINQIN_SECRET`, tokens or webhook URLs, never in a
  repository or a screenshot.
- **Your mail relay**: a relay that accepts mail from the qinqin container without a password must not accept it from
  the internet.
