# Korean course: review notes (#209, K16)

`course.json` (a start section "Before the words" of 9 units, a beginner section of 20 units and an intermediate
section of 30 units, 50 reading texts with English and German translations) was written for qinqin by an AI model.
The author checked it in two passes acting as Korean teachers, and **it was reviewed by agents acting as native-speaker
teachers (a Seoul teacher of Korean and a German teacher of Korean, independent agents given only the course content),
not yet by a person** (independent rounds 1 to 3 below). The manifest's attribution and notice say so. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Skeleton.** The beginner section holds `ko-grammar` levels 1 and 2 and the intermediate section levels 3 and 4,
   every lesson once (`ko-levels` has two learner levels, the grammar four). The start section has no grammar points:
   its script lessons open the Hangul trainer (the basic vowels, the basic consonants, the aspirated and tense
   consonants, the compound vowels, syllable blocks, final consonants and the double finals).
2. **Fill.** On a scratch server seeded with the Korean release packs (`ko-words`, `krdict-en`, `ko-levels`,
   `ko-frequency`, `ko-words-wiktionary`, `enwiktionary-ko-en`), the bundled `ko-lemma`, `ko-grammar`, `ko-grammar-de`
   and the Korean topic labels, the fill places all 10,288 words (8,285 by topic): 113–114 words a unit in the
   beginner section, 267 in the intermediate section, none unplaced. The beginner topics are each given to one unit
   only, and the second unit has none: a topic shared by several units sends its most frequent words to the emptiest
   unit, so 학교, 하다 or 좋다 arrived only in the last units in the first drafts. With the topics as they are, the
   most frequent words without a beginner topic (것, 있다, 하다, 저, 이름 …) fill the first units.
3. **Texts.** One text per unit, checked with `TestBundledCoursesRealFill` (`QINQIN_COURSE_DB`): at most four new
   words a text; after independent round 2, 16 texts have none, 22 one, 6 two, 4 three and 2 four. Names (마크, 민지, 지수, 수진, 민호, 지영)
   and place names (한국, 부산, 서울, 제주도, 설악산), which the level list does not hold, count as new words, so the
   texts use few.
4. **Review passes.** No independent subagent could be started in the writing session, so the author did the two
   passes itself, each from a written persona brief (prompts and answers kept with the project's Korean plan files,
   `korean/k16/`):

| Pass | Role | Findings | Blocking left |
| ---- | ---- | -------- | ------------- |
| 1 | a Seoul teacher of Korean to adult beginners | 10 should, 2 nit, the pronunciations and grammar coverage checked | 0 |
| 2 | a German teacher of Korean, for the German | 5 should, 2 nit | 0 |

   Applied: no repeated or unnatural phrasing (빵도 있어요. 아주 맛있어요.; 한국 사람들은 … 아주 좋아해요; 앞에도 있고 뒤에도
   있어요), a first-day speech that does not claim the work is easy, a winter sentence with a real contrast, the
   ㅅ-irregular text rewritten with 짓다 and 낫다 (붓다 and 젓다 reach the fill only later), 늦지 마! between friends,
   물가가 높다, 새 빵집이 생겼어요; in German, sound comparisons a German speaker can use (o in „Ofen“, u in „gut“, French
   k p t for the tense consonants), „Spätabends“ before going to bed, and du among friends and family, Sie with
   strangers, at work and at the doctor's (independent round 1 made the rule explicit in a note: du also between
   acquaintances and colleagues of a similar age who speak 해요체 with each other).

## Independent round 1 (2026-12-23)

A Seoul teacher and a German teacher of Korean, independent agents given only the course content (`course-content.md`,
kept with the project's Korean plan files, `korean/k16/`, with both answers as `review-ind1-seoul.md` and
`review-ind1-german.md`).

