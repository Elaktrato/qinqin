# qinqin host agent

Lets Settings → Admin → Updates apply an update on a host that runs qinqin with plain `docker compose`, without
giving the container the Docker socket. The server writes `request.json` into a shared directory; a systemd path
unit on the host starts a one-shot service that pulls the new image and recreates the qinqin container, and writes
`status.json` back. Full guide: the wiki page [Updates and the release check](../../docs/wiki/Admin-updates.md).

Install (as root, compose files in `/srv/qinqin`):

```sh
install -m 0755 qinqin-update.sh /usr/local/sbin/qinqin-update.sh
install -m 0600 qinqin-update.conf.example /etc/qinqin-update.conf   # then edit it
install -m 0644 qinqin-update.path qinqin-update.service /etc/systemd/system/
mkdir -p /srv/qinqin/updates
systemctl daemon-reload && systemctl enable --now qinqin-update.path
```

Then in the compose file (or `.env`):

```yaml
services:
  qinqin:
    environment:
      QINQIN_UPDATE_PROVIDER: agent
      QINQIN_UPDATE_AGENT_DIR: /updates
    volumes:
      - /srv/qinqin/updates:/updates
```

The qinqin container runs as uid 10001 and gives this directory (not what is in it) to that user when it starts, so it
can write requests there (#574). Keep the directory outside the data volume, in a directory root owns: the agent refuses a
shared directory that is a link or that has a parent it does not own as root, since the container could swap such a
directory for a link to anywhere on the host. Edit `PathExists=` in `qinqin-update.path` if your directory differs. The agent takes only the tag from a request
(`latest` or a release tag), never an image repository, and refuses a request it has already applied. The
shared directory is writable by the container, so the agent treats every name in it as hostile: it moves the request
into `STATE_DIR` (root-only, outside the share) before reading it, refuses anything but a plain file, and writes
`status.json` by renaming a file from `STATE_DIR` over it, never by following a link. Keep `STATE_DIR` outside the
shared directory.

Install [cosign](https://docs.sigstore.dev/cosign/system_config/installation/) (version 3 or newer) on the host and the
agent checks the signature of the requested image in the registry before it changes anything, then pulls and starts
the digest it checked; set `VERIFY_SIGNATURE=require` in the configuration to refuse updates on a host without cosign. Install it on the
system path (`/usr/local/bin`), or set `COSIGN=` to its full path: the service does not see a cosign in a home directory. Details:
[The signature check](../../docs/wiki/Admin-updates.md#the-host-agent).
