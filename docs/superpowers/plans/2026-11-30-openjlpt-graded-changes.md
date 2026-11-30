# OpenJLPT: graded-text changes for the teacher review

Branch `feature/v090-openjlpt-levels`. jlpt-words now takes Jonathan Waller's word levels (via OpenJLPT), and nine of
the fifteen Japanese graded texts (`server/internal/library/sources/graded/texts/ja.json`) went above their level
under the level check (`TestEveryTextIsAtItsLevel`: at least 95 % of the counted words at or under the level, at most
six words above it, and every word above it glossed). Waller places some words higher than the old estimate did:
回 N3, 気がつく N3, 預かる N2, 神様 N2, 行事 N2, 自信 N1. The coordinator decided that Waller's levels stand and the texts
adapt.

The rule for this wave: change only the off-level words, with natural in-level alternatives, and gloss a word where a
gloss is the natural choice. The texts have no English translation and no comprehension questions; title, names and
story are unchanged. After the changes, the check gives the computed level, the share of counted words within it,
and the words still above it (all glossed):

| Text | Level | Before | After |
|---|---|---|---|
| ja-n4-doctor | ≈ N4 | ≈ N4, 回 unglossed | ≈ N4, 98.1 %, above: 回 |
| ja-n4-cooking | ≈ N4 | ≈ N4, 気がつく unglossed | ≈ N4, 95.6 %, above: 作り スープ 気がつく |
| ja-n3-part-time | ≈ N3 | ≈ N3, 使い方 unglossed | ≈ N3, 96.8 %, above: パン屋 使い方 関わる |
| ja-n3-convenience | ≈ N3 | ≈ N3, チケット unglossed | ≈ N3, 97.1 %, above: ぎり チケット |
| ja-n4-wallet | ≈ N4 | ≈ N3 (94.5 %) | ≈ N4, 98.6 %, above: カード |
| ja-n4-trains | ≈ N4 | ≈ N3 (92.2 %) | ≈ N4, 97.2 %, above: カード |
| ja-n4-party | ≈ N4 | ≈ N3 (94.9 %) | ≈ N4, 98.3 %, above: 迎え (glossed as 迎えに行く) |
| ja-n3-festival | ≈ N3 | none (94.6 %) | ≈ N3, 95.9 %, above: 屋台 神様 つながる |
| ja-n3-letter | ≈ N3 | none (90.9 %) | ≈ N3, 95.4 %, above: おばあちゃん 煮物 |

(ぎり in ja-n3-convenience is the segmenter splitting おにぎり, which is glossed; it was there before.)

Questions for the reviewers: is each new sentence natural Japanese at the text's level, does the text still read
well as a whole, and are the new glosses right?

## Glosses only (text unchanged)

| Text | New gloss (word / reading / meaning) | Where |
|---|---|---|
| ja-n4-doctor | 回 / かい / times (counter for occurrences) | 一日三回、ご飯のあとで飲んでください。 |
| ja-n4-cooking | 気がつく / きがつく / to notice | 気がついたときには、魚が少し黒くなっていた。 |
| ja-n3-part-time | 使い方 / つかいかた / how to use | レジの使い方もなかなか分からず、… |
| ja-n3-convenience | チケット / ちけっと / ticket | コンサートのチケットを買ったりすることができる。 |

## Reworded texts

### ja-n4-wallet (≈ N4, story 「さいふ」)

- Before: 家に帰る電車の中で、さいふがないことに**気がついた**。かばんの中を**何度も**探したが、見つからなかった。
- After: 家に帰る電車の中で、さいふがないことが**分かった**。かばんの中を**よく**探したが、見つからなかった。
  (気がつく N3, 何度も N3 → 分かる, よく N5)
- Before: さいふは、お店の人がちゃんと**預かってくれていた**。
- After: さいふは、お店の人が**大切に持っていてくれた**。 (預かる N2 → 大切に持つ N5)
- Glosses: unchanged (カード).

### ja-n4-trains (≈ N4, info 「日本の電車」)

- Before: 日本の電車は**時間が正確で**、ほとんど遅れません。
- After: 日本の電車は、ほとんど**時間に遅れません**。 (正確 N3)
- Before: そのときは、ドアの近くに立たないで、**中のほうへ進むのがマナーです**。
- After: そのときは、ドアの近くに立たないで、**中へ進むのがいいでしょう**。 (ほう "direction" N3; マナー is in no
  level)
