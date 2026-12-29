# Japanese theme decks: review notes

`decks.json` (two decks: Kansai-ben everyday words, 109; Kyoto speech, 14) was chosen for qinqin and **reviewed by
agents acting as native-speaker teachers, not yet by a person**. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Rule.** Every word is a JMdict entry whose **first** meaning JMdict tags with the dialect code `ksb` (Kansai),
   `osb` (Osaka) or `kyb` (Kyoto), so the card's one gloss is the dialect meaning (a deck card shows the entry's first
   gloss and has no meaning of its own). JMdict has 294 `ksb`, 66 `osb` and 28 `kyb` senses; the draft took the
   useful ones and left out vulgar words, rough insults, fish names, trade jargon and words a learner will not meet.
   The generator lives outside the repository (`gen_decks.py` beside the course source) and checks the rule against
   a seeded database.
2. **Two teachers** (an Osaka teacher and a Kyoto dialectologist, the same as the course's) reviewed the lists.
   Applied: はる left out (its first gloss is "to do"); おばはん, あかんたれ, けんど, しらこい, ずっこい, ちゃっちい,
   わて and やった left out; なむなむ, えずくろしい, おいない and おす left out of the Kyoto deck; the
   most common words moved to the front and older speech (さかい, 儲かりまっか, でっせ, わい, あんさん…) to the end, with
   a note; card forms people write (やろ, やない, あらへん, ほんまもん, おはようさん, よろしおす); added かなんなー,
   どうしたん, せやかて, いっちょかみ, ゲラ, さらぴん, しゃーなし, モータープール, 一回生, おはようお帰り, 芸子 and
   いけず石.

## Left for the owner

- **A meaning per deck card.** The most common Kansai words (なんぼ, おおきに, ええ, めっちゃ, どす, かんにん, ほっこり,
  なおす "put away", かしこい "well-behaved") have a standard first sense in JMdict, so they cannot be cards here
  without misleading; the deck notes point to the Kansai-ben course, whose cards carry their own meanings. A
  `meaning` member for deck entries (a contract change to `deck-packs/`) would let the decks carry them too.

## Second teacher review (2026-12-29)

A fresh agent acting as a native-speaker teacher read every item again, as part of the second review of all
Chinese, Japanese and Korean content; a second teacher then checked those fixes and went through the suggestions:
1 fix in round 1 and 3 suggestions applied in round 2. Every change and skipped suggestion is listed in [`ja/decks-ja.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ja/decks-ja.md) and
[`round2/ja/kansai-decks.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/round2/ja/kansai-decks.md). Still not reviewed by a person.
