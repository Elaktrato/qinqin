# Korean drills: review notes (#209, Korean plan K19)

`ko.json` holds the whole of the three Korean drills of Practice (Particles, Polite forms, Korean numbers): the
particle frames with the function each blank asks and their nouns, the verbs and adjectives with their class and
polite present and past, and the counters with their number system and the numbers asked. Unlike the other grammar
drills it reads no dictionary: every item is in the file. Licence: CC BY-SA 4.0 (`NOTICE`).

**Status: reviewed by agents acting as native-speaker teachers, not yet by a person** (`humanReviewed: false`). The
agent that wrote the file read it twice in the role of a Seoul teacher of Korean to adult beginners (rounds 1 and 2
below); then an independent agent in the same role read all 332 items and an independent agent reviewed the code
("Independent round 1"), and their findings are applied; a second independent teacher agent read the new list
("Independent round 2"), and its findings are applied too, as are those of a third ("Independent round 3"). The review prompt and the item lists (the current one is
`k19-items-final.md`, generated from the code) are kept outside the repository (project files, `korean/k19/`).

## How the file was made

Written by hand from the rules of Korean grammar; no dictionary, textbook or word list was copied.

- **Particles**: 16 frames, 6 nouns each (96 items), every frame with nouns ending in a consonant and in a vowel.
  The function must be clear from the frame alone, so the frames are of three kinds: the answer to a question that
  asks the subject (누가 왔어요? — 친구가 왔어요; 어디가 아파요?; 뭐가 제일 맛있어요?; 책상 위에 뭐가 있어요?), with
  되다 (저는 의사가 되고 싶어요) and after a topic already given (오늘은 시간이 없어요): 이/가; the answer to a question
  that asks the object (뭐 먹어요?, 뭘 샀어요?, 누구를 만났어요?, 무슨 운동을 좋아해요?): 을/를; a contrast after
  "X는 …. 그런데" (고기는 맛있어요. 그런데 생선은 맛없어요): 은/는. Frames where 은/는 and 이/가 are both natural
  (N이/가 뭐예요?, self-introductions with 제 이름은/이) are left out. The four choices are the right particle, its
  other form (the final consonant: 친구이) and the other two functions in the form that fits (친구는, 친구를). A frame
  where the frame allows another function too lists it in `notOffered` and offers 에 in its place: `no-time` and
  `become` allow a contrastive 은/는 (오늘은 시간은 없어요, 의사는 되고 싶어요), so they offer 시간에, 의사에.
- **Polite forms**: 68 verbs and adjectives (136 items): regular consonant stems (먹다, 앉다, 좋다, 없다, and 입다,
  닫다, 웃다, 씻다, the regular verbs in ㅂ, ㄷ and ㅅ), regular vowel stems with each contraction (가다, 서다, 켜다,
  오다, 보다, 배우다, 주다, 마시다, 기다리다, 가르치다, 되다; 쉬다 without one), ㄹ verbs (regular before -아/어),
  하다 verbs, and the ㅂ (덥다 … 돕다 → 도와요), ㄷ (듣다, 싣다), ㅅ (짓다, 낫다), 르 (모르다 …), ㅎ (그렇다, 어떻다,
  빨갛다, 노랗다, 하얗다) and 으 (쓰다, 크다, 바쁘다, 예쁘다 …) irregulars. Each verb's present and past are written in
  the file and must equal what its class's rule makes (`politeForms/conjugate.ts`), so a wrong class is caught.
