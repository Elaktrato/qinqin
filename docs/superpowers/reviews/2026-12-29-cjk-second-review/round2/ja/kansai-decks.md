# ja/course-ja-kansai.md and ja/decks-ja.md round 2
Reviewer: native Japanese teacher from Kyoto (has also lived in Osaka and Kobe) who teaches Kansai speech; did not write round 1.

## Round-1 fixes checked
- ja-kansai ks-verbs note `toku` page 1, `食べてもた (oops, I ate it)`: correct. 食べてもた = 食べてしまった, with no "all" in it; the example with 全部 still carries "all". Kept.
- ja-kansai ks-verbs check `食べてもた means…`, answer `I ate it, oops (食べてしまった)`: correct. The wrong answers ("I'll eat it later", "I didn't eat") stay clearly wrong. Kept.
- ja-kansai ks-hen note `hen` page 1, `…which, unlike 行けへん, can only mean "can't"`: correct. It points back at the 行けへん ambiguity the same note just raised. Kept.
- ja-decks kyoto note.en, `most of them marked by JMdict as Kyoto dialect`: correct. 11 of 14 entries are kyb; はんなり, おはようお帰り and 芸子 are ksb. Kept.
- ja-decks kyoto note.de, `die meisten von JMdict als Kyōto-Dialekt gekennzeichnet`: correct and grammatical. Kept.
- No round-1 fix was wrong. Nothing reverted.

## Applied
- ja-kansai/course.json ks-words note page 1: `えらい混んでる (it's terribly crowded).` → `… It also means "tiring, hard" (= しんどい): 今日はえらかったわ (today was exhausting).` Learners hear this sense every day in Kansai, and it is easy to mistake for "great". JMdict 1155780 has the sense (tiring; tough; hard), so the card still matches its entry. The note is not a reading text.
- ja-kansai/course.json ks-words word えらい meaning: `awfully, very; great` → `awfully, very; tiring (= しんどい); great`. This is the same sense, on the course's own card. The JMdict gloss is unchanged.
- ja-kansai/course.json ks-haru note page 2: `some speakers use it for almost everyone outside the family, even when speaking of children` → `some speakers use it for almost everyone, their own family included, and even for children and animals`. The old line contradicted page 2's own statement that Kansai speakers use はる for their own family. Family, children and animals (うちの猫、寝てはるわ) are true for Kyoto. I left out the weather (雨が降ってはる): it is real, but too marginal for a note at this level.
- ja-kansai/course.json ks-hen note page 2 (part of the suggestion): `where Osaka says 見えへん and いてへん` → `where Osaka says 見えへん (which can also be the negative of 見える, "can't see"; context tells) and いてへん`. This is a real source of confusion, and it matches the note's own 行けへん warning. I did not add the extra forms 見いへん / 見やへん: they are new forms, which need the owner.
- ja-kansai/REVIEW.md "Left for the owner", ないで / んと line: added 〜なあかん, and the remark that the ks-because text already uses 寝なあかん, which only its translation explains. This records the round-1 suggestion for the owner. The course itself is unchanged: a note on a new form needs the owner.
- ja-decks/decks.json kansai 75: form `げら` → `ゲラ`. ゲラ is the usual written form. REVIEW.md already lists it as ゲラ, and JMdict 2839674 has ゲラ as a reading, so the card is still valid.
- ja-decks/decks.json kansai 95: form `１回生` → `一回生`. A full-width digit looks odd on a card, and REVIEW.md lists the word as 一回生, which is a written form of JMdict 2265300. The reading いっかいせい is unchanged.
- ja-decks/decks.json kansai note.de: `なんぼ, おおきに, ええ und めっちゃ stehen im Kansai-ben-Kurs.` → `… und めっちゃ, deren erste Wörterbuchbedeutung hochsprachlich ist, stehen im Kansai-ben-Kurs.` German readers now get the same reason as the en note.

## Skipped
- ks-haru page 1, reorder the stems so Osaka reads "mostly 行きはる, also 行かはる": taste. The note gives both stems and ends with "Osaka leans toward 行きはる, Kyoto toward 行かはる". Osaka speakers also say 帰らはる, as the course's own Osaka bakery text does (帰らはりました), so listing the ない-stem first is not misleading.
- ks-friends build `せやな、冗談やんな。` → うそやろ、冗談やんな？: taste. Agreeing and then checking (せやな、冗談やんな) is natural enough in Kansai, and the change would swap a tile.
- ks-because, a one-line note on 〜なあかん / 〜んとあかん: needs owner. It is a new form, and REVIEW.md already leaves the ないで / んと forms to the owner. The translation explains the line. I flagged it in REVIEW.md (see Applied).
- ks-kyoto text, 言わしまへん as a Kyoto alternative: taste / needs owner. よう言いまへん is natural Kyoto speech. 言わしまへん would belong in a later Kyoto course.
- decks kansai 59 とこらへん → そこらへん etc.: disagree. 〜のとこらへん (駅のとこらへんで待っといて) is everyday Kansai speech, and JMdict tags とこらへん ksb. Swapping the entry would change the deck's contents and needs the owner.
- decks kansai 67 おぼこい gloss: needs owner. The gloss is in JMdict, another pack.
- decks titles and notes in more interface languages: needs owner. It is a new feature.

Checks: `go test ./internal/courses ./internal/deckpacks -count=1 -run 'TestBundled|TestSpecial|.'` passed. `TestSpecialCoursesRealFill` passed for all courses, ja-kansai included, against /tmp/cjkseed/qinqin.db. Both JSON files are valid, and no ids or keys changed. No new vocabulary went into any reading text.
