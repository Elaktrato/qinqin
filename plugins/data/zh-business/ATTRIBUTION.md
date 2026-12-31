# Business Chinese

A specialised course beside the Chinese course (`zh-course`): the Chinese of work in mainland China, for learners at
about HSK 3–4, in three sections. Meeting people (introductions, business cards and titles, WeChat and the phone,
formal emails, the office), doing business (meetings and opinions, money and figures, prices and contracts,
presenting results) and relationships (business dinners, gifts, red envelopes, face and connections, trade fairs and
factory visits, CVs and interviews). Simplified characters, pinyin with tone marks, explanations in English. Format:
`docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the dialogues, the email, the report and their English
  translations are original; nothing was copied or paraphrased from a textbook, a guidebook, a website or a published
  word list. Set phrases (幸会, 久仰, 此致敬礼, 顺祝商祺, 以茶代酒 …) are common Chinese usage. Facts about labour
  rules, deposits and the Canton Fair were checked against public sources (see `REVIEW.md`); no text was taken
  from them.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms; each server looks them up in its installed dictionary
(CC-CEDICT), so a word's meanings follow that dictionary's licence. The grammar lessons it names
(`hsk4-zuowei-anzhao`, `hsk3-ba-place-recipient`, `hsk4-prep-jiang-you-jiao-rang`, `hsk3-fixed-formats-scope`,
`hsk4-coordinate-clauses`, `hsk4-decimals-fractions`, `hsk4-conditional-yaoshi-fouze`, `hsk4-sequence-clauses`,
`hsk4-frames-emphatic`, `hsk4-adversative-clauses`, `hsk4-comparison-buru`, `hsk3-time-since-action`) are those of the
bundled `zh-grammar` pack. The source the file is generated from lives outside the repository (`gen.py` and its
units); edit the generator, not the JSON, when it is at hand. `grammarLanguages` names `zh-grammar-de`, `zh-grammar-hr`, `zh-grammar-ja`, `zh-grammar-ko`, `zh-grammar-es` and `zh-grammar-ru`, the same lessons explained in German, Croatian, Japanese, Korean, Spanish and Russian, which a German, Croatian, Japanese, Korean, Spanish or Russian interface shows when
it is installed. This entry was added to the JSON by hand; add it to the generator too.
