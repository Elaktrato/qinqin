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

# The shared directory's own path must not be the container's either: if it
# sat in a directory the container owns (inside the data volume), the
# container could swap it for a link and steer the moves below into any host
# directory. So UPDATES_DIR is an absolute path, not a link, and every
# directory above it is no link and belongs to root (or the agent's own user).
shared_dir_ok() {
	case $UPDATES_DIR in /*) ;; *) return 1 ;; esac
	[ -d "$UPDATES_DIR" ] && [ ! -L "$UPDATES_DIR" ] || return 1
	me=$(id -u)
	d=$UPDATES_DIR
	while [ "$d" != / ]; do
		d=$(dirname -- "$d")
		[ ! -L "$d" ] || return 1
		owner=$(stat -c %u -- "$d") || return 1
		[ "$owner" = 0 ] || [ "$owner" = "$me" ] || return 1
	done
}
if ! shared_dir_ok; then
	echo "qinqin-update: refusing UPDATES_DIR=$UPDATES_DIR: it must be a real directory whose parents all belong to root (keep it outside the data volume)" >&2
	exit 1
fi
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
# built this tag; for a release tag that also refuses an older signed image
# moved onto it (latest accepts any build of main). auto checks when cosign is
# installed, require refuses an update without it, off never checks.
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

# cosign keeps Sigstore's trust root under $HOME; a systemd service may run
# without one. The account's own home, so that docker and cosign still find
# the registry logins in ~/.docker.
if [ -z "${HOME:-}" ]; then
	HOME=$(getent passwd "$(id -u)" 2>/dev/null | cut -d: -f6)
	[ -n "$HOME" ] || HOME=$STATE_DIR
	export HOME
fi

note=""
if [ "$verify" = yes ]; then
	# cosign 2 looks only for legacy signatures by default and finds none on
	# these releases; say so instead of reporting every release as unverifiable.
	if "$COSIGN" version 2>&1 | grep -Eq 'GitVersion:[[:space:]]*v?[0-2]\.'; then
		status failed "cosign 3 or newer is needed to verify the image"
		exit 1
	fi
	# Verified first, pulled after: cosign resolves the tag in the registry
	# and checks the signature of that digest; the agent then pulls that
	# digest, never the tag, so nothing on this host changes before the check
	# and a tag moved in the registry meanwhile is not followed.
	status running "verifying the signature of $image"
	if ! out=$("$COSIGN" verify "$image" --certificate-identity "$signer" \
		--certificate-oidc-issuer "$SIGNER_ISSUER"); then
		status failed "the signature of $image could not be verified (see journalctl -u qinqin-update); nothing was changed"
		exit 1
	fi
	digests=$(printf '%s' "$out" | grep -o '"image":{"docker-manifest-digest":"sha256:[0-9a-f]\{64\}"}' |
		grep -o 'sha256:[0-9a-f]*' | sort -u)
	if [ -z "$digests" ] || [ "$(printf '%s\n' "$digests" | wc -l)" -ne 1 ]; then
		status failed "cosign named no single verified digest for $image; nothing was changed"
		exit 1
	fi
	pinned="$IMAGE_REPO@$digests"
	# compose must start the verified image without pulling the tag again
	# (up --pull never); an older Compose without the flag is refused here,
	# before the host changes, not halfway through.
	if ! "$DOCKER" compose up --help 2>/dev/null | grep -Eq '^[[:space:]]*--pull[[:space:]]'; then
		status failed "docker compose is too old for a verified update (no up --pull); nothing was changed"
		exit 1
	fi
	status running "pulling $pinned"
	if ! "$DOCKER" pull "$pinned"; then
		status failed "docker pull failed"
		exit 1
	fi
	# The tag on this host now names the verified image, and compose starts
	# it without pulling (--pull never, whatever pull_policy says). A later
	# manual pull of the tag is not checked.
	if ! "$DOCKER" tag "$pinned" "$image"; then
		status failed "docker tag failed"
		exit 1
	fi
	note=", signature verified ($digests)"
else
	status running "pulling $image"
	if ! "$DOCKER" pull "$image"; then
		status failed "docker pull failed"
		exit 1
	fi
	if [ "$VERIFY_SIGNATURE" = auto ]; then
		note=", signature not checked: cosign is not installed"
	else
		note=", signature not checked: VERIFY_SIGNATURE=off"
	fi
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
if [ "$verify" = yes ]; then
	set -- --pull never "$SERVICE"
else
	set -- "$SERVICE"
fi
if ! "$DOCKER" compose up -d "$@"; then
	status failed "docker compose up failed"
	exit 1
fi
status done "recreated $SERVICE with $image$note"