| Reviewer | Findings | Blocking | Minor | Verdict |
| -------- | -------- | -------- | ----- | ------- |
| a Seoul teacher of Korean | 27 | 4 | 23 | not ready: fix the four blocking items, then ready |
| a German teacher of Korean (the German, the notes, some Korean) | 33 | 5 | 28 | German good to very good; fix the five blocking items |

All nine blocking findings were applied. Where both reviewers flagged the same place, one fix serves both.

- **Korean (blocking).** ko-b-work: Thomas honours his listeners, 여러분 모두 친절하십니다 (-시- as a set form, like
  안녕하십니까 in the same speech; the lesson comes in ko-b-grandparents). ko-i-cooking: 말로는 without a quotative ending
  was ungrammatical; now 엄마가 그러는데 … 감기도 빨리 나아요, which keeps the unit's ㅅ-irregular 나아요 (그러는데 as a set
  phrase, "Mum says"; -대요 would have been a level-4 form). ko-i-way-home: the model -다가 sentence had two subjects;
  now 걸어가다가 비를 만났어요, and the third -다가 ("lost track of time while talking") became 이야기를 나눴는데 시간 가는 줄
  몰랐어요. ko-i-errands: rewritten so the time logic holds (tomorrow, 은행 일이 끝나는 대로, only the morning free).
- **German (blocking).** The w vowels explained for German readers (a gliding u, „ua“, „uä“, not w = [v]); a note in
  English and German on how the course renders 해요체 (Sie with strangers, in shops and at the doctor's; du between
  acquaintances and colleagues of a similar age who speak 해요체 with each other; 반말 more familiar than du), which the
  German translations already followed; 안녕히 가세요 / 계세요 glossed „Gehen / Bleiben Sie in Frieden“; 만나서 반가워요
  „Schön, Sie kennenzulernen“ (also Seoul minor 7); ko-b-health „müssen Sie sich … ausruhen“ for -아야 하다.
- **Minor, applied.** Both standard pronunciations named where the bracket shows the spoken one (시계, ㅢ, the welcome
  note); double finals that behave differently before an ending (많다 만타, 읽고 일꼬, 밟다 밥따); ko-b-plans 아직 잘
  모르겠어요 and a -(으)ㅂ시다 line (먹읍시다), so the listed grammar appears; ko-b-transport 아침부터 저녁까지 (부터 was
  listed but missing; clock times reach the fill late, so no hours); ko-b-grandparents both grandparents live there and
  a plain 에게 (강아지에게 밥을 줬어요); ko-b-health 쉬셔야 해요 and 열이 있으니까 (no repeated 감기); ko-b-now 와서 같이
  놀아요 / „Komm doch vorbei!“; ko-i-walk 길을 가르쳐 줘요; ko-i-free-time 시간을 내다; ko-i-friends 늦지 말고 일찍 와라
  (the listed -아라); ko-i-changes "got used to eating spicy food", „In letzter Zeit“; ko-i-late 퇴근 시간 and 지하철은
  막히지 않기 때문에; ko-i-holiday 고속도로가 많이 막혀요; ko-i-museum 찍으셔도 돼요 and 비가 오는데 정원에 나가도 돼요?;
  ko-i-messages 쉬라고 하셨어요 (the team leader keeps her -시-; -대요 stays in 못 온대요); ko-i-guessing 어린아이가 있나
  봐요; ko-i-after-work told the next day (어제는, 아침에 먹을 우유); ko-i-mistakes 휴대폰도 집에 두고 와 버렸어요 (keeps
  -아 버리다). In German: the tense consonants compared with „Spiel“ and „Stein“, ㅐ/ㅔ as the e in „Bett“, „hörbar
  geöffnet“, „Doppelschlusskonsonanten aus zwei verschiedenen Buchstaben“, „behandelt“, „Erste Wendungen“, 아니에요 as
  the answer to thanks (also in English, with an example), „vertrage ich nicht so gut“, „Oberstufe“ / „Schulzeit“,
  „jeden Morgen früh“, „Medikament“, „Hobbys und Fähigkeiten“, Mama throughout ko-i-cooking, „hinausgefahren … Angst“,
  „wenig Zeit“, „in ein Kunstmuseum“, „frisch reingekommen“, „Reisküchlein“ and „Tteok“, 편의점 as „Convenience-Store“
  everywhere, „Vom Lohn dieses Monats“, „Nachdem wir Fleisch gegessen hatten“, the -더라고요 nuance in ko-i-jeju, „mal
  früher“, „badet“, the third „nämlich“ for -거든요.
