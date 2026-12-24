# Portuguese culture

A specialised course beside the Portuguese course (`pt-course`): how people live, talk, eat and celebrate in
Portugal, in European Portuguese, for learners at about A2–B1, with explanations in English and German. Three
sections: people (greetings and names, politeness, visiting a home, food and the table), everyday life (family and
generations, school and work, gestures, numbers and superstitions, free time and pop culture) and the country (the
year's holidays and festivals, regions and ways of speaking, things everyone knows, life today). Format:
`docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the reading texts and their English and German translations
  are original; nothing was copied or paraphrased from a textbook, a travel guide, a website or a published word
  list. The sayings quoted (Devagar se vai ao longe, Quem não arrisca não petisca …) are traditional Portuguese
  proverbs. Facts that change over time (public holidays, the age of leaving home, the Volta deposit system) were
  checked against public sources at the time of writing (December 2026).
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `beijinho`,
`ano letivo`, `pastel de nata`); each server looks them up in its installed Portuguese dictionary, so a word's
meanings follow that dictionary's licence. The grammar lessons it names (`a2-diminutives`, `b1-formal-address`,
`a2-imperative-polite`, `a2-se-impersonal`, `b1-comparison-2`, `a2-obligation`, `b1-futuro-conjuntivo`,
`a2-a-gente`, `a2-imperfeito`, `a2-comparatives`, `b1-passive`, `a2-perfeito-composto`) are those of the bundled
`pt-grammar` pack, shown in German from `pt-grammar-de`. The source the file is generated from lives outside the
repository (`gen.py` and its units); edit the generator, not the JSON, when it is at hand.
