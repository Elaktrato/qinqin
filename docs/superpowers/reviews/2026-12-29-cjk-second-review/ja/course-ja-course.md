# plugins/data/ja-course/course.json second review
Reviewer: a native Japanese teacher from Tokyo who designs a language school's first-year curriculum (kana, then N5-N3) and its graded readers.
Items read: 80 units (10 start units with 29 notes, 143 examples, 50 checks, 23 builds; 14 ≈ N5 and 20 ≈ N4 units with their 34 reading texts and translations; 36 ≈ N3 skeleton units: titles, topics, grammar placement, characters).

## Fixed (applied)
- ja-start-numbers › four-seven-nine › check "How is 四十 (40) read?": wrong option `しじゅう` → `よっじゅう`. しじゅう is a real reading of 四十 (四十九日 しじゅうくにち, 四十肩, older counting), so a wrong option that is not wrong; よっじゅう is a typical learner mistake.
- ja-start-counters › counters, page 2 body: "Other counters change the number's sound." → "Some counters change the number's sound, some don't." The next example, まい (いちまい, にまい), does not change the number's sound.
- ja-start-counters › counters, page 2 body: "Age is number + さい, with the same sound changes as 本 (いっさい, はっさい, じゅっさい)" → "Age is number + さい, with the same small っ as in いっぽん (いっさい, はっさい, じゅっさい, but さんさい)". 本 also turns h into b/p (さんぼん, いっぽん); さい never does, so "the same sound changes" led learners to *さんざい.
- n5-family text, English translation: "This is a photo of my family. In it are my father, my mother, my older brother and my younger sister." → "This is a photo of my family. I have a father, a mother, an older brother and a younger sister." 「父と母と兄と妹がいます」 without 写真に says who is in the family, not who is in the photo; "In it are" was added.

No Japanese text was changed, so the texts' new-word counts are untouched (every text still within four new words on the real fill).

## Suggestions (not applied)
- **Real-fill check fails, before and after this review (skeleton, needs the owner):** with a database seeded from `plugins/data` (ja only), `TestBundledCoursesRealFill/ja-course` reports 55 unplaced words: 違う 死ぬ 次 声 取る 他 結構 向こう 答える 止まる 引く 歳 回 吹く 背 次に 太い 未だに 鳴く 文章 食堂 向こう側 差す ２０歳 警官 交差点 背広 作文 字引 一杯 船 戦争 田舎 草 事務所 招待 お見舞い 工場 市 市民 競争 退院 祖父 ご主人 お宅 政治 港 規則 政治家 祖母 空港 公務員 看護婦 工業 高等学校 (29 in ≈ N5, 26 in ≈ N4). Identical with the original course.json, so it is not caused by these edits: the level list seems to place these words lower than the section that introduces their kanji (違 n4-opinions, 次 n4-weekend, 声/死 n4-health, 船 n3-transport, 祖 n3-family, 港 n3-housing, 政 n3-shopping …). The characters need moving forward (the #350 re-run), which this review may not do. Also, 字引 and 看護婦 are dated (辞書, 看護師) and should not be taught as N5/N4 core words: a word-list matter.
- n5-hello: 「行ってきます」 in kanji next to 「いってらっしゃい」 in kana; either both in kana or 行ってらっしゃい. Style, not an error.
- n4-work: 「上の人」 for the boss is understandable but unnatural; 上司 or 課長 once the word count allows.
- n4-moving: 先月 came to Tokyo, yet 今 still carrying luggage into the room; 「先週」 or 「昨日」 would make ばかり/ているところ hang together better (先週 may be a new word).
- n4-health: 「体もとても疲れています」 is fine; 「体もだるいです」 is what a patient would say (だるい is likely new).
- n4-cooking: 米を洗う is common, 米を研ぐ is the idiomatic verb (N3 level; keep for now).
- ja-start-numbers: phone numbers with まる for 0 are more typical of room and building numbers (101 いちまるいち) than of phone numbers; harmless.
- ja-start-sounds: きて is translated "come!"; "come (please)" / te-form would be more precise, but fine for a minimal-pair page.

## Needs the same fix elsewhere
- None found. (The age counter wording may also appear in ja-grammar n5-counters; not checked, not mine.)

## Check
- `go test ./internal/courses -count=1`: passes (real-fill tests skip without `QINQIN_COURSE_DB`).
- With a ja-only seeded database (`qinqin seed --data /tmp/jaseed-data --packs plugins/data --languages ja`) and `QINQIN_COURSE_DB=/tmp/jaseed-data/qinqin.db`: ja-course fails only on the 55 unplaced words above, also on the original file; every text within the four-new-word rule; ja-keigo, ja-travel, ja-culture, ja-yakuwarigo, ja-goroawase pass. Other languages fail there only because the database holds Japanese only.
