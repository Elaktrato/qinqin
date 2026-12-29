# Italian for travellers (Italy)

A specialised course beside the Italian course (`it-course`), about A1–A2: getting there (the airport, tickets and
trains, asking the way, the hotel or flat), out and about (bar and restaurant, shopping and paying, sightseeing,
small talk) and when things go wrong (the pharmacy and the doctor, lost things and emergencies, phone and internet,
complaints and changes), with local tips for Italy and a line on Ticino. Explanations in English and German.
Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the dialogues and their English and German translations
  are original; nothing was copied or paraphrased from a textbook, a travel guide, a website or a published word
  list. The set phrases taught (Ecco a Lei, andata e ritorno, Il conto, per favore …) are common Italian usage; the
  practical facts (emergency numbers, ticket validation, coperto, tax-free, museum Sundays) are common knowledge
  and may change.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: Reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are dictionary forms; each server looks them up in its installed
Italian dictionary, so a word's meanings follow that dictionary's licence. The grammar lessons it names (one per unit,
each once) are those of the bundled `it-grammar` pack, with `it-grammar-de` for learners who read German
(`grammarLanguages`). The source the file is generated from lives outside the repository (`gen.py` and its units);
edit the generator, not the JSON, when it is at hand.
