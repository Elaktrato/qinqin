# Graded readers: review notes (#231)

`zh.json` (20 texts, ≈ HSK 1–4) and `ja.json` (15 texts, ≈ N5–N3), five per level, were written for qinqin and
**reviewed by agents acting as native-speaker teachers, not yet by a person**; each file's `attribution` says so and
`humanReviewed` stays `false` until the owner has read them. Licence: CC BY-SA 4.0 (`NOTICE`). Plan:
`docs/superpowers/plans/2026-11-28-231-graded-readers.md`.

## How they were made

1. **Draft (the builder, 2026-11-28).** Five texts a level, mixing stories, dialogues and informational texts, each
   drafted against the level's word list (`hsk-words`, `jlpt-words`) and tuned with the level check
   (`../level_test.go`: the server's segmenter on the shipped dictionaries, the level rule of
   `docs/contracts/graded/`) until every text's computed level was its declared level.
2. **Two teachers per language, independently** (`claude -p --effort high`, no tools), with every text, its names,
   glosses and the check's result, asked for naturalness, level fit, coherence and accuracy, and the glosses:
   - `zh-teacher-1`: a native Mandarin speaker from Beijing, fifteen years teaching adult beginners abroad (HSK 1–3),
     who designs her school's first-year curriculum and writes its reading materials.
   - `zh-teacher-2`: a native Mandarin speaker from Shanghai who teaches at a university language centre and writes
     graded readers (分级读物) for HSK 2–5; strict about idiom, measure words, 了 and 的/地/得, register and accuracy.
   - `ja-teacher-1`: a native Japanese speaker from Tokyo, fifteen years at a Japanese language school from beginners
     to N3, who writes the school's extensive-reading (多読) materials.
   - `ja-teacher-2`: a native Japanese speaker from Osaka (teaching standard Japanese) in a university programme, who
     has written leveled readers for N5–N2; strict about particles, counters, word choice and cultural accuracy.
3. **An adjudicator per language** (the curriculum lead of a Chinese school in Beijing; the head of studies of a
   Japanese school in Tokyo), who saw both reviews and the check and decided every finding.
4. **Applied** by the builder and checked again (both the always-on check and the seeded-database one). Where an
   adjudicated wording put a text above its level, the builder adapted it (below).

## What the review changed

