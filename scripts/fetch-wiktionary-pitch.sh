#!/usr/bin/env bash
# Build the Japanese pitch-accent pack wiktionary-pitch (#451) from the
# kaikki.org Japanese extract of English Wiktionary (made by wiktextract):
# the Tokyo accents Wiktionary's ja-pron template states, extracted by
# scripts/prepare-wiktionary-pitch.mjs into pitch.tsv.gz
# (docs/contracts/pitch/, format pitch-tsv), with the CC BY-SA 4.0 legal code
# as LICENSE and an ATTRIBUTION.md.
#
# Wiktionary's text is CC BY-SA 4.0 and GFDL; the pack uses CC BY-SA 4.0 and
# is shared under the same licence.
#
# The extract is pinned in server/tools/wiktionary/pin.json (extract
# "Japanese"): pin it first, on a machine that can reach kaikki.org, after
# reading kaikki.org's pages and Wiktionary's licensing page and writing what
# they state into pin.json's licence.statement (from server/):
#
#   go run ./tools/wiktionary pin --licence-checked YYYY-MM-DD --extract Japanese
#   scripts/fetch-wiktionary-pitch.sh [dest]
#
# The script refuses an unpinned extract, downloads it into the git-ignored
# plugins/upstream/wiktionary/ when it is not there, checks its SHA-256
# against the pin, and builds the pack in a staging directory that replaces
# <dest>/wiktionary-pitch (default plugins/data) only once everything
# succeeded. The manifest version is the extract date, as
# scripts/check-sources.mjs requires of a generated pack. Never run in CI or
# by the app. Needs curl, sha256sum and node. WIKTIONARY_PIN and
# WIKTIONARY_UPSTREAM override the pin file and the download folder (tests).
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
dest="${1:-$root/plugins/data}"
pin="${WIKTIONARY_PIN:-$root/server/tools/wiktionary/pin.json}"
upstream="${WIKTIONARY_UPSTREAM:-$root/plugins/upstream/wiktionary}"
licence_text="$root/server/tools/wiktionary/templates/CC-BY-SA-4.0.txt"

# The pin's fields, one per line: url, sha256, extract date, licence check date, statement.
fields="$(node -e '
const p = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
const e = (p.extracts || []).find((x) => x.name === "Japanese") || {};
const s = String((p.licence || {}).statement || "").replace(/\s+/g, " ").trim();
console.log([e.url || "", e.sha256 || "", e.extractDate || "", (p.licence || {}).checked || "", s].join("\n"));
' "$pin")"
{ read -r url; read -r sha256; read -r extract_date; read -r licence_checked; read -r statement; } <<<"$fields"

if [ -z "$statement" ] || [[ "${statement,,}" == "to fill"* ]]; then
  echo "fetch-wiktionary-pitch: licence.statement in $pin is a placeholder: read kaikki.org's pages and Wiktionary's licensing page and record what they state first" >&2
  exit 1
fi
if [[ ! "$url" =~ ^https:// ]] || [[ ! "$sha256" =~ ^[0-9a-f]{64}$ ]] || [[ ! "$extract_date" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]] || [[ ! "$licence_checked" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]]; then
  echo "fetch-wiktionary-pitch: the Japanese extract is not pinned in $pin; from server/ run: go run ./tools/wiktionary pin --licence-checked YYYY-MM-DD --extract Japanese" >&2
  exit 1
fi

file="$upstream/$(basename "$url")"
mkdir -p "$upstream" "$dest"
if [ ! -f "$file" ]; then
  . "$root/scripts/pack-lib.sh"
  fetch "$url" "$file.part"
  mv "$file.part" "$file"
fi
actual="$(sha256sum "$file" | cut -d' ' -f1)"
if [ "$actual" != "$sha256" ]; then
  echo "fetch-wiktionary-pitch: $file has SHA-256 $actual, pinned $sha256; refusing (delete it to download again, or re-pin a new extract)" >&2
  exit 1
fi

dir="$dest/wiktionary-pitch"
stage="$(mktemp -d "$dest/.wiktionary-pitch.XXXXXX")"
chmod 755 "$stage"
trap 'rm -rf "$stage"' EXIT

summary="$(node "$root/scripts/prepare-wiktionary-pitch.mjs" "$file" "$extract_date" "$stage/pitch.tsv.gz")"
echo "$summary"
cp "$licence_text" "$stage/LICENSE"

node -e '
const [date] = process.argv.slice(1);
const m = {
  id: "wiktionary-pitch",
  name: "Wiktionary pitch accents",
  version: date,
  type: "pitch",
  language: "ja",
  format: "pitch-tsv",
  license: "CC BY-SA 4.0",
  attribution: "Wiktionary contributors (https://en.wiktionary.org), Japanese entries; extracted by kaikki.org (https://kaikki.org/dictionary/) with wiktextract, extract of " + date,
  notice: "Japanese pitch accents (the Tokyo accent of the ja-pron template) from the Japanese entries of [Wiktionary](https://en.wiktionary.org), written by Wiktionary contributors and shared under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). They were taken from the [kaikki.org](https://kaikki.org/dictionary/) extract of " + date + ", made with [wiktextract](https://github.com/tatuylonen/wiktextract). Each word’s Wiktionary page lists its authors in the page history. This derived data is shared under the same licence (ShareAlike).\n\nqinqin read only the accent numbers, with a program, and the result may contain errors. Where UniDic accent types has a reading, UniDic’s accent is shown; this pack fills the readings UniDic lacks."
};
process.stdout.write(JSON.stringify(m, null, 2) + "\n");
' "$extract_date" >"$stage/manifest.json"

cat >"$stage/ATTRIBUTION.md" <<MD
# Wiktionary pitch accents

Japanese pitch accents for the entry page and cards, from the Japanese
entries of English Wiktionary (https://en.wiktionary.org), written by
Wiktionary contributors. Each word's Wiktionary page,
https://en.wiktionary.org/wiki/<word>#Japanese, lists its authors in the
page history.

- Source: the kaikki.org extract "Japanese" of $extract_date ($url),
  SHA-256 $sha256, made by wiktextract
  (https://github.com/tatuylonen/wiktextract) from English Wiktionary.
- Licence check: read on $licence_checked: $statement
- Licence: Wiktionary's text is CC BY-SA 4.0
  (https://creativecommons.org/licenses/by-sa/4.0/) and GFDL; this pack uses
  CC BY-SA 4.0 (its legal code is LICENSE) and is shared under the same
  licence (ShareAlike): anything made from it must be shared under CC BY-SA
  4.0 with this attribution.
- Changes: scripts/prepare-wiktionary-pitch.mjs took, for every Japanese
  entry, only the Tokyo accent lines of its pronunciation (the kana with the
  downstep mark), turned each into the number of the mora before the fall
  (0: no fall), and left out malformed values. Nothing else of Wiktionary is
  in this pack. $summary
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
echo "wiktionary-pitch written to $dir"
