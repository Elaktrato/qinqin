# European Portuguese course: review notes (#749)

`course.json` (a start section "Sounds and spelling" of 8 units, ≈ A1 11 units, ≈ A2 16 units, ≈ B1 15 units, 42
reading texts) was written for qinqin and **reviewed by agents acting as native-speaker teachers of European
Portuguese, and its German by agents acting as native German editors, not yet by a person**; the manifest's
attribution and notice say so, and `humanReviewed` is false. The owner checks the first units in use (plan §6).
Licence: CC BY-SA 4.0 (`LICENSE`).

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
| 3 | 13 + 16 + 8 + 7 | 26 | 24 | 2 | 2 (22 more skip words) |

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

### Round 3 (final, on the real fill)

The fill now runs on the rebuilt `pt-levels` (packs build 51144797580) and the Portuguese topic labels. To keep every
reading text within four new words, the builder moved "Where is it?" before "How are you?" (with *a1-estar*) and
reworded eleven texts; the skip list kept only the 78 earlier skips that still occur in a level. The reviewers then
read the whole course with its real word lists. Applied: the contradiction in *a1-how* ("Estou doente" then "only
tired") removed; *pedi uma semana de férias* for *reservei uma semana de folga* (blocking); *a1-present-ar* moved to
the unit whose text first uses *fala*; *há* back in the key dialogue (*Na mesa só há livros*); *Aqui tem.*;
*mora* for *vive* before the -er/-ir lesson; *Vou nadar* before the invitation; *tosta de queijo*; six German
wordings (*Nein, da auch nicht*, *hält in meiner Straße*, *spazieren gegangen*, *ich müsse mich ausruhen*, *noch
klein*, *schöne Seen*); 22 more skip words (plural and feminine contractions such as *aos*, *desta*, *nela*; *lhes*;
*feia*, *empregada*, *despedido*, *relacionado*, *fundos*). Kept, not skipped: *bica*, *sentado*, *imperador*,
*camarada*, *dama*, *cassete*. Two lines changed again after the skips moved *um* and *mim* to later units (*Na mesa
só há livros*, *Um galão e uma tosta de queijo*); the adjudicator accepted both. Rejected: *e* for *mas* in
*a1-who*, „Das ist aber teuer!“.

## Follow-ups (outside this pack)

- Dictionary labels: *bica* (Lisbon), *garoto* (the pt-PT coffee), *rapariga* (Brazil: vulgar), *propina* (Brazil:
  bribe), the pt-PT noun senses of *baixa*, *cabra* and *mano*. Done in `server/tools/portuguesepacks`
  (`gloss-overrides.tsv`; its REVIEW.md, "The course review's follow-ups").
- The form index's false lemmas (*aquelar*, *quartar*, *humanar* and others) come from `pt-forms`; fixing them at the
  source would clean `pt-levels` ≈ B1 for every user, not only the course. Done there too: `pt-forms` leaves out a
  rare verb's forms that are another word's; `pt-levels` had already lost these verbs (#873) and does not change.
- The fill (round 3, not done here as it changes every course): keep a unit's grammar headword and closed sets (numbers to *cem*,
  months, weekdays) in the unit that teaches them; put *gripe*, *tosse*, *constipação* into the health unit; count a
  feminine or plural adjective (*muita*) as its listed form; *menina* and *doutor* belong in ≈ A2 (level list).

## Set phrases (after round 3)

A set phrase the course teaches as one word (*bom dia*, *faz favor*, *por favor*, *casa de banho*) now counts as met
where it stands whole in a reading text, every word of it, in the reading lesson and in the new-word count (round 3's
F1). With it, round 3's F6, F15, F16 and F17 are applied: *Bom dia!* opens the greeting and the café texts, the café
order ends *por favor*, and the toastie is a *tosta mista* again. New words: a1-hello Rita, como, Paulo, Costa;
a1-cafe pastel, nata, mista.

The review inputs and outputs are kept beside the builder's worktree, not in git.

## B1 texts

The 15 ≈ B1 units now have a reading text each, as ≈ A1–A2 do (round 1's follow-up; the teachers' round 1 drafts were
not among the review files kept beside the worktree, so the builder wrote new ones): 70–100 words, set in Portugal,
in the unit's grammar and themes, with English and German translations. A Christmas letter (*espero que*, *oxalá*);
nerves before an interview (*é normal que*, *não acho que*, *talvez*); a surprise party (*sem que*, *embora*,
*caso*, *até que*, the personal infinitive); flat hunting (*que tenha*, *cujo*, *na qual*); a birthday dinner
(*quando tiveres*, *assim que souber*, *hei de*); *se fosse rico*, *quem me dera*; a fado night in the
*mais-que-perfeito*; a news item in reported speech and the passive (*foram aceites*); a wedding list (*mandou-ma*,
*ta mostro*, *damos-lha*, *ficar-vos-emos*); a bad day (*alguém me ligou*, *ninguém o conseguia arranjar*, *estou a
ligar-te*); a new life (*ando a correr*, *cheguei a pensar*, *pôs-se a rir*, *venha a fazer*); security cameras
(*já que*, *apesar de*, *embora*, *aliás*, *ou seja*); two brothers (*quanto mais*, *cada vez mais*, *qualquer*,
*ambos*); an office (*a senhora engenheira*, *está para*, *ficou de*, *por fazer*, *é para*, *tratar por tu*); the
Serra da Estrela (*ao chegarmos*, *seguindo*, *foi mudando*, *pensando bem*). On the real fill (`realdata_test.go`
with the local `pt-words`, `pt-forms`, `pt-frequency` and `pt-levels` builds) each has at most three new words,
mostly names (*Luís*, *Lisboa*, *Cascais*, *Pedro*, *João*) or words the text is about (*oxalá*, *cujo*, *fado*,
*fadista*, *freguesia*, *serra*). `bundled_test.go` now counts ≈ B1 among the written sections. **Not yet reviewed**
by the teachers or the German editors.

**Review.** Two agents acting as native teachers of European Portuguese read the 15 texts with their grammar points and
English translations, two acting as native German editors read the German, and an adjudicator decided the points only
one raised. Nothing was blocking. Applied: *pede que* is "is asking me to" in English; the flat's price before *tanto*
(*E o dono pede 1200 euros por mês!*); *cantava com muita alma*; *Estou a brincar…* for the Brazilian-sounding bare
*Brincadeira…*; "there's no need to be so formal with me" for *trate-me por tu*, and a note on *senhora engenheira*
(a polite address by profession; the German keeps „Frau Ingenieurin“ on purpose); "holds the table"; robberies /
Überfälle for *assaltos*; German „War nur ein Scherz“, „Eben.“, „laufen gegangen bin“, „Dorf aus Steinhäusern“, „am
Tag der Hochzeit“, „Jackentasche“, „hatte zugesagt“ (*ficou de*) and „Diesen Bericht soll er unterschreiben“. The
real fill still places every word; *b1-stories* now meets four new words (*Lisboa*, *muita*, *fadista*, *fado*), the
limit.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of European Portuguese, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/pt-course.md` in the project files).

1 blocking fixed: the German translation of *b1-looking* left out *E o dono pede 1200 euros por mês!*, so the next sentence's „so viel“ referred to nothing.
