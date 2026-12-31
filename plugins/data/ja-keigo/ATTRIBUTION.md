# Keigo and business Japanese

A specialised course beside the Japanese course (`ja-course`): polite, respectful and humble Japanese (丁寧語,
尊敬語, 謙譲語), then the office: first meetings, talking about your own side, the phone, meetings and visits,
business email, refusing politely, serving customers and common mistakes. Format: `docs/contracts/courses/README.md`
(`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the dialogues, emails and texts and their English
  translations are original; nothing was copied or paraphrased from a textbook, a business-manners guide, a website
  or a published word list. The set phrases taught (いつもお世話になっております, ご査収ください …) are common
  Japanese usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`).

## What the pack holds

`course.json` only. The words each unit lists are written forms (some with their reading, `方|かた`); each server
looks them up in its installed dictionary (JMdict), so a word's meanings follow that dictionary's licence. The
grammar lessons it names (`n4-o-ninaru-o-suru`, `n3-sonkeigo`, `n3-kenjougo`, `n3-sasete-kudasai`, `n2-kaneru`) are
those of the bundled `ja-grammar` pack. The source the file is generated from lives outside the repository
(`gen.py` and its units); edit the generator, not the JSON, when it is at hand. `grammarLanguages` names `ja-grammar-de`, `ja-grammar-hr`, `ja-grammar-zh`, `ja-grammar-ko`, `ja-grammar-es` and `ja-grammar-ru`, the same lessons explained in German, in Croatian, in Chinese, in Korean, in Spanish and in Russian, which a German, Croatian, Chinese, Korean, Spanish or Russian interface shows when it is installed. This entry was added to the JSON by hand; add it to the generator too.
