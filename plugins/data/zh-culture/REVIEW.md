# Chinese culture: review notes

`course.json` (a specialised course of 12 units in 3 sections: people, everyday life, the country) was written for
qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's attribution
and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the writer, 2026-12-24).** Sections, units, two notes per unit with examples and quick checks, build
   items and one reading text per unit (a blog post, a letter, a street interview, dialogues), for learners at about
   HSK 3–4, in simplified characters with pinyin and English explanations. Each unit lists its own words (`words`),
   looked up in CC-CEDICT on the server; twelve `zh-grammar` lessons are reused, one per unit. Every listed word was
   checked against a real fill (`TestSpecialCoursesRealFill`).
2. **Two teachers, independently**, with the whole course:
   - `zh-teacher-1`: a native Mandarin teacher who checked every example, build and text against its pinyin and
     English, and the facts on the web (holidays, gaokao, retirement age, births, train times).
   - `zh-teacher-2`: a native Mandarin teacher from Chengdu who teaches Chinese in Europe (natural spoken usage,
     regional variation, tone, word cards).
   They raised 64 items (10 must-fix).
3. **Adjudicator** (`zh-adjudicator`: the head of the Chinese-for-foreigners programme at a university in Shanghai),
   who decided every item: 64 applied (7 of them in another form), none rejected; the teachers' lists of missing
   topics are left for the owner. Facts the teachers called new or uncertain were checked on the web before they were
   written.

## What the review changed

- **Facts.** Family size: "many families have two or three children again" became "two children allowed since 2016,
  three since 2021; some families have two, but births have fallen: many young couples have one child, and some none"
  (births at a record low of 7.92 million in 2025, checked). The public holidays are "thirteen days of public holiday
  spread over seven holidays", not thirteen holidays. 端午节 falls in "late May or June" (31 May 2025, 19 June 2026,
  checked). Spring Festival falls between 21 January and 20 February. Only the fastest trains take a little over four
  hours from Beijing to Shanghai (checked), and high-speed rail's *first line* opened in 2008. Shanghai made rubbish
  sorting *compulsory* in 2019 (实行强制垃圾分类). Retirement: 60 for men and 50 or 55 for women, rising since 2025 over
  fifteen years to 63 and 55 or 58. School: "in most places" six plus three years (Shanghai uses five plus four).
  Christmas has no day off *on the mainland* (中国大陆), since the same note says Hong Kong has one. 普通话: "most people
  understand it"; Hokkien (闽南话) is southern Fujian and Taiwan. Red envelopes "usually" without a 4.
- **Definitions.** 打工 means working for an employer, often a casual, factory or service job; 外出打工 is leaving home
  to work in a city; students use it for a part-time job, and 打工人 is the office workers' joke. The check follows.
  讲究 is now taught as "particular about" (老人送礼很讲究), matching its card. 外地人 is glossed "outsiders, people from
  other places", with a note that it can sound a little excluding. Idioms: 马马虎虎 and 一路平安 are "everyday
  four-character phrases", not 成语; an idiom "often" impresses. The poem is named once: 《静夜思》, which begins 床前明月光.
- **Tone (no "all X do Y", no regional traits as fact).** 东北菜的菜量特别大 replaces "northeasterners are very warm";
  很多四川人 / 很多广东人 / 很多北方人…不少南方人 / 几乎每个中国孩子 / 一般来说 / 很多家庭会一起打麻将 / "hundreds of millions
  travel" replace the absolute lines; "loud" was dropped from square dancing.
- **Lines a native would not say.** 不想回答也没关系，笑一笑就行 replaces 不回答这个问题也很有礼貌; 有意见可以私下跟我说 (not 直接,
  against the page's point); 把…送给 for gifts (example, build and text); 给小张发了一条微信 (not 短信); 可是您帮爸爸妈妈带了我
  十年呢; 我的室友 (not 同屋); 把年假和国庆假期连在一起; 输入金额; 暑假是最开心的时候; the son 一边看游戏直播，一边发弹幕 (danmu
  belong to videos and streams, not to a game you play).
- **Customs made safer for a learner.** Being full: say 我真的吃饱了 and put the chopsticks down, leave the last bit the
  host gave you, but finish your rice (many older people dislike waste); the text follows. Address: 老 + surname is
  between peers or from an older person; younger colleagues say 张哥 / 王姐 (new line and example); the check asks about
  a same-age colleague. 小姐 is avoided, with the reason. Brides often wear white for the ceremony and a red qipao for
  the banquet; chrysanthemums are the funeral flower. 清明 and 冬至 are solar terms (节气); 汤圆 in the south, 元宵 in the
  north; the TV gala is named (春晚).
- **Checks.** The chopstick check's wrong answer is "Resting them on the chopstick rest" (laying them across the bowl
  is disliked in some families, so it had two defensible answers).
