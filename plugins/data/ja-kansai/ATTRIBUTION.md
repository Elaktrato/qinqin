# Kansai-ben

A specialised course beside the Japanese course (`ja-course`): Kansai-ben (関西弁), the speech of Osaka, Kyoto and
Kobe, for learners of standard Japanese at about JLPT N4–N3. Three sections: meeting Kansai-ben (where it is spoken,
how it sounds and its pitch accent, や for だ and the endings ねん, で, わ, な), verbs and endings (へん and ひん, the
respectful はる and words for people, 言うた and the other changed verb forms, さかい and the words that join
sentences) and Kansai in everyday life (everyday words, at the shop and the market, boke and tsukkomi between friends,
Kyoto speech). Every Kansai line comes with its standard form. The course is Osaka-centred general Kansai, with notes
where Kyoto and Kobe differ. Format: `docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks,
  the choice of words for each unit and the meanings their cards show, the sentences to build, the reading texts
  (a student's first month in Osaka, friends at a station, a bus that doesn't come, a bakery job, a forgotten cake,
  a grandfather's stories, a homestay, a greengrocer, a joke between friends, a Kyoto inn) and their English
  translations are original. Every character and every line is invented.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: written by an agent acting as a Japanese teacher, and reviewed by agents acting as native-speaker teachers
  from Kansai (see `REVIEW.md`), not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms, most with the JMdict entry they mean (`j:<ent_seq>`)
and the meaning a card shows (with the standard form, "really, true (= 本当)"); each server looks them up in its
installed dictionary (JMdict), so a word's dictionary meanings follow that dictionary's licence. The source the file
is generated from lives outside the repository (`gen.py` and its units); edit the generator, not the JSON, when it is
at hand.
