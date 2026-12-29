# Number wordplay (goroawase): review notes

`course.json` (a specialised course of 8 units in 3 sections: how it works, everyday life, memorising) was written for
qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's attribution
and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the writer, 2026-12-25)**, from the brief "ja-goroawase" (ja-wordplay-brief.md): 8 units, 16 notes,
   8 reading texts (no Latin letters), 8 `ja-grammar` lessons, one per unit (`n5-counters`, `n3-tte`, `n4-to-iu`,
   `n4-you-ni-purpose`, `n4-sou-hearsay`, `n4-passive`, `n4-yasui-nikui`, `n3-ba-ii`). Level about JLPT N4–N3. The
   generator checks the brief's limits (words used in a Japanese line of their unit, text length, no Latin letters,
   check sizes).
2. **Two teachers, independently**, with the whole course:
   - `teacher-1`: a native-speaker teacher with a juku background, who checked every wordplay reading and decoded
     every number by hand, with a focus on the history and maths units.
   - `teacher-2`: a native-speaker teacher of N4–N3 learners abroad, with a focus on the readings table, natural
     Japanese and usage warnings.
   They raised 46 items (2 must-fix, the same two from both).
3. **Adjudicator** (an agent acting as the head of a Japanese programme), who decided every item: 44 applied (6 in
   another form, overlaps merged into one fix), 2 rejected, and the teachers' larger additions left for the owner.

The course now has 16 notes (33 pages, 110 examples, 46 quick checks), 46 sentences to build, 8 texts (188–246
characters) and 124 listed words (13–18 a unit, each spelling once). Both tests pass:
`TestBundledSpecialCourses/ja-goroawase`, and the real fill (`TestSpecialCoursesRealFill/ja-goroawase`) places 124 of
124 words, 0 unplaced.

## What the review changed

