# Korean culture

A specialised course beside the Korean course (`ko-course`) and Travel Korean (`ko-travel`): how people in South
Korea live, talk, eat and celebrate, for learners at about TOPIK I level 2 to TOPIK II level 3, with explanations in
English and German. Three sections: people (greetings and names, politeness, visiting a home, food and the table),
everyday life (family and generations, school and work, gestures, numbers and superstitions, free time and pop
culture) and the country (the shape of the year, regions and dialects, things everyone knows, life today). Each unit
has two notes, a word list, sentences to build and a reading text (a dialogue, a blog post, a letter, a diary, an
interview, a quiz show). Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the reading texts and their English and German translations
  are original; nothing was copied or paraphrased from a textbook, a travel or culture guide, a website or a published
  word list. The proverbs, idioms and set phrases quoted (식은 죽 먹기, 작심삼일, 잘 먹겠습니다 …) are common Korean
  usage. Facts that change (public holidays, household and housing figures, wedding gift amounts) were checked
  against Korean news and statistics reports at the time of writing (December 2026).
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `집들이`,
`축의금`); each server looks them up in its installed Korean dictionary, so a word's meanings follow that
dictionary's licence. The grammar lessons it names (`l2-honorific-words`, `l4-geot-gatda`, `l2-aya-hada`,
`l2-before-after`, `l2-ege`, `l4-pyeonida`, `l2-myeon`, `l3-n-jeok`, `l3-l-ttae`, `l2-boda`, `l4-passive`,
`l3-a-jida`) are those of the bundled `ko-grammar` pack, shown in German from `ko-grammar-de`, in Croatian from `ko-grammar-hr`, in Japanese from `ko-grammar-ja`, in Chinese from `ko-grammar-zh`, in Spanish from `ko-grammar-es` and in Russian from `ko-grammar-ru`. The source the file
is generated from lives outside the repository (`gen.py` and its units); edit the generator, not the JSON, when it
is at hand.
