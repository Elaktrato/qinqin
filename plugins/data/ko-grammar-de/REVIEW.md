# Review state of ko-grammar-de

`humanReviewed: false`. **An AI agent drafted this pack; a teacher review is pending.** The 100 lessons were written
for qinqin by an AI model (Claude, Anthropic) as plan item K14 of the Korean plan (owner answer Q6 a: lessons with
English explanations in `ko-grammar` and German explanations in `ko-grammar-de`). No person and no agent acting as a
teacher has reviewed them yet. The manifest's attribution and notice say so. Licence: CC BY 4.0 (`LICENSE`).

## How it was made

1. **Syllabus.** 100 grammar points in qinqin's own selection and order, in four levels of 25: particles one by one,
   the speech levels (해요체, then 합니다체, then 반말 and the plain forms), 이다/아니다, 있다/없다, the tenses,
   negation (안, 못, -지 않다, -지 못하다), connectives, the honorific -(으)시- and the honorific words, the irregular verb
   classes, the adnominal forms and the common patterns of the TOPIK I–II range. No textbook, website, TOPIK material
   or published list was used.
2. **Draft.** Each lesson was written in English and German together, with the same Korean examples: 4–8 examples, one
   or two contrast examples (a near form that the gap must not take), the Hangul pronunciation of the whole sentence
   where it differs from the spelling, whole-word gaps with two wrong answers each.
3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ko --complete` and `--pack ko-de
   --complete` (lengths, no markup, the gap once and whole words, wrong answers distinct, the pronunciation in Hangul
   with the sentence's punctuation, every German lesson present in the English pack).

## What the teacher review should check

- Every explanation for correctness and for what a learner at that level needs; the level placement of each point.
- Every pronunciation (`reading`): the standard pronunciation (표준 발음법), especially tensing after ㄹ adnominals
  (할 수, 갈 때), ㄴ-insertion (할 일), aspiration (좋다, 못 해요) and liaison across words.
- Every wrong answer: it must be wrong in its gap, not merely less usual.
- The translations, and the German register (du/Sie) against the Korean speech level.
- Key words (`words`): only written forms that are one entry of `ko-words` are named; the reviewer may add the
  right homograph once the format can name an entry by its key.

## Not covered

- Advanced (TOPIK 5–6) grammar, written-style endings (-(으)ㄴ/는다 in essays beyond indirect speech, -(으)며,
  -(으)ㄹ지라도), and archaic or dialect forms.
- Links to the Basic Korean Dictionary's grammar entries beyond key words: the lesson format names a word by its
  written form, not by a dictionary key, so homographs are left out.
