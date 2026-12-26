# Travel Russian

A specialised course beside the Russian course (`ru-course`): the everyday Russian a traveller needs in
Russian-speaking cities, about A1–A2 (ТРКИ elementary to basic level), with explanations in English and German and
stress marks on every Russian example, sentence and text. Three sections: getting there (airport, tickets and
transport, asking the way, the hotel or flat), out and about (café and restaurant, shopping, sightseeing, small talk)
and when things go wrong (pharmacy and doctor, lost things and emergencies, phone and internet, complaints and
changes), with neutral, practical local tips (transport cards and tokens at the metro turnstile, the elektrichka,
passport-based train tickets, the hotel's registration of foreign guests, cash and cards — at the time of writing
foreign cards do not work in Russia —, the столовая and the business lunch, tipping, the museum cloakroom,
visiting a church, a visit at home, the аптека, 112, complaints and returns). Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the dialogues and texts and their English and German
  translations are original; nothing was copied or paraphrased from a textbook, a travel guide, a website or a
  published word list. The set phrases taught (Вы не подскажете…?, Кто последний?, Счёт, пожалуйста …) are common
  Russian usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `билет`,
`туда и обратно`, `скорая помощь`; a few with their stressed reading, such as `помочь|помо́чь`); each server looks them
up in its installed Russian dictionary, so a word's meanings follow that dictionary's licence. The stress marks of the
examples were written by the authors and checked against the stressed forms of the installed dictionary. The grammar
lessons it names (`a1-questions`, `a2-ehat-ezdit`, `a2-imperative`, `a1-u-menya-est`, `a1-modal`, `a1-numbers`,
`a1-mozhno-nado`, `a1-nravitsya`, `a2-dative-feel`, `a1-past`, `a2-dative-to`, `b1-by-wish`) are those of the bundled
`ru-grammar` pack, shown in German from `ru-grammar-de`. The source the file is generated from lives outside the
repository (`gen.py` and its units); edit the generator, not the JSON, when it is at hand.
