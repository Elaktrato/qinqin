# Lithuanian culture

A specialised course beside the Lithuanian course (`lt-course`): how people in Lithuania live, talk, eat and
celebrate, for learners at about A2–B1, with explanations in English. Three sections: people (greetings and names,
politeness, visiting a home, food and the table), everyday life (family and generations, school and work, gestures,
numbers and superstitions, free time and pop culture) and the country (the year's holidays and festivals, regions and
dialects, things everyone knows, life today). Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the reading texts and their English translations are
  original; nothing was copied or paraphrased from a textbook, a guide, a website or a published word list. The
  proverbs and set phrases quoted (Kaip pasiklosi, taip išsimiegosi; Ačiū už vaišes …) are common Lithuanian usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `vardadienis`,
`šaltibarščiai`); each server looks them up in its installed Lithuanian dictionary, so a word's meanings follow that
dictionary's licence. The grammar lessons it names (`a2-vocative`, `b1-conditional`, `a2-imperative`,
`a2-gen-plural`, `a2-frequentative`, `a2-ordinals`, `b1-if-real`, `a2-comparative`, `b1-passive-participles`,
`a2-superlative`, `b1-reported`, `b1-cause-concession`) are those of the bundled `lt-grammar` pack. The source the
file is generated from lives outside the repository (`gen.py` and its units); edit the generator, not the JSON, when
it is at hand.
