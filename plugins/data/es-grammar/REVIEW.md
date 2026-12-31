# Spanish grammar explained in English: review notes (#207)

`humanReviewed: false`. The 91 lessons of ≈ A1–B1 and the 11 sounds-and-spelling lessons were written for qinqin by
an AI model and **reviewed by agents acting as native-speaker teachers of the Spanish of Spain, not yet by a person**;
the manifest's attribution and notice say so. The owner reviews and corrects them later, in use. Licence: CC BY-SA 4.0
(`LICENSE`).

## How it was made

1. **Syllabus.** 102 points in qinqin's own selection and order, each with a short content brief (what to teach, the
   typical mistakes of English and German speakers, what to leave for a later lesson): 11 sounds-and-spelling points
   (vowels, stress and the written accent, b/v/d, distinción, g and j, yeísmo, r and rr, ch/ñ/h/x, diphthongs, linking,
   intonation), 33 at ≈ A1 (pronouns and tú, vosotros, usted, gender and articles, ser, estar and hay, the present
   tense and its stem changes, gustar, ir a, reflexive verbs, possessives and demonstratives, numbers, time and dates,
   negation and questions), 30 at ≈ A2 (object pronouns and leísmo de persona, the pretérito perfecto as Spain uses it,
   the indefinido and the imperfecto and how they differ, the imperative with pronouns, por and para, comparison, the
   future and the conditional of courtesy, relatives, narrative connectors) and 28 at ≈ B1 (the present, perfect and
   imperfect subjunctive and their triggers, si clauses, the pluscuamperfecto, the future of probability, reported
   speech, the passive with se, gerund periphrases, verbs of change, neuter lo, extended relatives and connectors). No
   textbook, website, Instituto Cervantes publication or published grammar list was used.
2. **Draft.** The syllabus was drafted in seven chunks (the sounds lessons, then two chunks per level: 17 and 16
   lessons at ≈ A1, 15 and 15 at ≈ A2, 14 and 14 at ≈ B1) by AI agents (Claude) acting as teachers of Spanish in
   Madrid, with a writing guide: the Spanish of Spain as the norm (vosotros, Spain's words, the perfecto for today,
   leísmo de persona accepted), Latin American forms only in the explanation and labelled, today's RAE spelling, IPA
   readings of Madrid Spanish only where the sound teaches something and in every sounds example, whole-word gaps whose
   wrong answers must be wrong in Spain's Spanish, a stated `noOrder` for every example, the build's limits
   (`scripts/build-grammar-pack.mjs --pack es --check` before handing in). The European Portuguese pack was the model
   for format, length and exercise design.
3. **Teacher review, round 1** (each level: the sounds and ≈ A1 lessons, ≈ A2, ≈ B1). Two agents acting as native
   teachers from Madrid (RAE norm, Spain's usage) reviewed every lesson independently: is the Spanish correct and
   natural in Spain today, is the explanation true and clear at that level, is every wrong answer wrong (with and
   without a subject pronoun, with vosotros and usted, with leísmo, with another tense that fits), is `noOrder` right,
   are the IPA readings and translations right. Each finding was graded blocking or minor.
4. **Adjudicator** (an agent acting as the head of the Spanish (ELE) department of a Madrid language school), who read
   both reviews against the lessons, decided every finding (accept, or reject with a reason), applied the accepted ones
   in the source files and ran the build check. The round-1 adjudicator checked the word-order exercise against the real
   tokeniser: it splits on spaces and keeps capitals and punctuation on their word, so a `noOrder` finding was accepted
   only when another correct order can be built from the exact tiles. Later rounds used the same rule.
5. **Rounds 2 to 5.** Each round one fresh agent acting as a native teacher of Spanish per level (from Valladolid, from
   Toledo, and others; one also a phonetics specialist) read every lesson again, and the adjudicator decided and applied
   their findings, until a round had **no blocking point** (round 5).

## Rounds

Points decided by the adjudicator per round (decisions files of the review; a point can merge the same finding of two
reviewers).

| Round | Reviewers per level | Accepted (blocking) | Rejected |
|---|---|---|---|
| r1 | two teachers + adjudicator | 153 (55): sounds and ≈ A1 51 (25), ≈ A2 50 (16), ≈ B1 52 (14) | 20 |
| r2 | one fresh teacher + adjudicator | 47 (5) | 1 |
| r3 | one fresh teacher + adjudicator | 66 (9) | 1 |
| r4 | one fresh teacher + adjudicator (blocking points only) | 8 (8) | 0 |
| r5 | one fresh teacher | no blocking point (6 minor points, recorded, not applied) | – |

In all: 274 points applied (77 of them blocking), 22 rejected. Round 5 found no blocking point in any level.

## What the review changed most

- **Wrong answers that were also right.** The most frequent blocking point: a wrong choice a native would accept in
  Spain (¿Qué es este? about a known thing, A la mañana in the north of Spain, anoche with the perfecto, Es un bar en
  la plaza for hay, habías ya estado), replaced by a choice that is wrong in every reading.
- **Word order.** `noOrder` set to true wherever the exact tiles build a second correct sentence (a subject after the
  verb in narration, a fronted place or time, two sentences that can swap); examples that stayed word-order exercises
  were checked against the tiles.
- **IPA.** Readings made consistent with the sounds lessons: soft β, ð, ɣ after a vowel or a consonant other than a
  nasal (and l for d), the nasal assimilation (em maˈðɾið), no stress mark on one-syllable words.
- **Explanations.** Rules that were too absolute or described Latin America made true for Spain (the perfecto for
  today, ustedes, leísmo, por and para, the pluscuamperfecto with ya and nunca), and a note for German speakers on
  pero, sino and sondern.

## The German pack

`es-grammar-de` was written from these lessons after round 5 and reviewed for its German (its `REVIEW.md`); it changed
no Spanish, so the two packs teach the same 102 lessons with the same examples and lesson ids.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the Spanish of Spain, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the readings. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/es-grammar-*.md` in the project files).

Seven agents, one per fragment, each reading the English and the German pack together. 1 blocking fixed: *sounds-vowels* named the stressed vowel of *Barcelona* as e (it is o). 13 minor fixed, among them: *mil* has no plural *as a number* (*miles de* is a noun); most verbs in -cer/-cir take -zco, with *hacer* and *decir* named as exceptions; German speakers do not add an article before a job (only English speakers do); *cinco y veinte* is heard as a clock time; German *seit* takes the present; the *si* clause rule now says “in a condition” (*no sé si vendrá* is fine); the subjunctive after *decir* carries the order; *un don nadie*; *a2-perfecto-vs-indefinido-2* had a second correct tile order and is now `noOrder: true`. Both packs still share every example.

## Points found while writing the Korean lessons (2026-12-31)

The agents who wrote and reviewed `es-grammar-ko` listed statements here that were wrong or too absolute. One agent checked
every point, in a reference where it found one: 21 fixed, 0 rejected. A fresh agent then read the corrected lessons and made
5 more fixes (1 blocking), which were not reviewed again. Only explanation text changed; the examples, answers and readings are the same, and the lessons
explained in other languages were not changed. Each decision with its source, and what could only be judged from an agent's own
knowledge: `docs/superpowers/reviews/2026-12-31-romance-grammar-source-fixes/`.

The reading of *porque* in `a1-question-words` example 7 was corrected afterwards in every Spanish pack: unstressed, /poɾke/.
