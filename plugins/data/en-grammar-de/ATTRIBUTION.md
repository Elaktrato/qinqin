# English grammar explained in German (British English, ≈ A1–B2)

Grammar lessons for British English, with the explanations, the summaries and the translations of the example
sentences in German, for German speakers who learn English. 113 lessons: 7 sounds lessons (the level "Laute und
Aussprache", every example with its British IPA reading) and 106 grammar lessons in four levels (≈ A1 31, A2 30,
B1 27, B2 18), each with 4–8 example sentences that also make the fill-the-gap exercises and, where the word order is
fixed, the word-order exercises. The explanations compare English with German (the present perfect against the
Perfekt and seit + present, do-questions against verb-second, will against wollen, false friends such as become and
bekommen, the progressive that German lacks) and name the traps German speakers fall into.

The Croatian-explained pack `en-grammar-hr` has the same lessons under the same ids and the same English examples;
its manifest names this pack as `translationOf`, so a workspace shows one of the two packs, in its explanation
language, and progress is shared (docs/contracts/grammar/explanation.json).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons; agents acting as British teachers of
  English, exam writers and native German speakers who teach English reviewed them in seven rounds (`REVIEW.md`).
  Nothing was copied or paraphrased from a textbook, a website, a Cambridge English or British Council publication or
  a published grammar list.
- **Reviewed by agents, not yet by a person.** The Sources page says so (the manifest notice). Corrections are
  welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

The CEFR describes what a learner can do at each level; it publishes no grammar list. The choice of grammar points
per level and their order are qinqin's own; the levels are estimates ("≈ A1" … "≈ B2").

## How it is built

- The source is `authored/sounds.json` and `authored/<level>-part-<x>.json`, one fragment per part of a level.
  `node scripts/build-grammar-pack.mjs --pack en-de --complete` checks every lesson (lengths, 4–8 examples, whole-word
  gaps, a stated `noOrder` on every example, the British IPA symbols of the sounds lessons) and writes `lessons.json`
  and `COVERAGE.md`. Never edit `lessons.json` by hand. Build this pack before `en-grammar-hr`.
- The English of an example (`text`, `focus`, `distractors`, `reading`, `noOrder`, `contrast`, `kinds`, `words`) is
  the same in both packs; a fix to one goes into the other.

## Conventions

- English: British spelling and usage (have got, at the weekend, Shall I...?, half past two); American forms are
  named as American ("im amerikanischen Englisch") where a learner meets them and are never used as wrong answers
  only because they are American.
- IPA: the broad British transcription of the app's English dictionary (Wiktionary style: /ɹ/, /ɛ/, /əʊ/, /ɜː/),
  between slashes, only in the sounds lessons.
- German: standard German, current spelling, the learner addressed as du.
