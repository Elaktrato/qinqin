# Lithuanian plan: dictionary, accents, word forms, levels and the interface (2026-12-23)

Lithuanian (`lt`) as a study language (#206, the Lithuanian part of #203) and as an interface language (v0.15.0,
ROADMAP). Read against `origin/develop` at `bced28103` (v0.14.0 back-merged). The Portuguese work (kaikki-based packs
in `server/tools/portuguesepacks`, `pt-words` / `enwiktionary-pt-en` / `pt-forms` / `pt-frequency` / `pt-levels`) is
the template for the data; Russian is the template for accent marks inside the word (`ReadingStress`, `FoldStress`).
Croatian (PR 695) is the template for the interface language.

## 1. What open Lithuanian data exists (measured 2026-12-23)

Every licence below was read today from the source's own page or file; packs re-read them at build time
(`licences.go` pattern) and record them in `docs/sources.md` and each pack's `ATTRIBUTION.md`.

| Source | What it gives | Size measured today | Licence (read 2026-12-23) | Use |
|---|---|---|---|---|
| English Wiktionary via kaikki.org (`kaikki.org/dictionary/Lithuanian/`, 83.6 MB JSONL) | Meanings in English, **accented headwords** (vaĩkas, namaĩ: 7,614 of 9,414 entries), gender, declension/conjugation tables, form-of pages | **9,414 entries, 7,132 without proper names** (4,190 nouns, 1,553 verbs, 715 adjectives, 267 adverbs); 222,202 table forms; 20,957 form-of pages | CC BY-SA 4.0 / GFDL (Wiktionary:Copyrights) | Main dictionary, `lt-words` + `enwiktionary-lt-en`, most of `lt-forms` |
| German Wiktionary via kaikki.org (`kaikki.org/dewiktionary/Litauisch/`, 2.1 MB) | German meanings | **1,355 entries** (925 nouns, 90 verbs, 37 adjectives); almost no tables | CC BY-SA 4.0 / GFDL | `dewiktionary-lt-de` (thin) |
| Hunspell `lt_LT` (LibreOffice dictionaries, Albertas Agejevas and contributors) | 85,792 stems with affix rules: every inflected form | Knows 97% of the top 1,000, 92% of the top 5,000 and 87% of the top 20,000 subtitle word forms | **BSD 3-clause** (`COPYING`) | Extra forms for `lt-forms` and the lemma rules where Wiktionary has no table; a word list to check AI output against. Its stems are not always lemmas (nežinau → *žino*, pažiūrėk → žiūrėti), so it never decides a lemma alone |
| FrequencyWords `content/2018/lt` (OpenSubtitles) | Word-form frequency | 50k list (subtitle noise: names such as saša, tania) | code MIT, **content CC BY-SA 4.0** (README) | `lt-frequency`, the base of the level estimate |
| UD Lithuanian ALKSNIS and HSE treebanks | Hand-checked form → lemma + tags in running text | ≈70k tokens | **CC BY-SA 4.0** (READMEs) | Test set for the lemmatiser (not shipped as a pack) |
| Tatoeba (`lit`) | Sentences with English/German translations | Not reachable from the cloud; counted in the first Actions build (expected a few thousand) | CC BY 2.0 FR | `lt-sentences-tatoeba-en` / `-de` |
| Not usable | VDU Pedagogic Corpus and the ≈3,000-item CEFR database (no licence named), the Lithuanian Academy dictionaries (DLKŽ, LKŽ: copyright), VDU Kirčiuoklis accentuator and Lemuoklis (no open licence), Apertium `lit` (GPL, above the owner's CC BY-SA 4.0 line), lt.wiktionary (definitions in Lithuanian, not meanings) | — | — | — |

### Coverage against what a learner meets

Frequency forms looked up in the Wiktionary data (headword or any table/form-of form), accents ignored:

| Top N subtitle word forms | Found | Share |
|---|---|---|
| 500 | 422 | 84% |
| 1,000 | 791 | 79% |
| 2,000 | 1,435 | 72% |
| 5,000 | 3,089 | 62% |
| 10,000 | 5,341 | 53% |

Most misses are forms, not missing words: negated verbs (nežinau, nenoriu, nereikia: Lithuanian writes *ne-* onto the
verb), reflexive *-si-* forms (nesijaudink), pronoun forms (šį, kurį, viską) and plurals whose table Wiktionary did
not expand (vaikai). With the Hunspell forms and a *ne-*/*-si-* rule they resolve to a headword. What is left are
words Wiktionary does not have at all: about **200 lemmas behind the top 2,000 forms, 520 behind the top 5,000 and
1,100 behind the top 10,000** (estimated through Hunspell stems), plus names and slang.

**Verdict.** English meanings are thin but usable for ≈ A1–B1: about 7,100 words with accents and tables, and the
frequent gaps are small enough to fill. **German meanings are not**: 1,355 entries cover only the most basic nouns.
German needs an AI-written meaning pack (as `de-hr-ai` for Croatian and `ko-de-ai` for Korean) or Lithuanian stays
English-only in German workspaces. That is the owner's choice (§5, Q1).

## 2. What Lithuanian needs from the app

| Area | Lithuanian | Change |
|---|---|---|
| Profile | Latin script with ą č ę ė į š ų ū ž; spaces; two genders; seven cases; rich verb forms | `lt` profile: `ScriptLatin`, `Readings: ["stress"]` (the accented headword, shown inline like Russian stress and hidden by the Reader's reading setting), `GenderAid: GenderGrammar` (m/f), `WordCounts`, `Translation`, `Compounds: false` |
| Accent marks | Dictionaries mark stress and tone with acute, grave and tilde (vaĩkas, rankà, výras); ordinary text never does | New fold `FoldAccents`: search and typed answers ignore U+0300, U+0301, U+0303, never the letters' own ogonek, caron, dot or macron (ą ≠ a, š ≠ s). Contract fixture on both sides |
| Lookup | Inflection heavy | `lt-forms` form index (like `ru-forms` / `pt-forms`) plus two rules: strip *ne-*/*nebe-* from verbs, move *-si-* reflexive (nesijaudink → jaudintis) |
| Levels | No open CEFR list | `lt-levels`: ≈ A1–B2 estimated by teacher agents over the top frequency lemmas, labelled "estimated, not official", as `de-levels` / `pt-levels` |
| Frequency, Top decks, level decks | — | Come free with `lt-frequency` and `lt-levels` |
| Reader, add-on, Gutenberg | Word mode works for any Latin-script language with a form index | `lt` in the Reader upload languages and Gutenberg's language list |
| Interface | — | `lt` message files (all areas), glossary + review like Croatian; plurals one/few/many/other (CLDR); Android `values-lt`; mails; first-run language list; e2e `chromium-lt` shots |

## 3. Packs

Built by a new `server/tools/lithuanianpacks` (portuguesepacks pattern) and a `lithuanian-packs` workflow (label
`lithuanian-packs`, artifacts with release zips and pin lines). All remote packs on a `data-*` pre-release that the
owner uploads; pin lines go through the coordinator.

| Pack | Pair | Content |
|---|---|---|
| `lt-words` | language-only | Headword, accented reading (`stress`), part of speech, gender, declension/conjugation tables |
| `enwiktionary-lt-en` | lt→en | English meanings |
| `dewiktionary-lt-de` | lt→de | German meanings from German Wiktionary |
| `lt-de-ai` (if Q1) | lt→de | AI-written German meanings for the words German Wiktionary lacks, ≈ the top 8,000 lemmas, labelled AI-written |
| `lt-en-ai` (if Q1) | lt→en | AI-written English meanings for the frequent lemmas Wiktionary lacks (≈ 1,000–1,500), labelled AI-written |
| `lt-forms` | language-only | Form index: Wiktionary tables and form-of pages first, Hunspell expansions for headwords without a table |
| `lt-frequency` | language-only | FrequencyWords lt, lemmatised through `lt-forms` |
| `lt-levels` | language-only | ≈ A1–B2 estimates (bundled if small, like `de-levels`) |
| `lt-sentences-tatoeba-en`, `-de` | one pair each | Tatoeba sentences |

## 4. Work items (one PR each, small, develop merged in often)

- **L0 Sources and plan** (this file, `docs/sources.md` "Lithuanian" section). No contract change.
- **L1 Foundation**: `lt` profile, `FoldAccents` on server, offline search and typed answers, workspace creation and
  seed choice, `ne-`/`-si-` lookup rule, Gutenberg/Reader languages. Contract bump.
- **L2 Packs tool + workflow**: `lithuanianpacks` with fixtures, `lt-words`, `enwiktionary-lt-en`,
  `dewiktionary-lt-de`, `lt-forms`, `lt-frequency`, sentences. First real build in Actions, then zips to the
  coordinator.
- **L3 Levels** (#203): teacher-agent placement over `lt-frequency` × `lt-words`, two rounds, bundled pack.
- **L4 AI meanings** (only if Q1 says so): `lt-de-ai` / `lt-en-ai` with the `germanpacks aipack` method,
  checked against Hunspell and the form index.
- **L5 Interface language**: `lt` messages with drafter and teacher agents, glossary, review record.
- **L6 Starter set and ready-made decks** (after L2/L3): `starter-lt.json` ≈ 150 words, teacher-reviewed.
- Later, not in this run unless asked: course, grammar lessons, Practice drills, audio.

Everything learners see in Lithuanian that qinqin writes or picks (levels, starter words, AI meanings, interface) is
reviewed by agents acting as native Lithuanian teachers (two teachers and an adjudicator, `REVIEW.md`,
`humanReviewed: false`).

## 5. Owner questions

- **Q1. Fill the dictionary gaps with AI-written meanings?** Recommended: yes for German (the only way to get a usable
  German dictionary) and for the frequent English gaps; labelled AI-written, reviewed by teacher agents on a sample.
  Without it, a German workspace shows English meanings for most words.

## 6. Decisions taken without the owner

- 2026-12-23: Hunspell `lt_LT` (BSD) is used for forms only, never as the source of a lemma on its own.
- 2026-12-23: accents are a `stress` reading (Russian's mechanism), not a new reading type: same Reader switch,
  same "hide on known words" behaviour.
- 2026-12-23: Apertium `lit` is not used (GPL is above the owner's licence line).
