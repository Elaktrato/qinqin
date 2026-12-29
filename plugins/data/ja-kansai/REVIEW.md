# Kansai-ben: review notes

`course.json` (a specialised course of 10 units in 3 sections on Kansai-ben, 131 words) was written for qinqin and
**reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's attribution and notice
say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (2026-12-29).** An agent acting as a Japanese teacher, from issue #1041: Osaka-centred general Kansai with
   notes where Kyoto and Kobe differ, every Kansai line with its standard form, for learners at about JLPT N4–N3.
   Three sections: meeting Kansai-ben (what it is, sounds and pitch accent; や and the endings), verbs and endings
   (へん and ひん; はる and words for people; 言うた, とく, てもた; さかい and joining words) and everyday life
   (everyday words; the shop and the market; boke and tsukkomi; Kyoto speech). Each unit has one or two notes, 2–4
   quick checks a note, 10–15 words, 6–8 sentences to build and one invented reading text (100–250 characters).
2. **Word cards.** Almost every dialect word names its JMdict entry (`j:<ent_seq>`) and a course meaning with the
   standard form ("really, true (= 本当)"), because JMdict often lists a standard sense first (や "such things as",
   わ "indicates emotion", なおす "to repair"). The real fill with `QINQIN_COURSE_GLOSSES=1` was read line by line:
   131 listed, 131 placed.
3. **Facts checked on the web by the writer (December 2026).** The 箸/橋/端 accent pairs (MIT Kansai dialect
   self-study site, "Accent"); the 来ない forms by area (Daily Sports, 2020-09-13, a survey of けーへん/こーへん/きーひん);
   the CPJD dialect corpus licence (CC BY-SA 4.0, its Google Sites page).
4. **Two teachers, independently** (sources beside the generator, `r1/teacher-1.md`, `r1/teacher-2.md`):
   - `teacher-1`: a native speaker from Osaka who teaches N4–N3 adults (52 items: 4 must, 22 should, 25 could).
   - `teacher-2`: a Kyoto-born dialectologist and teacher (41 items: 8 must, 21 should, 12 could).
5. **Adjudication** by the writer: every must item and nearly every should item applied; the could items applied
   where they were small (romaji word division, 蚊に噛まれる, 端, 〜てえな, お姉ちゃん, 見送る). What changed:
   - A wrong quick-check distractor (Kyoto きいひん is also 着いひん, "doesn't wear"), the reading やめとこ = yametoko,
     まだせえへんの as "still not doing", はる used for one's own family and boss (the note had said the opposite).
   - The voice note now says the app's voice speaks Tokyo Japanese, may misread 言うた/買うた, and that the learner
     should trust the romaji; the melody advice no longer points at the news, which is read in standard Japanese.
   - Added: shortened vowels (行こ, しよか), ええ, can't (行かれへん, よう言わん), 〜よる, 〜し, Kyoto やはる and 〜たはる,
     the Kyoto 〜やす and 〜おす patterns, どした vs どしたん, 花街言葉. Softened: "loudest", おおきに as older and shop
     speech, いけず as everyday Kansai, insult marks on アホ and ボケ, 何してんねん as a retort.
   - The homestay text no longer calls the host parents おかん/おとん; the Kyoto inn text uses よう言いまへん and sends
     the guest off with おおきに。またおこしやす.

## Left for the owner

- **Audio.** The app's voice reads Kansai lines with Tokyo accent; the course says so and tells learners to trust the
  romaji. Recordings from the CPJD corpus (CC BY-SA 4.0) could replace it for a few lines; its files sit on a host
  this project's tooling does not reach, so nothing was downloaded.
- **Kyoto in depth.** The course is Osaka-centred with one Kyoto unit; a separate Kyoto course (京言葉, はる and
  やはる in depth, 花街言葉) or Kobe and Hyōgo notes could follow.
- A short unit on the ないで / んと forms (行かんと, 〜せな, 〜なあかん) and on うち/うちら was not added, to keep units small;
  the ks-because text already uses 寝なあかん, which only its translation explains.

## Second teacher review (2026-12-29)

A fresh agent acting as a native-speaker teacher read every item again, as part of the second review of all
Chinese, Japanese and Korean content; a second teacher then checked those fixes and went through the suggestions:
3 fixes in round 1 and 5 suggestions applied in round 2. Every change and skipped suggestion is listed in [`ja/course-ja-kansai.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ja/course-ja-kansai.md) and
[`round2/ja/kansai-decks.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/round2/ja/kansai-decks.md). Still not reviewed by a person.
