# Japanese course: review notes (#223)

`course.json` (the skeleton of 73 units and the 34 reading texts of ≈ N5–N4) was written for qinqin and **reviewed by
agents acting as native-speaker teachers, not yet by a person**; the manifest's attribution and notice say so. The
owner reviews and corrects it later, in use, as with the grammar lessons. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the builder, 2026-11-28).** Sections and units, their themes (topic ids) and the placement of every
   `ja-grammar` lesson of the level; the units filled on a scratch server with the bundled `jlpt-words`, the Jiten
   frequency ranks, topic labels and JMdict; the kanji each unit introduces taken from the real fill (first use); one
   short text per unit of ≈ N5–N4, checked against the words reached at that point
   (`server/internal/courses/realdata_test.go`).
2. **Two teachers, independently** (`claude -p --effort high`, no tools), with the whole course: every unit's
   topics, grammar lessons, kanji and filled words, and every text with its translation and the check's new words:
   - `ja-teacher-1`: a native Japanese speaker from Tokyo, fifteen years teaching adults at a 日本語学校, JLPT N5–N3.
   - `ja-teacher-2`: a native Japanese speaker from Fukuoka who writes graded readers (多読用の読み物) for beginners
     and teaches at a university, strict about natural Japanese, register and kanji/kana choice.
3. **Adjudicator** (`ja-adjudicator`: the head of curriculum at a Japanese language school in Tokyo), who saw both
   reviews and the facts the builder checked (the fill cannot be moved by hand; grammar lessons stay in their level's
   section; the four-new-word rule) and decided every point.
4. **Applied** by the builder and checked again against the real fill (every text within four new words; one wording
   change after the check: 部長 → 上の人 in n4-work, to stay within four).

## What the review changed

- **Texts.** 31 of the 34 texts were revised: 30 bodies and 30 translations changed (n4-directions, n4-reasons and
  n4-moving were kept).
  - Grammar before its lesson was removed: the passive, ば/たら, hearsay そうだ/らしい and かどうか no longer appear
    before their units; ている and で in the first units were reworded.
  - Each text now shows at least one lesson of its own unit: ます and です (first units), ませんか/ましょう/てください
    (café), てもいい/てはいけない (school), から (weather), より/のほうが and もう/まだ (body), ことにする (plans),
    なければならない/なくてもいい (health), ておく/すぎる (home and meals), てくれる (relationships), そう/でしょう/
    かもしれない (sky and nature), のに (feelings), humble お〜する and てある (work), purpose ように (learning), the
    causative (rules), ようだ/みたいだ (news), 間/までに (family life), やすい/にくい (hobbies).
  - Naturalness: どうぞ before いただきます, 辞書で調べる, 頭がよく働く, 自転車の後ろ, 本屋ができる, 卒業した後,
    はい、おかげさまで; a client gets お客様 and 申し訳ありません; ごはん/晩ごはん, きれい and にぎやか in kana.
  - Translations: いただきます is "thank you for the food", ておく is "in advance", no added words.
- **Unit titles** (≈ N4, to match the words the fill gives them): n4-weekend "Time and timing", n4-skills "Actions",
  n4-health "Body and senses", n4-cooking "Home and meals", n4-gifts "Relationships", n4-weather "Sky and nature",
  n4-work "People at work", n4-school-life "Learning", n4-rules "Law and order", n4-moving "Coming and going",
  n4-questions "Greetings and thanks".
- **Grammar moves.** ≈ N5: masu → this-and-that; wo and to → family; counters → numbers-time; i-adjectives and
  ga-kedo → food. ≈ N4: no-koto → weekend. ≈ N3: sonkeigo → company; kenjougo → greetings; ni-yoru-to → media;
  tte → communication.
- **Not applied, and why.** Moving n4-plain-forms into ≈ N5, n5-mae-ato into ≈ N4 and n3-phase-verbs into ≈ N4:
  a lesson stays in its level's section (the grammar pack's levels); listed as follow-ups. Reordering n5-numbers-time
  before n5-family: not needed once counters moved. n4-tara to n4-health: ば/たら/なら are contrasted together in
  n4-if.

## Follow-ups

- **Grammar pack levels:** consider re-levelling n4-plain-forms to ≈ N5 (n5-kotogadekiru, n5-takotogaaru, n5-tari and
  n5-mae-ato need dictionary and た forms) and n3-phase-verbs to ≈ N4.
