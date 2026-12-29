# ko-course (plugins/data/ko-course/course.json) second review
Reviewer: a native Korean teacher from Seoul who designs a school's first-year curriculum (Hangul, TOPIK I to early TOPIK II) and its graded readers, and also speaks German.
Items read: 59 units (start section 9 units with 11 notes, their pages, examples, readings and checks; beginner 20 units and intermediate 30 units, 50 reading texts with their English and German translations, titles and grammar lists).

## Fixed (applied)
- None. I found no red-pen error. Every pronunciation in Hangul is right by 표준 발음법 (linking, nasalisation, liquidisation, tensing, aspiration, palatalisation, the double finals, ㅖ/ㅢ). The texts are grammatical and natural, the honorifics are consistent, the spacing is correct (그다음, 새집, 어린아이, 도와주다, -아 주다/보다/두다/놓다/버리다 written apart, numbers and counters), and the English and German say what the Korean says. In every check the right answer is right and each wrong answer is really wrong. course.json is unchanged.

## Suggestions (not applied)
- ko-start-sound-changes, linking page: "ㄴ next to ㄹ becomes ㄹ" leaves out that some Sino-Korean compounds go the other way (의견란 [의견난], 생산량 [생산냥]). "usually" or a short note would keep it from reading as "always". It is fine for a first lesson.
- ko-start-sound-changes, tense-h page: "A final ㄷ or ㅌ before 이 becomes ㅈ or ㅊ" holds only when 이 is a particle or a suffix (같이, 해돋이, 밭이), not inside a compound (밭이랑 [반니랑]). This is optional at this level.
- ko-b-day (German): „Spätabends ruhe ich mich … aus. Und ich gehe früh schlafen.“ sits a little oddly ("late in the evening" and then "early to bed"). „Abends“ is already taken by 저녁에. „Nachts“ or „Danach ruhe ich mich … aus“ might read more smoothly. This is taste.
- ko-b-shopping 깎아 주세요 and ko-b-likes/ko-b-trip/ko-b-weather (매운, 큰, 아름다워요) use -아 주다, adnominal and ㅂ-irregular forms as chunks before their level-3 lessons. Earlier rounds already noted this and it is acceptable as set phrases. A one-line gloss would help if the course ever gets per-unit glosses.
- ko-i-parttime 이번 달 월급으로: for part-time pay Koreans more often say 알바비 or 이번 달 받은 돈. 월급 is not wrong.
- ko-i-things-happen, the sign 오늘 빵이 다 팔렸습니다: a real shop sign would more likely say 오늘 준비한 빵이 모두 판매되었습니다 or 금일 품절. The current line is fine for the passive lesson.
- Carried over from REVIEW.md and still open: ko-i-goodbye 꼭 연락할 거예요 → 연락할게요 once a -(으)ㄹ게요 lesson exists; ko-b-now 내일 제가 전화하겠어요 (a promise to a friend is more naturally 전화할게요).

## Needs the same fix elsewhere
- None from this file. The ko-grammar usage notes listed under "Still to do (ko-grammar)" in REVIEW.md (-(으)ㅂ시다 not used to elders, -겠어요 vs -(으)ㄹ게요, -시- for teachers and parents) still hold and belong to the ko-grammar / ko-grammar-de packs.

## Checks
- `go test ./internal/courses -count=1`: ok.
- Real fill (`QINQIN_COURSE_DB=/tmp/koseed-course/qinqin.db go test ./internal/courses -run RealFill`), seeded with `--languages ko`: ko-course PASS (11,094 candidates, 11,094 placed, 8,816 by topic, 0 unplaced), ko-travel and ko-culture PASS. The other languages' subtests fail because the DB holds only Korean; that is expected and not caused by this review. There were no edits, so before and after are the same.
