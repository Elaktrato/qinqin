# OpenJLPT levels: sample for the teacher review (task A)

Branch `feature/v090-openjlpt-levels`, after the teacher review of 2026-11-30 was applied. Old = the packs on
`feature/v0.9.0` at 2964163e (the #219/#350 estimate and kanjiapi.dev's kanji list); new = this branch (Jonathan
Waller's levels via OpenJLPT 0d1d341, the core list, the reviewed overrides, the estimate). Source says where the new
level comes from:

- **override**: `scripts/jlpt-words/overrides.tsv`, reviewed corrections at any level (teacher review 2026-11-30),
  applied first. The Waller column shows Waller's own level for comparison.
- **core**: `scripts/jlpt-words/core.tsv` (629 N5/N4 textbook words, teacher-reviewed in #219/#350), applied before
  Waller's level.
- **Waller**: Waller's word or kanji list, unchanged.
- **compound**: an estimated word made of listed words, at its hardest part's level (お + 部屋).
- **estimate**: qinqin's estimate (Jiten frequency rank with the cuts fitted on Waller's levels, JMdict priority,
  kanji, floors); the word is not on Waller's lists.
- Kanji: **Waller word** (a kanji missing from Waller's kanji lists, at the level of the easiest Waller word written
  with it, when that is N3 or harder and the word is not usually written in kana), **KANJIDIC2** (qinqin's gap fill:
  old pre-2010 JLPT level, else school grade), **override** (a recorded correction).

## Words

### The earlier problem words and the #219 review's spot samples

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| 嫌い きらい | ≈ N5 | ≈ N5 | core | N5 |
| 暑い あつい | ≈ N5 | ≈ N5 | core | N5 |
| 銀行 ぎんこう | ≈ N5 | ≈ N5 | core | N5 |
| 誕生日 たんじょうび | ≈ N5 | ≈ N5 | core | N5 |
| 大丈夫 だいじょうぶ | ≈ N5 | ≈ N5 | core | N5 |
| 誰 だれ | ≈ N5 | ≈ N5 | core | N5 |
| 綺麗 きれい | ≈ N5 | ≈ N5 | core | N5 |
| 傘 かさ | ≈ N5 | ≈ N5 | core | N5 |
| 箸 はし | ≈ N5 | ≈ N5 | core | N5 |
| 鍵 かぎ | ≈ N5 | ≈ N5 | core | N5 |
| 結婚 けっこん | ≈ N5 | ≈ N5 | core | N5 |
| 机 つくえ | ≈ N5 | ≈ N5 | core | N5 |
| 冷蔵庫 れいぞうこ | ≈ N5 | ≈ N5 | core | N5 |
| 野菜 やさい | ≈ N5 | ≈ N5 | core | N5 |
| 天気 てんき | ≈ N5 | ≈ N5 | core | N5 |
| 部屋 へや | ≈ N5 | ≈ N5 | core | N5 |
| 環境 かんきょう | ≈ N3 | ≈ N3 | Waller | N3 |
| 影響 えいきょう | ≈ N4 | ≈ N3 | Waller | N3 |
| 経済 けいざい | ≈ N3 | ≈ N4 | Waller | N4 |
| 俺 おれ | ≈ N3 | ≈ N3 | override | N1 |
| 微妙 びみょう | ≈ N4 | ≈ N3 | Waller | N3 |
| 先輩 せんぱい | ≈ N4 | ≈ N4 | Waller | N4 |
| 平気 へいき | ≈ N4 | ≈ N2 | Waller | N2 |
| 程度 ていど | ≈ N3 | ≈ N3 | Waller | N3 |
| 確実 かくじつ | ≈ N3 | ≈ N3 | Waller | N3 |
| 直前 ちょくぜん | ≈ N3 | ≈ N2 | Waller | N2 |
| 抵抗 ていこう | ≈ N2 | ≈ N3 | Waller | N3 |
| 慎重 しんちょう | ≈ N3 | ≈ N3 | Waller | N3 |
| 殺す ころす | ≈ N3 | ≈ N3 | Waller | N3 |
| 急性 きゅうせい | ≈ N3 | ≈ N1 | override | — |
| 麻薬 まやく | ≈ N3 | ≈ N1 | override | — |
| 名目 めいもく | ≈ N3 | ≈ N1 | override | — |
| 情けない なさけない | ≈ N3 | ≈ N3 | estimate | — |

### The core list against Waller

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| 週 しゅう | ≈ N5 | ≈ N5 | core | N3 |
| 円 えん | ≈ N5 | ≈ N5 | core | N3 |
| ジュース | ≈ N5 | ≈ N5 | core | N3 |
| 分 ふん | ≈ N5 | ≈ N5 | core | N1 |
| 自分 じぶん | ≈ N4 | ≈ N5 | Waller (out of the core) | N5 |
| 半分 はんぶん | ≈ N4 | ≈ N5 | Waller (out of the core) | N5 |
| 答える こたえる | ≈ N4 | ≈ N5 | Waller (out of the core) | N5 |

### Reviewed overrides (sample of 43)

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| 枚 まい | ≈ N3 | ≈ N5 | override | N1 |
| 冊 さつ | ≈ N2 | ≈ N5 | override | N1 |
| 回 かい | ≈ N4 | ≈ N5 | override | N3 |
| 歳 さい | ≈ N4 | ≈ N5 | override | N1 |
| 階 かい | ≈ N3 | ≈ N5 | override | N1 |
| 日本人 にほんじん | ≈ N3 | ≈ N5 | override | — |
| ない (無い) | ≈ N4 | ≈ N5 | override | — |
| ころ (頃) | ≈ N4 | ≈ N5 | override | N3 |
| たち (達) | ≈ N4 | ≈ N5 | override | — |
| おばあちゃん | ≈ N3 | ≈ N4 | override | — |
| さま (様) | ≈ N4 | ≈ N4 | override | N1 |
| ほう (方) | ≈ N4 | ≈ N4 | override | N3 |
| 一口 ひとくち | ≈ N3 | ≈ N4 | override | — |
| 自信 じしん | ≈ N4 | ≈ N3 | override | N1 |
| 勝手に かってに | ≈ N4 | ≈ N3 | override | — |
| 放課後 ほうかご | ≈ N3 | ≈ N3 | override | — |
| 所詮 しょせん | ≈ N3 | ≈ N1 | override | — |

### Compounds and inflected forms (estimate rules)

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| お部屋 おへや | ≈ N3 | ≈ N5 | compound (お + 部屋) | — |
| また今度 | ≈ N3 | ≈ N4 | compound (また + 今度) | — |
| 久しぶりに | ≈ N3 | ≈ N4 | compound (久しぶり + に) | — |
| 疲れた | ≈ N3 | not listed | inflected form of 疲れる | — |
| 頑張って | ≈ N3 | not listed | inflected form of 頑張る | — |

### Words that moved with Waller's levels, new and dropped words

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| やる (遣る) | ≈ N3 | ≈ N5 | Waller | N5 |
| 植える うえる | ≈ N1 | ≈ N4 | Waller | N4 |
| 悪化 あっか | ≈ N3 | ≈ N1 | Waller | N1 |
| 判決 はんけつ | ≈ N3 | ≈ N1 | Waller | N1 |
| ハイキング | not listed | ≈ N3 | Waller | N3 |
| 一概に いちがいに | not listed | ≈ N1 | Waller | N1 |
| 時間帯 じかんたい | ≈ N3 | not listed | — | — |

The list stays at about 10,000 words (the commonly cited N1 size): Waller's words come in, so the estimate keeps only
its most frequent words (Jiten rank ≤ 6,087 instead of ≤ 10,466); 4,226 words changed level, 2,312 came in and 2,322
went out.

### Estimated words (not on Waller's lists)

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| 魔法 まほう | ≈ N3 | ≈ N3 | estimate | — |
| サイト | ≈ N3 | ≈ N2 | estimate | — |
| 自力 じりき | ≈ N3 | ≈ N1 | estimate | — |

## Kanji

44 kanji changed level: 43 kanji missing from Waller's lists (OpenJLPT's `supplementary` kanji: jōyō by OpenJLPT's
count, though 凄 is not jōyō) now take the level of the easiest Waller word written with them, at N3 or harder, and 暑
is a recorded override. Waller's 2,211 kanji are the same as kanjiapi.dev's and did not move otherwise.

