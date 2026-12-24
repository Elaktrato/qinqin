# English plan: English as a study language (2026-12-24)

English (`en`) as a study language, for learners whose own language is German or Croatian first. Read against
`origin/develop` at `010b8e121` (contract 299). The Spanish and Lithuanian work (kaikki-based packs in
`server/tools/spanishpacks` and `server/tools/lithuanianpacks`, the `tools/internal/packkit` helpers) is the template
for the data; German with Croatian meanings (`de-hr-ai`) is the template for AI-filled meanings.

English is special in one way: it is already every other language's default meaning language (a pack without a
`glossLanguage` has English meanings, and `-` in `remote-packs.tsv` means English). An English dictionary with
English definitions is therefore simply an English pack without a gloss language; the learner's meanings come from
packs with `glossLanguage` `de` or `hr`.

## 1. Open English data (measured 2026-12-24)

| Source | What it gives | Size measured today | Licence | Use |
|---|---|---|---|---|
| English Wiktionary via kaikki.org (`kaikki.org/dictionary/English/`, 3.4 GB JSONL) | Headwords, English definitions, IPA labelled by accent (Received Pronunciation, General American, ...), inflected forms, form-of pages, **translation tables** grouped by sense | 1,499,161 entries, 615,503 lemma headwords (most rare); 99% of the top 1,000 and 96% of the top 5,000 subtitle word forms resolve to a headword | CC BY-SA 4.0 / GFDL | `en-words`, `enwiktionary-en` (English definitions), `en-forms`, and the meanings in other languages from its translation tables |
| Its translation tables, German | German words per English sense | top 1,000 forms: 893 (89%); top 5,000: 4,015 (84%) | as above | `enwiktionary-en-de` |
| Its translation tables, Serbo-Croatian and Croatian | Croatian words per English sense (Latin entries; tone marks such as kȕća stripped; Serbian-only variants such as hleb left out) | top 1,000: 764 (76%); top 5,000: 3,205 (67%) | as above | `enwiktionary-en-hr` |
| German Wiktionary via kaikki.org (`kaikki.org/dewiktionary/Englisch/`, 83 MB) | English entries explained in German | 70,929 entries, ≈11,800 non-form headwords; with the translation tables German reaches 91% of the top 1,000 and 82% of the top 5,000 | CC BY-SA 4.0 / GFDL | `dewiktionary-en-de` |
| FrequencyWords `content/2018/en` (OpenSubtitles) | Word-form frequency | 50k list | code MIT, content CC BY-SA 4.0 | `en-frequency`, the base of the level estimate |
| Tatoeba (`eng`) | Sentences with German and Croatian translations | Not reachable from the cloud sandbox; counted in the first Actions build (German: very many; Croatian: a few thousand) | CC BY 2.0 FR | `en-sentences-tatoeba-de`, `-hr` |
| Not usable | Oxford 3000/5000 and the English Vocabulary Profile (copyright), CEFR-J word list (no open licence for redistribution), WordNet-based learner lists (definitions only) | — | — | — |

Other meaning languages are cheap later: the translation tables also cover Spanish (top 1,000: 888), Japanese (853),
Mandarin (849), Korean (816), Portuguese (879), Russian (883), Lithuanian (663) and Malay (688). The packs tool takes
the language as a flag, so each is one more pack.

**Verdict.** German meanings are good from the start (two Wiktionaries). Croatian meanings cover about three
quarters of the frequent words; the frequent gaps get an AI-written pack (`en-hr-ai`, labelled AI-written, the
`de-hr-ai` method), and teacher agents check the Croatian of the top words, since Wiktionary's Serbo-Croatian tables
mix Croatian, Serbian and Bosnian words.

## 2. What English needs from the app