**Chinese** (19 of 20 bodies changed; 我的家 kept as drafted; no title changed):
- Natural spoken forms: 是啊, 不行 (a vendor's refusal, glossed), 还要什么, 那怎么走, 你汉语说得真好, 哪里哪里，我还在学呢,
  运动对身体好, 跑完步, 搬上了车, 八楼, 其实很会爬树, 忘在地铁上, 我帮您查一下, 让她过一个快乐的生日.
- Measure words and V了 objects: 喝了一杯牛奶 (杯 glossed), 一碗面条 (碗 glossed), 一块很漂亮的手表.
- One word per place: 饭馆 for a restaurant (glossed at HSK 1), 食堂 on campus (glossed), 餐厅 in the hotel; 饭店 no
  longer appears.
- Accuracy: pandas' black eye patches and shoulders (周围, 肩膀 glossed) and their home in Sichuan; tea's history
  "two thousand years and more", the regions of each tea and the finger-tap custom of Guangdong; the subway text is
  about big cities, the doors' side, and the QR-code ticket; the rubbish text names the four kinds and says that each
  bin has its colour; the ticket text: a changed ticket cannot be changed again, pets may not go into the carriage.
- Logic: a mistaken watch reference, the doctor's advice to a screen worker (少看…多运动), an umbrella loss told in
  order, a hotel's own shuttle and the luggage sent up, a full name for an adult's self-introduction (张文文).
- Kinds: "我的大学" is a story (a first-person account), so HSK 1 has no informational text; the next batch should add
  one (the adjudicator's note).

**Japanese** (all 15 bodies changed; no title changed):
- Natural forms: どこから来ましたか, 昼ご飯は近くの店で、会社の人と食べます, 喫茶店でお茶, 三冊 (冊 glossed), 辛かった in
  kanji (からかった was a homograph of からかう), 父と母に (家族に was illogical), 店や銀行や郵便局, 水をたくさん, 一日三回,
  相談した, 何人か, 〜んですか, こともあった, どのパンのことか分からなくて, ことにしたんだ, 候補が二つ, 道が暗くないか.
- Accuracy: phone calls on trains are etiquette, not a rule (話さないのがマナーです); a yukata is thin and cool, not
  "light"; festivals pray that illness and bad things stay away; konbini lend toilets and tap water to people walking
  home after a disaster; konbini sell books.
- Sequence and register: the cooking text grills the fish and forgets it while making soup; the letter ends with
  「ゆいより」 on its own line; ご飯 is spelled one way across the set; a full-width space after ？／！ mid-line.
- Glosses are exactly the words the check finds above the level (the adjudicator's policy).

## Adapted to the level check after the adjudication

The builder changed these adjudicated wordings because the check put them above the level; each keeps the reviewers'
point where the level allows:
- Chinese: 我家在学校后边 (就 is HSK 2), 我和小猫玩 (一起 is HSK 2), 我们回家了 and 我给妈妈打电话 at HSK 1 (就; 打了 splits as
  打 alone), 两块，可以吗 (行 alone is no HSK 1 word), 还要什么 (别的), 回家了还要上网 and 你要少看电脑和手机 (以后 is HSK 3),
  the subway's 票可以在车站买，也可以在手机上买, 你再上车 and 爷爷奶奶 (用, 先, 老人 are HSK 3), 在一个学校 (同一),
  去城市北边的山 (城, 座), 也在饭馆工作过 (打工 reads as 打｜过｜工), 我想换一下我的火车票 (改签 above HSK 4) and 您想换后天几点的,
  每种垃圾桶都有自己的颜色 (蓝色 and 灰色 are not in the list).
- Japanese: 十一時に寝ます (ごろ is ≈ N4), 肉のパン (カレーパン reads as カレ｜ーパン), ありがとうございます (ございました is
  ≈ N4 and the text had its two glossed words), 川の近くの木がとてもきれいです (赤, 黄色 are not ≈ N5 words), 電車の中にとても多くの
  人がいます (混む is ≈ N1 in the estimate), 体の悪い人のための席 (お年寄り reads as お｜年寄り), おととい glossed again and one
  のど dropped (the doctor text fell below 95 % on the shipped dictionary without the frequency pack).

## Findings for others

- The estimated JLPT list (#219) puts core N5 words late or nowhere: 時, 分, ください, 人気, 大好き, 日本, いらっしゃいませ,
  そう, ありがとうございました (≈ N4) — the texts gloss them; the adjudicator asks for them at ≈ N5.
- The HSK list keeps one membership per entry at its lowest level, so a character that is also a listed word at a
  higher level (先 at HSK 3, derived at HSK 1 from 先生) has no direct membership; the level check reads the list file
  as well (`listedForms`). 没 (alone) and measure words such as 杯 are in no HSK level.
- Segmenter: Japanese kana runs still split against the words (わたしも｜すし → もす｜しが, 食べに → 食｜べに, のあと → のあ｜と,
  カレーパン → カレ｜ーパン, インターネット → イン…); Chinese keeps some unlisted compounds whole (早点儿, 穿着, 换成, 学会, 走出).
  The level check reads such runs again with the lowest-level reading; the reader shows the segmenter's reading.

## #350: the revised JLPT word list (2026-11-28)

The estimated JLPT list was revised (#350), and two Japanese texts had to change with it:
- **ja-n4-cooking:** 「家に帰って、野菜を切り始めた。」 → 「家に帰って、まず野菜を切った。」. The segmenter reads 切り始めた as
  the noun 切り (きり), which the revised list leaves out, so the text computed ≈ N3 (94.1 %). It is ≈ N4 again
  (95.6 %). The real fix, reading 切り始める as 切る + 始める, belongs to #351.
- **ja-n3-part-time:** glosses added for パン屋 (the suffix 屋 is no longer a list word) and 関わる (≈ N2 now). The text
  is unchanged.

Checked by two Japanese teacher agents (`claude -p --effort high`, no tools: a Tokyo teacher of N5–N2 adult courses and a Sendai teacher of beginner courses and graded readers), only the changed sentences: every new sentence natural and at N4; both found 「本の絵」 unclear, and teacher B's 「本に出てくる人や動物の絵」 was applied.

## OpenJLPT: Waller's word levels (2026-11-30)

jlpt-words now takes Jonathan Waller's levels (via OpenJLPT), which put some words of nine Japanese texts above
their level (回 N3, 預かる N2, 神様 N2, 自信 N1). Four texts got glosses only (ja-n4-doctor 回, ja-n4-cooking 気がつく,
ja-n3-part-time 使い方, ja-n3-convenience チケット); five were reworded minimally (ja-n4-wallet, ja-n4-trains,
ja-n4-party, ja-n3-festival, ja-n3-letter), with glosses for 神様, つながる and おばあちゃん. Every changed sentence,
before and after: `docs/superpowers/plans/2026-11-30-openjlpt-graded-changes.md`.

Checked by two Japanese teacher agents (2026-11-30, with the level review), only the changed sentences. Applied: ja-n4-trains
「日本の電車は、ほとんど遅れません。」 (時間に遅れる is said of people) and 「電話で話したり、大きい声で話したりするのはよくないと
考えられています。」; ja-n4-wallet 「お店の人が取っておいてくれた。」 (大切に持つ is for one's own things); つながる glossed "to
come together, to be connected". With the reviewed overrides (回 ≈ N5, おばあちゃん ≈ N4) the glosses for 回 (ja-n4-doctor)
and おばあちゃん (ja-n3-letter) are gone; the letter keeps its wording. ja-n4-party and ja-n3-festival as reworded: natural.

## German, Russian and European Portuguese (2026-12-23)

`de.json`, `ru.json` and `pt.json`: fifteen texts each, five at each of the first three levels of the language's word
level list (`de-levels` ≈ A1–B1, `ru-levels` A1–B1, `pt-levels` ≈ A1–B1), stories, dialogues and informational texts
about everyday life and the country today (a Sunday in Germany, sorting rubbish, Christmas markets, cycling in Münster;
a dacha weekend, the Moscow metro, tea, winter; a Lisbon café, the Santos Populares, a train trip to Porto, coffee,
cork). Russian A1 is tiny (about 150 words), so its texts are short and simple.

1. **Draft and level check (the builder).** Each text was tuned with the level check until its computed level was its
   declared level. A word language is read word by word with the shipped dictionary and form index packs
   (`words_test.go`); German irregular forms (`bin`, `dem`, `gegangen`) count at the level of the lemma their form entry
   names. Glosses are exactly the words the check finds above the level; German and Portuguese readings are the noun
   with its article or empty, Russian readings the dictionary form with its stress.
2. **Two teachers per language, independently** (subagents, no tools but the packet): a Hamburg Volkshochschule
   teacher and a Munich university DaF teacher; a Moscow РКИ teacher and a St Petersburg university teacher; a Lisbon
   PLE teacher and a Porto university teacher. Every reviewer had every text, its names, glosses and check result.
3. **Adjudication and fixes (the builder).** Every must and every should both teachers shared was applied, and most
   single-teacher shoulds. Where a suggested word was far above the level (Russian `длиться`, `кататься`, `испугаться`
   and others sit at C1–C2 in OpenRussian's list), it was taken with a gloss when the text had room, or the sentence
   was rephrased with level words. Main changes: German logic and facts (the key story, the yellow bin takes plastic
   and metal packaging, the Pfand on market mugs, "Trotzdem" removed, "ein gutes Gefühl", "Herr Doktor", "am
   Bahnhof", a touchscreen has no keys); Russian collocations and facts («зима длится», «лепить снеговика», «кататься
   на санках», «купаться», «грели в самоваре», «повод», the metro hours, «Собака убежала… испугалась»); Portuguese
   idiom and facts («É grave?», «Estudo português», the D. Luís bridge and the port cellars in Gaia, the cork oak as
   the national tree, «amigo do ambiente»).
4. **A third, fresh teacher per language** (Cologne, Kazan, Coimbra) read the revised set: no must, 37 of 45 texts
   clean; their eight small shoulds were applied (the German Sunday shopping line, the key story's ending and
   «du» with a first name; the Russian samovar heats the water, «повесили объявление», «на Крещение», the metro line,
   «такой холодной зимы»; the Portuguese «em comparação com»).

Findings for others:
- ru-levels puts many everyday perfective verbs above A2 (`пойти`, `сделать`, `увидеть`, `приехать` at B1) and
  `ловить`, `кататься`, `длиться` at C1–C2; A2 texts lean on imperfective verbs because of it.
- ru-forms leads `вареньем` to `варение` (boiling), not `варенье` (jam); the level check lists the wrong lemma.
- de-levels lists no irregular or inflected form (`bin`, `war`, `dem`, `meine`); the Reader leaves them without a level
  unless the dictionary's form entry is read (the level check does).
- The segmenter reads `lava-loiça` as `lava` + `loiça` and German compounds with a linking s whole
  (`Weihnachtsmarkt`), so such words count as above the level even when their parts are known.

## Malay (2026-12-23)

`ms.json`: fifteen texts, five at each of ≈ A1–B1 of `ms-levels` (estimated, not an official list), in the Standard
Malay of Malaysia: a new friend, breakfast at a kedai makan, rain, Kuala Lumpur; a lost phone, the doctor, Hari Raya
and balik kampung, a birthday, the train to Ipoh; a first day at work, renting a room, durian, grandma's first
smartphone, batik. Made the same way as the German, Russian and Portuguese texts: the level check with
`enwiktionary-ms-en`, `ms-en-ai` and `ms-forms` (a reduplicated word, `kadang-kadang`, counts at its base word's
level), two independent teachers (a Kuala Lumpur teacher of Malay to foreigners and a Penang university lecturer),
adjudication, then a fresh third teacher (Johor Bahru).

What the review changed: the quotation marks („…“ became “…”); `meminjamkan telefonnya kepada Amir` (lent, not gave)
and the phone coming back; `ladang kelapa sawit`; `bercakap dalam bahasa Melayu`; `Awak pula?`; `Berapa semuanya?`
and paying after the meal at the kedai makan (and a lower price); `sijil cuti sakit`; `solat Hari Raya`; `menyebut
... sebagai “balik kampung”`; `pertengahan tahun`; `ada banyak salah ejaan`; `tanya nenek` after a quote; batik:
`Batik Malaysia terkenal`, `Sekarang`, `Bagi cara pertama`, `mewarnakan`, and civil servants' batik days are a
national rule (no "in some places", no "every month"). The teachers disagreed on `merasa` / `merasai` for tasting
fruit; the third teacher's `merasa` (Kamus Dewan: to taste) was kept. The third teacher found no must; their two
shoulds were applied.

Findings for others:
- `ms-forms` lacks many passive and affixed forms (`dibuat`, `digunakan`); words built on a known root then count as
  unknown unless the dictionary has them whole.

## Spanish, Lithuanian and Korean (2026-12-24)

`es.json` (Spanish of Spain, ≈ A1–B1 of `es-levels`), `lt.json` (≈ A1–B1 of `lt-levels`) and `ko.json` (the Beginner
and Intermediate levels of `ko-levels`, the Basic Korean Dictionary's learner levels; its Advanced levels are not used):
fifteen, fifteen and ten texts, five a level. Topics: a bakery, a first language class, the weather in Spain, the
pharmacy, tapas, a beach day, cycling to work, Spanish meal times, the Camino de Santiago, returning a jacket, a
neighbour, a soup kitchen; Vilnius, a café, Palanga, Joninės, a library, a grandmother's village, basketball, a vet's
first week, the Kaziukas fair, the Curonian Spit; a first meeting, a café, a market, Seoul, a bag left on the subway,
kimjang, the clinic, Chuseok, a first hike on Bukhansan. Made the same way as the other word languages: the level
check, two independent teachers per language (Madrid and Salamanca; Vilnius and Kaunas; Seoul and Busan),
adjudication, then a fresh third teacher (Valencia, Klaipėda, Daejeon). The third teachers found no must; their
shoulds were applied (the doctor's honorific `무리하지 마시고`, `kad smėlis liktų vietoje`).

What the review changed: Spanish: southern winters are not cold but mild (`no hace mucho frío`), `la principal del
día`, a parallel `no es llegar, sino conocer a gente`, `anoche no dormí bien`, the neighbour opens the door, the bike
text's title; Lithuanian: `nusipirkti` (for oneself), `pastaruoju metu` for `paskutiniu metu`, `prašau` when asking,
`ėjo maudytis`, Joninės on the evening of 23 June and not the shortest night, `paparčio žiedo`, `Ši tinka`, habitual
`-davo` forms, `Meilė krepšiniui`, `kai Lietuvą valdė Sovietų Sąjunga`, the Curonian dunes are high, not the highest
in Europe; Korean: `다른 건 필요 없으세요?`, `드시고 가세요?`, `물건도 샀어요`, Seoul has close to ten million people, waking
up before getting off, songpyeon made the day before Chuseok, no makgeolli on a national-park summit (banned since
2018), Mark's plan as a wish.

Findings for others:
- `es-forms` reads `sus` and `esa` without a lemma in `es-levels` (the check counts them as unknown) and `albergues` as
  the verb `albergar`.
- `lt-forms` and `lt-forms-ai` hold only the forms of words Wiktionary has tables for, and no negated verbs: `kortele`,
  `striukės`, `maudėsi`, `nerado`, `neturiu` and many more are unknown to the Reader as well; the Lithuanian texts keep to
  forms it knows.
- Korean: a name followed by a particle (`민호는`) or a copula after a name (`민수예요`), `-다고`, `-기로` and some
  loanwords (`아이스`) split into pieces the level check counts as unknown; the narratives write `민호 씨는`. `이다`,
  `한국어`, `김장`, `추석` and `설날` are not in the Beginner or Intermediate lists.

## Stories in chapters: Chinese, Japanese and German (2026-12-24)

Nine longer stories, three a language, five chapters each, a step up from the short texts: travel, a festival
and a new start. Chinese: a trip to Xi'an (HSK 2), Spring Festival at grandma's in the south (HSK 3), a teahouse by
West Lake (HSK 4). Japanese: a first trip to Kyoto (≈ N5), Obon in the hometown (≈ N4), a spring job at a ryokan in a
Hokkaido hot-spring town (≈ N3). German: the night train to Vienna (≈ A2), the Cologne carnival (≈ B1), a new start in
Leipzig (≈ B1). The courses' travel and culture units leave the festivals and places to these stories (agreed with the
courses work, so the same thing is not told twice). Every chapter is held to the level on its own (the level check
reads each chapter with its own glosses). Festival and shop names (お盆, Karneval, Rosenmontag, 静心茶馆) are names.

Made like the short texts: the level check, two independent teachers per language, then a fresh third teacher on the
revised stories. The third teachers found one must (the ryokan story's months) and a few shoulds, all applied.

What the review changed: Chinese: the Terracotta Army has kneeling archers, not seated figures, and its halls are not
silent; 司机 for the taxi driver; 捂住耳朵 (not 关上); the fish pun 鱼/余 (年年有余) and the 春节晚会 on the eve; grandma
waits at the road, so 快回家吧; 展开 for tea leaves, and about 80 °C is for Longjing, not for all good tea; a teahouse
owner earns money, not a salary. Japanese: kimono are rented; Kinkaku-ji's reflection in the pond; the sweet comes
before the matcha; the grave is washed (お墓を), lanterns get 火を入れて, the dead (not Kenta and Mika) are sent back;
おばあちゃん like おじいちゃん; the ryokan job runs through the two-month university spring break, not the short winter
break; futons are laid while the guests are at dinner; the 女将 calls Aoi by name; だれにでもあります. German: the
lunch in the coffee house moved into chapter three so that the lost phone's timeline holds; a Melange and a Heuriger;
on Weiberfastnacht the woman gives the kiss after cutting the tie; the Rosenmontag parade reaches them around noon;
flowers stand in water; at the Bürgeramt the landlady's form, not the contract; duzen goes with the first name (Frank);
„ich bin jetzt hier zu Hause“.

Findings for others: in `hsk-words` 茶馆 and 春节 have no level (the story names its teahouse and glosses 茶馆); in
`jlpt-words` お寺 and お墓 count as 寺 and 墓 above N5/N4, and the segmenter splits 持って行き and 食べなさい into pieces;
in `de-levels` Karneval and Kostüm have no level.

## Stories in chapters: Russian, Portuguese and Spanish (2026-12-24)

Nine more stories, three a language, five chapters each. Russian (B1 of `ru-levels`, whose A2 is too small for a
five-chapter story): white nights in St Petersburg, Maslenitsa at grandma's village, a summer at a newspaper in Kazan.
European Portuguese: a week on São Miguel in the Azores (≈ A2), a young fado singer in Alfama (≈ B1), a summer job at a
beach restaurant in Lagos (≈ B1). Spanish: a trip through Asturias (≈ A2), the Fallas of Valencia (≈ B1), an Erasmus
year in Salamanca (≈ B1). The topics avoid the short texts (Portuguese already has the Lisbon–Porto train and the
Santos Populares, Spanish the Camino and tapas, Russian a new job in Novosibirsk). Dish names in Tatar (эчпочмак,
чак-чак) and the Fallas words (falla, fallero, mascletà, cremà, ninot) are names.

Made the same way: the level check, two independent teachers per language, then a fresh third teacher on the revised
stories. The third teachers found one must each (a missing stress mark, a gloss missing in a later chapter), all
applied, and a few shoulds.

What the review changed: Russian: the "eight years in the Hermitage" saying is about every item, one minute each;
students have exams in June; the girls cross the Neva before the bridges go up, the bridge halves rise, taxis are
possible but long, the sun has long risen at five; Peterhof is a palace and a park; the effigy burns on Sunday and
forgiveness is asked that evening, answered with «Бог простит»; «за то, что»; Dima is nervous (волнуется), Kazan's
Kremlin is compared with Moscow's, the sack race is бегать в мешках, only the overall winner gets the ram, and his two
months end before the summer does. Portuguese: lagoas, not lagos, and the Lagoa das Furnas; vapor; o pai não aceitou o
casamento; muito poucos sítios; Marta's bookshop job is set up in chapter one; um fado, not uma música; Joaquim keeps
"a menina"; a casa de fados; de graça, with Fátima; Diogo leaves in mid-September for university; a caderno of
recipes. Spanish: in a sidrería some cider always falls; the glass at the waist, a small pour drunk at once; cars
cannot drive up to the Covadonga lakes in summer (the bus from Cangas de Onís); el móvil; cencerros; the fallas go up
around 15 March, mascletàs every day from 1 March, the flowers make the Virgin's manto, the ninot indultado is voted at
an exhibition, the fallera mayor lights the falla; the Universidad de Salamanca is the old one; "Esto lo cura todo".

Left as written: some shoulds would have put a chapter over the level (Russian зажигать, провожать и встречать,
съесть; полотенце for kuresh; разводить for the bridges), so the simpler wording stayed.

Findings for others: `ru-levels` B1 lacks many everyday verbs (петь, показывать, объяснять, садиться, начинаться,
подниматься) and has мост and площадь above B1; `es-levels` reads "sus", "esa", "fina" and "rió" oddly (above the
level or as other lemmas), and "baleias" in Portuguese as the verb "balear".

## Stories in chapters: Lithuanian, Malay and Korean (2026-12-24)

Eight more stories in chapters. Lithuanian (five chapters each): a day in Trakai with its island castle, kibinai and a
rowing boat (≈ A2), Christmas Eve (Kūčios) with a boyfriend's family in a village near Kaunas (≈ B1), a programmer
coming home to Vilnius after nine years in Dublin (≈ B1). Malay: a brother and sister on holiday in Melaka (≈ A2), a
Deepavali open house in Klang (≈ B1), a young English teacher posted to a village school near Ranau in Sabah (≈ B1).
Korean (two, as Korean has only two levels): a trip to Busan (Beginner, 해요체) and Seollal at a boyfriend's
grandmother's house (Intermediate, 한다체). The topics avoid the short texts (Lithuanian already has Vilnius and Užgavėnės,
Malay Hari Raya and a kampung visit, Korean Chuseok and kimjang).

Made the same way: the level check, two independent teachers per language, then a fresh third teacher on the revised
stories. The third teachers found no musts; their shoulds were applied.

What the review changed: Lithuanian: kažkas ypatingo (genitive); the hay is straw (šiaudai) under the tablecloth, the
wafer is a kalėdaitis, the empty place at the table is for the grandfather who died that year; the Kūčios meal has no
meat and no dairy, with mushrooms; the Užupis articles say „Žmogus turi teisę …“; didysis kunigaikštis Vytautas;
kibinai are a Karaim dish; Marta rows back (setting up the last line); dvejus metus, nuo ryto, ir kūnu, ir mintimis,
tokio žmogaus kaip tu, vis dažniau, sulysai, naujoji įmonė, šilta ant širdies, būdavo ramu; no comma before a single
"ir". Malay: the chicken rice balls come on a plate (from a halal stall); the trishaw rider is pak cik beca; bot, not
kapal; lain kali; meraikan, not the Indonesian merayakan; nasi beriani, not the Malay wedding nasi minyak; Nurul calls
Priya's mother Mak cik; only many houses in a mixed taman light lamps; dibuat daripada tanah liat, and liat is tough,
not sticky; primary pupils are murid; bahasa Melayu ialah bahasa kedua; Jenny says "Ball!" herself; she is in darjah
lima, so she would not be leaving; Hakim is from Ipoh. Korean: the KTX takes about two and a half hours; Haeundae is a
바닷가; 무서워해요 for a third person; 여기가 어디예요?; the grandmother 말씀하세요; Gamcheon's pictures are on walls;
the bridge seen from Gwangalli; 가는 길이 여섯 시간이나 걸렸다; Sara greets the grandmother first; the 작은어머니, not
the married 고모, cooks there; 께 toward ancestors and elders; the grandfather who appeared only at yutnori is Junho's
father; 오너라.

Left as written: some shoulds would have put a chapter over the level (Lithuanian išsinuomoti, ištraukti, laužti;
Malay membina, memainkan; Korean 해수욕장, 칸), so the simpler wording stayed. Dialogue keeps the dashes of the other
texts rather than Malay quotation marks.

Findings for others: `lt-forms` lacks many prefixed and reflexive forms (išsinuomojo, atsirado, džiaugėsi);
`ms-levels` splits hyphenated reduplications into two words; Korean name + particle
and -다고/-라고 quotes still split badly.

## French, Italian and English (2026-12-29)

`fr.json` (the French of France), `it.json` (standard Italian) and `en.json` (British English, the owner's choice for
English), ≈ A1–B1 of `fr-levels`, `it-levels` and `en-levels`: fifteen short texts each (five a level) and three stories
in five chapters, with three questions per text or chapter, as the other word languages have. Short texts: a bakery or
café, a cat or a dog, the weather, a market, a chemist's or pharmacy, a flat to rent, a neighbour, a delayed train, the
doctor, and customs of the country (French: la galette des rois, le quatorze juillet, la Fête de la musique, un
vide-grenier; Italian: l'aperitivo, il pranzo della domenica, Ferragosto, la Befana, la riunione di condominio; English:
fish and chips, a pub quiz, the Tube, the British queue, a village fête, Burns Night). Stories: a trip (Brittany and the
Mont-Saint-Michel; Sicily; Cornwall, ≈ A2), a festival (la Fête des Lumières in Lyon; il Palio di Siena; a show at the
Edinburgh Festival Fringe, ≈ B1) and a move for a new job (Lille to Bordeaux; Naples to Milan; Zagreb to Manchester,
≈ B1).

Made as the others: drafted against the level check, then **two independent teachers per language** in round 1 (French:
an Alliance française teacher from Lyon and a Paris university FLE lecturer; Italian: a language-school teacher from
Bologna and a Florence university lecturer of Italiano L2; English: a Manchester EFL teacher and an Edinburgh teacher
trainer), and a **fresh teacher alone in each of rounds 2–4** (Bordeaux, Strasbourg, Nantes; Rome, Turin, Padua;
Bristol, York, Brighton), the builder deciding every finding (`/mnt/project-files/graded-readers/fr-it-en/r*/`). Musts
per round: French 13, 1, 2, 0; Italian 26, 0, 1, 0; English 23, 1, 1, 0.

What the review changed (the main points): French: the purse is forgotten at the last stall; no subjunctive at A2; the
cider served in bowls; 1789 ended absolute royal power; the Fourvière statue on the chapel's bell tower; a marinière;
narrow no-break spaces before ? ! ; and inside « », a no-break space before :; est-ce que questions at A2 and inversion
at B1; monsieur and madame lower case. Italian: bussa alla porta; ho una prenotazione; single days without the article
(lunedì); ci si arriva; no orange salad in August; the spritz with prosecco; Antonio has his own room in a shared flat;
the Palio's trial races run until the morning of the race; subjunctives after pensa che. English: the hotel near London
Bridge (the Bank branch runs to Morden); the sunset watched from Sennen, not Penzance; the haggis with liver and oatmeal;
mulled wine; Dad's late mother's recipe book; Jonas and Heike come back from Germany for the Fringe's last night; no
fireworks claim; prices of 2026; distractors no longer guessable by length.

Left as written: changes that would put a part over its level (French tradition, crème aux amandes and fruits confits in
the galette; Italian liquore, caponata; English bagpipes, recite, swede, so "the pipes" and neeps are glossed); years
stay in words (the format allows no digits).

English questions: the format needs a meaning for each question and option; in `en.json` it is the text itself, and the
Reader offers no "Show in English" for an English text.

Findings for others: the level check now reads elided words (`words_test.go`: `elidedPieces`, `elidedForms`, French
contractions the dictionary keeps whole such as n'est, s'il, qu'elle); `fr-forms` has no rows for sa, ses, mes, ta, tes,
vos, tous, toutes; set phrases of the level lists (s'il vous plaît, au revoir, parce que, per favore, fine settimana)
are read word by word; compound numbers (vingt-cinq, venticinque, twenty-two) have no level; English haven't, wasn't,
didn't, they're and I'd split into pieces with no entry (en-words has no n't, 're or 'd), so the texts avoid them and the
Reader looks them up badly; in Italian only the typewriter apostrophe matches (l', c'è); wrong lemmas: French cartons →
carter, retraités → retraiter, chorales → choral; Italian gradi → gradare, fritta → frittare, benedice → benedicere,
applaudono → applaudere; tutte, tutta, tante, tanti get no token; English tatties → tatty, pasties → pastie; it-levels'
B1 is thin on everyday words (tradizione, regione, bandiera, abbonamento).

## Questions (stories read aloud)

The `questions` of the Chinese and German texts (three per text or chapter, `docs/contracts/graded/README.md`) were
written by the builder from each chapter's own words and reviewed by agents acting as teachers in three rounds, a
fresh pair each round, until a round found nothing to fix (Chinese) or only two clear fixes (German, applied):
round one a Beijing teacher of HSK 1–4 and a Volkshochschule teacher of A1–B1, round two a Shanghai university
teacher and a Munich Goethe-exam author, round three a Beijing head of curriculum and a Berlin head of studies.
Each checked that exactly one option is right by the text, that the question can be answered by listening, that the
wording stays at the text's level, the English meanings, and that no option gives the answer away by its form. The
fixes were mostly distractors that were arguably right, words above the level, and right answers longer than the
others. The drafts and the rounds' findings are kept with the project's files, not in git.

The questions of the Japanese, Korean, Spanish, Portuguese, Russian, Lithuanian and Malay texts were written and
reviewed the same way: a fresh pair of agent teachers per round (one teacher of the language as a foreign language,
one native-speaking school teacher), then a single fresh teacher, until a round found nothing to fix (three or four
rounds per language). Besides the findings above, these rounds caught options that did not fit the question's
grammar (case after the question word in Russian and Lithuanian, a future question with present answers in Korean),
wrong options that another chapter of the same story makes defensible, and questions that assumed a speaker's gender
the text does not give.
