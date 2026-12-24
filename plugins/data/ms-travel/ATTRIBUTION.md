# Malay for travellers

A specialised course beside the Malay course (`ms-course`), about A1–A2, in the Malay of Malaysia (Bahasa Melayu):
getting there (the airport, tickets and trains, asking the way, the hotel), out and about (hawker stalls, mamak and
restaurants, shopping and night markets, sightseeing at museums, mosques and temples, small talk) and when things go
wrong (the pharmacy and the clinic, lost things and emergencies, phone and internet, complaints and changes), with
local tips for Malaysia. Explanations in English. Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the dialogues and their English translations are original;
  nothing was copied or paraphrased from a textbook, a travel guide, a website or a published word list. The set
  phrases taught (Tumpang tanya, Dah makan?, Boleh kurang? …) are common Malaysian usage; the practical facts
  (the emergency number, the tourism tax, the arrival card, opening and prayer times) are common knowledge and may
  change.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are dictionary forms; each server looks them up in its installed
Malay dictionary, so a word's meanings follow that dictionary's licence. The grammar lessons it names (one per unit,
each once) are those of the bundled `ms-grammar` pack. The source the file is generated from lives outside the
repository (`gen.py` and its units); edit the generator, not the JSON, when it is at hand.
