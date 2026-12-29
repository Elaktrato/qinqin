# zh-course (plugins/data/zh-course/course.json) second review
Reviewer: native Mandarin teacher from Beijing who designs a school's first-year curriculum and its HSK 1-4 reading materials, and also knows Taiwan Mandarin and bopomofo.
Items read: 73 units (10 start, 15 ≈HSK 1, 12 ≈HSK 2, 16 ≈HSK 3, 20 ≈HSK 4), 24 start-section notes with their pages, examples and checks, 16 build sentences, 27 reading texts with translations, 1094 unit characters (no duplicates), 27 `taiwan` readings.

## Fixed (applied)
- zh-start-dates, build 1 (今天 / 星期一): reading `jīntiān xīngqīyī` → `Jīntiān xīngqīyī.`, taiwan `jīntiān xīngqíyī` → `Jīntiān xīngqíyī.`. It is a full sentence ("Today is Monday."), and the course writes sentence pinyin with a capital and the closing punctuation (every other sentence build does).
- zh-start-dates, build 2 (明天 / 十二月 / 十五号): reading `míngtiān shí'èryuè shíwǔ hào` → `Míngtiān shí'èryuè shíwǔ hào.`. Same reason.
- zh-start-dates, build 3 (昨天 / 星期天): reading `zuótiān xīngqītiān` → `Zuótiān xīngqītiān.`, taiwan `zuótiān xīngqítiān` → `Zuótiān xīngqítiān.`. Same reason.
- hsk1-places, text translation (en): "In front of my home there's a cinema, and behind it there's a university." → "There's a cinema in front of my home and a university behind it." In the English, "behind it" read as behind the cinema; 后边 here means behind my home (it follows 我家前边).

## Suggestions (not applied)
- hsk1-numbers text: 你爸爸妈妈多大？ is fine between friends, but a learner should also meet the polite 多大年纪 / 多大岁数 for older people. 年纪 is HSK 3, so a note in a later unit, not a change here.
- zh-start-sentences, build 我有两天 ("I have two days.") and the word-order page's example: correct, but it sounds unfinished without a context (我有两天时间 / 两天假). 时间 and 假 are not yet taught, so leave it, or add a context line on the page.
- hsk2-travel text: 我想出国旅游 followed by 我已经买了机票 reads a little loose (I'd like to go... I've already bought the ticket); 我要出国旅游 or 我打算… would fit the booked trip better. Colloquial 想 = "plan to" makes it acceptable.
- zh-start-tones, the neutral tone's pitch ("low after a 1st, 2nd or 4th tone, a little higher after a 3rd"): a usual textbook simplification. The standard is half-low after the 1st, mid after the 2nd, half-high after the 3rd and low after the 4th; fine to keep at this level.
- zh-start-tones, tone-changes page: "A 3rd tone before a ... neutral tone is said low only". This is right for 我们, but some 3rd + neutral words take the 2nd-tone change (想想 xiángxiang, 小姐 xiáojie, 哪里 náli). Could add one line when such words come.
- zh-start-pinyin, spelling page: "i becomes y and u becomes w" covers ia → ya, ua → wa, but standing alone i and u get y/w added in front (一 yi, 五 wu). The examples show it; you could reword it as "y or w is written in front of, or in place of, i and u".
- The `taiwan` table follows the MOE readings (星期 xīngqí, 危险 wéixiǎn, 稍微 shāowéi, 研究 yánjiù, 信息 xìnxí, 质量 zhíliàng, 叔叔 shúshu, 暂时 zhànshí, 广播 guǎngbò, 理发 lǐfǎ …); all checked and right. As REVIEW.md says, the second-syllable full tones (认识 rènshì, 衣服 yīfú, 休息 xiūxí, 东西 dōngxī …) are still missing. Texts in hsk1-hello/names/shopping/weather use them, so Taiwan learners will hear mainland neutral tones there.
- ≈ HSK 3-4 units have no reading texts yet (known follow-up).

## Needs the same fix elsewhere
- None found.

Check: `cd server && go test ./internal/courses -count=1` passes (with the installed dictionaries) after the edits.
