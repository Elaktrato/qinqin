# #451 — Japanese pitch-accent pack from Wiktionary (`wiktionary-pitch`) (2026-12-06)

Issue #451. Owner decision (2026-12-06): "We can go and build a wiktionary pitch pack." It follows up #182's Local
follow-up ("a pitch pack from a pinned Wiktionary dump"); #182 (`docs/superpowers/plans/2026-12-04-182-pitch-accent.md`)
holds the pack type, the format (`docs/contracts/pitch/`, contract 128) and the bundled `unidic-pitch`. Branch
`feat/wiktionary-pitch` from `feature/v0.11.0`; it ships after v0.11.0 (release notes in `docs/releases/NEXT.md`).

## Inputs read

- #182's plan (licence table, Rulings 3, 6, 9), the pitch contract README, `scripts/fetch-unidic-pitch.sh` and
  `scripts/prepare-unidic-pitch.mjs` (pinned download, SHA-256, reproducible gzip, licence file, `UPSTREAM.sha256`).
- `server/tools/wiktionary` (#202: `pin.json`, the `pin` step that downloads a kaikki.org extract into the git-ignored
  `/plugins/upstream/wiktionary/` and records its SHA-256 and extract date and the owner's licence check; the CC BY-SA
  4.0 legal code in `templates/`, the attribution and notice wording of `han-origins-wiktionary`).
- `docs/sources.md` (Wiktionary and Kanjium entries, the rule "Only CC BY-SA 4.0 or more permissive data with clear
  notices is bundled"), `docs/wiki/Data-and-licences.md`, `scripts/check-sources.mjs` (`GENERATED_PACKS` tied to the
  tools' pins), `server/cmd/qinqin/seed_notice_test.go`, `internal/pitch/store.go` (`Lookup`), the web
  `PitchAccentLine.svelte` (one credit per source pack shown under the lines) and the Sources page's pitch section.
- wiktextract's English-edition pronunciation code (`src/wiktextract/extractor/en/pronunciation.py`, read from
  raw.githubusercontent.com on 2026-12-06): it has no `ja-pron` handler; it keeps a Japanese Tokyo line
  `(Tokyo) ねꜜこ [nékò] (Atamadaka – [1])` only as the kana before the bracket, `{"other": "ねꜜこ"}` (regex
  `\(Tokyo\) +([^ ]+) +\[`; field `ipa` instead of `other` if the line also says "IPA"). The accent number and kind
  after the bracket are not kept, and template arguments (`acc=`) are not exposed for pronunciation templates.

## Network

kaikki.org is blocked from this environment (proxy 403, "no rule or network setting allows this host");
en.wiktionary.org is unreachable too. The real extract could not be downloaded or sampled, so the field shape comes
from wiktextract's code, not from the file. The extractor is built and tested against a hand-made fixture
(`scripts/testdata/kaikki-Japanese-pitch.jsonl`); no pack is committed (Local follow-up).

## What

1. `scripts/prepare-wiktionary-pitch.mjs`: kaikki.org Japanese JSONL → `pitch.tsv.gz` (format `pitch-tsv`), reproducible,
   with counts; unit tests on the fixture, written first.
2. `scripts/fetch-wiktionary-pitch.sh`: refuses an unpinned extract (`server/tools/wiktionary/pin.json`, extract
   `Japanese`, packs `["wiktionary-pitch"]`), downloads it if missing, checks its SHA-256, runs the extractor and
   writes the pack into `plugins/data/wiktionary-pitch` (manifest version = extract date, `LICENSE` = the CC BY-SA 4.0
   legal code, `ATTRIBUTION.md`).
3. Licence and credit: `docs/sources.md`, `docs/wiki/Data-and-licences.md`, the manifest notice (the Sources page
   credit), `check-sources` (`GENERATED_PACKS`) and the seed notice test agree.
4. Precedence with `unidic-pitch`: Go tests (store) for the combination.
5. `qinqin seed`: installs every pack under `plugins/data`, so the generated pack is installed like `unidic-pitch`
   with no code change; a seed test proves a `wiktionary-pitch` pack beside `unidic-pitch` imports.

