# zh-grammar authored/hsk-4-part-b.json second review
Reviewer: native Mandarin teacher from Beijing, HSK examiner and author of intermediate grammar materials (strict on idiom, register and pinyin)
Items read: 30 lessons (rows 25 to 46), 201 examples (each with its text, reading, translation, focus gap and 3 distractors), plus every title, summary, pattern and body paragraph

## Fixed (applied)
- hsk4-coordinate-clauses-4: 这个公园既大也漂亮。 / zhège gōngyuán jì dà yě piàoliang. / focus 也 → 这个公园既大又漂亮。 / zhège gōngyuán jì dà yòu piàoliang. / focus 又 (translation and distractors 和/就/才 unchanged). When 既 links two one-syllable adjectives, natives say 既……又……; 既大也漂亮 sounds wrong. 也 is still taught in example 6 (他既是我的老师，也是我的朋友), where it fits. The same sentence is in the built lessons.json, which the coordinator rebuilds.

## Suggestions (not applied)
- hsk4-potential-liao body 3: "写不了 would say the writing cannot happen at all (no pen, no time)" is too strict. In speech, 作业太多，今天写不了 is also used to mean "can't get through it all", the same as the 吃不了 use that body 1 describes. Possible wording: "写不完 says the amount is too much to finish; 写不了 says more generally that it cannot be done".
- hsk4-frames-acceptance body 3: "有什么好哭 sounds unfinished" is a bit strong. Short forms such as 有什么好怕？ do occur in speech. 的 is the normal form, so the advice can stay, but "less natural" would be fairer than "unfinished".
- hsk4-decimals-fractions body 3: "半 is half, said directly after the measure word" holds only after a whole number (两个半小时). On its own, 半 comes before the measure word (半个小时). One clause would make this clear.
- Readings: directional complements and 上 after a noun are written two ways in the file: neutral tone (huílai, qǐlai, qiáng shang, lù shang) and full tone (guān shàng, zhuōzi shàng, gēn shang / ná qù). This is not wrong, but the pack could choose one convention.
- hsk4-rhetorical-nandao-2: the translation "Don't tell me he didn't tell you?" reads awkwardly with a question mark. "Didn't he tell you?" or "Surely he told you?" would read better.
- hsk4-purpose-hao-2: the distractor 很 (明天很早起) is not grammatical in this gap, but it is close to colloquial 明天要很早起. 最 or 太 would be a cleaner wrong answer.
- hsk4-choice-bushi-jiushi-6: the distractor 或者 (周六去或者周日去？) is wrong by the textbook rule, and HSK marks it wrong. Some northern speakers do say it, so keep it only as a textbook rule.

## Needs the same fix elsewhere
- plugins/data/zh-grammar/lessons.json (generated): it still has 这个公园既大也漂亮。 and will pick up the fix when it is rebuilt. No sibling authored file contains this sentence.
