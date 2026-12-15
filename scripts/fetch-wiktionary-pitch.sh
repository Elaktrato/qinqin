#!/usr/bin/env bash
# Build the Japanese pitch-accent pack wiktionary-pitch (#451) from Wikimedia's
# dump of English Wiktionary (pages-articles): the Tokyo accents the ja-pron
# templates of the Japanese entries state (acc=), extracted by
# scripts/prepare-wiktionary-pitch.mjs into pitch.tsv.gz
# (docs/contracts/pitch/, format pitch-tsv), with the CC BY-SA 4.0 legal code
# as LICENSE and an ATTRIBUTION.md.
#
# Wiktionary's text is CC BY-SA 4.0 and GFDL; the pack uses CC BY-SA 4.0 and
# is shared under the same licence.
#
# The dump is pinned in scripts/wiktionary-pitch.pin.json. Pin it first, on a
# machine that can reach dumps.wikimedia.org, after reading
# https://dumps.wikimedia.org/legal.html and Wiktionary's licensing page
# (https://en.wiktionary.org/wiki/Wiktionary:Copyrights) and writing what they
# state into the pin's licence.statement:
#
#   scripts/fetch-wiktionary-pitch.sh --pin <YYYYMMDD> --licence-checked <YYYY-MM-DD> [--repin]
#   scripts/fetch-wiktionary-pitch.sh [dest]
#
# --pin downloads enwiktionary-<YYYYMMDD>-pages-articles.xml.bz2 and Wikimedia's
# enwiktionary-<YYYYMMDD>-sha1sums.txt, refuses a dump whose SHA-1 is not the
# published one, and writes the dump's date, URL, SHA-1 and SHA-256 and the
# licence check date into the pin. It never replaces a pinned dump unless
# --repin is given.
#
# The build refuses an unpinned dump, downloads it into the git-ignored
# plugins/upstream/wiktionary/ when it is not there, checks its SHA-256
# against the pin, and builds the pack in a staging directory that replaces
# <dest>/wiktionary-pitch (default plugins/data) only once everything
# succeeded. The manifest version is the dump date, as
# scripts/check-sources.mjs requires of a generated pack. Never run in CI or
# by the app. Needs curl, sha1sum, sha256sum, bzip2 and node.
#
# For tests: WIKTIONARY_PIN replaces the pin file, WIKTIONARY_UPSTREAM the
# download folder, WIKTIONARY_DUMPS the base the files are downloaded from
# (default https://dumps.wikimedia.org/enwiktionary; a file:// URL works). The
# pin always records the dumps.wikimedia.org URL.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
pin="${WIKTIONARY_PIN:-$root/scripts/wiktionary-pitch.pin.json}"
upstream="${WIKTIONARY_UPSTREAM:-$root/plugins/upstream/wiktionary}"
dumps="${WIKTIONARY_DUMPS:-https://dumps.wikimedia.org/enwiktionary}"
licence_text="$root/server/tools/wiktionary/templates/CC-BY-SA-4.0.txt"

usage() {
  echo "usage: scripts/fetch-wiktionary-pitch.sh [dest]" >&2
  echo "       scripts/fetch-wiktionary-pitch.sh --pin <YYYYMMDD> --licence-checked <YYYY-MM-DD> [--repin]" >&2
  exit 2
}

mode=build day="" checked="" repin=0 dest=""
while [ $# -gt 0 ]; do
  case "$1" in
    --pin) mode=pin; [ $# -ge 2 ] || usage; day="$2"; shift 2 ;;
    --licence-checked) [ $# -ge 2 ] || usage; checked="$2"; shift 2 ;;
    --repin) repin=1; shift ;;
    -*) usage ;;
    *) [ -z "$dest" ] || usage; dest="$1"; shift ;;
  esac
done
date_re='^[0-9]{4}-[0-9]{2}-[0-9]{2}$'
if [ "$mode" = pin ]; then
  [[ "$day" =~ ^[0-9]{8}$ ]] && [[ "$checked" =~ $date_re ]] && [ -z "$dest" ] || usage
