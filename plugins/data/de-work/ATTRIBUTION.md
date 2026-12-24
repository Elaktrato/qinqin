# German for work and daily life

A specialised course beside the German course (`de-course`), about A2–B1, for someone who has moved to Germany to
work: finding work (job ads and the application, the job interview, the work contract and the payslip, the first
day), at work (meetings and appointments, emails and the phone, being ill, working time and rights) and daily life
and paperwork (registering at the Bürgeramt, renting a flat, bank, tax return and the Rundfunkbeitrag, children).
Explanations in English and Croatian. Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the reading texts and their English and Croatian
  translations are original; nothing was copied or paraphrased from a textbook, a guide book, a website or a
  published word list. The rules, amounts and deadlines described (sick notes and the eAU, Kindergeld, Elterngeld,
  the Rundfunkbeitrag, registration and the tax ID, notice periods, holiday, deposits) were checked on official and
  news sources at the time of writing (December 2026) and may change.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are dictionary forms; each server looks them up in its installed
German dictionary, so a word's meanings follow that dictionary's licence (a few words carry the meaning their lesson
shows, contract 295). The grammar lessons it names (one per unit, each once) are those of the bundled `de-grammar-hr`
pack, with `de-grammar-en` for learners who read English (`grammarLanguages`). The source the file is generated from
lives outside the repository (`gen.py` and its units); edit the generator, not the JSON, when it is at hand.
