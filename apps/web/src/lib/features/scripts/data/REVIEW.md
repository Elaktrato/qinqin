# Cyrillic trainer: review notes (#711)

The Russian content of `cyrillic.json` (letter notes, italic-form notes, the 70 example words with their stress,
transliteration, English and German glosses and reading notes, the 16 hard/soft syllable pairs and the 11 reading
rules) was written for qinqin and **reviewed by agents acting as native Russian teachers, not yet by a person**
(`"humanReviewed": false` in the file; `ATTRIBUTION.md`). The owner checks it in use (Russian plan §6). Licence:
CC BY-SA 4.0 (`NOTICE`). The ЙЦУКЕН keys, the kana, Hangul and bopomofo charts and their English glosses were not part
of this review.

## How it was made

1. **Draft (the builder, 2026-12-20).** The 22 words of the old list kept (their progress keys stay), about 45 more
   everyday words chosen to cover every letter, vowel reduction, ё, both signs, final devoicing and г read as в;
   stress marked with U+0301 (none on ё or a one-vowel word, as Russian textbooks do); notes and rules in English and
   German. The italic forms were first checked against a serif italic (Liberation Serif Italic: т as m, и as u, д as
   ∂, п as n, г as a slanted г, б as δ, ш as w); round 5 checks them against the faces #713 pinned.
2. **Two teachers, independently** (`claude -p --effort high`, no tools), with the whole content and a description of
   how the trainer shows it:
    - `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ to adults, ТРКИ elementary to
      first level, strict about stress, ё and natural register;
    - `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to
      German- and English-speaking adults and writes graded readers; checks the German and English too.
3. **Adjudicator** (`ru-adjudicator`, the head of an РКИ department), who saw both reviews and the builder's facts
   (one Latin label per letter for every learner, the face the italics are drawn in, how a round is built, what the
   key hints name) and decided every point.
4. **Applied** by the builder and checked by the tests (`packs.test.ts`: one stress mark per word of more than one
   vowel and none on ё, German text everywhere, every letter used, hard/soft pairs both ways, italic look-alikes in
   the chart). Rounds repeated until the adjudicator had no blocking point and the teachers found none.

## Round 1

- **Conventions set by the adjudicator.** Pronunciation in [brackets]: ʲ after every soft consonant, ɨ for ы, ə for a
  weak vowel; English brackets use the transliteration's letters with y for the glide; German brackets the same with
  j, w, sch and tsch (z, s, zh, kh and ts kept: German ch for х reads as k in Chor, sch for ж loses the voice). A new
  first rule, **Latin letters / Umschrift**, says how to read the transliteration and the brackets. Ъ and Ь are
  labelled `"` and `'` in the chart (the English names were English text for German learners); their names moved to
  the notes.
- **Blocking points fixed.** Й was "the short i" (reads as the vowel of _sit_); "j" in English brackets ([padjést]
  reads as _jam_); German brackets wrote ж as sch, so жи and ши looked alike; softness marked in some brackets only;
  the reduction rule said "further from the stress" although го́род has [ə] right after it; the е/я rule's own example
  сего́дня ends in [ə]; the soft-sign rule showed ночь, where ь softens nothing; семья́ "said apart" taught a pause.
- **Words.** Dropped банк, теа́тр (an unstressed е before а no rule covers) and щи (for борщ); added вы, здра́вствуйте,
  пока́, что. Glosses: ты "you (informal)", приве́т "hi (informal)", кот "cat, tomcat", ёлка not "fir" (it is a spruce),
  ру́чка "Stift, Kuli", подъе́зд "entrance, stairwell". New notes for авто́бус, я́блоко, эта́ж, юг, дочь, ночь.
- **Syllables.** No syllable is also one of the listed words (ты was "ty" as a word and "tɨ" as a syllable); лэ/ле and
  ро/рё (rare) replaced by мэ/ме and ры/ри.
- **Italics.** д is ∂ in the face, not g; б added (mistaken for д); л mistaken for м; ш for щ and в; щ for ш and ц; ц
  for и and у.
- **Not applied, and why.** Notes for the "true friend" letters (А, К, М, О, Т: the chart label shows the match);
  moving stress (рука́, ру́ки: word forms are not taught here); магази́н and рабо́та (no new letter or rule, list full);
  T2's ʒ and x in German brackets (x reads as ks); exceptions in the transliteration such as "yeshchó" (one rule more).