else
  [ -z "$checked" ] && [ "$repin" = 0 ] || usage
fi

# The pin's fields, one per line: dump date, url, sha1, sha256, licence check date, statement.
fields="$(node -e '
const p = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
const d = p.dump || {};
const s = String((p.licence || {}).statement || "").replace(/\s+/g, " ").trim();
console.log([d.date || "", d.url || "", d.sha1 || "", d.sha256 || "", (p.licence || {}).checked || "", s].join("\n"));
' "$pin")"
{ read -r dump_date; read -r url; read -r sha1; read -r sha256; read -r licence_checked; read -r statement; } <<<"$fields"

if [ -z "$statement" ] || [[ "${statement,,}" == "to fill"* ]]; then
  echo "fetch-wiktionary-pitch: licence.statement in $pin is a placeholder: read https://dumps.wikimedia.org/legal.html and Wiktionary's licensing page and record what they state first" >&2
  exit 1
fi

. "$root/scripts/pack-lib.sh"
mkdir -p "$upstream"

if [ "$mode" = pin ]; then
  if [ -n "$sha256" ] && [ "$repin" = 0 ]; then
    echo "fetch-wiktionary-pitch: $pin already pinned the dump of $dump_date (SHA-256 $sha256); pass --repin to replace it" >&2
    exit 1
  fi
  name="enwiktionary-$day-pages-articles.xml.bz2"
  file="$upstream/$name"
  if [ ! -f "$file" ]; then
    fetch "$dumps/$day/$name" "$file.part"
    mv "$file.part" "$file"
  fi
  sums="$upstream/enwiktionary-$day-sha1sums.txt"
  fetch "$dumps/$day/enwiktionary-$day-sha1sums.txt" "$sums.part"
  mv "$sums.part" "$sums"
  published="$(awk -v name="$name" '{ f = $2; sub(/^\*/, "", f); if (f == name) print $1 }' "$sums")"
  if [[ ! "$published" =~ ^[0-9a-f]{40}$ ]]; then
    echo "fetch-wiktionary-pitch: $sums has no SHA-1 for $name; refusing" >&2
    exit 1
  fi
  actual1="$(sha1sum "$file" | cut -d' ' -f1)"
  if [ "$actual1" != "$published" ]; then
    echo "fetch-wiktionary-pitch: $file has SHA-1 $actual1, Wikimedia publishes $published; refusing (delete it to download again)" >&2
    exit 1
  fi
  actual256="$(sha256sum "$file" | cut -d' ' -f1)"
  node -e '
const fs = require("fs");
const [file, date, url, sha1, sha256, checked] = process.argv.slice(1);
const p = JSON.parse(fs.readFileSync(file, "utf8"));
p.licence = { ...p.licence, checked };
p.dump = { ...p.dump, date, url, sha1, sha256 };
// Two-space indent; an array of plain values on one line when it fits, as in the shipped file.
const value = String.raw`(?:"(?:[^"\\\n]|\\.)*"|-?[0-9][0-9.eE+-]*|true|false|null)`;
const array = new RegExp(String.raw`\[\n\s*(${value}(?:,\n\s*${value})*)\n\s*\]`, "g");
const text = JSON.stringify(p, null, 2).replace(array, (all, items) => {
  const one = "[" + items.split(/,\n\s*/).join(", ") + "]";
  return one.length <= 80 ? one : all;
});
fs.writeFileSync(file + ".tmp", text + "\n");
fs.renameSync(file + ".tmp", file);
' "$pin" "${day:0:4}-${day:4:2}-${day:6:2}" "https://dumps.wikimedia.org/enwiktionary/$day/$name" "$actual1" "$actual256" "$checked"
  echo "fetch-wiktionary-pitch: pinned the dump of ${day:0:4}-${day:4:2}-${day:6:2} in $pin (SHA-1 $actual1, SHA-256 $actual256)"
  exit 0
fi