- **Word cards.** Every gloss was read in a real fill with `QINQIN_COURSE_GLOSSES=1`. Dropped 奶奶 (its one entry's
  first sense includes a vulgar meaning), 红色 and 白色 (their first senses add "revolutionary" and "reactionary;
  anti-communist") and 熊猫 (to make room; still taught). Added 姥姥, 灯笼, 绿帽子, 送终, 给面子, 买单, 打包, 领证, 催婚,
  领导, 元旦, 短视频, 扫码 and 印刷术, with a new example line where a word had none (领证, 催婚, 姥姥, 给面子, 买单/打包,
  元旦, 扫码). 221 words, all placed by a real fill, each card showing the meaning its unit means.

## Not applied, and why

- Nothing was rejected outright. Where the teachers proposed different lines, one was chosen: the politeness example
  takes teacher 2's 不想回答也没关系 (teacher 1's 不回答也不算不礼貌 is a clumsy double negative); the northeast example
  takes teacher 2's food-only line (teacher 1's "many people say northeasterners are warm" still repeats the trait);
  the grandmother line takes teacher 2's wording.
- 七夕 is not listed: cu-year is at the 20-word cap, and 元旦 took the last place. Both stay in the note.
- 黄金周's card says "two 7-day national holiday periods" (May Day has had no golden week since 2008) and 北方/南方 put
  the line at the Yellow River / the Yangtze; there is no other entry, the cards' first words are right, and the note
  gives the correct facts. 红包's card also lists "kickback; bribe" after the right meaning. All four now carry a
  course meaning (see "Word cards after contract 295").

## Word cards after contract 295

A listed word can now name the meaning its card shows (each word below has a single entry, so no key was needed).

- **Put back**, with a course meaning: 口音 "accent" (cu-regions), 面子 "face (social standing)" (cu-polite), 红色 "red
  (colour of luck)" and 白色 "white (colour of mourning)" (cu-gestures), 奶奶 "grandma (father's mother)" (cu-family,
  where it replaces 姥姥, its stand-in; the 姥姥 example stays, beside the listed 外婆). Each is already used in a Chinese
  line of its unit.
- **Meanings added to listed words** whose card was loose or wrong: 弹幕 "bullet comments (on videos)" (first sense
  "(military) barrage"), 红包 "red envelope (gift money)" (the card went on to "kickback; bribe"), 黄金周 "Golden Week
  (holiday week)" (the card said "two 7-day national holiday periods"), 北方 "the north (of China)" and 南方 "the south
  (of China)" (the cards drew the line at the Yellow River and the Yangtze), 外地人 "person from elsewhere" (the card
  said "stranger"), 师傅 "master (polite address for workers)" and 打包 "to box up leftovers".
- **Still not listed:** 春晚 (cu-year) and 菊花 (cu-gestures) could now be listed with a meaning, but both units are at
  the 20-word cap and neither word has a Chinese line yet (each is named in a note); a candidate when the units are
  next touched.

225 words, all placed by a real fill; every gloss line was read.

## Left for the owner

Larger additions both teachers listed (none applied; each is a new page or note):

- **The zodiac (生肖) and 本命年** (你属什么？, red in your zodiac year). Recommended first: a page in cu-gestures.
- **Digital red envelopes** (微信红包, 抢红包 in group chats). Recommended: one line in cu-today or cu-year.
- **Not wasting food** (光盘行动), the other half of "order more than the table can eat". Recommended: one line in
  cu-table.
- **WeChat etiquette** (加个微信, 朋友圈, voice messages, stickers). Recommended: a page in cu-today.
- **Forms of address**: 老师 as a polite title for any educated adult; English names at work and online names (网名).
  Recommended: one line each in cu-greetings.
- **Teachers' Day** (10 September), which explains the carnations in the cu-gestures text. Recommended: one line in
  cu-year.
- **Tea culture and KTV** (盖碗茶, Jiangnan green tea, 唱K); **health habits** (喝热水, 中医); **temples** (烧香, praying for
  exam luck), neutrally; **pets and the cost of raising a child** in cu-today. Worth a sentence each when the units are
  next touched.

## Second teacher review (2026-12-29)

A fresh round of agents acting as native-speaker teachers (one per file, not the earlier reviewers) read every item
again, as part of a second review of all Chinese, Japanese and Korean content. They fixed only clear errors (wrong
answers that were also right, false "always/never" claims, wrong readings or translations, wrong facts) and left
matters of taste and larger changes as suggestions for the owner: 1 fix applied, 4 suggestions not applied.
Every change and suggestion is listed in [`zh/course-zh-culture.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/zh/course-zh-culture.md). Still not reviewed by a person.
