# Korean topic labels: how they were made, how they were reviewed, and the review still to come (#209, plan K13)

`server/internal/topics/labels/ko.json` gives the 11,613 beginner and intermediate entries of `ko-words` their topics
(the 49 themes of `docs/contracts/topics/topics.json`), so a Korean course can fill its units by theme. Built by
`node scripts/build-topic-labels.mjs` from the batches in this folder and the two tables beside it; the agent step is
`scripts/topic-agents.mjs` (`plan ko` / `run ko <stage>` with `--ko <dir>`, a directory with the unpacked `ko-words` and
`krdict-en` packs). **CC BY-SA 2.0 KR**, the licence of the Basic Korean Dictionary they are adapted from
(`scripts/topics/NOTICE.md`, `LICENSING.md`).

**Suggested labels, checked in samples by agents acting as Korean teachers, not yet by a person.** Every label has review state
`suggested` (confidence 0.40, `by: ["ko-labeller"]`) and the file says `humanReviewed: false`. The project's rule for
topic labels is two teacher agents and an adjudicator; that full review has not been run on these labels. Two sample
reviews by independent agents acting as Korean teachers have (rounds 1 and 2, below); they changed the tables and many
labels, but approved none, so no label is `confirmed`.

## The words

- The entries of `ko-words` (the Basic Korean Dictionary, 한국어기초사전, NIKL, export of 2026-06-19) whose own learner
  level (`attrs.level`) is beginner (2,545) or intermediate (9,068), in level then dictionary order, each keyed by its
  entry key (`krdict:<id>`, `krdict:<id>/<written>` for a phrase), the key the course fill passes to `TopicsForKey`.
  Homographs are separate entries and labelled apart (사과 the apple is food, 사과 the apology greetings).
- Labels are whole words: no sense rows and no reading.
- With `ko-levels` (Beginner and Intermediate, 10,292 rows) every row resolves to a labelled entry
  (`node scripts/topic-coverage.mjs --ko <dir>`: 100.0 % of both levels).

## How the topics were chosen

1. **The tables.** krdict gives 10,634 of the entries a semantic category (`attrs.category`, such as `식생활 > 과일`)
   and 29 more only a krdict topic (`attrs.topic`, a situation such as `음식 주문하기`). `../ko-categories.tsv` maps each
   of krdict's 144 categories (a row may be for one part of speech: an adverb of `개념 > 정도` is `function`, the
   category's other words `qualities`; or for the words it lists in `words`: the weekdays and months of `개념 > 시간`
   are `calendar, time`; a row naming the word wins over one for its part of speech, and that over the `*` row) and
   `../ko-krdict-topics.tsv` each of its 80 topics to topics of the list. A word with a category takes the
   category's topics; the krdict topic is used only for a word without one (it is given to fewer words, and loosely).
   A row with no topics gives its words none: the categories too mixed for one answer (`사회 활동`, `사회 생활 상태`,
   `삶의 상태`, most of `태도` and `순서`, the adverbs of `모양`) go to the labeller word by word. A category or topic
   the tables lack stops the build.
2. **The words the tables leave bare** (1,992: affixes, auxiliary verbs, phrases, some nouns and verbs with neither,
   and since round 1 the words of the mixed categories) were labelled by `ko-labeller` from the word, its part of
   speech and its `krdict-en` meanings, by the word's main everyday meaning; affixes, endings and auxiliaries are
   `function` unless their meaning belongs to a theme (남- people, -가 歌 arts).
3. **Overrides.** `ko-labeller` read every beginner word's table label and replaced those it found wrong, and since
   round 1 the intermediate words of the categories the review named; each override's note says what the tables
   give. krdict gives one category per entry, so a
   word with many senses can carry the category of a minor one: 듣다 "hear" has the weather's, 손가락 "finger"
   cooking tools', 고치다 "repair" treatment's. Common sources of overrides: verbs of motion (가다, 오다, 나가다:
   movement, not actions), days and months (calendar), seasons (weather and time), sports words krdict files under
   leisure (sports), greetings and thanks (greetings), and words whose category is a whole field (사회 활동, 태도).