dest="${dest:-$root/plugins/data}"
if [[ ! "$url" =~ ^https://dumps\.wikimedia\.org/enwiktionary/[0-9]{8}/enwiktionary-[0-9]{8}-pages-articles\.xml\.bz2$ ]] || [[ ! "$sha1" =~ ^[0-9a-f]{40}$ ]] || [[ ! "$sha256" =~ ^[0-9a-f]{64}$ ]] || [[ ! "$dump_date" =~ $date_re ]] || [[ ! "$licence_checked" =~ $date_re ]]; then
  echo "fetch-wiktionary-pitch: the dump is not pinned in $pin; run scripts/fetch-wiktionary-pitch.sh --pin <YYYYMMDD> --licence-checked <YYYY-MM-DD>" >&2
  exit 1
fi

name="$(basename "$url")"
file="$upstream/$name"
mkdir -p "$dest"
if [ ! -f "$file" ]; then
  fetch "$dumps/$(basename "$(dirname "$url")")/$name" "$file.part"
  mv "$file.part" "$file"
fi
actual="$(sha256sum "$file" | cut -d' ' -f1)"
if [ "$actual" != "$sha256" ]; then
  echo "fetch-wiktionary-pitch: $file has SHA-256 $actual, pinned $sha256; refusing (delete it to download again, or re-pin a new dump)" >&2
  exit 1
fi

dir="$dest/wiktionary-pitch"
stage="$(mktemp -d "$dest/.wiktionary-pitch.XXXXXX")"
chmod 755 "$stage"
trap 'rm -rf "$stage"' EXIT

summary="$(bzip2 -dc "$file" | node "$root/scripts/prepare-wiktionary-pitch.mjs" - "$dump_date" "$stage/pitch.tsv.gz")"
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
  attribution: "Wiktionary contributors (https://en.wiktionary.org), Japanese entries; from the Wikimedia dump of " + date + " (https://dumps.wikimedia.org/enwiktionary/)",
  notice: "Japanese pitch accents (the Tokyo accent of the ja-pron template) from the Japanese entries of [Wiktionary](https://en.wiktionary.org), written by Wiktionary contributors and shared under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). They were read from the [Wikimedia dump](https://dumps.wikimedia.org/enwiktionary/) of " + date + ". Each word’s Wiktionary page lists its authors in the page history. This derived data is shared under the same licence (ShareAlike).\n\nqinqin read only the accent numbers, with a program, and the result may contain errors. Where UniDic accent types has a reading, UniDic’s accent is shown; this pack fills the readings UniDic lacks."
};
process.stdout.write(JSON.stringify(m, null, 2) + "\n");
' "$dump_date" >"$stage/manifest.json"

cat >"$stage/ATTRIBUTION.md" <<MD
# Wiktionary pitch accents

Japanese pitch accents for the entry page and cards, from the Japanese
entries of English Wiktionary (https://en.wiktionary.org), written by
Wiktionary contributors. Each word's Wiktionary page,
https://en.wiktionary.org/wiki/<word>#Japanese, lists its authors in the
page history.

- Source: Wikimedia's dump of English Wiktionary of $dump_date
  (https://dumps.wikimedia.org/enwiktionary/), the file $url,
  SHA-1 $sha1 (as Wikimedia publishes it), SHA-256 $sha256.
- Licence check: read on $licence_checked: $statement
- Licence: Wiktionary's text is CC BY-SA 4.0
  (https://creativecommons.org/licenses/by-sa/4.0/) and GFDL; this pack uses
  CC BY-SA 4.0 (its legal code is LICENSE) and is shared under the same
  licence (ShareAlike): anything made from it must be shared under CC BY-SA
  4.0 with this attribution.
- Changes: scripts/prepare-wiktionary-pitch.mjs took, for every page with a
  Japanese section, only the Tokyo accents its ja-pron templates state (the
  acc= values, as the number of the mora before the fall; 0: no fall), and
  left out the accents of other places, compound and phrase accents and
  malformed values. Nothing else of Wiktionary is in this pack. $summary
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
