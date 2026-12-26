# Travel Portuguese (Portugal)

A specialised course beside the Portuguese course (`pt-course`): the European Portuguese a traveller in Portugal
needs, about A1–A2, with explanations in English and German. Three sections: getting there (airport, tickets and
transport, asking the way, the hotel or flat), out and about (café and restaurant, shopping, sightseeing, small talk)
and when things go wrong (pharmacy and doctor, lost things and emergencies, phone and internet, complaints and
changes), with local tips for Portugal (CP trains, the Viva Viagem, Navegante and Andante cards and validating every
trip, the bica and the galão, the couvert you pay only if you eat it, meia dose, tipping, Multibanco, the fatura com
contribuinte, museums closed on Mondays, how to address people, 112, the SNS 24 line, the farmácia de serviço, the
livro de reclamações, strikes). Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the dialogues and texts and their English and German
  translations are original; nothing was copied or paraphrased from a textbook, a travel guide, a website or a
  published word list. The set phrases taught (Queria uma bica, se faz favor; A conta, se faz favor …) are common
  Portuguese usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `comboio`,
`pequeno-almoço`, `livro de reclamações`); each server looks them up in its installed Portuguese dictionary, so a
word's meanings follow that dictionary's licence. The grammar lessons it names (`a1-ha`, `a1-time`,
`a2-imperative-polite`, `a1-ter`, `a2-polite-requests`, `a1-demonstratives`, `a2-se-impersonal`, `a1-gostar-de`,
`a2-obligation`, `a2-perfeito-regular`, `a2-saber-conhecer`, `a2-perfeito-irregular`) are those of the bundled
`pt-grammar` pack, shown in German from `pt-grammar-de`. The source the file is generated from lives outside the
repository (`gen.py` and its units); edit the generator, not the JSON, when it is at hand.
