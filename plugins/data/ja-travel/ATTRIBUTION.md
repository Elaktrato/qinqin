# Travel Japanese

A specialised course beside the Japanese course (`ja-course`): practical Japanese for a trip, at about JLPT N5–N4.
Three sections: getting there (the airport, tickets and transport, asking the way, the hotel), out and about (café
and restaurant, shopping and paying, sightseeing, small talk) and when things go wrong (the pharmacy and the doctor,
lost things and emergencies, phone and internet, complaints and changes). Format: `docs/contracts/courses/README.md`
(`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes and local tips, the
  quick checks, the choice of words for each unit, the sentences to build, the dialogues and texts and their English
  translations are original; nothing was copied or paraphrased from a textbook, a travel guide, a website or a
  published word list. The set phrases taught (いらっしゃいませ, ごちそうさまでした …) are common Japanese usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (some with their reading, `便|びん`); each server
looks them up in its installed dictionary (JMdict), so a word's meanings follow that dictionary's licence. The
grammar lessons it names (`n5-ni-arimasu-position`, `n5-kara-made`, `n5-te-linking`, `n5-temoii`, `n5-counters`,
`n5-kore-kono`, `n5-kotogadekiru`, `n5-ga-suki`, `n4-hougaii`, `n4-te-shimau`, `n4-potential`, `n4-node`) are those
of the bundled `ja-grammar` pack. The source the file is generated from lives outside the repository (`gen.py` and
its units); edit the generator, not the JSON, when it is at hand. `grammarLanguages` names `ja-grammar-de`, `ja-grammar-hr`, `ja-grammar-zh`, `ja-grammar-ko`, `ja-grammar-es` and `ja-grammar-ru`, the same lessons explained in German, in Croatian, in Chinese, in Korean, in Spanish and in Russian, which a German, Croatian, Chinese, Korean, Spanish or Russian interface shows when it is installed. This entry was added to the JSON by hand; add it to the generator too.
