# ko/course-ko-course, ko/course-ko-culture, ko/course-ko-travel, ko/decks-starter-ko round 2
Reviewer: Native Korean teacher from Gwangju who designs adult course materials (general, culture, travel) and speaks German.

## Applied
- plugins/data/ko-course/course.json ko-start-sound-changes, linking page body: "ㄴ next to ㄹ becomes ㄹ" → "ㄴ next to ㄹ usually becomes ㄹ"; de "ㄴ neben ㄹ wird zu ㄹ" → "ㄴ neben ㄹ wird meist zu ㄹ". The rule had read as "always"; 의견란 [의견난] and 생산량 [생산냥] go the other way.
- plugins/data/ko-course/course.json ko-start-sound-changes, tense/ㅎ/같이 page body: "A final ㄷ or ㅌ before 이 becomes ㅈ or ㅊ" → "A final ㄷ or ㅌ before an ending or particle 이 becomes ㅈ or ㅊ"; de "vor 이" → "vor der Endung oder Partikel 이". This makes the rule accurate (밭이랑 [반니랑] does not change) without new examples.
- plugins/data/ko-culture/course.json cu-greetings, age page (en/de): "everyone gets a year older on 1 January" → "... on 1 January (in the past at Seollal)"; de "am 1. Januar (früher an Seollal)". The cu-year text says people grow a year older eating 떡국 at Seollal, so the bare "1 January" contradicted it inside the same course.
- plugins/data/ko-culture/course.json cu-year, second-half page (en/de): "The three hottest days of summer, the 복날" → "The 복날, three days in the hottest weeks of summer"; de "Die drei heißesten Tage des Sommers, die 복날" → "Die 복날, drei Tage in den heißesten Wochen des Sommers". 초복/중복/말복 are calendar days, not measured hottest days. The reading text (제일 더운 복날) is left as it is, because that is the everyday way of saying it.
- plugins/data/ko-culture/course.json cu-work text: "그날 동생에게 찹쌀떡을 사 줄 생각이다." → "그 전에 동생에게 찹쌀떡을 사 줄 생각이다."; en "I plan to buy her some chapssaltteok that day." → "Before then I plan to buy her some chapssaltteok."; de "An dem Tag will ich ihr Chapssaltteok kaufen." → "Vorher will ich ihr Chapssaltteok kaufen." The unit's own page says the sweets are given before the exam. No new vocabulary: 그 and 전에 are already taught (-기 전에 in cu-table). Real fill still passes.
- plugins/data/ko-travel/course.json tr-tickets, taxi check, wrong answer: "서울역부터 가 주세요." → "서울역에서 가 주세요." (en and de). -부터 can mean "Seoul station first", which a learner could defend. -에서 ("from") is clearly wrong for the destination.
- plugins/data/ko-travel/course.json tr-health, example: "보험 서류로 영수증하고 진료비 세부 내역서 주세요." → "보험 청구용으로 영수증하고 진료비 세부 내역서 주세요." "보험 서류로" is unnatural; 보험 청구용 is what is said at a clinic desk. The translations already say "for my insurance" and stay as they are. 청구용 is a new word, but only in a page example, not in a reading text.
- plugins/data/ko-decks/decks.json false-friends note: added en "핫도그 is usually a corn dog." and de "핫도그 ist meist ein Corn Dog (Wurst im Teig am Stiel)." The card shows "hot dog", so the reason it is a false friend was not visible. The notes are now within the 600-byte cap (en about 490, de about 580).

## Skipped
- ko-b-day German "Spätabends … früh schlafen": taste. The mismatch is small, and "Nachts"/"Danach" are no clearly better choice for 밤에는.
- Chunks before their level (깎아 주세요, 매운, 큰, 아름다워요): needs owner. It needs per-unit glosses, which the course format does not have. The chunks are fine as set phrases.
- ko-i-parttime 월급 → 알바비: taste. 월급 is not wrong, and 알바비 would add new vocabulary to the reading text.
- ko-i-things-happen sign 빵이 다 팔렸습니다: disagree. It is natural on a handwritten shop sign and fits the passive lesson. 판매되었습니다/품절 would bring in new vocabulary.
- ko-i-goodbye 연락할 거예요 → 연락할게요: needs owner. There is no -(으)ㄹ게요 lesson in ko-grammar yet.
- ko-b-now 전화하겠어요 → 전화할게요: needs owner. The unit teaches -겠어요 (l2-gesseoyo), and -(으)ㄹ게요 is not taught. 제가 …하겠어요 is acceptable as a stated intention.
- cu-greetings reported speech 배우신대요: disagree. It is acceptable and shows the unit's honorifics.
- Funerals, 차례/제사 today, 선배/후배, military service: needs owner (new topics).
- tr-airport 일 층 → 1층: taste. It is not ambiguous.
- tr-smalltalk auntie's mixed honorifics (부산에는 왜 가요?): taste. Mixing like this is natural speech from an older woman to a young visitor.
- Re-dating facts (tax-refund minimum, Gyeongbokgung fee and closing day, taxi surcharge, map apps), K-ETA/e-Arrival: needs owner. These need regular fact-checking and a new topic.
- starter-ko 듣다 "to listen" vs "hören": taste. Both are correct meanings.
- 실례하다 / 수고하다 card meanings: needs owner. They are set in server/tools/koreanpacks/overrides.tsv, which needs a pack rebuild. The survival note is at 569/593 of 600 bytes, so it has no room for a line.
- 부인 "(someone else's) wife": needs owner. It needs an override in overrides.tsv, and the family note's German is at 588/600 bytes, so a sentence does not fit without rewriting the note.
- 배고프다/배부르다 level: nothing to change (only noted as fine).

## Checks
- `go test ./internal/courses -run 'TestBundled|TestSpecial'`: ok.
- Real fill with /tmp/cjkseed/qinqin.db: ko-course, ko-travel and ko-culture PASS. Other languages' bundled subtests (ja-course and the non-CJK ones) fail; none of their files were touched.
- `go test ./internal/starter ./internal/deckpacks`: ok.
