# Verification of round 2 (round2.diff, 130 hunks)

Checked every hunk. For every changed distractor I opened the gap exercise around it. After the fix below, the build checks pass: `build-grammar-pack.mjs --check --complete` for zh, ja, ko and ko-de, and `go test ./internal/courses ./internal/starter ./internal/deckpacks`.

## Hunks changed (1)

1. **ko-course/course.json, ko-start-sound-changes, palatalisation page (en + de)**
   - Before (round 2): "before an ending or particle 이" / "vor der Endung oder Partikel 이"
   - After: "before a suffix or particle 이" / "vor dem Suffix oder der Partikel 이"
   - Why: The standard rule says palatalisation happens before the 이 of a particle (조사) or a suffix (접미사). In Korean grammar, "ending" means 어미, which is a different category. Both examples are suffixes: in 같이 it makes an adverb, in 해돋이 a noun. So "ending" named the wrong category. The reviewer's goal is kept: 밭이랑 is still excluded.

## Doubtful but kept

- **ja n1-part-a, (よ)うが〜まいが:** the new note says "(the negative volitional 降らなかろうが is also accepted)". This form is real but less standard than まい. The note still contradicts a little the "the pair must be volitional and まい" just before it. Kept because 〜なかろうが is widely used (compare あろうがなかろうが).
- **ja n2-part-a, 以上 / からには:** the new note says "だ is also common in speech (プロだからには)". It is used, but less often than である. Kept.
- **ja n4-part-a, なら:** the new sentence "Do not mix it up with たら either: 寒いだら…" is a little forced, because 寒いだら is a malformed form, not a real たら form. It is not false, so kept.
- **zh hsk-5-part-a, 居然 gap: distractor 反而 → 简直:** "他简直十分钟就做完了" is unidiomatic rather than strictly ungrammatical. It is still clearly wrong, and better than 反而, which was arguably acceptable. Kept.
- **zh hsk-1, hsk1-prefixes-1:** the reading now starts with a capital ("Xiǎo Lǐ …"), while most readings in the file start lowercase. This is cosmetic and right for a name. Kept.

## Checks that passed

- **New distractors confirmed wrong in their gap:**
  - ja: なるかねない, だけに (なども gap)
  - ko: 누구가 (en + de), 길예요 (en + de)
  - zh: 过 ×3 (了 gaps), 地 (啊), 把 (该), 吗 (上), 写了 (写到), 被 (好), 简直 (居然), 众多 (若干名)
  - ko-travel: the wrong answer 서울역에서 가 주세요
- **Several old distractors were arguably correct, so these changes are real fixes:** 吗 in 我不去吗 / 下雨吗, 很 in 明天很早起, 누구 in 누구 전화했어요, 길이요, 反而, 多少名.
- **ko-grammar and ko-grammar-de match.** These changes are in both languages: -지 않다, -다가, ㄹ stems before -는다고, -지 말기로 하다, -(으)ㄹ래요/-(으)실래요, the 누구가 distractor and the 길예요 distractor. The de-only translation change in l3-eul-3 already matches the English "I bought food to eat".
- **Readings match their texts:** ja 雨が, もう空港 / やまぐちさんはもう; zh 李总, 很高, the 租房的年轻人越来越多 tiles, the neutral-tone shang/qu changes, cóngxiǎo, pànfù, Zhōngguórén, kànbìng, 一般.
- **Consistency checks:**
  - "Mr Yamaguchi" is now consistent across n5/n4 (24 occurrences, no Ms).
  - The curly apostrophes match the files (no straight apostrophes left in their translations).
  - Nothing else in the ja-course text depends on 先月, and nothing else in the ko-culture diary depends on 그날.
- **JSON:** all changed files parse.

All other hunks: OK.
