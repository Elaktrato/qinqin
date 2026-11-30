# OpenJLPT levels: sample for the teacher review (task A)

Branch `feature/v090-openjlpt-levels`. Old = the packs on `feature/v0.9.0` at 2964163e (the #219/#350 estimate and
kanjiapi.dev's kanji list); new = this branch (Jonathan Waller's levels via OpenJLPT 0d1d341). Source says where
the new level comes from:

- **Waller**: Waller's word or kanji list, unchanged.
- **core**: `scripts/jlpt-words/core.tsv` (632 N5/N4 textbook words, teacher-reviewed in #219/#350); it is applied
  before Waller's level. The Waller column shows Waller's own level for comparison.
- **Waller word**: a jōyō kanji missing from Waller's kanji lists, placed at the level of the easiest Waller word
  that uses it (OpenJLPT's `supplementary` placement, kept because the level comes from Waller).
- **KANJIDIC2**: qinqin's gap fill (old pre-2010 JLPT level, else school grade).
- **estimate**: qinqin's estimate (Jiten frequency rank with the cuts fitted on Waller's levels, JMdict priority,
  kanji, floors); the word is not on Waller's lists.

Questions for the reviewers: are the new levels plausible for a learner; where the core overrides Waller (週, 円,
ジュース, 自分, 半分), which is better; are the estimated words (not on Waller's lists) at sensible levels, and should
they be in a JLPT list at all?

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
| 俺 おれ | ≈ N3 | ≈ N1 | Waller | N1 |
| 微妙 びみょう | ≈ N4 | ≈ N3 | Waller | N3 |
| 先輩 せんぱい | ≈ N4 | ≈ N4 | Waller | N4 |
| 平気 へいき | ≈ N4 | ≈ N2 | Waller | N2 |
| 程度 ていど | ≈ N3 | ≈ N3 | Waller | N3 |
| 確実 かくじつ | ≈ N3 | ≈ N3 | Waller | N3 |
| 直前 ちょくぜん | ≈ N3 | ≈ N2 | Waller | N2 |
| 抵抗 ていこう | ≈ N2 | ≈ N3 | Waller | N3 |
| 慎重 しんちょう | ≈ N3 | ≈ N3 | Waller | N3 |
| 殺す ころす | ≈ N3 | ≈ N3 | Waller | N3 |
| 急性 きゅうせい | ≈ N3 | ≈ N3 | estimate | — |
| 麻薬 まやく | ≈ N3 | ≈ N3 | estimate | — |
| 名目 めいもく | ≈ N3 | ≈ N3 | estimate | — |
| 情けない なさけない | ≈ N3 | ≈ N3 | estimate | — |

(The #219 fix wave had already put the problem words into the core list; Waller agrees with the core on all of them.)

### Where the core and Waller differ (the core wins; 49 words in all)

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| 週 しゅう | ≈ N5 | ≈ N5 | core | N3 |
| 円 えん | ≈ N5 | ≈ N5 | core | N3 |
| ジュース | ≈ N5 | ≈ N5 | core | N3 |
| 分 ふん | ≈ N5 | ≈ N5 | core | N1 |
| 自分 じぶん | ≈ N4 | ≈ N4 | core | N5 |
| 半分 はんぶん | ≈ N4 | ≈ N4 | core | N5 |

### Words that moved with Waller's levels (sampled evenly from the 4,261 changed words)

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| やる (遣る) | ≈ N3 | ≈ N5 | Waller | N5 |
| 植える うえる | ≈ N1 | ≈ N4 | Waller | N4 |
| 居眠り いねむり | ≈ N1 | ≈ N3 | Waller | N3 |
| 悪化 あっか | ≈ N3 | ≈ N1 | Waller | N1 |
| 判決 はんけつ | ≈ N3 | ≈ N1 | Waller | N1 |
| 経る へる | ≈ N3 | ≈ N1 | Waller | N1 |

### New in the list (2,312 words, mostly Waller's) and dropped from it (2,314 estimated words)

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| ハイキング | not listed | ≈ N3 | Waller | N3 |
| 墨 すみ | not listed | ≈ N2 | Waller | N2 |
| 一概に いちがいに | not listed | ≈ N1 | Waller | N1 |
| 骨董品 こっとうひん | not listed | ≈ N1 | Waller | N1 |
| 時間帯 じかんたい | ≈ N3 | not listed | — | — |
| 修羅場 しゅらば | ≈ N1 | not listed | — | — |

The list stays at about 10,000 words (the commonly cited N1 size): Waller's 7,7xx words come in, so the estimate keeps
only its most frequent words (Jiten rank ≤ 6,087 instead of ≤ 10,466) and about 2,300 estimated words drop out.

### Estimated words (not on Waller's lists)

| Word | Old | New | Source | Waller |
|---|---|---|---|---|
| ない (無い) | ≈ N4 | ≈ N4 | estimate | — |
| 勝手に かってに | ≈ N4 | ≈ N4 | estimate | — |
| 苦しみ くるしみ | ≈ N3 | ≈ N3 | estimate | — |
| 魔法 まほう | ≈ N3 | ≈ N3 | estimate | — |
| サイト | ≈ N3 | ≈ N2 | estimate | — |
| 自力 じりき | ≈ N3 | ≈ N1 | estimate | — |
| 持ち歩く もちあるく | ≈ N2 | ≈ N1 | estimate | — |

## Kanji

55 kanji changed level, all jōyō kanji missing from Waller's lists that now take the level of the easiest Waller word
using them; Waller's 2,211 kanji are the same as kanjiapi.dev's and did not move.

| Kanji | Old | New | Source | Note |
|---|---|---|---|---|
| 分 | N5 | N5 | Waller word | 自分, 半分 (N5) |
| 誰 | N1 | N5 | Waller word | 誰 (N5) |
| 丈 | N1 | N5 | Waller word | 大丈夫 (N5) |
| 無 | N3 | N5 | Waller word | 無くす (N5) |
| 貼 | N1 | N5 | Waller word | 貼る (N5) |
| 坊 | N2 | N4 | Waller word | 赤ん坊, 寝坊 (N4) |
| 凄 | N1 | N4 | Waller word | 凄い (N4) |
| 痩 | N1 | N4 | Waller word | 痩せる (N4) |
| 頃 | N1 | N3 | Waller word | 頃, 近頃 (N3) |
| 的 | N3 | N3 | Waller word | 目的 (N3) |
| 畑 | N2 | N3 | Waller word | 畑 (N3) |
| 謎 | N1 | N3 | Waller word | 謎 (N3) |
| 鍋 | N1 | N3 | Waller word | 鍋 (N3) |
| 枕 | N1 | N2 | Waller word | 枕 (N2) |
| 餅 | N1 | N2 | Waller word | 餅 (N2) |
| 俺 | N1 | N1 | Waller word | 俺 (N1) |
| 鍵 | N1 | N1 | KANJIDIC2 | grade 8; Waller writes the word in kana (かぎ, N5) |
| 箸 | N1 | N1 | KANJIDIC2 | grade 8; Waller writes the word in kana (はし, N5) |
| 椅 | N1 | N1 | KANJIDIC2 | grade 8; Waller writes 椅子 in kana (いす, N5) |
| 岡 | N3 | N3 | KANJIDIC2 | grade 4 (OpenJLPT has N1) |
| 暑 | N1 | N1 | Waller | Waller's own kanji level (暑い is an N5 word) |
| 嫌 | N1 | N1 | Waller | Waller's own kanji level (嫌い is an N5 word) |
| 傘 | N1 | N1 | Waller | Waller's own kanji level |

Kanji level counts: old N5 80, N4 166, N3 377, N2 369, N1 1,395; new N5 84, N4 169, N3 393, N2 398, N1 1,343
(2,387 both).
