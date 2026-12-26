# Travel Lithuanian

A specialised course beside the Lithuanian course (`lt-course`): the Lithuanian a traveller needs, about A1–A2, with
explanations in English. Three sections: getting there (airport, tickets and transport, asking the way, the hotel or
flat), out and about (café and restaurant, shopping, sightseeing, small talk) and when things go wrong (pharmacy and
doctor, lost things and emergencies, phone and internet, complaints and changes), with local tips for Lithuania (LTG
Link trains and buses between cities, app tickets and e-tickets in town, the euro and paying by card, tipping about
5–10%, dishes such as cepelinai and šaltibarščiai, museums closed on Mondays, the vaistinė, 112, prepaid SIM cards).
Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the dialogues and their English translations are original;
  nothing was copied or paraphrased from a textbook, a travel guide, a website or a published word list. The set
  phrases taught (Sąskaitą, prašom; Man skauda galvą …) are common Lithuanian usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `bilietas`,
`oro uostas`); each server looks them up in its installed Lithuanian dictionary, so a word's meanings follow that
dictionary's licence. The grammar lessons it names (`a1-from`, `a1-time`, `a2-imperative`, `a1-turi`,
`a1-accusative`, `a2-number-cases`, `a1-reikia`, `a1-patinka`, `a2-dative-feel`, `a1-past`, `a1-want-can`,
`a1-neg-genitive`) are those of the bundled `lt-grammar` pack. The source the file is generated from lives outside the
repository (`gen.py` and its units); edit the generator, not the JSON, when it is at hand.
