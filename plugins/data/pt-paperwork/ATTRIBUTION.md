# Portuguese forms of address and paperwork

A specialised course beside the Portuguese course (`pt-course`): how to address people in Portugal and how to deal
with the paperwork of everyday life, in European Portuguese, for learners at about A2–B1, with explanations in English
and German. Three sections: addressing people (tu, você and o senhor; titles such as Doutor, Engenheiro and Dona;
letters and emails; the phone and the counter), papers and offices (the NIF and Finanças, the SNS, residence papers
and the Loja do Cidadão, filling in a form) and living and working (renting, the bank and paying, utilities and
contracts, working). Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the reading texts and their English and German translations
  are original; nothing was copied or paraphrased from a textbook, a guide, a website or a published word list. The
  people, addresses, numbers and companies in the examples are invented. Facts that change over time (AIMA and
  residence permits, SNS user fees and sick notes, the IRS calendar, MB WAY, telecom minimum periods, fixed-term
  contracts, rental deposits) were checked against public sources at the time of writing (December 2026); see
  `REVIEW.md`.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: written by an agent acting as a teacher of European Portuguese and reviewed by agents acting as
  native-speaker teachers, not yet by a person (`REVIEW.md`).

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `contribuinte`,
`junta de freguesia`, `cartão de débito`); each server looks them up in its installed Portuguese dictionary, so a
word's meanings follow that dictionary's licence. Some name the entry (`key`) or the meaning a lesson shows
(`meaning`, contract 295). The grammar lessons it names (`a1-address`, `a1-gender`, `b1-formal-address`,
`a2-polite-requests`, `a2-se-impersonal`, `a2-obligation`, `b1-conjuntivo-impersonal`, `a2-imperative-polite`,
`b1-conditions`, `a2-perfeito-regular`, `a2-time-expressions`, `b1-passive`) are those of the bundled `pt-grammar`
pack, shown in German from `pt-grammar-de`. The source the file is generated from lives outside the repository
(`gen.py` and its units); edit the generator, not the JSON, when it is at hand.
