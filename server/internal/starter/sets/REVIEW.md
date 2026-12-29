# Starter words: review notes (#275, #724, #748, #207, #209)

The Russian set (#724), the European Portuguese set (#748), the Spanish set (#207) and the Korean set (#209) have their
own sections, "Russian (#724)", "European Portuguese (#748)", "Spanish (#207)" and "Korean (#209)", at the end.

`starter-zh.json` (146 words) and `starter-ja.json` (145 words) were chosen for qinqin and **reviewed by agents
acting as native-speaker teachers, not yet by a person** (`humanReviewed: false`; the `attribution` says so). The owner
reviews them later, in use. Licence: CC BY-SA 4.0 (`NOTICE`).

## How they were made

1. **Draft (the builder, 2026-11-28).** About 160 words per language across the course themes, kept only where the
   word resolves to a dictionary entry (CC-CEDICT, JMdict) **and** the picture the server serves for that entry is a
   good one. Every picture was looked at (OpenMoji black line drawings and Mulberry symbols rendered side by side);
   words were left out where the served picture is wrong (JMdict 牛 → Mulberry "beef", 頭 → "top", 虹 resolves to
   二次, コップ → broken glass), where two pictures look alike at the first stage (テーブル/机, 儿子/女儿), or where the
   first CC-CEDICT line is vulgar (鸟). No mapping row was added or changed: the mappings are the picture review's
   (#274), and a word without a good picture waits for it (see "Wanted" below).
2. **Two teachers per language, independently** (`claude -p --effort high`, no tools), with the list, each word's
   entry (key, readings, first gloss, "usually kana"), a description of its picture, and a pool of other words that
   already have pictures:
   - `zh-teacher-1`: a native Mandarin speaker from Beijing, fifteen years teaching adult beginners abroad (HSK 1–3),
     who writes the school's first-term vocabulary lists.
   - `zh-teacher-2`: a native Mandarin speaker from Chengdu who teaches children and adult beginners and makes
     picture-card (识字卡) materials.
   - `ja-teacher-1`: a native Japanese speaker from Tokyo, fifteen years teaching adults, JLPT N5–N3.
   - `ja-teacher-2`: a native Japanese speaker from Osaka at a 日本語学校, who makes picture-card (絵カード) materials
     for complete beginners.
3. **Adjudicator per language** (`zh-adjudicator`, `ja-adjudicator`: the curriculum lead of a language school), who saw
   both reviews and the facts the builder checked (which words have pictures, what the dictionary entries show) and
   decided every point either teacher raised, the additions, the order and the follow-ups.
4. **Applied** by the builder, then checked by the tests (`dictionaries_test.go`, `starter_test.go`).

## What the review changed

- **Order.** Both teachers asked to stop opening with animals: the lists now start with people and numbers, then
  school/classroom words, and keep look-alike pictures (car/taxi, tea/coffee, man/child, the buildings) and
  sound-alikes (鼻/花, 眼睛/眼镜) apart.
- **Chinese.** Dropped 狮子, 柠檬, 菠萝, 月饼, 啤酒 (children use the list too), 相机, 铅笔 (its picture is the pen's),
  报纸, 剪刀, 车站 (a train at a platform, like 火车), and 草 (its CC-CEDICT character entry carries the vulgar cào line,
  which pinning cǎo does not hide). Replaced 云 → 云彩 ("(classical) to say" was the first line), 钟 → 闹钟 (the picture is
  an alarm clock; no surname line), 桃 → 桃子, 邮局 → 洗手间; added 零. Pinned 猫 māo, 蛇 shé, 头 tóu, 脚 jiǎo,
  六 liù, 喝 hē. Kept 汉堡包 (汉堡's entry opens with "Hamburg"), 电视机 (电视 has no picture yet), 男人/女人.
- **Japanese.** Kana forms where textbooks use them and the word resolves to the same entry: うさぎ, さる, りんご, みかん,
  いちご, すいか, にんじん, おにぎり; 茄子 → じゃがいも, 警察官 → おまわりさん, 茶 → お茶 (Mulberry cup of tea; the
  handle-less teacup is mapped only to 茶), 男の子 → 子供, 葉 → 葉っぱ (は clashed with 歯). Dropped 桃, ビール, 女の子,
  桜 (its drawing is 花's), タクシー (the car with a roof sign), ホテル, 郵便局, 料理 (a fried egg). Added 財布,
  携帯電話. Glosses of 足 ("foot; leg") and 団子 corrected.
- **Not applied, and why.** The teachers also asked for kana rows for 熊, 象, 虎, 鼠, 蛇, 蝶, 椅子, 箸, 鍵, 眼鏡: as kana
  these resolve to another word (くま "corner", ちょう "just a minute") or to none, so the list keeps the kanji with the
  kana reading; the cards show the kana until the last stages anyway. Every word they wanted added that has no
  picture yet is under "Wanted".

## Wanted: words for the picture work (#274)

Chinese: 吃, 爸爸, 妈妈, 家 (the 家庭 family picture), 宝宝 (a real baby; the "baby symbol" reads as a toilet sign),
医生 (OpenMoji "health worker"), 蓝色 (the blue blot mapped to 蓝), 裤子, 睡觉, 电视 (the television picture of 电视机;
then 电视 replaces 电视机).
Japanese: 食べる, 書く, 寝る, 海 ("water wave"), ジュース, お母さん, お父さん, ズボン, 頭 (its only row is wrong),
お弁当 (the bento picture of 弁当), ボールペン, and a commuter train for 電車 (its only picture is a steam locomotive).
Better pictures: an empty plate for 皿 (the current one holds a fork), someone listening for 聞く (a cupped ear reads as
耳), the handle-less teacup for お茶, a T-shirt or outer shirt for シャツ.

## Follow-ups outside the lists

- **Child safety:** CC-CEDICT slang lines show on card backs and in every lookup (鸡, 鸭子 "prostitute", 黄色
  "pornographic", 草 cào). A sense filter is an app-wide decision; then 草 can return, pinned to cǎo.
- **Sense order of one-character Chinese cards:** surname, "abbr." and "variant of" lines come first (鱼, 牛, 马, 三, 水,
  雪, 花, 火, 门, 钱, 书 "abbr. for 書經", 蛇, 碗, 船). The everyday line should come first; a pinned reading should limit
  the lines shown.
- **Japanese sense order and "usually kana":** 肉 shows "flesh", 電話 "telephone call", シャツ "shirt (undergarment)"
  first; 目 and 山 (and perhaps 犬, 猫) are flagged "usually kana" by side senses, so their cards never reach the N5 kanji.
- **Resolution:** 虹 (にじ) resolves to 二次, whose search-only form is 虹, because the entry's priority wins over the
  plain form of 虹 (j:1463740). The word-and-reading rule should not let a search-only (`sK`) form win.

## Decisions in full

The adjudicators' decisions on every point the teachers raised (row numbers are those of the reviewed draft; the
teachers' own notes are summarised in the reasons).

### Chinese: decisions

| Row (draft) | Word | Raised by | Decision | Reason | Applied |
|---|---|---|---|---|---|
| 2 | 猫 | 1, 2 | change reading māo, gloss cat | Confirmed: pin māo, since máo only occurs in 猫腰; the pin is recorded and checked, and the extra line on the card back goes to the follow-ups. | yes |
| 3 | 鱼 | 2 | keep | The problem is real, but a one-character card shows every CC-CEDICT line in file order and no pictured two-character swap exists, so 'fish' stays and the 'surname Yu first' issue goes to the dictionary follow-up. | yes |
| 4 | 牛 | 2 | keep | The 'surname Niu first' problem cannot be fixed on the card in this change, so it goes to the follow-up; the word is essential and is the base of 牛奶. | yes |
| 5 | 马 | 2 | keep | Agreed that 'surname Ma' first is the most misleading of the surname cases, but there is no pictured alternative, so the word stays and the sense order is reported as a follow-up. | yes |
| 7 | 鸡 | 2 | keep | The '(slang) prostitute' line shows on this card and in every lookup in the app, so dropping one starter card would not make the app child-safe; 鸡 is core (鸡蛋), and the fix is an app-wide sense filter, reported as a top-priority follow-up. | yes |
| 8 | 鸭子 | 2 | keep | Same as 鸡: the slang line cannot be hidden per card, so the word stays and the app-wide child-safe sense filter is reported as a follow-up. | yes |
| 15 | 狮子 | 1 | drop | Confirmed: animals are the largest group, and lion is the least needed big cat next to 老虎. | yes |
| 16 | 蝴蝶 | 1 | keep | Overruled: the list also serves children, the picture is distinctive and not another zoo mammal, and the words the slot was meant for (吃, 爸爸, 妈妈) have no picture yet. | yes |
| 17 | 蛇 | 1, 2 | change reading shé, gloss snake | Confirmed: pin shé; the 'variant of 蛇[she2]' line will still show until the dictionary follow-up is done. | yes |
| 24 | 桃 | 2 | change → 桃子 táozi | Accepted: 桃子 is the spoken form beginners are taught, it matches 橙子, and the builder confirmed it has the peach picture. | yes |
| 26 | 柠檬 | 1, 2 | drop | Confirmed: fruit is over-represented, and lemon is the least needed fruit and looks like 橙子 and 梨 at the picture stage. | yes |
| 27 | 菠萝 | 1 | drop | Accepted: fruit is over-represented and 菠萝/凤梨 regional variation is a needless early complication (zh-teacher-2 also named it as the next candidate to drop). | yes |
| 44 | 汉堡包 | 1 | keep | Overruled: 汉堡 has no picture, and its entry opens with 'Hamburg (German city)', while 汉堡包 is correct, understood everywhere and has the picture. | yes |
| 45 | 月饼 | 1 | drop | Accepted: it is seasonal and belongs in a Mid-Autumn festival unit, not in the first weeks (zh-teacher-2 also named it as a candidate). | yes |
| 46 | 水 | 2 | keep | Agreed that pinning shuǐ cannot separate it from the shui3 surname line; the word is essential, so the sense order goes to the dictionary follow-up. | yes |
| 48 | 咖啡 | 1 | keep | The 'hot beverage' mug with steam and handle differs from the handleless teacup of 茶, so the word stays, but 茶 and 咖啡 are kept apart in the order as a precaution. | yes |
| 50 | 啤酒 | 2 | drop | Accepted: the list is also used with children, and the slot is better spent on 零; adults will meet 啤酒 in the first food-and-drink unit. | yes |
| 52 | 碗 | 1, 2 | keep | Agreed that the 'variant of' line is a problem, but it cannot be fixed on the card here, so it goes to the follow-up; the bowl is separated from 米饭 and 面条 in the order. | yes |
| 60 | 头 | 1, 2 | change reading tóu, gloss head | Confirmed: pin tóu, because neutral-tone tou is the suffix in 石头 and 木头, not 'head'. | yes |
| 61 | 脚 | 1, 2 | change reading jiǎo, gloss foot | Confirmed: pin jiǎo, since jué is a literary or opera reading. | yes |
| 64 | 男人 | 2 | keep | Overruled: 爸爸 has no picture yet, so dropping 男人 would only empty the people group; 男孩 is moved well away to deal with the look-alike drawings. | yes |
| 65 | 女人 | 2 | keep | Overruled for the same reason as 男人: 妈妈 cannot be added yet, and 女孩 is moved away from 女人 in the order. | yes |
| 74 | 三 | 1, 2 | keep | Both teachers are right that 'surname San' first is misleading, but the dictionary cannot be reordered in this change and 三 is indispensable, so the problem goes to the follow-up. | yes |
| 77 | 六 | 1, 2 | change reading liù, gloss six | Confirmed: pin liù, since lù only occurs in place names such as 六安. | yes |
| 83 | 黄色 | 2 | keep | The 'pornographic' line is app-wide and the single character 黄 carries the same sense plus 'surname Huang', so 黄色 stays, matching 红色/绿色, and the sense filter goes to the follow-up. | yes |
| 90 | 云 | 1, 2 | replace → 云彩 yúncai | The '(classical) to say' line cannot be demoted on a one-character card, and 云彩 has the same cloud picture and a clean 'cloud' entry; it is kept apart from 雨 in the order. | yes |
| 92 | 雪 | 2 | keep | The word is essential and has no pictured two-character alternative, so the 'surname Xue first' problem goes to the dictionary follow-up. | yes |
| 93 | 花 | 2 | keep | The word is essential and has no pictured two-character alternative, so the 'surname Hua first' problem goes to the dictionary follow-up. | yes |
| 95 | 草 | 1, 2 | drop | Both teachers require that the vulgar cào line never be shown, but pinning cǎo does not hide it from the card back, so grass leaves the starter list until the follow-up hides that line (then re-add it pinned to cǎo). | yes |
| 96 | 火 | 2 | keep | The word is essential (and the base of 火车), so the 'surname Huo first' problem goes to the dictionary follow-up. | yes |
| 101 | 门 | 2 | keep | The word is essential and has no pictured alternative, so the 'surname Men first' problem goes to the dictionary follow-up. | yes |
| 108 | 钟 | 2 | replace → 闹钟 nàozhōng | Accepted: the picture is an alarm clock, 闹钟 has that same picture and a clean entry, and this removes the 'surname Zhong' card. | yes |
| 109 | 电视机 | 1, 2 | keep | Overruled for now: both teachers prefer 电视, but only 电视机 has the television picture, so 电视 goes on the wanted list. | yes |
| 113 | 相机 | 1, 2 | drop | Confirmed: not a first-weeks word, and phones have taken its place. | yes |
| 114 | 书 | 1, 2 | keep | The 'abbr. for 書經' line is badly misleading, but the dictionary cannot be reordered in this change and 书 is indispensable, so it is the top item in the sense-order follow-up. | yes |
| 117 | 铅笔 | 2 | drop | Accepted: the pen and pencil drawings are near-identical, 笔 already covers 'pen, pencil', and 铅笔 is easy later as a compound. | yes |
| 118 | 报纸 | 1, 2 | drop | Confirmed: a newspaper is dated and not a first-weeks need. | yes |
| 122 | 钱 | 2 | keep | The word is essential, so the 'surname Qian first' problem goes to the dictionary follow-up; the card moves next to 银行. | yes |
| 124 | 剪刀 | 1 | drop | Accepted: not first-weeks vocabulary, and home and things is the largest group. | yes |
| 129 | 衬衫 | 2 | keep | Overruled: 裤子 has no picture yet, and the Mulberry button-up shirt and the OpenMoji coat come from different sets and read differently; they are kept apart in the order. | yes |
| 138 | 地铁 | 1 | change reading dìtiě, gloss subway, metro | Accepted: 'subway, metro' is the natural gloss. | yes |
| 141 | 船 | 1, 2 | keep | The 'variant of 船' line cannot be fixed on the card in this change and the word has no pictured alternative, so the problem goes to the follow-up. | yes |
| 145 | 酒店 | 1, 2 | keep | The builder checked that the hotel drawing says 'HOTEL' and the hospital drawing has a cross, so the feared H/H confusion does not exist and hotel is a real first-trip word. | yes |
| 146 | 邮局 | 1, 2 | replace → 洗手间 xǐshǒujiān | Confirmed: 洗手间在哪儿 is a day-one need, the toilet picture exists and is unambiguous, and the post office is dated and looks like the other buildings. | yes |
| 147 | 车站 | 1 | drop | Accepted: the builder confirmed the picture is a train at a platform, which cannot be told from 火车 and 地铁 at the picture stage. | yes |
| 151 | 喝 | 1, 2 | change reading hē, gloss to drink | Confirmed: pin hē, since hè 'to shout' is not the word taught here. | yes |

Added: 零 (zero).

Wanted (no picture yet, for the picture work): 吃 (to eat): a person eating from a bowl with chopsticks (clearly different from the 喝 drinking picture); 爸爸 (dad, father): a man holding or carrying a small child, clearly distinct from the 男人 drawing; 妈妈 (mum, mother): a woman holding a baby or small child, clearly distinct from the 女人 drawing; 家 (home, family): a family of parents and child (the existing 家庭 'family' picture could be mapped to 家), or a family inside a house; 宝宝 (baby): an actual baby; the existing 'baby symbol' is the baby-changing-room sign and would read as a toilet sign next to 洗手间; 医生 (doctor): OpenMoji 'health worker' (person with stethoscope); 蓝色 (blue): a blue paint blot with a paint tube in the same Mulberry style as the other colours (the existing blue blot used for 蓝 could be mapped to 蓝色); 裤子 (trousers): a pair of long trousers; 睡觉 (to sleep): a person asleep in bed with 'zzz', distinct from the empty 床 bed; 电视 (television): the existing OpenMoji 'television' (then 电视 replaces 电视机)

Follow-ups the adjudicator raised:

- Child safety, highest priority: CC-CEDICT slang and vulgar lines appear on card backs and in every dictionary lookup: 鸡 and 鸭子 '(slang) (male) prostitute', 黄色 'pornographic', 黄 'pornographic', and the cào 'variant of 肏' line of 草. An app-wide sense filter is needed, at least for children's profiles. Once the cào line is hidden, re-add 草 pinned to cǎo.
- Sense order on one-character cards: capitalised surname lines, 'abbr.' lines and 'variant of' lines show before the everyday meaning on 鱼, 牛, 马, 三, 水, 雪, 花, 火, 门, 钱, 书 ('abbr. for 書經'), 蛇, 碗 and 船, and also on 蓝 and 黄. The common lowercase line should come first, and surname and variant lines should be demoted. Pinning a reading does not help when the surname line has the same reading (水 shui3, 书 shu1).
- Pinned readings (猫 māo, 蛇 shé, 头 tóu, 脚 jiǎo, 六 liù, 喝 hē) are recorded and checked, but the card back still lists the other readings' lines (máo, yí, tou, jué, lù, hè). The back should show only the pinned reading's lines.
- Picture work for the wanted list: map the existing television picture to 电视, the Mulberry blue blot to 蓝色 and the 家庭 family picture to 家; draw 吃, 爸爸, 妈妈, 睡觉, 裤子 and a real baby for 宝宝; use OpenMoji 'health worker' for 医生. After that, swap 电视 for 电视机.
- 汉堡's entry opens with 'Hamburg (German city)'. If 汉堡 is ever taught for 'hamburger', its sense order must be fixed first; until then 汉堡包 stays.
- Shared pictures elsewhere in the course: after the 闹钟 swap, make sure 钟 no longer uses the alarm-clock picture. Guard the pool pairs 口/嘴, 牙齿/牙, 公共汽车/公交车, 站/车站 and 冰激凌/冰淇淋 so the same picture never stands for two words in one deck.
- Check the OpenMoji man/boy and woman/girl drawings side by side; if they are as alike as zh-teacher-2 says, the picture work should give 男孩/女孩 child-proportioned drawings.

### Japanese: decisions

| Row (draft) | Word | Raised by | Decision | Reason | Applied |
|---|---|---|---|---|---|
| 7 | 兎 | 1, 2 | change → うさぎ | Confirmed: 兎 is not jōyō and every beginners' book and picture book writes うさぎ. | yes |
| 8 | 猿 | 1 | change → さる | Textbooks write さる and JMdict marks it usually kana, so the list should show the kana form. | yes |
| 9 | 熊 | 1 | change → くま | Beginners' materials write くま, and without the kana form the card would end on a kanji far beyond this level; keep the match to j:1246850, not 隈. | kept 熊 (くま): the kana row resolves to くま "corner" (j:2131810) |
| 10 | 象 | 1 | change → ぞう | Learners meet 象 much later and mostly in 印象/気象, so ぞう is the right beginner form; keep the match to j:1351830, not 像. | kept 象 (ぞう): the kana row resolves to no entry |
| 11 | 虎 | 1 | change → とら | 虎 is a late kanji, and children's and beginners' materials write とら. | kept 虎 (とら): the kana row resolves to no entry |
| 12 | 鼠 | 1, 2 | change → ねずみ | Confirmed: nobody writes 鼠 for beginners, and ねずみ covers the rat picture too. | kept 鼠 (ねずみ): the kana row resolves to no entry |
| 13 | 蛇 | 1 | change → へび | Beginners have no use for the kanji 蛇, and textbooks write へび. | kept 蛇 (へび): the kana row resolves to no entry |
| 16 | 蝶 | 1, 2 | change → ちょう | Confirmed: 蝶 is not jōyō, and ちょう is the standard dictionary form for learners. | kept 蝶 (ちょう): the kana row resolves to ちょう "just a minute" (j:2449460) |
| 17 | 林檎 | 1, 2 | change → りんご | Confirmed: textbooks, menus and shops all write りんご. | yes |
| 18 | 蜜柑 | 1, 2 | change → みかん | Confirmed: it is always みかん in teaching materials and daily life. | yes |
| 20 | 苺 | 1, 2 | change → いちご | Confirmed: 苺 is not jōyō, and beginners see いちご. | yes |
| 21 | 桃 | 1 | drop | As a line drawing it is a third round fruit beside りんご and みかん, it is the least needed of the three, and the emoji's slang use is a real problem with adult learners. | yes |
| 22 | 西瓜 | 1, 2 | change → すいか | Confirmed: 西瓜 is a jukujikun puzzle, and すいか is the standard form. | yes |
| 25 | 人参 | 1, 2 | change → にんじん | Confirmed: supermarkets and textbooks write にんじん, and the kanji also suggests ginseng. | yes |
| 26 | 茄子 | 1, 2 | replace → じゃがいも | Rather than respelling it なす, replace it: potato is the more basic vegetable (カレー, 肉じゃが), the eggplant emoji has a slang meaning, and the kana form resolves to じゃが芋 with the OpenMoji potato. | yes |
| 30 | お握り | 1, 2 | change → おにぎり | Confirmed: お握り is almost never written, and おにぎり is universal. | yes |
| 31 | 弁当 | 1, 2 | keep | Overruled for now: お弁当 is the better teaching form, but only the 弁当 entry has the bento picture, so お弁当 goes to 'wanted' and a picture remap is a follow-up. | yes |
| 38 | 肉 | 1, 2 | keep | The word and picture are right; showing 'meat' before 'flesh' is a sense-order fix that the builder cannot make in this change, so it is listed as a follow-up. | yes |
| 43 | 団子 | 1, 2 | change reading だんご, gloss dango (sweet rice dumplings on a skewer) | Keep it with teacher 1's gloss: the picture is distinct and collides with nothing, children like it, and the proposed replacement 頭 has no picture. | yes |
| 45 | 茶 | 1, 2 | replace → お茶 おちゃ | Bare ちゃ is the wrong word to teach, so accept お茶 even though only the Mulberry cup of tea is available; keep it in a different session from コーヒー until the handle-less teacup is remapped (follow-up). | yes |
| 48 | ビール | 2 | drop | Children use this section too, so an alcohol word does not belong in section 0; ジュース has no picture yet and goes to 'wanted'. | yes |
| 49 | 皿 | 1, 2 | keep | Both teachers are right that the picture is weak, but it is the only plate picture, so keep 皿 and schedule it in a different session from フォーク. | yes |
| 50 | 箸 | 1 | change → はし | Beginners' textbooks write はし, and 箸 is a late kanji; keep the match fixed to j:1476410, not 橋 or 端. | kept 箸 (はし): the kana row resolves to no entry |
| 54 | 目 | 1, 2 | keep | The card should reach the N5 kanji 目, but the 'usually kana' flag cannot be overridden in this change, so it is a follow-up. | yes |
| 59 | 足 | 1 | change reading あし, gloss foot; leg | あし covers the whole leg, and learners should know that from the first card. | yes |
| 60 | 男の子 | 1 | replace → 子供 こども | 子供 is the more basic N5 word and needs only one child picture, which removes the boy/man and girl/woman look-alike pairs at the picture stage. | yes |
| 61 | 女の子 | 1 | drop | Its face picture is nearly identical to 女の人, 子供 now covers the child picture, and 男の子/女の子 can come later in the course. | yes |
| 68 | 警察官 | 1 | change → おまわりさん | おまわりさん is the word beginners actually hear and use, and in kana it resolves to お巡りさん with the same police-officer picture. | yes |
| 92 | 山 | 1, 2 | keep | As with 目, the card should reach 山, but the flag override is outside this change and is listed as a follow-up. | yes |
| 95 | 葉 | 1, 2 | change → 葉っぱ はっぱ | Teacher 2's fix is better than dropping the word: はっぱ is what learners say, it removes the は/歯 clash, and it keeps the Mulberry leaf picture. | yes |
| 97 | 桜 | 1, 2 | drop | Confirmed: in line drawings it cannot be told apart from 花; 海 has no picture yet and goes to 'wanted'. | yes |
| 102 | 椅子 | 1, 2 | change → いす | Confirmed: beginners' textbooks write いす, and 椅 is rarely written. | kept 椅子 (いす): the kana row resolves to no entry |
| 106 | 鍵 | 1, 2 | change → かぎ | Confirmed: textbooks write かぎ, and 鍵 is a 17-stroke late kanji. | kept 鍵 (かぎ): the kana row resolves to no entry |
| 109 | 眼鏡 | 1, 2 | change → めがね | Confirmed: in practice it is めがね/メガネ, and 眼鏡 is an irregular reading. | kept 眼鏡 (めがね): the kana row resolves to no entry |
| 113 | ペン | 2 | keep | ボールペン is the better classroom word but has no picture yet, so it goes to 'wanted' and ペン stays for now, scheduled apart from 鉛筆. | yes |
| 115 | 電話 | 1 | keep | The word and picture are right; showing 'telephone' before 'telephone call' is a sense-order follow-up. | yes |
| 118 | ギター | 2 | keep | It is not core, but it is an easy katakana loanword with a distinct picture, and the proposed replacement 寝る has no picture yet (see 'wanted'). | yes |
| 127 | シャツ | 1, 2 | keep | No T-shirt picture exists, and putting the outer-garment sense first is a sense-order follow-up the builder cannot make now. | yes |
| 132 | タクシー | 2 | drop | In line drawings it is the 車 picture plus a small roof sign, so the two cannot be told apart at the picture stage; 車 is the basic word. | yes |
| 133 | 電車 | 1, 2 | keep | 電車 is too important to drop, and its only picture is the locomotive, so keep it now and list a commuter-train picture under 'wanted' and as a follow-up. | yes |
| 140 | ホテル | 1, 2 | drop | Confirmed: it is the least needed of the look-alike building pictures and the closest to 病院. | yes |
| 143 | 郵便局 | 2 | drop | Its picture depends on the 〒 mark that foreign beginners do not know, it adds to the building look-alikes, and it is a long word for week one. | yes |
| 150 | 聞く | 1, 2 | keep | No listening picture exists, so keep it but teach it next to 音楽 and in a different session from 耳; a better picture is a follow-up. | yes |
| 151 | 料理 | 1, 2 | drop | Confirmed: the fried-egg-in-a-pan picture reads as たまご, and 料理 is a noun among the verbs; 食べる has no picture yet and goes to 'wanted'. | yes |

Added: 財布 (wallet); 携帯電話 (mobile phone).

Wanted (no picture yet, for the picture work): 食べる (to eat): A person eating from a bowl with chopsticks.; 書く (to write): A person or hand writing on paper, without a separate pen object that could be read as ペン.; 寝る (to sleep): A sleeping person with 'Zzz', not just a bed, so it does not clash with ベッド.; 海 (sea): Sea waves (e.g. OpenMoji 'water wave'), clearly different from the 水 droplet.; ジュース (juice): A glass with a straw and a fruit slice, clearly different from the glass of milk.; お母さん (mother): A mother with a child, distinct from 女の人 and from the 家族 picture.; お父さん (father): A father with a child, distinct from 男の人 and from the 家族 picture.; ズボン (trousers): A pair of trousers (e.g. OpenMoji 'jeans').; 頭 (head): A head with the whole head highlighted; this replaces the current wrong mapping.; お弁当 (boxed lunch): The existing OpenMoji 'bento box', mapped to the お弁当 entry.; ボールペン (ballpoint pen): A ballpoint pen (the current OpenMoji pen could be remapped), clearly different from the pencil.; 電車 (train): A modern electric commuter train (OpenMoji 'train', 'metro' or 'tram car'), checked against the 駅 picture.

Follow-ups the adjudicator raised:

- Sense order on the card back: show 'meat' first for 肉 (j:1463520), 'telephone' for 電話 (j:1443840), and the general outer-garment 'shirt' sense for シャツ (j:1061520).
- Override the JMdict 'usually written in kana' flag for the main sense of 目 (j:1604890) and 山 (j:1302680) so the cards reach the kanji. Review 犬 and 猫 the same way (textbooks write them in kanji); 帽子 can be decided later.
- Picture remaps: the OpenMoji 'teacup without handle' to お茶 (so it no longer looks like the coffee cup), 'bento box' to お弁当, 'train'/'metro' to 電車, and a correct picture for 頭.
  - Done on merge with #274: お茶 now uses the OpenMoji 'teacup without handle' (1F375) and 手紙 the OpenMoji envelope (2709). The #274 picture review removed both Mulberry pictures.
- New pictures needed: a plain empty plate for 皿 (without the fork), a person listening with headphones for 聞く, and a T-shirt or outer shirt for シャツ.
- Confirm the kana forms resolve to the intended entries: くま→j:1246850 (not 隈), ぞう→j:1351830 (not 像), はし→j:1476410 (not 橋/端), かぎ→j:1260490, さる→j:1177390, おまわりさん→お巡りさん, じゃがいも→じゃが芋.
- Check that j:2796520 is the main ビール entry before the word is used later in the course.
- Check that the bear and panda line drawings are distinct enough. If 男の子/女の子 return later, they need pictures clearly different from 男の人/女の人, and 子供 should not be paired with a 'boy' picture.
- Teacher notes: in speech, learners will mostly hear おさら, おはし and おみず, so add these polite forms to the audio or example sentences in later sections.

## Russian (#724)

`starter-ru.json` (150 words) was chosen for qinqin and **reviewed by agents acting as native-speaker teachers, not yet
by a person** (`humanReviewed: false`; the `attribution` says so). Licence: CC BY-SA 4.0 (`NOTICE`).

### How it was made

1. **Pool.** The A1–A2 words of `ru-levels` (#718: OpenRussian's levels with the review's placements,
   `server/tools/russianpacks/levels-overrides.tsv`), built locally from the pinned OpenRussian export (commit 50e210c)
   and the owner's levels export (`levels-pin.json`); nothing outside A1–A2 was used. Each word names its `ru-words`
   entry by key (`ко́шка|noun`), so the stressed reading and the part of speech pick the entry (писа́ть, not пи́сать;
   the adjective бе́лый, not the noun).
2. **Draft (the builder, 2026-12-21).** 151 words and 11 alternates across people and family, numbers, food, the home,
   the body, clothes, transport, places, nature and seasons, colours, a few verbs and animals. Pictures from
   `images-openmoji` and `images-mulberry` only: every picture was rendered and looked at; reused from the Chinese and
   Japanese sets where the same picture fits. The pictures are hand-made map rows keyed by the `ru-words` key
   (`scripts/images/<pack>/manual.tsv`); the matcher does not run for Russian.
3. **Round 1, two teachers, independently** (`claude -p --effort high`, no tools), with the list, each word's stress,
   its English and German set gloss, a description of its picture, the first meanings of `openrussian-en` and
   `openrussian-de` (what the card shows), the alternates and the builder's notes on look-alike pictures:
   - `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ to adults, ТРКИ elementary to
     first level (A1–B1), strict about stress, ё and register;
   - `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to
     German- and English-speaking adults and children and makes picture-card materials; checks the German and English
     glosses and false friends.
4. **`ru-adjudicator`** (the head of an РКИ department) decided every point with the builder's hard facts (which
   pictures exist, what the meaning packs show, that the packs cannot be edited in this item).
5. **Round 2.** Both teachers checked the applied list; **two native German reviewer agents** (`de-reviewer-1`, a
   translator and editor of learning materials from Hamburg; `de-reviewer-2`, a German teacher and editor of children's
   picture dictionaries from Vienna and Munich) read every German gloss. The adjudicator decided round 2 and found one
   blocking point (the reordering had put new look-alikes side by side); the builder applied the four swaps it named,
   which ended the review with no blocking point.
6. **Checked by the tests**: every word resolves to its key in a cut of the real packs (`../testdata/ru`), carries its
   form and stressed reading, gets the picture the set names from the committed mappings, has a meaning in both
   meaning packs, and no English gloss, German gloss or picture is used twice (`dictionaries_test.go`,
   `rufixture_test.go`, `starter_test.go`).

### What the review changed

- **Out:** пи́во and вино́ (children use the list; the Chinese and Japanese sets dropped beer), фильм (кино́ covers it;
  the two film pictures look alike), аэропо́рт (its only picture is an aeroplane, like самолёт), ча́шка (no plain cup
  exists; "hot beverage" reads as ко́фе), гуля́ть (its German pack meanings carry sexual and drinking slang; it returns
  with en "to stroll", de "spazieren gehen" once the meaning pack is corrected).
- **In** from the alternates: остано́вка ("bus stop"), ва́нная, у́тро, рабо́тать, пра́здник ("celebration").
- **Pictures:** молоко́ a milk bottle (the glass of milk looked like стака́н), стака́н a plain drinking glass (the tumbler
  with ice read as whisky), чай a teapot (the handle-less bowl is East Asian, and looked like рис), телефо́н a mobile
  phone (the desk telephone looked like звони́ть's receiver), ночь a moon and stars (the night skyline looked like
  го́род), метро́ the circled M (the Moscow metro sign), трамва́й the tram with its pantograph, по́езд the high-speed
  train, мя́со a cut of meat (the old picture held a sausage, like колбаса́), таре́лка a plain plate (the old one held a
  fork), па́спорт a plain passport (the old one had a British coat of arms), си́ний the dark blue blot.
- **English glosses:** студе́нт "university student" (a pupil is учени́к), де́вочка "little girl" (a young woman is
  де́вушка), пода́рок "gift", звони́ть "to phone", вокза́л "railway station", тетра́дь "exercise book", боти́нок "boot",
  самолёт "plane" (the list is British English), ша́пка "winter hat" (a cap is ке́пка).
- **German glosses:** биле́т "Ticket" (not only a travel ticket), ба́бушка "Oma" and де́душка "Opa" (the register of
  Mama and Papa). Both German reviewers found no blocking point; regional words (Spital, Paradeiser, Velo, Bub) were noted
  and not used.
- **Order:** the list opens with short, distinct words in easy Cyrillic and the animals (ма́ма, дом, ко́шка, вода́, па́па,
  соба́ка, суп, такси́ …), splits the numbers 0–5 and 6–10, and keeps every family picture (the Mulberry diagrams differ
  only by the highlighted face) at least 11 places from every other, and the other look-alikes (стол/стул,
  ру́чка/каранда́ш, телефо́н/телеви́зор, банк/музе́й, у́хо/слу́шать, the sun pictures) apart.

### Not applied, and why

- компью́тер as OpenMoji "desktop computer" (both teachers): in the black line style it is nearly the television; the
  laptop stays, and ноутбу́к is a wanted word.
- пять is `пять|noun` while the other numerals are `other`: the key is `ru-words`' (OpenRussian files the numeral so)
  and is never shown.
- фрукт and о́вощ (alternates): the singular is unnatural to teach (фру́кты, о́вощи), and the fruit picture holds an
  apple; за́втрак, обе́д, у́жин: their pictures repeat other cards' (cups, plates, sandwiches).
- лицо́ keeps the smiling face and са́хар the bowl of sugar: no better picture exists (wanted: a neutral face, sugar
  cubes).

### Release checks (owner)

- писа́ть must be read писа́ть, not пи́сать ("to pee"), by stock Android and iOS Russian voices; if either gets it wrong,
  лифт (lift / Aufzug, OpenMoji elevator) takes its place.
- бе́лый and чёрный blots visible in Day and Night; at card size, весна́ shows new leaves (not ле́то's tree), у́тро a
  clear horizon, and больни́ца, гости́ница and шко́ла differ by shape.

### Follow-ups for the meaning packs (`server/tools/russianpacks/gloss-overrides.tsv`, its own review)

The card shows the installed meaning pack's meaning, not the set's gloss, so these first meanings mislead a beginner:
- High priority: гуля́ть de (slang among the meanings; then гуля́ть returns to the set), стул de "Stuhlgang" (a correct
  medical sense, but not on a child's first card: label it or move it later).
- Wrong first meaning: ноль en "nil" (→ zero), муж de "Mann" (→ Ehemann), врач en "physician" (→ doctor), па́спорт de
  "Personalausweis" (→ Pass, Reisepass), мя́со en "flesh" (→ meat), нога́ de "Fuß" (→ Bein), ша́пка en "cap" (→ hat),
  вокза́л en "station building" (→ railway station), ру́чка de "Stift" (→ Kugelschreiber), пра́здник en "holiday" (→
  celebration, festive day; public holiday).
- Cosmetic: жёлтый en "or"; таре́лка, ло́жка, ви́лка, у́тро, носо́к de with articles ("Der Teller", "der Morgen",
  "die Spitze"); слу́шать de "* hören (nur im Sinne …)" (→ zuhören, hören); рабо́тать de a bare "sein"; ро́зовый de
  "Rosen-"; носо́к de "Näschen"; телефо́н de "Fernsprecher"; дива́н "Diwan", ма́льчик "Knabe", ша́пка "Kappe" (dated or
  misleading); нос de "Bug" (→ Bug (Schiff)).
- Card notes (a feature): магази́н (false friend: shop, not magazine), студе́нт (university only), рука́ (hand and arm),
  нога́ (leg and foot), ма́сло (butter and oil), дом (also home, block of flats), ва́нная and ва́нна.

### Wanted (need a level placement and a picture)

день (to pair with ночь), кварти́ра, друг, нож, голубо́й ("hellblau", with си́ний), есть ("to eat"), чита́ть, де́рево
(the seasons are trees), мяч, игру́шка, пти́ца, ло́шадь, мо́ре, ноутбу́к; pictures: a plain cup (ча́шка), an airport
(аэропо́рт), sugar cubes, a neutral face.

## European Portuguese (#748)

`starter-pt.json` (151 words) was chosen for qinqin and **reviewed by agents acting as native-speaker teachers, not yet
by a person** (`humanReviewed: false`; the `attribution` says so). Licence: CC BY-SA 4.0 (`NOTICE`).

### How it was made

1. **Pool.** Common, picturable words of Portugal from `pt-words` (the portuguese-packs build), pt-PT vocabulary only
   (autocarro, comboio, pequeno-almoço, telemóvel, frigorífico, never the Brazilian word) and AO1990 spelling as used in
   Portugal. Each word names its `pt-words` entry by key (`gato|noun`; `sumo|noun|2`, `metro|noun|2` and `meia|noun|2`
   pick juice, the underground and sock). The card front is the noun with its definite article, from the entry's
   gender (`o gato`, `a casa`, `os óculos`); verbs, adjectives and numbers are bare.
2. **Draft (the builder, 2026-12-22).** 183 words. Pictures from `images-openmoji` and `images-mulberry` only, every one
   rendered and looked at; hand-made map rows keyed by the `pt-words` key (`scripts/images/<pack>/manual.tsv`); the
   matcher does not run for Portuguese.
3. **Round 1, two teachers, independently**, with the list, each word's article, IPA, English and German set gloss, the
   pictures as drawn, and the first two meanings of `enwiktionary-pt-en` and `dewiktionary-pt-de` (what the card shows):
   - `pt-teacher-1`: a native speaker from Lisbon, twenty years teaching Portuguese to beginners, adults and children;
   - `pt-teacher-2`: a native speaker from Porto who taught Portuguese in Germany and makes children's picture
     materials; strict about pt-PT against pt-BR.
   Two native German reviewer agents (`de-reviewer-1`, a translator and editor from Hamburg; `de-reviewer-2`, an editor
   of children's picture dictionaries from Vienna and Munich) read every German gloss and German card meaning.
4. **`pt-adjudicator`** (a Lisbon teacher-trainer) decided every point with the builder's hard facts (which pictures
   exist, that the meaning packs cannot be edited in this item) and cut the list to 153.
5. **Builder changes after round 1.** `ler` out (its only picture, Mulberry `read_to`, is not a plain drawing the server
   accepts); `comer` takes OpenMoji 1F37D (fork and knife with plate) for the same reason. The pack build marks
   plural-only nouns and fixes one gender (`server/tools/portuguesepacks/grammar-overrides.tsv`: óculos, calças
   plural-only; bebé masculine), so the fronts read `os óculos`, `as calças`, `o bebé`.
6. **Round 2** on the applied 152 words: both teachers and a German reviewer, then the adjudicator. Teacher 2 called
   three pictures blocking; the adjudicator ruled: laranja takes Mulberry `orange` (the outline tangerine read as maçã);
   paragem out (OpenMoji's bus stop is an "H" sign, which in Portugal means hospital, and no other picture exists);
   comer keeps its picture and moves next to beber, far from garfo and faca; professor moves away from óculos (the
   teacher wears glasses). **No blocking point remained.**
7. **Checked by the tests**: every word resolves to its key in a cut of the real packs (`../testdata/pt`), the front
   carries the article its gender gives (óculos, calças, bebé checked by name), the variety is not Brazilian or
   pre-1990, the word has a meaning in both meaning packs, it gets the picture the set names, and no English gloss,
   German gloss or picture is used twice (`dictionaries_test.go`, `ptfixture_test.go`, `starter_test.go`).

### What the review changed

- **Out (round 1):** marido, menina, armário, banheira, telefone, lápis, caderno, jornal, passaporte,
  cachecol, bota (its German meaning), luva, cara, estação, táxi, navio, museu, teatro, noite, primavera, outono,
  festa, limão, salada, sal, manhã (the sunrise reads as sunset), prato and açúcar (bowls like sopa), estudante, casaco,
  trabalhar, tomate ("Hoden" among its German meanings). **Round 2:** paragem; `ler` for want of a picture.
- **Kept against one teacher:** rapaz (a core word, 20+ places from the other faces), computador (the laptop is distinct
  from the screens), saia, cor-de-rosa, guitarra (in Portugal guitarra covers the electric guitar of the picture).
- **Glosses:** ouvir en "to hear"; metro en "metro"; correr de "rennen"; bilhete de "Ticket"; loja de "Laden".
- **Order:** 0-5 and 6-10 apart; colours in two groups; the Mulberry family diagrams (which differ only by the
  highlighted face) at least 18 places apart; faces, sky, bowls, round foods, trees, screens, vehicles and buildings
  spread; long compounds (guarda-chuva, pequeno-almoço) last.

### Not applied, and why

- A person-eating picture for comer and a reading picture for ler: Mulberry's `eat_to`, `eat_1_to`, `eat_2_to`,
  `bite_to`, `chew_to` and `read_to` are refused by the server's SVG check; OpenMoji "face savoring food" means
  "delicious" (it is 美味しい in Japanese).
- Other pictures named by the teachers (a male teacher, a potato less like an egg, a glass of water for beber, a plain
  train front for comboio): kept, as no clearer plain picture exists or the look-alikes are far apart.

### Follow-ups for the meaning packs (before the Portuguese packs are published)

The card shows the installed meaning pack's meaning. Release-blocking: en médico "doctor" (today "consulting room"),
carro "car", lua "moon", chá "tea", pássaro "bird", rato "mouse" first; de chave "Schlüssel", nariz "Nase", cadeira
"Stuhl", inverno "Winter", cinema "Kino", correr "laufen, rennen", professor "Lehrer", dente "(Knoblauch-)Zehe"; and,
for children, the slang second meanings of ovo, avião, peixe, beber, amarelo, porco and praia labelled and moved down.
German meanings missing for 35 words (`dewiktionary-pt-de`'s fill) are being added; the test asks for both packs.
Non-blocking: en carne "meat", homem "man", guitarra "guitar"; de comboio "Zug", coelho "Kaninchen", plain words for
loja, hospital, verão; música "Musiker" and uva "Wein" out; IPA (ɨ) in escola, estrela, escrever, one main stress in
guarda-chuva.

### Wanted

ler (a plain reading picture), paragem (a bus-pictogram stop sign), comer (a person eating), noite and manhã (pictures
that do not read as sunset), prato (a flat plate).

## Malay (#210, 2026-12-23)

`starter-ms.json`: 158 everyday words of Standard Malay of Malaysia, each named by its `enwiktionary-ms-en` key (the
word itself; four, matahari, sup, tiket and sofa, resolve to `ms-en-ai`), with an English review gloss and no German
one (no Malay pack has German meanings). The pictures reuse the Portuguese set's concepts for the same meanings; the
seasons, snow, the tram, the metro, cheese and church were left out as not everyday in Malaysia, and local words with
OpenMoji pictures were added (masjid, kelapa, mangga, cili, gajah, monyet, harimau, nanas, tembikai, teksi, pulau).

**Review.** One agent acting as a teacher of Malaysian Malay (DBP usage) read every word, gloss and picture. Applied:
abang "older brother" and kakak "older sister" (not "brother", "sister"); ayam "chicken" (not "hen"); baju "top
(clothing)"; bandar "town, city"; kaki "foot, leg"; oren with an orange-fruit picture (OpenMoji 1F34A, so it does not
read as the colour); added nyamuk, cicak, ketam, udang, jagung, mi, penyu, kampung and orang utan. sifar, not kosong,
for zero (kosong's first meaning is "empty"). Kept: bapa (ayah is the home word; bapa the standard one), datuk (also
a title; atuk/tok at home), the bare roots dengar and tulis beside berenang (all common as written), anjing.

**Meanings.** The card shows the meaning pack's first meaning: buku, bintang, teh, surat and others led with a rare
meaning in Wiktionary's order; `server/tools/malaypacks/sense-first.tsv` (REVIEW-senses.md there) puts the everyday one
first in the pack build. lelaki and perempuan lead with "male", "female" (fine for man, woman).

## Spanish (#207)

`starter-es.json` (151 words) was chosen for qinqin by an agent acting as a native-speaker teacher of the Spanish of
Spain and **reviewed by agents acting as native-speaker teachers, not yet by a person** (two teachers, one of them
German-speaking, and an adjudicator; "The review" below). `humanReviewed: false`; the `attribution` says so. Licence:
CC BY-SA 4.0 (`NOTICE`).

### How it was made

1. **Pool.** Common, picturable words of Spain from `es-words` (the release packs of 2026-12-23): Spain's vocabulary
   only (coche, zumo, móvil, ordenador, patata, gafas, autobús, bolígrafo, nevera, tarta), never a word `es-words`
   labels Latin American (`variety` LatAm) or old. Each word names its `es-words` entry by key, so a homograph whose
   first entry is another word takes the right one: `café|noun` (not the Latin American adjective "brown"),
   `helado|noun`, `chico|noun`, `vestido|noun`, `cerdo|noun`, `móvil|noun`, `naranja|noun`; the colours name the
   adjective (`negro|adjective`, `rosa|adjective`).
2. **Draft (the builder, 2026-12-23).** The Portuguese set's structure and order, word for word where Spain has the
   same everyday word, with the same pictures (hand-made map rows keyed by the `es-words` key in
   `scripts/images/<pack>/manual.tsv` and `map.tsv`, 103 OpenMoji and 48 Mulberry; no new picture). Every word has an
   English and a German review gloss and a meaning in both `enwiktionary-es-en` and `dewiktionary-es-de`.
3. **Changes against the Portuguese list.** Out for want of a German meaning in `dewiktionary-es-de`: plátano (banana),
   metro (`metro|noun|2`), falda, tenedor, váter, frigorífico (nevera instead), pantalones (pantalón instead). Out
   because the card's first meaning is another word: tienda (tent), billete (banknote); entrada (entrance) not taken
   for the ticket picture. Out: conejo (a common vulgar slang meaning in Spain). In their places: tomate, oso,
   elefante, limón, camión, sandía, galleta, león.
4. **Checked by the tests**: every word resolves to its key in a cut of the release packs (`../testdata/es`), the
   variety is not Latin American or old, every noun has a gender (for el/la on the Starter front), the word has a
   meaning in both meaning packs, it gets the picture the set names, and no English gloss, German gloss or picture is
   used twice (`dictionaries_test.go`, `esfixture_test.go`, `starter_test.go`).

### Open questions for the reviewers (answered in "The review" below)

- **Meaning packs (the card shows them):** German avión opens with "Mehlschwalbe" (house martin), ratón with
  "Computermaus", uva with "Wein", pelota and huevo list "Testikel", leche, perro and pez carry slang or insults
  second; English carne opens with "flesh", profesor with "professor", coche with a regional label, zapatilla's first
  meaning is Catalan. Which are release-blocking (as Portuguese listed them)?
- **Words:** madre/padre or mamá/papá for a first list; escuela or colegio for the school picture; nevera or
  frigorífico; tarta for the birthday-cake picture; pelota or balón for the football; camión's gloss "lorry".
- **Order and look-alikes:** the Portuguese order was kept; check tomate/manzana/fresa, limón/naranja,
  camión/autobús/coche, oso/elefante/león and the Mulberry family diagrams.
- **Starter mode for Spanish** (`starterProfile`, `docs/contracts/starter/stages.json`, contract 289): added after the
  review. A Spanish workspace offers the set; the front shows a noun with el, la, los or las from its `es-words`
  grammar, and el before a feminine noun with a stressed initial a (*el agua*: the IPA begins with ˈa; la abuela keeps
  la); in this set that is agua alone, and gafas is the one plural-only noun (las gafas); mar, médico and bebé are of
  common gender and stay bare. The Sources page text (`sources.core.starterWords`, `sources.core.topicLabels` in eight
  languages) names Spanish.

### The review (2026-12-23)

The set and the Spanish theme decks (`plugins/data/es-decks/REVIEW.md`) went as one packet each to two agents working
independently (no tools), then to an adjudicator who saw both reviews and decided every finding:

- `es-teacher-1`: a native speaker of the Spanish of Spain from Salamanca, who teaches Spanish to adult beginners.
- `es-teacher-2`: a native speaker of the Spanish of Spain from Madrid who also speaks German and teaches
  German-speaking learners; read the German glosses and meanings with the Spanish.
- `es-adjudicator`.

On the set, `es-teacher-1` raised 28 findings (22 accepted as proposed, 4 with changes, 2 refused), `es-teacher-2` 39
(35, 3, 1). Refused: escuela → colegio (S45: escuela is the general word and fits the picture; colegio is taught in both
false-friend decks), dropping „rücken“ from correr (S125: *córrete un poco* is everyday Spain usage) and a plural note
(S105).

Applied to `starter-es.json`: pelota's picture is OpenMoji 1F3BE (a small ball; a football is a *balón*), barco is
"boat, ship" / „Schiff, Boot“ with the ship 1F6A2 (a sailing boat is a *velero*), tarta „Torte, Kuchen“, televisión
"television, TV" / „Fernsehen, Fernseher“, regalo "gift, present"; the map rows of pelota and barco changed with them
(`scripts/images/openmoji/manual.tsv` and `map.tsv`; the images packs need a rebuild to serve them). Not applied:
naranja's picture stays Mulberry `orange`, which the review took for the colour swatch: Mulberry's
`symbol-info.csv` (the pinned 3.6.1) files it under Food Fruit, and `pt` uses it for laranja.

62 of the 339 lines of `server/tools/spanishpacks/gloss-overrides.tsv` are the Starter words' meanings (vulgar and
slang senses removed or labelled: perro, pelota, huevo, leche, cuchara, oso …; avión's „Mauersegler“ out and
„Mehlschwalbe“ last; the word before its definition: hombre „Mann“, silla „Stuhl“, barco „Schiff“, profesor; carta's
"map" now "playing card"; gato the car jack).

Follow-up: escribir's conjugation offers the archaic participle *escripto* beside *escrito* (S101). Resolved
(2026-12-23): English Wiktionary tags *escripto* Argentina and Uruguay, and the tables now leave out forms of the
Americas only as they leave out voseo's (`server/tools/spanishpacks/REVIEW.md`, "Follow-ups round 1").

## Korean (#209)

`starter-ko.json` (153 words) was chosen for qinqin and **reviewed by agents acting as native-speaker teachers, not yet
by a person** (`humanReviewed: false`; the `attribution` says so). Licence: CC BY-SA 4.0 (`NOTICE`).

**How the review was run, plainly:** the session that built the set had no tool to start separate reviewer agents, so
rounds 1 and 2 below were done by the building agent itself, acting in turn as each reviewer named. Round 3 was run by
two **independent** agents started for it, each with only the list (form, English and German gloss, picture) in front
of it. **A review by a person is still owed** before `humanReviewed` changes.

### How it was made

1. **Pool.** Common, picturable words of the Basic Korean Dictionary (`ko-words`), its beginner level (`level` attr)
   first and by frequency (`ko-frequency`), plus one intermediate word (포크) and none of the advanced level.
   Homographs are common, so every word names its `ko-words` entry by key (`krdict:66371`, 사과 the apple, not
   `krdict:15830` the apology; 차 the tea `krdict:61117`, not the car; 눈 the eye, 배 the ship, 말 the horse, 이 the
   tooth, 다리 the leg, 달리다 to run, 쓰다 to write, 듣다 to hear, 기타 the guitar). A set may hold one word per written
   form, so of 눈 (eye, snow) only the eye is in. The numbers are the native ones (하나 to 열) by their numeral entries,
   the colours the -색 nouns (빨간색, 파란색). No reading is named: the key tells the homographs apart, and the front
   takes the entry's standard pronunciation (`pron`) itself, in brackets where it differs from the spelling (학교 [학꾜]).
2. **Draft (the builder, 2026-12-23).** 212 words, cut to 153 (the intermediate animals, the bathroom things, most
   buildings, the less common clothes and foods out). Pictures from `images-openmoji` and `images-mulberry` only, each
   concept one already in the committed maps (most of them the pictures the Russian and Portuguese reviews passed);
   hand-made map rows keyed by the `ko-words` key (`scripts/images/<pack>/manual.tsv`, 105 OpenMoji and 48 Mulberry);
   the matcher does not run for Korean.
3. **Round 1:** `ko-teacher-1` (a Seoul teacher of Korean to adult beginners) and `de-reviewer-1` (a German editor of
   picture dictionaries) on the 153 words.
4. **Round 2:** `ko-teacher-2` (a maker of Korean picture materials for children, strict about how a Korean child reads
   a picture) on the reordered list, then the same German reviewer.
5. **Round 3 (independent agents, 2026-12-23):** `ko-teacher-3` (a Seoul teacher of Korean to English-speaking
   beginners) and `de-teacher-3` (a German teacher who knows Korean), each started fresh on the list alone. Neither
   found a blocking point.
6. **Checked by the tests**: every word resolves to its key in a cut of the real packs (`../testdata/ko`), writes the
   form the key gives, is not an advanced word, has a meaning in `krdict-en`, gets the picture the set names, and no
   English gloss, German gloss or picture is used twice (`dictionaries_test.go`, `kofixture_test.go`, `starter_test.go`).

### What the review changed

- **Round 1:** 휴대폰 → 핸드폰 (`krdict:58170`; both beginner words, 핸드폰 the one people say, more frequent in the
  frequency list). The Mulberry family diagrams (할머니, 할아버지, 아들, 딸, 남편, 아내, which differ only by the
  highlighted face) were six in a row; now at least 15 places apart. The colour swatches in two groups (검은색, 흰색,
  분홍색 after 밤). 자동차 moved away from 차 (the tea at 13: a learner who meets 차 as tea next to 자동차 as car is
  confused, as 차 alone also means car).
- **Round 2:** 경찰 en "police", de "Polizei" (the word is the police; the picture of an officer still fits).
- **Round 3:** 경찰 en "police officer", de "Polizist" (both reviewers: the picture is one officer, and everyday
  speech uses 경찰 for the person); 모자 en "hat" → "cap" (the picture is a cap; de "Mütze" was right); 할머니, 할아버지
  de "Großmutter", "Großvater" → "Oma", "Opa" (the register of 엄마, 아빠 "Mama", "Papa"); 편의점 de "Minimarkt" →
  "24-Stunden-Laden"; the seven -색 colours de as nouns ("Rot", "Weiß"), as the Korean words are nouns. Not taken:
  Lehrer/Lehrerin-style pairs (the other sets use one form), 녹차 for 차 or 뛰다 for 달리다 (both reviewers called the
  current choice acceptable). Words they found missing (사람, 친구, 옷, 신발, 방, 컵, 하늘, 김치, 동생, 보다) are for a
  second set; most have no plain picture.
- **Kept against a reviewer:** 먹다 with OpenMoji 1F37D (fork and knife with plate; Korean meals use spoon and
  chopsticks, but no plain picture of a person eating exists, as the Portuguese review found) and 20 places from 포크;
  하나 to 열 with Mulberry's digits (a Korean reads the digit 1 as 일, but the native numbers are the counting words a
  beginner needs and no picture of a quantity exists); 대학생 with the graduation cap (reads as a graduate too; the
  Russian set has the same picture); 이 for tooth (standard; 이빨 is the children's and slightly coarse word).

### Follow-ups for the meaning packs

The card shows `krdict-en`'s meaning, not the set's gloss. Its other meanings include a slur for 개 ("son of a
bitch"), "pretty woman" for 꽃 and "sleep with, have sex" for 자다 (krdict's fifth sense); 커피 starts with "coffee fruit,
coffee powder"; 바지 is "pants" (US). 개's insult sense is now labelled "(derogatory)" (so it is marked rude and
never a plain meaning) and 커피's first sense reads "coffee, coffee beans, ground coffee" (since the ko-decks review, round 1; `server/tools/koreanpacks/overrides.tsv`,
from the next Korean data build). The others are worth an override or a reordering in the pack build before Korean Starter mode is offered to children. There is no German
meaning pack for Korean yet; the set's German glosses are review notes only.

### Wanted

A picture of a person eating (먹다), a snow picture for a second set (눈 the snow cannot share a form with the eye), a
Korean-style pear (배 the fruit; OpenMoji's pear is the European shape), a picture of a quantity for the native numbers.

## Lithuanian (#206, 2026-12-23)

`starter-lt.json`: 148 everyday words of Standard Lithuanian, each named by its `lt-words` key (`katė|noun`; six
words Wiktionary lacks, tėtis, suknelė, striukė, rašiklis, salotos and šventė, name their `lt-words-ai` entry),
with the entry's accented reading (vaĩkas), an English and a German review gloss. The pictures reuse the Russian set's
concepts for the same meanings. Left out: the metro and the tram (Lithuania has neither), the husband (vyras is already
the man), the exercise book, pink and the handbag (their everyday words, sąsiuvinis, rožinis and rankinė, are not in the
dictionary yet). Added: medis, mėnulis, jūra, valgyti.

**Review.** One agent acting as a teacher of Standard Lithuanian read every word, gloss, accent and picture, in two
rounds. Applied: dukra, not duktė (the everyday word for daughter), and two glosses. Kept after the second round:
berniukas for the boy (vaikinas is a lad or a boyfriend), tėtis for dad (tėvas is formal), ryžis for rice (Lithuanians
say ryžiai, the plural is in its forms), rudas for brown (its second sense is the reddish brown of a fox), kinas for the
cinema, skambinti and telefonas with the receiver and the mobile as in the Russian set.

**Dictionary follow-ups** (next data refresh, not set changes): no accent marks for tėtis, berniukas, suknelė, striukė,
rašiklis, salotos, ledai, šakutė and šventė, so their front shows the word as written; berniukas has no English meaning
and nulis, sūris, dviratis and lietus no German one; ryžiai, rudas's "red" sense and kinas's "a Chinese" homonym want
their own rows or notes.

## German (2026-12-24)

`starter-de.json`: 161 everyday German words, each named by its written form, which is the key of every German
dictionary (`Katze`, `essen`; the noun Essen and the verb essen stay apart), with an English and a Croatian review
gloss (`glossHr`): German is learnt here with English meanings (`enwiktionary-de-en`) or Croatian ones
(`dewiktionary-hr`, `de-hr-ai`), and every word has a meaning in both. The pictures reuse the other sets' concepts for
the same meanings. A noun's Starter front shows the first article of its article line (`dewiktionary-hr` merges
regional and homograph genders into one line, der/das Tee, der/die Hut, whose first article is the standard one;
`TestGermanSetNamesItsKeysArticlesAndBothMeanings` checks the first article is the same in every pack).

**How it was made.** The builder drafted 159 words from the Spanish set's order and the German glosses of the other
sets, kept only words with a meaning in both languages, and left out Bank (bench and bank), See (der See, die See),
Eis (English Wiktionary leads with "genitive of Ei"), Messer ("measurer" first) and weiß ("I know" first). Two teacher
agents reviewed it independently: a native German DaF teacher of English-speaking adults, and a bilingual teacher of
German to Croatian learners who checked the Croatian meanings and false friends. An adjudicator decided every point.

**What the review changed.** People earlier (Mann, Frau, Kind, Junge, Mädchen in the first 45); Fisch/Tisch, Zahn/zehn
and Kuchen/kochen kept apart; Stuhl kept away from Tisch (Croatian stol is the table); Oma and Opa closer; the food and
kitchen run at the end broken up; seasons spread out. Pictures: Ball takes the football (OpenMoji 26BD, not the tennis
racquet), blau the Mulberry blue, Kuchen a plain cake (E0C7; the birthday cake is a Torte), Orange the fruit (1F34A).
Dropped: Wurst (its second English sense is vulgar), Wassermelone, Traube, Motorrad, Affe, Löwe, Straßenbahn, Gitarre,
Kugelschreiber. Added: Toilette, Bahnhof, arbeiten, Salz, Frühling, Herbst; the adjudicator's Messer and weiß were
swapped by the builder for Zeitung and Ente (their first English meanings, above). Kept: Sohn and Tochter (the family
pictures every set uses), laufen ("to run, to walk"), Bär, Schwein.

**Dictionary follow-ups** (data work, not set changes; full list in the adjudicator's notes; PR 979 put the everyday
meaning first for Fuß, Glas, Tasche, Junge, Kino, Uhr, Fleisch, Messer, weiß and Eis, so the last three can join a
later round): Croatian first meanings
that name the wrong thing (Fuß noga before stopalo, so it clashes with Bein; Glas staklo before čaša; Tasche džep
before torba; null nikakav before nula), non-standard Croatian first (braon, muzika, lađa, bioskop, dite), Junge's
"dјečak" with a Cyrillic ј; English first meanings (Glas the material, Uhr "o'clock", Kuchen "pie", Fleisch "flesh",
Messer, weiß); slang and political senses on beginner words (Ei, schlafen, Schnee, Wurst, blau "drunk", braun); Reis's
article line lists the plural die Reise. Wurst, Student, Taxi and Zucker are
candidates for a later round. After the code review the builder swapped Lehrer and Teller for Polizist and Schal:
English Wiktionary gives them no article line, so an English-meaning workspace would show them bare (the test now
requires an article line in the English pack and in a Croatian one for every noun); they come back when the English
pack carries their articles.

**Added after the first-meaning fix (PR 979).** weiß, Messer and Teller, words the review wanted that had been left
out for their dictionary entries: English Wiktionary now leads with "white" and "knife", and gives Teller its article
line (der Teller). Still out: Eis (both dictionaries list "ice", led, first, so the ice-cream picture would contradict
the card's first meaning) and Lehrer (English Wiktionary still has no article line for it).

## English (2026-12-25)

`starter-en.json`: 163 everyday words of British English, each named by its `en-words` key (`cat|noun`) and written as
the key gives it, with no reading (the Starter front shows the word as written, never IPA), and with an English review
gloss, a German (`glossDe`) and a Croatian one (`glossHr`): English is learnt here with German meanings
(`dewiktionary-en-de`), Croatian ones (`enwiktionary-en-hr`, `en-hr-ai`) or English definitions
(`enwiktionary-en-en`). No word is one `en-words` marks `US`. Pictures: 109 OpenMoji and 54 Mulberry rows, keyed by the
same keys.

**How it was made.** The builder drafted 161 words from the German set's concepts and pictures, in British forms
(trousers, biscuit, autumn, mobile phone, railway station, fridge). Two teacher agents reviewed it independently: a
British English teacher of German-speaking adults (forms, pictures, the German gloss and first German meaning, the
English definition, order), and a bilingual teacher of British English to Croatian speakers (the Croatian gloss and
first meaning, false friends, non-standard Croatian). The builder adjudicated.

**What the review changed.** `glossDe`: watch → Armbanduhr, run → rennen. `glossHr`: run → trčati, watch → ručni sat,
tree → stablo (drvo), hand → ruka (šaka). The numbers eight to ten and the colours spread out. Added: cup and lorry
(163 words). Kept: hear (the German reviewer wanted read instead, but the only picture for read in the packs, the open book, is already book's).

**Meanings fixed in the packs.** Many first meanings named the wrong thing: German dog "der Rüde", train "die
Schleppe" (and Croatian "šlep"), Croatian biscuit "biskvit", Serbian forms such as hljeb and kafa first, and English
definitions that led with the wrong sense (duck's caving passage, hotel's town house, train's back of a dress). They
became 163 lines in `server/tools/englishpacks/gloss-overrides.tsv` (a separate pull request, "fix(englishpacks)",
which also fixed how the build orders Wiktionary's translation tables); fridge got its German meaning, trousers and
glasses their Croatian ones that way.

**Follow-ups** (data work, not set changes; the full reviews are the teachers' notes): chips (en-words has no British
`chip|noun` line for "chips", so the word is out); IPA gaps (cow, mobile phone, railway station and police officer have
no IPA; two is /tu/, four is in brackets, hat /hat/, dress /dɹes/, city /sɪtɪ/); pejorative and colloquial meanings
still after the first word of some meaning lines (pare under money); moon's first English
definition is "any natural satellite of a planet".

## Italian (2026-12-25)

`starter-it.json`: 150 everyday words of standard Italian, each named by its `it-words` key (`gatto|noun`; the rice is
`riso|noun|2`, `riso|noun` being laughter; pink is `rosa|adjective`) and written as the key gives it, with no reading
(the Starter front shows a noun with its article by its first sound: il gatto, lo zaino, l'acqua; never IPA), and with
an English and a German review gloss: Italian is learnt here with English (`enwiktionary-it-en`) or German
(`dewiktionary-it-de`) meanings. No word is one `it-words` marks `regional` or `old`. Pictures: 102 OpenMoji and 48
Mulberry rows, keyed by the same keys.

**How it was made.** An agent acting as an Italian teacher of beginners drafted the list from the Spanish set's
pictures (148 of 151 kept; carta, vestido and oír dropped for misleading first meanings, then lettera took carta's
envelope once its first meaning was fixed). One agent then reviewed it as
two teachers, of English-speaking adults in Florence and of German-speaking adults at a Volkshochschule, and decided
together.

**What the review changed.** Added sentire (to hear; the Spanish set's oír picture), so only vestido's picture is
left out (150 words). The code review then swapped soldi for denaro: the dictionary does not mark soldi plural-only, so
the front would have read il soldi. donna and figlia (two female
figures) and a run of six food words were spread out. Kept: anguria (cocomero is as standard in central and southern
Italy, but its first meaning was odd), madre and padre beside figlio, figlia, nonno and nonna, estate and latte (false
friends for English speakers, but the only words). Not added: vestito (its first German meaning is "der Anzug", a suit,
next to a dress picture).

**Meanings fixed in the packs.** The first meanings of tè (the plant), zuppa ("one of several types of soup"), torta,
succo, uomo ("person"), topo ("mouse, rat"), insegnante (German "die Lehrerin" only), lettera (the letter of the
alphabet, next to an envelope) and sentire ("to feel") became lines in `server/tools/romancepacks/gloss-overrides-it.tsv`.

**Follow-ups.** topo's entry lists the feminine topa, whose first English meaning is vulgar.

## French (2026-12-25)

`starter-fr.json`: 150 everyday words of the French of France, each named by its `fr-words` key (`chat|noun`; the
book is `livre|noun`; the mouse is `souris|noun`; pink is `rose|adjective`) and written as
the key gives it, with no reading, and with an English and a German review gloss: French is learnt here with English
(`enwiktionary-fr-en`) or German (`dewiktionary-fr-de`) meanings. No word is one `fr-words` marks `regional` or `old`.
Pictures: 105 OpenMoji and 45 Mulberry rows, keyed by the same keys.

**The front.** A noun is shown with its definite article, so its gender is learnt with it: le chat, la maison. Where
the article is elided (before a vowel or a mute h) l' hides the gender, so the gender follows in the way French
dictionaries write it: l'eau (f.), l'arbre (m.), l'hôtel (m.). Italian shows l'acqua alone; its gender drill asks un
or un' where the article is l', and the French gender drill asks un or une the same way, but a Starter front with an
indefinite article reads oddly for the mass nouns of the set (une eau, un argent), so the front keeps l' and adds the
gender. An aspirated h keeps le or la (the project's list in `frenchArticles.ts`: le hibou, la hache); the set has no
such noun (huit has one, but a numeral shows no article). Every noun of the set has a gender of its own (a noun of common gender, enfant, médecin, bus, would stand
bare), so enfant, médecin and bus are not in it (autobus is).

**How it was made.** The agent that built it drafted the list from the concepts and pictures of the Italian set, then reviewed it in two teacher roles, of English-speaking adults in
Paris and of German-speaking adults at a Volkshochschule, and decided as the builder. Fresh agents in the same teacher role
reviewed it twice afterwards (below).

**What the review changed.** Left out: enfant and médecin (common gender), bus (common gender in the data; autobus
instead), glace (its first meaning is ice, next to an ice cream), lunettes (not marked plural-only, so the front would
read la lunettes), orange (no German meaning in the pack; poire instead). Added: banane, pizza, lapin, singe, poire.
fille is the girl (OpenMoji's girl, beside garçon's boy; its first meaning is girl, daughter second), and the
daughter's picture is not used. Kept: réfrigérateur (frigo is what people say, but it is colloquial), télévision
(télé likewise), autobus, petit déjeuner (the pack's headword; petit-déjeuner is a spelling of it), professeur (the
masculine; professeure is in its feminine forms).

**Meanings fixed in the packs.** The first meanings of voiture ("(historical) car"), argent (silver), cochon
("(obsolete) piglet"), hôtel (the town house), lettre (the letter of the alphabet, next to an envelope) and verre (the
substance, next to a drinking glass), and the German definitions in place of a translation (Katze, Mutter, Mädchen,
Junge, Wasser, Sonne, Apfel, Mund, Schlüssel, Zug, Fuß, Fahrrad, Kirche, Straßenbahn, Bank, Schokolade, Großvater,
Auto, Schwein, Kaffee, trinken, Geld, Brief, Glas) became lines in `server/tools/romancepacks/gloss-overrides-fr.tsv`.
They reach the packs and `testdata/fr` with the next build.

**Second review (2026-12-25).** A fresh agent acting as a native-speaker teacher of French (France) for adult English-
and German-speaking beginners checked every word, gender, article, gloss and picture again. One fix: bleu showed
Mulberry's `blue_dark` (taken over from the Italian set, where blu is the darker blue beside azzurro); French bleu is
plain blue, so it shows `blue`, as the English and German sets do. Everything else stands: every noun's gender and
elided article is right (homme, hôtel, hôpital and hiver have a mute h), no picture is a near thing or a look-alike of
another word's (neige keeps the snowflake, so it does not look like pluie's rain cloud), and ballon keeps the football
(the Italian palla's tennis ball would be une balle).

**Third review (2026-12-25, round 2).** A fresh agent in the same teacher role checked the words, articles, glosses,
pictures, the front rule and the words left out again, this time against the installed meaning packs' first meanings.
Twenty-two lines went into `gloss-overrides-fr.tsv` (cinéma's German Kino line had come in already):
- English: cinéma's first meaning was the art of film-making (the place, "cinema (movie theatre)", the picture's,
  moves first); gâteau's was a narrow definition ("a sponge cake … as opposed to a denser torte"), now cake.
- German, a definition before the translation, as with the words fixed before: chien (der Hund), cuillère (der
  Löffel), fils (der Sohn), œil (das Auge), nez (die Nase), chapeau (der Hut), femme (die Frau), souris (die Maus),
  beurre (die Butter), couteau (das Messer), guitare (die Gitarre), lion (der Löwe), réfrigérateur (der Kühlschrank),
  bébé (das Baby), été (der Sommer), professeur (der Lehrer).
- German, other: cadeau's list ended in Spende and Vermächtnis (donation, bequest), now das Geschenk; banane's glosses
  carried footnote marks (Banane ^([1])), now die Banane and die Gürteltasche; télévision's first meaning was the medium (Fernsehen), now
  der Fernseher, the set the picture shows and the Starter gloss names.

No Starter word, gender, gloss of the set or picture changed, so `testdata/fr` stands (the lines reach it with the next
build). Checked and kept: every gender and elided article (huit is the set's only word with an aspirated h, and a numeral shows no article); the front rule
l'eau (f.), which is how French dictionaries and classroom word lists mark the gender l' hides; the words left out
(enfant, médecin and bus of common gender, glace, lunettes, orange), each for the reason above; the pictures, none a
near thing or a look-alike (plage's beach umbrella and parapluie's rain umbrella are different scenes). Left as they
are, being right if not ideal: tomate and pastèque, whose first English meaning names the plant ("tomato (plant)")
before the fruit; pomme de terre, whose first German meaning starts with the regional Erdapfel before Kartoffel;
autobus, which in France is said le bus (the data gives bus common gender, so it stays out).

**Follow-ups.** Many German first meanings of words outside the set are still definitions (das Tier jener Gattung…);
the lines above fix the Starter words only.

## Second teacher review (2026-12-29)

A fresh round of agents acting as native-speaker teachers (one per file, not the earlier reviewers) read every item
again, as part of a second review of all Chinese, Japanese and Korean content. They fixed only clear errors (wrong
answers that were also right, false "always/never" claims, wrong readings or translations, wrong facts) and left
matters of taste and larger changes as suggestions for the owner: 0 fixes applied, 18 suggestions not applied.
Every change and suggestion is listed in [`ja/starter-ja.md`](../../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ja/starter-ja.md), [`ko/decks-starter-ko.md`](../../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ko/decks-starter-ko.md), [`zh/starter-zh.md`](../../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/zh/starter-zh.md). Still not reviewed by a person.
