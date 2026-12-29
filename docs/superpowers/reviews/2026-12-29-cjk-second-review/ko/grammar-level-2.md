# ko-grammar and ko-grammar-de, level 2 (level-2-part-a.json, level-2-part-b.json) second review
Reviewer: native Korean teacher from Seoul (한국어교원 2급, 15 years teaching adults, TOPIK I-II), fluent in German
Items read: 25 lessons x 2 languages (en, de), 141 examples each (titles, summaries, patterns, bodies, readings, translations, distractors)

## Fixed (applied)
- l2-geoyeyo-2 (저녁에 비빔밥을 먹을 거예요.), distractors, en and de `level-2-part-a.json`: "먹는" → "먹어". "저녁에 비빔밥을 먹는 거예요" is grammatical and natural for a fixed plan ("I'm having bibimbap tonight"), so the wrong answer could be right under the translation. 먹어 거예요 is ungrammatical. It stays in the `clearly-wrong` slot.
- l2-jiman body, 2nd sentence group, en `level-2-part-a.json`: "After a stem ending in a consonant other than ㄹ it is pronounced with a tense ㅉ: 작지만 (said 작찌만)." → "... 작지만 (said 작찌만); after ㅎ it is aspirated instead: 좋지만 (said 조치만)." The claim was false for ㅎ stems (좋지만 [조치만], 많지만 [만치만]: aspiration, not tensing).
- l2-jiman body, de `level-2-part-a.json`: "Nach einem Stamm auf Konsonant außer ㄹ wird es gespannt gesprochen: 작지만 (gesprochen 작찌만)." → "... 작지만 (gesprochen 작찌만); nach ㅎ wird es stattdessen behaucht: 좋지만 (gesprochen 조치만)." This is the same fix as in en.

## Suggestions (not applied)
- l2-ji-anta body: "where 안 in the middle would sound clumsy: 깨끗하지 않아요". 안 깨끗해요 is perfectly natural. 안 goes "in the middle" only with noun + 하다 verbs (공부 안 해요). A clearer example would be 공부하지 않아요 vs 공부 안 해요 (en and de).
- l2-honorific-words-2: the wrong answer 있어요 (아버지는 지금 집에 있어요) breaks the subject-honorific norm the lesson teaches, but many speakers say it casually about their own father. If the pack wants only answers that are wrong in any register, 계시세요 (double honorific, ungrammatical) would be safer. Same reasoning for 줬어요 in l2-honorific-words-5, which I consider acceptable as a 께 / 주다 mismatch.
- Several contrast items have a wrong answer that is grammatical but has another meaning. Only the translation rules it out: l2-ji-mothada-4 않았어요, l2-boda-2 덜, l2-cheoreom-2 얼음보다 ("colder than ice"), l2-buteo-kkaji-4 내일부터, l2-geoyeyo-5 공부한, l2-before-after-5 후에, l2-aya-hada-4 오면 (안 오면 돼요). These are fine as long as the exercise always shows the translation. If it ever does not, they become a second right answer.
- l2-geoyeyo-1 reading 이번 주마레: in connected speech 이번 주 is usually [이번 쭈]. Not a 표준 발음법 rule across a word break, so left alone.

## Needs the same fix elsewhere
- None outside my files. Both Korean fixes were applied to en and de.

Checks: `node scripts/build-grammar-pack.mjs --pack ko --check --complete` and `--pack ko-de --check --complete` both pass (100 rows, 100 lessons).
