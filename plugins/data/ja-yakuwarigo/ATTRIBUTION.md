# Role language in Japanese fiction

A specialised course beside the Japanese course (`ja-course`): how old professors, samurai, young ladies and tough
guys talk in manga, anime and games (役割語, yakuwarigo, "role language"), at about JLPT N4–N3. Three sections: what
role language is (the idea, words for "I" and "you"), voices (the old professor, the young lady and the butler, the
samurai and ninja, tough guys) and more voices (dialect as a role, cute and character endings, recognising a
speaker). Each unit says which forms are fiction only and gives the everyday equivalent.
Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks,
  the choice of words for each unit, the sentences to build, the reading texts (a classroom scene, a learner's
  essay, a professor's lab, a lady and her butler, a friend who loves period dramas, a memory of a senior student, a
  dormitory roommate from Osaka, a club game) and their English translations are original. Every character and every
  line is invented; no line of a manga, anime, game, film or novel is quoted, and famous works are not named.
- The term 役割語 and the idea behind it come from the linguist 金水敏 (Kinsui Satoshi); the course credits the term
  to him in one line and quotes nothing from his books.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: written by an agent acting as a Japanese teacher and linguist, and reviewed by agents acting as
  native-speaker teachers (two teachers and an adjudicator, see `REVIEW.md`), not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (some with their reading, `博士|はかせ`, or with
the dictionary entry and the meaning a card shows); each server looks them up in its installed dictionary (JMdict),
so a word's meanings follow that dictionary's licence. The grammar lessons it names (`n3-ppoi-rashii`,
`n3-ni-taishite`, `n5-teiru`, `n4-o-ninaru-o-suru`, `n3-kenjougo`, `n3-mono-ka`, `n3-ni-yotte`, `n4-you-mitai`) are
those of the bundled `ja-grammar` pack. The source the file is generated from lives outside the repository
(`gen.py` and its units); edit the generator, not the JSON, when it is at hand. `grammarLanguages` names `ja-grammar-de`, `ja-grammar-hr`, `ja-grammar-zh`, `ja-grammar-ko`, `ja-grammar-es` and `ja-grammar-ru`, the same lessons explained in German, in Croatian, in Chinese, in Korean, in Spanish and in Russian, which a German, Croatian, Chinese, Korean, Spanish or Russian interface shows when it is installed. This entry was added to the JSON by hand; add it to the generator too.