| Area | English | Change |
|---|---|---|
| Profile (E1) | Latin script, spaces, no gender, IPA in the dictionaries | `en` profile: `ScriptLatin`, `ipa: true`, folding `diacritics` (cafe finds café), `wordCounts`, no compounds, no translation exercises yet (their prompts would be English) |
| Variety | British English (owner's choice on a card, 2026-12-24): American spellings, words and IPA shown and labelled US | Received Pronunciation IPA and British spelling first; the device voice prefers a voice of the United Kingdom, then any English voice |
| Lookup | Little inflection, but irregular forms (went, children, better), contractions (don't, I'm, we'll) and phrasal verbs (pick it up) | `en-forms` form index from Wiktionary forms and form-of pages; contractions as forms of both words; phrasal verbs later through the separable-particle lookup |
| Levels | No open CEFR list | `en-levels`: ≈ A1–C1 estimated by teacher agents over the top frequency lemmas, labelled "estimated, not official" |
| Reader, add-on, Gutenberg, feeds | English has the most texts of any language | `en` in the Reader upload languages, Gutenberg, suggested feeds (BBC Learning English style easy news where licences allow linking) |

## 3. Packs

Built by a new `server/tools/englishpacks` and an `english-packs` workflow (label `english-packs`, artifacts with
release zips and pin lines). Remote packs go on a `data-*` pre-release that the owner uploads; pin lines go through
the coordinator.

| Pack | Pair | Content |
|---|---|---|
| `en-words` | language-only | Headword, IPA (taught variety first, the other labelled), part of speech, irregular forms, labels (US, UK, informal) |
| `enwiktionary-en` | en→en | English definitions (for advanced learners; an English-only dictionary) |
| `enwiktionary-en-de` | en→de | German meanings from the translation tables, grouped by sense |
| `dewiktionary-en-de` | en→de | German meanings from German Wiktionary |
| `enwiktionary-en-hr` | en→hr | Croatian meanings from the translation tables |
| `en-hr-ai` | en→hr | AI-written Croatian meanings for frequent words the tables lack, labelled AI-written |
| `en-forms` | language-only | Form index: Wiktionary forms and form-of pages, contractions |
| `en-frequency` | language-only | FrequencyWords en, lemmatised through `en-forms` |
| `en-levels` | language-only | ≈ A1–C1 estimates (bundled, like `de-levels`) |
| `en-sentences-tatoeba-de`, `-hr` | one pair each | Tatoeba sentences |

## 4. Work items (one PR each)

- **E1 Profile and plan** (this file): `en` profile, flag (letters EN, like Russian's Я: English is spoken in many
  states), contract bump.
- **E2 Packs tool and workflow**: `englishpacks` with fixtures and the packs above but levels and AI; first real build
  in Actions; zips to the coordinator; pins after the owner's upload.
- **E3 Levels**: teacher-agent placement over `en-frequency` × `en-words`, bundled pack.
- **E4 Croatian gaps**: `en-hr-ai` with the `germanpacks aipack` method and a teacher check of the top Croatian
  meanings.
- **E5 Grammar**: `en-grammar-de` and `en-grammar-hr` (lessons explained in German and Croatian, same ids and English
  examples), written and reviewed by teacher agents.
- **E6 Starter set, theme decks, course, Reader/add-on/feeds**, each its own PR, as for the other languages.

Everything learners see that qinqin writes or picks (levels, Starter words, AI meanings, grammar, course) is reviewed
by agents acting as teachers of English for German and Croatian speakers (two teachers and an adjudicator,
`humanReviewed: false`). New project-written content is CC BY-SA 4.0 (`LICENSING.md`).

## 5. Owner decisions

- 2026-12-24: British English is taught; American forms are shown with a US label.

## 6. Decisions taken without the owner

- 2026-12-24: meaning languages German and Croatian first (the coordinator's reading of the owner's ask; German and
  Croatian are the owner's other study pairings), English definitions as a third dictionary.
- 2026-12-24: Croatian meanings come from Wiktionary's Serbo-Croatian Latin entries without tone marks; words tagged
  Serbian or Bosnian only are left out.
