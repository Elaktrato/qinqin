# Korean drills: review notes (#209, Korean plan K19)

`ko.json` holds the whole of the three Korean drills of Practice (Particles, Polite forms, Korean numbers): the
particle frames with the function each blank asks and their nouns, the verbs and adjectives with their class and
polite present and past, and the counters with their number system and the numbers asked. Unlike the other grammar
drills it reads no dictionary: every item is in the file. Licence: CC BY 4.0 (`NOTICE`).

**Status: checked in two review rounds by the agent that wrote it, acting as a Seoul teacher of Korean to adult
beginners, not yet by a person** (`humanReviewed: false`). The plan asked for independent reviewer agents; the session
that built the drills had no way to start one, so the rounds below are the author's own second and third reading in
that role, and a person or an independent reviewer should look at the item list (`k19-items-round2.md` in the project
files, or generate it from the code) before the release. The review prompt and both item lists are kept outside the
repository (project files, `korean/k19/`).

## How the file was made

Written by hand from the rules of Korean grammar; no dictionary, textbook or word list was copied.

- **Particles**: 16 frames, 6 nouns each (96 items), every frame with nouns ending in a consonant and in a vowel.
  The function must be clear from the frame alone, so the frames are of three kinds: the answer to a question that
  asks the subject (누가 왔어요? — 친구가 왔어요; 어디가 아파요?; 뭐가 제일 맛있어요?; 책상 위에 뭐가 있어요?), with
  되다 (저는 의사가 되고 싶어요) and after a topic already given (오늘은 시간이 없어요): 이/가; the answer to a question
  that asks the object (뭐 먹어요?, 뭘 샀어요?, 누구를 만났어요?, 무슨 운동을 좋아해요?): 을/를; a contrast after
  "X는 …. 그런데" (고기는 좋아해요. 그런데 생선은 안 좋아해요): 은/는. Frames where 은/는 and 이/가 are both natural
  (N이/가 뭐예요?, self-introductions with 제 이름은/이) are left out. The four choices are the right particle, its
  other form (the final consonant: 친구이) and the other two functions in the form that fits (친구는, 친구를).
- **Polite forms**: 68 verbs and adjectives (136 items): regular consonant stems (먹다, 앉다, 좋다, 없다, and 입다,
  닫다, 웃다, 씻다, the regular verbs in ㅂ, ㄷ and ㅅ), regular vowel stems with each contraction (가다, 서다, 켜다,
  오다, 보다, 배우다, 주다, 마시다, 기다리다, 가르치다, 되다; 쉬다 without one), ㄹ verbs (regular before -아/어),
  하다 verbs, and the ㅂ (덥다 … 돕다 → 도와요), ㄷ (듣다, 걷다), ㅅ (짓다, 낫다), 르 (모르다 …), ㅎ (그렇다, 어떻다,
  빨갛다, 노랗다, 하얗다) and 으 (쓰다, 크다, 바쁘다, 예쁘다 …) irregulars. Each verb's present and past are written in
  the file and must equal what its class's rule makes (`politeForms/conjugate.ts`), so a wrong class is caught.
- **Wrong forms**: generated from each class's typical mistakes, two of them, then the other tense: the irregular verb
  as a regular one (덥어요, 듣어요, 짓어요, 모라요, 그렇어요, 쓰어요, 공부하요), a regular verb in ㅂ/ㄷ/ㅅ as an
  irregular one (이워요, 달아요, 우어요), ㅎ dropped without the vowel change (빨가요), ㅅ dropped and contracted
  (져요), the other vowel (먹아요, 바뻐요, 배와요, 몰러요), the stem with 요 (먹요, 되요, 마시요, 쓰요), 됬어요, an
  uncontracted 가아요 or 켜어요 (Korean always contracts ㅏ, ㅓ, ㅕ stems), the past without 어 (먹었요). Never a
  standard spelling: the long forms Korean allows (보아요, 배우어요, 마시어요, 되어요, 하여요) are never offered (a test
  checks it).
- **Numbers**: 14 counters (100 items), all numbers 1 to 99 so both readings exist. Native: 개 (with 사과), 명 (학생),
  살, 시, 마리 (고양이), 잔 (커피), 권 (책), 시간. Sino-Korean: 분 (지하철로 5분), 원, 층, 월, 일, 년. The choices are
  the right reading, the other system's, the native whole form where it differs (셋 개, 스물 살) and, for June and
  October, 육월 and 십월.

## Rounds

### Round 1 (the first item list)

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

### Round 2 (after the fixes)

Every frame, verb and number item read again (`k19-items-round2.md`). No blocking finding. One improvement applied: a
regular verb ending in ㅂ, ㄷ or ㅅ (입다, 닫다, 받다, 웃다, 씻다) now offers its over-irregular form (이워요, 달아요,
발아요, 우어요, 씨어요) first, the mistake these verbs are in the list for.

### Code review

The diff was read once more for correctness by the same agent (no independent reviewer available): the conjugation
table and the mistake rules are covered by tests written from the rules, the parser refuses a file with a wrong
form, a duplicate, a bad slot or role, a number outside 1–99 or a month over 12, and every bundled item has its right
answer among at least three choices (two for some numbers).

## Open points for a person

1. Should 은/는 frames include self-introductions (저는 … 이에요 with the blank on 저: always 는), or the 이름은 frame?
2. Are the two-choice number items (다섯 개 / 오 개) enough, or should a third, weaker choice be added?
3. The 해요체 is the only style asked; add 합니다체 (먹습니다, 먹었습니다) later?