## Tasks

1. Plan (this file).
2. Extractor tests (red), extractor, fixture.
3. Pin entry, fetch script, check-sources and seed-notice rules (tests first).
4. Combination tests (Go store) and seed test.
5. Docs: sources.md, wiki, NEXT.md; execution record; gates.

## Rulings

1. Ruling: build the pack despite #182's note that many `acc=` values cite NHK, Daijirin and Shin Meikai (`acc_ref`)
   — the owner decided on 2026-12-06 to build it; an accent number is a fact about the word that Wiktionary's
   contributors state and publish under CC BY-SA 4.0, and the pack takes only that number, never a dictionary's text,
   layout or selection — cost if wrong: the pack is removed (one directory, one pin entry); nothing else depends on it.
2. Ruling: the extractor reads the Tokyo accent as wiktextract writes it — a `sounds` item whose `other` (or `ipa`)
   is kana only, with at most one downstep mark ꜜ (U+A71C); the downstep is the number of morae before ꜜ, no ꜜ is
   heiban (0) — that is the only place the kaikki.org extract carries `ja-pron`'s accent (the `acc=` number itself is
   not exported); wiktextract writes plain kana into `other` only from the Tokyo line (its other `other` values are
   bracketed IPA), so a kana-only value is an accent statement — cost if wrong: if the real file differs (e.g. the
   heiban line is written differently), heiban words are missed or mis-read; the counts the extractor prints show it,
   and the owner checks them on the first real run (Local follow-up).
3. Ruling: a value with ꜜ that is not well formed (two marks, a mark first, a mark before a small kana that joins the
   mora before it, any non-kana character) is dropped and counted by reason; kana-like values without ꜜ that hold
   other characters are counted as "not an accent" — never a guessed accent — cost if wrong: a few accents lost,
   visible in the counts.
4. Ruling: the term is the entry's `word`, the reading the kana of the Tokyo line (as written; the server matches
   readings by key, katakana = hiragana); no part-of-speech tags; one (term, reading) from several entries or lines
   keeps its downsteps in first-seen order (exact repeats dropped, at most 16); rows sorted by reading then term;
   gzip with no timestamp — the same rules as `unidic-pitch`, so the same extract gives the same bytes — cost if
   wrong: none.
5. Ruling: the pack is a **generated** pack (`GENERATED_PACKS`, pin entry `Japanese` in
   `server/tools/wiktionary/pin.json`), not a committed file with its own SHA in the script — the existing pin step
   already downloads kaikki.org extracts, records SHA-256, extract date and the owner's licence check, and
   check-sources ties a generated pack to its pin (absent while unpinned, version = extract date once pinned) — cost if
   wrong: the pin step pins both extracts by default (`--extract Japanese` pins one).
6. Ruling: precedence follows #182 Ruling 9 unchanged — per reading, the first pack by pack id with a matching row
   wins, whole; `unidic-pitch` sorts before `wiktionary-pitch`, so UniDic is used first and Wiktionary fills readings
   UniDic lacks; when both have the reading and disagree, UniDic's accents are shown with UniDic's credit, and
   Wiktionary's are not shown for that reading (never mixed: one credit per reading). The entry page and cards
   (`PitchAccentLine`) list each source pack once under the lines, so an entry with one reading from each shows both
   credits. No contract or API change — UniDic is the consortium's own annotation of one consistent standard; the
   Wiktionary pack adds coverage (loanwords, compounds), not a second opinion — cost if wrong: a learner never sees a
   Wiktionary accent that disagrees with UniDic; showing both would need a contract change (later issue).
7. Ruling: no pack is committed from this environment — kaikki.org is blocked here; a pack built from a hand-made
   fixture would be a fabricated pack — cost if wrong: none; the owner runs two commands (Local follow-up).

## Local follow-up

