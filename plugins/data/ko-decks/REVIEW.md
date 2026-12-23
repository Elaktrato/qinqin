# ko-decks: review of the Korean theme decks (#209, K17)

**Not yet teacher-reviewed.** The eight decks, their order, titles and notes (English and German), and the English
meanings added for the deck words in `server/tools/koreanpacks/overrides.tsv` were drafted by an AI model (Claude,
Anthropic) in one session that could not start separate reviewer agents. No agent acting as a teacher and no person has
reviewed them yet; the project's rule is that ready-made decks are reviewed by teacher agents before they are called
reviewed. The owner reviews in use.

## What the draft did

- Every word is a `ko-words` entry chosen by key, checked against the built pack (`go run ./tools/koreanpacks decks
  --words`): the key exists and its written form is the source's. A word the dictionary lacks was left out, never
  invented (안녕하세요, 어떻게, 저기요, 화이팅, 아이쇼핑, 스킨십 are not `ko-words` headwords: the notes give the
  greetings and forms instead).
- Beginner words of the Basic Korean Dictionary first; a few intermediate ones where the topic needs them (외삼촌,
  사촌, 장인, 님, 어르신, 당신, the irregular 붓다, 잇다, 깨닫다, 이르다, and many loanwords), one advanced word (호프,
  common in speech), and dish names that carry no level in krdict (비빔밥, 김밥, 떡볶이).
- Homographs named by key: 네 yes (not four or your), 저 I, 일/이 the numerals, 분 the honorific person and 분 the
  minute, 차 tea, 배 pear, 사과 apple, 듣다 hear, 걷다 walk, 묻다 ask, 붓다 pour, 쓰다 write, 이르다 reach, 장인 the
  father-in-law, 부인 the wife.
- Particles: the cards show one particle each; the note and the per-word draft notes (the review files) give them in
  sentences. Their English meanings in krdict-en were only romanizations, so their first sense gets a meaning in
  `overrides.tsv` (also some counters, 누구, 그것, 님, 외삼촌's broken text, 빌라 and 비닐).
- Irregular verbs: 53, grouped by kind (ㅂ, ㄷ, ㅅ, 르, ㅎ, ㅡ, ㄹ, 러, 여). ㄹ-dropping and ㅡ-dropping verbs are
  regular in school grammar (학교 문법) but taught as irregular in most learner textbooks; they are in, and the note
  names regular look-alikes.

## What the review should check

The review files (one TSV per deck: word, key, the meaning a card shows, the draft's note) were handed to the
orchestrating session for independent teacher reviews: a Korean teacher on every list (choice, order, homograph,
register of the address terms, the irregular groups), German and English speakers on the false friends and the
German notes, and the meanings added in `overrides.tsv`. Open points: whether 감사하다 should be the adjective or the
verb entry; whether 있다 should be the adjective (existence, possession) or the verb entry; whether the ㄹ and ㅡ verbs
belong in the irregular deck; 층's first meaning in krdict-en is "layer", not "floor".