- Before: 電車の中では、**電話で話さないのがマナーです。また、大きい声で話すのもよくないと考えられています。**
- After: 電車の中では、**電話で話すのはよくないと考えられています。大きい声で話すのも同じです。** (マナー; the
  teachers' point of the #231 review, "etiquette, not a rule", is kept by 考えられています)
- Glosses: unchanged (カード).

### ja-n4-party (≈ N4, dialogue 「パーティーにさそう」)

- Before: 「**実は**、わたしの家でパーティーをするんです。留学生の友達も何人か来ますよ。」
- After: 「**その日**、わたしの家でパーティーをするんです。留学生の友達も何人か来ますよ。」 (実は N3; the line answers
  「何かあるんですか」 about that Saturday)
- Before: 「ありがとうございます。**楽しみにしています**。」
- After: 「ありがとうございます。**楽しみです**。」 (楽しみにする N3 → 楽しみ N4)
- Glosses: unchanged (パーティー, 迎えに行く).

### ja-n3-festival (≈ N3, info 「夏祭り」)

- Before: もともとは、神様に感謝したり、病気や悪いことが起きないように願ったりするための**行事だった**。
- After: もともとは、神様に感謝したり、病気や悪いことが起きないように願ったりするために**行われていた**。
  (行事 N2)
- New glosses: 神様 / かみさま / god(s), deity; つながる / つながる / to be connected, to bond (in 今でも、祭りは地域の
  人々がつながる大切な機会になっている, unchanged). 屋台 was glossed before.

### ja-n3-letter (≈ N3, a letter 「祖母への手紙」)

おばあちゃん is in no level of Waller's lists and appears four times; addressed to one's own grandmother, おばあさん would
be unnatural, so the word stays in the greeting and in the last mention, is left out where the context makes it
clear, and is glossed.

- Before: **おばあちゃんの**畑でとれた大根は、甘くてとてもおいしかったです。
- After: 畑でとれた大根は、甘くてとてもおいしかったです。 (the sentence before thanks her for the vegetables she
  sent)
- Before: 最近は、料理**にもちょっと自信がついてきました**。**おばあちゃんに**教えてもらった煮物を作ったら、友達に「お店
  の味みたい」とほめられました。
- After: 最近は、料理**も少し上手になってきました**。**前に**教えてもらった煮物を作ったら、友達に「お店の味みたい」とほめ
  られました。 (自信 N1 → 上手 N5; 前に教えてもらった: the reader knows who taught her)
- New gloss: おばあちゃん / おばあちゃん / grandma. 煮物 was glossed before.

## Other files

- `docs/contracts/graded/catalogue.json`: ja-n4-party's length 242 → 239 (the fixture of `GET /api/library/graded`).
- `server/internal/library/sources/graded/texts/REVIEW.md`: a section on this change.

## After the teacher review (2026-11-30)

Both teacher agents found the reworded texts natural except three sentences, and the reviewed level overrides (回 ≈ N5,
おばあちゃん ≈ N4, 達 ≈ N5) made two glosses unnecessary. Applied:

| Text | Before (first wave) | After |
|---|---|---|
| ja-n4-trains | 日本の電車は、ほとんど時間に遅れません。 | 日本の電車は、ほとんど遅れません。 (時間に遅れる is said of people) |
| ja-n4-trains | 電車の中では、電話で話すのはよくないと考えられています。大きい声で話すのも同じです。 | 電車の中では、電話で話したり、大きい声で話したりするのはよくないと考えられています。 |
| ja-n4-wallet | さいふは、お店の人が大切に持っていてくれた。 | さいふは、お店の人が取っておいてくれた。 (大切に持つ is for one's own things; 取っておく is at the level) |
| ja-n3-festival | gloss つながる "to be connected, to bond" | "to come together, to be connected" |
| ja-n4-doctor | gloss 回 | removed (回 ≈ N5 now) |
| ja-n3-letter | gloss おばあちゃん | removed (おばあちゃん ≈ N4 now); the wording stays as reworded |

Check after: ja-n4-doctor ≈ N4 100 %, nothing above; ja-n4-wallet ≈ N4 98.6 % (カード); ja-n4-trains ≈ N4 97.2 % (カード);
ja-n3-festival ≈ N3 95.9 % (屋台 神様 つながる, all glossed); ja-n3-letter ≈ N3 98.5 % (煮物, glossed). No catalogue
fixture length changed (the fixture holds ja-n5-bread and ja-n4-party).
