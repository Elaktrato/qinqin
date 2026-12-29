# ja-grammar authored/n4-part-a.json second review
Reviewer: native Japanese teacher from Osaka, teaching JLPT N4-N2 at a Kyoto language school and writing its textbooks; strict on natural phrasing, register and readings.
Items read: 25 lessons (all titles, summaries, patterns, 75 body paragraphs), 151 examples (text, reading, translation, focus, every distractor). All readings checked against the kanji; no reading errors found.

## Fixed (applied)
- n4-te-oku body[1]: "The verb is a transitive action someone does, so 開いておく is wrong; use 開けておく." → "The verb must be an action someone does on purpose (寝ておく and 休んでおく are fine too), so 窓が開いておく is wrong; use 窓を開けておく." The old claim was false: ておく needs a volitional verb, not a transitive one. Intransitive volitional verbs such as 寝る and 休む take ておく normally (今のうちに寝ておく).

## Suggestions (not applied)
- n4-nara body[0]: "It does not take だ: 寒いだら and 山口さんだら are wrong." The rule is about だ before なら (寒いだなら is wrong), but the examples show だら, which is a different mistake. Clearer: "寒いだなら is wrong, and だら is not a conditional: 山口さんだら is wrong." It is not false, and the exercise distractors use だら, so I left it.
- n4-tame-ni body[2] / n4-you-ni-purpose body[2]: "a ない form ... takes ように instead of ために" is the usual N4 textbook rule. In real use, V-ないために is common too (事故を起こさないために). You could say "usually" so that N3 learners are not misled later.
- n4-to-conditional body[0]: "と follows the dictionary form or the ない form". Formal speech also has ますと (ボタンを押しますと、お茶が出ます). That could be a later note; it is not wrong at N4.
- n4-te-iku-kuru-6: 山口さん is "Ms Yamaguchi" here but "Mr Yamaguchi" in n4-to-omou, n4-potential, n4-nara and n4-shi. That is harmless, since the name has no gender, but you might make them match.
- n4-to-iu-5 私はリンと言います: natural, but in a self-introduction a native speaker more often says リンと申します or リンです. A note could mention 申します (N4 keigo).
- n4-koto-ni-suru-naru-2 今日は家で勉強することにします is translated "I've decided to study at home today". The body describes ことにします as announcing the decision now, so "I'll study at home today (that's my decision)" would match it more closely. The current translation is acceptable.

## Needs the same fix elsewhere
- plugins/data/ja-grammar/lessons.json (generated) still has the old n4-te-oku sentence. The coordinator's rebuild will update it.