- **Two errors (both teachers' MUST).** The natto example said "7 July" for 7月10日; it is 10 July. The pager check
  claimed the first pagers showed numbers: the first ones (1968) only beeped, and number display came in 1987, when
  the number codes began. Page 1 now says so, and the check asks what pagers could show from 1987, before kana came
  in. "Before mobile phones" became "before mobile phones were cheap enough for everyone".
- **Readings.** The native numbers are explained as the numbers themselves (not "the counter つ"), with the old count
  ひい・ふう・みい・よう・いつ・むう・なな・やあ・ここの・とお. The 0–10 table adds the rarer stretches the course uses later
  ((あい), (ふう), (す), (る), (なっ), (て)), marked as such. The rules page shows long vowels and っ with 0840 おはよう and
  710 なっとう, and adds a fourth freedom, the slipped-in ん (710 なんと). 0は「れい」や「ゼロ」と読みます (a reading in
  kana, not 零); the child counts 「ひとつ、ふたつ…」と、十まで; the text says 0 looks like アルファベットのオー; 39 is
  romanised *san kyū* like the other digits.
- **The famous ones.** さみしい is a casual way to say さびしい, both written 寂しい. 4649 sounds a little retro now, and
  夜露死苦 is explained as a manga joke spelling, never used in real messages. 39 example: サンキューのつもりで39と書きました.
  Unlucky 4: hospitals skip room numbers with a 4 in them (104, 204…), and the gift custom is hedged (贈り物では、四つの
  セットを避ける人が多いです, in the note and the build). 7 is lucky from 七福神 as well as "lucky seven". The って check
  moved to the greetings note, where its sentence is.
- **Days, phones, pagers.** 耳の日 shares 3 March with ひな祭り; 納豆の日 "has been kept all over Japan since 1992 by the
  national natto association" (not "a national day"). The radio presenter says お待ちしています and asks
  猫派ですか、犬派ですか. Prices: Japan prefers 8 to 9 at the end, perhaps from 末広がり (hedged). Car plates: the
  popular numbers (1, 7, 8, 8888…) are drawn by lottery everywhere, 1122 and 2525 only in some regions. 0123 "just counts
  up" and is no longer called invented; it still names no company. The bakery text reads 8で「パ」、2で…「ン」は無理か and
  says that 4182 is also the dentist's よい歯に. 母の世代にとって、ポケベルは懐かしいものだそうです (example and build).
- **History and maths.** 1543: 以後よさんか、鉄砲伝来, with よさん read as 予算 in many books (以後予算なくなる). 1185 is
  also the year of 壇ノ浦. Textbooks: 鎌倉幕府の始まりを1185年とするものが多いです, a new example for 説, and the daughter
  says 1185年が多いよ instead of an absolute. Pi: 円周率の3.14159265は、「産医師異国に向こう」で覚えます. The text says
  ルート2とルート3の語呂合わせを…言ってみた. 九九 is now "not wordplay, but the same trick of short readings", and the
  example says 覚え方の工夫.
- **Make your own.** ご苦労さん is said to people below you; to a boss or a teacher, お疲れさまです. The owl text says
  梟は「不苦労」に通じる (a pun, not a real spelling).
- **Words.** Cards ウグイス and フクロウ (katakana, as everyday writing and the mnemonic have them) replace 鶯 and 梟; the
  text keeps 梟 for the 不苦労 pun. 零|れい was dropped (above the level, and no longer in a line).

## Word cards (step 4b)

The real fill with `QINQIN_COURSE_GLOSSES=1` was run and every gloss line read. `避ける` (first gloss "to avoid
(physical contact with)") now shows "to avoid", `鍵` (the unit's bike lock) "key; lock", `フクロウ` "owl". Kept from
the writer: `桁` (digit), `将軍` (shogun), `守護` (shugo, military governor), `地頭` (key `j:1421390`, jitō, estate
steward), `肉` (meat) and `おやすみ` (good night) carry a course meaning; `よろしく` names the entry `j:2846370`;
`一夜|ひとよ`, `十|とお` and `丸|まる` pin the reading. Every other card shows the meant meaning.

## Facts checked on the web

By the writer (December 2026), kept, each with a source that names the date, the reading and who set the day up:
- いい夫婦の日 11/22 (余暇開発センター, 1988), 猫の日 2/22 (猫の日実行委員会 with the pet food association, 1987),
  犬の日 11/1 (ペットフード工業会 and others, 1987), 鼻の日 8/7 (日本耳鼻咽喉科学会, 1961), いい歯の日 11/8
  (日本歯科医師会, 1993), 納豆の日 7/10 (Kansai 1981, national 1992), 野菜の日 8/31 (1983), 救急の日 9/9 (厚生省,
  1982): bestcalendar.jp day pages, city of Kashiwa. 耳の日 3/3 (み・み): MHLW web magazine. 肉の日 2/9 and the 29th of
  every month: bestcalendar.jp and supermarket campaign listings.
- Pager codes 14106, 724106, 0906, 0840, 0833, 4649, 39, 8181; peak about 1994–96 with over ten million contracts;
  the last pager service ended 30 September 2019: J-CAST (2019), FUN! JAPAN, japanesewithanime.com. 3341 さみしい:
  All About.
- History: 794 鳴くよウグイス平安京, 710 なんと…平城京 (adjective varies by source: 素敵な, 立派な, 見事な), 1549
  以後よく広まるキリスト教, 1543 以後よさん (the rest of the sentence varies), 1192 いい国 / 1185 いい箱, and why
  textbooks now give 1185 (守護・地頭 in 1185, shogun title in 1192): studychain.jp, bestjuku.com,
  eleschool-compass.com, Bunshun, Toyo Keizai.
- Maths: √2 一夜一夜に人見頃, √3 人並みにおごれや (奢れや), π 産医師異国に向こう (3.14159265); 水兵リーベ僕の船:
  niconico encyclopedia, yomuno.jp, HugKum, All About, bestjuku.com.
- Car plates: 1122, 2525 にこにこ, 7 and 8 popular, popular numbers drawn by lottery: kuruma-news.jp. Room number 4
  avoided in some hospitals and flats: Wikipedia (Tetraphobia).

By the adjudicator, for the review's changes:
- Pagers: from 1968, at first only a beep; number display from 1987 (総務省 白書キッズ「ポケットベルって知ってる?」).
- 希望ナンバー lottery: 1, 7, 8, 88, 333, 358, 555, 777, 888, 1111, 3333, 5555, 7777, 8888 everywhere; 1122, 2525 and
  others only at some offices (国土交通省 関東運輸局, 希望ナンバー page).
- 1543: 以後よさんか、鉄砲伝来 (bestjuku.com) and 以後予算なくなる (studychain.jp, which also gives 1185 for 壇ノ浦).
- 納豆の日: 関西納豆工業協同組合 1981, 全国納豆協同組合連合会 1992 nationwide (bestcalendar.jp).

## Not applied, and why

- √5 富士山麓オウム鳴く (teacher-1, a COULD he called the owner's call): left out; the writer's reason (its unfortunate
  echo) stands, as the owner decided.
- A mother instead of the grandmother in the go-classic text (teacher-1, optional): the grandmother sends codes by
  message, not by pager, and the story works as it is.
- Also left out by the writer: 1853 ペリー来航, 1600 関ヶ原, 645 大化の改新 (sources disagree on the sentence); constants
  such as e (no reliable source); company-specific days and real company phone numbers; 1188 for car plates; claims
  that 39-yen price tags are common.

## Left for the owner

Recommendation in brackets:
- 0120 (フリーダイヤル) and 0570 prefixes, with the wordplay in the digits after them [yes: one page in go-phone].
- いい○○の日 as a November pattern (いい風呂の日 11/26, いい肉の日 11/29), 6月4日 虫歯予防デー, 10月10日 目の愛護デー
  (shape, not sound) [yes, after checking each on the web; a page in go-days].
- Intentional pun prices (4,649円, 1,129円 いい肉) as distinct from 298円, and a "spot it in the wild" page (campaign days,
  shop and product names) [yes, a page in go-phone].
- まる for 0 in times (ひとまるまるまる) and addresses [yes, one line in go-readings].
- 九九's own short readings (ににんがし, さざんがく, はっぱろくじゅうし) [optional, one example in go-math].
- Unlucky car plates that are not issued (42-19, 42-56) [later, only with the exact official list].
- 8020運動 [optional: a number slogan, not a pun].
- More history lines (1868 ひとつやろうや, 1600, 1853) [later: sources disagree].

## Second teacher review (2026-12-29)

A fresh round of agents acting as native-speaker teachers (one per file, not the earlier reviewers) read every item
again, as part of a second review of all Chinese, Japanese and Korean content. They fixed only clear errors (wrong
answers that were also right, false "always/never" claims, wrong readings or translations, wrong facts) and left
matters of taste and larger changes as suggestions for the owner: 4 fixes applied, 5 suggestions not applied.
Every change and suggestion is listed in [`ja/course-ja-goroawase.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ja/course-ja-goroawase.md). Still not reviewed by a person.
