# Russian grammar drills: review notes (#722)

`ru.json` holds the project's part of the three Russian drills of Practice (Noun gender, Aspect pairs, Case endings):
the 100 aspect pairs and the verbs kept out of their wrong choices, one sentence frame per case, the forms о → об and
с → со, and the skip lists. The words, their stress, gender, tables and meanings are not in it: the drills read them
from the installed `ru-words` and meaning packs (OpenRussian, CC BY-SA 4.0). The file was written for qinqin and
**reviewed by agents acting as native Russian teachers, not yet by a person** (`humanReviewed: false`; the
`attribution` says so). Licence: CC BY-SA 4.0 (`NOTICE`).

## How it was reviewed

Two teachers and an adjudicator (`claude -p --effort high`, no tools), every round on the full design and on samples
the drill code wrote from the real packs (ru-words, ru-levels, openrussian-en): the 416 A1–B1 nouns of the gender
drill, all 200 aspect questions with their four choices, every case question of the A1–A2 nouns (about 1,200 lines),
the A1–A2 nouns left out, and from round 2 the B1 case questions. Five rounds; the last found nothing blocking.

- `ru-teacher-1`: Moscow, 15 years of РКИ for adults, ТРКИ A1–B1; strict about stress, ё and register.
- `ru-teacher-2`: Saint Petersburg, grew up partly in Germany; teaches German- and English-speaking adults, writes
  graded readers; checks false friends.
- `ru-adjudicator`: head of a РКИ department at a Moscow university; decides every point (accept, change, reject,
  blocking or minor) and gives the final content.

## Round 1: the first design

Blocking, decided by the adjudicator and applied:

- **Frames.** У меня́ нет ___ / Я скуча́ю по ___ / Я ви́жу ___ / Я интересу́юсь ___ were odd for many nouns (по +
  dative reads as fixed phrases: по телефо́ну, по де́лу; Я ви́жу fails for власть, па́мять, пого́да and time words;
  Я интересу́юсь for objects). New: **Э́то для \___. / Мы ра́ды \___. / Расскажи́ про \___. / Что с \___? / Мы говори́м о
  \___.**, the same for every noun, with a с/со rule beside о/об, both shown already adjusted in the question.
- **One right form.** "Every form of the cell is right" made a variant spelled like another case's button right
  (но́су, ра́зу, со́ку for the genitive). Now only the first form counts; for the genitive and the prepositional a form
  in -у/-ю (partitive, locative) never counts; a prepositional whose forms differ only in stress takes the dative's
  stress (о две́ри); no form left, no question.
- **Unstressed forms.** A noun with a form of two vowels or more without a stress mark or ё (моро́женое: no marks, and
  the typo "мороженомм") is not asked.
- **Skip lists with scopes**: cardinal numerals, о́ба, полтора́, ничего́, ничто́, никто́, спра́ва and the other adverbs
  tagged as nouns, приве́т and молоде́ц in both drills (пять was asked as feminine); глава́ (m and f) in the gender drill
  only; раз, ноль, пора́ in the case drill; time units and odd sentences per case (среда́'s accusative is given as среду́,
  not сре́ду).
- **Aspect distractors**: never есть or проводи́ть (homographs, and the buttons have no meaning); not встать for
  станови́ться, стать for встава́ть, назва́ть for звать and back; one distractor with the same ending where there is one
  (вы́брать for брать, a verb in -йти for уходи́ть).

Not applied, and why: accepting neuter for ко́фе (colloquial; ТРКИ tests masculine); a second genitive frame Я из ___
for names (Э́то для Москвы́ works); frames by animacy (two frames to learn, objects stay odd); a translation line under
the frame (more screen and three more reviewed strings; the new frames are A1–A2); labelling variants "poetic/old"
(variants are never shown); replacing спроси́ть/попроси́ть and сказа́ть as distractors (the prefix contrast is the point).

## Round 2

Both teachers found the round-1 problems gone. Blocking, applied: **a card matches a listed verb only if its entry has
the aspect of its side of the pair** (проводи́ть "see off" is perfective; the noun стать and мочь were already out as
nouns); **calendar nouns out of the genitive** (Э́то для понеде́льника: Russian says на понеде́льник); **ты́сяча and
миллио́н out of the case drill** (they stay in the gender drill); **pairs out of the dative** (Мы ра́ды носку́); the B1
dative and genitive lists decided from the full B1 sample; член out of the case drill. Minor, applied: пора́ out of
both drills (predicative at A1–B1, gender never visible); час, мину́та, секу́нда, среда́ out of every case; со for вход,
вре́мя, вкус, вздох; the guard стать for начина́ть.

