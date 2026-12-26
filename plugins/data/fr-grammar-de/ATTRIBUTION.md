# French grammar explained in German (≈ A1–B1)

Grammar lessons for the French of France, with the explanations, the summaries and the translations of the example
sentences in German, for German speakers who learn French. 101 lessons: 10 sounds-and-spelling lessons and 91 grammar
lessons in three levels (≈ A1 33, A2 30, B1 28). They are the lessons of `fr-grammar` (explained in English), lesson
for lesson, written again for German speakers, with the same French examples, gaps, wrong answers, `noOrder` and IPA
readings: the explanations compare French with German (gender and articles, the Perfekt with haben and sein against
avoir and être, du and Sie against tu and vous, Präteritum and Perfekt against imparfait and passé composé, kein
against pas de, zu + Infinitiv against à and de, the Konjunktiv) and name the traps German speakers fall into. One
explanation language per pack.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from the reviewed lessons of
  `fr-grammar`. Agents acting as native German speakers who teach French reviewed every lesson against its English
  source in rounds (`REVIEW.md`). The French was reviewed in `fr-grammar` (its `REVIEW.md`) and was not changed here;
  a test checks that every example, gap, wrong answer and reading is the same in both packs. Nothing was copied or
  paraphrased from a textbook, a website or a published grammar list.
- **Reviewed by agents acting as native-speaker teachers, not yet by a person.** The Sources page says so (the
  manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## How it is built

- The source is `authored/`, the same seven fragments as `fr-grammar`'s. `node scripts/build-grammar-pack.mjs --pack
  fr-de` validates them and writes `lessons.json` and `COVERAGE.md`; build `fr-grammar` first, since this build refuses
  a lesson that pack does not have. Never edit `lessons.json` by hand.

## Conventions

- German: plain explanations addressed to "du", today's spelling. The tenses and moods by their French names, used as
  masculine nouns (der passé composé, den subjonctif), with the German term the first time in a lesson.
