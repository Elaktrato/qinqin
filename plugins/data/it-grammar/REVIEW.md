# it-grammar: review of the Italian grammar lessons

The 100 lessons were reviewed by agents in three rounds, until a round found nothing to fix. **Reviewed by agents
acting as native-speaker teachers, not yet by a person** (the manifest notice says so). The owner reviews in use.

## How it was made

1. **Syllabus.** 100 points in qinqin's own selection and order: 9 sounds-and-spelling points (the seven vowels and
   the written accent, stress, hard and soft c and g, gli, gn and sc, double consonants, s and z, r, h and qu, linking
   and raddoppiamento sintattico), 33 at ≈ A1, 30 at ≈ A2 and 28 at ≈ B1. No textbook, website or exam syllabus was
   used.
2. **Draft.** Seven agents (Claude) acting as teachers of Italian wrote one file each (the sounds lessons, then two
   files per level) from a writing guide: standard Italian, regional forms only named, IPA rules, whole-word gaps whose
   wrong answers must be wrong, a stated `noOrder` for every example, and the build check
   (`node scripts/build-grammar-pack.mjs --pack it --check`) before handing in.

## Who reviewed

Each reviewer was an agent acting as an experienced native-speaker teacher of standard Italian who teaches adult
English and German speakers, with one file to review and fix directly, and the same checklist: is the Italian correct
and natural, is the translation exact, is the rule true at that level and not overstated, is every wrong answer wrong
in standard Italian, is `noOrder` right, is the IPA consistent with the pack's transcription.

- round 1: one agent per file, seven files: about 120 fixes;
- round 2: a fresh agent per file: 43 fixes;
- round 3: four fresh agents, real errors only: no findings.

## What changed

Among the most important fixes:

- Wrong answers that were also correct Italian were replaced: "parcheggerà" in a reported question (a parking still
  ahead), "Mai bevo" (emphatic but grammatical), prende, dice and facci in the Lei imperative lesson.
- Overstated rules were corrected: one-syllable words ending in two vowel letters do not all take an accent (qui, qua,
  mai, poi); superlatives of -co adjectives follow their plural (simpaticissimo); a future after se is not forced when
  the other part is a future; the passato prossimo for a future event is common in speech; da is for going to a
  person's place (da Maria, dal medico), not to a shop (in farmacia).
- Word-order flags were set where a second order is correct, and cleared where none is.
- A few IPA readings were made consistent (più /ˈpju/).

Points the reviewers left on purpose: subjunctive triggers keep the indicative as a wrong answer although casual
speech uses it, and regional forms (meno quarto, ha cominciato for a film) stay wrong answers because the lesson names
them as regional.

The review logs are kept with the project's working files, not in the repository.


## Version 1.1

The explanations no longer compare Italian with German (German sounds, "both groups" of English and German speakers):
the pack is explained in English, so a learner may not know German. Where a comparison helps, it uses an English sound
or English grammar instead. The German-explained twin (it-grammar-de) keeps its German comparisons.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of standard Italian, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the readings. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/it-grammar-*.md` in the project files).

Seven agents, one per fragment, each reading the English and the German pack together, after the English pack lost its German comparisons (PR 1060). 14 blocking fixed: eleven examples whose tiles build a second correct Italian sentence had `noOrder: false` (now `true`); *b1-indicative-or-subjunctive-3* offered *faccia*, which grammars accept after *sono sicura che* for a future event (now *farei*); two German words left in the English pack (*Anfangen zu*, *Bevor*); *b1-fare-causativo* said nothing can stand between *fare* and the infinitive (an adverb can: *mi fa sempre ridere*). Minor fixes among others: *già* and *giù* (the i only softens the g); the passato remoto stress of *loro* forms; *ero al cinema* is right when it sets the scene; *perché* keeps the subject first; a future after *se* or an imperative; *metterci* with a vehicle; *a1-subject-pronouns-3* wrong answer *È* (grammatical) now *Siete*. Both packs still share every example.

## Points found while writing the Korean lessons (2026-12-31)

The agents who wrote and reviewed `it-grammar-ko` listed statements here that were wrong or too absolute. One agent checked
every point, in a reference where it found one: 45 fixed, 1 rejected. A fresh agent then read the corrected lessons and made
9 more fixes (0 blocking), which were not reviewed again. Only explanation text changed; the examples, answers and readings are the same, and the lessons
explained in other languages were not changed. Each decision with its source, and what could only be judged from an agent's own
knowledge: `docs/superpowers/reviews/2026-12-31-romance-grammar-source-fixes/`.