Not applied: leaving a skipped case's form off the buttons (only среда́ needed it; it is out of every case instead); a
help-text tip that the right form can look like the dictionary form (the sentence after the answer shows it).

## Round 3

No blocking points in the gender and aspect drills; `aspects-dropped.txt` (listed verbs no entry matches) was empty.
Blocking, applied: труд out of the instrumental (с трудо́м "with difficulty"); ряд out of the case drill (ря́дом "next
to"); во́лос out of the case drill (one single hair; the meaning shown is "hair"); со встре́чей. Minor, applied: по́мощь,
цель, интере́с, внима́ние, страх out of the instrumental (с по́мощью, с це́лью, …); бог, гра́дус, пол out of the case
drill; the dative kept only for people, animals, food and drink, weather and seasons, meals and events, messages and
gifts (places, furniture, devices, vehicles, clothes, months, weekdays and times of day added to its list).

Not applied: skipping дух in the instrumental (собра́ться с ду́хом is B2); skipping Росси́я and президе́нт (Что с ___?
is a neutral "what about").

## Round 4

Gender and aspect drills: no points from either teacher; final. Blocking, applied: **the dative became an
allow-list** (`askOnly.dative`): the B1 sample showed the skip list leaking (Мы ра́ды мячу́, ме́бели, пра́вде), and a
skip list cannot foresee the nouns above B1 a learner studies. It names the A1–B1 nouns for people, animals, food and
drink, weather and seasons, meals and events, messages and gifts, and по́мощь (бу́дем ра́ды по́мощи); every other noun
gets no dative question. ме́сто, рабо́та, му́зыка, фильм, уро́к, кни́га, биле́т, цвето́к, роди́тель, не́мец, господи́н,
мужи́к, компа́ния, возмо́жность, слу́чай and others are not on it. господи́н out of the case drill (stilted without a
surname).

Not applied: keeping возмо́жность and слу́чай in the dative (they need an infinitive: ра́ды возмо́жности поговори́ть).

## Round 5 (confirmation)

**No blocking points from either teacher**: every form and stress in the A1–A2 and B1 samples, the animate
accusatives, the locative and partitive rule, о/об, с/со and the dative allow-list checked. Minor, applied by the
builder (removals only): восто́к, за́пад, се́вер, юг out of the instrumental (Что с се́вером? has no context);
ка́ша, коро́ва, конфе́та off the dative list (natural only in the plural). Left as they are: Э́то для пути́ / во́здуха /
фру́кта (weak, not wrong); ва́нна and ва́нная sharing ва́нной (the meaning shown tells them apart); Что со вре́менем
also meaning "over time".

## Follow-ups (upstream data to report; the drills cannot edit it)

- No gender in `ru-words`, so not asked in the gender drill: сын, ры́ба, уро́к, цвето́к, ку́рица, ноль, дя́дя, бе́рег,
  берёза, ве́тер, зуб, лека́рство, литерату́ра, пляж, пра́во, свет, ча́йник, шаг, ору́жие.
- моро́женое: no stress marks in its table and the typo "мороженомм"; once fixed it is asked without a skip entry.
- фи́тнес is flagged indeclinable (it declines); среда́'s accusative is среду́ (Wednesday: сре́ду).
- No prepositional аэропо́рте for аэропо́рт; грудь has no declension table, выходно́й one without stress marks (so
  neither gets case questions).
- First meanings: выходно́й "weekend" (a day off; выходны́е), труд "difficulty" (labour first), во́лос "hair" (a single
  hair), ма́йка "T-shirt" (a vest; футбо́лка); aspect partners with different first meanings (подходи́ть / подойти́,
  представля́ть / предста́вить, меша́ть / помеша́ть, собира́ться / собра́ться, отдава́ть / отда́ть, учи́ть / вы́учить).
  учи́ть stays in the aspect drill: its German first meaning is „lernen“, not „lehren“.
- Drills for adjectives and verbs of motion are later items (plan ruling R9.2).
