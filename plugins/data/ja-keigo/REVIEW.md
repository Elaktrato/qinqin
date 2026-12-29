# Keigo and business Japanese: review notes

`course.json` (a specialised course of 18 units in 4 sections: the map of keigo, 尊敬語, 謙譲語 and keigo at work) was
written for qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's
attribution and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the builder, 2026-12-23).** Sections, units, notes, build items, checks and one short dialogue, email or
   text per unit, for learners at about JLPT N4. Each unit lists its own words (`words`), looked up in JMdict on the
   server; five `ja-grammar` lessons are reused (n4-o-ninaru-o-suru, n3-sonkeigo, n3-kenjougo, n3-sasete-kudasai,
   n2-kaneru). Every listed word was checked against a real fill (`TestSpecialCoursesRealFill`).
2. **Two teachers, independently**, with the whole course:
   - `ja-teacher-1`: a native speaker who trains new company employees (新入社員研修) in business manners and keigo.
   - `ja-teacher-2`: a native speaker who teaches business Japanese to foreign professionals, strict about the
     文化審議会 guidelines (敬語の指針) and about natural register.
   They raised 136 items (17 must-fix).
3. **Adjudicator** (`ja-adjudicator`: the head of curriculum at a business-Japanese school in Tokyo), who decided every
   item: 125 applied (some in another form), 5 rejected, 6 larger additions left for the owner.

## What the review changed

- **Rules.** The "no お/ご on your own things" rule now allows them on your own action toward someone (ご連絡いたします).
  させていただく is explained as the speaker's benefit, with the permission it implies. Unit 7 splits humble verbs into
  those that raise the receiver and 丁重語, and tells 申す from 申し上げる. The さ入れ rule was reworded so it no longer
  produces the mistake.
- **Inside and outside.** A colleague named to an outsider takes おります with the outside context (部長の田中は今…);
  an outsider is 山田様でいらっしゃいますね, not でございますね; a boss who has not come in is 出社しておりません.
- **Set phrases.** 初めまして opens an introduction; お疲れ様です is for people in your own company; the end-of-day check
  asks for お疲れ様でした. わたくし is introduced in Unit 1. Unit 4's special forms add お休みになる, お見えになる,
  お越しになる and お召しになる.
- **Romaji and English.** No hyphen after お/ご (gorenraku, like gozonji); British floor numbering (一階 = ground floor).
- **Word cards.** Added ただいま, 先日, 誠に, いかが, 申し訳ございません, 連絡先, 先方, 引き継ぐ, 名刺入れ, 出社, 在庫;
  moved 御社, 取引先, どちら様, お越しになる; dropped 目下, ご飯, 申し訳ない, 発表, 商事, お世話になる. 144 words, all
  found in JMdict.
