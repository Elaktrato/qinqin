#!/usr/bin/env bash
# Build the bundled Japanese pitch-accent pack unidic-pitch (#182) from
# UniDic 2.1.2 (NINJAL, (c) The UniDic Consortium), as packaged in the
# unidic-lite 1.0.8 sdist on PyPI: the accent types (aType) of its base
# forms, extracted by scripts/prepare-unidic-pitch.mjs into pitch.tsv.gz
# (docs/contracts/pitch/, format pitch-tsv), with UniDic's BSD licence text as
# LICENSE and an ATTRIBUTION.md.
#
# UniDic is "released under any of the GPL, the LGPL, or the BSD License"
# (dicdir/COPYING); the pack uses the BSD 3-clause licence (dicdir/BSD).
#
# The download is pinned: the sdist's SHA-256 below, and the BSD text's
# SHA-256 in plugins/data/UPSTREAM.sha256 (unidic-pitch/LICENSE). Refreshing
# the pack is a one-off manual maintainer action, never run in CI or by the
# app. Before it, re-read COPYING and BSD in the sdist (and NINJAL's UniDic
# page) and confirm UniDic is still offered under the BSD licence; then pass
# the date of that check:
#
#   UNIDIC_LICENCE_CHECKED=2026-12-04 scripts/fetch-unidic-pitch.sh [dest]
#
# dest defaults to plugins/data. The pack is built in a staging directory
# and replaces <dest>/unidic-pitch only once everything succeeded. Needs
# curl, tar, sha256sum and node.
set -euo pipefail

url="https://files.pythonhosted.org/packages/55/2b/8cf7514cb57d028abcef625afa847d60ff1ffbf0049c36b78faa7c35046f/unidic-lite-1.0.8.tar.gz"
sdist_sha256="db9d4572d9fdd4d00a97949d4b0741ec480ee05a7e7e2e32f547500dae27b245"
top="unidic-lite-1.0.8/unidic_lite/dicdir"

if [[ ! "${UNIDIC_LICENCE_CHECKED:-}" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]]; then
  cat >&2 <<'MSG'
fetch-unidic-pitch: set UNIDIC_LICENCE_CHECKED=<YYYY-MM-DD>.
Before rebuilding the pack, re-read COPYING and BSD in the unidic-lite 1.0.8
sdist (unidic_lite/dicdir/) and NINJAL's UniDic page: UniDic must still be
offered under the BSD licence. Pass the date of that check.
MSG
  exit 1
fi

root="$(cd "$(dirname "$0")/.." && pwd)"
dest="${1:-$root/plugins/data}"
dir="$dest/unidic-pitch"
mkdir -p "$dest"
tmp="$(mktemp -d)"
stage="$(mktemp -d "$dest/.unidic-pitch.XXXXXX")"
chmod 755 "$stage"
trap 'rm -rf "$tmp" "$stage"' EXIT

. "$root/scripts/pack-lib.sh"
fetch "$url" "$tmp/sdist.tar.gz"
actual="$(sha256sum "$tmp/sdist.tar.gz" | cut -d' ' -f1)"
if [ "$actual" != "$sdist_sha256" ]; then
  echo "fetch-unidic-pitch: sdist sha256 $actual, expected $sdist_sha256; refusing" >&2
  exit 1
fi
# Only the dictionary and its licence files are unpacked, into their own directory.
mkdir "$tmp/x"
tar -xzf "$tmp/sdist.tar.gz" -C "$tmp/x" "$top/sys.dic" "$top/BSD" "$top/COPYING" "$top/version"
[ "$(cat "$tmp/x/$top/version")" = "2.1.2" ] || { echo "fetch-unidic-pitch: not UniDic 2.1.2" >&2; exit 1; }
grep -q "the BSD License" "$tmp/x/$top/COPYING" || {
  echo "fetch-unidic-pitch: COPYING no longer offers the BSD License; check the licence" >&2
  exit 1
}
pinned="$(awk '$2 == "unidic-pitch/LICENSE" { print $1 }' "$root/plugins/data/UPSTREAM.sha256")"
bsd="$(sha256sum "$tmp/x/$top/BSD" | cut -d' ' -f1)"
if [ -z "$pinned" ] || [ "$bsd" != "$pinned" ]; then
  echo "fetch-unidic-pitch: BSD sha256 $bsd does not match the pin '$pinned' in plugins/data/UPSTREAM.sha256; re-read the licence and update the pin" >&2
  exit 1
fi

node "$root/scripts/prepare-unidic-pitch.mjs" "$tmp/x/$top/sys.dic" "$stage/pitch.tsv.gz"
cp "$tmp/x/$top/BSD" "$stage/LICENSE"

cat >"$stage/manifest.json" <<'JSON'
{
  "id": "unidic-pitch",
  "name": "UniDic accent types",
  "version": "2.1.2",
  "type": "pitch",
  "language": "ja",
  "license": "BSD-3-Clause",
  "attribution": "UniDic 2.1.2, © The UniDic Consortium (NINJAL); accent types (aType) extracted by qinqin",
  "notice": "The pitch accents are the accent types (aType) of [UniDic](https://clrd.ninjal.ac.jp/unidic/) 2.1.2, copyright The UniDic Consortium, which UniDic offers under the GPL, the LGPL or the BSD licence; this pack uses the BSD 3-clause licence (its text is in the pack). Only dictionary forms are taken, proper nouns and symbols are left out, and the number is the mora before the pitch falls (0: no fall), the usual accent first. UniDic describes the Tokyo accent of 2013; a word can have other accents.",
  "format": "pitch-tsv"
}
JSON

cat >"$stage/ATTRIBUTION.md" <<MD
# UniDic accent types

Japanese pitch accents for the entry page and cards, extracted from UniDic
2.1.2 (https://clrd.ninjal.ac.jp/unidic/), copyright The UniDic Consortium,
as packaged in unidic-lite 1.0.8 (https://pypi.org/project/unidic-lite/,
sdist SHA-256 $sdist_sha256), downloaded $(date -u +%Y-%m-%d).

Licence as stated in the sdist (checked $UNIDIC_LICENCE_CHECKED):
unidic_lite/dicdir/COPYING "unidic-mecab is copyrighted free software by the
UniDic Consortium, and is released under any of the GPL (see the file GPL),
the LGPL (see the file LGPL), or the BSD License (see the file BSD)." This
pack uses the BSD 3-clause licence; dicdir/BSD is this directory's LICENSE.

What was extracted: from the compiled dictionary (sys.dic), for every base
form (not inflected, orth = orthBase) that is not a symbol, blank or proper
noun, the written form (orthBase), its kana (kanaBase, in hiragana) and its
accent type (aType, field 24 of the dictionary's feature list); one word seen
with several accent types keeps them in first-seen order. Rows whose reading
is not kana or whose accent is past the last mora are left out.
scripts/prepare-unidic-pitch.mjs reproduces the extraction. No other UniDic
data is redistributed.
MD

rm -rf "$dir.old"
if [ -e "$dir" ]; then
  mv "$dir" "$dir.old"
fi
if ! mv "$stage" "$dir"; then
  [ -e "$dir.old" ] && mv "$dir.old" "$dir"
  exit 1
fi
rm -rf "$dir.old"
echo "unidic-pitch written to $dir"