4. Result (after round 2): 8,321 labels straight from the tables (1,680 beginner, read and kept; 6,641
   intermediate), 1,992 written by the labeller (241 beginner, 1,751 intermediate), 1,300 overrides (624 beginner, 676
   intermediate). After round 1 it was 8,316, 1,992 and 1,305; the first build had 9,890 from the tables (8,202 intermediate, not read one by one), 958 from the
   labeller and 765 overrides.

## Review round 1 (2026-12-23)

**Who:** one independent agent acting as a Korean teacher in Seoul, not one of the teacher agents of the full review
(nothing is written into the batches' `a`, `b`, `c`). It read a random sample of 300 labels (seed 20261223: 75
beginner, 225 intermediate) with their krdict category and topic, the `krdict-en` meanings and the source of each
label, and the two tables.

**Measured:** beginner labels about 5 % wrong (the labeller's answers, its overrides and the beginner table labels it
had read are fine as suggestions); intermediate table labels about 30 % wrong (95 % CI 24-37 %), most of them from
about ten table rows that take a whole field's topic for words that belong elsewhere: `사회 활동` gave `society` or
`actions` to 응원, 합의하다, 면접하다, 이벤트 …; `경제 행위` gave `shopping` to an investment; `순서` gave
`numbers, time` to 대체로 and 잇다; `태도` gave `character` to adverbs and verbs; `삶의 상태` gave `qualities` to life
events. Goal: intermediate error well under 15 %.

**What changed:**

- The table may name words (`words` column, a word row wins over the part of speech and `*`), and a row may give no
  topics (its words go to the labeller). Changed rows (see `../ko-categories.tsv`):
  - to the labeller: `사회 활동` (noun and verb), `사회 생활 상태`, `삶의 상태`; `태도` but for its adjectives
    (`character`); `순서` but for the ordinals (`numbers`) and before/after words (`time, numbers`); the adverbs of
    `모양`;
  - `경제 행위` is `money, business`, `shopping, money` for the buying and selling words, `money, actions` for
    빌리다, 빌려주다, 꾸다; `소통 수단` `communication` (`communication, technology` for devices and the web,
    `language` for 한자, 한문); `통신 행위` `communication` (`communication, technology` for 로그인, 접속, 입력, 충전,
    삭제, 전화, 통화 …, `language, communication` for translating, `shopping, communication` for 배송하다);
  - `개념 > 시간`: `calendar, time` for every weekday, month, date and year word, `time, calendar` for 오늘, 어제,
    내일, 모레 …, `festivals, calendar` for 축제일, 공휴일, 생일날, `family, festivals` for 돌, `weather, time` for the
    seasons; the words of the krdict topics 날짜/요일 표현하기 got `calendar` too (사흘, 이틀, 매년, 개월 …);
  - minor rows by word lists: shapes `colours, qualities`; emotional interjections `feelings, communication`, 아야
    and the sounds of the body `body`; `지역` split into `geography` (world regions, seas, the nation), `city`
    (streets, town and country) and `position` (구석, 데, 군데, 곳곳, 내부 …); `매체` `media`, software and storage
    `technology`; IT words of `과학 및 기술` `technology`; `온도` `qualities` (`weather, qualities` for 영상, 영하,
    따듯하다, 온도); 폐지 `society, law`; 전쟁, 입대, 공과금, 세금, 주의보; school, club, dating and work events of
    `사회 행사`; sports venues and lodging of `여가 시설`, sports, massage, 주량 and travel words of `여가 활동`,
    instruments and smoking things of `여가 도구`; one topic for each disaster; customers and landlords of
    `경제 행위 주체`; lodging (`travel`) and 이민 of `주거 행위`; animals and plants of `동식물 행위`.
- The labeller labelled the 926 words those rows now leave bare (412 of `사회 활동`, 166 of `사회 생활 상태`, 116 of
  `삶의 상태`, 114 of `태도`, 88 of `순서`, 30 of `모양`), each by its main everyday meaning; `society` stays only for
  public words (공공사업, 사회, 질서, 캠페인 …).
