# Korean course: review notes (#209, K16)

`course.json` (a start section "Before the words" of 9 units, a beginner section of 20 units and an intermediate
section of 30 units, 50 reading texts with English and German translations) was written for qinqin by an AI model.
**The author checked it in two passes acting as Korean teachers; it is not yet reviewed by agents independent of the
author, and not yet by a person.** The manifest's attribution and notice say so. Licence: CC BY 4.0 (`LICENSE`).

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
   words a text; 16 texts have none, 21 one, 7 two, 4 three and 2 four. Names (마크, 민지, 지수, 수진, 민호, 지영)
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
   strangers, at work and at the doctor's.

## Still to do

- **The independent review rounds** the plan asks for (K16 acceptance): fresh agents acting as a Seoul teacher and a
  German teacher of Korean, given only the course content, until a round has no blocking finding; then this file and
  the manifest change to "reviewed by agents".
- **Word forms the lookup does not take apart yet** (`ko-lemma`), seen in the texts: 아니에요 (아니다), -기로
  (운동하기로), -느라고 (쓰느라고), -(으)ㄹ 뿐만 아니라 (아니라), -(으)ㄹ 테니까 (테니까) and -았/었으면. The reading lesson
  shows such a form as an unknown word; the texts keep them because the grammar lessons teach them.

## Known limits

- The intermediate section has 267 words a unit: the dictionary's intermediate level has about 8,000 words, and every
  one of them gets a unit.
- 한국, 한국어 and the place names are not in the level list, so each text that uses them spends a new word on them.
- Times of day and some native numbers (시, 일곱, 여덟) reach the fill late; the beginner texts avoid clock times.
