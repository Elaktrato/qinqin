# ja-grammar authored/n5-part-a.json second review
Reviewer: Native Japanese teacher (日本語教師, Tokyo), 15 years teaching adult beginners JLPT N5-N3.
Items read: 21 lessons (rows 1-20, row 6 has two lessons), 128 examples (text, reading, translation, focus, 3 distractors each), all summaries, patterns and body paragraphs.

## Fixed (applied)
- n5-ga-suki, body[2]: "A common mistake is to say 分かるます or 上手いです for 上手です." → "A common mistake is to say 分かるます, or to use を with these words, as in 日本語を分かります." 上手いです is correct Japanese (上手い read うまい), so calling it a mistake is false; replaced with the real error this lesson is about (を instead of が).

## Suggestions (not applied)
- n5-na-adjectives-4: translation says "Ms Yamaguchi", every other example in the file has 山口さん as "Mr Yamaguchi". Not wrong (could be another person), but consistency would help learners.
- n5-wa-ga-7 誰を呼びましたか "Who did you call?": English "call" is often read as "phone" (電話しました). "Who did you call over / invite?" would be clearer.
- n5-mashita body[1]: "Past time words such as 昨日... go with these forms, never with ます" is slightly absolute (e.g. 昨日の写真を見ます); fine for N5, could say "as time expressions".
- n5-ka-question-words body[1]: "何 is read なに before を and most words" is loose; the usual teaching rule is なん before だ/です, の, counters and t/d/n sounds, なに elsewhere.
- n5-kara-made-3 reading にじゅっぷん: correct and common; にじっぷん is the traditional/broadcast reading. No change needed.

## Needs the same fix elsewhere
- plugins/data/ja-grammar/lessons.json (generated, line ~2279) carries the old n5-ga-suki sentence; it updates when the coordinator rebuilds the pack.

Check: node scripts/build-grammar-pack.mjs --pack ja --check --complete passed (exit 0, 258 rows, 265 lessons).