- **Wrong forms**: generated from each class's typical mistakes, two of them, then the other tense: the irregular verb
  as a regular one (덥어요, 듣어요, 짓어요, 모라요, 그렇어요, 쓰어요, 공부하요), a regular verb in ㅂ/ㄷ/ㅅ as an
  irregular one (이워요, 달아요, 우어요), ㅎ dropped without the vowel change (빨가요), ㅅ dropped and contracted
  (져요), the other vowel (먹아요, 예빠요, 배와요, 몰러요; not 바뻐요 or 아퍼요, said all the time, so a ㅡ stem after
  ㅏ or ㅗ gets the uncontracted 바쁘아요 instead; not 가까와요, the spelling before 1988, so a longer ㅂ stem in ㅏ or ㅗ
  gets the ㅂ kept with the other vowel, 가깝어요), the stem with 요 (먹요, 되요, 마시요, 쓰요), 됬어요, an
  uncontracted 가아요 or 켜어요 (Korean always contracts ㅏ, ㅓ, ㅕ stems), the past without 어 (먹었요). Never a
  standard spelling: the long forms Korean allows (보아요, 배우어요, 마시어요, 되어요, 하여요) are never offered (a test
  checks it), and never a real form of another common verb: `otherVerbs` lists 나다, 지다 and 달다, so 나요, 났어요
  (for 낫다), 져요, 졌어요 (for 짓다) and 달아요, 달았어요 (for 닫다) are not offered.
- **Numbers**: 14 counters (100 items), all numbers 1 to 99 so both readings exist. Native: 개 (with 사과), 명 (학생),
  살, 시, 마리 (고양이), 잔 (커피), 권 (책), 시간. Sino-Korean: 분 (지하철로 5분), 원, 층 (사무실은 3층), 월, 일,
  개월 (6, 10, 12, 18, 24: below 6 the native 세 개월 is heard in speech, so the code gives such a count no item). The choices are the right reading, the other system's, the native whole form where it differs (셋 개, 스물 살)
  and, for June and October, 육월 and 십월. From 20 up a native count (개, 명) offers no Sino-Korean reading, which
  Seoul speech also uses that high (이십 명); ages keep it (이십 살 is wrong). 년 is not asked: its native misreadings
  (한 년, 두 년) read as a slur.

## Rounds

### Round 1 (the first item list, by the authoring agent)

Findings marked blocking, all fixed:

1. `who-came` with 선생님 and 할아버지 (선생님이 왔어요): with an elder the answer would be 오셨어요; the plain 왔어요
   frame is impolite. Replaced by peers and family of the same generation (사촌, 누나).
2. `short` mixed 형 (a man's older brother) with 언니 (a woman's older sister) in one speaker's sentence. 언니 replaced
   by 아빠.
3. `nationality` with 제 선생님 (unnatural; 저희 선생님). Replaced by 이웃.
4. 5분, 15분, 45분: the native distractor 다섯 분 is itself right Korean for "five people (honorific)", so without
   context the item had two right answers. 분 now has the context word 지하철로 (지하철로 5분).
5. 켜다 present had only two choices (켜요, 켰어요). The uncontracted 켜어요 is not standard (ㅕ stems contract like
   ㅓ stems), so it was added as a mistake.
6. The 하다 past "regular" mistake 공부핬어요 and the ㅣ-stem past 가르칬어요, 기다맀어요: no learner writes them.
   Dropped (마시다 and 하다 verbs keep 마셨요 / 했요 and the other tense; 됬어요 stays, the classic one).

Minor, kept: 먹었요-type pasts are a weaker distractor than the others; 오늘은 시간___ 없어요 allows a contrastive
시간은 but 시간이 is what every textbook expects after 오늘은; 누구를 만났어요? — 선생님을 만났어요 could be 뵀어요
in polite speech but 만났어요 is not wrong.

### Round 2 (after the fixes, by the authoring agent)

Every frame, verb and number item read again (`k19-items-round2.md`). No blocking finding. One improvement applied: a
regular verb ending in ㅂ, ㄷ or ㅅ (입다, 닫다, 받다, 웃다, 씻다) now offers its over-irregular form (이워요, 달아요,
발아요, 우어요, 씨어요) first, the mistake these verbs are in the list for.

### Code review

The diff was read once more for correctness by the same agent before the independent review: the conjugation
table and the mistake rules are covered by tests written from the rules, the parser refuses a file with a wrong
form, a duplicate, a bad slot or role, a number outside 1–99 or a month over 12, and every bundled item has its right
answer among at least three choices (two for some numbers).

