# ja/course-ja-course.md, ja/course-ja-culture.md, ja/course-ja-travel.md round 2
Reviewer: a native Japanese teacher from Yokohama who designs course materials for adults (general, culture, travel).

## Applied
- plugins/data/ja-course/course.json n4-moving text body: 「先月、東京に来たばかりだ。」 → 「昨日、東京に来たばかりだ。」, translation "I came to Tokyo just last month." → "I came to Tokyo just yesterday." Someone who came a month ago and is still carrying the luggage into the room right now does not make sense. With 昨日 the ばかり and ているところ fit together. 昨日 is taught earlier (start unit, n5 texts), so no new word. Real fill: n4-moving still has 2 new words (東京, 離れる).
- plugins/data/ja-culture/course.json cu-family note `household`, page 1: "(核家族, kakukazoku): parents and children only." → "(核家族, kakukazoku): parents and children, or a couple alone." 核家族世帯 in the census also covers couples without children. The old wording was too narrow. The check ("Today there are many nuclear families") is unchanged and still right.
- plugins/data/ja-culture/course.json cu-gestures note `luck`, page 1: "black and white belong to funerals (in Kansai also yellow and white)." → "black and white belong to funerals (in Kansai also yellow and white, above all for memorial services after the funeral)." Yellow and white mizuhiki in Kansai are used mostly for 法事/法要 (memorial services after 四十九日). They are not the general funeral colour.
- plugins/data/ja-travel/course.json tr-airport where note, page 1 (line ~168): "with に あります:" → "with 〜にあります:". In Japanese there should be no space between the particle and the verb. The fixed form now matches the example that follows (あそこにあります) and the file's own 〜はどこですか style.
- plugins/data/ja-travel/course.json tr-tickets transport note (taxis): "add まで お願いします." → "add 〜までお願いします." Same reason: no space inside the Japanese, written the same way as the other patterns in the file.

## Skipped
- ja-course real fill, 55 unplaced words (and dated 字引 / 看護婦 in the word list): needs owner. Skipped as the brief says. The real-fill failure message is the same before and after (55 unplaced, 29 in N5, 26 in N4, same list).
- ja-course n5-hello, 行ってきます in kanji next to いってらっしゃい in kana: taste. Both spellings are normal. 行ってきます is a marked word in the reading lesson, so changing it would also change the word count.
- ja-course n4-work, 上の人 → 上司/課長: new vocabulary. 上の人 is casual but natural in speech.
- ja-course n4-health, 体もだるいです: new vocabulary (だるい). The current sentence is correct.
- ja-course n4-cooking, 米を洗う → 米を研ぐ: new vocabulary, and taste. 米を洗う is said every day and learners understand it.
- ja-course ja-start-numbers, まる for 0 in phone numbers: disagree. Many people say まる in phone numbers (まるさん for 03), and the note says "often", which is right.
- ja-course ja-start-sounds, きて translated "come!": disagree. 来て！ on its own is a casual "come!", so the translation is fine on a minimal-pair page.
- ja-culture cu-gestures, 根付く reading order (netsuku / nezuku): taste. The note is about a pun on 寝付く (ねつく), so putting netsuku first is on purpose. Both readings are given.
- ja-culture cu-greetings text, さっちゃん from the given name: new vocabulary. The clarifying clause would need new words (a given name, 下の名前), and the text is not wrong.
- ja-culture missing topics from REVIEW.md (shrines and temples, うち・そと, gift seasons): needs owner (new units/topics).
- ja-travel tr-phone text, 鍵の袋 → カードキーのケース: new vocabulary. A paper card-key sleeve (袋) is real, and the sentence is understood.
- ja-travel tr-problems example, 部屋がうるさいので → 隣の部屋/外がうるさいので: taste. 「部屋がうるさいので替えてもらえませんか」 is a natural complaint.
- ja-travel listed words not used in their unit (地下鉄, バス停, お腹, 確認): needs owner. It needs new examples or a word-list move.
- ja-travel "Facts checked and found right" item: no action. It is a record of facts checked and suggests no change.
- ja-travel REVIEW.md "Left for the owner" list (earthquake alerts, luggage forwarding, JR Pass ...): needs owner (new topics).

## Checks
- `go test ./internal/courses -run 'TestBundled|TestSpecial' -count=1`: ok.
- Real fill with QINQIN_COURSE_DB=/tmp/cjkseed/qinqin.db: ja-keigo, ja-travel, ja-culture, ja-yakuwarigo and ja-goroawase PASS. ja-course FAILs with exactly the same message before and after (diff of the output is empty): the 55 unplaced words. Other languages fail because they are not seeded.
