# Travel Spanish (Spain)

A specialised course beside the Spanish course (`es-course`): the Spanish of Spain a traveller needs, about A1–A2,
with explanations in English and German. Three sections: getting there (airport, tickets and transport, asking the
way, the hotel or flat), out and about (café and restaurant, shopping, sightseeing, small talk) and when things go
wrong (pharmacy and doctor, lost things and emergencies, phone and internet, complaints and changes), with local tips
for Spain (meal times, the menú del día, tapas, tipping, Renfe and validating tickets, lunchtime closing in small
towns, 112, the farmacia de guardia, the hoja de reclamaciones). Format: `docs/contracts/courses/README.md`
(`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the dialogues and texts and their English and German
  translations are original; nothing was copied or paraphrased from a textbook, a travel guide, a website or a
  published word list. The set phrases taught (¿Me pones una caña?, la cuenta, por favor …) are common Spanish usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `coger`,
`menú del día`); each server looks them up in its installed Spanish dictionary, so a word's meanings follow that
dictionary's licence. The grammar lessons it names (`a1-hay`, `a1-telling-time`, `a2-imperative-usted`, `a1-tener`,
`a2-conditional-courtesy`, `a1-demonstratives`, `a2-se-impersonal`, `a1-gustar`, `a2-gustar-type-verbs`,
`a1-preterito-perfecto`, `a1-stem-o-ue`, `a2-ya-todavia`) are those of the bundled `es-grammar` pack, shown in German
from `es-grammar-de`. The source the file is generated from lives outside the repository (`gen.py` and its units);
edit the generator, not the JSON, when it is at hand.
