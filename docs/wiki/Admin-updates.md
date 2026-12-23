# Updates and the release check

Server admin → **Updates** shows which qinqin you run and whether a newer release exists, and can apply it through a deployment provider you set up ([Applying an update](#applying-an-update)). Without one you update the container yourself ([Upgrading](Admin-upgrading)); the page shows the exact steps.

## What the page shows

- **Installed**: the version, and for a release image the commit and the build date. The build date is the date of the commit, so every rebuild of one commit shows the same day. A build that is not a release (a `develop` image, `go run`) reports `dev`; it cannot be compared and the page says so.
- **Latest release**: the newest release on the project's GitHub Releases page, with its notes (plain text) and a link. Pre-releases (`0.7.0-rc1`) count only when you switch **Include pre-releases** on.
- **State**: *Version X is available*, *You are up to date*, *newer than the latest release* (a build from after the last release), or the reason the check has no answer.
- **Offline**: when the server cannot reach GitHub, the page says so and keeps showing the last release it knew (*Showing the last known release*). A rate limit from GitHub (60 requests an hour per address for anonymous callers) is named too.

## When the server contacts GitHub

Only while the check is on (it is **off** until an administrator ticks **Check for new releases**; the upgrade to v0.10.0 switched it off unless an administrator had switched it on themselves), and only when an administrator opens the Updates section or presses **Check now**, and only when the last answer is older than 6 hours (15 minutes after a failure). Never in the background: an instance nobody looks at never calls out. Check now skips the 6 hours but not a 30 second pause between requests. The answer is kept in memory; a restart forgets it.

The request is one HTTPS `GET https://api.github.com/repos/Elaktrato/qinqin/releases`. GitHub sees your server's IP address and the fixed user agent `qinqin-update-check`. Not sent: the version, the instance's name or address, an id, any user data or cookie. There is no telemetry and nothing else leaves the server.

## Switching it off

Untick **Check for new releases**: the server then never contacts GitHub for this, and the page says the check is off. The change is in the audit log. The setting is stored in the database (a restore brings it back).

## A token for a shared address

If many servers share one outgoing address and GitHub's limit bites, set `QINQIN_UPDATE_TOKEN` to a GitHub token without any scope (a fine-grained token for public repositories needs no permission). It is sent only to `api.github.com`, never stored in the database and never shown.

## Applying an update

Applying an update switches [maintenance mode](Admin-maintenance) on by itself (see below), so learners do not write during the restart. You can still switch it on earlier, for example with your own message: an update keeps working during maintenance and leaves maintenance you switched on alone.

A running container cannot replace its own image: something outside it pulls the new image and recreates the container. qinqin never gets the Docker socket (that would give it root on the host). You choose a **provider** in the server's environment; the app only shows its kind and whether it can be used, never its address or token.

| `QINQIN_UPDATE_PROVIDER` | What happens on Update | You set |
|---|---|---|
| empty or `manual` (default) | nothing: the page shows the steps (backup, release notes, the new `QINQIN_IMAGE`, redeploy) | — |
| `portainer` | qinqin calls the stack's webhook; Portainer pulls and redeploys | `QINQIN_UPDATE_URL` (or `QINQIN_UPDATE_URL_FILE`) |
| `watchtower` | qinqin asks a Watchtower sidecar to update the qinqin image | `QINQIN_UPDATE_URL`, `QINQIN_UPDATE_PROVIDER_TOKEN` (or their `_FILE` forms) |
| `agent` | qinqin writes a request file; a systemd unit on the host checks the image's signature (with cosign installed), pulls it and runs `docker compose up -d` | `QINQIN_UPDATE_AGENT_DIR` and the unit files |

**Secrets.** A Portainer webhook URL contains its token, and the Watchtower token opens its API: treat both like passwords. They are never shown in the app, written to the log, the audit log or the database, or sent anywhere but the provider. Prefer the `_FILE` forms with a Docker or Portainer secret. To change them, change the environment and redeploy; nothing in the app can.

**Network rules.** `https://` always works. A provider on your own network (a Watchtower sidecar on the compose network, Portainer on the LAN) needs `QINQIN_UPDATE_ALLOW_PRIVATE=1`; then `http://` is allowed too, but only to private addresses. Cloud-metadata and link-local addresses are never reachable, redirects are not followed, and nothing goes through an HTTP proxy.

**The image tag.** The compose file passes `QINQIN_IMAGE` into the container, so the page knows the tag. Portainer and Watchtower redeploy the tag the stack names: they work with a moving tag (`latest`), and refuse to run with a pinned one (`v0.9.0`), because the restart would bring back the same version. The host agent sets the new release tag itself. With a pinned tag and Portainer, update by hand (the page shows the new tag).

### What happens when you press Update

1. The release check must be on and know a newer release; you confirm that you read the release notes and that the server restarts. **If the notes ask for new environment variables or volumes, change the stack first**: the button only replaces the image.
2. A **server backup from the last hour** (Server admin → Backups) is required, or you tick **Update without a recent backup** (recorded). Database migrations are one-way: that backup and the previous image are the only way back. Backups made with `qinqin backup` on the command line are not seen by this check.
3. Your password, and a code if you use an authenticator.
4. The attempt is logged and **maintenance mode goes on** with the message "Updating to version … Changes are paused for a few minutes." and an expected end 10 minutes ahead (recorded as `maintenance_started` by you). qinqin waits up to 15 seconds for writes already under way to finish, then calls the provider. One update at a time; at most three requests an hour.
5. The page waits up to 10 minutes (a first start can seed packs) and reloads when the new version answers. **The new version ends the maintenance** as it starts (`maintenance_ended` by `update`). Sessions survive the restart; reviews made meanwhile wait on the device and are sent afterwards.

If the provider refuses the request, nothing was updated and maintenance ends at once. A provider that does not answer within its 10 minutes (a slow image pull) has not refused: the update is waited for as any other. If the update fails (no new version within 10 minutes, or an older version came up), **maintenance stays on** with the message "An update did not finish …" and no expected end, so nobody writes to a half-updated server; the update log says "maintenance left on" and the page shows the way back. End maintenance under [Maintenance](Admin-maintenance) once the server runs as it should. Updating again after a failure takes that maintenance over, so it ends once the retry works; a retry the provider refuses leaves it on as it was. If the new version only comes up later (a slow provider), it ends that maintenance itself as it starts and the log says the update completed. Maintenance that was already on before the update (yours, or `QINQIN_MAINTENANCE=on`) is never changed or ended by an update. Neither is maintenance you switch on again, or whose message you change, while the update runs.

The **update log** on the page shows the last ten attempts: who, from which version to which, whether the backup was skipped, how it ended (sent, refused with the reason, now running the new version, an older version answered, or no new version within 10 minutes), and whether it left maintenance on. The audit log has `update_requested`, `update_completed` and `update_failed`. If an update fails, the page shows the way back: read the container log, set `QINQIN_IMAGE` to the previous tag and redeploy, then restore the pre-update server backup ([Backup, recovery and the command line](Admin-backup-and-recovery)), with the `chown` its restore commands end with. An image from before the move to uid 10001 (#574) runs as root, so files it writes (the database after a restore, new books and pictures) are root's: before you start a newer image again, stop it (`docker compose stop qinqin`), run `docker compose run --rm --no-deps --entrypoint sh qinqin -c 'chown -R "$(stat -c %u:%g /data)" /data'` (or `chown -R` a host directory to its owner), then set the new `QINQIN_IMAGE` and `docker compose up -d`. The newer image refuses to start while root owns the database, but not every other file is checked. There is no rollback button.

**Test the connection** checks the provider without updating anything: it opens a connection to the provider's host (or writes and removes a probe file for the agent). A wrong token only shows on a real update, as "refused the credentials", with nothing changed.

**Run seed.** When the new image ships packs that differ from the installed ones (another version, other licence terms, licence texts never stored), the page lists them and **Run seed** reimports exactly those, in the background. Packs you uninstalled and the demo packs are never touched; `qinqin seed` remains the way to install everything.

### Portainer

In the stack's settings enable the webhook (Portainer: the stack, **Webhooks**; it may need the stack to come from a Git repository, depending on your edition) and enable re-pulling the image. Put the URL in a secret and set `QINQIN_UPDATE_PROVIDER=portainer`, `QINQIN_UPDATE_URL_FILE=/run/secrets/<name>`; add `QINQIN_UPDATE_ALLOW_PRIVATE=1` if Portainer is on your LAN. Keep `QINQIN_IMAGE` on `latest`. Verified only against a fake server so far.

### Watchtower

The original Watchtower project is no longer maintained; use a maintained fork with the same HTTP API, and check its status first. Add it as a sidecar that holds the Docker socket, not qinqin, and only updates labelled containers:

```yaml
services:
  qinqin:
    labels:
      com.centurylinklabs.watchtower.enable: "true"
    environment:
      QINQIN_UPDATE_PROVIDER: watchtower
      QINQIN_UPDATE_URL: http://watchtower:8080
      QINQIN_UPDATE_PROVIDER_TOKEN_FILE: /run/secrets/watchtower_token
      QINQIN_UPDATE_ALLOW_PRIVATE: "1"
  watchtower:
    image: <a maintained Watchtower fork>
    command: --http-api-update --label-enable
    environment:
      WATCHTOWER_HTTP_API_TOKEN_FILE: /run/secrets/watchtower_token   # or the fork's equivalent
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
```

qinqin asks it to update only its own image repository. Verified only against a fake server so far.

### The host agent

For plain `docker compose` on a Linux host: `deploy/host-agent/` in the repository has the script, a systemd path unit that watches for the request, its service and an example configuration, with install steps in its README. The container gets a shared directory (`QINQIN_UPDATE_AGENT_DIR`, mounted from the host); the agent runs as root on the host, takes only a release tag (or `latest`) from the request, never an image name, refuses a request it has already applied, refuses a shared directory that is a link or sits in a directory the container could rename (keep it outside the data volume, under a root-owned path such as `/srv/qinqin/updates`), treats every name in the shared directory as the container's (it moves the request into its own root-only state directory before reading it, refuses a request that is not a plain file, and never follows a link the container left there), checks the image's signature, pulls it, sets `QINQIN_IMAGE` in the compose `.env`, recreates the qinqin service and writes its status back, which the page shows.

**The signature check.** Release images are signed with Sigstore cosign ([Verifying the image](Admin-hardening#verifying-the-image)). When [cosign](https://docs.sigstore.dev/cosign/system_config/installation/) (version 3 or newer) is installed on the host, the agent checks the signature of the requested tag in the registry before it changes anything on the host: a release tag must be signed by qinqin's release workflow at that same tag (so an older release moved onto a newer tag is refused), `latest` by a run on `main`. It then pulls the digest it checked, not the tag, points the tag on the host at it and recreates the service, so what starts is what was checked. An image that fails is refused with "could not be verified" (the reason is in `journalctl -u qinqin-update`), and nothing is pulled or changed. The check covers the agent's own updates only: a `docker compose pull` you run by hand pulls the tag unchecked. `VERIFY_SIGNATURE` in the agent's configuration chooses: `auto` (the default) checks when cosign is installed and says "signature not checked" in the status when it is not; `require` refuses every update without cosign; `off` never checks. The check proves who built an image, not that it is newer: an update request may name any signed release, an older one too. Releases before v0.11.0 are not signed, so with cosign installed the agent refuses to go back to one. The check needs a Docker Compose whose `up` has `--pull`; an older one is refused before anything changes. If you build your own image, set `SIGNER_WORKFLOW` (and `SIGNER_ISSUER`) to your own workflow, or `VERIFY_SIGNATURE=off`.

### Not recommended: the Docker socket in qinqin

Mounting `/var/run/docker.sock` into qinqin would let anyone who takes over an admin session, or the server process, control every container on the host. qinqin has no provider for it and the compose file never mounts it.

## For other clients

`GET /api/version` is public and tells a client that this is a qinqin server: `{app: "qinqin", contract, bridge}`; only with a sign-in does it also name the `version`, `commit` and `buildDate`, so a stranger cannot read which release (and which known bugs) a server runs. The Android shell reads it on its first-run screen. The rules are in [docs/contracts/version](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts/version).