| Kanji | Old | New | Source | Note |
|---|---|---|---|---|
| 分 | N5 | N5 | KANJIDIC2 | old 4級; its Waller words are N5 (learnt in kana or as words) |
| 誰 | N1 | N1 | KANJIDIC2 | grade 8; the word 誰 is N5, but N5/N4 words do not place kanji |
| 丈 | N1 | N1 | KANJIDIC2 | 大丈夫 is N5 |
| 無 | N3 | N3 | KANJIDIC2 | 無くす is usually written in kana |
| 貼 | N1 | N1 | KANJIDIC2 | 貼る |
| 坊 | N2 | N2 | KANJIDIC2 | 赤ん坊, 寝坊 are N4 |
| 凄 | N1 | N1 | KANJIDIC2 | 凄い is usually written in kana; not jōyō |
| 痩 | N1 | N1 | KANJIDIC2 | 痩せる is N4 |
| 僅 | N1 | N1 | KANJIDIC2 | 僅か is usually written in kana |
| 籠 | N1 | N1 | KANJIDIC2 | 籠 (かご) is usually written in kana |
| 頃 | N1 | N3 | Waller word | 頃, 近頃 (N3) |
| 謎 | N1 | N3 | Waller word | 謎 (N3) |
| 鍋 | N1 | N3 | Waller word | 鍋 (N3) |
| 畑 | N2 | N3 | Waller word | 畑 (N3) |
| 枕 | N1 | N2 | Waller word | 枕 (N2) |
| 餅 | N1 | N2 | Waller word | 餅 (N2) |
| 俺 | N1 | N1 | Waller word | 俺 (N1 on Waller's list) |
| 鍵 | N1 | N1 | KANJIDIC2 | grade 8; Waller writes the word in kana (かぎ, N5) |
| 箸 | N1 | N1 | KANJIDIC2 | grade 8; Waller writes the word in kana (はし, N5) |
| 椅 | N1 | N1 | KANJIDIC2 | grade 8; Waller writes 椅子 in kana (いす, N5) |
| 岡 | N3 | N3 | KANJIDIC2 | grade 4 (OpenJLPT has N1) |
| 暑 | N1 | N4 | override | grade 3, old 4級; 暑い is N5 (Waller/OpenJLPT N1) |
| 嫌 | N1 | N1 | Waller | Waller's own kanji level (old 1級) |
| 傘 | N1 | N1 | Waller | Waller's own kanji level (old 1級) |

Kanji level counts: old N5 80, N4 166, N3 377, N2 369, N1 1,395; new N5 80, N4 167, N3 391, N2 397, N1 1,352
(2,387 both).
