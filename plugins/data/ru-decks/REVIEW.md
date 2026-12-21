# ru-decks: review of the Russian theme decks (#726)

The eight decks, their order, titles and notes, and the meanings their words show were reviewed by agents, in four
rounds, until the adjudicator had no blocking point (Russian plan §4). **Reviewed by agents acting as native-speaker
teachers of Russian and as native German and English speakers, not yet by a person** (`humanReviewed` false; the
manifest notice says so). The owner reviews in use (plan §6).

## Who reviewed

`claude -p --effort high`, no tools, each with the whole material (every word with its stress and the English and
German meanings the cards show):

- `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ to adults, ТРКИ A1–B1, strict about
  stress, ё and natural register;
- `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to
  German- and English-speaking adults and writes graded readers;
- `ru-adjudicator`: the head of an РКИ department, who saw both reviews and the builder's hard facts (only dictionary
  headwords, no inflected forms, meanings corrected only by lines of `gloss-overrides.tsv`, the fixed label list, the
  owner's ruling on vulgar meanings) and decided every point;
- round 2 also `de-reviewer-1` (a German editor of learning materials, Hamburg), `de-reviewer-2` (a teacher of German
  as a foreign language, Vienna), `en-reviewer-1` (a British dictionary editor, Manchester) and `en-reviewer-2` (an
  American teacher of Russian, Chicago), for the false-friend decks, the meanings in their language and the titles and
  notes.

## Round 1 (2026-12-21): the drafted lists

The builder drafted the lists from `ru-words` (a few multi-word headwords exist: до свида́ния, до́брое у́тро …) and
ranked 135 candidate aspect pairs (pairs `ru-words` records, by the `ru-frequency` rank of the rarer verb). Decisions:

- **Lists:** survival + хоте́ть, знать, не; numbers + че́тверть; family: spouses with the parents, ребёнок with the
  children, the wedding words before the in-laws, + жена́тый, за́мужем; food + вода́; motion: prefixed pairs imperfective
  first; aspect: − убива́ть/уби́ть, защища́ть/защити́ть, заставля́ть/заста́вить, устра́ивать/устро́ить,
  по́льзоваться/воспо́льзоваться, начина́ться/нача́ться (and kept out: конча́ть/ко́нчить for its vulgar sense,
  ката́ться/поката́ться, уме́ть/суме́ть), + закрыва́ть/закры́ть, класть/положи́ть, учи́ть/вы́учить, отдыха́ть/отдохну́ть,
  приезжа́ть/прие́хать, узнава́ть/узна́ть; ff-de − бланк, рекла́ма, аккура́тный, + маши́на, интеллиге́нтный, те́рмин,
  карто́н; ff-en − карье́р, консервато́рия, ко́нкурс, кондиционе́р, бриллиа́нт, брига́да, аудито́рия, + спекта́кль,
  репети́ция, акаде́мик, бензи́н, гастроно́м.
- **German titles:** „Wichtige Wörter für die ersten Tage“, „Bewegungsverben“.
- **Notes** for survival (dictionary forms: извини́ть → извини́те), family, food (plurals), motion, aspect and the two
  false-friend decks.
- **Stress:** до́брый ве́чер and роди́тели had none in the export; two lines in `server/tools/russianpacks/stress-overrides.tsv`
  (the topic label and level placement of до́брый ве́чер follow the new key).
- **Meanings:** 79 lines of `gloss-overrides.tsv`. Blocking ones: по-неме́цки had no English meaning; the vulgar sense of
  пе́рец was unlabelled (labelled `vulgär`, moved last; since the merge with #799, "(salopp) Schwanz (Penis)", see
  `server/tools/russianpacks/REVIEW.md`, "Merge with #726"); and the false friends' own meanings repeated the trap
  (ко́нкурс "Konkurs", мармела́д "Marmelade", аншла́г "Bekanntmachung", интеллиге́нтный "intelligent", дека́да "Dekade",
  аспира́нт "Aspirant", нове́лла "novel", гимна́зия "gymnasia", эффе́ктный "effective", бискви́т "biscuit", аккура́тный
  "exact", арти́ст "artist" …), removed or replaced.
