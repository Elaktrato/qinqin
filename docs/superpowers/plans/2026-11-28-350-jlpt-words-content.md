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

- Ruling: **the register floor takes `derog` but not `fam`** — あいつ, こいつ, そいつ, やがる are `derog` first senses;
  `fam` also tags さん, ちゃん, 君, おじさん, パパ, which beginners learn — cost if wrong: お前 (`fam,male`) needs the
  reviewed list (it has it).
- Ruling: **a floor also binds function words** — the ≈ N4 floor exempts kana pronouns and conjunctions, the register
  floor and `floor.tsv` do not (あいつ is a pronoun, である a copula) — cost if wrong: none seen.
- Ruling: **archaic and obsolete first senses are left out** (`arch`, `obs`; not `dated`: 婦人 stays) — 寇する, ござる,
  也, 看護婦: kana rows of the frequency list matched an old word — cost if wrong: 4 words within the cut.
- Ruling: **no new tie-break for kana rows** — two variants (common-word tag first; the row's text as first reading
  first) were measured on the bundled data: each fixed 梓/葦/鷽 but broke others (へい → 塀, ま → 魔, ふうん → 不運); a
  reviewed `junk.tsv` is used instead — cost if wrong: new mismatches need a junk line.
- Ruling: **lower bounds and junk come from a teacher review of every non-core ≈ N5/N4 word**, not a hand-picked
  stoplist — the #223 finding names 20 words, the corpus skew affects many more — applied: what both teachers flagged
  the same way (a lower bound at the easier of their two levels), and the head teacher's decision on every point where
  they differed or only one raised it — cost if wrong: 649 floors are agent judgments (≈ N4 shrank from 1,475 to 855
  words, close to the cited 700 for N4 alone); a person's review is a follow-up.
- Ruling: **a second pass over the words that entered ≈ N4** — the rank cuts are fitted to the 1,500th listable word,
  so the core additions and junk moved R4 from 2,196 to 2,432 and 169 unreviewed words came in; the same teachers
  reviewed them (115 agreed flags, 21 adjudicated); the cut moved by 14 more ranks after that, and those words were
  covered only by the blind check — cost if wrong: a few unreviewed ≈ N4 words.
- Ruling: **the floors do not move the rank cuts** (floored words stay listable in `fitThresholds`), so applying them
  cannot cascade — cost if wrong: none.
