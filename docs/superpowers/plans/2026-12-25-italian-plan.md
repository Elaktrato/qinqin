# Italian plan: Italian as a study language (2026-12-25)

Italian (`it`) as a study language, with English and German meanings, asked for by the owner on 2026-12-25 together
with French. The Spanish plan (`2026-12-23-spanish-plan.md`) is the template: every engine piece an inflected
Latin-script language needs is on `develop`. An Italian interface was not asked for.

## 1. Decisions

1. **Standard Italian** is taught; there is no variety choice to make (regional words are labelled as the dictionary
   labels them).
2. Meanings in **English and German**, one language pair per pack (`enwiktionary-it-en`, `dewiktionary-it-de`), shared
   data in language-only `it-*` packs; grammar and course explanations in English first.
3. **Shared work with French** (agreed with the French thread, 2026-12-25): the French thread builds one kaikki packs
   tool for both languages (`server/tools/romancepacks`, `--language fr|it`, workflow `romance-packs`); this thread
   builds the elided-word lookup both need (profile `elision`, lemma/README.md "Elided words") and adds the Italian
   settings to the tool once it is on `develop`.
4. Everything learners see that qinqin writes or picks (levels, Starter words, grammar, course) is reviewed by agents
   acting as native-speaker teachers (two teachers and an adjudicator, `humanReviewed: false`). Project-written content
   is CC BY-SA 4.0 (`LICENSING.md`).

## 2. Open data (measured 2026-12-25)

| Source | Use | Size today | Licence |
|---|---|---|---|
| English Wiktionary via kaikki.org, Italian extract | `it-words`, `enwiktionary-it-en`, `it-forms` | 743 MB JSONL | CC BY-SA 4.0 / GFDL |
| German Wiktionary via kaikki.org, Italian extract | `dewiktionary-it-de` (+ translation-table fill from German entries) | 26 MB | CC BY-SA 4.0 / GFDL |
| FrequencyWords `content/2018/it` (OpenSubtitles) | `it-frequency`, the base of `it-levels` | 50k list | code MIT, content CC BY-SA 4.0 |
| Tatoeba `ita` with `eng`, `deu` | `it-sentences-tatoeba-en`, `-de` | counted in CI | CC BY 2.0 FR |
| Not usable | the Profilo della lingua italiana / CELI lists (copyright), Nuovo vocabolario di base (no open licence) | — | — |

English Wiktionary writes elided words as headwords with their apostrophe (`l'`, `dell'`, `c'`, `un'`, `quest'`,
`po'`), so the lookup needs no list of its own: the packs tool keeps those headwords.

## 3. Work items (one PR each, into `develop`)

- **I1 Profile and elided words** (this plan): `it` profile (Latin, word counts, diacritics folding, gender from the
  grammar attr, IPA, no compounds, translation), the `elision` profile member and lookup, flag, device voice, contract
  bump.
- **I2 Dictionary packs**: Italian settings in `romancepacks` (IPA choice, gender/plural attrs, conjugation tables,
  forms incl. enclitic forms such as *dammelo*, *farlo*), first CI build, zips to the coordinator, pins after the
  owner's upload.
- **I3 Frequency and estimated levels**: `it-frequency`, `it-levels` (≈ A1–B2, teacher-placed, labelled estimates).
- **I4 Sentences**: Tatoeba packs it→en, it→de.
- **I5 Grammar**: `it-grammar` (English) and `it-grammar-de`.
- **I6 Word page, cards and drills**: verb tables, genders and plurals drills, conjugation trainer.
- **I7 Starter set, topic labels, theme decks, course**.
- **I8 Reader feeds, Gutenberg `it`, add-on, e2e, docs**.
