# plugins/data/ja-kansai/course.json (Kansai-ben special course) second review
Reviewer: native Japanese teacher from Osaka (has also lived in Kyoto and Kobe) who teaches Kansai-ben to foreign residents
Items read: 3 sections, 10 units, 10 reading texts, 19 notes (37 pages, about 120 examples), 32 quick checks, 66 build sentences, 131 words

## Fixed (applied)
- ks-verbs / note `toku`, page 1: `食べてもた (I ate it all, oops)` → `食べてもた (oops, I ate it)`. 食べてもた (= 食べてしまった) does not mean "all". Only the example sentence with 全部 does.
- ks-verbs / note `toku`, check `食べてもた means…`, answer: `I (accidentally) ate it all (食べてしまった)` → `I ate it, oops (食べてしまった)`. Same reason: "all" is not in 食べてもた. The wrong answers are still clearly wrong.
- ks-hen / note `hen`, page 1: `…食べれへん (can't eat), which keeps it apart from plain 行かへん.` → `…which, unlike 行けへん, can only mean "can't".` The old wording was misleading. The form that can be confused is the Osaka 行けへん ("don't go" or "can't go"). Plain 行かへん is never confused with "can't".

Checks: `TestBundled|TestSpecial` passed before and after the edits. The seeded real fill (`TestSpecialCoursesRealFill/ja-kansai`) passed before and after. No new vocabulary was added.

## Suggestions (not applied)
- ks-words: the word card and the note for **えらい** give "awfully, very; great". They leave out the common Kansai sense "tiring, hard" (= しんどい, as in 今日はえらかったわ). Learners will hear it every day. The unit's text uses えらい as an intensifier (えらいしんどかったやろ), which the card covers, so I did not change it.
- ks-haru, note page 1: the note first says う-verbs take the ない-stem, "in Osaka also the ます-stem", and then says "Osaka leans toward 行きはる". The facts are right, but the order makes the ない-stem look like the Osaka default. It could say "Kyoto: 行かはる; Osaka mostly 行きはる, also 行かはる".
- ks-haru, note page 2: the note says many speakers use はる for their own family. The Kyoto paragraph then says "almost everyone outside the family". Kyoto speakers in fact use it for family members, children, animals and even the weather (雨が降ってはる). It could say "almost everyone and everything, even children, animals or the rain".
- ks-hen: the Osaka negative of 見る is given only as 見えへん. In Osaka you equally hear 見いへん and 見やへん, and 見えへん is also the ordinary negative of 見える. A short note would help learners.
- ks-friends, build `せやな、冗談やんな。` ("Right, you're joking, aren't you?"): this is grammatical, but せやな followed by a request for confirmation is a little odd. うそやろ、冗談やんな？ would be more natural. It is taste, so I did not change it.
- ks-because text: 寝なあかん uses the 〜な(あかん) obligation form, which the course never teaches (REVIEW.md already lists ないで / んと / 〜せな as left out). The translation makes it clear, but a one-line note on 〜なあかん / 〜んとあかん would help.
- ks-kyoto text: the hostess's よう言いまへん is fine. A Kyoto speaker might also say 言わしまへん, which could go into a later Kyoto course.

## Needs the same fix elsewhere
- None found. The course's lines do not appear in other files I was given.