- **Not taken.** Seoul 8 (ko-b-family 선생님이세요, 의사세요): -시- is taught only in ko-b-grandparents, and the plain
  form is acceptable in a learner's description of their own family; the -시- lesson covers honouring parents. Seoul 9
  (매운, 매워요 as vocabulary chunks): a course has no per-unit vocabulary list; 맵다 is among the unit's words, and the
  reading lesson shows the forms. Seoul 25 (제 동생 as "brother"): the reviewer accepts it as intended; 동생 has no
  gender and the translations choose one. The grammar-note parts of Seoul 10, 14 and 17 (warnings about -(으)ㅂ시다 to
  elders, -(으)ㄹ게요 as the everyday promise, -아라 to close friends only) belong to the `ko-grammar` lessons, not to
  the course, and are left for a `ko-grammar` review. German 28 (-느라고 in ko-i-way-home) gave way to the Seoul fix
  (-는데), as -느라고 is a level-4 form taught later.

## Independent round 2 (2026-12-23)

Fresh agents, again a Seoul teacher and a German teacher of Korean, given only the content after round 1
(`review-ind2-seoul.md` and `review-ind2-german.md` with the project's Korean plan files, `korean/k16/`).

| Reviewer | Findings | Blocking | Minor | Verdict |
| -------- | -------- | -------- | ----- | ------- |
| a Seoul teacher of Korean | 14 | 1 | 13 | not ready until the blocking item is fixed, then ready |
| a German teacher of Korean (the German, one Korean point) | 13 | 0 | 13 | ship |

- **Blocking, applied.** ko-i-way-home: 우산을 사다가 (momentary, and also read as "buy and then") is now 우산을
  고르다가 옛날 친구를 만났어요, "While I was choosing an umbrella", „Beim Aussuchen eines Schirms“.
- **Minor, applied (Korean).** The ㅢ note (Seoul 2 with German 2): after a consonant ㅣ is the only standard
  pronunciation (희망 히망); both are standard only for ㅢ in the middle of a word (회의) and the particle 의, in English
  and German (the 시계 note already says both are standard for ㅖ). ㅅ before ㅣ sounds close to sh (시), „fast wie
  sch“. ko-b-work: 그렇지만 여러분이 모두 친절하셔서 걱정하지 않습니다 instead of telling the colleagues what they are like
  (-셔서 as a set form, like 안녕하십니까). ko-i-cooking: 이 국을 먹으면 감기도 빨리 나아요. 엄마가 늘 그렇게 말해요 (no
  그러는데 that calls for a reported ending). ko-i-moving 할머니를 새집에 모셔서; ko-i-museum 플래시는 사용하시면 안 돼요;
  ko-i-holiday 어른들이 차례를 지내시는 동안; ko-i-guessing: the old resident takes fruit (과일을 가지고, „mit etwas Obst“),
  as 이사떡 comes from the household that moves in.
- **Minor, applied (German).** „Nach einem Konsonanten spricht man es wie ㅣ“; „Doppelschlusskonsonanten“; 앞
  „Vorderseite; vorn“; the nasals „die an derselben Stelle im Mund gebildet werden“; „Videospiele“; „eine warme
  Nudelsuppe“; „Nächste Woche werde ich viel zu tun haben und beschäftigt sein“; „Es tut mir wirklich leid“;
  „U-Bahn-Fahrpreise“; „gute Vorsätze fassen“; „Es ist ja das letzte Mal – wie wäre es mit Samgyeopsal?“; „die ich
  als Kind so oft gegessen habe“.
- **Kept, with a note.** Seoul 14 (ko-i-goodbye 꼭 연락할 거예요 → 연락할게요): -(으)ㄹ게요 has no lesson of its own in
  `ko-grammar` (the l2-geoyeyo note calls it "a later lesson"), so the text keeps -(으)ㄹ 거예요; change it once a
  -(으)ㄹ게요 lesson exists.
- **Not taken.** Seoul 5 (adnominal and ㅂ-irregular forms such as 매운 음식, 큰 건물, 매워요 before their lessons, as
  glossed chunks): a course unit has no per-unit vocabulary list or gloss field, so there is no place for a short gloss
  (as for round 1 Seoul 9). Seoul 12's optional part (children joining the bows at 차례) was left out: the sentence
  models -는 동안, and the honorific fix was taken. Seoul 4, 7 and 8 concern `ko-grammar` lesson notes (below).

## Independent round 3 (2026-12-23)

A Seoul teacher, a fresh independent agent given only the content after round 2 (`review-ind3-seoul.md` with the
project's Korean plan files, `korean/k16/`): 0 blocking, 1 minor, ready.

- **Kept, with a note.** ko-b-plans 저녁도 같이 먹읍시다: between two acquaintances who speak 해요체 the reviewer would
  say 같이 먹어요. The text keeps 먹읍시다 because -(으)ㅂ시다 is the unit's grammar point (l2-eupsida); the usage note
  goes to the `ko-grammar` lesson (below).

## Still to do

- **Word forms the lookup does not take apart yet** (`ko-lemma`), seen in the texts: 아니에요 (아니다), -기로
  (운동하기로), -느라고 (쓰느라고), -(으)ㄹ 뿐만 아니라 (아니라), -(으)ㄹ 테니까 (테니까) and -았/었으면. The reading lesson
  shows such a form as an unknown word; the texts keep them because the grammar lessons teach them.

## Still to do (ko-grammar)

From independent round 2 (Seoul teacher); the course text stays as it is because it models the lesson's form:

- **l1 notes (Seoul 4).** ko-b-school 선생님은 한국어를 가르쳐요 and ko-b-family 아버지는 선생님이에요: say in a level-1
  note that -시- is added for teachers and parents later (l2-honorific-si), or teach 가르치세요 as a chunk.
- **l2-eupsida (Seoul 7).** ko-b-plans 저녁도 같이 먹읍시다: warn that -(으)ㅂ시다 is not used to elders or superiors,
  and that friends say 먹어요.
- **l2-eupsida usage (independent round 3).** -(으)ㅂ시다 is used to equals or juniors, or to a group, and never to
  elders or superiors; with elders use -(으)시지요 or a 해요체 suggestion (같이 먹어요).
- **l2-gesseoyo (Seoul 8).** ko-b-now 내일 제가 전화하겠어요: say that a promise to a friend is usually -(으)ㄹ게요, and
  that -겠어요 / -겠습니다 sounds more formal.

## Known limits

- The intermediate section has 267 words a unit: the dictionary's intermediate level has about 8,000 words, and every
  one of them gets a unit.
- 한국, 한국어 and the place names are not in the level list, so each text that uses them spends a new word on them.
- Times of day and some native numbers (시, 일곱, 여덟) reach the fill late; the beginner texts avoid clock times.

## Second teacher review (2026-12-29)

A fresh round of agents acting as native-speaker teachers (one per file, not the earlier reviewers) read every item
again, as part of a second review of all Chinese, Japanese and Korean content. They fixed only clear errors (wrong
answers that were also right, false "always/never" claims, wrong readings or translations, wrong facts) and left
matters of taste and larger changes as suggestions for the owner: 0 fixes applied, 7 suggestions not applied.
Every change and suggestion is listed in [`ko/course-ko-course.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ko/course-ko-course.md). Still not reviewed by a person.
