# Korean grammar explained in English (beginner to intermediate)

Grammar lessons for standard South Korean (표준어), with the explanations, the summaries and the translations of the
example sentences in English, for English speakers who learn Korean. 100 lessons in four levels of 25 (Level 1 · First
sentences, Level 2 · Everyday Korean, Level 3 · Connected speech, Level 4 · Nuance and reported speech), each with 4–8
example sentences that also make the fill-the-gap exercises. This file records what the pack is, how it was made and
the conventions it follows. The same lessons explained in German are the pack `ko-grammar-de`.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from a list of grammar points the
  project chose (the Korean plan, K14). Nothing was copied or paraphrased from a textbook, a website, TOPIK material,
  the Basic Korean Dictionary or a published grammar list.
- **Not yet reviewed by a person.** Agents acting as native Korean teachers reviewed it in two rounds (`REVIEW.md`); the manifest notice says so.
  Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

TOPIK publishes no grammar syllabus that qinqin could reuse, and its materials are not used. The choice of grammar
points per level and their order are qinqin's own; the four levels run from first sentences to roughly the early
TOPIK II range and are estimates. No Korean levels pack gives them a badge.

Order of teaching: the 해요체 first (level 1), then the formal 합니다체 (level 2), then casual 반말 and the plain forms
(level 3); particles one by one in level 1 and 2; 이다/아니다 and 있다/없다 before tenses and negation; the honorific
-(으)시- and the honorific words in level 2; the irregular verb classes (ㄷ, ㅂ, ㅅ, 르, ㅎ, ㄹ- and 으-drop) and the
adnominal forms at the start of level 3; connectives through levels 2–4; reported speech, guesses, passives and
causatives in level 4.

## How it is built

- The source is `authored/<level>-part-<x>.json`, two fragments per level (the row, an English label and the lesson).
  `node scripts/build-grammar-pack.mjs --pack ko` validates the fragments and writes `lessons.json` and `COVERAGE.md`
  (the row-to-lesson table). Build this pack before `ko-grammar-de`, whose build refuses a lesson this pack does not
  have. Never edit `lessons.json` by hand.
- **Pronunciations.** Where the sound of a sentence differs from its spelling (liaison, tensing, nasalisation,
  aspiration: 학생이에요 is said 학쌩이에요), the example's `reading` is the whole sentence written in Hangul as it is
  said, in the standard pronunciation. The builder accepts only Hangul syllables, spaces and the sentence's own
  punctuation there, and refuses a reading that equals the text (`checkPron`). Explanations quote a pronunciation as
  "(said …)", because the lesson text allows no brackets.
- A cloze gap is a whole word (a space-separated unit, so a word with its particle or ending), and every wrong answer
  must be wrong in its gap. Korean word order is free enough that every example states `noOrder`: true, so the
  word-order exercise is never offered for these packs.
- **Key words** (`words`): the dictionary headwords a lesson teaches (particles, endings and grammar expressions as
  the Basic Korean Dictionary writes them, such as `-으면`, `께서`, `-는데`), named only where that written form is a
  single entry of `ko-words`, so the link cannot land on a homograph (도, 만 and 수 have several entries and are left
  out).

## Conventions

- Korean: standard South Korean, neutral everyday register; the examples are in the 해요체 unless the lesson teaches
  another speech level, and the honorific is used where Korean speakers would use it (teachers, parents, customers).
  Common Korean names (민수, 민지) and places (서울, 부산, 제주도).
- English: plain explanations addressed to "you"; Korean grammar terms in Hangul (해요체, 반말) with an English gloss
  the first time.