### Independent round 1 (2026-12-23)

**Teacher review.** An independent agent acting as a Seoul teacher of Korean read all 332 items (96 particle, 136
polite-form, 100 number items) from the item list alone, without the author's notes: 1 blocking and 6 minor findings,
about 21 items. It found every particle key and every polite form right and the polite-form drill clean. Applied:

1. Blocking: 24시간 offered 이십사 시간 as wrong, but Seoul speakers say it at least as often as 스물네 시간 (24시간
   영업). 시간 now asks 5 (다섯 시간 / 오 시간) instead of 24.
2. From about 20 up natives often count things in Sino-Korean (이십사 개), so 이십일 개 and 이십사 개 were not clearly
   wrong. A native count from 20 up no longer offers its Sino-Korean reading (사과 21개: 스물한 개 / 스물하나 개);
   ages keep it, as the review confirmed 삼십 살 and 사십오 살 are wrong.
3. 이십 명 and 이십 개 are borderline rather than wrong: dropped by the same rule, so 20명 and 20개 ask 스무 against 스물.
4. With the bare prompt 2층, 두 층 ("two floors") is also right. 층 now has the context word 사무실은 (사무실은 2층),
   which asks the floor's name.
5. `not-like` (고기는 좋아해요. 그런데 생선___ 안 좋아해요): the object choice 생선을 안 좋아해요 is grammatical. The
   frame is now 고기는 맛있어요. 그런데 생선___ 맛없어요., which has no object slot.
6. `met` with 할머니 and 선생님: with an elder a Seoul speaker says 뵀어요, not 만났어요. Replaced by peers, 동창 and
   동료.
7. `short` with 아빠 and 삼촌: plain 작아요 about one's father or uncle is under-honorific. Replaced by juniors, 조카
   and 남동생.

**Code review.** An independent agent reviewed the code and the data: 0 blocking and 6 minor findings. Applied here:

- 걷다 (ㄷ irregular, 걸어요 "walk") has a regular homonym, 걷다 "roll up, gather" (걷어요), so 걷어요 was not wrong.
  Replaced by 싣다 (실어요, 실었어요; 싣어요 the mistake).
- The counter 년 offered native misreadings (한 년, 두 년, 세 년), which read as a slur. Replaced by 개월 (3, 6, 10,
  12 and 18개월: 삼 개월 against 세 개월, 셋 개월); a test keeps 년 out of the data.
- 층 without context: the same as the teacher's finding 4.
- The Croatian catalogue called a counter "brojiva riječ"; it is now "klasifikator" in the number drill's description
  and in the Sources credit.

The counts stay 96, 136 and 100 items (332). The item list for the next round is `k19-items-final.md`, regenerated
from the new data. To check in the next round: 세 개월 and 열두 개월 are heard in casual speech; if a reviewer finds
them natural, 개월 should keep only the larger numbers or go.

### Independent round 2 (2026-12-23)

An independent agent acting as a Seoul teacher of Korean read all 332 items of `k19-items-final.md` (96 particle,
136 polite-form, 100 number items): 6 blocking and 17 minor findings. It found every answer right and among the
choices. Applied as rules of the generator, not per item:

1. Blocking (6 items): `no-time` (오늘은 시간___ 없어요) offered 시간은, but 오늘은 시간은 없어요 is a natural
   contrastive double topic (시간은 없는데 돈은 있어요). Minor (6 items): `become` offered 의사는, grammatical as a
   contrast (다른 건 몰라도 의사는 되고 싶어요). A frame now names the functions it allows too (`notOffered`), and
   such a function is replaced by 에, as the reviewer proposed: 시간에, 의사에 (`particles/items.ts`, `STAND_IN`).
   The particle items keep four choices.
