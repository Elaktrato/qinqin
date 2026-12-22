# Russian plan: dictionary, stress, forms, Cyrillic, starter course and ready-made decks (2026-12-20)

It plans **Russian as a full study language**: the data packs, stress as Russian's reading,
lemmatising, the word page and cards, learning Cyrillic, the starter course (Starter mode set, course, grammar
lessons), frequency and level lists, ready-made decks, sentences, audio and fonts. It starts from issue **#705**
and the owner's decisions of 2026-12-20. Merging, tagging, publishing data releases and pinning stay the owner's.

Read against `origin/develop` at `f00b05107` (after #704, the German tables). The German work (#694, #697, #698,
#702, #703, #704) is the template: it is the only space-separated language with the full data bundle, and most
Russian gaps are the places where that work hard-codes `de`.

## 1. Goal and owner decisions so far

**Goal.** Someone who has never seen Cyrillic can make a Russian workspace with English or German meanings, learn
the alphabet in the scripts trainer, follow a reviewed course from the first letter to about B1, read real Russian
in the Reader with stress marks and lemma lookups, and study from ready-made decks (Starter words, levels, Top
500/1000/2000, course units), all from data whose licences are recorded.

Owner decisions (2026-12-20):

1. Russian is a study language (#705).
2. **OpenCorpora (CC BY-SA 3.0) is accepted, and CC BY-SA 3.0 data is accepted in general** (PR #706, open).
   Unclear-licence data is never bundled.
3. **German meanings are first-class**, not a later add-on. Sources: OpenRussian's German translations (main),
   German Wiktionary to fill gaps. FreeDict deu-rus/rus-deu only if its licence is clear (not planned on).
   dict.cc and PONS are not usable.
4. **Every dictionary pack covers exactly one language pair** (ru→en, ru→de). No pack carries meanings in two
   languages.
5. **Shared data goes in its own language-only packs.** Stress, word forms, grammar tags, levels and frequency go
   in packs that no meaning pack repeats; the meaning packs carry only their one pair's meanings.
6. **Everything learners see in Russian is reviewed by subagents acting as native Russian teachers** (two teachers
   and an adjudicator per item, notes in a `REVIEW.md`, `humanReviewed: false`). Interface strings keep the
   en/de/ja reviewer rule.
7. Tie-breakers: licensing first, then the best UX; calmer/simpler screens; more private/secure for accounts and data.

## 2. What exists and what Russian lacks (survey)

| Area | Where | State for `ru` | Gap |
|---|---|---|---|
| Language profile | `server/internal/lang/profile.go:60`, web `apps/web/src/lib/languages/profiles.ts`, fixture `docs/contracts/languages/profiles.json` | `ru`: ScriptOther, `Readings: []`, spaces, `plainKinds`, decks+levels, `cyrillic` | No reading type. Needs `Readings: ["stress"]` (not a romanisation, so `isReadingShown` always shows it unless the Reader mode hides it) |
| Hard-coded `de` places (web) | `features/reader/uploadLanguage.ts:7`, `features/reader/wordsPanel.ts:25`, `features/practice/applies.ts:15,35`, `aids/genders.ts:37`, `languages/index.ts:14,40` (FlagKind), `languages/typedSpelling.ts:12`, `offline/spellings.ts:96`, `features/journal/languages.ts` | German only | Each needs a Russian branch or a profile flag (better: profile fields, so a third inflected language costs nothing) |
| Hard-coded `de` places (server) | `internal/library/sources/gutenberg/gutenberg.go:135`, `internal/lang/script.go:13` | German only | Gutenberg: add `ru`. `script.go` is Latin-only, correct for ru |
| Search | `lexicon.Store.Search`, offline device search, fixture `offline/search.json` (#702) | Case folding and prefix search apply to any alphabetic language | Russian folding: ignore U+0301 stress marks, ё ↔ е (query `еще` finds `ещё`) |
| Typed answers | `languages/typedSpelling.ts`, reverse/cloze/dictation | German ae/oe/ue/ss | Russian: ignore stress marks, accept е for ё (shown corrected), no Latin transliteration as an answer |
| Lemmatising | `server/internal/lemma`, `lang.Deinflector` in `internal/lookup/lookup.go:199`, `plugins/data/ja-lemma`, `de-lemma` (suffix rules; irregular forms as dictionary entries, `server/tools/germanpacks/wikt.go`) | Nothing | Suffix rules do not work for Russian (stress shifts, alternations, suppletion: шёл/идти, лучше/хороший). Needs a **form index** pack (form → lemma + tags) and a Deinflector that reads it |
| Reader readings | `features/reader/displaySettings.ts` (`readings: never/always/smart`, ruby over words, `rubyScale`) | Ruby only | Russian stress is **in the word** (combining acute U+0301), not ruby. The same three modes, rendered inline; `smart` hides it on known words |
| Inflection tables | `docs/contracts/inflection/` (German cases, tenses, persons), web `lib/entry/inflection.ts`, `server/tools/germanpacks/tables.go` | German shape only | Russian: six cases (+ animacy note on accusative), adjective declension by gender/plural, short forms, comparative; verbs: present/future by person, past by gender/number, imperative sg/pl, participles, aspect |
| Gender aids, drills | `aids/genders.ts`, `features/practice/applies.ts` (`articles`), der/die/das drill (#703), case colours (#704, #429) | German only | Russian m/f/n (+ common gender), animacy, aspect pairs, case colours |
| Dictionary packs | `docs/wiki/Data-pack-format.md`: `json` dictionary with `attrs`; `glosses-json` adds one `short` sense to an existing word by form + reading; `glossLanguage` | — | One-pair meaning packs that attach to language-only word entries need `glosses-json` to carry **several senses** and a `glossLanguage`, and the importer/lookup must accept an entry whose senses come only from other packs (see R2) |
| Remote packs | `plugins/data/remote-packs.tsv` (#421), `server/tools/datapacks`, `.github/workflows/data-release.yml`, seed choice `server/internal/seedchoice` (`language`, `gloss` columns, #696) | — | New `ru` rows; `gloss` column `-`/`de` per pack |
| Pack builders | `server/tools/germanpacks` (kaikki.org extract reader `wikt.go`, FrequencyWords `freq.go`, Tatoeba `tatoeba.go`, tables), workflow `.github/workflows/german-packs.yml` (label-triggered, artifacts, pin lines in the summary); `server/tools/wiktionary`; `scripts/prepare-wiktionary-pitch.mjs` (#558 dump reader) | — | A `server/tools/russianpacks` tool and a `russian-packs` workflow on the same pattern |
| Writing-system trainer | `apps/web/src/lib/features/scripts/` (modes recognise/recall/read/type/write; `data/cyrillic.json`: 33 letters with ЙЦУКЕН keys, 22 words with English glosses, CC BY 4.0) | Print letters only | Italic and handwritten (cursive) forms, stress and vowel reduction in reading, hard/soft signs, phonetic-keyboard hint, German glosses. No write mode (no licensed stroke data) |
| Starter mode | `server/internal/starter/sets/starter-{zh,ja}.json`, `REVIEW.md`, pictures by images packs (`images-openmoji`, `images-mulberry`) | None | `starter-ru.json`, ≈150 words, teacher-reviewed |
| Courses | `server/internal/courses` (fill from a level list + topics + grammar; `Scripts` on units; zh/ja specifics in `course.go:492,569`, `fill.go:543`), `plugins/data/{zh,ja}-course` (titles `{"en": …}` only) | None | `ru-course` with a Cyrillic start section; topic labels `server/internal/topics/labels/ru.json`; a Russian level-word list to fill from |
| Grammar lessons | `zh-grammar`, `ja-grammar`, `de-grammar-hr` (built from `authored/` by `scripts/build-grammar-pack.mjs`, six teacher-review rounds) | None | `ru-grammar` (English explanations) |
| Frequency, starter decks | `docs/sources.md` "Frequency data"; Top 500/1000/2000 are computed from the first frequency pack (`freq/top.go`, `flashcards/decks/starterDecks.ts`) | None | `ru-frequency` gives the Top decks for free |
| Level decks | `flashcards/decks/systemDecks.ts`, `ReadyDecks.svelte` (level decks of installed `levels` packs) | None | `ru-levels` gives level decks for free |
| Shared decks (v0.10.0) | `server/internal/shareddecks` (word lists with a licence) | — | No bundled/featured-deck mechanism exists; see R17 |
| Sentences | Tatoeba packs per pair (`de-sentences-tatoeba-hr`) | None | `ru-sentences-tatoeba-en`, `ru-sentences-tatoeba-de` |
| Audio | `commons-audio-zh/ja` local-only (Lingua Libre) | None | `commons-audio-ru`, local-only |
| Natural voice | Kokoro ja/zh in `speech-engine/`; Piper rejected for zh/ja (`docs/sources.md:1103`) | None | Kokoro has no Russian; Piper needs an espeak-ng (GPL-3.0) phonemiser and per-voice dataset licences. Device voice only in this run (ruling 7.9) |
| Fonts | Figtree (interface), `atkinson-hyperlegible`, `opendyslexic` reading packs | **Checked today with fontTools: Figtree and Atkinson Hyperlegible 1.006 have no Cyrillic** (no Ж, no ё; they have U+0301). OpenDyslexic has Cyrillic | Russian text falls back to the device font; needs a Cyrillic face (R12) |
| Interface languages | `apps/web/src/lib/i18n/messages/{en,de,es,hr,ja,zh-Hans}` | No `ru` | Open question Q4 |

## 3. Sources and reachability

Tested today from the cloud session (`curl`, 15 s): **openrussian.org, opencorpora.org, dumps.wikimedia.org,
downloads.tatoeba.org, kaikki.org, huggingface.co, freedict.org, commons.wikimedia.org: blocked** (proxy 403).
**raw.githubusercontent.com and `git clone` of github.com: reachable.** GitHub Actions runners reach all of them
(the german-packs workflow downloads kaikki.org and Tatoeba).

| Source | Use | Licence (as read) | Reach |
|---|---|---|---|
| **OpenRussian data**, `github.com/Badestrand/russian-dictionary` @ `50e210c` (export of 2020-09-02; `nouns.csv` 26,982, `verbs.csv` 14,871, `adjectives.csv` 11,941, `others.csv` 5,031 rows) | Main dictionary: stressed headword (`'` after the stressed vowel; ё kept), gender, animacy, sg/pl-only, aspect + partner (13,932 verbs), full declension/conjugation with stress, short forms, comparative; `translations_en`, `translations_de` | **CC BY-SA 4.0** (repo `LICENSE`, README "You can use the data quite freely") | **Cloud** (git clone, pinned by commit) |
| Coverage measured today | — | — | German meanings missing for only 78 nouns and 81 verbs; **English missing for 5,122 nouns and 2,432 verbs**. German is the stronger pair here; English needs the Wiktionary fill-in |
| OpenRussian live database (TogetherDB `russian3`, linked from the README) | Newer data, **frequency rank and A1–C2 levels** (not in the GitHub export), Tatoeba sentence links | Same README/licence; the export button is interactive | **Owner local** (Q1) |
| **OpenCorpora** dictionary (`dict.opcorpora.xml`) | Form index: ≈400k lemmas, ≈5M forms with grammemes | CC BY-SA 3.0 (accepted) | Actions / local |
| **English Wiktionary** via kaikki.org (`kaikki.org/dictionary/Russian/`, wiktextract JSONL) | ru→en fill-in: senses, stressed head, declension/conjugation, aspect pairs | CC BY-SA 4.0 / GFDL | Actions / local |
| **German Wiktionary** via kaikki.org (`kaikki.org/dewiktionary/Russisch/`) | ru→de fill-in: German meanings, stress, tables | CC BY-SA 4.0 / GFDL | Actions / local (the germanpacks reader already reads the dewiktionary format) |
| Wikimedia dumps (#558 reader `scripts/prepare-wiktionary-pitch.mjs`, `server/tools/wiktionary`) | Fallback if kaikki.org lacks a field | CC BY-SA 4.0 / GFDL | Local |
| **FrequencyWords** `hermitdave/FrequencyWords` @ `525f9b5`, `content/2018/ru/ru_full.txt` (28,999,417 bytes) | `ru-frequency` (OpenSubtitles 2018) | README: "CC-by-sa-4.0 for content" (read today via raw GitHub) | **Cloud** |
| **Tatoeba** per-language exports (`rus`, `eng`, `deu`, links) | Two sentence packs (one per pair) | CC BY 2.0 FR | Actions / local |
| **Lingua Libre / Commons** | Word recordings, per-file licence | Per file | Local only, never bundled |
| FreeDict deu-rus / rus-deu | — | Not checked (blocked); not planned on | Local check only (Appendix A.4) |
| Not usable | Zaliznyak (copyright), Multitran, ABBYY Lingvo, dict.cc, PONS (proprietary); **TORFL/ТРКИ official lexical minimums** (published books, copyrighted); RNC frequency dictionary and Sharoff's lists (unclear licence); Silero TTS (CC BY-NC-SA) | — | — |

## 4. Rules

- **Licensing first.** Every pack records its licence from the source's own page or file at pin time, in its
  `manifest.json`, `LICENSE`, `ATTRIBUTION.md`, `docs/sources.md` and `LICENSING.md`, and `node
  scripts/check-sources.mjs` checks it. Unclear-licence data is never bundled; local-only data never leaves the
  owner's machine. CC BY-SA 3.0 is accepted (#706); every derived pack keeps its upstream's share-alike licence.
- **One language pair per dictionary pack.** A meaning pack holds the meanings of exactly one pair (`ru→en` or
  `ru→de`) and nothing else. Sentence packs follow the same rule (one translation language per pack).
- **Shared data in language-only packs** (ruling 7.1). Stressed headwords, part of speech, gender, animacy, aspect
  and partner, inflection tables, the form index, levels and frequency live in `ru-*` packs with `gloss` `-` and no
  meanings. No meaning pack repeats them.
- **Native-teacher review.** Everything a learner sees in Russian that the project writes, chooses or edits is
  reviewed by subagents acting as native Russian teachers before it merges: the course, the starter set, grammar
  lessons, Cyrillic trainer content, ready-made deck selections, stress marks the project adds or corrects, glosses
  the project writes or corrects, and the example sentences chosen for project content. The process copies
  `server/internal/starter/sets/REVIEW.md` and `plugins/data/ja-course/REVIEW.md`:
  - two teachers, independently (`claude -p --effort high`, no tools), with the whole item:
    - `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ (Russian as a foreign
      language) to adults, ТРКИ elementary to first level (A1–B1), strict about stress, ё and natural register;
    - `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian
      to German- and English-speaking adults and writes graded readers; checks the German and English glosses
      and false friends as well as the Russian;
  - `ru-adjudicator`: the head of an РКИ department, sees both reviews and the builder's hard facts (what the
    fill cannot move, licence limits) and decides every point;
  - the builder applies the decisions, re-runs the checks, and records rounds, changes and "not applied, and
    why" in the item's `REVIEW.md`; `humanReviewed` stays `false`, and the attribution and manifest notice say
    "reviewed by agents acting as native-speaker teachers, not yet by a person";
  - review rounds repeat until the adjudicator has no blocking point (the German lessons took six).
  Interface strings are not covered by this rule: they keep the en/de/ja reviewer rule (`docs/wiki/Translating-qinqin.md`).
- **Third-party bulk data is not rewritten.** OpenRussian, Wiktionary and Tatoeba text is shown as theirs. The
  teacher rule applies to the parts of it project content uses (the words of the starter set, course units of
  ≈ A1–A2, the Cyrillic trainer, deck selections, and the sentences chosen for them); fixes go into a committed
  overrides/skip file read by the builder (as `scripts/openjlpt-words/skip.tsv`), never into the upstream text by
  hand.
- **Data runs where it can reach.** Cloud agents build tools and importers against small hand-made fixtures
  (committed under `server/tools/russianpacks/testdata/`), plus the two sources reachable from the cloud
  (OpenRussian via git, FrequencyWords via raw GitHub). Everything else is downloaded by the `russian-packs`
  workflow (GitHub Actions) or by the owner's local session (Appendix A), which opens the data PRs, as #451/#558
  did. Large packs are remote packs on a `data-*` pre-release (#421); the owner uploads and pins.
- **Profile fields, not code comparisons.** New per-language behaviour (stress reading, typed-answer folding,
  gender aid, drills, word counts in the Reader) is a field of the language profile (`profiles.json`), read on
  both sides, so the German special cases move to it as Russian is added and a third inflected language costs data
  only.
- **Unchanged repo rules.** `AGENTS.md`, the v0.13.0 plan §4 (design system, states rule, Day/Night, phone/desktop,
  en/de/ja shots; contracts with fixtures on both sides and a `ContractVersion` bump; fuzz every new server parser;
  never skip or loosen a test; merge `develop` in, never rebase or force-push; one PR per item; close issues by
  hand). New screens and changed ones get screenshot baselines with Russian text.
- **Unattended decisions** go into §7 with the date.

## 5. Work items

Each item is one agent and one PR, branched from the latest `develop`. "Cloud" means a cloud session can build and
test it fully; "Actions" means the data comes from the `russian-packs` workflow; "Local" means the owner's machine.
Teacher review (TR) means the §4 process, with its `REVIEW.md`.

### Wave 0 (first, small)

**R0. Licences and sources record** — Cloud.
- Scope: merge-ready follow-up to #706: `docs/sources.md` section "Russian" (the table of §3 with what is used,
  what is rejected and why), `LICENSING.md` rows, `check-sources` rules for every `ru-*` pack id, the `remote-packs.tsv`
  conventions (`language ru`, `gloss -|de`), the one-pair and language-only rules written into
  `plugins/data/README.md`.
- Acceptance: `make docs-check` green; every source of §3 named with licence, URL and the date it was read; nothing
  bundled yet. No TR (no learner text).
- Depends on: #706 merged.

### Wave 1 (parallel)

**R1. Russian language foundation** — Cloud.
- Scope: `ru` profile gains `Readings: ["stress"]` and the new profile fields of §4 (typed folding, gender aid,
  word count); `profiles.json` fixture, Go and web tables. A small shared stress module on both sides (`'` →
  U+0301; strip; never mark ё or a one-vowel word; keep two marks for variant stress). Search folding (ignore
  U+0301, ё ↔ е) on the server and offline (`offline/search.json` regenerated). Typed answers ignore stress and
  accept е for ё with the ё form shown in the feedback. Move the `de` checks listed in §2 to profile fields.
  Gutenberg `ru`. Workspace creation offers Russian with meaning language en or de; seed choice lists `ru`.
  Workspace emblem per ruling 7.8.
- Acceptance: contracts (profiles, search, answers) with fixtures on both sides; vitest + go tests; German behaviour
  unchanged (its tests pass untouched); e2e: create a Russian workspace (en and de meanings). No TR.
- Depends on: none.

**R2. Language-only word data and the OpenRussian meaning packs** — Cloud (tool, fixtures) + Actions (packs).
- Scope: `server/tools/russianpacks build --openrussian <clone>` writes:
  - `ru-words` (dictionary `json`, `gloss -`, no meanings): one entry per OpenRussian word: the bare headword, the
    stressed form as reading type `stress`, part of speech, gender, animacy, aspect and partner, sg/pl-only,
    indeclinable, and the inflection tables as attrs (contract extended for Russian: six cases, adjective gender
    columns, short forms, comparative, present/future by person, past by gender, imperative, participles);
  - `openrussian-en` and `openrussian-de` (`glosses-json`, one pair each): senses split on `;`, glosses on `,`,
    keyed to `ru-words` entries by form + stressed reading.
  - The engine changes this needs: `glosses-json` carries several senses and a `glossLanguage`; the importer and
    lookup accept a word whose senses come only from other packs (a word with no meaning in the workspace's
    meaning language shows its stress, forms and "no meaning in German yet", never an empty card); the importer
    orders language-only packs before meaning packs.
  - `russian-packs` workflow (label `russian-packs` and by hand), modelled on `german-packs.yml`: clones
    OpenRussian at the pinned commit, builds, uploads the folders and release zips as artifacts, writes pin lines
    in the summary.
- Acceptance: hand-made fixture (≈30 words covering every table shape, homographs за́мок/замо́к, ё words,
  indeclinables, aspect pairs, suppletive forms) and golden output; the importer fuzzed if it gains a parser; the
  tables contract extended with Russian fixtures read on both sides; `REPORT.md` counts. Stress conversion
  checked against the fixture by TR on a sample of 300 words (frequent, ё, variant stress).
- Depends on: R0 (sources); the inflection contract change and the importer change may be split into R2a/R2b if
  the PR grows past one review.

**R10. Learning Cyrillic** — Cloud. TR.
- Scope (`apps/web/src/lib/features/scripts`, `data/cyrillic.json`):
  - recognise **upright, italic and handwritten** forms: italic/cursive т (m), и (u), д (g), п (n), г (s), the
    look-alikes noted per letter; shown with a Cyrillic face that has a true italic, and a handwriting face only if
    an OFL font with full Cyrillic cursive is pinned (checked in R12; else italic only);
  - **reading** words and syllables with stress marks, with notes on vowel reduction (о → [а] unstressed), ё,
    hard and soft signs, soft/hard consonant pairs; voice: the device's Russian voice;
  - **typing**: the ЙЦУКЕН keys exist; add the phonetic-layout hint (ЯВЕРТЫ/"Russian – Phonetic") as a toggle
    and the on-screen keyboard from R11;
  - word list grown to ≈ 60 words with English and German glosses (`gloss` per meaning language), stressed;
  - no write mode (ruling 7.6).
- Acceptance: trainer tests; screenshots Day/Night, phone/desktop, en/de/ja; TR of every letter note, word, gloss
  and stress, `data/REVIEW.md`.
- Depends on: none (R11 for the keyboard; can land the keyboard toggle after R11).

**R11. On-screen Cyrillic keyboard for typed answers** — Cloud.
- Scope: a `lib/ui` keyboard sheet (ЙЦУКЕН, with ё and ъ; the phonetic order as a setting) shown by the answer field
  of reverse, cloze, dictation, the trainer's type mode and Search in a Russian workspace when the person turns
  it on (off by default: most people have a system keyboard); remembered per workspace.
- Acceptance: a11y (axe), keyboard focus, phone/desktop shots. No TR.
- Depends on: R1 (profile field).

**R12. Cyrillic fonts** — Cloud.
- Scope: a Cyrillic reading face for study text (the interface stays Figtree). Candidates, OFL only, files pinned
  by commit from GitHub: Atkinson Hyperlegible **Next** (check its cmap for Cyrillic), PT Sans/PT Serif
  (ParaType, designed for Russian), Golos Text, Noto Sans/Serif Cyrillic slices; a handwriting face with
  full Cyrillic for R10 only if one is OFL. `prepare-font-pack.mjs` pins, unmodified slices; the stress mark
  (U+0301) must render on every vowel (a render test).
- Acceptance: `check-sources` rule j; shots of Russian text with stress in each face; OpenDyslexic (already has
  Cyrillic) works for Russian. No TR.
- Depends on: none.

**R14. Russian grammar lessons (`ru-grammar` English, `ru-grammar-de` German explanations)** — Cloud. TR.
- Scope: ≈ A1–B1, about 80–110 points (cases one by one with their main uses, gender and plural, aspect, verbs of
  motion, past tense, reflexives, short adjectives, comparatives, numerals with case, conditional, participles
  at B1), 4–8 examples each with stress and translations (English in `ru-grammar`, German in `ru-grammar-de`, one
  explanation language per pack), `authored/` + `scripts/build-grammar-pack.mjs --pack ru`,
  CC BY 4.0, qinqin's own selection and order (no TORFL text reproduced).
- Acceptance: pack checks; rounds of TR until the adjudicator has no blocking point; `REVIEW.md`; `COVERAGE.md`.
- Depends on: none (stress module of R1 for the build check, or a local copy of its rule).

**R5a. `ru-frequency`** — Cloud (data reachable).
- Scope: FrequencyWords `ru_full.txt` at the pinned commit; counts of a form added to every lemma it is a form of
  (through `ru-words` tables now, `ru-forms` once R3 lands); е-spelled subtitle forms matched to ё lemmas only when
  unambiguous (все/всё stay apart); a stoplist of names and junk reviewed like the ja follow-ups.
- Acceptance: golden fixture; the Top 500/1000/2000 decks appear for a Russian workspace with no web change; TR of
  the Top 500 words for junk, vulgarity and missing core words (the stoplist and its reasons in `REVIEW.md`).
- Depends on: R2 (tool).

### Wave 2

**R3. Form index and lemmatising (`ru-forms`)** — Cloud (engine, OpenRussian forms) + Actions (OpenCorpora).
- Scope: a `lemma-forms` pack format (`forms.tsv.gz`: form, lemma, part of speech, grammemes), a Deinflector for
  space-segmented languages that reads it (stored in SQLite, not in memory per request), the Reader, lookups,
  the add-on and `POST /api/segment` lead книгами, пошла, лучше, детей to their lemmas; an ambiguous form lists
  every lemma (стали: сталь / стать). First build from the OpenRussian tables (cloud); then OpenCorpora added in
  the workflow (CC BY-SA 3.0; the pack's licence becomes the share-alike combination recorded in R0).
- Acceptance: lemma contract extended (forms fixture); the parser fuzzed in the nightly workflow; limits like the
  rule tables (`budget.json`); e2e: a Russian sentence in the Reader resolves each word. No TR (machine data);
  the owner check covers real text.
- Depends on: R1, R2.

**R4. Wiktionary fill-ins** — Actions.
- Scope: `ru-words-wiktionary` (language-only: stressed head, part of speech, gender, aspect, tables for lemmas not
  in `ru-words`), `enwiktionary-ru-en` (ru→en meanings) and `dewiktionary-ru-de` (ru→de meanings, reusing
  `germanpacks/wikt.go`'s reader), from the kaikki.org extracts; the English fill-in also adds meanings to
  OpenRussian words that have none in English (5,122 nouns, 2,432 verbs). Words already meant in the pair are not
  repeated. A `gaps.tsv` of frequent words with no meaning in a pair.
- Acceptance: fixtures of both extract formats; `REPORT.md`; TR not needed for bulk data, but any project-written
  form-line gloss ("родительный падеж слова …") is reviewed.
- Depends on: R2.

**R5b. `ru-levels`** — Local (source) + Cloud (pack). TR if estimated.
- Scope: per Q1. Either OpenRussian's A1–C2 levels from the owner's export (labelled "OpenRussian levels, not
  official ТРКИ levels"), or a project estimate (≈ A1–B2 from `ru-frequency` + teacher placement, labelled
  "estimated", like the estimated JLPT words of #219). Words only.
- Acceptance: level decks appear in Ready-made decks with no web change; the course (R16) can fill from it.
- Depends on: R2, R5a; Appendix A.2 for OpenRussian's export.

**R7. Stress as Russian's reading** — Cloud.
- Scope: the Reader's `readings` setting (never/always/smart) draws stress inline for Russian; the lookup popup,
  word page, cards, search results and sentences show the stressed form; ё always shown. A token whose form index
  gives different stresses (ру́ки / руки́, за́мок / замо́к) gets no mark, and the popup lists each. Default for a
  new Russian workspace: `always` (ruling 7.4). The romanisation answer is Q2.
- Acceptance: settings contract; Reader e2e with Russian text and shots (Day/Night, phone/desktop, en/de/ja);
  stress never inserted into copied text or exported cards unless the person chooses it. No TR (rendering only).
- Depends on: R1, R2 (fixture), R3 (for running text).

### Wave 3

**R6. Example sentences** — Actions.
- Scope: `ru-sentences-tatoeba-en` and `ru-sentences-tatoeba-de` (one translation language each), filed under
  lemmas through `ru-forms`, at most five per word, shortest first, ≤ 200 characters; a committed skip list.
- Acceptance: fixtures; TR of the sentences shown for the starter set and the ≈ A1–A2 course words (≈ 1,500
  sentences): unnatural, wrong or unsuitable ones go to the skip list with the reason.
- Depends on: R3.

**R8. Word page and cards for Russian** — Cloud.
- Scope: gender (with #429's colours and a text name), animacy, aspect pair as a link to the partner, the
  declension/conjugation tables folded by default with stress on every form and case colours, the meanings of the
  workspace's meaning language, examples. Card faces show gender and aspect compactly. Contracts for any new
  field.
- Acceptance: contract fixtures; shots; e2e of a Russian deck through a study session. No TR (layout); the labels
  are interface strings (en/de/ja rule).
- Depends on: R2, R7.

**R9. Russian practice drills** — Cloud. TR of drill items.
- Scope: gender drill (as der/die/das, #703), aspect-pair drill (pick the partner), case-ending drill from the
  tables (a noun/adjective in a short frame), verbs of motion (идти/ходить) later if time. Shown by profile fields.
- Acceptance: drill tests; shots; TR of the drill frames and the item selection.
- Depends on: R8.

**R13. Topic labels for Russian** — Cloud. TR.
- Scope: `server/internal/topics/labels/ru.json` for the words of the first levels (≈ A1–B1) and words with a picture,
  via `scripts/topic-agents.mjs`; CC BY-SA 4.0 (keyed to OpenRussian senses).
- Acceptance: the existing labels process (two teacher agents + adjudicator, `humanReviewed: false`), coverage report.
- Depends on: R2, R5b.

### Wave 4

**R15. Starter mode set (`starter-ru.json`)** — Cloud. TR.
- Scope: ≈ 150 common picturable words with stress, a one-word gloss and an `images-openmoji`/`images-mulberry`
  picture, targets in `ru-words`; the card shows the installed meaning pack's meaning in the workspace's meaning
  language (check the format; add a German gloss field only if the format needs one).
- Acceptance: the starter tests; TR of every word, stress, gloss (en and de) and picture pairing in
  `server/internal/starter/sets/REVIEW.md`; `humanReviewed: false`.
- Depends on: R2.

**R16. Russian course (`ru-course`, ≈ A1–B1)** — Cloud. TR.
- Scope: a start section "Before the words": the alphabet in groups (units whose script lessons open the R10
  trainer), stress and reduction, reading rules, hard/soft, first phrases; then A1, A2, B1 sections filled by the
  server from `ru-levels`, topic labels and `ru-grammar`; one short reading text per unit with stress and English and German
  translations (≈ A1–A2); unit titles and notes in both languages (§9.3), within the four-new-word check of `server/internal/courses/realdata_test.go`. Engine
  changes for a non-Han course (no "characters" lesson; the zh/ja branches in `course.go`/`fill.go` left as they are).
- Acceptance: course contract tests; the real-data check; rounds of TR on the whole course (units, themes, grammar
  placement, texts, translations), `plugins/data/ru-course/REVIEW.md`.
- Depends on: R5b, R10, R13, R14.

**R17. Ready-made decks** — Cloud. TR.
- Scope: what comes for free (Top 500/1000/2000 from R5a, level decks from R5b, course units) plus a small
  project-written theme pack, `ru-decks` (≈ 8 lists: survival phrases, numbers, family, food, verbs of motion,
  the 100 most frequent aspect pairs, false friends for German speakers, false friends for English speakers), as
  a `levels`-type pack only if its scheme can be kept out of level badges and the character map (ruling 7.7);
  CC BY 4.0 selection of OpenRussian words.
- Acceptance: the decks appear under Ready-made decks with their licence; TR of each list.
- Depends on: R2, R5a, R5b.

### Wave 5

**R18. Audio** — Local.
- Scope: `commons-audio-ru` from Lingua Libre, per-file licence checked, local-only like `commons-audio-zh/ja`; never
  in git or a release.
- Depends on: R2. Appendix A.3.

**R19. Reader and add-on extras** — Cloud.
- Scope: Russian in the browser add-on (whole-word lookup through `ru-forms`, like #698), Reader word counts,
  translation exercises (`practice/applies.ts`), Gutenberg Russian texts (from R1), the story feature with stress.
- Depends on: R3, R7.

**R20. End-to-end, screenshots, docs, handoff** — Cloud.
- Scope: e2e of the whole path (new workspace → trainer → course unit → Reader lookup → deck session), screenshot
  set, wiki pages (Getting started, Scripts trainer, Reader, Data and licences), `docs/releases/NEXT.md`, the owner
  checklist.
- Depends on: all.

Parallel plan: Wave 0 alone; then **R1, R2, R10, R11, R12, R14** at once (R5a as soon as R2's tool is in);
then **R3, R4, R5b, R7**; then **R6, R8, R13**, then **R9, R15, R16, R17**; R18 whenever the owner's machine is
free; R19, R20 last.

## 6. Owner checks (before release)

The owner's checklist (R20, #729, 2026-12-22). The cloud items are done; what is left needs the owner's hands, a real
device or the published data. **Publishing the Russian data waits for the owner's upload of the Russian zips**: until
they are on the `data-*` pre-release and the pin lines of #858 are merged, `make data`, CI's real-data tests and the
image have no `ru-*` remote pack, and a Russian workspace has its letters, course notes and grammar but no words.

- [ ] **Publish the packs.** Run `russian-packs` on #858's branch, let the teacher review read the run's
  `stress-filled.tsv`, flagged `gaps.tsv` lines and sentence sample (job log), commit its corrections and run again;
  upload the zips (`ru-words`, `ru-words-wiktionary`, `ru-forms`, `ru-frequency`, `ru-levels`, `openrussian-en`,
  `openrussian-de`, `enwiktionary-ru-en`, `dewiktionary-ru-de`, `ru-sentences-tatoeba-en`, `ru-sentences-tatoeba-de`)
  to the `data-<date>` pre-release; refresh #858's pin lines from that run and merge it; then `make data` and
  `QINQIN_REAL_DATA_TESTS=1 go test ./cmd/qinqin -run RealPacks` (Appendix A.1). Check that each pack's licence still
  reads as `docs/sources.md` says.
- [ ] **Audio (local only).** `commons-audio-ru` from Lingua Libre on the owner's machine (Appendix A.3, #727); never
  in git or a release.
- [ ] **The whole path with the real packs**, on a phone and a desktop, in English and in German: Settings → new
  Russian workspace (the emblem Я, ruling 8.8) → Scripts (italic and handwritten forms, Type with the phonetic layout
  and the on-screen keys) → Courses ("Before the words", a letters unit's Script lesson, the first ≈ A1 unit) → the
  Reader with real text (stress marks Always and Smart, lemmas of inflected forms, ambiguous forms with no mark, the
  popup's **Deck**) → a deck through a study session (typed answers with and without ё and stress). The end-to-end
  spec `apps/web/e2e/tests/russian-path.spec.ts` goes the same way on fixture packs.
- [ ] **Voices.** The device's Russian voice says писа́ть, not пи́сать (the Starter set), and the trainer's words.
- [ ] **Content a person has not read yet.** The first units of the course, the Starter words, the theme decks and
  the drills' frames: everything was reviewed by agents acting as native Russian teachers, not by a person
  (`humanReviewed: false` stays until one has).
- [ ] **The screenshot set** (`apps/web/e2e/screenshots/baselines/<theme>/`, qinqin Day and Night at phone and
  desktop, and Day at phone width in German and Japanese where the spec has them): `ru-header`, `cyrillic-overview`
  (new in R20), `cyrillic-letter`, `cyrillic-rule`, `cyrillic-italic`, `cyrillic-type`, `cyrillic-trainer-faces`,
  `cyrillic-reader-sans`, `cyrillic-reader-serif`, `ru-keyboard-card`, `ru-keyboard-search`, `ru-course-roadmap`,
  `ru-course-note`, `ru-course-script` (new in R20), `ru-course-reading`, `ru-reader-text`, `ru-reader-display`,
  `ru-search-meaning`, `ru-word-noun`, `ru-word-verb`, `ru-word-card`, `ru-drill-gender`, `ru-drill-aspect`,
  `ru-drill-case`, `ru-starter-card`, `ru-ready-decks`, `ru-theme-deck`. They are drawn from fixture packs, so the
  real packs' look is the path check above.

## 7. Not in scope

- A Russian interface (Q4).
- A natural (server) voice for Russian (ruling 7.9; follow-up issue).
- Course sections beyond ≈ B1; ТРКИ preparation material.
- AI-written meanings packs (like `de-hr-ai`): only if the R4 gaps report shows frequent words without meanings,
  and only with the owner's OK.
- Handwriting input (drawing Cyrillic) and a write mode in the trainer.
- Ukrainian, Belarusian or other Cyrillic languages.

## 8. Rulings (2026-12-20)

1. **Shared data (owner decision 5).** `ru-words` (and `ru-words-wiktionary`) hold the stressed headword, part of
   speech, gender, animacy, aspect and partner and the tables; `ru-forms` the form index; `ru-frequency`, `ru-levels`
   the ranks and levels. The meaning packs (`openrussian-en`, `openrussian-de`, `enwiktionary-ru-en`,
   `dewiktionary-ru-de`) are `glosses-json` and carry only meanings, keyed to `ru-words` by form + stressed
   reading. Reason: the owner's decision; the key is an identifier, not shown data. Cost: the `glosses-json`
   format and the importer change in R2.
2. **OpenRussian from the GitHub export now.** The commit-pinned 2020 export is reachable from the cloud and its
   licence is in the repository; a newer TogetherDB export replaces it only after a local session reads its
   licence (Q1). Reason: reproducible pins first.
3. **kaikki.org extracts for both Wiktionaries**, with the #558 dump reader as fallback. Reason: the germanpacks
   reader already handles the format and the workflow already fetches it.
4. **Stress is a reading, not a romanisation**, drawn inline with U+0301, default `always` in a new Russian
   workspace; ё is never replaced by е in display; stress marks are stripped for search, answers and copying.
   Reason: stress is what learners cannot get from print; inline marks are how Russian textbooks show it.
5. **Ambiguous forms get no stress mark** in running text, and the popup lists every reading. Reason: a wrong mark
   teaches a wrong word; nothing is calmer than a wrong guess.
6. **No write mode in the Cyrillic trainer**: there is no licensed stroke data for Cyrillic; print, italic and
   handwriting **recognition** cover reading needs. Reason: licensing first; a project-drawn stroke set can follow.
7. **Theme decks as a `levels` pack only if they stay out of level badges**; else they wait for a bundled-deck
   mechanism. Reason: no new deck system for eight lists, and no "level" badge that is not a level.
8. **Workspace emblem: a letter badge (Я), not a national flag.** Reason: Russian is spoken well beyond one state,
   and many learners would not choose a state flag; the calmer choice. The owner can change it (§6).
9. **No natural voice for Russian in this run.** Kokoro has no Russian; Piper's Russian voices need the espeak-ng
   phonemiser (GPL-3.0) and per-voice dataset licences that are unchecked (Piper was rejected for zh/ja on dataset
   licences). The device voice (Android, iOS, Windows and macOS all ship Russian) speaks. A follow-up issue
   records the research.
10. **Typed answers**: е for ё accepted and corrected in the feedback; stress never required; a Latin
    transliteration never accepted as an answer. Reason: Russians write е for ё; stress is not typed.
11. **Bulk third-party text is reviewed where project content uses it** (§4), fixes in skip/override files.
    Reason: 58k words and tens of thousands of sentences cannot be teacher-reviewed one by one; what learners meet
    first can.
12. **Pins, `ru-forms` licence, sentence packs (R0 #708, 2026-12-20).** Language-only packs pin gloss `-` and come
    with `ru` whatever the meaning languages; German packs state `"glossLanguage": "de"` and pin `de`. `ru-forms`
    (OpenRussian + OpenCorpora) is CC BY-SA 4.0 under CC BY-SA 3.0's section 4(b), crediting OpenCorpora under 3.0;
    if OpenCorpora's statement at pin time is not BY-SA, it ships OpenRussian's forms alone. Sentence packs follow
    the one-pair rule (`ru-sentences-tatoeba-de` states `de`). Details and reasons: `docs/sources.md`, "Russian",
    Rulings R0.1–R0.3.
13. **A language-only word holds one sense without glosses** (R2a, 2026-12-20). A `json` line with `pos` and no
    `glosses` gives a sense with the part of speech and no meanings. Reason: every "is this word installed" check
    (lookups, search, the language list, homophones) already reads live senses, so the word is found with no meaning
    pack, stays when a meaning pack is uninstalled and goes with its own pack; no new table or migration. The views
    skip a sense without glosses.
14. **Entries are keyed, and meaning packs attach by key** (R2a). `dictionary.json` and `glosses.json` lines may
    give the entry key; `ru-words` keys a word `<stressed form>|<part of speech>`, so за́мок and замо́к, and the noun
    and the verb стать, are separate entries with their own tables, and the key stays put whatever order the export
    lists its words in. Reason: form + reading cannot tell a noun from a verb of the same stress.
15. **"No meaning in <language> yet" only when no sense has a meaning** (R2a). A word with meanings only in another
    language shows them as before (Japanese and Chinese words with no Spanish meaning keep their English). Reason:
    never an empty card, and no new note on screens that work today; a per-workspace meaning language is R1's.
16. **The Russian past is captioned "Past"** (de: Präteritum, ja: 過去形), the German one keeps "Simple past
    (Präteritum)"; Russian pronouns head the rows (он/она́/оно́/они́ for the past). Reason: the German caption names a
    German tense; teacher review (R2b `REVIEW.md`, round 3).
17. **ru-words from the 2020 export, with the teacher review's fixes in an overrides file** (R2b, 2026-12-20). The
    build converts the stress with R1's shared module (`lang.MarkStress`; a hyphenated compound is one word, R1.5,
    so конфере́нц-за́л keeps both marks), leaves out forms the export marks
    rare (`*`) or that are not Russian letters (notes such as `_устар._`, Latin look-alikes), and reads the review's
    219 stress, ё and letter-case corrections and 102 removals (surnames, fragments, inflected forms, organisation
    names) from `server/tools/russianpacks/stress-overrides.tsv`. The review covered a 300-word sample and the 314
    frequent words without stress; about 2,900 rarer unstressed words stay unmarked, counted in `REPORT.md`, for R4.
    Reason: §4 (third-party text not rewritten; fixes in a committed file the builder reads).
18. **A pack version names its inputs**: `openrussian@<export commit>+qinqin@<last commit of the tool>`, so a new
    review gives a new version while the export pin stays (R2b). Reason: reproducible pins, as `ja-glosses-openjlpt`.
19. **Cyrillic faces (R12, #713, 2026-12-20): PT Sans for Russian study text, PT Serif for the reader's Serif and Kai
    and for a true italic, Marck Script as the handwriting face**, as committed whole-file packs: the authors' TTF
    (google/fonts at `7af0d90`) compressed to WOFF2 with nothing else changed (OFL-FAQ 2.2), the WOFF2 bytes pinned
    too. Reason: of the OFL candidates only PT Sans and PT Serif place U+0301 over every vowel, capitals included
    (HarfBuzz render test); Atkinson Hyperlegible Next has no Cyrillic; Golos Text misplaces the mark on ы; Marck
    Script draws the Russian school cursive (т like *m*), which Bad Script does not.
20. **Russian study text is never set in OpenDyslexic** (nor follows the hanzi font): OpenDyslexic has Cyrillic letters
    but puts U+0301 beside or into о э ю я and О Э Ю. With OpenDyslexic chosen the interface uses it and Russian text
    stays in PT Sans. Reason: a misplaced stress mark teaches a wrong stress (Ruling 5). Cost: no dyslexia face for
    Russian; an OpenDyslexic update that places the mark makes the render test fail, so the choice is revisited.
21. **The handwriting face carries no stress marks**: Marck Script has no U+0301, so the trainer (R10) strips the
    marks from text it shows in it. Reason: the mark would come from another font, at the wrong height.
22. **Learning Cyrillic (R10 #711, 2026-12-20).** (a) Italic and handwritten forms are their own practice mode,
    **Italic** (event mode `forms`, items `cyrillic:italic:<letter>`), so letter progress stays the letters'; half its
    letters are drawn in PT Serif Italic (`cyrillicStack('serif')`, a true italic) and half in Marck Script
    (`cyrillicStack('hand')`, no stress marks, ruling 21); the page asks for both faces only while it shows Cyrillic.
    (b) The trainer's
    content text is per language (`{"en", "de"}`): explanations follow the interface language (as course titles do),
    a word's gloss follows the workspace's meaning language (the gloss language of its first dictionary in the
    person's order, else the interface language). (c) The phonetic layout is R11's key order (R11.1: one setting
    per workspace on this device), so the hint and the on-screen keyboard agree; a key is named only where
    ЯВЕРТЫ-type layouts agree.
    (d) Transliteration letter by letter with an acute on the stressed vowel; Ъ and Ь labelled `"` and `'`; the
    hard/soft syllables write softness as ʲ. (e) Key hints name US keys, with a line for QWERTZ and JIS. Reasons:
    calmer screens, one rule per thing, the reviewers' findings (`scripts/data/REVIEW.md`).

### R1 builder rulings (2026-12-20, #709)

- **R1.1 The new profile members** are `folding` (`umlauts`, `stress`, `yo`), `genderAid` (`article` or empty),
  `wordCounts` and `translation`. Russian gets `folding: ["stress", "yo"]` now and the other three later, when its
  data comes (gender aid with `ru-words`, R8; word counts with `ru-forms`, R3/R19; translation exercises, R19). Reason:
  a member set before its data would offer an aid that shows nothing.
- **R1.2 `hasReadings` leaves out readings written in the word** (`stress`): the Reader's Display tab (ruby, its size,
  the Han fonts) stays with pinyin and kana until R7 gives Russian its own display. Reason: no dead controls.
- **R1.3 Stripping removes U+0300 as well as U+0301** on a Cyrillic letter (Wiktionary marks secondary stress with
  the grave), also inside a composed letter (ѐ is е); marks on other scripts stay (café). Reason: R4's data has both.
- **R1.4 Search folds in two places**: the written forms by spelling variants (`lang.WrittenSpellings`: stress
  stripped, each е also as ё and ё as е, capped at 32 as German's), and the readings' plain form and the plain query
  by `lang.FoldPlain` in the generic pack. Reason: a form without a stress reading (a user dictionary) is found as
  well as one with it.
- **R1.5 A hyphenated word is one word for the one-vowel rule** (из-за́ keeps its mark). Reason: textbooks mark it.
- **R1.6 The letter badge is drawn as strokes in the text colour** (no font: Figtree has no Cyrillic, R12), with
  `data-flag="ya"` for tests. Reason: calm in Day and Night alike.
- **R1.7 Known gap for R7/R8**: once `ru-words` gives every word a stress reading, the reading hint of a reverse,
  dictation or cloze card would show the stressed word, which is the answer. Hints of in-word readings need the
  same rule as a kana word's (`dictationHintEntry`) when stress lands on cards.

### R14 builder rulings (2026-12-20, #714)

- **R14.1 Stress in grammar examples is the `reading`**: the `text` stays plain (gaps and answers compare plain text),
  the `reading` is the text with U+0301, and the builder checks that stripping the marks gives back the exact text;
  the prose (titles, explanations) carries the marks in the word. Reason: a client can draw the reading in place of
  the text, and no exercise compares a stressed answer.
- **R14.2 No word-order exercise for Russian**: every example sets `noOrder`. Reason: free word order would reject
  correct sentences.
- **R14.3 `ru-grammar` and `ru-grammar-de` do not name each other as `sameAs`**; the builder only refuses a German
  lesson the English pack lacks. Reason: the Grammar page shows a lesson whose `sameAs` names a row of the same level
  only inside that row and does not draw those nested rows, so the German pack would vanish. Both packs are listed
  under their own names; a per-workspace explanation-language choice is a separate follow-up.
- **R14.4 Leaning prepositions may stay unmarked**: из-за, из-под and обо, надо, подо, передо, изо, ото (обо мне,
  передо мной). A marked из-за́ (R1.5) passes as well. Reason: they lean on the next word; the review first wrote
  around them.
- **R14.5 Russian key words are dictionary forms**: lessons that list vocabulary name none, and быть and есть
  (also "to eat") name no lesson; the zh/ja rule that a gap contains the key word does not apply. Reason: a gap holds
  an inflected form (свою for свой).
- **R14.6 ≈ A1–A2 first (#762), ≈ B1 in a second PR.** Reason: about 60 points in two languages with teacher review
  rounds fill one PR.

### R11 builder rulings (2026-12-20, #712)

- **R11.1 The keyboard's setting is kept per workspace on this device** (localStorage `qinqin.screenKeyboard.<id>`:
  on/off and the order), not in the synced workspace settings; off until the person turns it on. Reason: whether
  someone needs on-screen keys depends on the device's own keyboard (a laptop without a Russian layout, a phone with
  one); R10's layout choice (#711) is kept the same way. A deleted workspace's entry is removed with its other keys.
- **R11.2 It is turned on where it is used**: a keyboard icon button (a toggle) at the end of the answer field and of
  the search field, like Search's draw and photo buttons; the phonetic order is a **Phonetic** toggle key on the
  keyboard itself, remembered with it. No Settings row. Reason: one device-local switch does not need a Settings
  screen, and the place it acts is where a person looks for it.
- **R11.3 Availability follows the profile's `writingSystems`** (a layout per writing system, today `cyrillic`), not a
  new profile member: no contract change, no ContractVersion. Reason: the trainer's script ids already say which
  alphabet a language writes; a member that repeats them could disagree with them.
- **R11.4 The keys:** the 33 letters, the hyphen (из-за), Space, Backspace, and Search's own Search key; no Shift
  (answers and search fold case) and no stress key (stress is never typed, ruling 8.10). ЙЦУКЕН puts ё at the end of
  the third row. The phonetic order follows ЯВЕРТЫ (Q я, W в, E е, R р, T т, Y ы, U у, I и, O о, P п, [ ш, ] щ;
  A а, S с, D д, F ф, G г, H ч, J й, K к, L л; Z з, X х, C ц, V ж, B б, N н, M м); ь, э, ю, ё and ъ, where those
  layouts disagree (R10 found the same), close the rows.
- **R11.5 While it shows, the field has `inputmode="none"`**, so a phone's own keyboard stays down; a pointer press
  on a key keeps the focus (and the caret) in the field; from the keyboard the keys are one tab stop with arrow keys,
  Home and End. Cards hide it once the answer is in.
- **R11.6 Keys are 44 px high and as wide as the row allows**: twelve keys on a 360 px phone are about 25 px wide,
  above WCAG 2.5.8's 24 px but below the design's 44 px hit size. Reason: no twelve-key row is 44 px a key on a phone
  (no phone keyboard is); the height keeps the 44 px, and the e2e test measures both on the phone.
- **R11.7 For R10 (#711):** the Type mode's layout hint can follow this keyboard's order
  (`readScreenKeyboard(storage, id).order` from `lib/languages/screenKeyboard.ts`, the same `standard`/`phonetic`
  values) once both are in; the component is `ScreenKeyboard` in `lib/ui` and its domain wrapper `AnswerKeyboard`.

### R4 builder rulings (2026-12-20, #717)

- **R4.1 The export's unmarked words take Wiktionary's stress inside `ru-words`**, not in a pack of their own: the
  `build` command takes `--enwiktionary` and `--dewiktionary`, and a word of several vowels with no mark or ё takes the
  stress every Wiktionary that has lemmas of its spelling and part of speech gives alike (one stressed form; several
  or a disagreement leave it unmarked), with the lemma's ё and capital, so its key changes with it. `ru-words` credits
  Wiktionary when it does, and `stress-filled.tsv` lists every fill. Reason: an entry and its key belong to one pack; a
  second entry in `ru-words-wiktionary` would show the word twice; `ru-words` is not pinned yet, so no key moves under a
  learner.
- **R4.2 One version for the six packs**: `openrussian@<export commit>+kaikki@<download date>+qinqin@<tool commit>`.
  Reason: `ru-words` (and the keys `openrussian-en`/`-de` use) now depend on the extracts as well.
- **R4.3 The rules are the teacher review's** (`server/tools/russianpacks/REVIEW.md`, round 4, decisions D1–D29):
  surnames never fill or add; a name gives its capital only when no common word has that spelling; labelled variant
  stresses give way; German senses that describe rather than translate, and "diminutive of" senses of a lemma with
  others, are left out; a word with several Wiktionary stresses gets no meaning; homographs the export lacks are added
  as their own words; every new noun has its animacy; the build stops if a new word repeats an export word.
- **R4.4 Before the six packs are pinned, a teacher reads the whole first `stress-filled.tsv`** (D29) and the review
  lines of `gaps.tsv`; corrections go into `stress-overrides.tsv`. Reason: the rules were reviewed on hand-made data
  (kaikki.org is not reachable from the cloud); the first real build is where a rule's mistake would show.
- **R4.5 No form lines, so no project-written Russian.** Inflected-form pages are left out (the form index, R3 #716,
  leads forms to lemmas); the packs carry only Wiktionary's own text and the project's choice of it. Reason: plan R4's
  "form-line gloss" review is then not needed.
- **R4.6 The #558 dump reader is not built** (ruling 8.3's fallback): both extracts carry every field the build reads
  (English canonical forms and German hyphenation for the stress, tags, table forms, senses), and `REPORT.md` counts per
  extract the heads with a stress, with grammar and with tables, so a missing field shows in the first build. Reason:
  no code for a case that may not come.
- **R4.7 `gaps.tsv` takes "frequent" from the export's order** (each file lists its words most frequent first): the
  first 2,000 of each. R5a's `ru-frequency` can replace it. AI-written meanings for the gaps stay out of scope (§7)
  unless the owner agrees.
- **R4.8 Not done here:** correcting the export's parts of speech (ах, тут, уж filed as nouns): it changes keys and
  tables; such words are listed as `other-pos` for an overrides column later. Participles and the analytic forms
  (бу́ду + infinitive, бо́лее …) are not tabled, as in `ru-words`.
### R5a builder rulings (2026-12-20, #715)

- **R5a.1 A form counts for the words established for it, not for every word it is a form of.** A word is established
  for a form when its evidence (the counts of the forms that are its alone, or its and its homographs' alone; for a
  word with no other form, its one form's count) is at least half the best candidate's, as `de-frequency` keeps the
  established lemmas. Reason: with every word counted, уже made у́зкий, мой made мыть and the verbs' forms made the
  nouns мочь, знать and стать Top 100 words; the teacher review (`server/tools/russianpacks/REVIEW.md`,
  "ru-frequency") would have had to stoplist hundreds of words.
- **R5a.2 `russianpacks frequency` reads the built `ru-words` pack** (and `ru-words-wiktionary`, a second `--words`,
  since R4 #717: its words, such as words the export lacks, count too), not the export, and checks the list against
  `frequency-pin.json` (commit, size, SHA-256). Its form index (`lemmaIndex` in `frequency.go`) takes one more source
  when `ru-forms` (R3, #716) lands: its form → key lines added to the same index, with a `--forms` flag. Reason: one
  input format for both, and the frequency step does not repeat R2's table reading.
- **R5a.3 A row is the written form and the stressed form** (`term`, `reading`), one row per pair, with the larger
  count of the words that share it (тут the noun and the adverb). Reason: the starter decks and lookups resolve rows by
  form and reading; no contract change, so no ContractVersion.
- **R5a.4 The word a deck shows for a written form is the one `ru-words` lists first**, and
  `server/tools/russianpacks/homograph-order.tsv` (36 forms, the teacher review's) puts the common one first (the verb
  стать, the adverb тут, замо́к "lock"). Reason: the server resolves a row to the first entry of its form and compares
  a stressed reading without its marks, so the reading cannot choose; a row that named its entry key would, but that
  is a server and contract change for a follow-up. The order is data the build reads, like the stress overrides, and
  changes no word.
- **R5a.5 `frequency-stoplist.tsv` has three kinds of line**: a `ru-words` key, a written form, and `list:` with a
  listed form that counts for no word (чем, which the е/ё rule would move to чём; черт, нем: ё words written with е
  that are also other words' forms). Reason: the review's decisions as data, with a reason per line; the report names
  any line that matched nothing.
- **R5a.6 Lower-case words win a form over capitalised ones** (вера is the noun, not the name Вера; москва counts for
  Москва́ only because no lower-case word has the form). Reason: the list is lower case throughout.

### R3 builder rulings (2026-12-20, #716)

- **R3.1 The form index lives in SQLite, normalised** (migration 142): each (lemma, part of speech) and each grammeme
  list of a pack once, and one `WITHOUT ROWID` row per form keyed by its folded form (lower case, stress stripped, ё
  as е); a process keeps only the set of languages with a live pack in memory (reloaded after an import or uninstall,
  and by a watcher, like the rule tables). Several packs of one language may be live and are read together. Reason:
  OpenCorpora has about five million forms; normalised rows keep a full index to a few hundred megabytes.
- **R3.2 Only the whole word is looked up through the index**, never a shorter prefix of it. Reason: a Russian word
  the index does not know should stay unmatched, not be cut into forms of shorter words.
- **R3.3 An index probe holds by part of speech**: an entry with a sense of the row's part of speech, or one whose
  senses have none (a user dictionary). The index writes the dictionaries' vocabulary (`ru-words`: noun, verb,
  adjective, other); OpenCorpora's pronoun-adjectives (Apro: мой, весь) are `other`, as OpenRussian files them.
  Reason: стали must not open the noun стать.
- **R3.4 One reason per lemma, in English grammar words** ("instrumental plural", "past feminine singular"), at most
  three distinct forms and then "…"; none when a matched form is the lemma itself (еще for ещё). Reason: the popup
  joins a chain of reasons with arrows, and the Japanese reasons are English too; translating them is a follow-up for
  both languages.
- **R3.5 Grammemes are OpenCorpora's names, of the form only**: the OpenRussian table cells are written in them
  (`NOUN,ablt,plur`, `VERB,past,femn,sing`, `ADJS,femn,sing`, `COMP`), and a word's own grammemes (a noun's gender,
  animacy, aspect) are left out, so the label names the form. Reason: one vocabulary for both sources.
- **R3.6 No data package for form index packs in this item.** The Reader, lookups, the add-on and `/api/segment` read
  the server; a device that reads offline finds Russian words only as written. Reason: a full index is far larger
  than any package so far; an offline index (a trimmed one, or Android's own) is a follow-up.
- **R3.7 The stressed form is a fifth, optional column, stored now and not shown yet.** Reason: R7 needs it to leave
  a mark off a form whose stress differs between lemmas (ру́ки / руки́); adding it later would change the format.
- **R3.8 OpenCorpora is pinned by what was read**: it publishes one refreshed file, so the workflow records its
  revision, size and SHA-256 (summary, report, `ATTRIBUTION.md`) and the release zip is pinned as usual. The build
  joins it only when the downloads page read at that time states CC BY-SA 3.0 (a link to the licence, or its name with
  the version); otherwise `ru-forms` holds OpenRussian's forms alone and the report says so (R0.2). The CC BY-SA 3.0
  legal code (Unported) for `LICENSE` is downloaded by the workflow, not committed: creativecommons.org is not
  reachable from the cloud sessions, and a hand-copied legal code is not verbatim.
- **R3.9 Russian is looked up and segmented only with a live form index** (`/api/lookup`, `/api/segment`,
  `/api/segment/at`, as for a language with a rule table); the profile's `wordCounts` stays off until R19. Reason: a
  Russian Reader without lemmas would show the inflected words as unknown.
- **R3.10 Contract 234** (231 and 232 are taken by the open #759 and #760, 233 by Portuguese, #735).

### R6 builder rulings (2026-12-21, #720)

- **R6.1 The sentence packs are a `russian` command of `server/tools/tatoeba`**, not of `russianpacks`: it reuses that
  tool's export reader, `rules.json` (a new `russian` section) and filter, and reads the files the `russian-packs`
  workflow downloads on the day (Tatoeba's per-language `rus`, `eng`, `deu` sentences and the pair links, the whole
  export's tags, user languages and reviews). The zh and ja packs' pinned build is unchanged. The version is
  `tatoeba@<download day>+qinqin@<tool commit>`; the release zip is the pin, as for OpenCorpora (R3.8).
- **R6.2 A sentence group names its entry key**: `sentences.json` groups take an optional `key`, which the importer
  resolves first (then form and reading, then form), as a `glosses-json` line does. Reason: the noun and the verb
  стать share form and stress, so a reading cannot tell them apart. No ContractVersion: the pack format is read only by
  the server and no answer changes (as #373's group `reading`, which took none).
- **R6.3 A sentences pack may state `glossLanguage`** (the language of its translations); the manifest refused it for
  any type but `dictionary`. Ruling R0.3 needs it for `ru-sentences-tatoeba-de`; the server stores nothing of it, and
  `datapacks` writes it into the pin row (gloss `de`), so the German pack comes only with German meanings.
- **R6.4 Only a word that leads to one entry is filed.** Rows whose form keeps the word's ё or е as written win over
  folded ones (всё → всё, все → весь); of several lemmas, the one written as the word wins (мой is the pronoun, not
  мыть's imperative; это, not этот); still several (стали: сталь, стать) is not filed, nor a lemma with no `ru-words`
  entry of its part of speech (an OpenCorpora lemma) or with several (за́мок, замо́к). Reason: ruling 8.5 applied to
  filing; a missing example costs nothing, a wrong one teaches a wrong word.
- **R6.5 Names are not filed under the common word they spell.** Inside a sentence a capital marks a name; the first
  word is a name when its form is written with a capital in at least half (`nameShare`) of at least three
  (`nameMinCount`) occurrences inside sentences (Том читает: Tatoeba's Tom). A name is filed only under a proper noun
  of the dictionary (Москве → Москва). Reason: Tatoeba's many Том sentences would otherwise fill том "volume".
- **R6.6 Every word of a kept sentence must be known to the form index** (`minCoverage` 1; a name counts as known).
  Reason: it drops Latin words, typos and unknown names (Мэри) at once; the rule is tunable in `rules.json`.
- **R6.7 Shortest first, then a native owner, then the lower id.** Reason: the plan's "shortest first"; the zh and ja
  packs rank native owners first and keep that.
- **R6.8 The skip list** (`server/tools/tatoeba/skip-ru.tsv`) names a sentence id, the entry key or `*`, the pack
  (`en`, `de`) or `*`, and the reason; a line that matches nothing is reported, not fatal. Reason: Tatoeba deletes
  sentences, and a rebuild should not stop for that.
- **R6.9 The review covers the sentences shown for the 1,500 most frequent words** (Tatoeba's own frequency: how many
  filtered sentences are filed under a word; `ru-frequency` can replace it), with `scripts/ru-sentence-review.mjs`. The
  real round runs on the first workflow build, before the packs are pinned (`server/tools/tatoeba/REVIEW-ru.md`); in
  this PR it ran on the fixture. Reason: Tatoeba is not reachable from the cloud sessions. The Starter set and the
  course words the plan names do not exist yet and are among the most frequent words.
- **R6.10 Tatoeba's own `vulgar`, `offensive`, `insult`, `profanity`, `sexual` and `slur` tags keep a sentence out of the
  examples** (the shared `denyTags`). Reason: the owner's rule that swear words and vulgar meanings stay in the
  dictionary is about the dictionary; an example is a choice the project makes.
- **R6.11 No stress on the sentences.** Reason: a stress mark on running text would be a guess where a form has two
  (ruling 8.5); the Reader's display is R7's.

### R7 builder rulings (2026-12-21, #719)

- **R7.1 Marks are drawn, never written.** A stressed vowel is wrapped in a `.stress-mark` span whose `::after` is a
  combining acute (`content: '\301' / ''`), which the font sets over the vowel as if it were in the text (checked in
  Chrome for Testing 160 against an encoded mark: the same rendering). Copying, selecting, the Reader's offsets, search
  and screen readers (empty alt text) get the text as written. One component draws it everywhere
  (`lib/components/StressedText`). Reason: ruling 8.4 (stress never in copied text) without a second copy of the text.
- **R7.2 Running text takes its stress from the server.** A segment match's reading in a stress language is its own
  surface with marks, when every entry of the match that gives a stressed spelling agrees (an inflected form's from
  the form index's fifth column, the word itself from its stress reading); index rows without a stressed form give no
  evidence; ambiguity or no evidence gives none (ruling 8.5). The lookup answer carries an inflected match's stressed
  spellings with their forms (`stressed`), which the popup lists. Contract 239 (235–238 are claimed by #759, #760,
  #779 and #777). Reason: the stressed form of an inflected word is in the index (R3.7), not in the lemma's reading.
- **R7.3 `always` is a default, not a write.** A workspace whose language writes its reading in the word and has no
  stored `reader.readings` reads `always` (`defaultReadings`, from the profile); a stored choice wins. Reason: no server
  write at workspace creation, and a Russian workspace made before R7 never had a Display tab to choose in.
- **R7.4 The Russian Display tab** shows Stress marks (Never, Always, Smart), the known-from score, Mark words and
  Saved sentences; not Ruby size or the Han fonts (unless the book has ruby). Concealed marks (Smart) show with Show all
  readings (R), not on hover (one letter is too small a target). The Font choice stays hidden in a Russian book too:
  its labels name the Han fonts (App setting names the hanzi font; Kai), and a stored `font` still reaches Russian text
  through #713's Cyrillic stacks (contract 235); a Font choice with Russian labels is a follow-up. A mark is drawn only clear of a highlight, which is
  never cut. Word states and the Words panel stay Chinese and Japanese (R19): the Reader loads Russian matches for the
  marks only.
- **R7.5 Everywhere else stress always shows**, as readings do on entry pages and cards (`reader/README.md`): the popup,
  the word page, search results and card faces draw the word's one stressed spelling; several in one entry (variant
  stress) are listed, none drawn; a stress reading is never a reading row.
- **R7.6 The R1.7 gap is closed for every card**: a reading written in the word is never a reading or romanisation hint
  (`hintsForEntry`, `cards/hints.json`), and a one-vowel word whose stress reading spells it keeps its written-form hint.
  The keyboard shots' reverse card loses its Hint button: the stress was its only hint, and the answer.
- **R7.7 Sentences** on the word page and on vocab and sentence cards take their marks from the sentence's own stressed
  reading, else from `POST /api/segment` (cached per session, at most 400); offline none. The Read card (a lookup
  paragraph like the Reader's) and the grammar lessons (whose examples already show their stressed reading, R14.1) are
  unchanged. Sentence dictation ignores typed U+0301 and U+0300 and takes е for ё (`dictation/check.json`).
- **R7.8 Exports unchanged**: Written, Text and sentences carry no marks; the stress stays the entry's reading in the
  Reading column or field, as every language's reading, which the learner's own Anki template shows or not.
- **R7.9 Interface strings in en, de and ja** (three keys, reviewed); es, hr and zh-Hans fall back to English key by key
  until their translators take them.

### #778 builder rulings (2026-12-20)

- **778.1 Meaning corrections are lines of `server/tools/russianpacks/gloss-overrides.tsv`, applied by the build**.
  The actions are remove, replace, add, first and label (since 2026-12-21), per pack and `ru-words` key, for the four Russian meaning packs. Lines
  for the export's packs apply before the Wiktionary fill-in, so a word left with no meaning can still take
  Wiktionary's. An added sense for a word with no line in a pack applies only where no Wiktionary pack gives that word
  a meaning. A corrected pack's notice says so. Reason: §4, third-party text is not rewritten by hand, and fixes go in
  a committed file the builder reads, as `stress-overrides.tsv` does.
- **778.2 The review covered the cards of the Top 2000** in both languages, not all 46,000 words. Reason: ruling 8.11,
  what learners meet first is reviewed; the rest stays the export's.
- **778.3 (2026-12-21) A vulgar, slang or derogatory meaning is labelled, not removed.** The action `label` writes a
  register label from a fixed list (en: vulgar, slang, derogatory, offensive, rude, colloquial; de: vulgär, derb,
  salopp, abwertend, umgangssprachlich, Slang) in front of each gloss and moves it to a sense after the neutral ones,
  except slang and colloquial labels (slang, colloquial, Slang, umgangssprachlich), which stay where the gloss stands; the
  build fails if a vulgar or derogatory labelled sense would come first, and a test refuses a remove or replace line whose reason is
  vulgarity, a slur or derogation. A wrong translation (душ "douche", a false friend) is still removed or replaced; a
  coarse word translating a neutral one (гей "Homo") is kept, labelled, last, as the neutral one is there. Reason: the
  owner's ruling below; teacher review round 4 (`REVIEW.md`).

### Owner rulings (2026-12-21)

- **2026-12-21 (owner): vulgar words, slurs and vulgar meanings stay in the dictionaries, labelled and never first;
  stoplists only steer decks.** (#783) The Wiktionary fill-in keeps vulgar, obscene, offensive, derogatory and slang
  lemmas and senses with their label in front, the coarse ones after the others; only lemmas whose every sense is obsolete,
  archaic or dialectal stay out (D17 as amended, `server/tools/russianpacks/REVIEW.md`, "Vulgar, offensive and slang
  senses"). OpenRussian's path drops none; `ru-frequency`'s stoplist keeps words out of the Top decks only. The
  OpenRussian meanings' corrections label such meanings instead of removing them (#778, ruling 778.3).
- **2026-12-21 (owner): common slang counts as a normal meaning; only vulgar, obscene, derogatory, offensive and slur
  meanings go last.** (#783) Slang senses keep their label and Wiktionary's order (бабки "money", та́чка "car"); in the OpenRussian
  meanings a slang label stays where the gloss stands (#778, круто́й "tough; (slang) badass").

### R5b builder rulings (2026-12-21, #718)

- **R5b.1 `ru-levels` is OpenRussian's levels with reviewed placements, named "OpenRussian levels (not official ТРКИ
  levels)"**; the level names stay A1–C2 and the notice says they are not the ТРКИ (TORFL) levels. The teacher review
  covered every A1–B1 word and the basic words OpenRussian puts at B2–C2 or at no level (`levels-overrides.tsv`, 370
  lines in two rounds; `server/tools/russianpacks/REVIEW.md`, "ru-levels"); B2–C2 otherwise stay OpenRussian's
  frequency bands. Reason: OpenRussian's A1 has 83 words and puts быть, кни́га, молоко́ and the months high; §4 (fixes
  in a committed file the build reads, the source never edited).
- **R5b.2 A level entry is a word's written and stressed form** (`{"form", "reading"}`, the format of the JLPT and HSK
  packs), so the server's level import resolves it unchanged, like a deck row (R5a.4): to the first word of the written
  form, at the lowest level of its homographs. No contract change and no ContractVersion. Reason: level decks with no
  web or server change; a row naming its `ru-words` key is the same follow-up as R5a.4's.
- **R5b.3 An export row names a word by its stressed form, converted as the words build converts it, or by its written
  form when `ru-words` has one stressed form of it** (14 rows whose stress the review corrected); rows naming no word
  (25) are left out and listed. A placement line names the stressed form, and a line naming no `ru-words` word stops
  the build. Reason: a placement must never silently miss.
- **R5b.4 The workflow downloads the export from the URL `levels-pin.json` pins and the build checks its size,
  SHA-256 and row count and its `LICENSE`'s; while the asset is not uploaded the other packs still build and
  `ru-levels` is left out with a warning.** Reason: the owner keeps the 4.9 MB CSV out of git (2026-12-21), and the
  asset's upload is an owner step that must not block the other Russian packs.

### R8 builder rulings (2026-12-21, #721)

- **R8.1 Russian's gender aid is the profile's `genderAid` `grammar`**: a noun's gender is the `gender` of its
  entry's `grammar` attr (ru-words), drawn in der's, die's and das's colours and underlines and named "masculine",
  "feminine", "neuter" without an article. A common-gender noun, a plural-only noun (its gender is never seen: но́жницы)
  and other parts of speech get no colour. The `articles` drill and the reverse card's article stay `article`'s.
  Contract 245 (renumbered at merge: 240–244 went to #795, #760, #798, #803 and #805). Reason: plan §4, profile fields, not code
  comparisons; R1.1 left the member for this item.
- **R8.2 The line under the headword** names a noun's gender (in its colour, the name always written; a common-gender
  noun "masculine or feminine", a plural-only one no gender), animacy, singular or plural only and indeclinable, and a
  verb's aspect with its partner (`entry/WordFacts.svelte`); an adjective has none. **One partner, and only a mutual
  pair** (the teachers' review): the first of the data's partners, linked to its entry, when a search of its written
  form finds one verb (or one of its stress) whose own list names this verb first. говори́ть shows сказа́ть; поговори́ть
  (first partner говори́ть, whose pair is сказа́ть) shows none; a partner that cannot be checked is not shown. No server
  field. Reason: the export lists delimitative по-/про- verbs as partners (говори́ть: сказа́ть, поговорить), and a false
  pair teaches a wrong future; missing information is better than false. Follow-up: an overrides column for partners in
  `russianpacks`, worked from the non-mutual pairs of frequent verbs.
- **R8.3 The Forms section is folded for every language**, opened by a quiet "Show forms" at the end of its heading,
  not remembered. Reason: the plan's "folded by default"; calmer, and one rule for German, Portuguese and Russian.
- **R8.4 Table forms draw their stress** (`StressedText`, R7.1), the conjugation's pronouns too (она́), so a copied form
  is plain. **The notes** (R2's teacher review, round 3; wording and lists from this item's review) use the word's own
  forms from its tables, never built by rule: under a past by gender, "a man says я сказа́л, a woman я сказа́ла; the
  plural has one form: мы сказа́ли"; under an imperfective verb with a present, the future with бу́ду, бу́дешь, бу́дет …
  and the infinitive (я бу́ду говори́ть). No note where it would be wrong (lists in `inflection.ts`, reviewed): neither
  for verbs said of no я (хоте́ться, случи́ться, нача́ться, уда́ться, пожени́ться …), no past note for verbs of one sex
  (жени́ться, роди́ть, рожа́ть, забереме́неть), no future note for быть, мочь, хоте́ть and the one-direction motion verbs
  (идти́, е́хать, бежа́ть, лете́ть, плыть, нести́, везти́, вести́, ползти́, брести́, гнать, тащи́ть, кати́ть, лезть: я
  пойду́, not я бу́ду идти́). A biaspectual verb gets no future note. The Russian in them is data in code, as the
  pronouns, not in the catalogue. Reason: the data has no flag for impersonal or motion verbs.
- **R8.5 Six case colours**: the instrumental from Dark2 blue-violet `#7570b3`, the prepositional from tab10 brown
  `#8c564b` (Okabe-Ito has no hue left; of the candidates that are no gender's hue, these were furthest in CIELAB from
  the other cases, the gender hues and the text on qinqin's five themes; green, the first choice, was refused by the
  adjudicator as neuter's); the short-form row has none. Not changed: German's four (#704). The teachers noted that
  nominative blue and dative orange sit near masculine and feminine on the same page; changing them changes German, so
  it is left to the owner (follow-up).
- **R8.6 Card marks**: vocab cards show the mark (m, f, n, m/f for common gender, pl for a plural-only noun; impf, pf,
  impf/pf) beside the word on the front; reverse, listening,
  dictation and speaking cards with the word in the answer (the speaking card's front). Full names are the tooltip and
  the screen-reader text. Reason: compact, and a reverse card must not give the gender before the answer.
- **R8.7 "No meaning in … yet" names the workspace's meaning language**: the meaning language of the first of the
  word's language's dictionaries in the workspace's order (Setup's meaning choice writes it), else the interface
  language. Meanings of other languages still show after it (ruling 8.15). The Reader popup keeps the interface
  language (a follow-up). Reason: a German-meaning workspace in an English interface should say German.
- **R8.8 The Japanese genitive of a Russian table is 生格（2格）**, its own key (`entry.inflection.case.genitiveRu`):
  the ja reviewers' choice (both: the term of Japanese textbooks of Russian, numbered as 主・生・与・対・造・前置;
  docs/i18n/ja/REVIEW.md); German tables keep 属格（2格）. en and de read Genitive, Genitiv as before.
- **R8.9 R7.4's follow-up is in**: a Russian book's Display tab offers Font with App setting (its Cyrillic face, Sans or
  Serif), Sans and Serif (no Kai: Cyrillic has none; a stored Kai shows as Serif, which it draws). No new strings.

### R13 builder rulings (2026-12-21, #723)

- **R13.1 Russian topic labels are whole words: no sense rows.** A word with two common meanings in different themes
  gets both topics in `t`, the more common first. Reason: a Russian word's senses come from its meaning pack
  (`openrussian-en` or `openrussian-de`, ruling 8.1), so a sense number would name another meaning in an English and a
  German workspace; `topics-lib.mjs` `senseRows` drops sense entries for `ru`.
- **R13.2 A label is keyed to the `ru-words` entry a level row resolves to** (the first of its written form, ruling
  R5b.2), with the written form as `form` and the stressed form as `reading`; one label per entry, so a rare homograph's
  row (пи́сать) is the same card as the common word's. Reason: the course fill reads labels by entry key
  (`TopicsForKey`), and a label for the twin would add its topics to the common word. No contract change, so no
  ContractVersion (the format is unchanged; the README names the Russian key).
- **R13.3 "Words with a picture" are found by the picture matcher in the agent step, not by a Russian picture
  mapping**: `topic-agents.mjs` runs `picture-match.mjs` on the `ru-levels` words with OpenRussian's English meanings
  (a verb's with "to" in front, so it matches verb pictures only) and CLDR 49's Russian emoji names (pinned in
  `scripts/images/pins.json`); the matched picture's OpenMoji group is a hint to the agents. All 190 such words beyond
  B1 (B2–C2) are teacher-reviewed like the A1–B1 words; nothing has basis `picture` and the images packs' maps are
  unchanged. Reason: Russian has no picture mapping (that is the images packs' own item, with its picture review), and
  unreviewed picture labels would be weaker than teacher-reviewed ones at the same cost. Words with no level are left
  out: the levels are the "words a learner meets" gate, as JMdict's priority marks are for Japanese.
- **R13.4 The Russian inputs are read from a local `russianpacks` build** (`--ru <dir>`: `ru-words`, the two OpenRussian
  meaning packs, `ru-levels`), since none is in git; the committed batches keep only the words and the answers, so
  `build-topic-labels.mjs --check` needs no data. Coverage is reported by `topic-coverage.mjs --ru <dir>` (100 % of
  A1–B1 in this build); CI checks that every batch word has a label.
- **R13.5 The Sources page credit names OpenRussian** ("qinqin topic labels": attribution and the notice
  `sources.core.topicLabels` in every catalogue, read by reviewer agents). Reason: the labels are keyed to OpenRussian's
  words under CC BY-SA 4.0.

### R17 builder rulings (2026-12-21, #726)

- **R17.1 The theme decks are a new pack type, `decks`, not a levels pack** (ruling 8.7). A levels pack's scheme feeds
  far more than level decks: the level badges of lookups, search, the word page and the card browser's filter, the
  level check and the known-level settings, the study plan, the course fill and the derived character levels, and its
  import keeps one membership per word and scheme (the lowest level), so идти́ could not be in both the motion and the
  aspect deck. Keeping a scheme out of all of these would be a flag read in about ten places; a deck pack is one
  registry table, two routes (`GET /api/deck-packs`, `GET /api/deck-packs/{id}`) and one section of Ready-made decks
  (`docs/contracts/deck-packs/`, contract 246, migration 144; renumbered at merge). Reason: no level badge that is not a level, and the smallest mechanism.
- **R17.2 A deck's words are resolved when it is asked for**, by `ru-words` entry key, then by form and reading; nothing
  is stored per word. Reason: the pack may be installed before or after its dictionary, a rebuilt `ru-words` shows at
  once, and a stress homograph (за́мок, замо́к) is told apart only by its key.
- **R17.3 A learner's copy is an ordinary deck** with the id `d-thm-<slug(packId)>-<fnv1a32(packId NUL deckId)>` and the
  existing level source variant (`{type: "level", packId, level: <English title>}`, "Copied from ru-decks · Numbers").
  Reason: no sync-row change for a label; level milestones key on `d-lvl-` ids, so a copy counts for none.
- **R17.4 A deck may carry a short note** (English and German) on its page; cards carry none. Reason: a deck lists
  dictionary forms (извини́ть for извини́те, ребёнок for де́ти) and the teachers asked for that to be said once; what
  teaches a false friend is the meaning on the back.
- **R17.5 The meanings the decks show are corrected in `gloss-overrides.tsv`, not in the pack** (205 lines in three
  rounds), and two stresses in `stress-overrides.tsv` (до́брый ве́чер, роди́тели; the topic label and the level placement
  of до́брый ве́чер follow the new key). Reason: §4 and ruling 778.1; the false friends' own meanings repeated the trap
  (ко́нкурс "Konkurs", мармела́д "Marmelade", нове́лла "novel"), so the decks could not ship without them. The vulgar
  senses of класть shown on an aspect card got their labels (owner ruling of 2026-12-21: labelled, never removed).
- **R17.6 Titles and notes in English and German only**; other interface languages show the English ones, as the
  course does (§9.3). Reason: the decks are for English- and German-speaking learners; a Japanese title would need its
  own review.
- **R17.7 The aspect deck is a reviewed frequency list**: the imperfective–perfective pairs `ru-words` records, ranked
  by the subtitle-corpus rank of the pair's rarer verb, minus the reviewers' removals (subtitle artefacts such as
  убива́ть — уби́ть, delimitatives and non-pairs, конча́ть — ко́нчить for its vulgar sense) plus their additions (закрыва́ть
  — закры́ть, класть — положи́ть, учи́ть — вы́учить …), exactly 100 pairs. Its title says "common", not "most frequent".

### R15 builder rulings (2026-12-21, #724)

- **R15.1 Russian Starter stages are the picture letting go, not a script**: thresholds `[0, 2, 4]`, final stage 3:
  stage 1 the picture and the stressed word (the `stress` reading) on the front, stage 2 the stressed word with the
  picture as a hint, stage 3 the normal card; no romanisation stage (owner answer 9.2). The picture stays for two
  counted successes, since it is the only aid that fades. Reason: Cyrillic is the only script; the trainer (R10)
  teaches it. Contract 244 (`starter/stages.json`; renumbered at merge).
- **R15.2 A set word names its `ru-words` key** (`key`, resolved first through `lexicon.Store.KeyedWord`, then the form
  and reading). Reason: the stressed reading cannot choose between entries (R5a.4): writing resolves писать to пи́сать
  ("to pee") as readily as to писа́ть, and бе́лый to the noun. The key is optional, so the zh/ja sets and the shared-deck
  resolver are unchanged (`starter.KeyedResolver`, an optional interface).
- **R15.3 The set carries a German review gloss** (`glossDe`) beside the English one; neither is shown. The card's back
  and the word list show the installed meaning pack's meaning in the workspace's meaning language
  (`lexicon.PreferredDisplayGloss` with the gloss preference), so no display gloss field was needed; the German gloss
  states for the review (and German learners' reviewers) which sense the word and picture stand for, and is unique in
  the set like the English one.
- **R15.4 Pictures for Russian are hand-made map rows keyed by the `ru-words` key** in `scripts/images/<pack>/manual.tsv`
  (88 OpenMoji, 62 Mulberry); `build-picture-map.mjs` keeps manual rows of a language it has no committed dictionary
  for, and the Starter tests check them against a committed cut of the packs (`server/internal/starter/testdata/ru`,
  rewritten by `TestWriteRussianFixture`). Reason: `ru-words` is a remote pack, and the matcher's English-gloss rules
  were made for CC-CEDICT and JMdict; a Russian matcher is a follow-up with R13's topic labels.
- **R15.5 The pool is the A1–A2 words of `ru-levels` only**: 150 picturable words fit in it; words the teachers wanted
  from higher levels (де́рево, пти́ца, ло́шадь, мо́ре) are listed as wanted in `REVIEW.md`. Alcohol (пи́во, вино́) is left
  out, as in the Chinese and Japanese sets; гуля́ть waits for a correction of its German meanings.

### R9 builder rulings (2026-12-21, #722)

- **R9.1 Three drills, `genders`, `aspect-pairs`, `case-endings`, shown by the profile.** `genders` applies where
  `genderAid` is `grammar` (the article drill keeps `article`); the other two where the new profile member
  `grammarDrills` lists them (Russian only; `languages/profiles.json`, Go `lang.Profile`). Items: the noun or verb's
  entry id, and `<entryId>:<case>` for the case drill. Contract 248. Reason: one id per skill,
  so the notebook and the schedule keep them apart; a profile member instead of a language check in the web code.
- **R9.2 Nouns and the singular only; no adjectives, no verbs of motion yet.** The case drill reads the noun's
  `declension` attr; adjective tables and идти́/ходи́ть are follow-ups. Reason: the plan allows "later if time"; one
  form per case in the singular keeps the buttons at three to six.
- **R9.3 The 100 aspect pairs are the teacher-reviewed list of the `ru-decks` aspect deck (#726)**, copied into
  `grammarData/ru.json` (project data, CC BY 4.0, `humanReviewed: false`). A verb matches a pair by its stressed
  spelling and its aspect (пи́сать is not писа́ть; the perfective проводи́ть "see off" is not the listed one). Wrong
  choices are drawn from the other pairs: same aspect as the answer, reflexive like the answer, never a dictionary
  partner of the asked verb, never есть or проводи́ть, five look-alike guards (встать/стать, назва́ть/звать, стать for
  начина́ть), and one with the same ending where there is one (вы́брать for брать). Reason: teacher review round 1
  (adjudicated): the prefix contrast is what the drill trains; homographs without a gloss on the buttons are noise.
- **R9.4 One frame per case, the same for every noun** (teacher review: five rounds, two teachers and an adjudicator,
  `grammarData/REVIEW.md`): Э́то для ___. / Мы ра́ды ___. / Расскажи́ про ___. /
  Что с ___? / Мы говори́м о ___., with о → об and с → со decided from the answer form and shown in the question.
  Reason: round 1 found У меня́ нет, Я скуча́ю по, Я ви́жу and Я интересу́юсь odd for many nouns (по + dative reads as
  a fixed phrase, Я ви́жу fails for abstract and time words); the adjudicator chose frames that fit almost every noun,
  and per-(word, case) skips for the rest, over frame variants by animacy (calmer screen, less to review).
- **R9.5 One right form per case question.** For the genitive and the prepositional a form in -у/-ю (partitive,
  locative) never counts; a prepositional whose forms differ only in stress takes the dative's stress (о две́ри); a
  noun with a form of two vowels or more without a stress mark or ё (a gap in the data, мороженом) is not asked.
  Reason: round 1: variants such as но́су for the genitive are spelled like another case's button, so accepting them
  made a "wrong" button right.
- **R9.6 Skip lists with scopes, by the word's letters** (`all`, per drill, per case), **and an allow-list for the
  dative** (`askOnly`: 99 A1–B1 nouns for people, animals, food and drink, weather and seasons, meals and events,
  messages and gifts). Reason: numerals, adverbs and greetings tagged as nouns are wrong in both drills; глава́ (m and
  f) only in the gender drill; Э́то для понеде́льника only in one case. Bare Мы ра́ды ___ fits few nouns, and a skip
  list cannot foresee the nouns above B1 a learner studies (round 4: the B1 skip list leaked); a missing dative
  question is better than a wrong sentence.
- **R9.7 Starter goals**: the words goal gains `drill:genders` and `drill:aspect-pairs`, the reading goal
  `drill:case-endings`. Reason: gender and aspect are word knowledge; cases are what reading needs.
- **R9.8 No translation line under the frame.** Reason: adjudicated (round 1): the frames are A1–A2 and a line in
  three reviewed languages is more screen and more to review.

### Owner rulings (2026-12-21): rude labels in the app (#789)

- **2026-12-21 (owner): vulgar words, slurs and vulgar meanings stay in the dictionaries, labelled and never first;
  common slang counts as a normal meaning, labelled but not folded and kept in place.** (#789 comments; also recorded
  by #783/#784 for the packs.)
- **#789.1 The app reads rude labels in English and German, from the notes at a gloss's start or end**
  (`docs/contracts/senses`, `labelWords`, the label audit `glossMarks`): slur (… slur, homophobic, racist,
  diskriminierend, rassistisch) > vulgar (vulgar, expletive, obscene, vulgär, obszön, ordinär) > derogatory (derog-,
  pejorative, offensive, disparaging, contemptuous, insult, abwertend, beleidigend, abschätzig, verächtlich,
  Schimpfwort). The Portuguese packs (#779) use the same Wiktionary labels; there is no Portuguese-only label.
  Reason: the packs keep Wiktionary's labels as written (#783); the review below.
- **#789.2 Register labels stay in place: slang, colloquial, salopp, derb, coarse, crude, rude.** The German
  lexicographer agents put derb with vulgär; the adjudicator overruled them (derb is not vulgär on Duden's scale;
  English Wiktionary labels the same Russian senses "colloquial", so folding derb would split English and German
  learners). Reason: the owner's slang decision; one register per Russian meaning whatever the interface language.
- **#789.3 A slur has its own, strongest mark and chip** ("slur", „diskriminierend“, 「差別語」). Reason: both Russian
  teachers (blocking): "derogatory" put хохол beside мент.
- **#789.4 Qualified, negated and diminutive labels do not fold** ("sometimes derog.", "non-derogatory", "pejorative,
  diminutive"); a slur stays one when qualified; "usually", "now", "mildly" are no qualifiers. A label decides over
  the explicit words; "obscene" left the explicit words. Reason: the teachers' review (blocking points on
  домишко, баба, rapariga, непристойный), adjudicated.
- **#789.5 The fold names what it hides** ("Show 1 more meaning · vulgar"). Reason: both Russian teachers' first
  point (кончать "to finish" with a hidden vulgar sense).
- **#789.6 Search from a meaning ranks words found only by a rude meaning last, tagged, showing that meaning**
  (server and device). Reason: a row that shows "to finish" with a "vulgar" tag would mislabel the plain meaning.
- **#789.7 A word shown without any meaning carries no label.** Nothing in a language-only pack says a word is a slur;
  `ru-words-wiktionary` words always have their labelled meanings in `enwiktionary-ru-en` (one extract), and the Top
  decks keep мат and slurs out (stoplist). Labels for such words, with мат word families in the stoplist, are a
  follow-up (`docs/contracts/senses/REVIEW.md`). Reason: no data to label them with; no guessing.
- **#789.8 Contract 240** (235–238 are taken by the open #759, #760, #779 and #777; 239 is kept for R7, #719).

### #799 builder rulings (2026-12-21)

- **#799.1 A `first` line moves its gloss to the front of its sense, not only the sense to the front** of the word
  (`gloss-overrides.tsv`). Reason: a card shows the first gloss of the first sense, so moving the sense alone left
  нога́ (de) as "Fuß; Bein" and the line's gloss second; test seen red first (`TestGlossOverrides`).
- **#799.2 Hand notes on glosses that are themselves offensive are `label` lines with the labels slur (en),
  diskriminierend and beleidigend (de)**, read by the senses rule as its slur and derogatory marks (#789.1, #789.3);
  like the other coarse labels they move the gloss after the neutral senses, and the neutral word (en "Black person",
  de „Schwarzer“) comes first. The gloss itself stays (owner, 2026-12-21: slurs stay, labelled, never first). Reason:
  no new field and no contract change; the app already folds and tags these labels.
- **#799.3 `dewiktionary-ru-de` writes an English Wiktionary "slur" tag as „diskriminierend“, not „beleidigend“.**
  diskriminierend names beleidigend's kind, one way only (as a slur label names offensive in English), so a sense
  labelled both shows „diskriminierend“ once. Reason: the senses rule reads „beleidigend“ as derogatory and
  „diskriminierend“ as a slur (#789.3); German learners now get the slur chip as English learners do.

### R16 builder rulings (2026-12-21, #725)

- **R16.1 A Russian text or example carries its stress as a reading.** A unit text may give `titleReading` and
  `reading` (its title and body with U+0301), an example's `reading` is its text with marks, and the parser checks that
  stripping the marks gives the text back exactly, in a language whose profile has a stress reading only. The client
  draws them with `StressedText` and shows no reading line or ruby for a reading written in the word. Reason: R14.1's
  rule for the grammar examples; the stress is reviewed with the text, and running-text stress from the server leaves
  ambiguous forms unmarked (ruling 8.5), which a course text written for learners need not.
- **R16.2 ≈ B1 is filtered by a `skip` list in the course, not in `ru-levels`.** The course names the written forms of
  the level words its fill leaves out (22 after the teacher review: military, literary and bookish words, a register
  problem such as ку́шать, and variants such as об, ко, чтоб); they are no candidates, not unplaced. The teachers kept
  война́, а́рмия, власть, па́ртия, сове́тский, бог and уби́ть, which B1 learners meet in news and conversation. Reason:
  R5b's follow-up; the level decks keep OpenRussian's B1, only the course chooses.
- **R16.3 The grammar lessons in German come through `grammarLanguages`.** The course names `ru-grammar` per point and
  maps it to `ru-grammar-de`; a filled grammar lesson carries `in` (the German point and whether it is installed), and
  the player opens the one of the interface language. Tests keep the English gap items. Reason: owner answer §9.3
  (German first-class) without a per-workspace explanation-language setting, which R14.3 leaves for later.
- **R16.4 One course with English and German titles, notes, checks and translations**, CC BY 4.0 like the other
  courses: its `skip` list names a few common words, not a copy of the level list. `TestBundledCourses` checks that
  every title, note, check and translation has both languages.
- **R16.5 The four-new-word check counts an unknown word of a space-separated language as one new word** (a name such
  as А́нна or Макс), not one per letter; zh and ja are unchanged. The check ran on a local build without OpenCorpora,
  where pronoun forms (меня́, мне, тебе́) are words of their own and count as new: stricter than the real packs.
  Multi-word level entries (до свида́ния, до́брое у́тро) are not matched in running text, so texts do not rely on them.
- **R16.6 The letter units open the Cyrillic trainer's overview** (a script lesson with `scripts: ["cyrillic"]`, no
  characters): the course groups the letters for teaching (familiar, false friends, new shapes, new sounds, я ё ю and
  the signs) and the trainer keeps its own groups and progress. No sentence-building lessons in Russian (free word
  order, R14.2). Reason: no new trainer route in the course item; R10 (#760) owns the trainer.
- **R16.7 Unit order and grammar placement follow the teacher review** (REVIEW.md): ≈ A2 counts before dates and time
  expressions, pronoun cases first; ≈ B1 starts with the plural cases and goes polite бы → е́сли бы → что́бы. A unit
  that gets overflow words is titled for what it holds (a2-nature "Animals, numbers and more").
- **R16.8 Contract 247** (renumbered at merge: #803, #805, #813 and #816 took 243–246; `fillFormat` is `fill:247`).

### R20 builder rulings (2026-12-22, #729)

- **R20.1 One spec walks the path on fixture packs**, `apps/web/e2e/tests/russian-path.spec.ts`: the Russian Reader
  and course fixtures with the bundled `ru-course` and `ru-grammar(-de)`, no remote pack. The learner makes the
  workspace in Settings, plays the start section's first note and the first letters unit's Script lesson through the
  player, practises a Recognise round in the trainer, is then placed into ≈ A1 by the placement event (the rest of
  the start section is more of the same, and `courses.spec.ts` goes through the exams), plays the first word lesson,
  looks up книгами in the Reader and adds it to the course's deck, and studies that deck. Reason: the issue's path,
  with nothing that waits for the owner's upload; each step's details stay in its own spec.
- **R20.2 New shots only where the path had none**: the trainer's page (`cyrillic-overview`) and a letters unit's
  Script lesson (`ru-course-script`), as new screens of the existing Cyrillic and course shot specs. No other
  baseline was regenerated. Reason: every other screen of the path already had baselines from its item.

## 9. Owner answers (2026-12-20)

1. **Levels source:** OpenRussian's levels. The owner's local session exports `words` with `rank` and `level` and
   reads the licence statement there (Appendix A.2). If it is CC BY-SA 4.0, the levels are used, labelled "OpenRussian
   levels (not official ТРКИ)". If the licence is unclear, the project estimates ≈ A1–B2 from frequency with teacher
   placement, labelled "estimated".
2. **Romanisation:** only inside the Cyrillic trainer, as a learning aid. None in the dictionary, the Reader or on
   cards.
3. **Explanations in English and German now.** The grammar lessons (R14) and the course (R16) are written with both
   English and German explanations in this run: `ru-grammar` (English) and `ru-grammar-de` (German), and the course's
   titles, notes and text translations in both. The German prose is reviewed twice over: by the Russian teacher
   agents (as teachers of German-speaking learners) for the Russian and the teaching, and by two native German
   reviewer agents for the German.
4. **Russian interface:** not in this plan. The interface stays en/de/ja; a Russian interface would be its own issue.

The proposed rulings of §8 stand as the plan's rulings, including the letter badge (Я) for the workspace (8.8) and no
natural server voice for Russian in this run (8.9).

## Appendix A. Prompts for the owner's local session

**A.1 Build and pin the Russian packs (after R2/R3/R4/R6 tools are in `develop`).**

> In qinqin (`develop`), build the Russian data packs and open a data PR. First try the `russian-packs` workflow
> (`gh api` dispatch on a branch from `develop`); if it fails to reach a host, run the same steps here. Read each
> licence again from the source's own page at download time and write what it says, the URL, size, SHA-256 and the
> date into the pins and `ATTRIBUTION.md`, as #558 and #694 did. Inputs: OpenRussian
> (`github.com/Badestrand/russian-dictionary` at the pinned commit), OpenCorpora `dict.opcorpora.xml.zip`
> (opencorpora.org/?page=downloads; CC BY-SA 3.0, accepted), the kaikki.org extracts of Russian from English
> Wiktionary (kaikki.org/dictionary/Russian/) and from German Wiktionary (kaikki.org/dewiktionary/Russisch/),
> FrequencyWords `content/2018/ru/ru_full.txt` at the pinned commit, and Tatoeba's per-language `rus`, `eng`,
> `deu` and the `rus-eng`, `rus-deu` links. Run `go run ./tools/russianpacks build …` from `server/`, check the
> `REPORT.md` and `gaps.tsv`, build the release zips with `go run ./tools/datapacks pack --release data-<date>`,
> upload them to the pre-release, add the pins to `plugins/data/remote-packs.tsv` (language `ru`, gloss `-` for
> language-only packs, `de` for the German meaning packs), run `make data` and `QINQIN_REAL_DATA_TESTS=1 go test
> ./cmd/qinqin -run RealPacks`, and open the PR into `develop`. Stop and ask if any licence reads differently from
> `docs/sources.md`.

**A.2 OpenRussian levels and rank.**

> Open the OpenRussian database linked from `github.com/Badestrand/russian-dictionary`'s README (TogetherDB
> `russian3`, table `words`). Read and save the licence statement shown there and on openrussian.org (about, terms).
> If it is CC BY-SA 4.0, export `words` with its id, bare form, accented form, `rank` and `level` as CSV, note the
> date, size and SHA-256, and put the CSV in a new folder outside the repository. Do not export user data or
> anything not under that licence. Then give the path to `go run ./tools/russianpacks levels --openrussian-words
> <csv>` and open a PR with `ru-levels`. If the licence is unclear, stop and report.

**A.3 Lingua Libre audio (local-only).**

> Build `commons-audio-ru` the way `commons-audio-zh/ja` are built (docs/sources.md "Wikimedia Commons and Lingua
> Libre"), for the words of `ru-words` that have a Lingua Libre recording, checking each file's licence; keep it
> local-only (never in git or a release).

**A.4 Licence checks that need the open web.**

> Read and record, without downloading data: FreeDict deu-rus and rus-deu (freedict.org, the TEI header's licence);
> the MODEL_CARD of each Russian Piper voice (huggingface.co/rhasspy/piper-voices, `ru/ru_RU/*`) and the dataset it
> names; Atkinson Hyperlegible Next's and PT Sans's OFL files and Cyrillic coverage. Report the findings for
> `docs/sources.md`; bundle nothing.
