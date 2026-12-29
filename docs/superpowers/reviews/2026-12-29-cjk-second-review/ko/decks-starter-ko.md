# starter-ko.json and ko-decks/decks.json second review
Reviewer: native Korean teacher from Seoul who builds vocabulary lists and decks for adult beginners.
Items read: 153 Starter words (form, key, English and German gloss, picture concept), and 404 deck entries in 8 decks
(survival 53, numbers 67, family 52, food 63, irregular 57, particles 36, loanwords 49, false-friends 27), plus the
8 titles and 16 notes (en, de). I checked every key against `plugins/data/ko-words/dictionary.json`: the form matches,
the part of speech and level fit, and I compared it with every other entry of the same spelling. I checked every first
meaning against `plugins/data/krdict-en/glosses.json`.

## Fixed (applied)
- None. I found no clear error in either file.
  - Starter set: every homograph key is the intended entry (사과 apple, 차 tea, 눈 eye, 배 ship, 말 horse, 이 tooth,
    다리 leg, 공 ball, 기타 guitar, 쓰다 write, 듣다 hear, 달리다 run, 해 sun, 달 moon, 새 bird, 열 the numeral ten,
    하나 the numeral, not the noun). There are no duplicate forms, glosses or pictures. The glosses are right.
  - Decks: every homograph key is right (네 yes and 네 four, 저 I, 이다 the copula 86232 and not 86118, 분 person and
    분 minute, 일 the numeral one and 일 the day counter, 병 bottle, 벌 the clothes counter, 살 years old, 부인 夫人,
    장인 father-in-law, 맞다 be correct, 있다 the adjective "there is", 낫다 recover, 굽다 bake, 걷다 walk, 묻다 ask,
    붓다 pour, 따르다 follow, 이르다 reach, which takes 러 and is set apart from 이르다 early/tell, which take 르,
    보다 the particle "than", 같이 the particle, 만 the particle "only", 프로 percent). No deck has a duplicate key.
    The two pairs that share a form in the numbers deck (일, 분) are different words on purpose.
  - Every irregular verb sits in the right group (ㅂ, ㄷ, ㅅ, 르, ㅎ, ㅡ, ㄹ, 러, 여). The look-alikes the note names
    (입다, 받다, 웃다, 좋다) really are regular.
  - Notes: the English and German say the same things, and every claim is right: 안녕히 계세요 (said by the one leaving)
    and 안녕히 가세요 (said to the one leaving); only 1–4 and 20 shorten before a counter; 공 for zero in phone numbers;
    세 시 삼십 분; the 형/누나/오빠/언니 rule; the particle pairs (로 after ㄹ); ㅎ verbs also change before 으; the
    origins of 오토바이, 와이셔츠, 깁스, 아르바이트, 라면; and the false friends.

## Suggestions (not applied)
- starter-ko 듣다 (krdict:74104): the English gloss is "to listen", but the German is "hören", the picture is
  `hear_to` and krdict's first sense is "hear". "to hear" would match the others. Both are correct meanings of 듣다,
  so this is taste, not an error.
- Card meanings (`server/tools/koreanpacks/overrides.tsv`, not my file): 실례하다 shows "commit a breach of etiquette"
  and 수고하다 shows "take the trouble". A beginner meets them as 실례합니다 "excuse me" and 수고하세요 "thanks for your
  work". A short gloss would help, or a line in the survival note: today the note names neither.
- 부인 (krdict:62505, 夫人) shows only "wife". It is the honorific word for someone else's wife and is never said of
  your own (that is 아내 or 집사람). An override "(someone else's) wife (honorific)" or a per-word note would prevent a
  common beginner mistake.
- 핫도그 (false friends): in Korea it usually means a corn dog. krdict's second sense, "sausage on a stick", covers
  this, but the deck card shows the first sense, "hot dog", so the reason it is a false friend is not visible on the
  card. A note line would help.
- 배고프다 and 배부르다 are intermediate in krdict, but in class they are first-week words. That is fine as it is,
  just noted.

## Needs the same fix elsewhere
- None.
