# Number wordplay (goroawase)

A specialised course beside the Japanese course (`ja-course`): reading numbers as words (語呂合わせ), at about JLPT
N4–N3. Three sections: how it works (the readings of 0–10, the famous number words, lucky and unlucky numbers),
everyday life (commemorative days from wordplay, phone numbers, shop ads, prices and car plates, old pager messages)
and memorising (history dates, maths and science, making your own). Format: `docs/contracts/courses/README.md`
(`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks,
  the choice of words for each unit, the sentences to build, the reading texts (a classroom dialogue, a diary, a radio
  spot, a couple choosing a shop number, a memory of a pager, a father and daughter, a pupil before a test, a bike
  lock) and their English translations are original; nothing was copied from a textbook, a website or a published
  list. The number words themselves (4649 よろしく, 鳴くよウグイス平安京, 一夜一夜に人見頃, 水兵リーベ僕の船 and the
  like) are common Japanese school and street lore, quoted as short set phrases. The phone numbers in the examples are
  invented and name no company. The commemorative days, history-date and maths mnemonics were checked against
  current web sources in December 2026 (see `REVIEW.md`).
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person (see `REVIEW.md`).

## What the pack holds

`course.json` only. The words each unit lists are written forms (some with their reading, `十|とお`, or a meaning
for the card, `将軍`: shogun); each server looks them up in its installed dictionary (JMdict), so a word's meanings
follow that dictionary's licence. The grammar lessons it names (`n5-counters`, `n3-tte`, `n4-to-iu`,
`n4-you-ni-purpose`, `n4-sou-hearsay`, `n4-passive`, `n4-yasui-nikui`, `n3-ba-ii`) are those of the bundled
`ja-grammar` pack. The source the file is generated from lives outside the repository (`gen.py` and its units);
edit the generator, not the JSON, when it is at hand. `grammarLanguages` names `ja-grammar-de`, `ja-grammar-hr`, `ja-grammar-zh`, `ja-grammar-ko`, `ja-grammar-es` and `ja-grammar-ru`, the same lessons explained in German, in Croatian, in Chinese, in Korean, in Spanish and in Russian, which a German, Croatian, Chinese, Korean, Spanish or Russian interface shows when it is installed. This entry was added to the JSON by hand; add it to the generator too.