- On a machine that can reach kaikki.org: read kaikki.org's pages and Wiktionary's licensing page, write what they
  state into `pin.json`'s `licence.statement`, then from `server/`
  `go run ./tools/wiktionary pin --licence-checked YYYY-MM-DD --extract Japanese`, then
  `scripts/fetch-wiktionary-pitch.sh`; check the printed counts (Ruling 2: taken, heiban share, dropped by reason)
  against a few entries on Wiktionary, then commit `pin.json` and `plugins/data/wiktionary-pitch`. Update the row
  count in `docs/sources.md`. Before that, check the real extract's `sounds` shape on a sample (e.g. 猫: expect
  `{"other": "ねꜜこ"}`; さくら/桜: `{"other": "さくら"}`).

## Execution record

- Tasks 1–5 done, one commit each; `origin/develop` (73dc2634, v0.11.0) merged in before the gates.
- Test-first: the extractor tests (`scripts/prepare-wiktionary-pitch.test.mjs`) were seen failing (no module), the
  check-sources rule (`wiktionary-pitch` in `GENERATED_PACKS`, its own build hint) and the shipped-pin test
  (`server/tools/wiktionary`, the `Japanese` extract) were seen failing before the change. The combination test
  (`internal/pitch` `TestUniDicFirstWiktionaryFillsTheGaps`) passed when written: it pins #182's existing rule (Ruling
  6), no code changed. The fetch-script tests were written with the script.
- Fixture run: 18 lines, 16 Japanese entries, 19 accent values, 14 taken, 5 dropped (marks 1, mark-first 1,
  mark-in-mora 1, not-kana 1, term 1), 11 rows; the same gzip bytes twice.
- Checked by hand (not committed): the pack the fetch script builds from the fixture, together with the bundled
  `unidic-pitch`, installed by `go run ./cmd/qinqin seed --data <scratch> --packs <scratch>`: both packs registered
  (`wiktionary-pitch` 11 rows, version = extract date, licence CC BY-SA 4.0).
- Not verified: the real kaikki.org extract (blocked here), so neither the real counts nor the real `sounds` shape;
  no pack committed (Ruling 7, Local follow-up).
- No contract, API, web or i18n change.

## Amendment (2026-12-13)

**Finding.** The owner checked the real kaikki.org Japanese extract (extract of 2026-10-30) on 2026-12-13: all
66,370 Tokyo readings are plain kana with no downstep mark ꜜ (猫 → `{"other": "ねこ"}`), so Ruling 2 read every row
as heiban 0. The accent number is only in the wikitext: `{{ja-pron|ねこ|acc=1|acc_ref=…}}` on 猫,
`{{ja-pron|はし|acc=1|…}}` on 箸. kaikki.org also marks that per-language file "DEPRECATED, will be removed".

**Rulings** (owner, 2026-12-13; they replace Rulings 2, 3 and 5 and the Local follow-up):

