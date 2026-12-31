# Japanese culture

A specialised course beside the Japanese course (`ja-course`): how people live, talk, eat and celebrate in Japan, at
about JLPT N4–N3. Three sections: people (greetings and names, politeness, visiting a home, food and the table),
everyday life (family and generations, school and work, gestures, numbers and superstitions, free time and pop
culture) and the country (the shape of the year, regions and ways of speaking, things everyone knows, life today).
Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks,
  the choice of words for each unit, the sentences to build, the reading texts (a blog post, dialogues, a diary, an
  interview, a school essay, an email, a street survey, a radio script) and their English translations are original;
  nothing was copied or paraphrased from a textbook, a guide book, a website or a published word list. The set
  phrases, sayings and the Bashō haiku quoted (古池や蛙飛びこむ水の音, 17th century) are common Japanese usage or in
  the public domain. Facts that change (public holidays, payment figures, the age of adulthood) were checked against
  official sources in December 2026 and are marked "at the time of writing" where they may move.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (some with their reading, `城|しろ`); each server
looks them up in its installed dictionary (JMdict), so a word's meanings follow that dictionary's licence. The
grammar lessons it names (`n4-to-iu`, `n3-wake-dewa-nai`, `n4-ageru-kureru-morau`, `n4-nakutemoii`, `n3-ni-totte`,
`n3-koto-ni-natteiru`, `n4-passive`, `n3-toka`, `n4-to-conditional`, `n3-ni-yotte`, `n3-toshite`, `n4-you-ni-naru`)
are those of the bundled `ja-grammar` pack. The source the file is generated from lives outside the repository
(`gen.py` and its units); edit the generator, not the JSON, when it is at hand. `grammarLanguages` names `ja-grammar-de`, `ja-grammar-hr`, `ja-grammar-zh`, `ja-grammar-ko`, `ja-grammar-es` and `ja-grammar-ru`, the same lessons explained in German, in Croatian, in Chinese, in Korean, in Spanish and in Russian, which a German, Croatian, Chinese, Korean, Spanish or Russian interface shows when it is installed. This entry was added to the JSON by hand; add it to the generator too.