- **The estimated word list (#219)** comes from a subtitle/fiction corpus:
  - slang, vulgar and violent words at N5–N4 need a stoplist (あいつ/こいつ/そいつ, やがる, お前, 野郎, くそ, 殺す,
    地獄, 魔法, 鬼, 武器), as do written connectors at N5 (である/だが/しかし);
  - junk entries (寇する, あずさ, あし, てて, 翔る, 生ける, れる, てる, てよ, たる, ども, オーレ, でござる) and bound
    readings (下 もと, 内 ない, 上 じょう, 後 ご, 分 ぶん) should go;
  - core words arrive late: 日本, ください, 時, 分, 週末, まだ, みんな;
  - display forms: 綺麗 → きれい, 賑やか → にぎやか, 晩御飯 → 晩ごはん; 描く is read かく.
- **Topics:** several ≈ N4 units got words off their theme (crime and fantasy in rules, house parts in cooking, time
  adverbs in weekend); better topic labels would help, the titles were changed meanwhile.
- **Kanji balance:** n4-opinions introduces about 50 kanji and n4-questions 2; many ≈ N3 units introduce none,
  because the kanji come with the first unit whose words use them.
- **The checker and the reading lesson:** たり forms (聞いたり → り) and 泣きそう (泣き), humble お持ちします (お, 持ち) are not
  lemmatised; the reading lesson's segmenter also splits kana runs against the words (名前は|アン…, 妹|がい|ます).
  Reported for the reader.
- **≈ N3 texts:** when they are written, check the units before the moved sonkeigo, kenjougo, によると and って for
  early use.

## #350: the new word list (2026-11-28)

The estimated JLPT list was revised (#350: slang, violence and fantasy no easier than ≈ N3, junk entries out, 94
core words added). 24 characters now come earlier, each with the first unit whose words use it (the #223 rule,
re-run on the real fill until stable): 勤 員 (n5-about-me), 段 箱 (n5-this-and-that), 同 (n5-family), 度 号
(n5-numbers-time), 位 台 所 (n5-food), 押 洋 (n5-shopping), 建 関 交 (n5-town), 徒 (n5-school), 庭 (n5-weather),
疲 (n5-body), 絵 (n5-free-time), 折 (n4-directions), 式 (n4-gifts), 制 (n4-school-life), 盗 (n4-rules), 割
(n4-hobbies). Every word is placed again. Two texts went over the four-new-word rule because some words are ≈ N3 now, and were
edited with the smallest change that keeps their grammar point:
- **n4-work** (お〜する, てある): 「お客様の担当をしている」 → 「お客様に物を売る仕事をしている」; 「自分の責任だと思って、次は
  気をつけなさい」 → 「次は気をつけなさい」. 4 new words now (お客様, 申し訳ありません, お, 持ち).
- **n4-hobbies** (やすい/にくい): 「物語の絵」 → 「本に出てくる人や動物の絵」; 「友達と一緒に作品を作って」 → 「友達と一緒に
  絵を描いて」; 「弟と勝負すると」 → 「弟とゲームをすると」. 2 new words now.
- The translations follow.

Checked by two Japanese teacher agents (`claude -p --effort high`, no tools: a Tokyo teacher of N5–N2 adult courses and a Sendai teacher of beginner courses and graded readers), only the changed sentences: every new sentence natural and at N4; both found 「本の絵」 unclear, and teacher B's 「本に出てくる人や動物の絵」 was applied.

## The start section, reworked (2026-12-14)

The owner asked for the same start as the Chinese course: begin before the kanji, explain how Japanese is written and
said, then teach numbers, the first kanji, dates and time, counters and first sentences. It is ten units of explanation
pages, quick checks and sentences to build, with 42 kanji moved forward from ≈ N5 (each still introduced once; the
server's placement of the level words is unchanged, checked with the bundled data).

1. **Draft 1** by the builder, reviewed by `ja-teacher-1` (a native Japanese teacher from Tokyo, 15 years with adult
   beginners; Genki, Minna no Nihongo, Marugoto): 26 suggestions, all applied as the owner chose. Among them: the
   romaji question moved to the end of katakana, numbers between hiragana and katakana, the first phrases as kana
   reading practice, the dates unit split in two, the chart's rows and columns put right, 14日 じゅうよっか and the other
   irregular days, 百 and 千 taught before prices, よにん, とお, the long-vowel spellings, on and kun readings with 人,
   kana and kanji lookalikes (ニ/二, ハ/八, ロ/口), no plural and counters, 本 in the first kanji, 子 instead of 川,
   a lighter pitch-accent page, and あなた, さん and the dropped subject.

2. **The section as built** reviewed by two new teachers: `ja-teacher-2` (Osaka, beginners online and JLPT N5
   preparation, graded readers) and `ja-teacher-3` (Yokohama, adult beginners at a university language centre). Their
   clear errors were fixed: hours are よじ, しちじ, くじ (not "the other reading"); a debatable counting check;
   "every kana is one beat"; the devoicing rule; 090 rather than 〇九〇; パン is katakana; katakana kept in reading
   lines; romaji readings before kana are taught; two half-right wrong options; a family name in the first
   conversation. Their other suggestions were applied: です, でした, じゃありません and か taught in
   the days unit where they first appear, numbers past ten with a counter, simpler examples, まいねん, まる, ななじ,
   Kansai forms, more lookalikes and builds of short phrases instead of split words.

Not done, by design: the N5 grammar lessons stay in ≈ N5 (a section uses one grammar level fully); the start units have
no reading texts. 曜 is for recognising only (the Scripts trainer draws kana, not kanji).

## Second teacher review (2026-12-29)

A fresh round of agents acting as native-speaker teachers (one per file, not the earlier reviewers) read every item
again, as part of a second review of all Chinese, Japanese and Korean content. They fixed only clear errors (wrong
answers that were also right, false "always/never" claims, wrong readings or translations, wrong facts) and left
matters of taste and larger changes as suggestions for the owner: 4 fixes applied, 8 suggestions not applied.
Every change and suggestion is listed in [`ja/course-ja-course.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ja/course-ja-course.md). Still not reviewed by a person.
