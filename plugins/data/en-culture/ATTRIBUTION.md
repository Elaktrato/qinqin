# British culture

A specialised course beside the English course (`en-course`), about A2–B1: people (greetings and names, politeness,
visiting someone's home, food and the table), everyday life (family and generations, school and work, gestures,
numbers and superstitions, free time and pop culture) and the country (the shape of the year, regions and ways of
speaking, things everyone knows, life today), for England, Scotland, Wales and Northern Ireland, in British English.
Explanations in English, German and Croatian; the English lines are translated into German and Croatian. Format:
`docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the reading texts and their German and Croatian
  translations are original; nothing was copied or paraphrased from a textbook, a guide book, a website or a
  published word list. The customs, idioms and proverbs described are common knowledge; the few figures (bank
  holidays per nation, school-year dates, the share of cash payments, holiday entitlement, the smoking-ban years,
  the share of Welsh speakers) were checked at the time of writing and may change.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: Reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are dictionary forms; each server looks them up in its installed
English dictionary, so a word's meanings follow that dictionary's licence. The grammar lessons it names (one per
unit, each once) are those of the bundled `en-grammar-de` pack, with `en-grammar-hr` for learners who read Croatian
(`grammarLanguages`). The source the file is generated from lives outside the repository (`gen.py` and its units);
edit the generator, not the JSON, when it is at hand.
