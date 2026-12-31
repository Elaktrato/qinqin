# Chinese culture

A specialised course beside the Chinese course (`zh-course`): how people live, talk, eat and celebrate in mainland
China, for learners at about HSK 3–4, in three sections. People (greetings and names, politeness, visiting a home,
food and the table), everyday life (family and generations, school and work, numbers, colours and taboos, free time
and pop culture) and the country (the shape of the year, regions and ways of speaking, things everyone knows, life
today). Simplified characters, pinyin with tone marks, explanations in English. Format:
`docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the reading texts and their English translations are
  original; nothing was copied or paraphrased from a textbook, a guidebook, a website or a published word list. The
  set phrases, idioms, sayings and the line of Li Bai quoted (哪里哪里, 入乡随俗, 活到老，学到老, 床前明月光 …) are
  common Chinese usage or in the public domain.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms; each server looks them up in its installed dictionary
(CC-CEDICT), so a word's meanings follow that dictionary's licence. The grammar lessons it names (`hsk3-prefix-lao`,
`hsk4-yexu-kongpa`, `hsk3-ba-place-recipient`, `hsk4-verbal-measures`, `hsk3-separable-verbs`,
`hsk3-fixed-formats-scope`, `hsk3-bei-passive`, `hsk3-frequency-adverbs`, `hsk4-ge-renhe`,
`hsk3-comparison-geng-bubi`, `hsk4-particles-deng-zhe-zhi`, `hsk3-fixed-phrases-time-degree`) are those of the bundled
`zh-grammar` pack. The source the file is generated from lives outside the repository (`gen.py` and its units); edit
the generator, not the JSON, when it is at hand. `grammarLanguages` names `zh-grammar-de`, `zh-grammar-hr`, `zh-grammar-ja`, `zh-grammar-ko`, `zh-grammar-es` and `zh-grammar-ru`, the same lessons explained in German, Croatian, Japanese, Korean, Spanish and Russian, which a German, Croatian, Japanese, Korean, Spanish or Russian interface shows when it is installed.
This entry was added to the JSON by hand; add it to the generator too.
