# ja-grammar authored/n5-part-b.json second review
Reviewer: native Japanese teacher (日本語教師, Tokyo), 15 years teaching adult beginners (JLPT N5-N3)
Items read: 20 lessons (rows 21-40), 125 examples (text, reading, translation, focus, 3 distractors each), all summaries, patterns and bodies

## Fixed (applied)
- n5-takotogaaru, body[1]: "for that, use the plain past ました." → "for that, use the simple polite past ました." ました is the polite past, not the plain past; the file uses "plain" elsewhere (tari, takotogaaru body[0]) for the casual た form, so the old wording contradicted it.
- n5-mou-mada, body[2]: "uses the plain past negative ませんでした" → "uses the polite past negative ませんでした". Same reason: ませんでした is polite, the plain past negative is なかった.

## Suggestions (not applied)
- n5-mae-ato body[1]: "てから stresses the order of a fixed routine" is imprecise. てから stresses that the first action is finished first (or is a precondition), and is not limited to routines. Possible wording: "てから stresses that the first action comes first, often as a step before the second".
- n5-time body[1]: 毎朝 is listed among words "relative to now". It takes no に, but it is not relative to now. Possible wording: "Relative words such as 今日, 明日, 昨日 and 来週, and words like 毎朝, take no に". Also, に after a day of the week is optional in speech (土曜日、買い物に行きます is common). That could be noted.
- n5-yori-nohouga body[2]: "より takes no other particle here" is fine for a learner, but よりは / よりも are common and correct (東京よりも大きい). This could be mentioned later so that learners do not mark them as wrong.
- n5-ga-kedo summary: "けど is softer" is better put as "more casual". が is more formal or written, and けど is conversational.
- n5-yori-nohouga-3 distractor 誰 and n5-ichiban-2 / -5 use the kanji 誰. N5 materials usually write だれ in kana. This is a style point, not an error.
- n5-ichiban-2: どちら as the wrong answer follows textbook practice (何 / どれ for three or more). Some speakers do say 果物の中でどちらが…, so it is a soft distractor, but the lesson teaches it as wrong. Kept.

## Needs the same fix elsewhere
- None found. Other parts (n5-part-a, n4) may use "plain past" for ました / ませんでした. A quick grep there is worth doing.

Check: `node scripts/build-grammar-pack.mjs --pack ja --check --complete` passed (258 rows, 265 lessons).
