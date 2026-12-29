# server/internal/starter/sets/starter-zh.json second review
Reviewer: native Mandarin teacher from Beijing who writes first-week vocabulary lists for adult beginners (HSK 1-2).
Items read: 146 words (form, pinned reading, gloss, and the CC-CEDICT entry each one resolves to)

Method: read every row; listed every CC-CEDICT line for each form; ran
`go test ./internal/starter -run TestShippedSetsResolveInTheCommittedDictionaries -v` to see which entry and which
first gloss each word actually resolves to; checked for duplicates and for look-alike/sound-alike neighbours.

## Fixed (applied)
- None. No clear error found: every form is standard Mainland simplified Chinese, every gloss is right for the word,
  every pinned reading is the right one (六 liù, 书 shū, 头 tóu, 脚 jiǎo, 猫 māo, 蛇 shé, 水 shuǐ, 喝 hē, 雨 yǔ,
  雪 xuě, 花 huā, 火 huǒ, 钱 qián), there are no duplicates, and each word resolves to its everyday entry.
  Unpinned forms with more than one CC-CEDICT line were checked too and all take the right line:
  女人 nǚrén "woman" (not nǚren "wife"), 苹果 "apple" (not the company), 三/鱼/牛/马/门 the common noun (not the
  surname line), 腿/鸡/糖/碗/床/鞋/伞/船 the main line (not a variant line). `go test ./internal/starter -count=1` passes.

## Suggestions (not applied)
- Sense order shown on cards (dictionary data, not the set): some resolved entries open with a line a beginner should
  not see first: 酒店 "wine shop" (the everyday meaning now is "hotel"), 钱 "coin" (should be "money"), 公交车 "public
  transport vehicle" (should be "bus"), 笔 "writing brush" (should be "pen"), 牛 "ox". 钱 is already on REVIEW.md's
  sense-order follow-up; 酒店, 公交车 and 笔 should be added to it. If that is not fixed, consider 宾馆 or 饭店 instead
  of 酒店 only after checking their first lines.
- Gloss precision (reviewer notes only, not shown): 写字 is "to write (characters, by hand)", not any writing;
  跑步 is "to run, to jog (as exercise)"; 糖 is "sugar; candy". Harmless as they are.
- Level: 蝴蝶, 彩虹, 气球, 蘑菇, 猴子, 老虎, 大象, 熊猫 are picture-friendly but not first-week words for adults
  (HSK 3+ or outside HSK); the core first-week words 吃, 爸爸, 妈妈, 家, 医生, 睡觉 are still missing (they are on
  REVIEW.md's "Wanted" list waiting for pictures). When pictures exist, swap some of the children's-book animals for them.
- 云彩 is natural Beijing colloquial, but textbooks teach 云 first; keep 云彩 until the 云 entry's first line
  ("(classical) to say") is handled by the sense-order fix, then consider 云.
- Child safety (already in REVIEW.md follow-ups): 鸡, 鸭子 (prostitute), 黄色 (pornographic), 叶子 (marijuana),
  草莓 ((Tw) hickey) carry slang lines on the card back.

## Needs the same fix elsewhere
- None.