## Round 2

- **Blocking points fixed.** Э's example эта́ж has an unstressed [i] (now э́хо); ещё's note says there is no y after
  щ; German Г "nie wie g in Garage" (Garage starts with a plain g; now Genie) and Ж "g in Garage" (now Etage); the
  German Latin rule warns against scht/schp in стол, спаси́бо; the English one says u is never as in _bus_ ([mush],
  [yuk]); "zeigt, welche" (comma).
- **Also applied.** О unstressed can be а or ə; Ш like Ж (tongue further back); И "except ж, ш, ц"; ёлка "New Year tree
  (Christmas tree); spruce"; notes for спаси́бо and стул; a German devoicing hint (Tag, Hund); мёд and ключ for ночь
  and фо́то (a consonant before ё and ю had no word); the soft rule names ь; г's italic note says a serif italic draws
  a slanted г (ƨ is handwriting), mistaken for р.
- **Key hints.** ru-teacher-2 found that "Key: Z" means Y on a German keyboard. The hints name US keys for every
  learner (the app cannot know the keyboard); a small line under the hint now says so, with the QWERTZ (German) and
  JIS (Japanese) differences in those interface languages (an interface string, reviewed by the de and ja reviewer
  agents, `docs/i18n/{de,ja}/REVIEW.md`).
- **Not applied, and why.** Syllables that are also short words (на, но, ну, ни, ли, бы, та): the drill asks hard or
  soft only, shows no gloss, and without them н and т have no pair. ЯВЕРТЫ keys for ё, ъ, ь, э, ю: phonetic layouts
  disagree there; the hint says so and the answer is checked on the letter.

## Round 3

- **Blocking points fixed.** The Latin-letters rule now says that e and i after a consonant soften it (except after
  zh, sh, ts) and that in the syllables only ʲ marks softness (me is мэ, mʲe is ме); the German soft rule had the
  direction wrong ("nach а … steht ein harter"; now "vor"); German Х and Ч notes say that ch in the transliteration is
  ч, not the ch of Bach.
- **Also applied.** German Й and Ж notes name their Umschrift; Г "immer" dropped (друг, сего́дня); г's italic note
  explains its р distractor; ш is also mistaken for т; здра́вствуйте ends in [tʲi]; все left out of the ё examples
  (a voice may read it as всё); two German phrasings.

## Round 4

- **No blocking point** from either teacher. The adjudicator took these suggestions: Е "except after ж, ш and ц";
  подъе́зд's final зд said as ст; ру́чка "Kuli, Füller" (Stift alone often means a pencil); German С always voiceless,
  also at the start of a word (сок), and the same in the Latin-letters rule (sok, syn); German З also "wie englisches
  z in zoo" (southern German, Austrian and Swiss Sonne has no voiced s); German дочь "ch steht hier für tsch"; German
  Щ without lip rounding, between sch and the ch in ich; ё "needs no stress mark in Cyrillic" (the Latin answer does
  carry one); italic т is also mistaken for ш.

## Round 5: the real faces (#713)

The letter forms are now drawn in PT Serif Italic and Marck Script (school cursive), half of the Italic mode's
letters in each; the letter sheet shows both. Both teachers checked the italic notes and distractors against the two
faces (as the builder described the rendered glyphs). **Blocking, fixed:** г is ƨ in both faces, not a slanted г that
reads as r: "Italic and handwriting: looks like a backward s (ƨ), almost like a z", mistaken for з (р tested a confusion
neither face makes). **Also applied:** щ "a Latin w with a small tail" (parallel to ш); л also mistaken for п. The
adjudicator left no blocking point.

## Owner checks

