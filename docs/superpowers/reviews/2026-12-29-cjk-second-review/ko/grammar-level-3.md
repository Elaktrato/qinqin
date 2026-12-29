# ko-grammar / ko-grammar-de level 3 (level-3-part-a.json, level-3-part-b.json) second review
Reviewer: native Korean teacher from Busan, university language institute (intermediate, TOPIK II prep), fluent in German; strict on connective endings, honorifics, irregular verbs, 띄어쓰기 and 표준 발음법.
Items read: 25 lessons (13 in part a, 12 in part b), 132 examples, each in the English pack and its German twin (explanations, patterns, readings, translations, distractors); 264 example entries in all.

## Fixed (applied)
Korean fixes were made in both `plugins/data/ko-grammar/authored/` and `plugins/data/ko-grammar-de/authored/` unless the line says otherwise.

- l3-eun-4 (part a), distractor: "만드는" → "만들는". 엄마가 만드는 음식이 제일 맛있어요 ("the food Mum makes is the best") is correct Korean and fits the translation "Food made by Mum…" / "Essen, das Mama gekocht hat…", so the wrong answer was right. 만들는 is the usual ㄹ-drop learner error and is wrong.
- l3-l-ttae-4 (part a), distractor: "도착할" → "도착하는". 집에 도착할 때 비가 왔어요 is natural Korean ("as I was getting home it rained") and fits the translation. *도착하는 때 is wrong (때 takes -(으)ㄹ or -았/었을).
- l3-banmal-1 (part a), distractor: "해요" → "하요". 뭐 해요? fits the gap and the translation "What are you doing?" / "Was machst du?" (nothing in the sentence marks 반말), so it was a right answer. 하요 is wrong.
- l3-banmal-2 (part a), distractor: "먹었어요" → "먹았어". Same reason: 밥 먹었어요? is correct for "Did you eat?". 먹았어 (wrong vowel harmony) is wrong.
- l3-reu-irregular body 2 (part a): "Three verbs, 따르다 …, 치르다 … and 들르다 …, are 으-drop verbs" → "A few verbs, such as 따르다 …, 치르다 … and 들르다 …, are 으-drop verbs"; German "Drei Verben, 따르다 …" → "Einige Verben, etwa 따르다 …". They are not the only three (also 다다르다, 우러르다), so "three" was false.
- l3-eun-2 (part a, German only), translation: "Ich mag ein kleines Zimmer." → "Ein kleines Zimmer gefällt mir." The old German is not idiomatic.
- l3-jiyo-3 (part b), reading: "그러묘, 알죠." → "그럼뇨, 알죠." 그럼요 is pronounced [그럼뇨] (Standard Korean Dictionary; ㄴ-insertion before 요, as the pack already writes for -군요 [군뇨]).
- l3-jiyo-4 (part b), distractor: "누구이시죠" → "누구셔죠". 누구이시죠 is not wrong: 이다 may be kept after a vowel, as in 누구이십니까. *누구셔죠 is wrong.

## Suggestions (not applied)
- Cross-word liaison in readings is not consistent across the pack. For example, l3-jiyo-2 한국 음식 is read 한국 음식, but in connected speech it is [한구금식]; elsewhere, 천 원 is read 처눤 and 일찍 일어나야 is read 일찌기러나야. These are not errors if a pause is assumed, but the owner should pick one convention for the whole pack.
- German du/Sie for plain 해요 questions without -(으)시- varies: l3-h-irregular-4 "Was für Essen magst du?" and l3-neun-3 "…an dem du jetzt wohnst?" use du, while honorific questions use Sie. That is defensible (해요 among peers), but a learner might take 해요 = du as a rule. Consider a short note in the German level intro.
- l3-eul-3 German "Ich habe Essen gekauft, das wir essen werden." adds a "wir" that the Korean does not have. "Ich habe etwas zu essen gekauft." would be closer. This is wording, not an error.
- l3-daga body says that with -다가 "the same person does both". That is the textbook rule, but different subjects do occur (비가 오다가 그쳤어요 has one subject, but 자다가 전화가 왔어요 has two). A "usually" would be more accurate.
- l3-l-ttae-6: the claim "아침에, not 아침 때" is fine for learners. Note, though, that 점심 때 and 저녁 때 are normal, so 아침 is the odd one out, not "some time nouns" in general.
- Several distractors are excluded only by the translation shown with the gap (e.g. l3-ja-ara-2 자라, l3-ja-ara-5 않아/못해, l3-daga-1 가서, l3-neun-dongan-3 후에, l3-gi-ttaemune-4 학생). That works because the exercise shows the translation. If the translation is ever hidden, these become right answers.
- l3-banmal-4 German "mein jüngeres Geschwister" is correct but rare in the singular. It is kept because the Korean 동생 has no gender.

## Needs the same fix elsewhere
- None. All Korean fixes were applied in both the en and de files. Other levels were not checked for the 그럼요 reading. A grep of `ko-grammar*/authored/*.json` finds the example only in level 3.
