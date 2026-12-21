# Russian course: review notes (#725)

`course.json` (a start section of 10 units, ≈ A1 9 units, ≈ A2 16 units, ≈ B1 15 units, 25 reading texts) was written
for qinqin and **reviewed by agents acting as native-speaker teachers of Russian, and its German by agents acting as
native German editors, not yet by a person**; the manifest's attribution and notice say so, and `humanReviewed` is
false. The owner checks the first units in use (plan §6). Licence: CC BY 4.0 (`LICENSE`).

## How it was made

1. **Draft (the builder, 2026-12-21).** The start section "Before the words" (the letters in five groups, each opening
   the Cyrillic trainer; hard and soft; stress and unstressed vowels; reading rules; first phrases) with its notes and
   checks in English and German; the level sections, their units' themes (topic ids) and the placement of every
   `ru-grammar` lesson of the level; the units filled on a scratch server from a local `russianpacks` build of the
   pinned OpenRussian export (`50e210c`) and the levels CSV of the `data-2026-12-21` release (4,921,364 bytes, SHA-256
   `5ac61b76…12eb`, as `levels-pin.json` pins), with `ru-frequency` from FrequencyWords and the Russian topic labels;
   one short text per unit of ≈ A1–A2 with stress marks and English and German translations, checked against the words
   reached at that point (`server/internal/courses/realdata_test.go`).
2. **Review, by section** (start, ≈ A1, ≈ A2, ≈ B1), each with the section as the learner sees it in both languages,
   the words the fill puts in each unit, the grammar lesson titles and a list of stress marks that differ from
   OpenRussian (`claude -p --effort high`, no tools):
   - `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ to adults, ТРКИ elementary to
     first level (A1–B1), strict about stress, ё and natural register;
   - `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to
     German- and English-speaking adults and writes graded readers; checks the English and German translations and
     false friends as well as the Russian;
   - `de-reviewer-1`: a native German speaker from Hamburg, editor of adult-education language course books, and
     `de-reviewer-2`: a native German speaker from Leipzig who teaches Russian at a Volkshochschule (the German of the
     start, ≈ A1 and ≈ A2 sections: notes, checks, titles, translations; owner answer §9.3);
   - `ru-adjudicator`: the head of an РКИ department at a Moscow university, who saw every review and the builder's
     facts (the fill cannot move a word; a grammar lesson stays in its level's section, once; the four-new-word rule;
     the stress rule; no romanisation) and decided every point, with exact edits.
3. **Applied** by the builder, the fill and every text checked again against the real fill after each round (a change
   that went over four new words was reworded within the limit and sent to the next round).

## Rounds

| Round | Start | ≈ A1 | ≈ A2 | ≈ B1 | Blocking points applied |
| --- | --- | --- | --- | --- | --- |
| 1 | 92 points, 0 rejected | 41, 12 rejected | 59, 3 | 27, 0 | 35 |
| 2 | 52, 1 | 28, 4 | 26, 7 | 21, 5 | 13 |
| 3 | 31, 0 | 25, 2 | 22, 2 | 10, 1 | 3 |

