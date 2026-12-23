# Portuguese plan: European Portuguese dictionary, forms, pronunciation, starter course and ready-made decks (2026-12-20)

It plans **European Portuguese (pt-PT) as a full study language**: the data packs, IPA as the pronunciation aid,
lemmatising (with clitics), the word page and cards, the starter course (Starter mode set, course, grammar
lessons), frequency and level lists, ready-made decks, sentences, audio and fonts. It starts from issue **#732**
and the owner's decisions of 2026-12-20. Merging, tagging, publishing data releases and pinning stay the owner's.

Read against `origin/develop` at `8c4e455b1` (after #706, CC BY-SA 3.0 accepted). The **Russian plan** (PR #707,
`docs/superpowers/plans/2026-12-20-russian-plan.md`, items #708–#729) is the template: it builds the engine
pieces a second space-separated, inflected language needs (profile fields, language-only and one-pair packs, the
form index, the course engine for a non-Han language). This plan **does not build them again**; each item below
names the Russian item it waits for and plans only what is Portuguese.

## 1. Goal and owner decisions so far

**Goal.** Someone with no Portuguese can make a Portuguese workspace with English or German meanings, learn how
European Portuguese sounds from its spelling, follow a reviewed course from the first sounds to about B1, read
real Portuguese from Portugal in the Reader with lemma lookups (including clitic forms like *chama-se*,
*dar-lhe-ei*), and study from ready-made decks (Starter words, levels, Top 500/1000/2000, course units, Portugal
vs Brazil words), all from data whose licences are recorded, and never be taught Brazilian Portuguese as the norm.

Owner decisions (2026-12-20, #732):

1. Portuguese is a study language; the variant taught is **European Portuguese (Portugal)**. Brazilian-only words,
   senses and spellings are **marked as Brazilian**, never taught as the norm.
2. **One language pair per dictionary pack** (pt→en, pt→de). No pack carries meanings in two languages.
3. **Shared data in its own language-only packs** (forms, grammar tags, IPA, levels, frequency).
4. **CC BY-SA 3.0/4.0 or more permissive** data with clear notices; unclear licences are never bundled.
5. **Everything learners see in Portuguese is reviewed by subagents acting as native European Portuguese
   teachers** (two teachers and an adjudicator, `REVIEW.md`, `humanReviewed: false`).
6. **Grammar and course explanations in English and German.**
7. **No Portuguese interface** in this run.
8. Tie-breakers (as for Russian): licensing first, then the best UX; calmer/simpler screens.

## 2. What exists and what Portuguese lacks (survey)

| Area | Where | State for `pt` | Gap (and the Russian item that closes the engine part) |
|---|---|---|---|
| Language profile | `server/internal/lang/profile.go:51`, web `apps/web/src/lib/languages/profiles.ts`, fixture `docs/contracts/languages/profiles.json` | **No `pt` profile**: `pt` falls to the `*` fallback (ScriptOther, so `FitsScript` does not even check Latin for it through the profile; `script.go:13` lists `pt` as Latin separately) | A `pt` profile: ScriptLatin, `Readings: []`, spaces, `plainKinds`, decks+levels, plus R1's (#709) new fields (typed folding, gender aid, word counts, compound splitting off) |
| Study-text `lang` | `apps/web/src/lib/i18n/lang.ts` `studyLang` (bare `zh` → `zh-Hans`) | `pt` stays `pt` | `pt` → `pt-PT` so screen readers, hyphenation and voices pick European Portuguese |
| Device voice | `apps/web/src/lib/audio/player.ts:47` `deviceVoiceFor` (preferred region `cn` for zh, `jp` for ja, else the **first** voice of the language) | A bare `pt` may get a **Brazilian** voice (most devices list pt-BR first) | Preferred region `pt` for Portuguese; the Android shell's native speech asked for `pt-PT`; "no European Portuguese voice" hint when only pt-BR exists (Q-free: ruling 8.9) |
| Workspace emblem | `languages/index.ts:14` `FlagKind` (`cn`, `jp`, `es`, `de`, `globe`) | globe | A Portugal flag (ruling 8.8) |
| Search | `lexicon.Store.Search`, offline search, fixture `offline/search.json` | Case folding only | Diacritic-insensitive (`cafe` finds *café*, `acao` *ação*, `c` matches `ç`); pre-1990 and Brazilian spellings lead to the pt-PT headword (*acção*, *econômico* → *ação*, *económico*). Engine: R1 (#709) folding as a profile field; data: P2's spelling links |
| Typed answers | `languages/typedSpelling.ts` (German only) | Exact match | Diacritic slip accepted and corrected **unless the slip is another word** (*avô/avó*, *e/é*, *por/pôr*, *pode/pôde*); pre-1990 and Brazilian spellings accepted and corrected with a label (ruling 8.6). Engine: R1 |
| Lookup words | `server/internal/lookup/words.go:46` (`-` joins letters into one word; German compound cover, `MinPartRunes 3`) | `chama-se`, `dar-lhe-ei`, `guarda-chuva` are one token, then German-style compound splitting would cut them | Whole hyphenated entry first (*guarda-chuva*, *pequeno-almoço*); else **clitic split** (enclisis and mesoclisis); compound cover off for `pt` (profile field from R1) |
| Lemmatising | `server/internal/lemma`, `plugins/data/de-lemma` (rules-json, CC BY 4.0), Russian `lemma-forms` pack format and Deinflector (R3, #716) | Nothing | `pt-forms` (form index, R3's format) + `pt-lemma` (rules-json: clitics only). Verbs have ≈ 50–70 forms each; contractions (*do*, *na*, *pelo*, *daquele*, *à*) are dictionary entries |
| Readings / pronunciation | Entry header `apps/web/src/lib/entry/Readings.svelte` already lists reading type `ipa` (German packs write it: `server/tools/germanpacks/dict.go:39`) | — | IPA (Lisbon) as a reading of type `ipa`, like German. **Font gap (checked today with fontTools):** Figtree and Atkinson Hyperlegible have **no IPA glyphs** (ɐ ɨ ɾ ʃ ʒ ɲ ʎ ɛ ɔ ˈ ʁ ɫ β ɣ missing); OpenDyslexic has them. German IPA already falls back to the device font (P12) |
| Inflection tables | `docs/contracts/inflection/`, `lib/entry/inflection.ts`, Russian extension in R2 (#710) | — | Portuguese shape: 6 persons × the indicative, conjuntivo, conditional, imperative (affirmative and negative), **personal infinitive**, gerund, participle; nouns/adjectives gender × number; *vós* folded as "archaic/regional" |
| Gender aids, drills | `aids/genders.ts`, der/die/das drill (#703), Russian drills R9 (#722) | German only | o/a gender drill, plural drill (*-ão → -ões/-ães/-ãos*), conjugation drill; ser/estar later |
| Dictionary packs | `glosses-json` with several senses and `glossLanguage`, language-only base packs: R2 (#710) | — | `pt-words`, `enwiktionary-pt-en`, `dewiktionary-pt-de` |
| Pack builders | `server/tools/germanpacks` (kaikki reader `wikt.go`, FrequencyWords `freq.go`, Tatoeba `tatoeba.go`, `gaps.go`), `.github/workflows/german-packs.yml`; `russianpacks` + `russian-packs.yml` (R2) | — | `server/tools/portuguesepacks` and a `portuguese-packs` workflow; the kaikki reader shared with germanpacks rather than copied (P2) |
| Remote packs | `plugins/data/remote-packs.tsv` (`language`, `gloss` columns), `seedchoice` | — | `pt` rows, `gloss` as R0 (#708/#730) settles it |
| Writing-system trainer | `features/scripts/` | Latin needs no script trainer | None. The "letters" part of the start is a **sounds-and-spelling** section in the course (P10), not a trainer |
| Starter mode | `server/internal/starter/sets/starter-{zh,ja}.json`, Russian `starter-ru.json` (R15, #724) | None | `starter-pt.json` |
| Courses | `server/internal/courses`, non-Han course engine changes in R16 (#725) | None | `pt-course` |
| Grammar lessons | `zh-grammar`, `ja-grammar`, `de-grammar-hr`, `scripts/build-grammar-pack.mjs`; `ru-grammar(-de)` (R14, #714) | None | `pt-grammar` (English) and `pt-grammar-de` (German), Portuguese grammar terms as used in Portugal (*conjuntivo*, *complemento direto*) |
| Frequency, Top decks | `server/internal/freq/top.go`, `flashcards/decks/starterDecks.ts` | None | `pt-frequency`; **Top decks must skip Brazilian-only entries** (P5a, a small `top.go` change) |
| Level decks | `systemDecks.ts`, `ReadyDecks.svelte` | None | `pt-levels` (estimated, Q2) |
| Sentences | Tatoeba packs per pair | None | `pt-sentences-tatoeba-en`, `pt-sentences-tatoeba-de`, filtered for European Portuguese |
| Audio | `commons-audio-zh/ja` local-only, Russian R18 (#727) | None | `commons-audio-pt`, **speakers from Portugal only**, local-only |
| Natural voice | Kokoro (ja/zh); Piper rejected for zh/ja; Russian ruling 8.9 | None | Device voice only (pt-PT voices ship on Android, iOS/macOS, Windows) |
| Fonts | Figtree / Atkinson / OpenDyslexic | **Checked today:** all three cover every Portuguese letter (ã õ ç á à â é ê í ó ô ú and capitals) | Only the IPA gap above |
| Reader sources | Gutenberg (`library/sources/gutenberg/gutenberg.go:135`, de only; Russian adds ru in R1) | None | Gutenberg `pt` with an "older spelling" note (most Portuguese texts there predate 1945/1990) |

## 3. Sources and reachability

Tested today from this cloud session (`curl`, 15 s): **kaikki.org, dumps.wikimedia.org, pt.wiktionary.org,
downloads.tatoeba.org, tatoeba.org, linguateca.pt, dicionario-aberto.net, unitexgramlab.org,
label.tecnico.ulisboa.pt, lingualibre.org, commons.wikimedia.org, huggingface.co, freedict.org,
instituto-camoes.pt, portaldalinguaportuguesa.org, voc.cplp.org, opus.nlpl.eu: blocked** (proxy). **raw.githubusercontent.com
and `git ls-remote`/`git clone` of github.com: reachable** (github.com HTML pages and `gh api` for repositories
outside this session: refused). GitHub Actions runners reach all of them (the german-packs workflow downloads
kaikki.org and Tatoeba).

| Source | Use | Licence (as read) | Variant | Reach |
|---|---|---|---|---|
| **English Wiktionary** via kaikki.org (`kaikki.org/dictionary/Portuguese/`, wiktextract JSONL) | **Main source**: headwords, POS, gender, plurals/feminines, full conjugations (`forms`), senses with labels (`tags: Brazil / Portugal`), alternative and superseded spellings (pre-AO1990, Brazilian standard spelling), **IPA by `{{pt-IPA}}`** for Brazil and Portugal; English meanings | CC BY-SA 4.0 / GFDL (dual; we use CC BY-SA) | Both, **labelled** per sense, spelling and pronunciation | Actions / local |
| **German Wiktionary** via kaikki.org (`kaikki.org/dewiktionary/Portugiesisch/`) | pt→de meanings, gender, IPA; German Wiktionary's **German** entries' *Übersetzungen* tables give Portuguese translations (inverted into pt→de, P4) | CC BY-SA 4.0 / GFDL | Labels such as *brasilianisch*/*Brasilien*, *europäisches Portugiesisch*: to measure on the extract | Actions / local (germanpacks already reads the format) |
| Portuguese Wiktionary (pt.wiktionary) | Fallback only: its *Flexão* and conjugation tables, Portugal/Brazil marks, *Tradução* sections | CC BY-SA 4.0 / GFDL | Both, marked | Blocked here; kaikki's `ptwiktionary` extract **to check at pin time**, else the #558 dump reader (local) |
| **FrequencyWords** `hermitdave/FrequencyWords` @ `525f9b5`, `content/2018/pt/pt_full.txt` (9,531,379 bytes, SHA-256 `21ac5ba5…8f2f`) | `pt-frequency` (OpenSubtitles 2018) | README (read today via raw GitHub): "MIT License for code, **CC-by-sa-4.0 for content**" | **`pt` is European** (checked today on the 50k lists: *comboio* 1,307 vs *trem* 7,140; *autocarro* 1,521 vs *ônibus* 11,732; *equipa* 425 vs *time* 6,467; *telemóvel* 873 vs *celular* 8,162; *tu* 54, *estás* 58, *isto* 39; the separate `pt_br` list is Brazilian). Mixed pre/post-1990 spelling (*óptimo* 330, *ótimo* 989) | **Cloud** |
| **Tatoeba** `por`, `eng`, `deu`, links, `tags` | Two sentence packs (one per pair) | CC BY 2.0 FR (per sentence; some CC0) | **One `por` code for both variants, mostly Brazilian.** Filter in P6 | Actions / local |
| **Lingua Libre / Commons** | Word recordings, per-file licence | Per file (mostly CC BY-SA 4.0) | Speaker's place in Lingua Libre's speaker data; **only speakers from Portugal** | Local only, never bundled |
| OpenWordnet-PT (`own-pt/openWordnet-PT`, `git ls-remote` ok) | Not planned (synset-level, Brazilian-leaning; a possible later pt→en fill) | **CC BY 4.0** (LICENSE read today via raw GitHub); built on Princeton WordNet 3.0 (WordNet licence) | Brazilian-leaning | Cloud |
| **MorphoBr** (`LR-POR/MorphoBr` @ `ccd83db`, release v2026.11) | Would be the best full-form lexicon (≈ 10.9M form/analysis pairs, **both varieties**, mesoclisis and enclisis generated) | Repository: **Apache 2.0** (LICENSE read today). But its README "Sources" says it is **derived from Unitex-PB's DELAF-PB** (Unitex lingua licence: **LGPLLR**, read today) and **FreeLing's Portuguese dictionary** (FreeLing `COPYING`, read today: AGPL unless listed, and the Portuguese dictionary is not listed), itself from LABEL-LEX. **The relicensing chain is unclear → not bundled** (ruling 8.3) | Both | Cloud (not used) |
| DELAF-PB / Unitex-PB | — | LGPLLR (not on the accepted list) | Brazilian | Not usable |
| LABEL-LEX (IST Lisbon) | — | Not read (blocked); research distribution, expected restrictive; **to read at pin time** | European | Not planned |
| CETEMPúblico / Linguateca (AC/DC) | Would give a European newspaper frequency list | Not read (blocked). Distributed by Linguateca for research under its own terms, **not an open data licence** as far as known: **to read at pin time**; derived counts are not bundled unless the terms say so | European | Not planned |
| Dicionário Aberto | — | Not read (blocked): **to read at pin time**. Monolingual (pt→pt), from Cândido de Figueiredo's 1913 dictionary in pre-1911 spelling: no use for pt→en/de or for learners | Old European | Not planned |
| FreeDict por-eng, deu-por / por-deu (WikDict sets from DBnary) | Possible pt→de fill-in | Not read (blocked); the WikDict sets are Wiktionary-derived (expected CC BY-SA 3.0), others vary: **to read at pin time** (Appendix A.4) | Mixed | Local check only |
| Piper `pt_PT` voice(s) (e.g. `tugão`) | Natural voice | Not read (blocked); Piper needs espeak-ng (GPL-3.0) as phonemiser and per-voice dataset licences: **to read at pin time**, not planned (ruling 8.10) | European | — |
| **CEFR levels**: Camões I.P. *Referencial Camões PLE*, QuaREPE, *Português Fundamental* | — | **Published, copyrighted reference works**: their word lists are not reproduced or derived from (as the ТРКИ minimums for Russian) | European | Not usable |
| Not usable | Priberam, Infopédia/Porto Editora, Michaelis, Aulete, Houaiss (proprietary); Portal da Língua Portuguesa / VOP / MorDebe (ILTEC; licence not read, not open as far as known); dict.cc, PONS, Linguee; DeepL/Google output | — | — | — |

## 4. Rules

All of the Russian plan's §4 rules apply unchanged, with Portuguese for Russian: licensing first (manifest,
`LICENSE`, `ATTRIBUTION.md`, `docs/sources.md`, `LICENSING.md`, `node scripts/check-sources.mjs`); one language
pair per meaning or sentence pack; shared data in `pt-*` language-only packs that no meaning pack repeats;
third-party bulk data is not rewritten (fixes go in committed skip/override files read by the builder); data runs
where it can reach (cloud builds tools against hand-made fixtures under `server/tools/portuguesepacks/testdata/`;
the `portuguese-packs` workflow or the owner's local session downloads); profile fields, not code comparisons;
unchanged repo rules (`AGENTS.md`, the v0.13.0 plan §4, contracts with fixtures on both sides and a
`ContractVersion` bump, fuzz every new server parser, never skip or loosen a test, merge `develop` in, one PR per
item, close issues by hand, screenshots with Portuguese text Day/Night, phone/desktop, en/de/ja). Portuguese adds:

- **European Portuguese is the norm.** Everything the project writes, chooses or orders (starter set, course,
  grammar, decks, level lists, Top decks, drill items, sentence selections) uses **pt-PT vocabulary, AO1990
  spelling as used in Portugal** (*ação*, *ótimo*, but *facto*, *receção*, *contacto*; ruling 8.5) **and pt-PT
  grammar** (*estou a fazer*, enclisis *chamo-me*, *tu* with second-person verbs, *o senhor/a senhora*).
  Brazilian-only items appear only in the dictionary and in running text, **labelled "Brazil"/"Brasilien"**, and
  in the one deck whose purpose is the difference (*Portugal vs Brazil*).
- **Variety data model.** `pt-words` carries a `variety` attr per entry and per sense: `PT` (Portugal only),
  `BR` (Brazil only), `pre1990` (superseded spelling, with the current form), none (common). It comes from
  Wiktionary's labels and alternative-form links; fixes go in `server/tools/portuguesepacks/variety-overrides.tsv`
  (reviewed by the teachers for the words project content uses).
- **Native European Portuguese teacher review (TR).** The Russian process (`server/internal/starter/sets/REVIEW.md`,
  `plugins/data/ja-course/REVIEW.md` pattern), with these reviewers (`claude -p --effort high`, no tools, whole
  item):
  - `pt-teacher-1`: a native speaker from Lisbon, fifteen years teaching *Português Língua Estrangeira* to adults
    (A1–B2, CAPLE exam preparation), strict about pt-PT usage, AO1990 spelling, clitic placement and register
    (*tu*/*você*/*o senhor*), and quick to flag Brazilianisms;
  - `pt-teacher-2`: a native speaker from Porto who lived in Germany, teaches Portuguese to German- and
    English-speaking adults and writes graded readers; checks the English and German glosses, false friends
    (*constipação*, *puxar*, *pretender*; *Bife*/*bife*), and the pronunciation notes and IPA;
  - `pt-adjudicator`: head of a PLE department at a Portuguese university, sees both reviews and the builder's
    hard facts (licence limits, what the fill cannot move) and decides every point;
  - the builder applies the decisions, re-runs checks, records rounds, changes and "not applied, and why" in the
    item's `REVIEW.md`; `humanReviewed` stays `false`; attributions say "reviewed by agents acting as native-speaker
    teachers, not yet by a person"; rounds repeat until the adjudicator has no blocking point.
  - German explanation prose is reviewed twice over (as Russian §9.3): by the Portuguese teachers for the teaching
    and by two native German reviewer agents for the German.
  - Interface strings keep the en/de/ja reviewer rule (`docs/wiki/Translating-qinqin.md`).
- **Shared tooling, not copies.** The kaikki.org reader, FrequencyWords reader, Tatoeba reader and gaps report move
  from `server/tools/germanpacks` into a shared `server/tools/internal/packkit` (or whatever name R2/#710 gives
  the Russian equivalent) the first time a second tool needs them; germanpacks' golden output must not change.

## 5. Work items

Each item is one agent and one PR, branched from the latest `develop`. "Cloud": a cloud session builds and tests
it fully. "Actions": the data comes from the `portuguese-packs` workflow. "Local": the owner's machine. TR = §4
teacher review. "Needs Rn (#n)" = the Russian item must be merged first; the Portuguese item adds only what is
listed.

### Wave 0

**P0. Licences and sources record** — Cloud.
- Scope: `docs/sources.md` section "Portuguese (European)" (the §3 table: used, rejected and why, the MorphoBr
  chain, the CEFR-list copyright note, the FrequencyWords variant check with the numbers above), `LICENSING.md`
  rows, `check-sources` rules for every `pt-*` pack id, `remote-packs.tsv` rows convention (`language pt`).
- Acceptance: `make docs-check` green; every §3 source with licence, URL, date read, or "to read at pin time".
  No TR.
- Needs: R0 (#708, PR #730) for the section layout and the one-pair wording in `plugins/data/README.md`.

### Wave 1 (parallel once their Russian items are in)

**P1. Portuguese language foundation** — Cloud.
- Scope: a `pt` profile (`ScriptLatin`, `Readings: []`, spaces, `plainKinds`, decks+levels, `WritingSystems: []`)
  in `profile.go`, `profiles.ts` and `profiles.json`, with R1's new fields set for Portuguese: typed folding
  `diacritics-checked` (ruling 8.6), compound splitting **off**, gender aid `o/a`, word counts on. `studyLang('pt')`
  → `pt-PT`. `deviceVoiceFor`: preferred region `pt`; the shell's native speech requests `pt-PT`; when only a
  pt-BR voice exists, it is used with a one-line hint in Settings → Voice ("No European Portuguese voice on this
  device"), never silently treated as pt-PT. Search folding (diacritics, ç) on the server and offline, with
  `offline/search.json` regenerated; typed answers per ruling 8.6 (the minimal-pair check reads the installed
  dictionary's headwords). `FlagKind` gains `pt` (ruling 8.8). Workspace creation offers Portuguese with meanings
  in en or de; `seedchoice` lists `pt`. Gutenberg `pt` with an "older spelling" note on its books.
- Acceptance: contracts (profiles, search, answers) with fixtures on both sides (*avô/avó*, *e/é*, *pôr/por*,
  *acção*→*ação*, *cafe*→*café*); vitest + go tests; German and Russian behaviour unchanged; voice-selection unit
  test with a pt-BR-first voice list; e2e: create a Portuguese workspace (en and de meanings). No TR.
- Needs: R1 (#709).

**P2. `pt-words` and the Wiktionary meaning packs** — Cloud (tool, fixtures) + Actions (packs).
- Scope: `server/tools/portuguesepacks build --enwikt <extract> --dewikt <extract> …` writes:
  - `pt-words` (dictionary `json`, language-only): one entry per Portuguese lemma from both Wiktionaries (English
    first, German adds lemmas English lacks): headword in **pt-PT AO1990 spelling**, POS, gender (incl. *m/f* and
    *uniform*), plural and feminine forms, **IPA of Portugal** as reading type `ipa` (ruling 8.1; Brazil IPA
    dropped; regional sub-accents dropped; several PT pronunciations kept in order), the `variety` attr, links
    from superseded and Brazilian spellings to the pt-PT headword (short entries "Brazilian spelling of
    *económico*", "spelling before 1990 of *ação*"), contractions as entries (*do* = *de* + *o*), and the
    conjugation/declension tables as attrs (inflection contract extended for Portuguese, §2);
  - `enwiktionary-pt-en` (`glosses-json`, pt→en) and `dewiktionary-pt-de` (`glosses-json`, pt→de): senses in
    Wiktionary's order **re-ordered so Portugal and common senses come before Brazil-only ones**, each sense's
    variety label kept (*rapariga*: "girl" first; the Brazilian sense labelled), keyed to `pt-words` by form +
    IPA-free key (R2's key rule);
  - `REPORT.md` (counts per variety, IPA coverage, lemmas with no meaning per pair);
  - `portuguese-packs` workflow (label `portuguese-packs` and by hand), modelled on `german-packs.yml` /
    `russian-packs.yml`: downloads both kaikki extracts, builds, uploads folders and release zips as artifacts,
    writes pin lines in the summary.
- Acceptance: hand-made fixtures of both extract formats (≈ 40 words: *ser*, *ir*, *pôr*, *dar*, *haver*; *pão*,
  *mão*, *alemão*, *cão*; *autocarro*/*ônibus*, *facto*/*fato*, *equipa*/*time*, *rapariga*, *ação*/*acção*,
  *económico*/*econômico*, *sede* [e]/[ɛ], *colher* verb/noun, *do*, *guarda-chuva*); golden output; parser
  fuzzed if new; the inflection contract's Portuguese fixtures read on both sides. TR of a 300-word sample (most
  frequent, all `BR`/`pre1990`-linked, all homographs) for variety labels and the PT IPA.
- Needs: R2 (#710) (`glosses-json` senses, language-only entries, importer order) and P0.

**P5a. `pt-frequency`** — Cloud (data reachable).
- Scope: FrequencyWords `pt_full.txt` at `525f9b5`; counts of a form added to every lemma it is a form of
  (`pt-words` tables now, `pt-forms` once P3 lands); pre-1990 forms (*óptimo*) counted for the AO1990 lemma;
  a reviewed stoplist (names, subtitle junk). **`freq/top.go`**: the Top 500/1000/2000 decks skip entries whose
  `variety` is `BR` or `pre1990` (a generic "not the taught variety" attr, so any language can use it).
- Acceptance: golden fixture; the Top decks appear for a Portuguese workspace with no Brazilian-only word; TR of
  the Top 500 (junk, vulgarity, Brazilianisms, missing core words), stoplist and reasons in `REVIEW.md`.
- Needs: R5a (#715) pattern, P2.

**P10. Sounds and spelling of European Portuguese** — Cloud. TR.
- Scope: Latin needs no script trainer; instead the content the course's start section opens (P16): ≈ 12 short
  pronunciation lessons in the grammar-pack format (`pt-grammar` points tagged `pronunciation`, en and de):
  stressed vs unstressed vowels and **vowel reduction** (*e* → [ɨ] or silent, *o* → [u], *a* → [ɐ]), open/closed
  *e*/*o* and the accents that show them (*é/ê*, *ó/ô*), nasal vowels and diphthongs (*ã*, *ão*, *õe*, *-em*),
  *s/z/x* → [ʃ]/[ʒ] at syllable end, *lh*, *nh*, dark *l*, *r/rr* [ʁ], *ch/x*, the written accents and stress rules,
  **reading IPA in this app** (the dozen symbols learners meet). Each with 5–10 words with IPA, glosses en/de,
  played by the device voice (Lingua Libre where present, P18).
- Acceptance: pack checks; TR rounds; `REVIEW.md`.
- Needs: R14 (#714) for the pack layout (can start against `de-grammar-hr`'s).

**P12. An IPA face** — Cloud.
- Scope: a reading-font slice that covers IPA Extensions and Spacing Modifiers (candidates, OFL only, pinned from
  GitHub: Charis SIL, Gentium, Noto Sans), used for `ipa` readings in every language (German gains it too) through
  `prepare-font-pack.mjs`; a render test for ɐ̃, ɨ, ʎ, ˈ, ̃ combinations.
- Acceptance: `check-sources` rule j; shots of Portuguese and German IPA in the entry header and on a card. No TR.
- Needs: R12 (#713) only if it changes the font-pack mechanism; otherwise none.

**P14. Grammar lessons (`pt-grammar` English, `pt-grammar-de` German)** — Cloud. TR.
- Scope: ≈ A1–B1, 80–110 points, **pt-PT grammar with Portuguese terms as used in Portugal**: articles and
  contractions, gender and plural (*-ão*), possessives with article (*o meu carro*), ser/estar/ficar, *tu*/*você*/
  *o senhor* and forms of address, presente, **estar a + infinitive** (Brazilian gerund labelled), pretérito
  perfeito vs imperfeito, *pretérito perfeito composto* (its pt-PT meaning), futuro and *ir* + infinitive,
  condicional and imperfeito for politeness, **clitic placement** (enclisis default; proclisis triggers: negation,
  questions, some adverbs, subordinate clauses), mesoclisis (recognise), *lhe*, imperative, presente/imperfeito/
  **futuro do conjuntivo**, **personal infinitive**, *por*/*para*, *a gente*, diminutives, comparatives,
  numbers, time. 4–8 examples each with IPA where it teaches something, translations (English in `pt-grammar`,
  German in `pt-grammar-de`). `authored/` + `scripts/build-grammar-pack.mjs --pack pt`; CC BY 4.0, the project's
  own selection (no Camões/QuaREPE text reproduced).
- Acceptance: pack checks; TR rounds until no blocking point; `REVIEW.md`; `COVERAGE.md`.
- Needs: R14 (#714).

### Wave 2

**P3. Form index and clitics (`pt-forms`, `pt-lemma`)** — Cloud (engine rules, fixtures) + Actions (pack).
- Scope:
  - `pt-forms` in R3's `lemma-forms` format, built from both Wiktionaries' `forms` (all conjugated forms incl.
    personal infinitive and *vós*; plurals, feminines; Wiktionary-listed diminutives), with grammemes; ambiguous
    forms list every lemma (*fui*: *ser*/*ir*; *foi*; *como*: *comer*/*como*; *sede*);
  - `pt-lemma` (rules-json, project-written, CC BY 4.0): **clitic rules** only, applied after the whole-word lookup
    fails: enclisis (*chama-se*, *diz-me*, *comprei-o*), the *-lo/-la* and *-no/-na* alternations (*amá-lo* →
    *amar*, *fê-lo* → *fez*, *dão-no* → *dão*), the dropped *-s* (*amamo-nos* → *amamos*), mesoclisis
    (*dar-lhe-ei* → *darei* → *dar*; *amá-lo-ia*); the popup shows the verb's lemma and the pronoun's entry;
  - `words.go`: for a `pt` token with a hyphen, try the whole token (*guarda-chuva*), then the clitic rules, never
    the German compound cover (profile field from P1).
- Acceptance: lemma contract fixtures (forms and clitics); parser fuzzed; `budget.json` limits; e2e: a European
  Portuguese paragraph in the Reader resolves each word. No TR (machine data); owner check on real text.
- Needs: R3 (#716), P1, P2.

**P4. German meanings fill-in** — Actions.
- Scope: German Wiktionary's Portuguese entries are far fewer than English Wiktionary's (to measure in P2's
  `REPORT.md`). Add to `dewiktionary-pt-de` the **inverted translation tables** of German Wiktionary's German
  entries (*Haus* → Portugiesisch: *casa*), keeping their Brazil/Portugal qualifiers, marked "from the German
  word's translations" in `ATTRIBUTION.md`; a `gaps.tsv` of frequent pt-PT lemmas with no German meaning. The
  English Wiktionary's English-entry translation tables fill `enwiktionary-pt-en` gaps the same way. FreeDict/WikDict
  only if A.4 finds a clear licence. An AI-written pt→de pack is **Q3**.
- Acceptance: fixtures; `REPORT.md` coverage of the 5,000 most frequent lemmas per pair, before and after. No TR
  for bulk data.
- Needs: P2.

**P5b. `pt-levels` (estimated)** — Cloud. TR.
- Scope (Q2): ≈ A1–B2 word lists estimated from `pt-frequency` (BR and pre1990 excluded), the course themes and
  teacher placement (the teachers move words between levels; they do not consult or reproduce the Camões lists),
  labelled **"estimated levels, not the official Camões / CAPLE levels"** in the manifest and the deck names, as
  the estimated JLPT words of #219. Words only.
- Acceptance: level decks appear under Ready-made decks; TR of A1–A2 in full and a B1/B2 sample; `REVIEW.md`.
- Needs: R5b (#718) pattern, P5a.

### Wave 3

**P6. Example sentences (European Portuguese only)** — Actions + Cloud (filter).
- Scope: `pt-sentences-tatoeba-en`, `pt-sentences-tatoeba-de` (one translation language each), filed under lemmas
  through `pt-forms`, at most five per word, shortest first, ≤ 200 characters. **Variety filter**
  (`server/tools/portuguesepacks/variety.go`): Tatoeba sentences tagged European/Portugal (tags export, to check
  at pin time) are kept; others are dropped when they show a Brazilian marker: a `BR`-variety word or spelling
  from `pt-words` (*ônibus*, *econômico*, *fato* as "fact"), **progressive *estar* + gerund**, **proclisis at the
  start of a sentence** (*Me diga*), *você* with an informal context the teachers listed, *a gente* is not a
  marker; neutral sentences are kept. A committed `skip.tsv` with reasons.
- Acceptance: filter fixtures (≈ 60 sentences, both varieties, neutral); report of kept/dropped counts; TR of the
  sentences shown for the starter set and the A1–A2 course words (≈ 1,500): Brazilian, unnatural or unsuitable
  ones go to `skip.tsv`.
- Needs: R6 (#720), P3.

**P8. Word page and cards for Portuguese** — Cloud.
- Scope: gender (with #429's colours and a text name), plural/feminine, the IPA row (P12's face; a per-workspace
  "Show IPA on cards" setting, default: back of the card only), the **variety label** ("Brazil", "spelling
  before 1990") on headwords and senses with the pt-PT form linked ("In Portugal: *autocarro*"), conjugation
  tables folded by default (6 persons, *vós* folded as "archaic/regional", personal infinitive, futuro do
  conjuntivo, imperative affirmative/negative), the meanings of the workspace's meaning language, examples.
- Acceptance: contract fixtures; shots (Day/Night, phone/desktop, en/de/ja); e2e of a Portuguese deck through a
  study session with typed answers (*avo* for *avó* wrong, *acao* for *ação* corrected). No TR (layout; labels are
  interface strings).
- Needs: R8 (#721), R7 (#719) only for the shared readings-setting plumbing, P2, P12.

**P9. Portuguese practice drills** — Cloud. TR of drill items.
- Scope: o/a gender drill (#703's), plural drill (*-ão*, *-l* → *-is*, *-m* → *-ns*), conjugation drill from the
  tables (a verb in a short frame, pt-PT persons incl. *tu*), ser/estar later if time. Shown by profile fields.
- Acceptance: drill tests; shots; TR of frames and item selection.
- Needs: R9 (#722), P8.

**P13. Topic labels for Portuguese** — Cloud. TR.
- Scope: `server/internal/topics/labels/pt.json` for A1–B1 words and words with a picture, via
  `scripts/topic-agents.mjs`; CC BY-SA 4.0 (keyed to Wiktionary senses).
- Acceptance: the labels process with the pt-PT teachers; coverage report.
- Needs: R13 (#723), P2, P5b.

### Wave 4

**P15. Starter mode set (`starter-pt.json`)** — Cloud. TR.
- Scope: ≈ 150 common picturable pt-PT words (*autocarro*, *comboio*, *pequeno-almoço*, *telemóvel*, *frigorífico*
  — never the Brazilian word), each with article, IPA, a one-word gloss and an `images-openmoji`/`images-mulberry`
  picture; targets in `pt-words`; the card shows the installed meaning pack's meaning (as R15 settles it).
- Acceptance: starter tests; TR of every word, article, IPA, gloss (en and de) and picture in
  `server/internal/starter/sets/REVIEW.md`; `humanReviewed: false`.
- Needs: R15 (#724), P2.

**P16. Portuguese course (`pt-course`, ≈ A1–B1)** — Cloud. TR.
- Scope: a start section **"Sounds and spelling"** (units opening P10's lessons, the first greetings with *tu* and
  *o senhor/a senhora*, numbers); then A1, A2, B1 sections filled by the server from `pt-levels`, topic labels and
  `pt-grammar`; one short reading text per unit set in Portugal (Lisbon, Porto, the café, the *comboio*), pt-PT
  throughout, with English and German translations (≈ A1–A2); unit titles and notes in both languages; within the
  four-new-word check of `server/internal/courses/realdata_test.go`. Uses R16's non-Han course engine; no
  Portuguese branch in `course.go`/`fill.go` unless R16 leaves one per language.
- Acceptance: course contract tests; real-data check; TR rounds on the whole course; `plugins/data/pt-course/REVIEW.md`.
- Needs: R16 (#725), P5b, P10, P13, P14.

**P17. Ready-made decks (`pt-decks`)** — Cloud. TR.
- Scope: what comes for free (Top 500/1000/2000 from P5a, level decks from P5b, course units) plus ≈ 8
  project-written lists in R17's mechanism: survival phrases (Portugal), numbers and time, family, food and the
  café (*bica*, *galão*, *pastel de nata*), **Portugal vs Brazil** (≈ 60 pairs: *autocarro/ônibus*,
  *comboio/trem*, *pequeno-almoço/café da manhã*, *telemóvel/celular*, *ecrã/tela*, *equipa/time*,
  *casa de banho/banheiro*, *rapariga/garota*), forms of address, false friends for English speakers
  (*constipação*, *puxar*, *pretender*, *assistir*), false friends for German speakers (*bife*, *taxa*,
  *salsa*); CC BY 4.0 selection of `pt-words` entries.
- Acceptance: decks under Ready-made decks with their licence; TR of each list.
- Needs: R17 (#726), P2, P5a, P5b.

### Wave 5

**P18. Audio (`commons-audio-pt`)** — Local.
- Scope: Lingua Libre recordings for `pt-words`, **speakers whose recorded place is Portugal only** (from Lingua
  Libre's speaker data; recordings with no place are left out), per-file licence checked, local-only like
  `commons-audio-zh/ja`; never in git or a release.
- Needs: R18 (#727), P2. Appendix A.3.

**P19. Reader and add-on extras** — Cloud.
- Scope: Portuguese in the browser add-on (whole-word lookup through `pt-forms` and the clitic rules, as #698),
  Reader word counts, translation exercises (`practice/applies.ts`), suggested news feeds from Portugal (RTP,
  Público; links only, as the existing feeds), Gutenberg texts with the older-spelling note, the story feature in
  pt-PT.
- Needs: R19 (#728), P3.

**P20. End-to-end, screenshots, docs, handoff** — Cloud.
- Scope: e2e of the whole path (new workspace → sounds unit → course unit → Reader lookup of *chama-se* and
  *dar-lhe-ei* → deck session), screenshot set, wiki pages (Getting started, Reader, Data and licences),
  `docs/releases/NEXT.md`, owner checklist.
- Needs: all; R20 (#729) for the shared pages.

Parallel plan: P0 alone (after R0); then **P1, P2, P10, P12, P14** as their Russian items land (P5a as soon as
P2's tool is in); then **P3, P4, P5b**; then **P6, P8, P13**, then **P9, P15, P16, P17**; P18 whenever the owner's
machine is free; P19, P20 last. Because every P item after P0 waits for its R item, Portuguese runs **one wave
behind Russian**; P10, P12 and P14 can start early against existing packs.

## 6. Owner checks (before release)

The owner's checklist (P20, #753, 2026-12-22). The cloud items are done; what is left needs the owner's hands, a real
device or the published data. **Publishing the Portuguese data waits for the owner's upload of the Portuguese zips**:
until they are on the `data-*` pre-release and the pin lines of #858 are merged, `make data`, CI's real-data tests and
the image have no `pt-*` remote pack, and a Portuguese workspace has its course notes and its sounds and grammar
lessons but no words. The course (#749, PR #848), the topic labels (#747, PR #856) and the Starter words
(#748, PR #852) merge before the release.

- [ ] **Publish the packs.** Upload the zips of `pt-words`, `enwiktionary-pt-en`, `dewiktionary-pt-de`, `pt-forms`,
  `pt-frequency`, `pt-levels`, `pt-sentences-tatoeba-en` and `pt-sentences-tatoeba-de` from a `portuguese-packs` run
  to the `data-<date>` pre-release; refresh #858's pin lines from that run and merge it; then `make data` and
  `QINQIN_REAL_DATA_TESTS=1 go test ./cmd/qinqin -run RealPacks` and `go test ./internal/courses -run RealFill`
  (the course's four-new-word check on the real `pt-levels`). Check that each pack's licence still reads as
  `docs/sources.md` says.
- [ ] **The reports.** `pt-frequency`'s Top 500 as the decks take it (P5a.6, `server/tools/ptfrequency/REVIEW.md`);
  `pt-levels`' placements naming no word or refused and the first B1/B2 words by frequency (round 3, P5b.6, same
  file, "pt-levels").
- [ ] **Audio (local only).** `commons-audio-pt` from Lingua Libre, speakers from Portugal only, on the owner's
  machine (Appendix A.3, #751); never in git or a release.
- [ ] **The whole path with the real packs**, on a phone and a desktop, in English and in German: Settings → new
  Portuguese workspace (the flag of Portugal, ruling 8.8) → Courses ("Sounds and spelling": the note, reading IPA,
  stress, the first ≈ A1 unit and its reading text) → the Reader with a Público or RTP article (lemmas of inflected
  forms, clitics such as *disse-lhe* and *dar-lhe-ei*, contractions, ambiguous forms, Brazil labels where they belong
  and nowhere else, the popup's **Deck**) → a Portuguese deck through a study session (typed answers with and without
  accents, a minimal pair such as *avô*/*avó*, a pre-1990 spelling). The end-to-end spec
  `apps/web/e2e/tests/portuguese-path.spec.ts` goes the same way on fixture packs.
- [ ] **Voices.** The device voice on the phone speaks European, not Brazilian, Portuguese; with only a Brazilian
  voice installed, Settings → Audio says so (ruling 8.9).
- [ ] **Content a person has not read yet.** The first units of the course, the sounds lessons, the Starter words, the
  theme decks and the drills' items: everything was reviewed by agents acting as native European Portuguese teachers,
  not by a person (`humanReviewed: false` stays until one has).
- [ ] **The screenshot set** (`apps/web/e2e/screenshots/baselines/<theme>/`, qinqin Day and Night at phone and
  desktop, and Day at phone width in German and Japanese where the spec has them): `pt-header`, `ipa-entry-pt`,
  `ipa-card-pt`, `pt-word-noun`, `pt-word-verb`, `pt-word-brazil`, `pt-word-card`, `pt-drill-gender`,
  `pt-drill-plural`, `pt-drill-verb`, and, new in P20, `pt-course-roadmap`, `pt-course-sounds`, `pt-course-reading`
  and `pt-reader-clitic`. They are drawn from fixture packs, so the real packs' look is the path check above.

## 7. Not in scope

- A Portuguese interface (owner decision 7).
- Brazilian Portuguese as a taught variant (a later pt-BR workspace could reuse the packs with the variety attr
  flipped; not planned).
- A natural (server) voice for Portuguese (ruling 8.10; follow-up issue).
- Course sections beyond ≈ B1; CAPLE exam preparation.
- MorphoBr, DELAF-PB, LABEL-LEX, CETEMPúblico-derived data (licences; §3).
- Galician, Mirandese, African or Asian varieties of Portuguese.

## 8. Rulings (2026-12-20)

1. **Pronunciation: IPA of Portugal is shown, as a reading of type `ipa` on the entry, popup and card back, not as
   ruby over running text** (the profile's `Readings` stays empty, like German). Reasons: (a) vowel reduction,
   open/closed *e*/*o* and nasal vowels make European Portuguese spelling a poor guide to sound, and homographs
   differ only there (*sede* [ˈseðɨ]/[ˈsɛðɨ], *colher* verb/noun, *molho*); (b) English Wiktionary's `{{pt-IPA}}`
   gives a Portugal transcription for almost every lemma, so coverage is high and the licence is the dictionary's
   own; (c) IPA over every word in the Reader is wide, noisy and needs IPA literacy many learners lack, while the
   word's sound is one tap away (device voice, Lingua Libre); (d) German already shows IPA this way, so nothing new
   is built. P10 teaches the dozen symbols learners need. Brazilian IPA is dropped (a later pt-BR variant would
   carry it). The IPA is machine-generated by a Wiktionary module from respellings: shown as Wiktionary's,
   reviewed by the teachers only for the words project content uses.
2. **English Wiktionary is the main dictionary**, German Wiktionary adds lemmas and pt→de meanings, P4 adds
   inverted translation tables. Reason: no open bilingual pt–en/pt–de dictionary with a clear licence exists;
   Wiktionary has the variety labels the owner's decision 1 needs.
3. **MorphoBr is not bundled.** Its Apache 2.0 file conflicts with the licences of the data it says it is derived
   from (LGPLLR, AGPL); the form index comes from Wiktionary's tables plus the project's clitic rules. Reason:
   unclear licences are never bundled. If MorphoBr's maintainers document a clean chain, it can replace or extend
   `pt-forms` later.
4. **Language code `pt`, study text `pt-PT`.** Workspaces and packs use `pt` (profiles resolve by primary subtag);
   `studyLang` writes `pt-PT`, the voice prefers `pt-PT`. Reason: packs then match by primary subtag, and the variant
   lives in one place.
5. **Spelling: AO1990 as applied in Portugal** (Q1). Pre-1990 forms (*acção*, *óptimo*) and Brazilian forms
   (*econômico*, *fato* for *facto*) are found by search and lead to the pt-PT headword, and are labelled.
6. **Typed answers:** accents are required where they make a different word (the typed form is another headword:
   *avô/avó*, *e/é*, *por/pôr*, *pode/pôde*, *esta/está*); otherwise an accent slip is accepted and corrected in
   the feedback; pre-1990 and Brazilian spellings are accepted with the pt-PT form and a label; Brazilian *words*
   (*ônibus* for *autocarro*) are wrong, with a "that is the Brazilian word" note.
7. **Brazilian-only data stays out of everything the project chooses** (starter, course, levels, Top decks, drills,
   sentence selections) except the *Portugal vs Brazil* deck, and is labelled wherever it appears.
8. **Workspace emblem: the flag of Portugal.** Reason: the variant taught is defined by the country, and the
   existing Latin-script languages (es, de) use flags. The owner can change it (§6).
9. **Device voice prefers pt-PT** and says so when only a Brazilian voice is installed. Reason: a Brazilian voice
   teaches the other variant's sounds; silence would be worse, so it is used, with the hint.
10. **No natural voice in this run** (as Russian 8.9): Kokoro's Portuguese voices are Brazilian (to confirm
    at pin time), Piper needs espeak-ng (GPL-3.0) and per-voice dataset licences that are unread.
11. **Tatoeba is filtered, not trusted** for variety (P6). Reason: Tatoeba has one code for both variants and is
    mostly Brazilian; a wrong-variant example teaches the wrong norm.
12. **Bulk third-party text is reviewed where project content uses it** (as Russian 8.11).

### P14 builder rulings (2026-12-20, #740)

- **P14.1 IPA in grammar examples is the optional `reading`**: only where the sound teaches something about the point
  (à and a, falámos and falamos, têm and tem, -ões and -ães, a linked s), the whole sentence in a broad transcription
  of Lisbon European Portuguese between slashes, as Wiktionary's phonemic line for Portugal writes words; the builder
  accepts only that transcription's symbols (`checkIpa`: no spelling letters, capitals, punctuation or ã). Prose quotes
  sounds between slashes too, because the build forbids square brackets in prose. Reason: the lesson page shows a
  reading as its own line under the text (with Show/Hide readings), so it never replaces the text, and an IPA line
  under every example would be noise (ruling 8.1).
- **P14.2 Portuguese keeps the word-order exercise**: every example states `noOrder`, true when the same words in
  another order also make a correct sentence or the sentence has fewer than four words; the teachers check each
  `false`. Reason: unlike Russian (R14.2), Portuguese word order is mostly fixed, and the exercise practises clitic
  placement (Não me lembro / Lembro-me).
- **P14.3 `pt-grammar` and `pt-grammar-de` do not name each other as `sameAs`** (as R14.3): the builder only refuses
  a German lesson the English pack lacks.
- **P14.4 Tenses and moods by their Portuguese names as used in Portugal** (pretérito perfeito, pretérito imperfeito,
  pretérito perfeito composto, condicional, conjuntivo), with the English or German term the first time in a lesson;
  other terms in the explanation language. Reason: the plan's "Portuguese grammar terms as used in Portugal", and the
  names learners meet in Portuguese materials.
- **P14.5 Brazilian forms only in the explanation, labelled**; never in an example sentence. A Brazilian form is a
  wrong choice in an exercise only where it is clearly wrong in European Portuguese in that gap (Me chamo at the start
  of a sentence), never the gerund (heard in southern Portugal). Reason: §4, ruling 8.7.
- **P14.6 Key words are dictionary forms** (the infinitive, the masculine singular); lessons that list vocabulary or a
  whole class of words (pronouns, numbers, question words, days, articles) name none. Reason: R14.5's rule.
- **P14.7 ≈ A1–A2 first, ≈ B1 in a second PR, the P10 sounds-and-spelling lessons in a third.** Reason: as R14.6.
- **P14.8 The packs do not need anything of the Portuguese profile (P1, #735)** beyond the language code: they import
  and list for language `pt`, and the device voice that plays the examples prefers pt-PT through P1's
  `deviceVoiceFor`. The Setup offer lists a language only once a dictionary of it is bundled (P2/P3), and an IPA
  reading line draws in a fallback font until the IPA face (P12, #739) is in. Reason: as the Russian grammar packs
  before R0.
- **P14.9 The cross-check between the two packs ends with an adjudicated pass**: its decisions are applied without a
  further teacher round when they change only wrong choices or `noOrder` (no prose, no sentence), and a Brazilian or
  southern gerund that a review brought back as a wrong choice is replaced by hand (P14.5). Reason: the teacher rounds
  of one pack and the cross-check otherwise trade the same choice back and forth (`b1-futuro-conjuntivo-8`).

### P10 builder rulings (2026-12-20, #738)

- **P10.1 The sounds-and-spelling lessons are the first level of `pt-grammar` and `pt-grammar-de`**, `sounds`
  ("Sounds and spelling", "Laute und Schreibung"), before ≈ A1, each lesson tagged `pronunciation`; the builder
  requires the tag and an IPA reading on every example there and refuses the tag in another level. Reason: P16's
  start section opens them by lesson id, and the Grammar page lists them first and finds them by the topic filter.
- **P10.2 A sounds example is a word or a short phrase whose gap asks for the spelling**: the wrong answers are
  spellings a learner who writes what they hear would produce (fexta, filio, mao), never a valid variant (no pre-1990
  or Brazilian spellings); the IPA shows after the answer and the voice button plays the word. Reason: the grammar
  exercise shows the translation and hides the reading until the answer, so it practises sound to spelling.
- **P10.3 The topic `pronunciation` is labelled in the interface** (`grammar.tag.pronunciation`, en/de/ja reviewed;
  es, hr and zh-Hans fall back to English). Reason: an unlabelled tag shows its id.
- **P10.4 The voice is P1's**: the examples play through `deviceVoiceFor`, which prefers a pt-PT voice (P1, merged);
  Lingua Libre recordings come with P18. Nothing of the voice changes here.

### P1 builder rulings (2026-12-20, #735)

- **P1.1 The foldings are named `diacritics` and `ao1990`** (the plan's `diacritics-checked` is `diacritics`; its
  "checked" part, the minimal-pair check, is the typed-answer rule of any language with that folding). Reason: one name
  per behaviour, as `umlauts`, `stress`, `yo`.
- **P1.2 `genderAid` and `wordCounts` stay off for Portuguese until their data lands** (gender with `pt-words` and the
  word page, P2/P8; word counts with `pt-forms` and the clitic rules, P3), as Russian's R1.1; `translation` with P19.
  Reason: a member set before its data would offer an aid that shows nothing, and without a form index every inflected
  verb would count as an unknown word.
- **P1.3 New profile member `compounds`** (R1 added no such field): true for every language but Portuguese, so the
  German, Russian and other word-mode languages behave exactly as before. Whole hyphenated words and clitics stay P3's.
- **P1.4 Search folds by a stored key, not by spelling variants.** Each written form keeps a key (lower case without
  accents, tilde or cedilla: `forms.fold`, migration 141, filled by `lexicon.Put`; the device indexes it with the
  form's text). Reason: a Portuguese word can carry two marks (*informações*, *órgão*), so generating accented spellings
  of `informacoes` would pass the 32-spelling cap, where one indexed key always finds it. The migration fills the key of
  Portuguese forms already stored (an administrator's own words) in SQL, for the letters Portuguese uses.
- **P1.5 Older spellings are tried only when the query finds no word as typed or folded** (search), and in a typed
  answer only when the typed form is not another word of the dictionary. Reason: dropping a "silent" c or p is a guess
  (*pacto* would give *pato*, *facto* *fato*); the fallback finds *acção* → *ação* without ever showing *pato* for *pacto*.
- **P1.6 The minimal-pair check reads the dictionary once, when a typed card opens, with a curated list of pairs**
  (`slips.ts`: a search for the answer's key and for its possible older spellings, online or in the kept dictionaries;
  `minimalPairs.ts`: a/à, esta/está, tem/têm, pode/pôde … chosen by the teacher review, since most pairs are inflected
  forms headwords do not show until P3). Entries whose `variety` attr is `BR` or `pre1990` (P2's model, §4) are
  spellings of the same word, never "another word"; P2 must store a double spelling (sector/setor) as one entry. A slip
  is wrong when the typed form is another word, or has no marks at all while the answer has a partner (avo); a
  Brazilian accent spelling that is no word (bebê) is a slip. A search that fails leaves its part out and the slip is
  accepted, its correction shown. Reason: the card still shows the right spelling, and a learner offline with no
  Portuguese dictionary kept should not be failed for *cafe*. Teacher review: `docs/contracts/languages/REVIEW.md`.
- **P1.6a -ámos** (teacher review, adjudicated): *falamos* typed for the past *falámos* is right with a correction,
  *falámos* for the present *falamos* is wrong. Reason: Portugal writes the accent, and AO1990 leaves it optional, so
  the unaccented past cannot be marked wrong.
- **P1.7 The shell asks Android for `pt-PT`, then `pt-BR`, then `pt`, and `pt-PT` counts only when the engine has a
  voice of that country** (Android answers "language available" for pt-PT with only a Brazilian voice). Settings → Audio
  shows the one-line hint from the engine's answer (the shell) or the page's voices (a browser).
- **P1.8 The "Older spelling" note on Gutenberg's Portuguese books is an interface string** chosen on the device by
  source and language (`sourceResults.ts`), not a server note, with one line above the list that names the reforms
  (1911, 1945, 1990) and says some books are Brazilian Portuguese (teacher review). Reason: it is translated with the
  interface, and per book the variety cannot be known.
- **P1.9 P1 grades; the correction's label on the card is P8's** (the teacher review asks that it ship in the same
  release). A typed slip is graded right and the card shows the answer as written (a dictation card also marks the
  letters that differ); "older spelling" / "accents" labels come with the Portuguese card work.
- **P1.10 No Portuguese voice at all**: Settings → Audio in the Android app says no Portuguese voice is installed (as
  for Chinese and Japanese); the device voice stays silent and its play buttons do not appear (as for any language).

### P2 builder rulings (2026-12-20, #736)

- **P2.1 One shared kit, `server/tools/internal/packkit`** (§4 "Shared tooling"): reading a kaikki.org extract (plain or
  gzip, line by line), cleaning its text, and writing a pack (manifest, one entry per line, the CC BY-SA 4.0 legal
  code). germanpacks reads its extract through it (its sample builds byte for byte as before); portuguesepacks reads
  both editions with one entry type. russianpacks is left as it is: R4 (#774, merged while this was built) gave it its
  own kaikki reader (`russianpacks/wiktionary.go`); moving that onto packkit is a follow-up. Reason: one reader, no
  copies, and no conflict with parallel work.
- **P2.2 Key `<word>|<part of speech>`, `|2`, `|3` for further homographs**, words of Portugal and of both countries
  first, then Brazilian words, then other spellings (fato "suit" `fato|noun`, the Brazilian spelling of facto
  `fato|noun|2`; teacher review). No IPA in the key (R2's rule: it can be missing or change).
- **P2.3 The European spelling is the headword.** Where English Wiktionary files a word under its Brazilian spelling
  (económico: "European Portuguese standard spelling of econômico"), the European page becomes the entry with the
  senses, its own forms (never the Brazilian page's) and the IPA of Portugal; the Brazilian page an entry with `variety`
  BR and `spelling`. Brazil labels on the moved senses are dropped: they named the spelling (facto "fact").
- **P2.4 Other spellings are entries of their own** (`variety` BR or pre1990, `spelling` naming the headword), with one
  line of meaning qinqin writes in each pack's language ("Brazilian spelling of X", "former spelling of X (before the
  1990 spelling reform)", "obsolete spelling of X", "alternative form of X", and German; teacher review). Reason: P1's
  search and typed answers find them as entries and treat BR and pre1990 as the same word; one line sends the learner
  to the headword. Double spellings with two full pages are joined by `variety-overrides.tsv` (setor/sector,
  caráter/carácter: AO1990 admits both, Portugal writes setor; the older form is `pre1990`; teacher review).
- **P2.5 Variety labels of senses are text** at the start of the gloss, in the pack's language ("(Brazil) …",
  "(Brasilien, abwertend) …"), as English Wiktionary's raw glosses write them; Brazil-only senses go last. No
  `glosses-json` format change. Reason: one pair per pack, the label readable today; P8 can style a leading label. A
  whole word is PT or BR only when all its senses carry that label.
- **P2.6 IPA of Portugal only**: Wiktionary's transcriptions labelled Portugal, the phonetic one when given, regional
  ones and Brazil's left out, at most three; none for words only German Wiktionary has (its IPA names no country).
- **P2.7 German Wiktionary joins by form and part of speech**, among homographs by IPA (allophones folded: ð d, β b, ɣ
  ɡ, ɫ l); a German page of another spelling gives its meanings to the headword, without the label that named the
  spelling; a word English Wiktionary lacks becomes an entry (its gender and plural from German Wiktionary).
- **P2.8 Tables** (`docs/contracts/inflection/README.md`): ten tenses with the persons the source gives (an impersonal
  verb keeps chove, choveu; teacher review), both imperatives, the gerund, the masculine singular participle(s);
  Portugal's form only where the source gives both (falámos, aceite); grammar with gender `m`, `f`, `common` (none when
  it changes with the meaning), `uniform` adjectives, plural and feminine forms, a contraction's parts. Contract 237.
- **P2.9 The 300-word teacher review of real data waits for the first build** (kaikki.org does not answer the cloud):
  the build writes `review-sample.tsv`, the workflow uploads it; the rules, the overrides and the test sample were
  reviewed now (`server/tools/portuguesepacks/REVIEW.md`).
- **P2.10 P0's records are written here** (P0 #734 is still open): `docs/sources.md` "Portuguese (European)",
  `LICENSING.md`, and rule m of `check-sources` (`PORTUGUESE_PACKS`, rule l's checks shared by one function, the
  Russian messages unchanged).
- **P2.11 Fixes after the first real build (2026-12-22)**, recorded in `server/tools/portuguesepacks/REVIEW.md`:
  `etymology_number` read as a number or a string, the first unreadable lines named in REPORT.md; a gloss that only
  points at a spelling ("European Portuguese standard spelling of X", "pre-reform spelling (…) of X") read as that
  link, Portugal's date choosing "former" or "obsolete"; a European "standard form" that differs from the Brazilian one
  only in accents or a c or p is a spelling, another one two words (PT and BR, each with the meanings); variant forms
  (abbreviations, clippings, contractions, dialect, eye-dialect, colloquial, nonstandard forms, misspellings) and
  European spellings with a label beyond country and grammar are words of their own with Wiktionary's line, never
  spellings or headwords. Reason: the real extract's shapes; these change what the teachers read, so their round on the
  real build follows.
- **P2.12 Native-teacher round 1 on the real build (2026-12-22)**, the adjudicator's decisions D1–D19 in
  `server/tools/portuguesepacks/REVIEW.md`: "(Portugal) alternative form of X" makes X a Brazilian spelling only for a
  spelling pair (accents, a silent c or p); another pair is two words (the European one with PT and a copy of X's
  meanings when every sense of X is Brazilian, else with Wiktionary's own line); "former spelling … (before the 1990
  spelling reform)" only when Wiktionary names 1990 for Portugal or an override sets `pre1990`; archaic or obsolete
  spellings, earlier reforms and the 1931 agreement's prescribed spellings are "obsolete spelling of X"; archaic, dated
  and obsolete *forms* are words of their own with Wiktionary's line; an obsolete spelling or form whose written form is
  a form of another word of the same part of speech is left to pt-forms; regions of Brazil and of Portugal count as the
  country, a country inside a phrase ("proscribed in Portugal") as none; misspellings take no variety; eye-dialect
  spellings take the country they represent; Brazil's pre-reform spellings of 1990 read "former Brazilian spelling of
  X". Follow-ups in #835. Reason: both teachers' blocking points on the real build; the rulings 8.5, 8.7, P2.3, P2.4 and P2.11 stand.

### P3 builder rulings (2026-12-21, #741)

- **P3.1 `pt-forms` is written by `portuguesepacks build`, in the same run as pt-words**, from pt-words' own tables
  (conjugation, grammar, comparison), the parts of each contraction (the grammar's `parts`) and English Wiktionary's
  pages of an inflected form, which P2 left out of pt-words for this item (*minha*: feminine singular of *meu*;
  *casinha*: diminutive of *casa*). German Wiktionary's form pages are not read: a word only German Wiktionary has
  already brings its tables. Reason: one build, one extract read, and the index holds exactly the words pt-words holds.
- **P3.2 The grammemes are the project's** (`pret`, `imperf`, `plupf`, `cond`, `subj`, `neg`, `PINF`, `GER`, `PCP`,
  `dimin`, `augm`, `CNTR`, beside the shared `pres`, `futr`, `impr`, persons, genders, numbers), **labelled in English**
  ("present subjunctive 1st person plural"), as R3.4. Subject pronouns in the labels ("1st person singular (eu)") and
  "absolute superlative" wait for the item that translates the labels (teacher review: later). Reason: one label
  vocabulary for every language.
- **P3.3 The past participle's feminine and plural are written by the builder** from Wiktionary's masculine singular
  (-o: -a, -os, -as; -e: -es). Reason: pt-words keeps only the masculine singular (P2.8), and the other three are
  regular; a text says *falada*, *feitos*.
- **P3.4 A contraction's parts are index rows marked `CNTR`**: a part is the preposition only if it is one; when the
  first part is a pronoun (*mo*, *lho*) every part is its pronoun; a later part is the article only after a preposition
  (*do*: *de*, *o*; *num*: *em*, *um*); Wiktionary's *per* and *lo* of *pelo* are read as *por* and *o* (teacher
  review). A lookup lists the parts after the word's own entries (ranking key **parts last**, parts in their order) and
  never alone. Reason: the plan's "contraction parts resolve too" without hiding the contraction (*pelo* is also a noun).
- **P3.5 The clitic rules are a rule table of the existing format** (`pt-lemma`, 672 rules, each with a hyphen,
  generated from `clitics.go`; a test keeps the committed file equal). No engine format change (the web and Android
  engines read it as they are). The table also leads the pre-1990 *hei-de*, *hás-de*, *há-de*, *heis-de*, *hão-de* to
  *haver* (teacher review). Reason: every rule the plan names is a suffix rewrite; a hyphen in each rule means no plain
  word is ever rewritten and a whole hyphenated entry (*guarda-chuva*) matches first, which is the plan's "after the
  whole-word lookup fails".
- **P3.6 A rule's candidate of the whole word is also looked up through the form index** (*chama* → *chamar*), held
  to the rule's word class (a verb: never the noun *chama*). This is language-neutral: any language with both a rule
  table and a form index gets it.
- **P3.7 The pronouns shown are those the rules took off** (teacher review, blocking): each reason names its pronoun
  ("pronoun o (written lo)"), the profile member `clitics` lists the pronouns with the part of speech of their entries,
  and the pronouns follow the verb in the order they stand in the word (*dá-no-lo*: *dar*, *nos*, *o*); *lo*, *no* show
  *o*. *dão-nos* keeps both readings (*nos* "us" first, *os* "them": the nasal rules have a word class of their own).
  Reasons in plain words: "pronoun lhe (inside the verb)", "pronoun mo (me + o)", "attached pronoun" (teacher review).
  Reflexive senses first (*chamar-se*) are P19's.
- **P3.8 A Portuguese word is probed whole only** (its profile reads no compounds, so a prefix never matches). Reason:
  the clitic table costs up to ≈ 1,400 work units a word; spent on every prefix it would exhaust a long text's budget.
- **P3.9 Typed answers ask the server for inflected forms** (`GET /api/lemma-forms/others`): another form of the
  answer's own word always counts as another word (*mantém* for *mantêm*); a form of another word only when that word
  is among the 5,000 most frequent of a frequency pack whose lemma counts leave out every form that is another word's
  form without its marks (`api.OthersFrequencyPacks`; none yet: P5a, #777, is asked for such counts, since subtitles
  write *historia* for *história* and would rank *historiar* high). Until then the curated pairs (now with *crítica*,
  *início*, *análise* … and the plurals *dúvidas*, *práticas* …) block. Reason: the P1 teachers' condition ("numero,
  historia must not; pratica, fabrica should") and the adjudicator's.
- **P3.10 fôrma and dêmos work as -ámos** (the accents AO1990 leaves optional, which Portugal writes), also on the verb
  before a hyphen (*sentamo-nos* for *sentámo-nos*): the bare form for the accented one is right with a correction, the
  reverse wrong. No other optional accent exists (Base IX).
- **P3.11 Hyphens.** The hyphens AO1990 dropped are older spellings (`lang.CurrentSpellings`, web `currentSpellings`):
  compounds with a linking word, the monosyllabic forms of *haver* + *de*, a vowel-final prefix before another vowel,
  r or s, *co* (not before h), and a short list (*pára-quedas*, *manda-chuva*, *sócio-económico*). A typed answer that
  is the answer with hyphens and spaces ignored is right with a correction (slip `hyphen`: *cor de rosa* for
  *cor-de-rosa*), unless the answer written as one word is itself a word or a form (*pedia* for *pedi-a*). Search tries
  the older spellings only when the query finds nothing.
- **P3.12 `wordCounts` stays off for Portuguese** until P19 (the plan lists "Reader word counts" there), as R3.9 left
  Russian's to R19. P1.2 had named P3; the Reader now segments Portuguese, so P19 only switches the profile member.
- **P3.13 Contract 243** (renumbered at merge: 238 and 239 went to #777 and #794, 240 to #795, 241 to #760 and 242 to #798);
  migration 143 (the fold of a form index row).
- **P3.14 `ptfrequency` takes P3's data, as P5a.1 asked**: `--forms <pt-forms>` adds the form index as one more source
  of forms (a contraction's parts excepted), and the interim clitic split of P5a.2 is replaced by pt-lemma's rules
  (`--rules`, the bundled table by default), so a hyphenated form counts for the verb a learner is shown. The
  decontaminated counts the teacher review asks for (a form that is another word written without its marks, historia,
  counting for that word, not for historiar) are not built here: they change P5a's reviewed ranks and the Top decks,
  and wait for their own change, with the review of the resulting pairs (until then `api.OthersFrequencyPacks` stays
  empty and only the curated pairs block a form of another word).

### P12 builder rulings (2026-12-21, #739)

- **P12.1 Noto Sans is the IPA face**, subset and renamed `qinqin IPA` (pack `noto-sans-ipa`). All three candidates
  (google/fonts at `7af0d90`, SIL OFL 1.1) pass the HarfBuzz measure for ɐ̃, ɨ, ʎ, ʁ, ˈ, ˌ and stacked marks; Noto Sans
  is a sans beside the sans interface (Charis SIL and Gentium Plus are serif) and has every combining mark (they lack
  U+0321–0322 and U+0340–0345 or –0341). Reason: the reading line sits beside Figtree in the entry header and on cards.
- **P12.2 A subset, not the whole file**: the variable font cut to the code points of IPA transcriptions with the width
  axis fixed and the weight axis kept, one slice of 233 KB (the whole font is 2 MB, and the R12 whole-file mode would
  carry Greek, Cyrillic and Vietnamese for nothing). A subset is a modified version, so it is renamed (fonts plan
  Ruling 3; "Noto" is also a Google trademark); `prepare-font-pack.mjs` gets a `subset` mode beside R12's
  `compress`, its WOFF2 pinned the same way.
- **P12.3 IPA readings are `<language>-fonipa`**, the BCP 47 variant for IPA (`pt-PT-fonipa`, `de-fonipa`), and
  `hanzi.css` sets every such element in the IPA face. Reason: one rule reaches the entry header, cards, starter and
  any later popup line through `readingLang`, the language stays the reading's (screen readers), and no component
  needs a font of its own. A grammar example's reading line has no type; a transcription between slashes or brackets
  is tagged IPA (P14.1), any other line keeps no `lang`.
- **P12.4 IPA is set in the IPA face whatever the Latin reading font**, as Russian is in PT Sans (R12 ruling 20):
  Atkinson Hyperlegible has no IPA letters, and OpenDyslexic lacks some (ɷ ɼ ɿ ʅ ʆ …) and the non-syllabic mark
  U+032F of German ɐ̯ and ɪ̯.
- **P12.5 The popup shows no IPA yet**: the lookup popup's reading line is pinyin (Chinese) or a character's readings
  only, so German and Portuguese words show none there today; P8 adds it with its "Show IPA on cards" setting and gets
  the face through `readingLang('ipa', …)`. The browser add-on's popup has no font packs (it is not the server's
  origin); an IPA line there falls back to the interface stack.
- **P12.6 Contract 242**: the face `ipa` in `faces.json` and `GET /api/fonts` is a contract change; 242 is the next
  free number after the open PRs' 238–241 (renumbered at merge if one of them takes it).

### P5a builder rulings (2026-12-20, #737)

- **P5a.1 `pt-frequency` is built by its own command, `server/tools/ptfrequency`, from the `pt-words` pack as built**
  (its `dictionary.json`), not inside `portuguesepacks`. Reason: P2 (#736) is built in parallel; the count needs only
  P2's output (headwords, the tables' attrs, `variety`), as R5a's `russianpacks frequency` reads `ru-words`. The hook:
  `tableAttrs` (frequency.go) lists the attrs read as forms (conjugation, declension, inflection, comparison, plural,
  feminine); P2 adds a name it uses there, and the `portuguese-packs` workflow runs the command after its build. P3 adds
  `pt-forms` as one more form source (`addForms`) and its clitic rules replace `cliticHosts`.
- **P5a.2 A small clitic split until P3**: a hyphenated form that is no word counts for its verb (deixa-me, fazê-lo →
  fazer, vemo-nos → vemos, dar-lhe-ei → darei). Reason: a quarter of the list's lines (2% of its running words) are such
  forms; without it deixar, dar, ver lose a share of their counts.
- **P5a.3 Older spellings**: P1's `lang.CurrentSpellings` (the silent c and p) only when the form is no word or only a
  `pre1990` entry (ruling P1.5: facto, pacto never move); `spellings.tsv` (teacher-reviewed) for what that rule cannot
  see: dropped accents and hyphens, old Brazilian spellings, clipped forms, abbreviations.
- **P5a.4 Brazilian words keep their rank and never enter a Top deck.** `freq.Store.Top` skips an entry whose `variety`
  attr is `BR` or `pre1990`, for any language (contract 238, `frequency/starter-variety.json`); ranks and the new-card
  order are unchanged. A teacher-listed Brazilian-only word (`brazilian.tsv`) that `pt-words` does not mark takes no
  count, so a missing label cannot promote it. Reason: "labelled, never promoted" (ruling 8.7) holds even before P2's
  variety overrides are complete.
- **P5a.5 One row per headword, empty reading.** Words written alike (colher the verb and the noun) share a row. Reason:
  the IPA reading is machine-made with variants and would not separate homographs reliably; the Top decks resolve a
  row to one entry anyway.
- **P5a.6 The teacher review saw the 1,200 most frequent forms, not the lemma Top 500**, since `pt-words` cannot be
  built in the cloud (kaikki.org is not reachable). The build's report prints the Top 500 as the decks take it; its
  review (round 2) is an owner check before the pack is pinned (§6).
- **P5a.7 One rule m, one Portuguese section** (integration, 2026-12-21): P2 (#736) and this item each added rule m
  (`PORTUGUESE_PACKS`) and a Portuguese section to `docs/sources.md` and `LICENSING.md`; they are folded into P2's
  (its table of every planned pack, `onePairProblems`), with `pt-frequency`'s build and source details added there.
- **P5a.8 The decontaminated count (2026-12-22, #812).** A listed form without marks that is also a more frequent
  listed form written without its marks (numero, número) counts for that form's word, when none of its own words has,
  from its other forms, a twentieth of the accented form's count as evidence (`unaccented.go`, `accentShare`). It
  stays with its own words when it is their headword (secretaria), more frequent than the accented form (pais, país),
  or their word is established by other forms (pratica stays praticar's, esta este's). A form that is no form of
  `pt-words` at all is left alone (estas, which `pt-words` lacks as este's, is no typo of estás); an entry that is an
  obsolete spelling (historia) leads its form to the accented word. Reason: the P3 adjudicator's condition; on the
  local build 293 forms move, and policiar, sitiar, noticiar, gloriar, ultimar, fossar, seriar, vitimar, numerar leave
  the top 5,000. `pt-frequency` then joins `api.OthersFrequencyPacks`; the pairs ranked 2,000–8,000 get the teachers'
  verdict (`server/internal/lemmaforms/reviewed-pt.tsv`), which stands over the 5,000 cut.

### P5b builder rulings (2026-12-21, #743)

- **P5b.1 `pt-levels` is built by `ptfrequency levels`**, beside `pt-frequency`, from the `pt-frequency` and `pt-words`
  packs as built, and the teachers' `levels-placements.tsv`. Reason: the levels come from the frequency ranks; the tool
  already reads `pt-words` and the reviewed `brazilian.tsv`.
- **P5b.2 A1 and A2 are the teachers' lists alone; B1 and B2 are their lines plus a frequency fill** (the most frequent
  taught, lower-case words no line names, to 1,300 and 2,000 words; flags `--b1`, `--b2`). Reason: the subtitle list
  overweights crime and dubbing and underweights everyday life (the P5a review), so beginner levels by rank band would
  be poor; the plan asks for a full review of A1–A2 and a sample of B1/B2. A1–B2 come to about 4,500 words.
- **P5b.3 The level names are "≈ A1" … "≈ B2" and the pack's name says "estimated (not official Camões levels)"**, as
  the estimated JLPT words (#219, "≈ N5"). The deck names show both. Levels name no reading (one card per written form,
  P5a.5).
- **P5b.4 Brazilian words and pre-1990 spellings never get a level**, in code: a placement of a word whose every
  `pt-words` entry is `BR` or `pre1990`, or of a `brazilian.tsv` word, is refused and reported, never placed; the fill
  passes them over. A placement naming no `pt-words` word is reported, not an error, since the lists were made before
  the real `pt-words` could be built (kaikki.org is not reachable from the cloud). A test keeps the committed lines
  free of `brazilian.tsv` words, `spellings.tsv` forms and dropped silent consonants (facto, contacto, secção, pacto
  allowed).
- **P5b.5 `-` lines only keep a word out of the level decks**: swear words and slurs stay in the dictionary (owner,
  2026-12-21); mild swearing (merda, porra, cu, cagar, mijar, pila) is B2 "rude/informal", the strongest obscenities
  and slurs are `-` (they take no frequency count anyway).
- **P5b.6 The candidate list was the pinned list's 6,000 most frequent forms** (the stoplist's forms removed), since
  `pt-frequency`'s lemma ranking needs the real `pt-words`. The real build's `REPORT-levels.md` (placements naming no
  word, the first 150 B1 and B2 words by frequency) gets a teachers' round 3 before the pack is pinned (owner check, §6).
- **P5b.7 The `portuguese-packs` workflow builds `pt-frequency` and `pt-levels`** after `pt-words` and adds both to the
  release zips. No contract change (the levels pack format and the server's import are unchanged).
- **P5b.8 A form counts toward its real word; the ≈ B1 fill takes no form entries, names or rude words** (2026-12-22,
  builder, after the ≈ B1 findings of two reviewer sets and the course's skip list, PR #848). Root cause: English
  Wiktionary keeps pages for inflected forms that also have a sense of their own (vamos, pais, estou, é the letter),
  `pt-words` keeps them as words, and `pt-frequency` ranked them; and its established-word rule gave a headword shared by
  two entries (quarto, the room and the ordinal) no evidence, so a rare verb with one form of its own (quartar, aquelar,
  suar, humanar) took the count of quarto, aquela, sua, humano. The false lemmas are real Wiktionary verbs (pt-words, not
  pt-forms); `portuguesepacks` is unchanged. Now (`server/tools/ptfrequency/formentries.go`, `evidence.go`): an entry
  that is only a form of another word takes no count, its form counting for that word (every English sense a form or a
  variant, read from `enwiktionary-pt-en` with `--glosses`; a verb form with no table; an interjection or a closed-class
  word that is a form; a sense "plural of"/"feminine of" a word with enough evidence); a headword shared by several
  entries is their evidence unless another word of the form has a fifth of its count; a headword with a fifth of the
  best evidence counts for its own word (rapariga beside rapaz); a stoplisted name keeps its lower-case form out (Jack:
  jack); the level fill passes over a word whose every entry's first meaning is vulgar, offensive or a slur (owner,
  2026-12-21: rude words stay in the dictionary, labelled, never first; only a placement line places one). The cases the
  counts cannot tell from casa or forma (essa the catafalque, olha the stew, preciso, quero, era …) are key lines in
  `stoplist.tsv`, added by the builder for the teachers' round 4. Effect on the local build: 149 of the 1,300 ≈ B1 words
  change; of the course's 241 skip words, 137 leave the level decks.
- **P5b.9 Round 4's builder changes** (2026-12-22, builder, on the adjudicator's round-4 rulings; REVIEW.md): an
  inflected contraction counts for its masculine singular (daquelas for daquele, as os for o); an entry written as a
  verb with clitic pronouns (amo-te, chamo-me) counts for the verb, as pt-lemma's clitic rules read it; a verb's
  personal infinitive -es and -em forms (ires, irem) are its forms, since pt-words' tables leave them out (irar had taken
  ir's; the -mos and -des forms are left out, being as often a noun's plural: termos, verdes); a homograph the counts
  cannot split goes to one word by a `spellings.tsv` line (grave, the adjective, not gravar's subjunctive); and the
  level fill passes over a word whose card (its first entry with meanings, Brazilian or not) leads with a vulgar sense
  (puto). melhor, pior and vários need `pt-words` entries of their own (a portuguesepacks change, follow-up).

### P8 builder rulings (2026-12-22, #745)

- **P8.1 Portuguese's gender aid is `grammar`**, as Russian's (R8.1): a noun's gender is the `gender` of its `grammar`
  attr (pt-words), drawn in der's, die's and das's colours and underlines and named "masculine", "feminine"; a
  common-gender noun is "masculine or feminine" (m/f on a card); a noun whose gender changes with its meaning (o/a
  capital) has none in the data and shows none. The `articles` drill stays German's; the o/a drill is P9's.
- **P8.2 The grammar line names the forms pt-words gives**: a noun's plural and feminine (cão: plural cães · feminine
  cadela), an adjective's feminine, plural and feminine plural (bom: feminine boa · plural bons · feminine plural boas),
  or "one form for both genders" (feliz). A contraction's parts are not repeated (the lookup lists them, P3.4).
- **P8.3 The variety label leads the line, from the entry's `variety` and `spelling` attrs**: "Brazil" (a Brazilian
  word), "Brazilian spelling · in Portugal: económico", "spelling before the 1990 agreement · today: ação", "other spelling · usual
  spelling: …"; the named headword links to its entry once a search finds it written so and not itself another
  spelling, and is plain text otherwise. A word of Portugal (`PT`) has no label: it is the norm taught. A Brazilian
  *word* (ônibus) names no word of Portugal: pt-words has no link for it (its `spelling` is for spellings), so
  "In Portugal: autocarro" there is a data follow-up (a column of `variety-overrides.tsv`, teacher-reviewed).
- **P8.4 A sense of Brazil carries a "Brazil" label** in the interface language: a gloss whose leading note names
  Brazil (Brazil, Brazilian, Brasilien, brasilianisch; P2.5's text labels) shows the label and the note without that
  word ("(Brazil, derogatory) prostitute": the derogatory mark of #789, the Brazil label, "(derogatory) prostitute").
  A note of Portugal stays text. The rule reads labels, not the language, as the rude marks do. Cards show glosses as
  they are (the reverse card's prompt keeps "(Brazil)").
- **P8.5 IPA on cards is a profile member and a workspace setting**: `ipa` (true for Portuguese only) and `ipaCards`
  (`back`, the default, or `never`; `settings/ipa-cards.json`). On the front an IPA reading is never shown and never a
  hint, whatever the mode: the plan's "back of the card only", and a front IPA on a reverse or listening card would give
  the answer away. German keeps its IPA as a plain reading (a hint on the front, as before): applying the setting to
  German changes German cards, the owner's call (follow-up). Not an administrator default (`defaults.SettingsKeys`)
  yet. The lookup popup shows a Portuguese word's first IPA beside the word in the IPA face (P12.5). Settings → Reading
  aids → IPA on cards.
- **P8.6 vós is folded in every Portuguese table** (each tense's `2p` row and the imperatives' `2p`) behind one quiet
  "Show vós (archaic or regional)" under the Conjugation heading; the folded persons are data per language
  (`inflection.ts`), as the pronouns.
- **P8.7 The correction's label (P1.9)**: a typed answer graded right as a slip says after "Correct!" what was
  corrected: "Mind the accents.", "That is the spelling from before the 1990 agreement.", "Mind the hyphens." (reverse, dictation and
  cloze cards). Ruling 8.6's "that is the Brazilian word" note for a Brazilian word typed for a European one is not
  built here: the card would have to search the typed word's variety; a follow-up.
- **P8.8 Contract 249** (develop was at 248 when it merged): the profile members, the settings key and the hints cases.
- **P8.10 The `genders` drill moves into `grammarDrills`.** R9.1 had it follow `genderAid` `grammar`; with Portuguese's
  gender aid that would offer the Russian three-gender drill (m, f, n, Russian drill data) for Portuguese. Russian's
  `grammarDrills` now lists `genders` first; P9 adds it for Portuguese once the drill asks o/a. Reason: R9.1's own
  rule, a profile member instead of a language check, keeps the drill off where its data does not fit.
- **P8.9 Known, not changed**: in a Japanese or Chinese interface a card's big Portuguese word is set in the CJK face's
  Latin letters (German's is too); setting it in the interface font made long words wrap at the card's size on a phone
  (telemóvel), so it is a follow-up for every Latin study language.

### P9 builder rulings (2026-12-22, #746)

- **P9.1 Three drills by the profile: `genders`, `plurals`, `verb-forms`** (`grammarDrills` of `pt`; contract 255).
  `genders` is Russian's drill asked by the article: two buttons, o and a, from `grammarData/pt.json`, the noun shown
  with its article after the answer. `plurals` item: the entry id; `verb-forms` item: `<entryId>:<tense>:<person>`.
  Reason: R9.1's rule, one id per skill and a profile member instead of a language check.
- **P9.2 Plurals of -ão, -l and -m only, nouns only, one listed plural.** The wrong choices are the forms the ending's
  other rules make (cões, cãos; papeis, papeles, papels; homems, homemes), never one of the entry's own forms; a noun
  with two plurals (vulcões, vulcãos) is not asked. Reason: the plan's scope; teacher review: no wrong choice is an
  accepted plural, and two right plurals would make a wrong button right.
- **P9.3 Verb forms: present, preterite, imperfect; eu, tu, ele, nós, eles; a bare person cue (`tu ___`).** The
  choices are the tense's forms, one per spelling (accents count). Reason: teacher review round 1, adjudicated: a shared
  frame with a time adverb (`Ontem, eu ___.`) made non-sentences for copulas, auxiliaries and verbs needing a
  complement and false ones for nascer; the tense's name (with its Portuguese name, not German's Perfekt) is above the
  cue, and time markers belong to a later tense-choice drill. No perfeito composto.
- **P9.4 Skips by `word:detail`.** Entry ids differ between servers, so a homograph entry with a wrong article or
  plural is skipped by its gender (`cor:m`) or plural (`cão:cãos`). Plural-only nouns are listed (no tag in the data).
  Reason: teacher review (both, blocking): `o cor`, `a calças`.
- **P9.5 Starter goals**: the words goal gains `drill:plurals`, the reading goal `drill:verb-forms`, as R9.7.
- **P9.6 Interface strings in en, de and ja** (Spanish, Croatian and Chinese fall back to English, as the Russian
  drills). Not built: ser/estar (the plan's "later if time"), an offensive-sense filter on the shown meaning, the data
  fixes the review listed (`grammarData/REVIEW-pt.md`, follow-ups).

### P4 builder rulings (2026-12-22, #742)

The rules are the teacher review's (`server/tools/portuguesepacks/REVIEW.md`, "P4", decisions D1–D26).

- **P4.1 The fill gives meanings only to a word with none of its own in the pair.** A word German (English) Wiktionary
  has a Portuguese entry for keeps that entry's senses as they are. Reason: an entry's senses are ordered and
  labelled by its editors; translation tables read backwards are a list of words, less precise (plan R4's "words
  already meant in the pair are not repeated").
- **P4.2 A translation joins only the one full entry of its written form and part of speech**, whole and in the same
  case; another spelling's entry leads to its headword (*bebê* → *bebé*; the qualifier is dropped when the table names
  the headword beside it, D8); two entries of one form and part of speech (*sede*) take nothing; a line whose gender
  is not the entry's is left out, and an entry with no one gender shows the line's article in front ("(a capital)
  Hauptstadt", D13). No entry is made from a translation. Reason: a meaning on the wrong homograph teaches a wrong word.
- **P4.3 Labels in front describe the Portuguese word** (D1, D4, D6): the table's Brazil/Portugal qualifier, Brasilien
  on every meaning of a Brazilian word, and one register label (vulgär, abwertend, beleidigend, diskriminierend) from
  the word's meanings in the other language: all rude, every meaning labelled; none rude, a rude German (English) word
  is left out unless the table line marks the Portuguese word; otherwise the German word's own mark. Rude meanings come
  last unless every meaning is rude (owner, 2026-12-21). Brackets behind describe the German (English) word: the short
  sense gloss when its spelling has senses the line does not name ("Zug (Eisenbahn)"; a line that would need one and
  has none of at most 40 characters is left out, D16, D17), "(österreichisch)", "(schweizerisch)" (D20); "sich" for a
  reflexive sense (D19), "to" before an English verb (D21). Veraltet senses are left out; slang and colloquial marks
  are not labelled (D5: listed for the owner).
- **P4.4 Order and limit** (D22, D23): normal, then dated or regional, Brazil-only, rude; within a group the words
  whose sense has the longest translation table first, then the line's order; at most five per word, a rude one keeping
  the fifth place when any. A word with only Brazilian meanings but a sense of Portugal in the other language is not
  filled (D7); the check words of `fill-checks.tsv` (*constipação*, *propina*, *fato*, *puxar* …) must get their
  Portuguese meaning first, else they are not filled (D10).
- **P4.5 Two more extracts**: kaikki.org's German Wiktionary German entries (`/dewiktionary/Deutsch/`) and English
  Wiktionary English entries (`/dictionary/English/`), optional flags `--dewikt-de` and `--enwikt-en`; every line is
  read (the homograph rule counts every entry's senses). The workflow's timeout goes from 60 to 120 minutes for the
  download.
- **P4.6 Coverage is measured after `pt-frequency`** by `portuguesepacks coverage`: the first 5,000 `pt-frequency`
  headwords with a taught entry (no `BR`, `pre1990` or spelling entry), covered in a pair when any taught entry of the
  headword has a meaning; "before" leaves out the entries `filled.tsv` lists as filled. `gaps.tsv` (pair, rank, word,
  keys) lists the rest. Reason: the frequency ranks need the `pt-words` just built.
- **P4.7 No teacher review of the bulk fill** (plan P4: no TR for bulk data); the rules and the sample's output were
  reviewed by two European Portuguese teacher agents and an adjudicator, the German by two native-German reviewer
  agents. `filled.tsv` (every filled word and, by reason, what was held back, dropped or is to be read, with the word's
  meanings in the other language) and `gaps.tsv` are printed into the job log; the teachers read the groups and the
  words of D11 before the packs are pinned (D26), fixes going into `fill-checks.tsv` (meanings added by hand, such as
  haver "es gibt", would need a new column: a follow-up if the read asks for it). FreeDict/WikDict are not used
  (A.4 has not recorded a clear licence); the AI-written pt→de pack for the remaining gaps is Q3, after the first real
  `gaps.tsv`.

### P6 builder rulings (2026-12-22, #744)

- **P6.1 The Russian filing code is shared**, not copied: `server/tools/tatoeba portuguese` runs the same filed-pack
  build as `russian` (`filed_*.go`, renamed from `russian_*.go`), with a language description; the variety filter is
  `server/tools/tatoeba/variety.go`, not `portuguesepacks/variety.go` as the scope said, because it works on the
  filing's tokens and form rows. Reason: one filing to fix, the same report, review sample and skip list.
- **P6.2 Headwords and clitics file too**: `pt-forms` has no row for a lemma itself, so a word spelled like a
  `pt-words` headword is a form of it; a word with hyphens is read through the `pt-lemma` clitic rules (*chama-se*,
  *dar-lhe-ei*: the verb). A contraction with an entry of its own (*do*) is filed under it.
- **P6.3 A verb form spelled like another word is told by the word before it**, agreeing in gender, number or person,
  else not filed (`rules.json`, "context"; *como*, *para*, *era* never). Reason: Russian's "the lemma written like the
  word wins" files *Eu como pão* under the adverb *como*; a wrong example teaches a wrong word.
- **P6.4 The variety rules are the teachers'** (`REVIEW-pt.md`, rules rounds 1 and 2): markers, phrases,
  `brazilianWords`, `neverMarkers`, tags (a European tag saves a sentence from every marker but a pre-1990 spelling;
  both kinds of tag leave it to the markers). *Você* alone and *a gente* are no markers; *você* counts only in the
  phrases the teachers listed (*com você*, *para você* at a clause's end, *Onde você mora?*).
- **P6.5 Held words**: words with a meaning only Brazil uses (*fato*, *propina*, *rapariga*, 16 in all, and *trem*) get
  no example until the teachers have read their sentences (`heldWords`, listed in the review sample under rank 0).
  The teachers' "file *fato* as suit only with a clothing signal" is not built: holding it is stricter.
- **P6.6 The review sample ranks words by Tatoeba frequency** (the sentences filed under each), as R6: the starter set
  and the A1–A2 course words do not exist yet and are among the most frequent words. Before the first release the
  teachers also read `check-pt.tsv` and the real tag names (blocking, `REVIEW-pt.md`).
- **P6.7 No contract change**: the packs use the sentences pack format and the entry keys of #720 as they are.
- **P6.8 Sentence round 1 (2026-12-22)**: the review ran as agents with prompt files (`claude -p` is not signed in on
  the cloud sandbox); the one-off prompt and import scripts are not committed, the method is in `REVIEW-pt.md`, and
  the batch files stay out of the repository as in the Russian round 1. A held word leaves `heldWords` when most of
  its sentences were kept: *rapariga* (24 of 25), *peão* (19 of 32, no skip for the Brazilian meaning) and *camisola*
  (4 of 6, the two Brazilian ones skipped by line); the other 14 stay.

### P20 builder rulings (2026-12-22, #753)

- **P20.1 One spec walks the path on fixture packs**, `apps/web/e2e/tests/portuguese-path.spec.ts`: the Portuguese
  Reader fixture (words and forms), a new course fixture (six words and a level list, `fixtures/portuguese-course`),
  and the bundled `pt-course`, `pt-grammar(-de)` and `pt-lemma`, no remote pack. The learner makes the workspace in
  Settings, plays the start section's first note, its lesson on reading IPA and the first sounds unit (stress, every
  fill-the-gap question answered and recorded as a grammar run), is then placed into ≈ A1 by the placement event (the
  rest of the start section is more of the same, and `courses.spec.ts` goes through the exams), plays the first word
  lesson, looks up *chama-se* and *dar-lhe-ei* in the Reader and adds *dar* to the course's deck, and studies that
  deck. Reason: the issue's path, with nothing that waits for the owner's upload; each step's details stay in its own
  spec. The course is on #848's branch, so this branch merges it and waits for it.
- **P20.2 New shots only where the path had none**: the course page, a sounds lesson with its IPA examples and the
  first unit's reading text (`screenshots/portuguese-course.spec.ts`), and the Reader popup of *dar-lhe-ei*
  (`screenshots/portuguese-reader.spec.ts`). No other baseline was regenerated. Reason: the word page, cards, drills,
  IPA face and header already had baselines from their items.

### P15 builder rulings (2026-12-22, #748)

- **P15.1 Stages as Russian's** (`STARTER_THRESHOLDS.pt = [0, 2, 4]`, the same three stages), and the stage-1
  "reading" is **the noun with its definite article** from the entry's `grammar`: m `o`, f `a`, plural-only `os`/`as`;
  common gender, no gender and every other part of speech stay bare. IPA is never on a front (P8.5). Contract
  `docs/contracts/starter/stages.json` gains `pt` and a `ptArticles` table.
- **P15.2 A set word names its `pt-words` entry by key** (`gato|noun`, `sumo|noun|2`) and carries no reading; the
  front is computed, so a gender fix in the pack fixes the card.
- **P15.3 `server/tools/portuguesepacks/grammar-overrides.tsv`** (#860's format) gains a `number` column to mark a
  noun plural-only where Wiktionary's head templates don't (óculos, calças plural-only; bebé masculine), each line
  with a reason; the build report counts the lines applied.
- **P15.4 Picture rows are hand-made, keyed by the `pt-words` key** (`scripts/images/<pack>/manual.tsv`); the matcher
  does not run for Portuguese.
- **P15.5 The set test asks for a meaning in both meaning packs** (as Russian's): the German fill's gaps block the set.
- **P15.6 Contract 256 at PR time** (develop was at 255); renumbered at merge.

### P13 builder rulings (2026-12-22, #747)

- **P13.1 Whole words**: no sense rows and no reading, as R13.1. Reason: a Portuguese word's senses come from its
  meaning pack (`enwiktionary-pt-en`, `dewiktionary-pt-de`), so a sense number would name another meaning in an
  English and a German workspace, and `pt-levels` names no reading. A word with two common meanings in different themes
  (*banco*: bank and bench) gets both topics in `t`.
- **P13.2 A key is the `pt-words` entry a level row resolves to**: the first entry of its written form, as the level
  import (`BestWordReading`, no priorities in `pt-words`) and the course fill (`TopicsForKey`) read it. The keys come
  from a real build: a local build of develop's `portuguesepacks` with the teachers' variety overrides
  (`local-reads2`, English Wiktionary as kaikki.org served it on 2026-12-22, 87,202 entries) and `pt-levels` built from
  it by `ptfrequency` and `ptfrequency levels` with the pinned FrequencyWords list. A later build (the first CI run of
  `portuguese-packs`) can move a form to another entry: `topic-agents.mjs rekey pt --pt <build>` moves the batch items
  to the new keys and lists them, `plan pt --pt <build>` adds the words no batch has, and only those are labelled. No
  contract change (the key format is the `pt-words` key of #720).
- **P13.3 Words with a picture** come from the picture matcher, on the levelled forms with `enwiktionary-pt-en`'s
  English meanings (a verb's with "to") and CLDR 49's names, `pt-PT`'s over `pt`'s (*autocarro*, not *ônibus*). The
  picture's group is only a hint; every word is teacher-reviewed and none has basis `picture`. 275 of the 2,655 words
  have one.
- **P13.4 The words**: ≈ A1–≈ B1 of the real `pt-levels` (502, 762 and 1,300 words, all with a `pt-words` entry) and
  the 91 ≈ B2 words with a picture: 2,655 words in 18 batches. The builder's approximate ≈ B1 (an agent lemmatisation
  of the FrequencyWords list, planned while no build existed) is dropped. Six placements have no `pt-words` entry in this
  build (*em frente*, *melhor*, *pior*, *grelhado*, *calções*, *vários*), so `pt-levels` lacks them and they have no
  label; `topic-coverage.test.mjs` names them, and `plan pt` adds them once a build has them.
- **P13.5 The Sources credit names English Wiktionary**; FrequencyWords, which chose the words with the placements, is
  credited in the labels file's `attribution`.
- **P13.6 The agent stages can run by hand**: where `claude -p` cannot run, `topic-agents.mjs run pt <stage> --answers
  <dir>` writes each batch's prompt to `<dir>/prompts/<stage>/<NNN>.md` (with the answer file it wants) and reads
  `<dir>/answers/<stage>/<NNN>.out` back into the batch, then asks again for the words still unanswered
  (`<NNN>-2.md`). The prompts, roles and the decision rule are those of `claude -p`; only the transport differs, and
  each answer must be the agent's reply as it is (no tools, as `--tools ''`).
- **P13.7 A form whose first entry is not the course's word is labelled as that entry** (the prompt shows its part of
  speech): *a* resolves to the letter (`a|noun`), *mesmo* and *feio* to their nouns. That is what a learner's card
  shows; ordering `pt-words`' homographs (article and preposition before the letter) is a `pt-words` follow-up, after
  which `rekey` moves the labels.
- **P13.8 Round 2 is read by both teachers**: `pt-teacher-1` and `pt-teacher-2` each read all labels grouped by first
  topic (R13's round-2 prompt with the teacher's role), blocking points only; a blocking word is applied when both
  name it, else the adjudicator decides. The PR stays a draft until both answer `{"none": true}` or their points are
  applied (`scripts/topics/pt/REVIEW.md`, "Round 2").
- **P13.9 The labels follow the levels of #873** (2026-12-22): the batches are keyed to a local build of
  `feature/pt-data-v014`; `prune pt` drops the words that build no longer names (200, with their answers), `plan pt`
  adds the new ones (204, batches 19 and 20), which go through every stage and round 2. A round-2 point is written to
  the batch's `round2` list with who named it (both teachers, or the adjudicator); `buildLabels` applies it as
  `changed` (both) or `adjudicated`, and a point with no topic leaves the word without a label (*trem*, which
  `topic-coverage.test.mjs` names).

## 9. Owner answers (2026-12-20)

1. **Spelling:** the 1990 agreement as Portugal applies it (ação, ótimo, but facto, receção). Pre-1990 spellings
   (acção, óptimo) are found by search and accepted in typed answers with the current spelling shown as a correction.
2. **Levels:** estimated A1–B2 lists, built from the European frequency list and placed by native-teacher agents,
   labelled "estimated, not official Camões levels" (P5b).
3. **German meanings gap:** yes. Once the coverage report is in, an AI-written pt→de pack may fill only the common
   words that still have no German meaning, labelled as AI-written and reviewed by teacher agents, like `de-hr-ai`
   (P4).

The rulings of §8 stand as the plan's rulings.

## Appendix A. Prompts for the owner's local session

**A.1 Build and pin the Portuguese packs (after P2/P3/P4/P6 tools are in `develop`).**

> In qinqin (`develop`), build the Portuguese data packs and open a data PR. First try the `portuguese-packs`
> workflow (`gh api` dispatch on a branch from `develop`); if it fails to reach a host, run the same steps here.
> Read each licence again from the source's own page at download time and write what it says, the URL, size,
> SHA-256 and the date into the pins and `ATTRIBUTION.md`, as #558 and #694 did. Inputs: the kaikki.org extracts
> of Portuguese from English Wiktionary (kaikki.org/dictionary/Portuguese/) and from German Wiktionary
> (kaikki.org/dewiktionary/Portugiesisch/), German Wiktionary's German entries (for the translation tables),
> FrequencyWords `content/2018/pt/pt_full.txt` at `525f9b5` (SHA-256 21ac5ba5840001d522f2a7b91cc7cd0b25d24a8dcea3ecf997277662859b8f2f),
> and Tatoeba's per-language `por`, `eng`, `deu`, the `por-eng`, `por-deu` links and the tags export. Run
> `go run ./tools/portuguesepacks build …` from `server/`, check `REPORT.md`, `gaps.tsv` and the variety counts,
> build the release zips with `go run ./tools/datapacks pack --release data-<date>`, upload them, add the pins to
> `plugins/data/remote-packs.tsv` (language `pt`), run `make data` and `QINQIN_REAL_DATA_TESTS=1 go test
> ./cmd/qinqin -run RealPacks`, and open the PR into `develop`. Stop and ask if any licence reads differently from
> `docs/sources.md`.

**A.2 Portuguese Wiktionary extract (only if P2's report shows gaps that pt.wiktionary would fill).**

> Check whether kaikki.org publishes a Portuguese-edition extract (ptwiktionary). If not, download the latest
> `ptwiktionary-*-pages-articles.xml.bz2` from dumps.wikimedia.org, record its size, SHA-256 and the licence
> statement, and run the #558 dump reader for Portuguese entries' *Flexão*/conjugation tables and Portugal/Brazil
> marks. Report the counts; open a PR only for the fill the cloud tool can read.

**A.3 Lingua Libre audio (local-only).**

> Build `commons-audio-pt` the way `commons-audio-zh/ja` are built (docs/sources.md "Wikimedia Commons and Lingua
> Libre"), for `pt-words` lemmas with a Lingua Libre recording **by a speaker whose recorded place is in
> Portugal** (Lingua Libre's speaker data; skip speakers with no place or a place elsewhere), checking each
> file's licence; keep it local-only (never in git or a release). Report how many lemmas got a recording.

**A.4 Licence checks that need the open web.**

> Read and record, without downloading data: FreeDict por-eng, por-deu and deu-por (freedict.org; the TEI
> header's licence and whether each is a WikDict/DBnary set); Linguateca's CETEMPúblico and AC/DC terms (may
> word-frequency counts derived from them be redistributed?); LABEL-LEX's licence (IST); Dicionário Aberto's
> licence; the model card and dataset of each Piper `pt_PT` voice (huggingface.co/rhasspy/piper-voices,
> `pt/pt_PT/*`); whether Tatoeba's tags export has a European/Portugal Portuguese tag and how many `por`
> sentences carry it; and MorphoBr's issue tracker for any statement on the DELAF-PB/FreeLing licence chain.
> Report the findings for `docs/sources.md`; bundle nothing.
