# ja-grammar n3-part-a.json second review
Reviewer: Native Japanese teacher from Nagoya, JLPT N3-N2 prep specialist at a university language centre
Items read: 28 lessons (rows 1-28), 169 examples (text, reading, translation, focus, distractors), all summaries, patterns and body paragraphs

## Fixed (applied)
- n3-wake-ga-nai body[0]: "Both attach to the plain form; な-adjectives and nouns take な (簡単なわけがない, 休みのはずがない uses の with nouns)." → "Both attach to the plain form; な-adjectives take な (簡単なわけがない); nouns take な before わけ (休みなわけがない) but の before はず (休みのはずがない)." The old sentence said nouns take な and then gave an example with の, which contradicts itself. In standard usage はず takes N + の (the pattern line already says so).
- n3-ni-taishite body[2]: "which gives a topic (a presentation about the plans) rather than a target." → "which gives a topic (discussing the travel plans) rather than a target." The contrast example is 旅行の計画について友達と相談した, and there is no presentation in it.

## Suggestions (not applied)
- n3-wake-dewa-nai body[1]: "A は often follows when a reason comes next with が or けど" is unclear, because わけでは already contains は. Better wording: "The は in わけでは is kept, and a が or けど clause often follows with the real reason."
- n3-sonkeigo-6 translation: そちら is "your place / where you are", not necessarily "your office". "I will come to see you tomorrow" would be more faithful. This is taste, not an error.
- n3-tame-ni-cause body[2]: the wrong example 雨のため、持って行ってください leaves out 傘を, while the correct version has it. For a cleaner contrast, write 雨のため、傘を持って行ってください.
- n3-saichuu-ni body[1]: "the action was at its peak" would read better as "the action was in full swing". This is wording only.
- n3-tokoro-datta-2: the distractor はず gives ひかれるはずだった, a grammatical form that only もう少しで rules out. It is acceptable as a wrong answer, but こと or まま alone would be a cleaner distractor set.
- n3-okage-de body[1]: "せいで is never used for a good result" is true for learners. For completeness, せいか (perhaps because) is neutral and can come with a neutral or good result.

## Needs the same fix elsewhere
- None found. Both fixes are in English explanation text that belongs to this file.

Check: `node scripts/build-grammar-pack.mjs --pack ja --check --complete` passes (exit 0, "258 rows, 265 lessons").
