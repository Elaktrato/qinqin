# European Portuguese course: review notes (#749)

`course.json` (a start section "Sounds and spelling" of 8 units, ≈ A1 11 units, ≈ A2 16 units, ≈ B1 15 units, 27
reading texts) was written for qinqin and **reviewed by agents acting as native-speaker teachers of European
Portuguese, and its German by agents acting as native German editors, not yet by a person**; the manifest's
attribution and notice say so, and `humanReviewed` is false. The owner checks the first units in use (plan §6).
Licence: CC BY 4.0 (`LICENSE`).

## How it was made

1. **Draft (the builder, 2026-12-22).** The start section (a welcome note on the Portuguese of Portugal and the 1990
   spelling, the 12 `pt-grammar` pronunciation lessons grouped in five units, first phrases with *tu* and *o senhor /
   a senhora*, numbers 0–20) with its notes and checks in English and German; the level sections, their units' themes
   (topic ids) and the placement of every `pt-grammar` lesson of the level; the units filled on a scratch database
   seeded from the `portuguese-packs` build of run 51056719839 (develop at `13662049c`: `pt-words`, `pt-forms`,
   `pt-frequency`, `pt-levels`, the Tatoeba packs) with the bundled `pt-grammar`, `pt-grammar-de` and `pt-lemma`; one
   short text per unit of ≈ A1–A2, set in Portugal, with English and German translations, checked against the words
   reached at that point (`server/internal/courses/realdata_test.go`, which now loads the lemma-rules packs so that
   *chamo-me* and *vejo-os* are read as the reader reads them).
2. **Review of the whole course**, as the learner sees it in both languages, with the grammar lesson titles, the
   words the fill puts in each unit and the ≈ B1 candidates (Agent runs, no tools beyond reading the inputs):
   - `pt-teacher-1`: a native speaker from Lisbon, fifteen years teaching *Português Língua Estrangeira* to adults
     (A1–B2, CAPLE), strict about pt-PT usage, AO1990 spelling, clitic placement and register, quick to flag
     Brazilianisms;
   - `pt-teacher-2`: a native speaker from Porto who lived in Germany, teaches Portuguese to German- and
     English-speaking adults and writes graded readers; checks the English and German translations, false friends
     and the explanations of sounds;
   - `de-reviewer-1`: a native German speaker from Hamburg, editor of adult-education language course books, and
     `de-reviewer-2`: a native German speaker from Leipzig who teaches Portuguese at a Volkshochschule (the German of
     the titles, notes, checks and translations);
   - `pt-adjudicator`: the head of a PLE department at a Portuguese university, who saw every review and the builder's
     facts (the fill cannot move a word; a grammar lesson stays in its level's section, once; reading texts only in
     ≈ A1–A2; the four-new-word rule; no IPA line under examples) and decided every point, with exact texts.
3. **Applied** by the builder, the course checks and the fill run again after each round.

## Rounds

| Round | Points (all reviewers) | Decisions | Accepted | Rejected | Blocking applied |
| --- | --- | --- | --- | --- | --- |
| 1 | 43 + 39 + 31 + 26 | 60 | 56 | 4 | 9 |
| 2 | 11 + 16 + 11 + 8 | 32 | 29 | 3 | 1 (ten more skip words) |

### Round 1

- **Start section.** The welcome note names Lisbon's norm "taught across the country", dates the old spelling to texts
  printed before about 2012 and still used by some writers; greetings: *olá* is less polite than *bom dia* with
  strangers, *até já* added, *Igualmente!* as the answer to *Muito prazer*, *não tem de quê*, *Dá licença?*; German
  wording throughout (Rechtschreibabkommen, du in explanations, „Aussprache und Schreibung“).
- **≈ A1.** *a1-reflexive* moved to the daily-routine unit (whose text opens with *Levanto-me*); "What I like" moved
  after "In town" (its *ir* + infinitive needs the present of *ir*); bread and rolls made consistent; *um café* for
  *uma bica* (Lisbon only); German translations corrected („Und du?“, „junge Frau“ for *rapariga*, the breakfast
  sentence).
- **≈ A2.** *a2-clitic-placement* moved to the family unit, *a2-answers* to the home unit; the a2-city text no longer
  gives walking directions and then says not to walk; *Aquilo de que mais gosto* (*gostar de*); a new note on false
  friends (*constipado*, *propina*, *apelido*, *esquisito*, *pretender*, *puxe*).
- **≈ B1.** *b1-gerund* to the travel unit (which had none), German titles; the **skip list**: 231 ≈ B1 forms the fill
  leaves out (inflected forms such as *é*, *estou*; false lemmas of the form index such as *aquelar*, *quartar*;
  names; Brazilian-only words; vulgar words; military, crime and fantasy genre words of the subtitle corpus). Kept as
  real B1 words: *armar*, *formar*, *fundar*, *obrigar*, *portar*, *procura*, *topar*, *reino*, *assassinar*,
  *assassino*, *homicídio*, *raptar*, *refém*, *traficante*.
- **Not applied, and why:** reading texts for ≈ B1 (the course has texts in ≈ A1–A2 only, as the Russian course; both
  teachers' drafts are kept as a follow-up); German respellings of the weak vowels (the lessons teach them in IPA); a
  comparison with German „Sie“ (the English page would lose parity); a dictionary label for *rapariga* (outside the
  course).

### Round 2

No reviewer had a blocking point. Applied: the futuro unit before the condicional unit (the conditional is built on
the future stem); "Stories from the past" (*mais-que-perfeito*) before "Who said what" (reported speech), with
*b1-double-participles* after the passive; *tosta mista*; *Não os vejo muito* (a pronoun before the verb in the unit
that teaches it); guillemets for quoted speech inside a paragraph; *lagoas* for the crater lakes of São Miguel;
*lindíssima* for the -íssimo half of the superlatives lesson; *atualmente* added to the false friends; ten more skip
words (*graças*, *bolas*, *cabra*, *surpreendido*, *projetar*, *quão*, *bruxa*, *príncipe*, *mano*, *rock*; *baixa*
kept: *estar de baixa*, *a Baixa*). Not applied: *auch, um* (the comma already stands before *auch*), a second
pronoun change in the family text (it would read as if the grandmother phones too), the Brazilian sense of *propina*
in the note (a dictionary matter).

## Follow-ups (outside this pack)

- Dictionary labels: *bica* (Lisbon), *garoto* (the pt-PT coffee), *rapariga* (Brazil: vulgar), *propina* (Brazil:
  bribe), the pt-PT noun senses of *baixa*, *cabra* and *mano*.
- The form index's false lemmas (*aquelar*, *quartar*, *humanar* and others) come from `pt-forms`; fixing them at the
  source would clean `pt-levels` ≈ B1 for every user, not only the course.
- ≈ B1 reading texts (drafts in the round 1 reviews).

The review inputs and outputs are kept beside the builder's worktree, not in git.
