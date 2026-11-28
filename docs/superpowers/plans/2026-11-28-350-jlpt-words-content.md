# #350 — jlpt-words (approximate): slang and violence at ≈ N5–N4, junk entries, late core words, display forms

Milestone v0.9.0. Branch `feature/v090-350-jlpt-words-content` from `feature/v0.9.0` (ee3c1861). Holds the
text-heavy slot (teacher reviews with `claude -p --effort high`, no tools).

Inputs read: the brief, the v0.9.0 plan, the issue and both comments (#223's ja teachers; #231's level check), the
#219 plan with its fix wave (`2026-11-27-219-jlpt-words.md`), the generator `scripts/prepare-jlpt-words.mjs` and its
lists (`scripts/jlpt-words/core.tsv`, `grammar.tsv`, `anchors.tsv`), `plugins/data/ja-course/REVIEW.md` (the longer
finding list), the #223 and #231 plans, the display-form rule (`docs/contracts/frequency/README.md`,
`display-form.json`, `lexicon.DisplayForm`, `lib/entry/displayForm.ts`) and the sense contract of #345/#346.

## Diagnosis (bundled data, before)

| Word | Why it is where it is |
|---|---|
| あいつ, こいつ, そいつ (≈ N5) | kana pronouns (function words, no ≈ N4 floor); first sense `derog,fam,uk`: the register floor knew `vulg sl col` but not `derog` |
| やがる (≈ N5) | auxiliary verb, first sense `derog` |
| 殺す (≈ N4), 魔法, 地獄, 鬼, 武器 (≈ N4) | no JMdict register tag; frequent in Jiten's subtitle/fiction corpus and newspaper-common (lift) |
| 寇する (≈ N4) | Jiten's こうする (rank 627) matched the obsolete 寇する (first sense `obs`) |
| あずさ (≈ N4) | Jiten's あずさ (rank 44, a name in fiction) matched 梓 (a tree, `uk`) by the kana-first tie-break; 葦/あし, 鷽/うそ, 糞/ふん, 父/てて the same |
| 翔る | the importer resolves the list's 駆ける/かける to the entry 翔る (1570710 also lists 駆ける, with a priority) |
| 日本, ください, 時, 分, 人気, 大好き, そう (≈ N4) | not in the core list; outside the core nothing is ≈ N5 |
| 綺麗, 賑やか, 晩御飯 | the core sets the level; the shown form is the display-form rule's (the course word is `lexicon.Entry.Headword()`), and JMdict's first form is 綺麗 / 賑やか / 晩御飯 with no `uk` on the first sense |

## What

1. **Register:** the floor also takes `derog` first senses; a reviewed lower bound list (`floor.tsv`) for words
   without a tag (殺す, 魔法 …).
2. **Junk:** archaic and obsolete first senses are left out; a reviewed list (`junk.tsv`) for the rest.
3. **Core:** 日本, ください, 時 (とき, じ), 分 (ふん), 人気, 大好き, そう and the other teacher finds join `core.tsv`
   and `anchors.tsv`.
4. **Display forms at the source:** the display-form rule (contract `frequency/display-form`, contract 45) shows a
   Japanese word whose best written form has a kanji outside the jōyō table in kana (綺麗 → きれい, 賑やか → にぎやか),
   and prefers the form that writes the honorific prefix 御 in kana when the entry lists one (晩御飯 → 晩ご飯).
5. **Importer homographs:** the list names an entry by a written form only that entry has when its head form is shared.
6. **Regenerate**, report moves per level; **blind teacher check** (2 teachers, a fresh random sample) against
   #219's 80–83 %; **downstream**: `TestBundledCourses`, the real fill on a scratch database, the graded level check.

## Tasks

1. Plan (this file).
2. Generator rules, test first (register floor, archaic drop, `floor.tsv`, `junk.tsv`, unique key).
3. Teacher review of the non-core ≈ N5/N4 words → `junk.tsv`, `floor.tsv`, core additions, anchors.
4. Display-form rule, contract 45 (fixture, Go, web), test first.
5. Regenerate the pack; server counts; topic coverage; downstream checks.
6. Blind teacher check; notes here.
7. Docs (sources, wiki, NEXT.md), gates.

## Rulings

(filled in as decided; see below)

## Execution record

(filled in as done)