- Ruling: **display forms are fixed in the display-form rule (contract 45), not per word** — the course word, cards,
  lists and search show `lexicon.Entry.Headword()`; the list's `{form, reading}` only finds the entry. Two rules: a
  kanji outside the jōyō table → kana (公用文 and textbook practice: 綺麗, 賑やか, 嬉しい, 鞄, 嘘, 喧嘩 in kana; also
  fixes odd heads like 其れでは → それでは, 嗚呼 → ああ, 薔薇薔薇 → バラバラ), and the prefix 御 in kana where JMdict lists
  that spelling (晩ご飯, Genki's spelling; 晩ごはん is a JMdict form too but kana-ising 飯 has no general rule) — cost if
  wrong: a learner who adds 薔薇 from a text gets a ばら card; an entry page's characters panel follows the shown form,
  so 綺麗 lists no characters (as usually-kana words already do).
- Ruling: **the jōyō list is embedded in Go and TS and in the fixture**, compared in both tests and, in Go, with the
  bundled `joyo-grades` pack plus the four allowed forms 叱 填 剥 頬 (KANJIDIC2 lists 𠮟 塡 剝 頰) — the rule must also
  hold where no levels pack is installed — cost if wrong: 6 KB in each client.
- Ruling: **a word whose head form the import resolves to another entry is named by a form of its own** (駆ける →
  駈ける), approximating the import's ranking — cost if wrong: the derived character 駈 gets a level badge; 1 homograph
  left (位/くらい, the core's くらい).
- Ruling: **anchors take an easiest level and OUT** — the issue asks for the slang and junk findings as anchors, and an
  upper bound cannot express "not easier than N3" — cost if wrong: none.
- Ruling: **the ja-course characters move to their first use**, the #223 rule re-run on the real fill — 24 kanji the new
  ≈ N5/N4 words use came in later sections (同 in n4-weekend for 同じ) — cost if wrong: n5 units introduce more kanji.
- Ruling: **texts are not rewritten** (the coordinator's direction): ja-n4-cooking now fails the graded level check, and
  two course texts exceed four new words; reported below.

## Teacher reviews (agents, 2026-11-28, `claude -p --effort high`, no tools)

**List review** (every non-core ≈ N5/N4 word: 1,446, with the core as context). Personas: A, Sato Yumiko, Tokyo, 18
years of N5–N2 adult courses (Genki, Minna no Nihongo), placement-test lists; B, Kimura Takeshi, Sendai, 22 years of
beginner and intermediate courses (Marugoto, Irodori), graded-reader editor; head teacher, Ishikawa Noriko, head of
curriculum in Tokyo, 25 years. Answers: A 144 JUNK, 738 LATER, 12 N5, 30 MISSING; B 95 JUNK, 484 LATER, 43 N5, 30
MISSING. Agreed: 50 JUNK, 82 LATER, 7 N5, 13 MISSING. The head teacher decided the 1,260 other points: 77 JUNK, 462
LATER (381 N3, 79 N2, 2 N1), 35 N5, 39 ADD. Second pass (169 words that entered ≈ N4): A 13 JUNK, 122 LATER; B 12 JUNK,
103 LATER; 115 agreed, the head teacher decided 21 (one LATER). Every applied line keeps its reason in `floor.tsv`,
`junk.tsv` ("both teachers: …" or "adjudicated: …"); core additions are listed in `core.tsv`'s #350 section.

Not applied: the teachers' "MISSING" words that only one proposed and the head teacher rejected; LATER flags of only
one teacher that the head teacher rejected (most of A's 738). The builder added 鷽/うそ to the junk list: the teachers
saw it as うそ (the display hid the bullfinch) and accepted it as 嘘.

**Blind check** (sample 4: 60 words drawn at random, seed 350112, 15 ≈ N5, 15 ≈ N4, 10 each ≈ N3–N1, shuffled, no
levels). Teachers: A, Fujita Akiko, Tokyo, 15 years of N5–N1 adult courses; B, Nakamura Ken, Fukuoka, 20 years of
N5–N1 adults abroad and in Japan. Same measures as #219:

| Measure | #219 sample 3 | #350 sample 4 |
|---|---|---|
| our ≈ N5/N4 words within one level of the teacher | A 25/30 (83 %), B 24/30 (80 %) | **A 30/30, B 30/30 (100 %)**; exact 21 and 22 |
| teacher N5/N4 words within one level in the list | A 22/22, B 22/22 | A 24/24, B 24/25 |
| our ≈ N3–N1 words within one level | A 27/30, B 21/30 | A 24/30, B 23/30 |
| not a vocabulary word (NONE) | 3 and 5 | 4 and 3 (はずない, 罪を犯す, 本来なら; A also このくらい) |
| teachers agree exactly | 48 of 60 | 52 of 60 |

Applied: はずない, 罪を犯す, 本来なら to `junk.tsv` (both NONE); 武装 (≈ N3, both N1) floor N1; 縁/ふち (≈ N3, N2 and N1)
floor N2. Not applicable: 両側 (ours ≈ N1, both N3): a floor cannot make a word easier, and the core is N5/N4 only.

| Word | Ours | A | B |
|---|---|---|---|
| やましい | ≈ N1 | N1 | N1 |
| 部署（ぶしょ） | ≈ N1 | N2 | N2 |
| 種（しゅ） | ≈ N3 | N2 | N2 |
| 人殺し（ひとごろし） | ≈ N2 | N1 | N1 |
| 勧誘（かんゆう） | ≈ N1 | N1 | N1 |
| 四つ（よっつ） | ≈ N5 | N5 | N5 |
| 撮る（とる） | ≈ N5 | N4 | N4 |
| はずない | ≈ N3 | NONE | NONE |
| 面白い（おもしろい） | ≈ N5 | N5 | N5 |
| 研究（けんきゅう） | ≈ N4 | N4 | N4 |
| この | ≈ N5 | N5 | N5 |
| 感覚（かんかく） | ≈ N3 | N2 | N2 |
| 物言い（ものいい） | ≈ N2 | N1 | N1 |
| レストラン | ≈ N5 | N5 | N5 |
| 学ぶ（まなぶ） | ≈ N4 | N3 | N3 |
| 早い（はやい） | ≈ N5 | N5 | N5 |
| 縁（ふち） | ≈ N3 | N2 | N1 |
| 丁寧（ていねい） | ≈ N4 | N4 | N4 |
| 聞き返す（ききかえす） | ≈ N2 | N2 | N3 |
| うるさい | ≈ N4 | N4 | N4 |
| 両側（りょうがわ） | ≈ N1 | N3 | N3 |
| 承知（しょうち） | ≈ N4 | N3 | N3 |
| けど | ≈ N5 | N4 | N4 |
| 持参（じさん） | ≈ N1 | N2 | N2 |
| 六（ろく） | ≈ N5 | N5 | N5 |
| 顔色（かおいろ） | ≈ N4 | N3 | N3 |
| 方（ほう） | ≈ N4 | N5 | N4 |
| 生活（せいかつ） | ≈ N4 | N4 | N4 |
| 雇う（やとう） | ≈ N3 | N3 | N3 |
| 公害（こうがい） | ≈ N3 | N2 | N2 |
| 罪を犯す（つみをおかす） | ≈ N1 | NONE | NONE |
| 下手（へた） | ≈ N5 | N5 | N5 |
| 育てる（そだてる） | ≈ N4 | N4 | N4 |
| 鍵（かぎ） | ≈ N5 | N5 | N5 |
| 重体（じゅうたい） | ≈ N2 | N1 | N1 |
| 武装（ぶそう） | ≈ N3 | N1 | N1 |
| 作る（つくる） | ≈ N5 | N5 | N5 |
| 日本語（にほんご） | ≈ N5 | N5 | N5 |
| 見える（みえる） | ≈ N4 | N4 | N4 |
| 酸素（さんそ） | ≈ N2 | N2 | N2 |
| 月（つき） | ≈ N5 | N5 | N5 |
| 予知（よち） | ≈ N2 | N1 | N1 |
| 参加（さんか） | ≈ N4 | N4 | N3 |
| 病人（びょうにん） | ≈ N2 | N3 | N3 |
| 誰（だれ） | ≈ N5 | N5 | N5 |
| 条件（じょうけん） | ≈ N4 | N3 | N3 |
| 重要（じゅうよう） | ≈ N4 | N3 | N3 |
| 間（ま） | ≈ N3 | N2 | N2 |
| 名刺（めいし） | ≈ N2 | N3 | N3 |
| やり遂げる（やりとげる） | ≈ N1 | N1 | N2 |
| 案内（あんない） | ≈ N4 | N4 | N4 |
| 誕生日（たんじょうび） | ≈ N5 | N5 | N5 |
| 引き離す（ひきはなす） | ≈ N2 | N1 | N1 |
| 変換（へんかん） | ≈ N1 | N2 | N2 |
| このくらい | ≈ N1 | NONE | N4 |
| 本来なら（ほんらいなら） | ≈ N3 | NONE | NONE |
| ストーリー | ≈ N3 | N3 | N2 |
| 待ち伏せ（まちぶせ） | ≈ N1 | N1 | N1 |
| 短歌（たんか） | ≈ N2 | N1 | N1 |
| 倍（ばい） | ≈ N4 | N3 | N4 |

## Results

| | Before (ee3c1861) | After |
|---|---|---|
| Level sizes | ≈ N5 509, ≈ N4 1,475, ≈ N3 3,778, ≈ N2 2,599, ≈ N1 1,638 | ≈ N5 572, ≈ N4 855, ≈ N3 4,233, ≈ N2 2,725, ≈ N1 1,614 (9,999) |
| Rank cuts | 1,288 / 2,196 / 4,927 / 7,663 / 10,249 | 1,407 / 2,432 / 5,180 / 7,928 / 10,466 |
| Core, floor, junk | 538 / – / – | 632 / 649 / 143 |
| Anchors | 81 of 81 | 106 of 106 (incl. 11 lower bounds, 5 never listed) |
| Import homographs (generator's approximation) | – | 1 (位/くらい) |

Moves by level (entries compared by their levels.json key; 1,393 in all): N4 → N3 423, N3 → N4 178, N2 → N3 175,
N1 → N2 148, N4 → out 126, out → N1 118, N4 → N2 96, N4 → N5 46, N3 → N5 28, N5 → N3 17, out → N2 12, N2 → N5 5,
out → N5 4, N4 → N1 3, N5 → N2 3, N5 → out 3, N3 → out 3, N1 → N5 2, N1 → N4 1, N1 → out 1, N2 → out 1 (the N3 → N4,
out → N1 and N1 → N2 moves follow from the refitted cuts; the second pass and the blind check came after).

## Execution record

1. Plan committed first (f6df6f10).
2. Generator rules: the tests (`listEntry`, the derogatory floor, `min`, `archaic`, `junk list`, `parseFloor`,
   `parseJunk`) were written first and failed on the missing exports, then implemented (f3452073). The anchor
   extension (easiest level, OUT): test first, seen failing, then implemented (in 7c6238c5).
3. Reviews and lists: see "Teacher reviews"; 7c6238c5 (first pass), 342e681c (blind check). Topic labels for the 88
   words that entered ≈ N5–N3: `node scripts/topic-agents.mjs plan ja`, `run ja suggest|a|b|c|d` (batches 44, 45),
   `node scripts/build-topic-labels.mjs` (62eb40dc, 342e681c): ja ≈ N5–N3 100 %.
4. Display rule: the 13 fixture cases first; Go `TestDisplayFormFixture` seen failing (6 cases), then implemented; the
   web implementation was written before running its test (not seen failing). `internal/lookup` `TestResultsCapped`
   used synthetic non-jōyō kanji (U+5400…) and now uses jōyō kanji (5905ce83).
5. Downstream, on a scratch database seeded from `plugins/data` (scratch binary, scratch dir; then the final
   `jlpt-words` re-seeded alone: 0 unknown forms skipped):
   - `TestBundledCourses` pass.
   - `TestBundledCoursesRealFill`: first 24 ja words unplaced (character-later: 同じ, 押す, 絵, 建物, 台所 …); after
     moving 24 kanji to their first use (750871cc): **ja-course 5,657 candidates, 5,657 placed, 0 unplaced** (n5 572,
     n4 854, n3 4,231); zh unchanged (1,892, 0 unplaced). The test still FAILS on the four-new-word rule: n4-work 6
     new words (担当, お客様, 申し訳ありません, お, 持ち, 責任) and n4-hobbies 5 (物語, 絵を描く, 描, 作品, 勝負) — 担当, 責任,
     物語, 作品, 勝負 are ≈ N3 now. Texts not rewritten (reported).
   - Display in the real fill: 晩ご飯, きれい, にぎやか, うそ, それでは.
   - Graded check `TestEveryTextIsAtItsLevel` (realdict, always on) and `…Seeded`: **ja-n4-cooking fails** (computed
     ≈ N3, 94.1 % within; above 作り方, 切り, 焼き, スープ; unglossed 切り): the segmenter reads 切り始めた as the noun
     切り (きり), which the review junked (the teachers judged the particle-like きり). Every other text at its level.

## Downstream fix (the coordinator's second direction, 2026-11-28)

The full Go suite could not stay red, so the downstream texts were edited with the smallest change (the coordinator
asked for it; it holds the text slot here):
- graded `ja-n4-cooking`: 「野菜を切り始めた」 → 「まず野菜を切った」 (切り stays junked; reading 切り始める as 切る + 始める is
  #351); `ja-n3-part-time`: glosses for パン屋 and 関わる (an unglossed above-level word fails the check; 屋 is junked,
  関わる ≈ N2 now), text unchanged.
- ja-course `n4-work` and `n4-hobbies`: 担当, 責任, 物語, 作品, 勝負 replaced or dropped; grammar points kept (お持ちします,
  置いてある; 描きにくい/描きやすい). 4 and 2 new words.
- Two teacher agents (the list-review personas A and B) checked only the changed sentences: all OK except 「本の絵」
  (both: unclear); B's 「本に出てくる人や動物の絵」 applied. Recorded in `server/internal/library/sources/graded/texts/
  REVIEW.md` and `plugins/data/ja-course/REVIEW.md`.
- Re-run on a freshly seeded scratch database: `TestEveryTextIsAtItsLevel` pass (ja-n4-cooking ≈ N4, 95.6 %),
  `TestEveryTextIsAtItsLevelSeeded` pass, `TestBundledCoursesRealFill` pass (0 unplaced, every text within four new
  words), `TestBundledCourses` pass.

## Follow-ups (for the handoff)

1. #351: read 切り始める (and other masu-stem + 始める forms) through the lemmatiser.
2. みんな shows as みな: the entry 皆 lists みな first and is usually kana; the display rule takes the first kana
   reading. A list form or a reading-order rule would be a separate change.
3. A person's review of `floor.tsv`, `junk.tsv` and the core additions.
4. 両側 at ≈ N1 (teachers: N3) and other too-hard non-core words: the floor only raises; an upper-bound list would be
   a new rule.

## Gates (2026-11-28, Node 26.13.1)

- Go, full `go vet ./... && go test -count=1 -p 2 ./...`: 66 packages ok; gofmt clean; two failures:
  `internal/ai TestHostnameResolvingToEmbeddedFormIsRefused` (known, no IPv6) and
  `internal/library/sources/graded TestEveryTextIsAtItsLevel` (ja-n4-cooking, follow-up 1; not fixed by direction).
- Seeded: `TestBundledCourses` pass; `TestBundledCoursesRealFill` 0 unplaced in both courses, fails on the
  four-new-word rule for n4-work and n4-hobbies (follow-up 2); `TestEveryTextIsAtItsLevelSeeded` fails on
  ja-n4-cooking only.
- Web: `check` 0 errors 0 warnings (2,257 files); `build` ok; full vitest 814 files passed (1 skipped), 16,241 tests
  passed, 3 skipped. e2e not run (the change is the display rule, covered by unit tests; no screen changed).
- Scripts: `node --test scripts/*.test.mjs` 244 passed, 1 skipped; `check-sources.mjs` agrees;
  `gen-api-docs.mjs --check` ok; `topic-coverage.mjs` ja ≈ N5–N3 100 %.
