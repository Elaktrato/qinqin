# Japanese culture: review notes

`course.json` (a specialised course of 12 units in 3 sections: people, everyday life, the country) was written for
qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's attribution
and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the writer, 2026-12-24).** Sections, units, two notes per unit with examples and quick checks, build
   items and one reading text per unit (a diary, dialogues, an interview, a school essay, an email, a street survey,
   a radio script, a blog post), for learners at about JLPT N4–N3. Each unit lists its own words, looked up in JMdict
   on the server; twelve `ja-grammar` lessons are reused, one per unit. 195 words, every one checked against a real
   fill (`TestSpecialCoursesRealFill`).
2. **Two teachers, independently**, with the whole course:
   - `ja-teacher-1`: a native-speaker teacher of Japanese who checked every fact against current sources (Fuji
     rules, MEXT entry figures, the NAOJ calendar, METI cashless figures) and read every word card.
   - `ja-teacher-2`: a native-speaker teacher of Japanese at N4–N3, strict about textbook terminology (keigo layers),
     natural register and the order of the year; regenerated the JSON to confirm it matched the source.
   They raised 55 items (30 and 25; 4 must-fix, the sumo tournament found by both).
3. **Adjudicator** (`ja-adjudicator`: the head of curriculum at a Japanese language school in Kyoto), who decided every
   item: 55 applied (7 of them in another form or merged), 0 rejected; the teachers' lists of missing topics are left
   for the owner. Changed facts were checked on the web first.

## What the review changed

- **Japanese errors.** A sumo tournament is 場所, not 試合: the example and the build now read
  大相撲の場所は十五日間続きます, and the note says "a tournament is called 場所 (basho)". The radio text no longer signs
  off with 一期一会 (which contradicts "see you next week"): それでは、また来週お会いしましょう. 〜するのに緊張しました for
  〜するのが緊張しました (work email); 世界文化遺産に登録されました for 文化の面から世界遺産になりました; Misaki's Kansai line ends
  多いで, not 多いよ; Yuki calls Ms Sasaki お年寄り, not おばあさん.
- **Translations.** なんとなくね is "I don't know why, I just don't", not "just in case"; 東京のは濃い is "strong (dark)",
  without "too"; お互い様 is "it's mutual: we all help each other"; the garbled line on TV dramas now says they run in
  three-month seasons like anime.
- **Facts brought up to date or made exact.** Setsubun falls on 2 or 3 February (2 February in 2021 and 2025), with
  恵方巻 in one line; the February–March page is now in date order. Mount Fuji: climbers stay in a hut and set out
  before dawn; at the time of writing they pay a fee and may not start in the afternoon or night without a hut booking
  (no more "climb it at night"). More than half of new university students now enter by recommendation or
  essay-and-interview selection (MEXT 2025: 34.1 % + 19.5 %). Empty homes (nine million, 13.8 %) are a national
  figure, above all in the countryside. "Many", not "most", city people rent.
- **Customs made precise.** 七五三 around 15 November, with who traditionally goes at which age; some snowy regions hold
  the coming-of-age ceremony in summer; temple bells ring around (not at) midnight; the rainy season comes in May–June
  in Okinawa; the Hakone ekiden is run by Kantō universities on 2–3 January; 厄除け at a shrine or temple; yellow and
  white for memorial services in Kansai; many hospitals no longer allow flowers.
- **Explained, not just named.** The potted-plant taboo is the pun 根付く / 寝付く (note, check and text). です・ます is
  the basic layer of 敬語, and staff add 尊敬語 and 謙譲語. 本音 and 建前, with 遠慮, get a paragraph and two examples.
  Since 2020 the government puts the family name first in English. Alcohol is legal from 20 although adulthood is 18
  (the interview is now with a third-year student). Leaving food: fine at a party, but もったいない is strong at
  someone's home. Slurping noodles is "normal, not rude"; 先輩 "later do the same", not "expect".
- **Word lists.** Every listed word is now used in its unit: 自己紹介 (cu-greetings); 丁寧, 断る, 曖昧, 本音, 建前,
  遠慮, 謝る, 感謝, 褒める (cu-polite); 和食 (cu-table); 祝日 (cu-year, with an example); 島, 人口, 訛り (cu-regions, with an
  example); キャッシュレス, 高齢化 (cu-today). Added 恵方巻 to cu-year. 分別 is pinned to ぶんべつ (it has a ふんべつ
  "discretion" entry); もったいない is listed as 勿体ない (the same entry), not the rarer 勿体無い. The check in cu-home
  now says "(A friend gave me a cake.)" so もらいました is clearly wrong. ヒトカラ in katakana. 196 words, all found in
  JMdict.
- **Word cards checked.** The real fill was run with `QINQIN_COURSE_GLOSSES=1` and all 196 gloss lines were read.
  Every card shows the meaning the unit means. Two were loose: 推し ("being a fan of", the unit means
  "one's favourite") and 給食 ("provision of lunch", the unit means school lunch); since contract 295 both carry a
  course meaning (below).
- **Not applied, and why.** Nothing was rejected. 場所 was at first left off the words (its card says "place"); it
  is listed since contract 295 (below).

## Word cards after contract 295

A listed word can now carry the meaning its lesson shows. Put back: 場所 in cu-media, with the meaning "sumo
tournament" (JMdict has one entry for 場所, whose third sense this is, so no `key`); the unit's note, example and build
use it. Meanings given to words already listed: 推し "one's favourite (idol, character)" and 給食 "school lunch" (the
two loose cards above, which no longer need accepting), and 賃貸 "renting; rented housing" (the card said "leasing
(out)"). The real fill logs `[course] <meaning>` for all four; 197 listed, 197 placed.

## Left for the owner

The teachers' lists of what a learner who wants to understand Japan still misses. Each would be a new note or a new
topic, so none was added in this review. Recommended, in order:

1. **Shrines and temples in daily life**: Shinto and Buddhism side by side (shrine for births and New Year, temple
   for funerals), how to pray at a shrine (二礼二拍手一礼), お守り and おみくじ, the family altar (仏壇). Both teachers
   listed it; a note in cu-year or cu-family.
2. **うち・そと (uchi/soto)** as the logic behind keigo and family words: a page in cu-polite (both teachers).
3. **Gift seasons**: お中元, お歳暮, お返し, 内祝い, and the mourning postcard (喪中はがき): a page in cu-home (both).
4. **Natural disasters and preparedness**: earthquake drills, 防災 bags, phone alerts: a page in cu-today (both).
5. **Bathing culture**: the family bath, sentō and onsen manners, tattoos (both; ja-travel also left this for here).
6. **The seasons in daily life**: 旬, 季語, seasonal food (both).
7. **Public manners**: quiet on trains, phones on silent, queues, the year-end 大掃除 (teacher 1).
8. **Speech by gender and age** (ぼく/わたし/おれ, sentence endings) and a second dialect besides Kansai (博多弁, 東北):
   pages in cu-regions or cu-polite.
9. **The writing system as culture**: three scripts, 書道 at school, handwriting (teacher 2).

## Second teacher review (2026-12-29)

A fresh round of agents acting as native-speaker teachers (one per file, not the earlier reviewers) read every item
again, as part of a second review of all Chinese, Japanese and Korean content. They fixed only clear errors (wrong
answers that were also right, false "always/never" claims, wrong readings or translations, wrong facts) and left
matters of taste and larger changes as suggestions for the owner: 0 fixes applied, 5 suggestions not applied.
Every change and suggestion is listed in [`ja/course-ja-culture.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ja/course-ja-culture.md). Still not reviewed by a person.
