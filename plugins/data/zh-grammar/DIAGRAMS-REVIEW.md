# Grammar diagrams — review notes (#276)

The 49 diagrams in `authored/diagrams.json` (one example per HSK 1 lesson, merged into `lessons.json` by
`scripts/build-grammar-pack.mjs`) were written for qinqin (CC BY-SA 4.0) and reviewed on 2026-11-28 by two agents acting
as native Chinese teachers, each given the role definitions, the format rules and every diagram with its sentence,
translation and lesson. **Reviewed by agents, not yet by a person**; corrections are welcome.

- Reviewer A: an experienced 对外汉语 teacher from Beijing (fifteen years of HSK 1–3 classes at a university language centre, trains new teachers).
- Reviewer B: a native Mandarin teacher of adult beginners in Europe (twelve years with HSK-based textbooks).

## What changed

Neither reviewer changed a diagram (both: "ready to ship"). Their notes on the role names were taken into the contract's role definitions (`docs/contracts/aids/README.md`): *object* includes the noun after 是 (Chinese 宾语), *complement* is the Chinese 补语 after the verb, a time or place word is the subject when nothing precedes it and an adverbial after the subject. Their suggestions for lesson texts (a line on the 是 lesson about its object, a separated example on the separable-verbs lesson, a note on 下雨) are content follow-ups for the lessons, not for the diagrams.

## Reviewer A

#### PART 1: Corrections

```json
[]
```

I found no diagram that needs to change before shipping. All 49 reproduce their sentences exactly. Each function word (的 了 吗 呢) is its own block, and every role matches standard 对外汉语 analysis:

- **是 and 在 as verbs:** 是 + 宾语 and 在 + 处所宾语 (3) are labelled predicate + object.
- **Place and time words as subjects:** 桌子上 in the existential sentence (41) and 今天 in 29, 34 and 35 are labelled subject.
- **Complement:** 一下 is correctly a 动量补语 (33).
- **Modifiers without 的:** 你哥哥 (23) and 我妹妹 (11) are split correctly.
- **Unusual but defensible blocks:**
  - 看电影 as one object block suits the phrase-types lesson (26).
  - 去不去 as one predicate block shows the A-not-A form as a unit (36).
  - 请 as *other* (37) is better for beginners than calling it the main verb.

#### PART 2: General notes

- **"object" after 是 (1, 13, 23, 31, 39):** The definition says "what the action reaches," but 是 is not an action. Keep the label, since 宾语 is the standard term. Consider adding a one-line note on the 是 lesson, e.g. "the noun after 是 is also called its object."
- **Cross-language clash:** The Chinese 学生 in 是学生 is an *object*, but the Japanese 学生 in 学生です is a *complement*. Learners who study both will notice. The rules are fixed, so explain it on both lesson pages rather than changing anything.
- **"complement" is a false friend:** Learners who know English grammar expect "complement" to mean the predicate noun, as in "She is *a teacher*." The definition should say "Chinese 补语: what comes *after* the verb to tell the result, degree or how many times."
- **Three kinds of 在:**
  - 3: 在 is the verb, labelled *predicate*.
  - 18 and 27: 在 starts a prepositional phrase, labelled *adverbial*.
  - 14: 正在 is an aspect adverb, labelled *adverbial*.

  All three are correct, and the contrast is pedagogically valuable. A cross-link between these lessons would help.
- **还 in 44 as *adverbial*:** This is correct even though the lesson is about clause linking. Don't relabel it *connector*, because 还 and 也 are adverbs that must follow the subject, and that is exactly what learners get wrong.
- **Small inconsistency in grouping (not an error):**
  - 他家 is one block (10), while 我 + 妹妹 is split (11).
  - 上班 is one block (5), while 下 + 雨 is split (44).

  Each choice is defensible. If the team wants a house style, keep lexicalised units (他家, separable verbs) whole in the lessons not about them.
- **Content note on 5:** The separable-verbs example never separates the verb. Consider a second example like 我昨天上了两个小时课 on the lesson page itself. The diagram does not need to change.
- **Verdict:** The set is accurate, consistent and beginner-appropriate. It is ready to ship as is. The only suggested improvements are explanatory glosses for the *object* and *complement* role names.

## Reviewer B

#### Part 1

```json
[]
```

I would not change any of the 49 diagrams. I checked each one against standard 主谓宾/定状补 analysis as taught with HSK materials, and each joined block sequence reproduces its sentence exactly. Some calls looked like possible changes but are correct or defensible as they stand:

- **#3 vs #41 (桌子上).** It is the **object** of the verb 在 in 书在桌子上 and the **subject** of the existential sentence 桌子上有三本书. Both are the standard analysis, and the contrast is worth keeping.
- **#29, #34, #35, #44 vs #32, #49 (今天, 明天, 明年).** A time word is the **subject** when nothing precedes it and an **adverbial** when it follows the subject. This is correct and consistent.
- **#37 请 and #25 请问 as other.** Calling 请 an adverbial would be technically wrong, and calling it a predicate (a pivot verb with an omitted 你) would confuse beginners. "Other" is the least misleading label.
- **#44 还 as adverbial.** "Connector" would also be defensible because the lesson is about clause links. But 还 is an adverb in 状语 position, and the label matches 也 in #16.
- **Merged blocks:** 在家 and 对我 (preposition phrases), 看电影 (a verb-object phrase as object), 去不去, 上班, 五岁 and 二十块. These are all good choices for beginners.

#### Part 2

- **Overall verdict: ready to ship.** The segmentation is clean and consistent. Function words are always separate. Roles follow mainstream Chinese pedagogical grammar.
- **"Object" after 是 (#1, #13, #23, #31, #39).** This is correct for Chinese (宾语). But the same app labels 学生 in 学生です as **complement**. A learner studying both languages will see the same kind of predicate noun labelled two ways. A one-line note on the 是 lesson would help, for example: "in Chinese grammar the noun after 是 counts as its object."
- **"Complement" is the most confusing role name.** Chinese 补语 (#33 一下) is a result, degree or quantity element after the verb. It is neither the English "subject complement" nor the Japanese noun before です. A tooltip or glossary entry per language is strongly advisable.
- **"Particle" covers several different things:** aspect markers (了 过 着), sentence-final particles (吗 吧 呢 了₂) and structural 的. That is fine for the diagram. The 了 lessons (#22, #24, #45, #46) should say in prose which 了 is shown, because the label alone can't distinguish them.
- **Weather verbs: 雨 in 下雨 (#44) as object.** This is grammatically right but will surprise Europeans, who think of rain as the subject. A short note in that lesson would prevent questions.
- **Position decides the role.** The app shows time and place words in different roles depending on where they stand. This is pedagogically valuable, so the subject and adverbial lessons should state that rule explicitly.
- **Unseparated separable verbs (#5 上班).** Showing the verb as one predicate block is right here. If a later lesson shows a separated form such as 上了一天班, the parts should then be drawn as predicate, particle, complement and object.
- **No error patterns.** There were no repeated mistakes to correct. The only recurring issue is cross-language terminology (object vs complement), and it belongs in a glossary, not in the diagrams.