2. Minor (6 items): 바뻐요/바뻤어요, 아퍼요/아펐어요, 배고퍼요/배고펐어요 are common casual spellings, not clearly a
   learner's error. A ㅡ stem after ㅏ or ㅗ no longer gets the other vowel; it gets the ㅡ left uncontracted with 아:
   바쁘아요, 아프았어요, 배고프아요 (`conjugate.ts`). After other vowels the other vowel stays (예빠요).
3. Minor (4 items): 났어요 and 나요 (offered for 낫다) are real forms of 나다, 져요 and 졌어요 (for 짓다) of 지다.
   The data lists such verbs (`otherVerbs`: 나다, 지다) and their polite forms are never offered as wrong. 낫다 now
   offers 나어요/나었어요 as the reviewer proposed; 짓다 offers 지아요/지았어요 (the other vowel) where the reviewer
   suggested 짓아요; both are non-standard.
4. Minor (1 item): 세 개월 for 3개월 is heard in speech for small amounts (두세 개월). A count of months below 6
   offers no native reading and so has no item; 3개월 is replaced by 24개월 (이십사 개월 against 스물네 개월, 스물넷
   개월). 6, 10, 12 and 18개월 were confirmed fine.

The counts stay 96, 136 and 100 items (332). Tests cover each rule (`notOffered` and its parser checks, the 으-class
pattern, the `otherVerbs` exclusion, 개월 from 6 up). The item list is regenerated as `k19-items-final.md`.

### Independent round 3 (2026-12-23): 0 blocking, 4 minor, ship

A fresh independent agent acting as a Seoul teacher of Korean read all items of `k19-items-final.md` (the answer is
`review-ind3-seoul.md` with the project's Korean plan files, `korean/k19/`): every answer right and among the
choices, no unnatural or impolite frame, particles and numbers without a finding. Applied as rules, not per item:

1. and 2. Minor (2 items): 닫다 offered 달아요 and 달았어요, real forms of 달다 ("sweet", "hang"). 달다 is now in
   `otherVerbs`; 닫다 offers 닫어요, 닫요 / 닫었어요, 닫았요 and the other tense (four choices), as the reviewer proposed.
3. Minor (2 items): 가까와요 and 가까왔어요 were the standard spelling before 1988 and still appear in older texts. A
   ㅂ stem of more than one syllable in ㅏ or ㅗ (가깝다, 고맙다) no longer gets the 와 form; the ㅂ kept with the other
   vowel takes its place (가깝어요, 가깝었어요), as proposed (`conjugate.ts`). One-syllable stems keep it (더와요, and
   도워요 for 돕다), as does 어렵다 (어려와요 was never standard).
4. Minor (6 items, kept): 알어요, 살어요, 놀어요 (알었어요 …) are common colloquial Seoul pronunciations, but not the
   standard spelling, so they stay as wrong in a written drill. The reviewer asked for wrong-answer feedback ("Often
   heard in casual speech, but the standard written form is 알아요"); the drill has no feedback text, so this is an open
   point below.

Tests cover both rules (닫다's choices with `otherVerbs`, no 와 form for 가깝다, 고맙다 and 반갑다, 가깝어요 offered).
The counts stay 96, 136 and 100 items (332); the item list is regenerated as `k19-items-final.md` (four lines change).

## Open points for a person

1. Should 은/는 frames include self-introductions (저는 … 이에요 with the blank on 저: always 는), or the 이름은 frame?
2. Are the two-choice number items (다섯 개 / 오 개) enough, or should a third, weaker choice be added?
3. The 해요체 is the only style asked; add 합니다체 (먹습니다, 먹었습니다) later? (The conjugation drill asks 합니다체
   since contract 291; this drill stays 해요체.)
4. 알어요, 살어요, 놀어요 (알었어요, 살었어요, 놀었어요) are offered as wrong; they are common in casual Seoul speech. A
   wrong-answer note ("often heard in casual speech, but the standard written form is 알아요") needs a feedback text
   per choice, which the drills do not have yet (independent round 3, finding 4).
