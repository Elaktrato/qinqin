# zh-grammar hsk-6, round 2
FIXES: 3
## Fixes
- hsk6-renjia-1: 小王 was rendered as 王さん, while the rest of the file (hsk6-zhiyu body and -4, hsk6-yin-5, hsk6-format-exclamations body and -1) keeps 小王 → 「小王を見てよ、毎日あんなに早く来てるのに。…」 (小王 is now the same everywhere in the file).
- hsk6-renjia body 2: 「名前や代名詞の他の直前に」 can be read as 「代名詞のほか（以外）」, which inverts the rule → 「名前や代名詞「他」の直前に同格で置けるのは人家だけで…」.
- hsk6-yizai-zaisan body 3: 「日本語ではどちらも「また」と言えますが」 came right after the 一再・再三 vs 又 comparison, so it said that 一再/再三 and 又 are both 「また」 in Japanese, which is wrong (一再/再三 is 「何度も」). The remark is meant for 又 and 再. It now comes after the 再/又 mistake: 「日本語では又も再も「また」と訳せますが、すでに起きた繰り返しには又、これからの繰り返しには再と、中国語では使い分けが必要です。」
## Source issues
- none
## Suggestions not applied
- hsk6-modal-adverbs: you could warn that Japanese 恰好（かっこう）, meaning appearance, is a false friend of 恰好 qiàhǎo "just right".
- hsk6-class-prefixes body 2: 「准は日本語の「準」の簡体字」 is correct as a statement about the simplification. You could add that Japanese also has 准 itself in a "quasi" sense (准教授, 准会員).
- hsk6-class-prefixes-5: the translation explains 亚健康 at length (「病気ではないものの健康とも言えない「半健康」の状態」). It is faithful but long; 「亜健康（未病）の状態」 would be shorter.
- hsk6-class-prefixes summary 「反〜、逆らう」 and body 「反〜、逆の」: these could be made the same.
- hsk6-class-suffixes-1: 城市 as 「町」 is acceptable; 「都市」 would be closer.

Checks: all hanzi citations and pinyin in the source explanations are present unchanged in the Japanese; no Simplified-only characters outside quoted Chinese (cp932 scan); sheet.py check OK; JSON valid.