- Every sample word fix and missing topic of the review (응원, 다가가다, 마우스, 숙박, 입장, 낚시꾼, 수술비, 전자사전 …),
  고맙다, 반갑다, 사과하다, 덕분, 어서 with `greetings`, and the beginner weekdays and months without `calendar`
  (일요일, 금요일, 목요일, 일월, 구월, 칠월).
- Then the labeller read, word by word, the intermediate words still labelled by the tables in the categories the
  review named (`경제 행위`, `소통 수단`, `통신 행위`, `시간`, `모양`, `소리`, `지역`, `매체`, `과학 및 기술`, `대중 문화`,
  `온도`, `정치 및 행정 행위`, `사회 행사`, the three `여가` rows, `삶의 행위`, `신체 행위`, `태도`' adjectives,
  `재해`, `경제 행위 주체`, `주거 행위`) and overrode those whose category follows a minor sense or a field (about
  680: verbs of motion in `신체 행위` → `movement`, banking words → `money`, 농사 → `plants, work`, 부채 the fan →
  `home`, 지도 "guidance" → `school, communication`, 농어 the fish → `animals, food`, life events of `삶의 행위` →
  `family`, `health` …). In all 1,607 words were labelled by hand in this round.
- A read of 70 random intermediate labels still from the tables after these changes found about 6 wrong (9 %; the
  labeller's own check, not an independent measure); they were fixed. Round 2 is to measure it.

**Not taken:**

- Second topics the tables add loosely to whole categories (`city` beside every shop or venue, `people` beside job
  titles) were left where they are not wrong, only removed where a word was read anyway.
- The review's 입장 "admission" fix went to that entry (`hobbies, movement`); its homograph 입장 "standpoint" is
  `thinking`.
- Interjections keep `communication` beside `feelings` (the review asked for `feelings`; 악 alone got just that),
  since they are said to someone.
- No label is `confirmed`: the round was a sample, so every label stays `suggested` until the full review.

## Review round 2 (2026-12-23)

**Who:** a second independent agent acting as a Korean teacher in Seoul, again not one of the full review's teacher
agents (nothing written into `a`, `b`, `c`). It read a fresh random sample of 300 labels (seed 20261224: 66 beginner,
234 intermediate, drawn per level) with the same columns as round 1.

**Measured:** 273 right, 20 wrong, 7 missing a topic: **9.0 % off** overall (round 1: about 30 % of the intermediate
table labels). Beginner 1.5 %, intermediate 11.1 % (95 % CI 7.7-15.8 %; the intermediate labels still straight from
the tables 15.6 %); the labeller's own answers 1.7 %, its overrides 0 %. Verdict: shippable as suggestions once the
`삶 > 일상 행위` row is fixed.

**What changed** (`../ko-categories.tsv`; 179 labels differ from round 1's build, 170 of them intermediate):

- Blocking: `삶 > 일상 행위` gave `routine` to all its 165 words, and about 40 are not routine (메우다, 덮다, 찢다, 뚫다,
  깨지다, 꺼지다 …). Its default is now `actions`; `routine` only for a word list (자다, 잠, 낮잠, 늦잠, 기상, 취침,
  세수, 샤워, 양치, 목욕, 귀가, 외박, 습관, 일기장 …); `movement` for its motion verbs (이동하다, 드나들다, 지나치다,
  지나다니다; 올라타다 `movement, transport`); the words that leave routine by their main meaning, read against
  `krdict-en` and `ko-words`: 세일 `shopping`, 삭제 and 입력 `technology`, 열리다 (fruit) `plants`, 빚다
  `food, actions`, 꾸미다 `home, actions`, 몰다 `transport, actions`, 떠오르다 `movement, thinking`, 떠올리다
  `thinking`, 나타내다 `communication, actions`, 재활용 `nature, home`, 세차 `transport`, 소일 `hobbies, time`,
  청결 `qualities, health` …; the rest (마련하다, 분실하다, 가리다, 긋다, 꽂다, 지니다, 펼치다, 올려다보다 …) `actions`.
  19 beginner overrides that now equal the table (사용하다, 준비하다, 찾다, 하다 …) were dropped, and the notes of the
  others say what the table gives now.
- Minor rows, by word lists: `인간 > 능력` (출신 `people`, 학력 `school, people`, 체력 `body, health`, 인력 and 인재
  `work`, 경쟁력 `business`, 완벽, 우수, 특성, 부족 `qualities`, 이룩하다, 극복하다, 보완하다, 좌우하다
  `actions, thinking`; abilities keep `thinking, character`); `개념 > 정도` adverbs (`function` alone for modal,
  discourse and conjunctive adverbs: 아마, 혹시, 제발, 어차피, 아무튼, 어쨌든, 물론, 비록, 심지어, 반드시, 결코, 도저히,
  차마, 틀림없이, and the like 절대, 도무지, 좀처럼, 아무리, 적어도; `time` for 점차, 차차, 차츰, 점점, 서서히, 수시로,
  이내; degree adverbs keep `function, qualities`) and nouns (rates `numbers`: 사망률 `health, numbers`, 할인율
  `shopping, numbers`, 청취율 `media, numbers`, 증가율, 감소율, 비율, and 평균, 절반; by hand 영향, 강조, 과장, 생략,
  형성, 코스, 물론); `개념 > 위치 및 방향` verbs (`movement` for 접근하다, 흘러가다, 넘어가다, 멀어지다, 되돌아가다,
  직진하다, 우회전하다, 돌아서다, 끼어들다 …; 돌아보다 `actions, thinking`; 뒤집다, 낮추다, 어긋나다 `actions`;
  뒷길 `city`, 이외 `function`); `경제 상태` (`money, shopping` for 저렴하다, 값싸다, 싸구려, 반값, 가격대);
  `공공 기관` (`law, city` for 파출소, 서, 소방서, 검사대); `교통 이용 행위` (입국하다, 귀국하다 `travel, movement`;
  이르다, 헤매다 `movement`); `신체 변화` (연령 `people`, 취하다 `drink, body`; 되다 was already `actions`);
  `문화 활동` (시청 `media`, 시청률 `media, numbers`, 창조, 창작 `arts, thinking`).
- Every sample fix and missing topic, as overrides where the word's row was not changed: 아트홀 `arts, city`, 밝다
  (the verb, "dawn") `time`, 딱 `function, qualities`, 훈련 `sports, law`, 보조적 `qualities`, 미치다 "reach, affect"
  `actions, qualities`, 대중 (krdict:62746, "the public") `society, people`, 주민 등록증 `law, society`, 동기
  (krdict:14796, "same year") `relationships, time`, 밤손님 `people, law`, 역사적 `culture, society`, 타이핑
  `technology, language, communication`, 해석 `language, thinking, communication`.

**Not taken:**

- The review's "and the like" in the routine and modal-adverb lists was read narrowly: words such as 꿈 and 꿈꾸다
  stay `routine` with sleep; 꼭 and 분명히 keep `function, qualities`.
- 일상 행위 words whose labeller answers already include `routine` beside their main topic (다니다, 외출하다, 눕다,
  청소되다) keep it.
- Second topics loose but not wrong elsewhere in the tables were left, as in round 1.
- No label is `confirmed`: both rounds were samples, so every label stays `suggested` until the full review.

## What the full review should look at

- The intermediate table labels outside the categories rounds 1 and 2 named were not read word by word (round 2 measured
  them at 15.6 % off).
- Second topics from the tables are sometimes loose (`city` beside every shop, `people` beside every job title).
- Phrases (`krdict:<id>/<written>`) and affixes were labelled from short or romanised `krdict-en` glosses.

The review can run as for the other languages, once the teacher agents and the adjudicator are added to `reviewers.json`
(`ko`) and to each batch's `reviewers` (`a`, `b`, `c`): `node scripts/topic-agents.mjs run ko a --ko <dir>` (and `b`, then `c`)
shows each word with the whole suggestion (the tables' and the labeller's) and writes the teachers' answers into the
batches; the build then gives `confirmed`, `changed` or `adjudicated` labels, and this file, the attribution in
`reviewers.json` and the docs that say "suggested labels, checked in samples by agents acting as Korean teachers" change with it.
