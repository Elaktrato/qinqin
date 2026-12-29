# zh/grammar-hsk-1.md and zh/grammar-hsk-2.md round 2
Reviewer: native Mandarin teacher from Tianjin, 12 years teaching adult beginners (HSK 1-3), focused on what confuses a first-year learner.
## Applied
- hsk-1.json hsk1-prefixes-1: 他是小学生。 / tā shì xiǎoxuéshēng. / He is a primary-school pupil. → 小李是医生。 / Xiǎo Lǐ shì yīshēng. / Xiao Li is a doctor. 小学生 is 小学 + 生, not the 小- prefix, so the old example taught the wrong word analysis. The new one uses the real prefix with HSK 1 words only. Distractors (第, 很, 吗) are still clearly wrong.
- hsk-1.json hsk1-prefixes body[0]: "小王, 小朋友, 小学生" → "小王, 小李, 小朋友". Same reason: 小学生 is not an example of the prefix.
- hsk-1.json hsk1-zai-again body[1]: "For still or in addition want, use 还, not 再:" → "For \"still want\" or \"want more\", use 还, not 再:". The old English was hard to parse.
- hsk-1.json hsk1-zai-again-5 translation: "I still want to buy a book." → "I also want to buy a book." Without context, 我还想买一本书 means "also / one more", which is the point the lesson contrasts with 再.
- hsk-1.json hsk1-particles-le-ne-1 distractor: 吗 → 过. 下雨吗？ is a correct question; it was wrong only because of the full stop. 下雨过 is plainly wrong (it must be 下过雨).
- hsk-1.json hsk1-particles-le-ne-2 distractor: 吗 → 过. Same reason (他会开车吗？ is correct). 他会开车过 is wrong. (的 was not used: 他会开车的 is a correct sentence.)
- hsk-1.json hsk1-negation-6 distractor: 吗 → 过. Same reason (我不去吗？ is correct). 我不去过 is wrong.
- hsk-1.json hsk1-dou body[1]: "With a singular subject, 都 is wrong (他都很忙 is not said); 也 is fine (他也很忙)." → "With a singular subject, 都 needs something else to sum up (他每天都很忙 = he is busy every day); on its own 他都很忙 is not said, but 也 is fine (他也很忙)." The old rule was over-strict; learners meet 他每天都很忙 almost at once. 每天 is HSK 1.
- hsk-1.json hsk1-serial-verbs-4 translation: "He drives to the company." → "He drives to work." 去公司 is "go to work / the office"; "the company" is not natural English.
- hsk-2.json hsk2-modal-particles-5 distractor: 吗 → 地. 你的汉语说得真好吗？ can be a real (sceptical/modest) question, wrong only because of the "！". 真好地 is plainly wrong.
- hsk-2.json localiser 上 readings (hsk2-existential-zhe, hsk2-continuous-aspect): zhuōzi shàng → zhuōzi shang, qiáng shàng → qiáng shang, shù shàng → shù shang, chuáng shàng → chuáng shang. This makes the file consistent with its own 包里 bāo li, 路上 lù shang, 教室里 jiàoshì li (the localiser after a noun is neutral, as 现代汉语词典 marks it). 楼上 lóushàng (hsk2-compound-directional) was left: it is a lexical word with a full tone.
## Skipped
- hsk1-personal-pronouns "我们都去, not 我都去" too strong: disagree. The sentence already says the rule correctly ("a singular pronoun cannot be summed up by 都"), and the exception is now explained in hsk1-dou.
- hsk1-time-measures-3 distractor 分 → 岁: disagree. 现在八岁 is a correct sentence (subject dropped: "(she) is eight now"), so 岁 would be worse. 现在八分 is not a clock time; 分 is a good "similar" distractor.
- hsk1-imperative-1 请大家坐 → 大家请坐 / 请大家坐下: taste. 请大家坐 is acceptable and is what the body quotes.
- hsk1-coordinate-clauses-3 今天很冷，还下着雨: new vocabulary. It brings in 着 (not HSK 1); the current sentence is fine spoken Mandarin.
- hsk1 lessons particles-ma-ba and particles-le-ne share "row": 23: needs owner. A syllabus/row question.
- hsk-2 above-level words (取消, 质量, 流利, 包裹, 感兴趣/文化, 抽烟, 照顾, 衬衫, 部): needs owner. None is wrong; simplifying them is a level decision.
- hsk2-approximate-numbers-6 十几个 "a dozen or so" → "ten-odd": taste. "A dozen or so" is the usual English rendering and keeps it distinct from 十多个 "more than ten" in example 2.
- hsk2-numerals-extended and hsk2-approximate-numbers overlap: needs owner. Lesson scope.
- hsk-2 reduplication readings (dàdà de, mànmàn de) and a body note on neutral tone/儿化: taste. Full tones are the dictionary-style convention and are consistent; a note is not needed at HSK 2.