("Points" counts every decision: each teacher's and German reviewer's point, many of them the same point, and the
adjudicator's own.)

### Round 1

- **Start section.** Sound descriptions made right for both audiences: к, т (and п) without aspiration, о as in British
  *more* but short, a dark л, р with the tip of the tongue (German: no uvular r), с always voiceless (German: never like
  z), the italic shapes of т, и, п, д; й usually after a vowel (мой, май; чай before ч was taught removed). The voicing
  rule rewritten with the voiced and voiceless lists (the draft turned твой into двой); the г → в rule limited to the
  endings -ого/-его and сего́дня; ъ described as keeping the consonant hard, ь as separating and softening (семья́,
  пла́тье); the hard/soft rule left open for the always-hard and always-soft letters. ё: "printed as е in most texts";
  ёлка glossed as a Christmas tree. Wrong check answers fixed (в is not "f" in a check: всё; чо is a real colloquial
  form). Unit order: hard and soft before stress and reading rules. German: terminology (Betonungszeichen,
  Weichheitszeichen, Härtezeichen, stimmhaft/stimmlos), du throughout, "Wie das Deutsche unterscheidet …" for ты/вы
  (German has three forms of address), "Freut mich!", "Entschuldigen Sie!", "Erste Wendungen".
- **≈ A1.** Texts: one register per dialogue (formal Здра́вствуйте … До свида́ния); де́вушка is not "Mädchen";
  natural café and shop exchanges (Что бу́дете?, Мне чай, пожа́луйста, Мо́жно три, пожа́луйста?); the unit grammar
  shown in its text (мне нра́вится). Grammar placement: second conjugation with говори́ть, possessives and modal verbs
  with мой/хоте́ть/мочь, adverbs with хорошо́/бы́стро, here/there with direction.
- **≈ A2.** Unit order: counting before dates and time expressions; titles that say what the fill puts there ("Weeks,
  months and weather", "Dates and birthdays", "Animals, numbers and more", "Transport and travel"); grammar: dative
  endings early, oblique pronouns first, aspect pairs before aspect in the past and future. Texts: the Russian floor
  count (тре́тий эта́ж = the British second floor; a note "Floors" added), преподава́тель at a university, вид спо́рта,
  «А вот и по́езд!», голубо́й = light blue.
- **≈ B1.** Unit order: plural cases first; бы in polite formulas → е́сли бы → что́бы; motion pairs before further
  prefixes. Titles fitted to the words. The `skip` list (below).

### Round 2

- **Start.** The reduction rule split by position (right before the stress о and а are a short а; elsewhere weaker,
  like the a in *about*; word-initial о is а: огуре́ц; unstressed я before the stress is и-like, at the end weak);
  "elsewhere г is not said в" (друг is said друк); ь after ж ш ч щ changes nothing (ночь); greetings and goodbyes by
  register; ц is not a hushing sound.
- **≈ A1.** Grammar: first conjugation before the second; gender with the pronouns; the present stems where жить is
  conjugated; conjunctions where а and но arrive; у меня нет beside у меня есть. Texts: a1-where reordered (the
  toilet question no longer leads into "where do you live"), realistic prices, туда́ in the town text, могу́ помо́чь.
- **≈ A2.** Notes added: ordinal numbers (a2-numbers), the two verbs боле́ть (a2-health), 11–19 and the hundreds
  (a2-nature). Texts: grandparents in a village, «Ничего́ стра́шного», свою́ профе́ссию.
- **≈ B1.** Grammar: друг дру́га with the relationship words, the impersonal sentences with the weather words.

### Round 3

- **Start.** ж and ш with the tongue pulled back, always hard (жена́ is said жына́); и, у, ы keep their sound
  unstressed; пожа́луйста without its й (пажа́луста, fast пажа́лста); Как дела́? is not a greeting for strangers; До
  свида́ния is neutral (said да свида́ния); silent letters given as said (здра́ствуйте, со́нце); "an ordinary Russian
  word never starts with ы".
- **≈ A1.** Texts: «Я не из Москвы́, я из Петербу́рга», «Я сейча́с не рабо́таю. Могу́ помо́чь. Хо́чешь?»; a1-days
  titled "Time and weather" (its words). с + instrumental moved to the café (ко́фе с молоко́м).
- **≈ A2.** Grammar unstacked: aspect in the future and ходи́л/был to free time, the dative to a2-day (звоню́ дру́гу),
  adjective cases after the noun cases, pronoun cases after the genitive prepositions. A note "Saying the numbers" in
  a2-numbers (silent д of 11–19, the long ц of два́дцать/три́дцать, end stress of пятьсо́т…), "Two blues" in
  a2-clothes.
- **≈ B1.** Final `skip` list.

## The ≈ B1 `skip` list

≈ B1 of `ru-levels` is OpenRussian's frequency band (R5b's follow-up: it leans to war and literary words). The course
leaves out 18 written forms (`skip`; plan ruling R16.2):

- military ranks and combat: генера́л, капита́н, команди́р, лейтена́нт, бой;
- literary or bookish: гляде́ть, дух, едва́, ино́й, сквозь, сло́вно;
- register: господи́н (an old form of address), мужи́к (coarse), ку́шать (childish or affected for an adult);
- variants and forms of words taught elsewhere: чтоб (что́бы), ко and об (к, о), до́лжный (the card shows the bookish
  adjective; learners have до́лжен from the grammar).

Kept after discussion (the teachers wanted them taught: news and everyday words): война́, а́рмия, вое́нный, солда́т,
враг, ору́жие, власть, па́ртия, полити́ческий, сове́тский, бог, о́браз, подо́бный, впро́чем, да́нный, уби́ть, во́все,
това́рищ.

## Not applied, and why

- **Adding units** (a separate "hundreds" or "where" unit in ≈ A2): rejected by the adjudicator under the builder's
  facts; the overflow is named in the unit's title and covered by notes instead.
- **Moving single words** (core words that `ru-levels` puts at ≈ B1: тот, свой, сам, тут, дать, взять, жизнь, мо́ре):
  the fill takes the level list as it is; reported for `ru-levels` below.
- **Grammar lesson titles** (из-за unmarked, the title of b1-nekogo, b1-reported): they belong to `ru-grammar`, which
  keeps leaning prepositions unmarked by its ruling R14.4; reported below.
- **ло́тка** (the pronunciation of ло́дка), flagged by the OpenRussian stress list as differing from лотка́: a false
  match with лото́к; kept.

## Known limits of the check

- The local build has no OpenCorpora (not reachable from the cloud session), so pronoun forms (меня́, мне, тебе́) are
  words of their own and count as new: the real packs are more lenient. Unknown names (А́нна, Макс) count as one new
  word each (ruling R16.5).
- Multi-word level entries (до свида́ния, до́брое у́тро) are not matched in running text; the texts do not rely on
  them.
- The reading lesson marks a few reached words as new where the segmenter picks another entry of the same spelling
  (зову́т, сто́ит, хо́лодно as a short adjective); the dump of the check lists them (`Shown`).

## Follow-ups (outside this pack)

- **`ru-words`:** добрый вечер has no stress marks in the export (до́брый ве́чер), raised in every round; it needs a
  line in `stress-overrides.tsv` with the matching `levels-overrides.tsv` and topic-label keys (R5b's follow-up).
- **`ru-levels`:** core words at ≈ B1 (тот, свой, сам, тут, дать, взять, жизнь, мо́ре) and до́лжный as the headword of
  до́лжен.
- **`ru-grammar`:** the titles of b1-cause-concession (из-за), b1-nekogo (only не́кого named), b1-reported (a
  present-tense original shows the rule better).
