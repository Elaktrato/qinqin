# Travel Chinese

A specialised course beside the Chinese course (`zh-course`): practical Mandarin for travelling in mainland China, in
three sections. Getting there (the airport, tickets and transport, asking the way, the hotel), out and about (the
restaurant, shopping and paying, sightseeing, small talk) and when things go wrong (the pharmacy and the doctor, lost
things and emergencies, phone and internet, complaints and changes). Simplified characters, pinyin with tone marks,
explanations in English. Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes and local tips, the
  quick checks, the choice of words for each unit, the sentences to build, the dialogues and their English
  translations are original; nothing was copied or paraphrased from a textbook, a phrasebook, a travel guide, a
  website or a published word list. The set phrases taught (请问, 哪里哪里, 买单 …) are common Chinese usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms; each server looks them up in its installed dictionary
(CC-CEDICT), so a word's meanings follow that dictionary's licence. The grammar lessons it names
(`hsk2-shi-de-emphasis`, `hsk2-cong-time-place`, `hsk2-direction-prepositions`, `hsk2-pivotal-sentences`,
`hsk3-measure-words-units`, `hsk2-comparison-1`, `hsk1-modal-verbs`, `hsk2-guo-experience`, `hsk3-modal-verbs`,
`hsk3-bei-passive`, `hsk3-potential-complement`, `hsk3-ruguo-jiu`) are those of the bundled `zh-grammar` pack. The
source the file is generated from lives outside the repository (`gen.py` and its units); edit the generator, not the
JSON, when it is at hand. `grammarLanguages` names `zh-grammar-de`, `zh-grammar-hr`, `zh-grammar-ja`, `zh-grammar-ko`, `zh-grammar-es` and `zh-grammar-ru`, the same lessons explained in German, Croatian, Japanese, Korean, Spanish and Russian, which a German, Croatian, Japanese, Korean, Spanish or Russian interface shows when it is installed. This entry was added to the
JSON by hand; add it to the generator too.
