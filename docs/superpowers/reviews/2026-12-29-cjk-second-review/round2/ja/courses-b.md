# course-ja-keigo, course-ja-yakuwarigo, course-ja-goroawase, starter-ja round 2
Reviewer: native Japanese teacher from Tokyo (keigo and business Japanese), fond of wordplay and pop-culture speech styles.

## Applied
- plugins/data/ja-yakuwarigo/course.json yk-hakase / why, page 1: "Many people in western Japan, young and old, really say じゃ, のう and 〜とる (Hiroshima, Okayama and others), and many men there say わし" → "Many people in western Japan, young and old, really say じゃ and 〜とる (Hiroshima, Okayama and others), older speakers also のう, and many men there say わし". Sentence-final のう is now mostly an older speakers' form; "young and old" was too broad for it.
- plugins/data/ja-yakuwarigo/course.json yk-ojousama / lady, page 2: "A comic older relative of hers is the rich madam who says 〜ざます" → "A comic older version of her type is the rich madam who says 〜ざます". "Relative" can be read as a family member.
- plugins/data/ja-yakuwarigo/course.json yk-bushi / ninja, page 1: "speaks in short, plain commands: よい, 下がれ (\"you may go\")." → "speaks in short, plain words: よい (\"very well\"), 下がれ (\"you may go\")." よい is approval, not a command, and had no gloss.
- plugins/data/ja-yakuwarigo/course.json yk-regional / kansai, page 2: "行かへん or 行けへん (行かない)," → "行かへん or 行けへん (行かない; 行けへん can also mean 行けない, \"can't go\")," Learners meet both meanings of 行けへん. (Kyoto きいひん / しいひん part skipped, see below.)
- plugins/data/ja-goroawase/course.json go-phone / prices-plates: "Each digit of a number is one 桁 (keta), so a plate has a four-digit number." → "Each digit of a number is one 桁 (keta), so a plate number has four 桁: 四桁 (yonketa)." The old sentence was a non sequitur. English note only.
- server/internal/starter/sets/starter-ja.json 聞く (j:1591110): gloss "to listen" → "to hear; to listen". The picture is "hear_to" and "to hear" is the verb's first sense.

## Skipped
- kg-saying-no 来週でしたら、対応いたします。 "we can take care of it": disagree. In a refusal that offers an alternative, "we can" is the natural English sense of the conditional offer.
- kg-own-side teach お休みをいただいております as acceptable: needs owner. The note already says learners will hear it; changing the taught rule is a course decision.
- kg-special-humble caveat on 資料を差し上げます: disagree. 差し上げる with a noun object (資料を差し上げます, お電話を差し上げます) is standard business keigo; the caution belongs to 〜てさしあげる, which the course already covers.
- kg-internal dialogue ご確認お願いします → ご確認をお願いいたします: taste. In an in-office spoken exchange with a 課長 the shorter form is natural, and the note says "many still write" the longer one, not that it is required.
- kg-mistakes relabel 拝見させていただく as 過剰敬語: disagree. It fits the note's own definition (two humble forms on one verb) and is the standard 二重敬語 example in business-manners training.
- yk-regional Kyoto きいひん / しいひん: new topic; the page only says the cities differ, which is enough at this level.
- yk-hakase 年寄りの博士 → 年を取った博士 / 老いた博士: new vocabulary (年寄り is a unit word); the sentence is grammatical.
- go-classic 0833 す "from スリー" → "a bent 3": taste; sources disagree and the current account is a common one.
- go-make text 2960 split into 29 and 60: taste; the text works as written and it is a reading text.
- go-math / roots-pi second sense of 人並みにおごれや: taste; the gloss of a mnemonic is fine as is.
- REVIEW.md owner items (0120 and 0570, いい○○の日, まる for 0, shortened 九九 readings): needs owner.
- starter 携帯電話 → スマホ: needs owner; a new form needs its own dictionary resolution and picture check.
- starter 子供 → 子ども: taste.
- starter ご飯 also means "meal": taste; a teacher note, the gloss is right for the picture.
- starter 家 also うち: needs owner; a later teaching point, not a change to this row.
- starter 葉っぱ topic label: needs owner; the topic labels live outside this file.
- starter dictionary-side glosses (肉, 電話, シャツ, 足, 鼠): needs owner; dictionary pack, not this file.
- starter kana for kanji-only rows (鼠, 蝶, 虎, 蛇, 箸, 椅子, 鍵, 眼鏡): needs owner; the card already shows kana until late stages.

Checks: TestSpecialCoursesRealFill PASS (all subtests, ja-keigo, ja-yakuwarigo, ja-goroawase included); go test ./internal/courses -run 'TestBundled|TestSpecial' ok; go test ./internal/starter ok. All three edited JSON files parse; diffs against copies taken before the edits show only the 6 lines above changed. ja-keigo course.json was not changed.
