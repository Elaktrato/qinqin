# ja-grammar n1-part-a.json second review
Reviewer: native Japanese university lecturer (日本語教育学), JLPT N1 and academic/literary Japanese, strict on formal written grammar, literary forms and readings.
Items read: 31 lessons (rows 1-30; row 26 holds two lessons, とあって and とあれば), 169 examples with readings, translations and gap exercises (focus plus 3 distractors each), every summary, pattern and body paragraph.

## Fixed (applied)
- n1-gotoki-gotoku, body[0]: "ごとく is often preceded by か の:" → "ごとく is often preceded by かの:". Typo: かの is a single unit (かのごとく), the stray space split it.
- n1-gotoki-gotoku-6 (contrast まるで夢を見ているようだった), distractor "ごとくだった" → "ごときだった". まるで〜(が/かの)ごとくだ is an accepted literary predicate, so ごとくだった was not clearly wrong. ごときだった is wrong because the noun-modifying ごとき cannot end a predicate, which is the form mix-up the lesson warns about.
- n1-zukume-3, translation: "The wedding was one feast after another, and we could not eat it all." → "The wedding served one delicious dish after another, and we could not eat it all." ごちそうずくめ means nothing but fine dishes at one event. "One feast after another" suggests several feasts.
- n1-sura-dani, body[1]: "Today it lives in a handful of expressions with a negative: 想像だにしなかった (...), 微動だにしない (...), 夢にだに思わなかった." → "Today it lives in a handful of expressions, most of them with a negative: 想像だにしなかった (...), 微動だにしない (...), 夢にだに思わなかった. Without a negative it appears after a verb in 考えるだに恐ろしい (frightening even to think of)." The old wording said だに only occurs with a negative. That is false: 考えるだに恐ろしい / 聞くだに恐ろしい is a standard N1 use.
- n1-toomoikiya-5 (contrast 帰ってきたと思ったら、すぐまた出かけていった), distractor "といえども" → "とあれば". 帰ってきたといえども、すぐまた出かけていった is a stiff but workable concessive ("although he had come home, he went straight out again"), so it was not clearly wrong. とあれば (a condition) cannot take a past-fact result.

## Suggestions (not applied)
- n1-teyamanai, body[2]: "てたまらない, which follows adjectives" leaves out that it also follows verbs and たい forms (気になってたまらない, 会いたくてたまらない). Consider "mostly follows adjectives and たい forms".
- n1-gotoki-gotoku: the body gives only かのごとく after a verb. The classical V-dict がごとく (言うがごとく) and plain V-た ごとく in set phrases (前に述べたごとく) could be mentioned for an N1 reader.
- n1-toomoikiya-2: 雨はやんだかと思いきや is acceptable (contrastive は), but 雨がやんだかと思いきや is the more neutral wording.
- n1-toittaranai, body[2]: the "common mistake" note could add that an い-adjective in its dictionary form also occurs (悔しいといったらない), so the さ-noun is the main form but not the only one.
- n1-ouga-maiga, body[2]: "the pair must be volitional and まい" is right for this pattern. Learners may also meet 降ろうが降らなかろうが, which is acceptable. A note could keep it from being marked wrong.
- n1-tatokorode, body[1]: "It does not describe a fact that actually happened" is generally right. Note, though, that a past main clause is possible in narration (いくら説明したところで無駄だった).

## Needs the same fix elsewhere
- None found. The changed distractors and the translation are specific to this file. If the ごとし / だに / と思いきや explanations are repeated in a German or other-language sibling pack, the だに "only with a negative" claim should be checked there.

Check: `node scripts/build-grammar-pack.mjs --pack ja --check --complete` passed (exit 0, "258 rows, 265 lessons").