- **Not applied, and why.** Five items were rejected as already correct (among them こちらがコーヒーでございます and plain
  休み in 休みをいただいております, which follows Unit 2's own お/ご rule; a caveat says learners will hear お休み).

## Left for the owner

Added after the review (the adjudicator's four "yes" items): 差し上げる in Unit 7's humble list, with the 〜てさしあげる
caution (offer お〜しましょうか / お〜いたしましょうか instead), an example, a check and a 差し上げる card; 申し伝える on
the phone (戻りましたら、山本に申し伝えます in the kg-phone note and text, and a card); 御中 in kg-email page 1 (株式会社みどり電機
営業部 御中, never with 様; a check and a card); and a short kg-email page on kana versus kanji in business writing
(ください, いたします, いただく in kana as auxiliaries; 下さい / 致します best avoided), with one check. The course
now has 147 words, all found in JMdict.

Still left for later: the five-way 敬語の指針 classification (see the list at the end).

## Two units added (2026-12-24)

The adjudicator's items 6 and 7 became two new units at the end of section 4, after kg-mistakes (source:
`units_office.py` beside the generator), written after the first review round:
- `kg-internal` (internal email and chat): お疲れ様です。〇〇です。 as the opener, the recipient line and 各位, 〜の件 and
  【至急】, internal versus client register (ご確認お願いします vs ご査収のほど), 宛先 versus CC, さん付け, 承知しました vs
  了解です, 助かります, short chat replies, 返信 vs 返事, reactions, stickers and 既読; grammar ja-grammar:n4-te-oku.
  18 words.
- `kg-horenso` (報連相 and seating): 報告・連絡・相談, conclusion first, early bad news, 進捗, reporting when finished,
  指示, 判断; 上座/下座 in a meeting room and a reception room, the visitor's side, a dinner (床の間, a restaurant), a
  taxi (behind the driver first, 助手席 last; the two-person case; the 助手席 when the host drives), a lift, offering
  the seat; grammar ja-grammar:n3-you-ni-iu. 20 words.

**Review (round 2).** Two teachers reviewed the two units independently: `teacher-1` (a native speaker in business
Japanese in Tokyo, reading how offices write mail and chat today) and `teacher-2` (a native speaker with ten years of
新入社員研修, business manners for new employees). They raised 50 items (4 must-fix: CC and the taxi check, each raised by both). The
adjudicator decided every item: all 50 applied (overlaps merged into one fix, 5 in another form), none rejected; the
teachers' larger additions are left for later (list below). What changed:
- **Mail.** 宛先 (To) is for the people who must act or answer, CC for those who only need to know (both teachers'
  MUST): the page, the example and the build now say 念のため、CCに課長も入れておきます, with a new check; the 宛先 card
  means "addressee; the To field (of a mail)". Internal mail to a superior still closes with よろしくお願いいたします;
  さん付け (some companies call everyone さん) and "never 部長様" were added; 各位 (営業部各位, never 各位様) with a
  card and a check; いつもお世話になっております replaces 御社 as the outside-only habit and "sounds strange" became
  "sounds stiff"; 社内メールでも送っておきます became メールでも ("by email", not "by internal mail").
- **Chat.** お疲れ様です is often written only in a thread's first message; the chat check's distractor is now the
  tempting 了解です。金曜日までに修正します。; 返信が遅くなり、申し訳ありません replaces 返事が…すみません (with a line on 返信
  vs 返事); a superior is thanked first (ありがとうございます。大変助かりました。); 既読がつく, "in apps that show it",
  スタンプを押す. The dialogue writes 3ページ目 and 30分 (Arabic numerals in horizontal chat), drops "in the chat" from a
  chat, and Suzuki thanks Nakamura.
- **Points taught twice.** お疲れ様です as the opener and 〜の件 in a subject line (Unit 13, Business email) and 了解 vs
  承知 (Unit 16, Common mistakes) are now presented as review ("you met … in Unit 13/16") that goes further; 〜ておく is
  marked as seen before. No earlier unit was changed.
- **報連相.** The "apology" distractor (arguably right when reporting your own mistake) became "Your own opinion";
  悪い報告ほど早く, reporting to the person who gave you the work and reporting when it is finished were added; the
  examples say 多くの会社の新人研修で習います (not "first"), keep the vocative 課長, use ご指示のとおり and
  現在、半分ほど終わっています; the build names 今月中の納品.
- **Seating.** The taxi check (both teachers' MUST) is now "with your boss and two clients", so the 助手席 is
  unambiguous; the page says that with only two people the junior often sits in the back, follows the boss's own
  preference and "handles the payment". The lift: the junior gets in first when it is empty and holds the door; the
  others get out first. Added: the reception-room sofa, the visitor who waits by the door until offered the 上座, a
  restaurant dinner (the junior nearest the door), the readings jōza and geza, a 和室 check. The dialogue says 座って
  いただき, gives the 助手席 a reason and shows the 課長's 遠慮 once.
- **Words.** kg-internal adds 各位 and 同僚; kg-horenso swaps 操作盤 (a manners-book word, kept in its line) for 納品
  and 入り口 (N5) for 研修; 勧める means "to offer (a seat); to recommend". Every listed word appears in a line (a 社内メール
  and a 宛先 example were added for that).
- **Where the teachers differed.** 3ページ目 with Arabic numerals (teacher-1) over 三ページ目 (teacher-2), as offices write
  horizontal chat; the taxi check names two clients (teacher-2) rather than one, so the back seat is full; the
  superior's thank-you puts ありがとうございます first (teacher-2); the dialogue keeps お送りしておきます (teacher-2 accepts
  it, and it shows the unit's ておく). CC has no card (JMdict spells it ｃｃ); it stays in lines only.
- **Facts.** Taxi seating with two people (kuruma-news.jp/post/900751, smartlog.jp/128105), the lift order
  (allabout.co.jp/gm/gc/313316, nikkan-gendai.com/articles/view/life/241125) and the spread of さん付け (roumu.com
  survey, president.jp) were checked; the notes keep the hedges ("often", "some companies", "follow your team").
- **Word cards (step 4b).** The real fill with `QINQIN_COURSE_GLOSSES=1` was read for every word of the two units;
  each card shows the meant meaning (宛先, 共有, スタンプ, 助かる, 指示, 勧める with a course meaning; 件 and 下座 with a key).

The course now has 18 units and 185 words, all found in JMdict.

Left for later (the teachers' "for the owner" lists; recommendation in brackets):
- Absence and lateness messages (体調不良のためお休みをいただきます, 電車遅延のため…遅れます) and 直行・直帰 [yes: the most
  frequent internal message; a page in kg-internal or a new unit].
- Chat and mail mechanics: メンション, スレッド, CC失礼します, 全員に返信, keeping the 件名 (Re:), out-of-office replies
  [yes, a page].
- Company dinners: who pours (お酌), glasses held lower, 乾杯, the junior ordering [yes: a short unit or a page beside
  the restaurant seating].
- Guiding a visitor: walking slightly ahead, doors, stairs [yes, with the lift].
- Online meetings (招待を送りました, ミュートになっています, 画面共有します) [later, as a page in kg-meetings].
- 日報・週報 and the 5W1H of a 報告; 伝言メモ [later].
- Newer slogans for recognition only: ざっそうと, おひたし, こまつな, 報連相確 [a culture note, optional].
- The five-way 敬語の指針 classification (from the first round).

## Second teacher review (2026-12-29)

A fresh round of agents acting as native-speaker teachers (one per file, not the earlier reviewers) read every item
again, as part of a second review of all Chinese, Japanese and Korean content. They fixed only clear errors (wrong
answers that were also right, false "always/never" claims, wrong readings or translations, wrong facts) and left
matters of taste and larger changes as suggestions for the owner: 1 fix applied, 5 suggestions not applied.
Every change and suggestion is listed in [`ja/course-ja-keigo.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ja/course-ja-keigo.md). Still not reviewed by a person.