- Listen to the syllables and rule examples with the device voices you use (a voice may spell a syllable such as ды).
- The ЯВЕРТЫ keys against the phonetic layout on your own systems.
- The italic and handwritten forms on a phone, in PT Serif Italic and Marck Script (#713).

# Hangul trainer: review notes (Korean plan K10)

The Korean content written for K10 is **not yet reviewed by a person or a teacher**: the double final consonants
(group `cluster`) and their notes, the words of `hangul.json` (the old ones gained German glosses; the rule words carry
`pron`, the standard pronunciation in Hangul, `misread`, the wrong readings offered beside it, and `rule`), the five
`rules` (`final`, `liaison`, `nasal`, `tense`, `h`) in English and German, and the stroke order of the 51 jamo in
`hangul-strokes.json`. The pronunciations follow 표준 발음법 (the final-sound rule, 연음, 비음화, 경음화, ㅎ 축약); the
romanizations follow the official 2000 Revised Romanization, which writes the sound changes of 연음, 비음화 and ㅎ
aspiration in verbs (한국어 hangugeo, 한국말 hangungmal, 좋다 jota) but not tensing (학교 hakgyo) and keeps h after ㄱ, ㄷ,
ㅂ in nouns (축하 chukha), as the trainer's other words do. The stroke orders follow the school order (top to bottom, left to right; ㅇ and ㅎ's circle
counterclockwise from the top; ㄹ as ㄱ, ㅡ, ㄴ; ㅂ as two verticals, then the middle and bottom bars). A list of every
item for a teacher's check went with the change; the owner reviews them in use (Korean plan §6).

## Teacher review round 1 (2026-12-23)

Agent review, not a person: one agent acted in turn as `ko-teacher-1` (a native Korean speaker from Seoul, fifteen
years teaching Korean to adults at a university language institute, TOPIK I–II, strict about 표준 발음법, spelling and
the Revised Romanization), `ko-teacher-2` (a native Korean speaker who grew up partly in Germany and teaches Korean to
German- and English-speaking adults; checked the English and German too) and `ko-adjudicator` (head of a
Korean-as-a-foreign-language department), who decided every point. Log: `korean/k10-review-round1.md` in the project files.

- **Checked.** The 11 double finals (labels, examples, notes en/de); all 64 words (spelling, RR, glosses en/de) and the
  25 rule words' pronunciations and wrong readings; the five rule texts en/de and their examples; the final-sound map
  of the syllable builder; the stroke order, count and direction of all 51 jamo; the new interface strings.
- **Found correct.** Every pronunciation (incl. 앉다 [안따], 넓다 [널따], 밟다 [밥따], 읽고 [일꼬], 거짓말 [거진말]); every
  RR (official rules, consistent across the list); every wrong reading is wrong and plausible; the builder's map; every
  stroke order (ㅇ one stroke counterclockwise from the top, ㅎ tick–bar–circle, ㄷ ㄹ ㅁ ㅂ ㅌ ㅍ ㅈ ㅊ and the vowels
  in school order, compounds as their parts); the interface strings.
- **Blocking point fixed (1).** ㄶ and ㅀ said "before a vowel both are heard": the ㅎ is silent there (않아 [아나],
  잃어 [이러]); the notes and the final-sound rule now say so.
- **Also applied (12 changes in all, `hangul.json`; plus the RR sentence above).** ㄶ/ㅀ: ㅎ aspirates a following ㄱ,
  ㄷ or ㅈ (않고 [안코], 잃고 [일코]), not only ㄷ; ㄺ: "verb or adjective" (맑고 [말꼬]); 외곬 "a single path"; the
  unreleased finals: "the tongue or the lips close" (not the mouth, for ㄱ ㄷ); the German title of `tense`
  "Gespannte Laute" (Anspannung reads as stress); glosses: 강아지 "puppy, doggy / Welpe, Hündchen", 토끼 "Hase,
  Kaninchen", 입학 "admission to a school / Aufnahme an einer Schule" (any school, not only starting), 한국말 marked as
  the everyday word (its gloss was the same as 한국어), 감사합니다 "(polite) / (höflich)". The review list's line "RR of
  the spelling" was wrong: the data follows the official RR of the pronunciation without tensing; this file now says so.
- **Not applied, and why.** Liaison before a real word (옷 안 [오단], 닭 앞 [다갑]) and other exceptions (넓죽하다
  [넙쭉하다], ㅎ+ㅅ → ㅆ): beyond the beginner scope, the rule sheet stays short. The tick of ㅊ and ㅎ drawn slanted as
  in brush-style school models: the vertical tick matches the print fonts the learner reads. The adjudicator left no
  blocking point.
