# ja grammar-n5-part-a, grammar-n5-part-b, grammar-n4-part-a, grammar-n4-part-b round 2
Reviewer: Native Japanese teacher from Sendai, 12 years teaching beginners (JLPT N5-N4).
## Applied
- n5-part-a.json n5-na-adjectives-4 translation: "Ms Yamaguchi is a famous singer." → "Mr Yamaguchi is a famous singer." Every other 山口さん in the four files is "Mr"; now consistent.
- n4-part-a.json n4-te-iku-kuru-6 translation: "Ms Yamaguchi is studying in the library now." → "Mr Yamaguchi is studying in the library now." Same consistency fix (n4 part a/b otherwise all "Mr Yamaguchi").
- n5-part-a.json n5-wa-ga-7 translation: "Who did you call?" → "Who did you call over?" 呼ぶ is summon, not phone (電話する); "call" alone misleads.
- n5-part-a.json n5-mashita body[1]: "Past time words such as 昨日, 先週, 去年 and 今朝 go with these forms, never with ます." → "Past time words such as 昨日, 先週, 去年 and 今朝, when they say when the action happened, go with these forms, not with ます." Over-absolute (昨日の写真を見ます is fine).
- n5-part-a.json n5-ka-question-words body[1]: "and なん before です and counters (何ですか)." → "and なん before です, の and counters (何ですか, 何の本, 何時)." Makes the なに/なん rule accurate for the cases an N5 learner meets (何の, 何時); kept short, no t/d/n sound rule.
- n5-part-b.json n5-mae-ato body[1]: "てから stresses the order of a fixed routine, あとで ..." → "てから stresses that the first action is done first, often as a step before the second; あとで ...". てから is not limited to routines; now matches body[0].
- n5-part-b.json n5-time body[1]: "such as 今日, 明日, 昨日, 毎朝 and 来週, take no に" → "such as 今日, 明日, 昨日 and 来週, and words like 毎朝, take no に". 毎朝 is not relative to now.
- n5-part-b.json n5-yori-nohouga body[2]: "より takes no other particle here, and が goes after のほう." → "より does not take が (よりも is fine), and が goes after のほう." よりも is common and correct; the old rule would make learners mark it wrong.
- n4-part-a.json n4-nara body[0]: "It does not take だ: 寒いだら and 山口さんだら are wrong." → "It does not take だ: 寒いだなら is wrong. Do not mix it up with たら either: 寒いだら and 山口さんだら are wrong." The rule (no だ before なら) and the だら examples (which the distractors use) were two different mistakes shown as one.
- n4-part-a.json n4-tame-ni body[2]: "so it takes ように instead of ために." → "so it usually takes ように instead of ために." V-ないために exists (事故を起こさないために); "usually" keeps the N4 rule without misleading later.
- n4-part-b.json n4-passive body[2]: "The potential marks the object with が and" → "The potential usually marks the object with が (を is also heard) and". を with the potential is common; exercise n4-passive-7 has no を distractor, so the gap stays unambiguous.
- n4-part-b.json n4-you-mitai body[1]: "Use ようです in polite or written Japanese and みたいだ in conversation." → "Use ようだ in writing and formal speech, and みたいだ (polite みたいです) in conversation." The lesson's own example 3 (留守みたいです) is polite conversation.
- n4-part-b.json n4-kamoshirenai body[2]: "but でしょう does not go with もしかしたら." → "but in a statement でしょう does not go with もしかしたら." もしかしたら雨でしょうか is natural.
- n4-part-b.json n4-causative body[1]: "the person made to act takes を:" → "the person made to act takes を (に is also used, often for let):". "takes を" read as the only choice (子どもに行かせる); exercise n4-causative-2 has no に distractor, so it stays unambiguous.
- n4-part-b.json n4-yasui-nikui-6 translation: "I'd like to work in Japan someday." (ASCII ') → "I’d like to work in Japan someday." (’). The file's other translations use ’; inconsistent convention inside one file.
## Skipped
- n5-kara-made-3 reading にじゅっぷん vs にじっぷん: taste. Both readings are correct; first reviewer also said no change needed.
- n5-time: に after a day of the week optional in speech: needs owner. Would weaken the taught rule and exercise n5-time-4 (土曜日に) at N5; better as a later note.
- n5-ga-kedo summary "softer" → "more casual": taste. The summary already says "softer and more conversational"; both are fair.
- 誰 in kanji (n5-yori-nohouga-3, n5-ichiban-2/-5): taste. Used consistently; style only.
- n5-ichiban-2 どちら as a distractor: disagree. Standard teaching rule for three or more, stated explicitly in the lesson; the first reviewer also kept it.
- n4-to-conditional ますと in formal speech: disagree. The body says "never ... a ます stem", which is true (ますと uses the ます form); a later-level note at most.
- n4-to-iu-5 note on リンと申します: taste. リンと言います is natural; 申します would add keigo content to this lesson.
- n4-koto-ni-suru-naru-2 translation "I've decided to study at home today": taste. Standard textbook rendering of ことにする; the gap tests する vs し/して, not tense.
- n4-te-ageru-kureru-morau-4 撮ってくれませんか to a stranger: taste. Acceptable with すみません, and body[1] cites this exact form as "casual polite".
- n4-tokoro-da-5 もうすぐ授業が始まるところだから: taste. Grammatical and fine as a drill.
- n4-aida-ni pattern[2] adjectives + 間(に) (うちに more natural): needs owner. A pattern change, and うちに is not taught anywhere in N5/N4, so a pointer to it would bring in new grammar.
