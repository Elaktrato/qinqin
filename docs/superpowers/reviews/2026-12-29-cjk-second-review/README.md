# Second teacher review of Chinese, Japanese and Korean content (2026-12-29)

The owner asked for a second teacher review of every course, grammar lesson and deck. This folder covers Chinese,
Japanese and Korean (other languages were reviewed in other threads; the Kansai-ben course is reviewed after it
merges). One fresh agent per file, each acting as a native-speaker teacher with a stated background, read every item
under the brief in [BRIEF.md](BRIEF.md): fix clear errors in place, leave taste and larger changes as suggestions.

Totals: Chinese 47 fixes / 102 suggestions, Japanese 44 / 102, Korean 32 / 45.
The most common fix was a "wrong answer" in a gap exercise that was in fact also correct; next came explanations
with a false "always" or "never", then a few translations, readings and facts.

An independent checker then read every changed hunk ([verify-round1.md](verify-round1.md)): 1 of 134 corrected, the rest OK.

Checks after the fixes: `node scripts/build-grammar-pack.mjs --pack zh|ja|ko|ko-de --complete` (lessons.json
rebuilt), `go test ./internal/courses ./internal/starter ./internal/deckpacks`, and the real-fill course tests on a
database seeded with zh, ja and ko (same results as develop; ja-course's 55 unplaced words were there before).

| Language | Log | Fixed | Suggestions |
| --- | --- | --: | --: |
| ja | [course-ja-course](ja/course-ja-course.md) | 4 | 8 |
| ja | [course-ja-culture](ja/course-ja-culture.md) | 1 | 5 |
| ja | [course-ja-goroawase](ja/course-ja-goroawase.md) | 4 | 5 |
| ja | [course-ja-keigo](ja/course-ja-keigo.md) | 1 | 5 |
| ja | [course-ja-travel](ja/course-ja-travel.md) | 3 | 6 |
| ja | [course-ja-yakuwarigo](ja/course-ja-yakuwarigo.md) | 1 | 5 |
| ja | [grammar-n1-part-a](ja/grammar-n1-part-a.md) | 5 | 6 |
| ja | [grammar-n1-part-b](ja/grammar-n1-part-b.md) | 6 | 6 |
| ja | [grammar-n2-part-a](ja/grammar-n2-part-a.md) | 2 | 4 |
| ja | [grammar-n2-part-b](ja/grammar-n2-part-b.md) | 6 | 7 |
| ja | [grammar-n3-part-a](ja/grammar-n3-part-a.md) | 2 | 6 |
| ja | [grammar-n3-part-b](ja/grammar-n3-part-b.md) | 4 | 6 |
| ja | [grammar-n4-part-a](ja/grammar-n4-part-a.md) | 1 | 6 |
| ja | [grammar-n4-part-b](ja/grammar-n4-part-b.md) | 1 | 8 |
| ja | [grammar-n5-part-a](ja/grammar-n5-part-a.md) | 1 | 5 |
| ja | [grammar-n5-part-b](ja/grammar-n5-part-b.md) | 2 | 6 |
| ja | [starter-ja](ja/starter-ja.md) | 0 | 8 |
| ko | [course-ko-course](ko/course-ko-course.md) | 0 | 7 |
| ko | [course-ko-culture](ko/course-ko-culture.md) | 7 | 5 |
| ko | [course-ko-travel](ko/course-ko-travel.md) | 1 | 5 |
| ko | [decks-starter-ko](ko/decks-starter-ko.md) | 0 | 5 |
| ko | [grammar-level-1](ko/grammar-level-1.md) | 8 | 6 |
| ko | [grammar-level-2](ko/grammar-level-2.md) | 3 | 4 |
| ko | [grammar-level-3](ko/grammar-level-3.md) | 8 | 7 |
| ko | [grammar-level-4](ko/grammar-level-4.md) | 5 | 6 |
| zh | [course-zh-business](zh/course-zh-business.md) | 3 | 6 |
| zh | [course-zh-course](zh/course-zh-course.md) | 4 | 8 |
| zh | [course-zh-culture](zh/course-zh-culture.md) | 1 | 4 |
| zh | [course-zh-travel](zh/course-zh-travel.md) | 2 | 7 |
| zh | [grammar-hsk-1](zh/grammar-hsk-1.md) | 7 | 11 |
| zh | [grammar-hsk-2](zh/grammar-hsk-2.md) | 3 | 6 |
| zh | [grammar-hsk-3-part-a](zh/grammar-hsk-3-part-a.md) | 2 | 5 |
| zh | [grammar-hsk-3-part-b](zh/grammar-hsk-3-part-b.md) | 4 | 6 |
| zh | [grammar-hsk-4-part-a](zh/grammar-hsk-4-part-a.md) | 1 | 5 |
| zh | [grammar-hsk-4-part-b](zh/grammar-hsk-4-part-b.md) | 1 | 7 |
| zh | [grammar-hsk-5-part-a](zh/grammar-hsk-5-part-a.md) | 4 | 6 |
| zh | [grammar-hsk-5-part-b](zh/grammar-hsk-5-part-b.md) | 6 | 6 |
| zh | [grammar-hsk-6](zh/grammar-hsk-6.md) | 2 | 7 |
| zh | [grammar-hsk-7-9-part-a](zh/grammar-hsk-7-9-part-a.md) | 2 | 7 |
| zh | [grammar-hsk-7-9-part-b](zh/grammar-hsk-7-9-part-b.md) | 5 | 6 |
| zh | [starter-zh](zh/starter-zh.md) | 0 | 5 |

## Round 2: the suggestions (2026-12-29)

A second reviewer per group of logs (a different teacher persona) went through every suggestion above under
[round2/BRIEF.md](round2/BRIEF.md) and applied only those they agreed make the lesson clearly better for a learner
(over-strict rules made accurate, weak exercises made unambiguous, misleading notes and dated examples fixed,
readings made consistent within a file); pure taste, disagreement, owner calls (level moves, row renumbering, new
topics, dictionary or picture changes) and new course vocabulary were skipped, each with a reason. Applied: Chinese
57, Japanese 41, Korean 16. An independent checker then read all 130 hunks ([round2/verify.md](round2/verify.md)):
1 corrected, the rest OK. Logs: [round2/zh](round2/zh/), [round2/ja](round2/ja/), [round2/ko](round2/ko/).
