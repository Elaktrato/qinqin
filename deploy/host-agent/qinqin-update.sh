#!/bin/sh
# qinqin host agent (#155): applies an update that an administrator asked for
# in Settings, Admin, Updates (QINQIN_UPDATE_PROVIDER=agent). Run by
# qinqin-update.service when qinqin-update.path sees request.json.
#
# Trust: the request comes from the container, so it is read as data only. Of
# it the agent takes the nonce (32 hex digits) and a tag (latest or a release
# tag such as v0.10.0); the image repository, the compose directory and the
# service come from this host's configuration. A nonce it has seen is refused.
#
# Configuration (default /etc/qinqin-update.conf, or $QINQIN_AGENT_CONF), shell
# assignments: COMPOSE_DIR, UPDATES_DIR, IMAGE_REPO; optional SERVICE
# (default qinqin), STATE_DIR (default /var/lib/qinqin-update), DOCKER
# (default docker); the signature check (#582): VERIFY_SIGNATURE (auto,
# require or off; default auto), COSIGN (default cosign), SIGNER_WORKFLOW and
# SIGNER_ISSUER (default qinqin's release workflow and GitHub's sign-in
# service). See qinqin-update.conf.example.
set -eu

CONF=${QINQIN_AGENT_CONF:-/etc/qinqin-update.conf}
# shellcheck source=/dev/null
. "$CONF"
: "${COMPOSE_DIR:?COMPOSE_DIR is not set in $CONF}"
: "${UPDATES_DIR:?UPDATES_DIR is not set in $CONF}"
: "${IMAGE_REPO:?IMAGE_REPO is not set in $CONF}"
SERVICE=${SERVICE:-qinqin}
STATE_DIR=${STATE_DIR:-/var/lib/qinqin-update}
DOCKER=${DOCKER:-docker}
VERIFY_SIGNATURE=${VERIFY_SIGNATURE:-auto}
COSIGN=${COSIGN:-cosign}
SIGNER_WORKFLOW=${SIGNER_WORKFLOW:-https://github.com/Elaktrato/qinqin/.github/workflows/build.yml}
SIGNER_ISSUER=${SIGNER_ISSUER:-https://token.actions.githubusercontent.com}

# The shared directory is writable by the container, so every name in it may be
# a symlink, a FIFO or a directory the container planted (#330 review infra-1).
# The agent never opens, follows or creates a file there by name: the request
# is renamed (mv -T: never into a directory) into STATE_DIR, which is root-only
# and outside the share, and checked there; status.json is written in STATE_DIR
# and renamed over the old one, which replaces a planted symlink instead of
# following it.
req="$UPDATES_DIR/request.json"
[ -e "$req" ] || [ -L "$req" ] || exit 0
umask 077
mkdir -p "$STATE_DIR"
taken="$STATE_DIR/request.$$"
rm -rf -- "$taken"
mv -T -f -- "$req" "$taken"
trap 'rm -rf -- "$taken"' EXIT

now() { date -u +%Y-%m-%dT%H:%M:%SZ; }

# status STATE MESSAGE: writes status.json atomically (the message is the
# agent's own text, never the request's).
status() {
	tmp=$(mktemp "$STATE_DIR/status.XXXXXX")
	printf '{"nonce":"%s","state":"%s","at":"%s","message":"%s"}\n' "$nonce" "$1" "$(now)" "$2" >"$tmp"
	chmod 0644 "$tmp"
	mv -T -f -- "$tmp" "$UPDATES_DIR/status.json"
}

nonce=""
if [ -L "$taken" ] || [ ! -f "$taken" ]; then
	status failed "the request is not a regular file"
	exit 1
fi
body=$(head -c 4096 -- "$taken" | tr -d '\n\r')
nonce=$(printf '%s' "$body" | sed -n 's/.*"nonce"[[:space:]]*:[[:space:]]*"\([0-9a-f]*\)".*/\1/p')
tag=$(printf '%s' "$body" | sed -n 's/.*"tag"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')

if ! printf '%s' "$nonce" | grep -Eqx '[0-9a-f]{32}'; then
	nonce=""
	status failed "the request has no valid nonce"
	exit 1
fi
if ! printf '%s' "$tag" | grep -Eqx 'latest|v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?'; then
	status failed "the request names no valid tag"
	exit 1
fi

seen="$STATE_DIR/seen-nonces"
touch "$seen"
if grep -qx "$nonce" "$seen"; then
	status failed "this request was already applied"
	exit 1
fi
printf '%s\n' "$nonce" >>"$seen"

image="$IMAGE_REPO:$tag"

# The signature check (#582). The release workflow signs every image it
# publishes, keyless, by digest: a release tag from that tag's own run, latest
# from main's. So the signer the agent asks for is the one that must have
# built this tag, which also refuses an older signed image moved onto a newer
# tag. auto checks when cosign is installed, require refuses an update without
# it, off never checks.
case "$VERIFY_SIGNATURE" in
auto)
	if command -v "$COSIGN" >/dev/null 2>&1; then verify=yes; else verify=no; fi
	;;
require)
	if ! command -v "$COSIGN" >/dev/null 2>&1; then
		status failed "VERIFY_SIGNATURE=require but cosign is not installed"
		exit 1
	fi
	verify=yes
	;;