- **Rejected:** за́муж as a card (a bare adverb glossed "marry"; the family note teaches выхо́дит за́муж), конфе́та and
  компо́т for ff-de (the German look-alike is right, or the gloss leads with it), "(archaic)" as a label (not in the
  list; written as a replace).

## Round 2 (2026-12-21): the decks after round 1, and the native German and English reviewers

- **Blocking:** the German meanings of класть showed two unlabelled vulgar senses ("total ignorieren; auf etwas
  pfeifen", "kacken … scheißen") on an aspect card: labelled `derb` and `vulgär` (owner ruling: labelled, never removed).
- **Lists:** survival + звать (меня́ зову́т), − вчера́; aspect − обсужда́ть/обсуди́ть, пыта́ться/попыта́ться, +
  вспомина́ть/вспо́мнить (after забыва́ть/забы́ть), зака́нчивать/зако́нчить (after начина́ть/нача́ть); ff-de − ла́герь,
  + паке́т, бока́л, рейс, пульт; ff-en − бензи́н, + актуа́льный, презервати́в, бланк, кли́макс.
- **Meanings:** 116 more lines: the register contrast здра́вствуйте / приве́т, жена́тый / за́мужем "(vom Mann)" / "(von
  der Frau)", выходи́ть / вы́йти замуж, носи́ть "carry" first, поду́мать "think", муж "Ehemann" first, the false
  friends' meanings (Anekdote, Fruchtgelee, Expertise, pathetisch, Anlage, Allee/Promenade, cabinet, gastronome,
  grammar school, journal, protection, folder), and British and American variants (biscuit, petrol, tuxedo).
- **Titles and notes:** survival de „Wichtige Wörter und Wendungen für die ersten Tage“; aspect en "100 common aspect
  pairs"; the family note says де́ти is ребёнок's plural; the motion note names пойти́ and пое́хать (perfective only);
  the false-friend notes say the back shows what the Russian word actually means.
- **Rejected:** штат, ша́йба, компо́т, бюллете́нь (ff-de: the trap is weak or the gloss shows the look-alike);
  принципиа́льный, ко́нкурс, аспира́нт, декора́ция, карто́н, конду́ктор, транспара́нт, прете́нзия, карье́р, серва́нт
  (ff-en: weak traps, glosses that repeat the look-alike, or rare words); `first` lines on one-sense words or on
  glosses added in the same round (written as replace lines instead).

## Round 3 (2026-12-21): the final check by the adjudicator

Two blocking points: говори́ть showed no "say" in English (the aspect note's model pair говори́ть — сказа́ть) and
эффе́ктный showed „wirkungsvoll“ (read as wirksam, the эффективный trap). Fixed (`say ; tell` added, „wirkungsvoll“
removed), with eight cosmetic lines (по-ру́сски „auf Russisch“, Entschluss, "call; phone", tidier glosses).

## Round 4 (2026-12-21): confirmation

**BLOCKING: none.** Non-blocking and not applied (each gloss is a correct meaning; only the grouping or a nuance): the
English sense grouping of узна́ть / узнава́ть, "be determined" in реша́ть / реши́ть, and по-ру́сски listing the bare
language name where по-англи́йски does not.

## Sizes

survival 56, numbers 55, family 35, food 49, motion 32, aspect 100 pairs (200 verbs), ff-de 32, ff-en 37. Every word is
a `ru-words` key (`go run ./tools/russianpacks decks --words …` stops otherwise); every meaning line applies to the
pinned export (`REPORT.md`: 772 of 772 lines applied).

## Not applied, and why

- The decks are dictionary forms only: there are no phrase headwords such as извини́те or меня́ зову́т in `ru-words`;
  the survival note says so.
- Titles and notes are in English and German only (ruling R17.6); other interface languages show the English.
- Cards have no note of their own (ruling R17.4): a false friend is taught by the meaning on the back.
