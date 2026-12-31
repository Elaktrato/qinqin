# fr-grammar: review of the French grammar lessons

The 101 lessons were reviewed by agents in rounds, until a round found nothing to fix. **Reviewed by agents acting as
native-speaker teachers, not yet by a person** (the manifest notice says so). The owner reviews in use.

## How it was made

1. **Syllabus.** 101 points in qinqin's own selection and order: 10 sounds-and-spelling points (the oral vowels, the
   nasal vowels, silent letters, the r and the other consonants, c and g, the accents, liaison, elision, the dropped e
   and rhythm, intonation), 33 at ≈ A1, 30 at ≈ A2 and 28 at ≈ B1. No textbook, website or exam syllabus was used.
2. **Draft.** Seven agents (Claude) acting as teachers of French wrote one file each (the sounds lessons, then two
   files per level) from a writing guide: the French of France, regional and casual forms only named, IPA rules,
   whole-word gaps whose wrong answers must be wrong, a stated `noOrder` for every example, and the build check
   (`node scripts/build-grammar-pack.mjs --pack fr --check`) before handing in.

## Who reviewed

Each reviewer was an agent acting as an experienced native-speaker teacher of French from France who teaches adult
English and German speakers, with one file to review and fix directly, and the same checklist: is the French correct
and natural, is the translation exact, is the rule true at that level and not overstated, is every wrong answer wrong
in standard French, is `noOrder` right, is the focus the point taught, is the IPA a correct broad transcription.

- round 1: one agent per file, seven files: 88 fixes;
- round 2: a fresh agent per file: 58 fixes;
- round 3: a fresh agent per file: 31 fixes;
- round 4: a fresh agent per file: six files with no findings, 19 word-order flags in the last;
- rounds 5 to 7: that last file again, a fresh agent each time: two wording fixes, then no findings.

The agents who wrote and reviewed the German pack found nine more wording points, which were fixed here too.

## What changed

Among the most important fixes:

- Wrong answers that were also correct French were replaced, most often where a spoken form is widely accepted:
  "depuis dix minutes" for a past event, "quand j'arrive" for the future, "j'ai que cinq minutes", "Ce restaurant est
  mieux", "Pouviez-vous", "Je le veux bien", "C'est ce que j'écoute", connectors such as car, puisque and donc that
  still make sense with another logic, and wrong answers that were wrong only because que was not elided.
- Overstated rules were corrected: -er nouns are not all /e/ (mer, hiver); un is /œ̃/ in the dictionaries; liaison is
  made in les‿yeux; long adjectives can come first (un excellent repas); commencer de is rare and literary; ce elides
  only before être; the future after quand is the rule in writing, not in all speech.
- Word-order flags were set where a second order is correct (a time phrase, a purpose clause or s'il vous plaît moved
  to the front), and cleared where the inverted verb and pronoun make one word (Parlez-vous).
- Translations that dropped the point of an example were fixed ("reportedly" for the conditionnel of unconfirmed news,
  "As for him" for a stressed pronoun).

Points the reviewers left on purpose: forms heard in casual speech but wrong in standard French stay wrong answers
where the lesson names them as the mistake to avoid (c'est moi qui a, la robe que j'ai mis, bien qu'il est, Oui to a
negative question), and the agreement of laissé before an infinitive is given both ways.

The review logs are kept with the project's working files, not in the repository.


## Version 1.1

The explanations no longer compare French with German (German sounds, "both groups" of English and German speakers):
the pack is explained in English, so a learner may not know German. Where a comparison helps, it uses an English sound
or English grammar instead. The German-explained twin (fr-grammar-de) keeps its German comparisons.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the French of France, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the readings. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/fr-grammar-*.md` in the project files).

Seven agents, one per fragment, each reading the English and the German pack together, after the English pack lost its German comparisons (PR 1060). 12 blocking fixed: eleven examples whose tiles build a second correct French sentence had `noOrder: false` (now `true`), and *b1-indefinites-more-2* offered *a* ("Aucun élève a répondu", everyday spoken French) as a wrong answer (now *n'a pas*). The English *a2-verbs-preposition* gave examples that contradicted its rule and *b1-conditionnel-passe* ended with the opposite of what it taught; both rewritten. Minor fixes among others: *à le* is wrong only before a noun; *très faim* although *faim* is a noun; adjectives used as adverbs (*ça coûte cher*, *parler fort*); *Quelle est la date d'aujourd'hui ?*; *nous nous sommes rencontrés*; the last syllable of a group carries the melody's rise or fall; the last German comparison in the English pack (*obwohl*) replaced by English *although*; nine sounds examples with only one possible order now `noOrder: false`. Both packs still share every example.

## Points found while writing the Korean lessons (2026-12-31)

The agents who wrote and reviewed `fr-grammar-ko` listed statements here that were wrong or too absolute. One agent checked
every point, in a reference where it found one: 50 fixed, 2 rejected. A fresh agent then read the corrected lessons and made
9 more fixes (1 blocking), which were not reviewed again. Only explanation text changed; the examples, answers and readings are the same, and the lessons
explained in other languages were not changed. Each decision with its source, and what could only be judged from an agent's own
knowledge: `docs/superpowers/reviews/2026-12-31-romance-grammar-source-fixes/`.