off) verify=no ;;
*)
	status failed "VERIFY_SIGNATURE must be auto, require or off"
	exit 1
	;;
esac
if [ "$tag" = latest ]; then
	signer="$SIGNER_WORKFLOW@refs/heads/main"
else
	signer="$SIGNER_WORKFLOW@refs/tags/$tag"
fi

status running "pulling $image"

# The image the tag names on this host before the pull, so that a refused
# update leaves the tag where it was: a later compose up (or a restart that
# recreates the container) must not start the image that failed the check.
old_id=$("$DOCKER" image inspect --format '{{.Id}}' "$image" 2>/dev/null || true)
put_back() {
	if [ -n "$old_id" ]; then
		"$DOCKER" tag "$old_id" "$image" >/dev/null 2>&1 || true
	else
		"$DOCKER" image rm "$image" >/dev/null 2>&1 || true
	fi
}

# Pulled by name, not through compose, so .env changes only after the check.
if ! "$DOCKER" pull "$image"; then
	status failed "docker pull failed"
	exit 1
fi

note=""
if [ "$verify" = yes ]; then
	digest=$("$DOCKER" image inspect --format '{{range .RepoDigests}}{{println .}}{{end}}' "$image" 2>/dev/null |
		grep -Ex "$(printf '%s' "$IMAGE_REPO" | sed 's/[.]/\\./g')@sha256:[0-9a-f]{64}" | head -n 1 || true)
	if [ -z "$digest" ]; then
		put_back
		status failed "the pulled image has no digest from $IMAGE_REPO; nothing was changed"
		exit 1
	fi
	status running "verifying the signature of $digest"
	if ! "$COSIGN" verify "$digest" --certificate-identity "$signer" \
		--certificate-oidc-issuer "$SIGNER_ISSUER" >/dev/null; then
		put_back
		status failed "the signature of $image did not verify; nothing was changed"
		exit 1
	fi
	# What starts is what was checked: the tag is set to the verified digest
	# right before compose, which does not pull an image it already has.
	if ! "$DOCKER" tag "$digest" "$image"; then
		status failed "docker tag failed"
		exit 1
	fi
	note=", signature verified"
elif [ "$VERIFY_SIGNATURE" = auto ]; then
	note=", signature not checked: cosign is not installed"
else
	note=", signature not checked: VERIFY_SIGNATURE=off"
fi

env_file="$COMPOSE_DIR/.env"
touch "$env_file"
if grep -q '^QINQIN_IMAGE=' "$env_file"; then
	tmp="$env_file.$$"
	sed "s|^QINQIN_IMAGE=.*|QINQIN_IMAGE=$image|" "$env_file" >"$tmp"
	cat "$tmp" >"$env_file"
	rm -f "$tmp"
else
	printf 'QINQIN_IMAGE=%s\n' "$image" >>"$env_file"
fi

cd "$COMPOSE_DIR"
if ! "$DOCKER" compose up -d "$SERVICE"; then
	status failed "docker compose up failed"
	exit 1
fi
status done "recreated $SERVICE with $image$note"
