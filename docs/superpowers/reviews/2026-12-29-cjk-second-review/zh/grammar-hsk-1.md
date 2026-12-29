# zh-grammar authored/hsk-1.json second review
Reviewer: Native Mandarin teacher from Beijing, 15 years teaching adults HSK 1-6, strict about natural spoken Mandarin, measure words and pinyin.
Items read: 49 lessons (summary, pattern, body), 262 examples (text, reading, translation, focus, distractors)

## Fixed (applied)
- hsk1-measure-words-4 translation: "This dress is very pretty." → "This piece of clothing is very pretty." 衣服 is a garment/clothes in general; a dress is 裙子.
- hsk1-degree-adverbs summary: "太…了 exclamates" → "太…了 exclaims". "Exclamates" is not an English word.
- hsk1-wei body[1]: "Neither is a verb inside the sentence." → "喂 stands apart from the sentence; 请 comes right before the verb it softens." 请 is a verb (动词, 敬辞) in standard dictionaries, so the old claim was false.
- hsk1-phrase-types body[1]: "which is an other type (next lesson)" → "which is another type (next lesson)". Typo.
- hsk1-predicate body[1]: "A noun cannot be the predicate on its own (you cannot say 他医生); it needs 是." → "A noun such as 医生 cannot be the predicate on its own (you cannot say 他医生); it needs 是. Only dates, ages and prices go without 是 (今天星期三, 我三岁)." The old absolute claim contradicted the pack itself (今天三月五号, 今天星期三, 这本书二十块 are noun predicates without 是; lesson hsk1-sentence-types teaches them).
- hsk1-time-expressions pattern[0]: "year + 月 + 日 / 号" → "年 + 月 + 日 / 号". The old pattern dropped 年 and read as "year number directly + 月".
- hsk1-time-expressions body[0]: "Dates run from big to small: year + 月 + 日 / 号 (三月五号)." → "Dates run from big to small: 年 + 月 + 日 / 号 (2025年3月5号)." Same fix, and the example now shows the year it describes.

## Suggestions (not applied)
- hsk1-prefixes body: 小学生 is listed as 小 + noun "friendly or younger form". It is really 小学 (primary school) + 生, not the 小- prefix of 小王. The example 他是小学生 works as a gap but teaches the wrong word analysis. A better example would be 小李 / 小张.
- hsk1-personal-pronouns body: "say 我们都去, not 我都去". 我都去 is fine when 都 sums up something else (你们去哪儿，我都去). It would be more accurate to say "都 cannot sum up a singular subject".
- hsk1-zai-again body[1]: "For still or in addition want, use 还" is hard to parse. Suggest "For 'still want' or 'want more', use 还".
- hsk1-zai-again-5 translation "I still want to buy a book." 还想买一本书 here usually means "I also want to buy (one more) book". Not wrong, but "I also want to buy a book" fits the lesson better.
- Gap items with 吗 as a distractor in a sentence ending in 。 (hsk1-particles-le-ne-1/-2 下雨了。/他会开车了。, hsk1-negation-6 我不去了。): 下雨吗？/他会开车吗？ are correct questions, and only the full stop makes them wrong. This is acceptable if the punctuation shows in the exercise. If it does not, swap 吗 for another distractor.
- hsk1-time-measures-3 现在八点。 with distractor 分: 现在八分 is not a clock time, but a learner could argue about it. A distractor like 岁 would be cleaner.
- hsk1-dou body: "他都很忙 is not said" is too strong (他每天都很忙 is normal, where 都 sums up 每天). Fine as a simplification for HSK 1.
- hsk1-imperative-1 请大家坐。 is acceptable, but 大家请坐 / 请大家坐下 is more natural in a classroom.
- hsk1-serial-verbs-4 translation "He drives to the company." → "He drives to work / to the office" is more natural English.
- hsk1-coordinate-clauses-3 今天很冷，还下雨。 is acceptable spoken Mandarin. 今天很冷，还下着雨 is a bit more natural, but it brings in 着 (not HSK 1).
- Lessons hsk1-particles-ma-ba and hsk1-particles-le-ne both carry "row": 23. This may be intended (one syllabus row split in two); the owner should check.

## Needs the same fix elsewhere
- None found. The sentence 这件衣服很漂亮 may appear in other zh packs or decks with the same "dress" translation; it was not checked outside this file.

Check: `node scripts/build-grammar-pack.mjs --pack zh --check --complete` passed (322 rows, 386 lessons).
