# European Portuguese example sentences: teacher review notes (#744)

`pt-sentences-tatoeba-en` and `pt-sentences-tatoeba-de` show Tatoeba's sentences as their owners wrote them; the
project chooses which ones a learner meets and under which word. Tatoeba has one code (`por`) for Portugal and Brazil
and most of its Portuguese is Brazilian, so the choice has two parts: the **variety filter and the filing rules** in
`rules.json` ("portuguese"), which run on every sentence, and the **sentence review** of what the filter keeps for the
most frequent words, whose removals go into `skip-pt.tsv` beside this file with the reason. Tatoeba's text is never
edited. **Reviewed by agents acting as native-speaker teachers of European Portuguese, not yet by a person**
(humanReviewed: false; the packs' notice says so).

## Who reviews

Two teachers, independently, and an adjudicator who sees both answers (`claude -p --effort high`, no tools; plan §4;
the prompts of the sentence review are in `scripts/pt-sentence-review.mjs`):

- `pt-teacher-1`: a native speaker from Lisbon, fifteen years teaching Português Língua Estrangeira to adults (A1–B2,
  CAPLE), strict about European usage, the 1990 spelling as Portugal applies it, clitic placement and register;
- `pt-teacher-2`: a native speaker from Porto who lived in Germany, teaches Portuguese to German- and English-speaking
  adults and writes graded readers; checks the English and German translations and false friends too;
- `pt-adjudicator`: the head of a Português Língua Estrangeira department at a Portuguese university; decides every
  point the teachers raised.

## The rules (rules round 1, 2026-12-22)

The first filter (Brazilian words, the progressive with *estar*, five pronouns at the start, two *fato* phrases, a
filing rule by the word before) went to both teachers with the fixture's results; the adjudicator decided every point
they raised (the prompts and answers stayed in the builder's session; this section is their summary). What changed:

- **False positives fixed.** *Fato* phrases now need the "fact" reading (*o fato é que*, *de fato,*): *O fato é novo*
  (the suit) stays. A sentence start after . ! ? … needs a capital (*O Dr. me disse* is no start). *estado* counts as
  *estar* only after *ter*/*haver*; *estada*, *estados*, *tão* never. *Orlando* and *o formando* are no gerunds (a
  capital, or after an article, possessive or preposition); *bem-estar* is one word; *ficar sabendo* is exempt; a stop
  word (*e*, *que*, *quando* …), a form of *ir* or *vir* or *a* + infinitive ends the search for the gerund.
  `neverMarkers` (*sector*, *facto*, *contacto*, *estômago*, *trem de aterragem*, *abacaxi*, forms in *-ámos*) are never
  markers.
- **Missed Brazilian sentences added.** The progressive with *ficar*, *continuar* and *andar* (gerund next) and spoken
  *tá*, *tava*; a subject before the pronoun (*Eu te amo*, *Ele nos ajudou*, *nos* only before a verb in *-mos* or
  without *-s*); `brazilianWords` (*ônibus*, *banheiro*, *Moscou*, *quatorze* … whatever the dictionary says); and 45
  phrases (*todo mundo*, *café da manhã*, *Por que você*, *Meu nome é*, *pode me ajudar*, *com você*, *para você* at a
  clause's end, *o celular*, *suco de laranja* …), matched against each sentence of a text with Unicode word bounds.
- **Tags.** The lists of European and Brazilian tags, compared without case, accents and brackets. A European tag
  saves a sentence from every marker except a spelling from before 1990; a sentence with both kinds goes through the
  markers; the bare tags *Portugal*, *Brazil*, *Brasil* name a topic and are not used.
- **Filing.** A verb form spelled like another word (*como*, *gosto*, *casa*, *jantar*) is the noun only after an
  article, determiner or preposition it agrees with (*esta casa*, *os gostos*; never an infinitive after *a*, *para*,
  *sem o* …), the verb only after a subject, *não* or an object pronoun it agrees with (*ele casa*); *o*, *a*, *os*,
  *as*, *nos* after *não*, *que* or a subject are pronouns and say nothing; *já* counts only first or after a subject;
  *Gosto de* first in a sentence is the verb. *Como*, *para*, *era*, *são*, *vale* and other function words are never
  filed this way. In every other case the word is not filed.
- **Held words.** *fato*, *apelido*, *propina*, *camisola*, *rapariga*, *bicha*, *terno*, *legal*, *tela*, *grama*,
  *suco*, *dirigir*, *pegar*, *peão*, *sítio*, *concreto* have a meaning only Brazil uses: their sentences go to the
  review sample (rank 0) and into no pack until the teachers have read them (`heldWords`).
- **Later (a follow-up issue):** ranking sentences by European evidence and by owner, limiting *você*, ranking a
  missing article lower, keeping *óptimo* sentences as evidence of a European owner, fixed frames for *para*, *como*,
  *nada*.

**Not applied as decided, and why:** the adjudicator asked to file *fato* as "suit" only with a clothing signal
(*gravata*, *vestir* …). *Fato* is on `heldWords` instead, which is stricter (no example until reviewed); the
adjudicator accepted it in round 2.

## The rules (rules round 2, 2026-12-22): the implementation checked

The adjudicator compared the implemented `rules.json` section with the decision, given ten points where the builder
deviated or chose a detail. Verdict: **no blocking issue**. Accepted: *fato*
held (above); a two-word `neverMarker` exempts its words in the whole sentence; the tag precedence; the context rule
only for words whose readings mix a verb and another word, and two readings that both agree are not filed (*o
seguro*); a held word with two entries of one part of speech gets no sentence. Changed as asked:

- `gerundNotAfter` leaves out *nos*, *os* and *as* (before a gerund they are the Brazilian pronoun: *está nos
  ajudando*) and adds the contracted demonstratives (*neste*, *daquele* …);
- the one-word `neverMarkers` are hidden from the ê/ô phrase only (`"masked": true`), so *suco de abacaxi* still matches
  its phrase;
- *trem* is on `heldWords` for good: the sentences that pass the filter say *trem de aterragem*, and the dictionary's
  *trem* is the Brazilian train;
- the random sample of dropped sentences takes those with at least one word outside the first 1,500;
- the report names every held word that has no sentence to review (to hand-pick its examples);
- the report's tag list matches the normalised tag and also lists *ptbr*, *angol…*, *moçambi…* and every check tag.

The shared filter already drops the quality tags `@change`, `@check`, `@delete` and `@needs native check` (also when a
European tag is present), as the adjudicator required.

## Before the first release (blocking)

The adjudicator has not seen the real export: the values are reasoned, not measured. On the first `portuguese-packs`
run, and before its packs are pinned, the teachers read:

1. **The real tag names**: `report-pt.txt`, "tags that may name a variety"; the tag lists are corrected against it.
2. **`check-pt.tsv`**, which the build writes: the 300 words that drop the most sentences by the dictionary rule, each
   with its marker and one example (a wrong one goes into `neverMarkers`); up to 10 sentences per phrase (a phrase that
   drops a correct, ordinary European sentence is narrowed or removed); 200 kept and 200 dropped sentences with words
   outside the first 1,500.
3. **`review-pt.tsv`**: the sentence review below, held words included.

## Round 0 (2026-12-22): the fixture

The real files cannot be downloaded from the cloud sessions (Tatoeba answers 403), so the review step was built and
run on the hand-made fixture (`testdata/portuguese/`, before rules round 1): 112 lines (sentences shown under 54 words).
The batches with every answer are in `testdata/portuguese/review/`, the skip list `apply` wrote is
`testdata/portuguese/review/skip-pt.tsv`, and `TestPortugueseReviewSkipList` checks the build reads it.

- Each teacher wanted 22 lines skipped; they agreed on 21. The adjudicator decided the 23 lines either flagged: 22
  skipped (13 for the Portuguese, 7 for the English translation, 2 for the German one), 1 kept. They became 8 skip
  lines (a sentence shown under several words is one line).
- **The Portuguese:** *É uma ação boa* (unidiomatic word order: *uma boa ação*), *Ele está comendo pão* (the Brazilian
  progressive, kept by its European tag: the review catches what a wrong tag lets through), *Estamos em casa, comendo
  pão* (the Brazilian gerund after a comma, which the filter's punctuation rule lets through), *O gosto é bom* (for
  food, Portugal says *sabe bem*), *Dar-lhe-ei o livro* (correct, but literary mesoclisis learners should not copy).
- **The translations:** *Eu leio* and *Eu falo* translated as "I'm reading", "I'm talking" (the progressive is *estou
  a*); *Diga-me a verdade* as German *Sag mir* (the register is *Sagen Sie*).
- **What this says about the real data:** the filter cannot see word order or register; the review has to. The
  gerund after a comma is common in Brazilian Portuguese and rare in Portugal; if the first real round finds many, a
  rule is a follow-up.

## Running the real review (after the first `portuguese-packs` run)

1. **Get the files.** From the run's `portuguese-packs-report` artifact (`review-pt.tsv`, `variety-pt.tsv`,
   `check-pt.tsv`), or from the job log, where the build step prints each gzipped and base64-encoded between markers:

   ```sh
   gh api repos/Elaktrato/qinqin/actions/jobs/<job id>/logs > job.log
   for f in review-pt.tsv variety-pt.tsv check-pt.tsv; do
     sed -n "/--- $f.gz.b64 begin ---/,/--- $f.gz.b64 end ---/p" job.log | sed '1d;$d' \
       | sed -E 's/^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z //' | base64 -d | gunzip > "$f"
   done
   ```

2. **The blocking checks** above: the tags and `check-pt.tsv` go to the two teachers and the adjudicator as a rules
   round; their changes go into `rules.json` (and are recorded here).
3. **Review the sentences** (from the repository root; the work folder is git-ignored; 40-line batches):

   ```sh
   node scripts/pt-sentence-review.mjs plan --sample review-pt.tsv
   node scripts/pt-sentence-review.mjs run a --jobs 4
   node scripts/pt-sentence-review.mjs run b --jobs 4
   node scripts/pt-sentence-review.mjs run c --jobs 4
   node scripts/pt-sentence-review.mjs apply
   ```

   `run` asks a batch again (up to three times) for answers that are missing or do not parse; run a stage again to
   finish what is left. `apply` refuses while a line is undecided, adds one line to `skip-pt.tsv` for every decided
   removal and prints the counts. A held word (rank 0) whose sentences the teachers found European leaves `heldWords`
   in the same change (*trem* stays).
4. **Record the round here**, commit `skip-pt.tsv`, `rules.json` and this file in a pull request, and run the workflow
   again on it (label `portuguese-packs`). `report-pt.txt` of that run shows the skip lines that matched; the zips of
   that run are the ones to pin (gloss `-` for the English pack, `de` for the German one).
5. **Later builds** bring new and changed sentences: review the lines of the new `review-pt.tsv` whose id is not in the
   last round's sample, and add a round here.