8. Ruling: read the accents straight from Wikimedia's dump of English Wiktionary
   (`enwiktionary-<YYYYMMDD>-pages-articles.xml.bz2`, https://dumps.wikimedia.org/enwiktionary/), not from kaikki.org.
   The pack credits "Wiktionary contributors" and the dump; kaikki.org and wiktextract leave its notice,
   `ATTRIBUTION.md` and TSV header — cost if wrong: none; the dump is Wiktionary's own text.
9. Ruling: the pack has its own pin, `scripts/wiktionary-pitch.pin.json` (dump date, URL, SHA-1 as Wikimedia
   publishes it in `enwiktionary-<YYYYMMDD>-sha1sums.txt`, SHA-256 computed locally, licence check). The `Japanese`
   extract leaves `server/tools/wiktionary/pin.json`. `scripts/fetch-wiktionary-pitch.sh --pin <YYYYMMDD>
   --licence-checked <YYYY-MM-DD>` writes it, refuses a dump whose SHA-1 is not the published one, and never replaces
   a pinned dump without `--repin`. `check-sources` and the seed notice test tie the pack to this pin (pinned when
   SHA-256 and date are set; version = dump date) — cost if wrong: none.
10. Ruling: `scripts/prepare-wiktionary-pitch.mjs` streams the XML (constant memory but for the result), takes pages
    of namespace 0 that are no redirect, only their `==Japanese==` section without HTML comments, and every
    `{{ja-pron}}` there, split on top-level `|`. It follows Module:ja-pron (read 2026-12-13): readings are the
    positional params (no `<resp:…>`, dots or spaces), or the title; accent N (`accN`/`accentN`) belongs to reading
    N or the last one; an `accN_loc` whose display text (`{{w|X|Y}}` and `[[X|Y]]` read as Y) is not exactly Tokyo,
    Tōkyō, Tokyo dialect, Tōkyō dialect or 東京 drops it (`not-tokyo`); refs and comments are no part of a value; `h` 0, `a` 1, `o` the last mora,
    digits the number (`past-end` past the last mora); compound and phrase values (kana, `+`, `>>`, spaces, `p`)
    are `complex`, anything else `bad-value`; a reading that is not kana or starts with a small kana is `not-kana`;
    a `{{ja-pron` that is never closed is counted (`unclosed`) and the search goes on after it. Template names match
    as in MediaWiki (`{{Ja-pron}}`); refs, nowiki and comments are skipped when looking for `}}` and `|`.
    Term checks, merging, sorting and the gzip stay as in Ruling 4 — cost if wrong: some accents lost or dropped,
    visible in the counts the script prints.

**Local follow-up (replaces the one above).** On a machine that can reach dumps.wikimedia.org: read
https://dumps.wikimedia.org/legal.html and https://en.wiktionary.org/wiki/Wiktionary:Copyrights, write what they state
into the pin's `licence.statement`, then `scripts/fetch-wiktionary-pitch.sh --pin <YYYYMMDD> --licence-checked
<YYYY-MM-DD>` and `scripts/fetch-wiktionary-pitch.sh`. Check the printed counts and a few words (猫 ねこ 1, 箸 はし 1,
橋 はし 2) against Wiktionary, then commit the pin and `plugins/data/wiktionary-pitch`, and update the row count in
`docs/sources.md`.

**Execution (2026-12-13).** Tests first: the extractor and fetch-script tests (`scripts/prepare-wiktionary-pitch.test.mjs`,
new fixture `scripts/testdata/enwiktionary-ja-pron-sample.xml`), the check-sources rule for the new pin, the shipped
`server/tools/wiktionary` pin test and the seed notice test were seen failing before the change. Fixture run: 23
pages, 20 Japanese pages, 23 ja-pron templates, 28 accent values, 21 taken, 16 rows; dropped not-tokyo 1, not-kana
2, complex 1, bad-value 1, past-end 1, term 1, unclosed 0; the same bytes on a rebuild. A 500 MB synthetic stream ran at about
100 MB/s in about 140 MB of memory. Not run on the real dump (the owner runs it).
An independent review of the first three commits found five gaps, fixed test-first the same day: a substring match
took `{{w|Tokyo-type accent|Tokyo-type}} (Nagoya)` as Tokyo; the heading pre-check ran on the escaped text, so a
comment after `==Japanese==` hid the section; `}}` inside a ref ended a template and an unclosed template stopped the
search; `{{Ja-pron}}` was not found; `acc=1<ref name="a"/>` counted as `complex`.

**Pin and build (2026-12-13).** The owner pinned the dump of 2026-12-01 (`scripts/wiktionary-pitch.pin.json`: SHA-1
`51545c48a07908584b91a9fafffacb25355f0440` as Wikimedia publishes it, SHA-256 `beceef25e518abf8f5df86368da2523cc10d060e545c7fb9efdd7878769b9921`, licence
checked 2026-12-13) and built the pack twice: the same bytes both times. Counts: 12,495,713 pages read, 178,702
Japanese pages, 65,427 ja-pron templates, 55,135 accent values, 54,280 taken, 47,515 rows; dropped: complex 723,
not-tokyo 132, nothing else. The pack (`plugins/data/wiktionary-pitch`) is 404 KB (`pitch.tsv.gz` 379,794 bytes) and
is committed with the pin. The shipped-pin test of `scripts/prepare-wiktionary-pitch.test.mjs` now checks the same
rule as the Go tests (pinned: filled statement, valid date, URL, SHA-1 and SHA-256, pack at the dump date), and the
fetch-script tests start from their own pin.
