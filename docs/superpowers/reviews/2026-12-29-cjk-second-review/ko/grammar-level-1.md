# ko-grammar / ko-grammar-de level 1 (level-1-part-a.json, level-1-part-b.json) second review
Reviewer: native Korean teacher from Seoul (한국어교원 2급, 15 years teaching adults, TOPIK I–II), fluent in German; strict on particles, speech levels, 띄어쓰기 and 표준 발음법.
Items read: 25 lessons (13 in part a, 12 in part b) × 2 packs (en, de); 137 examples per pack, with every text, reading, focus, distractor, translation, summary, pattern and body line read, plus the German explanations and translations. The Korean in en and de was compared by script: identical before and after the edits.

## Fixed (applied)
Every Korean fix was made in both `plugins/data/ko-grammar/authored/` and `plugins/data/ko-grammar-de/authored/`.

- l1-anieyo-3 (part a), distractors: `의사는` → `의사를`. 그 사람은 의사는 아니에요 is grammatical, natural Korean (a contrastive "he's not a doctor, at least"), so it is a correct answer in the gap. 의사를 아니에요 is wrong.
- l1-anieyo-5 (part a), distractors: `아니에요` → `아니오`. Answering with 아니에요, 한국 사람이 아니에요 is redundant but natural, common spoken Korean ("No, I'm not"), so it isn't clearly wrong. 아니오 is the classic misspelling of the answer word (it is a 하오체 form of 아니다), so it is clearly wrong here and still tests the same confusion.
- l1-topic-4 (part a), distractors: `고기를` → `고기가`. 고기를 안 먹어요 is perfectly correct ("I don't eat meat"). 고기가 안 먹어요 is wrong.
- l1-topic-5 (part a), distractors: `이름이` → `이름을`. 제 이름이 민수예요 is correct and commonly said. 제 이름을 민수예요 is wrong.
- l1-subject-1 (part a), distractors: `친구는` → `친구를`. 친구는 집에 와요 is grammatical (contrastive topic), and the translation can't rule it out. 친구를 집에 와요 is wrong.
- l1-itda-5 (part a), distractors: `고양이는` → `고양이에`. 집에 고양이는 없어요 is grammatical, natural Korean ("there's no cat at home, at least"). 고양이에 없어요 is wrong.
- l1-e-time (part a), summary: en "A few time words never take 에:" → "A few time words take no 에:". de "Einige Zeitwörter nehmen nie 에:" → "Einige Zeitwörter nehmen kein 에:". "Never" is false because of fixed phrases such as 지금에 와서 and 오늘에 이르기까지. The body already says "take no 에" / "nehmen kein 에".
- l1-this-that-4 (part b), distractors: `여기` → `이걸`. 여기 얼마예요? is everyday Korean (asking for the bill), so it is not clearly wrong. 이걸 얼마예요? is wrong (이걸 = 이것을, an object particle with 이다), and the lesson teaches 이걸.

## Suggestions (not applied)
- Gap exercises built on 은/는 versus 이/가: these are often both grammatical in isolation. The fixes above swapped in a clearly wrong particle where the translation couldn't decide. l1-topic-2 (`오늘이`), l1-subject-6 (`민수는`) and l1-ui-4 (`저는`, `제가`) were left as they are because they are marginal or ungrammatical in context, but a person reviewing the pack could look at them again.
- Distractors that are grammatical Korean but only wrong against the shown translation: l1-e-place-2 `부산에서`, l1-eseo-3 `독일에`, l1-do-2 `빵만`, l1-do-4 `저만`, l1-an-1/an-3 `못`, l1-mot-1 `안`, l1-go-sipda-1 `가고 싶어 해요`, l1-go-sipda-5 `싶어 했어요`, l1-seyo-4 `가세요`, l1-question-words-6 `언제`, l1-go-1 `싸서`, l1-go-3 `숙제해서`. These are the contrasts the lessons teach, and they work only if the learner sees the translation. If the exercise UI ever hides the translation, they become second correct answers.
- l1-ieyo-2/3/5 distractors `의사이에요`, `뭐이에요`, `가수이에요`: every textbook marks the uncontracted form wrong, but 맞춤법 treats 예요 as a contraction of 이에요 after a vowel, so a purist could argue for it. Kept.
- l1-question-words-3 distractor `누구`: colloquial 누구 왔어요? does occur in speech. It is marginal, so it was kept.
- German register: plain 해요체 questions to the listener are translated with du (Gehst du?, Wie heißt du?, Bist du Student?), and -(으)세요 with Sie. This is consistent within the pack and defensible, but Sie would fit a learner talking to strangers in 해요체 better. It is a policy choice for the owner.
- German "Mein Freund geht zur Schule" (l1-haeyo-5) can read as "my boyfriend". "Ein Freund von mir" would be clearer. This is taste only.

## Needs the same fix elsewhere
- None found outside the four assigned files. The same example sentences in en and de were both fixed. If other levels or the built `lessons.json` hold copies of these examples, the coordinator's rebuild will carry the change into `lessons.json`.

Checks: `node scripts/build-grammar-pack.mjs --pack ko --check --complete` and `--pack ko-de --check --complete` both pass (100 rows, 100 lessons, exit 0).
