# Spanish culture

A specialised course beside the Spanish course (`es-course`) and the travel course (`es-travel`): how people live,
talk, eat and celebrate in Spain, for learners at about A2–B1, with explanations in English and German. Three
sections: people (greetings and names, politeness, visiting a home, food and the table), everyday life (family and
generations, school and work, gestures and superstitions, free time and pop culture) and the country (the shape of
the year, regions and ways of speaking, things everyone knows, life today). Format:
`docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the reading texts and their English and German translations
  are original; nothing was copied or paraphrased from a textbook, a guide, a website or a published word list. The
  sayings and set phrases quoted (más vale tarde que nunca, ¡que aproveche! …) are common Spanish usage. A few facts
  that change over time (public holidays, the age of leaving home, how people pay, the Sagrada Familia) were checked
  against public sources at the time of writing (2026).
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `sobremesa`,
`roscón de Reyes`); each server looks them up in its installed Spanish dictionary, so a word's meanings follow that
dictionary's licence. The grammar lessons it names (`a2-indefinido-irregular`, `b1-reported-speech-past`,
`a2-imperative-pronouns`, `b1-subjunctive-wishes`, `a2-imperfecto`, `a2-periphrases`, `b1-si-clauses`,
`a2-superlatives`, `a2-se-impersonal`, `a2-relatives-que-donde`, `b1-ser-estar-advanced`, `b1-gerund-periphrases`)
are those of the bundled `es-grammar` pack, shown in German from `es-grammar-de`. The source the file is generated
from lives outside the repository (`gen.py` and its units); edit the generator, not the JSON, when it is at hand.
