# Spanish plan: Spanish as a study language (2026-12-23)

Issue **#207** (Spanish) and the Spanish part of **#203** (estimated levels). Read against `origin/develop` at
`bced28103` (v0.14.0 merged back). The **Portuguese plan** (`2026-12-20-portuguese-plan.md`, items P0–P20) is the
template: every engine piece a space-separated, inflected Latin-script language needs is already on `develop`
(profile fields, language-only and one-pair packs, the form index, IPA readings, gender/plural/verb drills, the
course engine, topic labels, starter sets, ready-made decks, Tatoeba filters). This plan builds only what is
Spanish, and reuses Portuguese tools rather than copying them where it can.

## 1. Goal and decisions

**Goal.** Someone with no Spanish makes a Spanish workspace with English or German meanings, follows a reviewed
course from the first sounds to about B1, reads real Spanish in the Reader with lemma lookups (including clitic
forms like *dámelo*, *decírselo*), and studies from ready-made decks (Starter words, estimated levels, Top
500/1000/2000, course units, Spain vs Latin America words), all from data whose licences are recorded.

Decisions:

1. **The variety taught**: asked on a card (2026-12-23). Recommended: **Spain** (vosotros, Spain words, Madrid
   IPA; Latin American words and senses shown and labelled), as for European Portuguese. The data model below
   works for either answer; only the ordering and the authored content depend on it.
2. One language pair per meaning pack (es→en, es→de); shared data in language-only `es-*` packs.
3. CC BY-SA 3.0/4.0 or more permissive data with notices; licences read at download time.
4. Everything learners see in Spanish is reviewed by agents acting as native-speaker teachers (two teachers and an
   adjudicator, `REVIEW.md`, `humanReviewed: false`).
5. Grammar and course explanations in **English and German** (as Portuguese).
6. The Spanish interface already exists (PR 653); nothing to do there.
7. **The demo pack** `es-demo` is retired from seeding once `es-words` and the meaning packs are pinned; tests
   that use it as a small non-CJK fixture keep a copy under `testdata`.

## 2. What exists for `es`

| Area | State | Gap |
|---|---|---|
| Profile (`lang/profile.go`, `profiles.ts`, `profiles.json`) | `es` has a bare profile: no folding, compounds on, no gender aid, no word counts | As `pt`: diacritic folding (with *ñ* handled as below), gender aid, word counts, translation, IPA, compounds off, drills `genders`, `plurals`, `verb-forms` |
| Search / typed answers | Case folding only | `cafe` finds *café*; `nino` finds *niño* after exact matches (so `ano` shows *ano* first, then *año*); a typed slip is accepted and corrected unless it is another word (*año/ano*, *si/sí*, *el/él*, *tu/tú*, *mas/más*) |
| Study-text `lang`, device voice, emblem | `es`, first voice, `es` flag exists | `es` → `es-ES` (or the chosen variety's tag); preferred voice region from the variety |
| Dictionary | `es-demo` (hand-written sample, CC0) | `es-words`, `enwiktionary-es-en`, `dewiktionary-es-de`, `es-forms` |
| Frequency, levels | None | `es-frequency`, `es-levels` (estimated, labelled "≈ A1") |
| Sentences | None | `es-sentences-tatoeba-en`, `es-sentences-tatoeba-de` |
| Grammar, course, starter, decks, topic labels | None | `es-grammar`, `es-grammar-de`, `es-course`, `starter-es.json`, `es-decks`, `labels/es.json` |
| Reader, add-on, feeds | Generic | `es` word counts, translation, Gutenberg `es`, a feed or two |

## 3. Sources (checked 2026-12-23 from this session)

| Source | Use | Licence (as read; re-read at pin time by the workflow) | Notes |
|---|---|---|---|
| English Wiktionary via kaikki.org, Spanish extract (1.12 GB, 814,137 lines, 124,625 non-form-of entries) | `es-words`, `enwiktionary-es-en`, `es-forms` | CC BY-SA 4.0 / GFDL | Sense labels `Spain` 1,490, `Latin-America` 1,275, plus countries (Mexico 2,106, Chile, Rioplatense...). Verb `forms` include the **combined clitic forms** (*háblame*, *hablándolo*, with `combined-form` tags), so the form index covers enclisis without a rule pack. IPA: a phonemic and a phonetic line, with `Spain`/`Latin-America` tags where they differ (*distinción*/*seseo*, *yeísmo*) |
| German Wiktionary via kaikki.org, Spanish extract (8.8 MB, 6,961 entries) | `dewiktionary-es-de` | CC BY-SA 4.0 / GFDL | Small: German meanings need the Portuguese P4 fill from German Wiktionary's **German** entries' translation tables |
| FrequencyWords `content/2018/es/es_full.txt` | `es-frequency`, the base of `es-levels` | README: MIT code, CC BY-SA 4.0 content | OpenSubtitles: mixes Spain and Latin American subtitles; the variety's words get checked by the teachers |
| Tatoeba `spa`, `eng`, `deu`, links | Sentence packs | CC BY 2.0 FR (some CC0) | Mixed varieties: filter with the variety rules (vosotros, *ustedes* imperatives, regional words) like P6 |
| Instituto Cervantes *Plan curricular / Niveles de referencia* | — | Copyrighted, no open licence | Not used; levels are estimates |
| Commons / Lingua Libre audio | Possible local-only pack later | Per file | Not planned in the first pass |

## 4. Tooling

`server/tools/spanishpacks` is built from `portuguesepacks` (kaikki reader, variety model, IPA choice, form index,
translation-table fill, coverage, decks) with Spanish settings; the language-neutral parts go to
`server/tools/internal/packkit` so Lithuanian and Malay can use them too, and Portuguese's golden output must not
change. `ptfrequency`'s frequency and levels builder is used for `es` the same way. A `spanish-packs` workflow
(label `spanish-packs`) builds the packs and release zips; the coordinator gets the run and file names for the
owner's upload, then a pins PR adds them to `remote-packs.tsv`.

## 5. Work items (one PR each, merged into `develop`)

- **S1 Foundation**: profile, folding and *ñ* rule, typed answers, `studyLang`, voice, Gutenberg `es`, contracts
  and fixtures on both sides, `docs/sources.md` Spanish section and `check-sources` rules.
- **S2 Dictionary packs**: `spanishpacks build` → `es-words`, `enwiktionary-es-en`, `dewiktionary-es-de` (with
  the German fill), `es-forms`; variety overrides; workflow; teacher review of a 300-word sample.
- **S3 Frequency and estimated levels** (#203): `es-frequency`, `es-levels` (A1–B2, teacher-placed from the top
  ~8,000 words like `de-levels`), labelled as estimates.
- **S4 Sentences**: Tatoeba packs for es→en and es→de, filtered for the taught variety; teacher review.
- **S5 Grammar lessons**: `es-grammar` (English), `es-grammar-de` (German); teacher review, German prose reviewed
  by German reviewer agents.
- **S6 Word page, cards and drills**: inflection tables for Spanish verbs (incl. *vosotros*/*vos* handling),
  gender and plural drills.
- **S7 Topic labels, starter set, course, decks**: `labels/es.json`, `starter-es.json`, `es-course` (sounds and
  spelling, A1–B1), `es-decks` (themes + Spain vs Latin America); all teacher-reviewed.
- **S8 Reader, add-on, e2e, screenshots, docs**; retire `es-demo`; close #207 and the Spanish part of #203.

Data packs need the owner's upload of release zips before their pins can merge; everything else merges into
`develop` as each PR is green (contract number = develop's + 1 at merge time).
