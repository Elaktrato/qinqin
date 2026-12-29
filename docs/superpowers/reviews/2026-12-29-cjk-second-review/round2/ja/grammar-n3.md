# ja/grammar-n3-part-a.md, ja/grammar-n3-part-b.md round 2
Reviewer: Native Japanese teacher from Hiroshima, teaches intermediate learners (JLPT N3-N2).

## Applied
- n3-part-a.json n3-wake-dewa-nai body[1]: "A は often follows when a reason comes next with が or けど." → "A が or けど clause with the real reason often follows." The old sentence suggests that an extra は is added, but the は is already part of わけでは. A learner would find it confusing.
- n3-part-a.json n3-tame-ni-cause body[2]: "not 雨のため、持って行ってください" → "not 雨のため、傘を持って行ってください". Now the wrong version differs from the right one only in ため vs ので. Before, a learner could think the missing 傘を was the error.
- n3-part-a.json n3-saichuu-ni body[1]: "the action was at its peak" → "the action was in full swing". 最中 means "in the midst of". It does not mean a climax, so "peak" was slightly misleading.
- n3-part-b.json n3-ni-chigai-nai-5: text "山口さんは今ごろ、空港に着いたに違いない。" → "山口さんはもう空港に着いたに違いない。", reading "やまぐちさんはいまごろ、くうこうについたにちがいない。" → "やまぐちさんはもうくうこうについたにちがいない。", translation "Yamaguchi must have reached the airport by now." → "Yamaguchi must have already reached the airport." 今ごろ + 着いた is slightly unnatural (the natural form is 今ごろは着いている). It can also read as "only arrived now, so late". With もう + た the sentence is natural and the focus 着いた and its distractors stay the same.

## Skipped
- n3-sonkeigo-6 "your office" → "come to see you": taste. そちら is "your place", and in a business context "your office" is a fair translation.
- n3-tokoro-datta-2 distractor はず: disagree. With もう少しで, ひかれるはずだった is wrong for a native ear, so it works as a wrong answer.
- n3-okage-de add せいか (neutral/good result): disagree. The "never" claim is true for せいで, and せいか is a separate form that does not belong in this lesson.
- n3-part-b duplicate "row": 57 (n3-koto-ka, n3-mono-ka): needs owner. This is renumbering of rows.
- n3-kawari-ni-1 distractor くせに: disagree. 部長のくせに私が会議に出ます makes no sense, so it is clearly wrong in the gap.
- n3-kiru-4 distractor きらず: disagree. 数えきらず。 cannot end this sentence, so it is clearly wrong.
- n3-phase-verbs body[1] merge into one sentence: taste. The round 1 fix is already accurate.
- n3-mama-4 translation "Leave the room clean (the way it is)": taste. "Keep the room clean, okay?" is a natural and faithful rendering of きれいなままにしておいてね.

Check: JSON valid for both files; `node scripts/build-grammar-pack.mjs --pack ja --check --complete` passes (exit 0, "258 rows, 265 lessons").
