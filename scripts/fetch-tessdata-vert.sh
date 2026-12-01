#!/bin/sh
# Fetch Tesseract's vertical Japanese model jpn_vert (Apache-2.0) for the
# journal's offline photo reading (#152). Alpine packages the other models
# (tesseract-ocr-data-jpn and friends, from tessdata 4.1.0) but not jpn_vert,
# so the image takes it from the same repository and tag.
#
#   scripts/fetch-tessdata-vert.sh dest   # writes dest/jpn_vert.traineddata and dest/LICENSE
#
# The Docker `tessdata` stage runs it; locally, point dest at the directory
# `tesseract --list-langs` names (or at TESSDATA_PREFIX). Nothing it downloads
# is committed.
#
# Both files are pinned: the tessdata commit of tag 4.1.0 and the SHA-256 of
# the model (3,039,939 bytes) and of the licence (Apache-2.0, byte-identical
# to apps/web/static/TESSERACT-APACHE-2.0.TXT). A mismatch stops the build;
# a new model needs the licence re-read and the pins updated. Every pin can be
# overridden from the environment (TESSDATA_COMMIT, TESSDATA_VERT_SHA256,
# TESSDATA_LICENSE_SHA256); an empty value means the default.
#
# Needs curl and sha256sum. About 3 MB downloaded.
set -eu

COMMIT=${TESSDATA_COMMIT:-4767ea922bcc460e70b87b1d303ebdfed0897da8}
RAW=https://raw.githubusercontent.com/tesseract-ocr/tessdata/$COMMIT
VERT_SHA256=${TESSDATA_VERT_SHA256:-36879c1aa07634302c9dcb2c1ed4f8fb347c705ad7522dd693ee2e9d68028a79}
LICENSE_SHA256=${TESSDATA_LICENSE_SHA256:-cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30}

die() { echo "fetch-tessdata-vert: $*" >&2; exit 1; }
[ $# -eq 1 ] && [ -n "$1" ] || die "usage: fetch-tessdata-vert.sh dest"
dest=$1
for tool in curl sha256sum; do command -v "$tool" >/dev/null 2>&1 || die "$tool is required"; done

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fetch() { curl -fsSL --retry 3 -o "$2" "$1" || die "download failed: $1"; }
check() { # file expected-sha256 label
  got=$(sha256sum "$1" | cut -d' ' -f1)
  [ "$got" = "$2" ] || die "$3: SHA-256 is $got, pinned $2. Refusing; review the change, then update the pin."
}

fetch "$RAW/jpn_vert.traineddata" "$work/jpn_vert.traineddata"
check "$work/jpn_vert.traineddata" "$VERT_SHA256" jpn_vert.traineddata
fetch "$RAW/LICENSE" "$work/LICENSE"
check "$work/LICENSE" "$LICENSE_SHA256" LICENSE

mkdir -p "$dest"
cp "$work/jpn_vert.traineddata" "$work/LICENSE" "$dest/"
echo "fetch-tessdata-vert: jpn_vert.traineddata and LICENSE written to $dest"
