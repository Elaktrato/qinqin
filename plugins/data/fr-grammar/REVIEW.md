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
