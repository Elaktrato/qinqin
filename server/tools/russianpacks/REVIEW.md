# Russian words: teacher review notes (#710)

The stress `ru-words` shows comes from OpenRussian's export (CC BY-SA 4.0), converted by this tool
(`stress.go`: an apostrophe after the stressed vowel becomes U+0301; ё and one-vowel words get no mark; a hyphenated
compound keeps two marks; ё is put back where the export's bare and accented columns disagree only in е/ё). The
export's text is never edited: the review's corrections and removals are in `stress-overrides.tsv`, which the build
reads. **Reviewed by agents acting as native-speaker teachers of Russian, not yet by a person** (`humanReviewed` would
be `false`; `ru-words`' notice says so). The owner reviews in use (plan §6).

## Who reviewed

Two teachers, independently, and an adjudicator who saw both reviews and the builder's hard facts (`claude -p --effort
high`, no tools; plan §4):

- `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ to adults, ТРКИ A1–B1, strict about
  stress, ё and natural register;
- `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to
  German- and English-speaking adults and writes graded readers;
- `ru-adjudicator`: the head of an РКИ department.

## Round 1 (2026-12-20): the stress conversion on 300 headwords

The sample: the 60 most frequent nouns, 50 verbs, 40 adjectives and 50 other words of the export (its own order), 50
words with ё, 40 words that keep two marks, and 10 words the export gives no stress for. Every stressed form was
checked against the modern orthoepic norm, with ё, letter case and two-mark compounds.

- **Both teachers found the conversion right** for the 200 frequent words, the 50 ё words and 39 of the 40 two-mark
  compounds; the adjudicator checked the remaining 289 lines and agreed.
- **Applied (11 lines):** слесарь-водопроводчик → сле́сарь-водопрово́дчик (the export stresses водопро́водчик, a
  common error); the export's lower-case, unstressed proper names → Аме́рика, Коре́я, Кита́й, Сиби́рь; лежа → лёжа;
  мерседес → мерседе́с (the car, lower case); оон → ОО́Н; мгновенье → мгнове́нье. Left out: никитина (a surname),
  пина (not a Russian word).
- **Not applied:** чём as its own headword (the form index, #716, leads it to что; its stress is right).
- **No action:** a hyphenated compound keeps a one-vowel part's mark (за́л, жу́к, са́нкт): the contract says a compound
  is one word.
- **Follow-ups:** show only the main stress of a two-mark compound at A1–A2 (the display item, #719); the export's
  parts of speech (тут, уж as nouns, как as an adjective, лёжа as a noun) and variant labels (мгнове́ние before
  мгнове́нье) go to the Wiktionary fill-in (#717) or a later overrides column; ту́т ("mulberry") and у́ж ("grass snake")
  are real nouns whose frequency belongs to the adverb and the particle (the frequency item, #715; done there: the
  counting gives a form only to the words established for it, and `homograph-order.tsv` lists тут and уж the adverb
  and particle first, so the decks show them, see "ru-frequency" below).
- **Blocking, then resolved in round 2:** all 10 sampled words without stress were faulty, so the adjudicator asked
  for the frequent part of that group to get the same pass before the pack reaches learners.

## Round 2 (2026-12-20): the frequent words without stress

The 314 words among the 2,000 most frequent of each part of speech (export order) that have several vowels and no
stress or ё, each with the export's English and German meanings. For each line the teachers gave the stressed form (ё
written out, letter case corrected) or "remove".

- **The teachers agreed on 307 of 314 lines.** The adjudicator decided the 7 others (мемуар removed: a rare singular,
  learners meet мемуа́ры; насторо́женно, the first form of the dictionaries; рао removed: an organisation name; сломя
  removed: a gerund; мудрёно: the adverb of мудрёный, as the glosses say; жуткова́то; местно removed: a fragment) and
  overruled 3 agreed lines (плавной removed: the text form is пла́вной of пла́вный; каролина and филькин removed: a
  place-name fragment and a surname).
- **Result:** 214 words gained their stress (or ё, or a capital: Аме́рика, Кита́й; four of them already in round 1),
  100 were left out (surnames, first names, fragments such as северо and военно, inflected forms such as сего,
  organisation names, misspellings). With round 1: **219 corrections and 102 removals**, all in
  `stress-overrides.tsv` with their reasons.
- **Blocking left: none.**
- **Notes:** налито́й is stressed right, but the export's glosses ("gegossen, eingeschenkt") belong to the participle
  нали́тый (a meaning-pack question, left as the export's); the Wiktionary fill-in (#717) must not bring back the words
  removed here for what they are (surnames, fragments, inflected forms, organisation names), only add stress to the
  words still without it. About 2,900 rarer words of several vowels still have no stress; each build's `REPORT.md`
  counts them.

## Round 3 (2026-12-20): the pronouns and labels of the tables

The pronouns the app writes before a Russian conjugation's rows (я, ты, он/она́/оно́, мы, вы, они́; the past's он, она́,
оно́, они́; "(ты)" and "(вы)" after the imperative, `apps/web/src/lib/entry/inflection.ts`) and the new labels in
English, German and Japanese. Both teachers: correct, as A1–B1 textbooks show them. **Blocking left: none.**
Follow-ups for the word page (#721): a note under the Past table that the past agrees in gender and number (я сказа́л,
я сказа́ла), and one on imperfective pages that the future is бу́ду + infinitive (the export has no compound future).

## Round 4 (2026-12-20): the Wiktionary fill-ins (#717)

What was reviewed: the rules by which the build takes stress, meanings and new words from English and German Wiktionary
(kaikki.org's extracts), and their output on the test sample (`testdata/kaikki/`, hand-made lines in the extracts'
formats, with real OpenRussian lines). Wiktionary's text is never rewritten; the rules only decide which entry belongs
to which word. The real extracts are reached by the `russian-packs` workflow only, so the real output is read later
(below). Same two teachers and adjudicator; the adjudicator saw the builder's hard facts (the sample's Wiktionary lines
are hand-made; Wiktionary's glosses may be left out, reordered or have their own labels quoted, never edited; the app
reads tables in contract order; a word without a meaning in the learner's language already shows "No meaning in
English yet", ruling 8.15).

- **Both teachers found every stress, ё and capital of the sample right** (Варша́ва, заве́дующая, Кишинёв,
  теплопрозра́чность, безнадёжно, да́бы, проща́ние, пылесо́с, пропылесо́сить with пропылесо́шу, дождли́вый, сосу́лька with
  сосу́лек), and every table right (the inanimate-then-animate accusative, the short forms, the perfective future).
- **Applied (29 decisions, D1–D29; the code names them):**
  - D1 both Wiktionaries are asked for every word, and a fill needs every one that has lemmas to give the same single
    stressed form; D2 marks are cleaned the same way as the export's, and stress is read from the headword only, never
    the IPA; D10 across parts of speech every lemma must agree.
  - D3 surnames are never a candidate; such words are listed for removal (`gaps.tsv`, `surname`).
  - D4 a fill whose export meaning shares no word with Wiktionary's is tagged `mismatch`; D5–D7 every line of
    `stress-filled.tsv` names its kinds (`ё`, `proper`, `two-marks`, `de`, `other-pos`, `mismatch`) and shows the
    export's meanings and Wiktionary's; D6 a name gives its capital only when no Wiktionary has a common word of that
    spelling and the export's English meaning, if any, is a name too (во́лга, ве́ра stay lower case).
  - D8 a labelled variant (dated, colloquial …) gives way to the unlabelled stress; only unlabelled variants keep two
    marks; variants in е and ё leave the word unmarked. D9 **феноме́н** (the teachers disagreed: фено́мен or феноме́н;
    the adjudicator: dictionaries give феноме́н first) is a correction in `stress-overrides.tsv`.
  - D12 German senses that describe rather than translate (more than four words, brackets and sich, jemand, etwas
    aside) are left out, the word listed as `definition`; D13 German Wiktionary's labels are quoted in front of its gloss
    (English Wiktionary's raw glosses already carry theirs); D14 "diminutive of …" senses are left out when the lemma
    has others, kept and listed (`diminutive-only`) when they are all it has; D15 a word of unknown stress that the
    Wiktionaries give several stresses for gets no meaning from them (`homographs` when one Wiktionary has separate
    lemmas, `stress-conflict` when the two disagree).
  - D17 lemmas whose every sense is obsolete, archaic or dialectal are not added (amended 2026-12-21 by the owner,
    #783: vulgar, offensive and slang lemmas and senses stay, labelled, the coarse ones after the others; see "Vulgar,
    offensive and slang senses" below); D18 the
    build stops if a new word would repeat an export word; D19 (the teachers disagreed; teacher 2's view decided)
    homographs the export lacks are added as their own words (атла́с next to а́тлас), listed as `homograph-added`; D20
    every new noun has its animacy (from Wiktionary's tags or its own table), else it is left out; D22 a defective verb
    keeps no future table; D23 the poetic -ою/-ею is left out where the cell has -ой/-ей.
  - D27 `gaps.tsv` lists, with a reason, the frequent words without a meaning and everything the next review reads.
- **Not applied, and why:** a note such as "also: фено́мен, colloq." (project text with no field for it); labelling
  each homograph's meanings (composes project text; such words get none); cutting a gloss after its colon, and the
  wording notes on сыскной, "to hoover" and Wärmedurchlässigkeit (Wiktionary's text is not edited); leaving out
  words without a meaning in the learner's language (ruling 8.15 and owner decision 5 already cover them);
  дождли́вейший (correct Russian); a link from прощанье to проща́ние (listed as `alternative-form` for now).
- **Rounds 5 and 6 (the adjudicator, after the changes):** every blocking decision met but D15, whose check was per
  language (планироваться and сыскной kept an English meaning); it now looks across both Wiktionaries, tested with the
  real unmarked export line планироваться (Wiktionary's плани́роваться and планирова́ться) since the export has замок only
  with its stress. D18 (letter case ignored, е = ё for an export word of unknown stress) has a unit test; поднакопи́ть
  was stressed by the export itself (round 1). The adjudicator's suggested `stress-conflict` reason was applied.
  **Blocking left: none** (for this code; the reading below is for the pin).
- **Before the packs are pinned (D29, blocking for the pin, not for this code):** a teacher reads the **whole
  `stress-filled.tsv` of the first real build** (at most about 2,900 lines; the workflow prints it in its log and
  uploads it with the report), and the `surname`, `mismatch`, `homograph-added` and `other-pos` lines of `gaps.tsv`.
  Corrections go into `stress-overrides.tsv` and the build is run again. For later builds: every changed line of the
  kinds `ё`, `proper`, `two-marks`, `de`, `other-pos` or `mismatch` in full, and a random sample of 300 of the other
  changed lines (all of them if fewer), split by part of speech; one error in the sample means reading them all.

## Round 5 (2026-12-21): the word page and cards (#721)

What was reviewed: the line under a Russian headword (a noun's gender, animacy, singular or plural only, indeclinable;
a verb's aspect and partners) in English and German, the folded Forms section, the notes under the Past table and on
an imperfective verb's future with the Russian the app inserts from the word's own table, and the card marks (m, f, n;
impf, pf). Same two teachers and adjudicator (round 1's), `claude -p --effort high`, no tools; the adjudicator saw the
builder's hard facts (the partner lists are the export's, main pair first, with no flag for a delimitative verb; no
flag for impersonal or motion verbs; the case colours of German shipped in #704). Labels are interface strings, also
read by the German and Japanese reviewers (`docs/i18n/{de,ja}/REVIEW.md`). The decisions, in the code
(`apps/web/src/lib/entry/inflection.ts`, `aspectPartners.ts`, `WordFacts.svelte`, `CardGrammar.svelte`) and in the
plan's rulings R8.2–R8.6:

- **Applied:**
  - common gender (сирота́) is "masculine or feminine" (de "maskulin oder feminin"; the draft's "zweigeschlechtlich" is a
    biology word: both teachers, blocking), uncoloured, card mark m/f;
  - a plural-only noun (но́жницы) has no gender anywhere (the export's "f" is never shown) and the card mark pl (de Pl.);
  - de "undeklinierbar" for "indeklinabel"; "Formen anzeigen";
  - one aspect partner, and only a mutual pair: говори́ть shows сказа́ть, not поговори́ть (a delimitative verb, "talk for
    a while"), and поговори́ть shows none (adjudicator: the first-partner rule alone would still show поговори́ть →
    говори́ть; blocking);
  - the past note: "The past tense agrees with the subject in gender and number: a man says я сказа́л, a woman я
    сказа́ла; the plural has one form: мы сказа́ли." (the gloss "(a man)" could read as "I said a man"; the plural shows
    the number), with the forms from the table, never built by rule (был/была́, нёс/несла́);
  - the future note: "Imperfective verbs form the future with бу́ду, бу́дешь, бу́дет … and the infinitive: я бу́ду
    говори́ть." (бу́ду conjugates);
  - no note where it would be wrong (blocking, both teachers and the adjudicator): neither note for verbs said of no я
    (хоте́ться, захоте́ться, случи́ться, случа́ться, произойти́, происходи́ть, света́ть, рассвета́ть, рассвести́,
    смерка́ться, сме́ркнуться, нездоро́виться, тошни́ть, начина́ться, нача́ться, конча́ться, ко́нчиться, зака́нчиваться,
    зако́нчиться, продолжа́ться, продо́лжиться, уда́ться, удава́ться, холода́ть, похолода́ть, пожени́ться); no past note
    for verbs of one sex (жени́ться, роди́ть, рожа́ть, забереме́неть); no future note for быть (я бу́ду быть), мочь, хоте́ть
    and the one-direction motion verbs (идти́, е́хать, бежа́ть, лете́ть, плыть, нести́, везти́, вести́, ползти́, брести́,
    гнать, тащи́ть, кати́ть, лезть: я пойду́, not я бу́ду идти́, the draft's own example);
  - the instrumental's colour is not green (neuter's), but blue-violet.
- **Checked, no change:** a perfective verb's non-past table is captioned Future (Futur, 未来形); the stress follows the
  writer's rule (never on ё or a one-vowel word); ко́фе is masculine.
- **Not applied, and why:** a sense gloss beside each partner (teacher 2; no data for it); "usually я пойду́" in place of
  the motion verbs' note (needs the pair data; follow-up); a separate case palette (teachers 1 and 2: nominative blue
  and dative orange sit near masculine and feminine on one page): the four colours are German's since #704, so changing
  them is the owner's call (follow-up); "not in person" in the past note (adjudicator: longer without an example).
- **Blocking left: none.**
- **Follow-ups (data):** an overrides column for aspect partners (the non-mutual pairs of frequent verbs are the
  worklist), flags for impersonal and motion verbs in place of the lists in code, and dropping the gender of plural-only
  nouns from the data.

## Vulgar, offensive and slang senses (#783, 2026-12-21)

The owner's decision (2026-12-21): swear words, slurs and vulgar meanings stay in the dictionaries, labelled, and are
never a word's first meaning when it has another; frequency stoplists may still keep them out of the decks. Before it,
D17 left out a new Wiktionary lemma whose every sense was vulgar, offensive or slang. Now:

- A sense tagged vulgar, obscene, derogatory, pejorative, offensive or slur (or whose own label names one, or, in
  German Wiktionary, labelled vulgär, derb, obszön, abwertend, pejorativ or beleidigend) is kept and comes after the
  lemma's other senses, each group in Wiktionary's order, also across the lemmas merged into one word. A slang sense
  is kept and labelled but stays in Wiktionary's order: common slang counts as a normal meaning (owner, 2026-12-21,
  after teacher 2's question; бабки "money", та́чка "car" are not pushed down). Only a lemma whose every sense is
  obsolete, archaic or dialectal stays out (басурма́н, obsolete and offensive, among them).
- The label in front: Wiktionary's own as written, and, for a coarse tag its label does not name, the tag's word in a
  bracket of its own, in the order vulgar, obscene, derogatory, pejorative, offensive, slur, slang ("(vulgar)
  (colloquial) to come"; derogatory and pejorative are one kind, and a slur label names offensive, one way only).
  German Wiktionary: its own labels first, then the German word of each tag whose kind they do not name, each once, in
  the order vulgär, obszön, abwertend, beleidigend, diskriminierend, Slang (vulgar → vulgär, obscene → obszön, derogatory and
  pejorative → abwertend, offensive → beleidigend, slur → diskriminierend (since #799; before, beleidigend, which the
  app reads as derogatory; diskriminierend names beleidigend's kind, one way only, as a slur label names offensive in
  English), slang → Slang; vulgär, derb and obszön name vulgar,
  only obszön names obscene).
- OpenRussian (`build.go`, `words.go`) drops no word or meaning for being vulgar: its export has no such labels (three
  in the whole export, at the end of a sense), and сука, жопа, блядь, хуй, кончить keep every meaning in its order. The
  frequency stoplist of `ru-frequency` (#775) only steers the Top decks; it removes nothing from a dictionary pack.

Fixture: жо́па, конча́ть (a vulgar sense listed first by Wiktionary, without a label), моска́ль (a slur), хуй (vulgar and
obscene) and басурма́н in the English extract, жопа, кончать and хуй in the German one; unit tests over the sense reader
and the merge.

- **Teachers (round 1):** both found the stress, gender, animacy and aspect of the fixture right (жо́па f inan., конча́ть
  / ко́нчить, моска́ль m anim., хуй m inan.) and the ordering right. Teacher 1 (blocking): a coarse tag disappeared when
  Wiktionary's text already had another label ("(colloquial) to come"). Both: slur → "abwertend" undersells a slur;
  byte-wise sorting would put "Slang" first; test the de-duplication and the merge. Teacher 2: obscene → "obszön", to
  keep мат apart from coarse words in German as English does; whether slang should also move down is the owner's.
- **Adjudicator (round 1):** applied: a coarse tag always shows (blocking); slur → beleidigend; obscene → obszön; a
  fixed German order; tests for the merge, the de-duplication and an obscene word in both packs. Not applied: moving
  slang (issue #783 named it; the owner then decided otherwise, below); an easier English label for A1–A2 learners
  (Wiktionary's words; an in-app legend is a follow-up); telling мат from merely coarse words, and usage notes (моска́ль is not москви́ч; «я ко́нчил» alone), which
  need project text the packs have no field for.
- **Adjudicator (round 2):** every decision applied; the builder's "a slur label names offensive" accepted one way
  only (tested: "(slur) (offensive) a"); vulgär no longer names obscene ("(vulgär, obszön)", tested). **Blocking
  left: none.**
- **Owner (2026-12-21), on teacher 2's question:** common slang counts as a normal meaning; only vulgar, obscene,
  derogatory, offensive and slur meanings go last. Slang keeps its label ("(slang)", "Slang") and Wiktionary's order
  (tested: "(slang) money" before "grandmothers", "(Slang) Geld" before "Großmütter").
- **Follow-ups (not this tool):** the app's sense display rule (`lexicon.glossMark`, `docs/contracts/senses`) knows
  English marks only, so the German labels (vulgär, obszön, derb, abwertend, beleidigend) and "(obscene)" or "(slur)"
  alone are not folded on cards or kept from a one-gloss pick; search from a meaning to a Russian word should rank
  coarse senses below plain ones and show the label (the adjudicator: a release gate for the rebuilt packs); screens
  that show a ru-words-wiktionary word without its meanings; obsolete, archaic and dialectal senses after current
  ones; a per-sense coarse flag in the packs rather than a label in the text.

## Round 7 (2026-12-22): the first real build's stress fill-ins and gaps (D29)

The first `russian-packs` run that got through (run 51054792157, with OpenCorpora read from `pymorphy3-dicts-ru`, #822)
was read as D29 asks: the whole `stress-filled.tsv` (291 lines) and the `surname`, `mismatch`, `homograph-added` and
`other-pos` lines of `gaps.tsv` (511 lines). Same two teachers and adjudicator, run as agents (no `claude -p` in the
cloud sandbox); the adjudicator decided every line either teacher flagged (483). The working files are outside the
repository.

- **The homographs needed a second round.** The first read showed the 249 added homographs without their meanings,
  and the teachers took most of them for errors. Round 7b showed each with its Wiktionary meanings next to the
  export words of the same spelling. Both teachers answered each one as keep (a distinct word), variant (the same word,
  the export's stress right), export-wrong (the same word, the export's stress wrong) or wrong. They agreed on 214 of
  249. The adjudicator decided the 35 disagreements and checked all 81 lines where both said export-wrong, preferring
  variant where the export's stress is an accepted variant. Result: 83 kept, 85 found with the export's stress wrong (such as
  указыва́ть → ука́зывать, у́сы → усы́, апока́липсис, compounds such as тёмно-си́ний that lacked their main stress),
  and the other added homographs left out. A correction an earlier round had already decided (из-за́, невпрово́рот) was
  left as it is; the added word is left out as a variant.
- **Applied in `stress-overrides.tsv`** (the lines whose reason starts `ru-review-1`): 83 export corrections (85 less the
  two above) and 166 removals of added homographs (variant 64, wrong 17, and the 85 now the export's own entry), plus 23 word lines from the D29 read: 5 stress fixes (фанза́, да́бы, кайса́, ры́ба-ме́ч, ТВ) and 18
  removals (surnames such as харрис and пелевин; possessives such as люсин and колин; fragments such as мк, ди and бол; the
  participle вы́бранный filed as a noun; придти).
- **Not applied, for a later change:** 264 lines say the export files a word under the wrong part of speech (adverbs filed
  as adjectives, such as до́низу and впотьма́х; nouns filed as other), and 10 notes on wrong export meanings (чита́ "cheetah"
  in German, телепа́т "telepathy"). Round 8 applies the part-of-speech lines. санкт-петербу́ржец (a different spelling)
  and засне́жить (a disputed stress) were also left out.

## Round 8 (2026-12-22): the words filed under the wrong part of speech (#842)

The 264 part-of-speech lines of round 7 came down to 185 export words. Both teachers decided each word's part of speech
and the grammar a card shows without a table: gender and animacy for a noun, aspect for a verb. They agreed on all but
one; the adjudicator decided спонсировать (both aspects, like финансировать). Every word moves: 108 become nouns
(виндсерфинг, names of languages and letters such as пашто and те́та, given names), 45 adjectives (mostly filed as
other), 22 other (adverbs filed as adjectives, such as до́низу and впотьма́х) and 10 verbs. The build reads them from
`pos-overrides.tsv` (`posoverrides.go`); a moved word keeps its meanings and gets no inflection table, since the export
has none for it. `frequency-stoplist.tsv` follows бля́дский to `|adjective`. The notes on wrong export meanings are
#855.

## Round 9 (2026-12-22): the wrong export meanings (#855)

The 10 meaning notes of round 7, drafted as corrections and read by both teachers; the adjudicator decided the four
they changed. `gloss-overrides.tsv` (the lines marked #855): Чита́ is the city Tschita, not the cheetah; Фре́дди a male
name; телепа́т "telepath"; Сизи́ф Sisyphos, not a beetle; гликози́д Glykosid, not Glykogen; карати́ст "karate
practitioner (karateka)"; альфо́нс "von einer Frau ausgehaltener Mann", then Gigolo labelled abwertend (a labelled meaning never comes first); фи́фа loses FIFA (ФИФА́,
another word), its leftover └ ┘ markup, and its glosses are labelled abwertend; мо's gloss gets the usual expansions of
МО. тан and мо leave the frequency decks (`frequency-stoplist.tsv`): their counts come from fragments and names.

# ru-frequency: teacher review of the Top 500, 1000 and 2000 (#715)

`ru-frequency` ranks the `ru-words` words by FrequencyWords' Russian subtitle counts (`frequency.go`); a Russian
workspace's Top 500/1000/2000 decks are its first rows, resolved to `ru-words` entries by the server
(`server/internal/freq/top.go`). The review covered what those decks show: the words, which word of a homograph a card
shows, and the е/ё rule. Its decisions are data the build reads: `frequency-stoplist.tsv` (words that take no count,
listed forms that count for nothing) and `homograph-order.tsv` (the word a learner means first among words of one
written form; the `ru-words` build lists it first). The list and the dictionary's text are never edited. Same reviewers
as above (`claude -p --effort high`, no tools); the material was the deck as the server resolves it, built from the real
list and the real `ru-words`. **Reviewed by agents acting as native-speaker teachers of Russian, not yet by a person.**

## What the counting does, and why

- A listed form counts for every word whose headword or table form it is, **if that word is established for it**: its
  evidence (the counts of the forms that are its alone, or its and its homographs' alone; a word with no other form,
  such as an adverb, takes its one form's count) is at least half the best candidate's. Without it, frequent forms
  made rare words frequent: уже made у́зкий (у́же) a Top 100 word, мой gave мыть its imperative's count, рад went to
  ра́достный, правила to пра́вить, and the nouns мочь, знать, стать (might, nobility, build) took the verbs' counts.
- A form written with е that is no known form counts for its ё spelling when exactly one is known (еще → ещё, идет →
  идёт); a known е form never moves (все stays весь and все, apart from всё). The review found one wrong move, чем →
  чём, and five е forms that are other words' forms but almost always mean the ё word (черт, черта, черту, нем, моем,
  берет): they count for nothing now.
- Words of one written form are separate entries (ruling 8.14); the server resolves a deck row to the first of them,
  comparing a stressed reading without its marks (`lexicon.Store.BestWordReadingID`). So only one word of a written
  form can be in a deck, and the export often lists the rarer one first (its nouns come first: мочь, знать, тут,
  стать, уж; 79 forms have two words of one stress alone). `homograph-order.tsv` names the word to list first for the 36 forms where it matters in the Top 3000.

## Round 1 (2026-12-20): the Top 500, the homograph order and the е/ё moves

Both teachers had the Top 500 with its meanings, positions 501–700, 59 homograph forms, the 120 most frequent е → ё
moves and the 40 most frequent forms that count for no word.

- **Applied (adjudicator):** entry stoplist for words that borrowed another word's count (наши́ть: на́шей; нико́й;
  двух; ж; ра́да; ви́на; сей: "до сих пор"), dubbing forms of address (ми́стер, сэр, мисс, ми́ссис, мсьё), names (боб,
  джин, ник), су́ка, every мат entry of the dictionary and педера́ст; listed-form stoplist for чем, черт, черта, черту,
  нем, берет and моем; the homograph order for 35 forms (the verb for мочь, знать, стать, помо́чь …; тут, уж, пе́ред,
  есть "there is"; ага́; the adjective for пра́вый, голубо́й, ру́сский …; the noun for полице́йский, заключённый,
  пожа́рный, веду́щий, но́венький; виде́ние; замо́к, "lock", before за́мок).
- **Found while checking:** рад had lost its count to ра́достный (OpenRussian lists рад as its short form); a word's
  headword is now its own evidence when no other candidate has that headword, so рад is at 280 and ра́достный left the
  Top 2000.
- **Not applied:** все (a useful card beside весь), чува́к, ко, об, the pronoun-form cards (мне, меня́, его́ …, бу́дет,
  зову́т: A1 chunks until `ru-forms`, #716, leads them to their words), до́лжный (the count is right; showing до́лжен is
  a follow-up), coarse words learners need to recognise (дерьмо́, заткну́ться, сво́лочь, чёрт).
- **Missing core words, not blocking:** наш, ваш and чем are not in `ru-words` (#717); лю́ди and де́ти count for
  челове́к and ребёнок; the others the teachers named are lower in the subtitle ranks (звать 749, язы́к 894, де́сять
  970), which a frequency deck does not change by hand.

## Round 2 (2026-12-20): the Top 1000 and Top 2000

- **No point in the Top 500.** In positions 501–2000, applied: entry stoplist for 11 names (Пи́тер, ге́нри, джейн,
  дон, бен, люк, док, билль, джей, ала́н, ди́на), ле́ди, мада́м, месье́, ФБР, су́кин, су́чка, шлю́ха, the fillers and
  letters (б, м, эм, э, мм, ммм, ок, не́т-не́т, де, кое), headwords that are another word's forms (лично́й, две́ри,
  ко́шки, друго́е, пе́рвое, но́вое, готово, начала, постарайтесь) and words that borrowed a count (ком: кому; пра́вить:
  правила; стен; се́мью: семью́; посто́й: "постой!"; ме́на: "мен"; ма́ркий: Marco; ввиду́: "имею ввиду"; побра́ть); the
  homograph order прокля́тый before про́клятый.
- **Counting fix:** forms shared only by homographs (правилам for пра́вило and прави́ло) are now their evidence;
  пра́вило entered the decks at 636.
- **Not applied:** ублю́док and other general insults stay; ба́нка, ма́йка (inflated, but useful words); каково́й,
  таково́й, согла́сный (the short-form follow-up).

## Round 3 (2026-12-20): the new entrants

Both teachers checked the 50 words that entered the Top 2000: кэ́трин (a name), лорд (a dubbing form of address) and
при́нятый (its count is приня́ть's short forms при́нят, при́нято) are stoplisted; the three words that then entered
(неви́нный, определи́ть, переспа́ть) were checked by ru-teacher-1: no point. **Blocking left: none.**

## Follow-ups (outside this pack)

- **Meaning fixes before the decks reach learners** (blocking for publishing, the adjudicator): име́ть's German
  meanings include vulgar ones, краси́вый has "halskette", говори́ть "gapirish". Not blocking: чува́к has no English
  meaning; свой (de) only "seine"; его́, её lack "his, her"; чём carries чем's "than"; дружо́к's "Trauzeuge" belongs to
  дру́жка; переспа́ть, согла́сный and пра́вило lead with rare senses; охра́нник has "okhrannik". The meaning packs are
  OpenRussian's (`openrussian-en`, `openrussian-de`), whose build has no meaning override yet.
- наш, ваш, чем, a noun учёный: missing from `ru-words` (#717). вина́ (guilt) and нача́ло cannot rank while all their
  frequent forms are also вино́'s and нача́ть's.
- Pronoun forms, бу́дет and оди́н's forms (одна, одного): `ru-forms` (#716) leads them to their words; the frequency
  build then reads it (`lemmaIndex`, `frequency.go`).
- Short-form headwords (до́лжен, ну́жен, гото́в, согла́сен) and plural cards (лю́ди, де́ти) are display questions.
- The server compares a deck row's stressed reading without its marks, so a deck holds one word per written form; a
  row that named its entry (the `ru-words` key) would lift that limit.

# Meanings of the Top 2000 (#778)

The English and German meanings (`openrussian-en`, `openrussian-de`) of the 2,000 words the Russian Top 2000 deck
shows (`ru-frequency`, #715), read as a learner's card. The corrections are data the build reads,
`gloss-overrides.tsv`: per pack and `ru-words` key, **remove** a gloss (a sense left empty goes), **replace** a gloss,
**add** a sense, move the sense holding a gloss **first**, or **label** a gloss (a register label in front, in a sense
after the neutral ones; never first). The export's text is never edited. An added meaning for a
word with none in a language is used only where the Wiktionary pack of that language (#717) gives none. A pack the file
corrected says so in its notice. **Reviewed by agents acting as native-speaker teachers, not yet by a person.**

## Round 1 (2026-12-20): every card of the Top 2000

The deck was split into four lists of 500. Each word had its English and German senses as the export splits them. Both
teachers proposed lines in the file's format: ru-teacher-1 about 420, ru-teacher-2 about 440. The adjudicator decided
each quarter. It rejected lines that quoted a gloss the list does not have and lines that change a correct but
imperfect gloss ("supper" for у́жин, никогда́ "ever"), and merged the rest. The result is 497 lines. The counts
below are for the final file, after all three rounds.

- **The three blocking fixes from #715.** For име́ть (de), bumsen, ficken and vögeln no longer lead the card: since round
  4 they are kept, labelled and after haben, besitzen (they were removed until the owner's ruling of 2026-12-21). For
  краси́вый (de), halskette is removed. For говори́ть (en), "talk gapirish" becomes "talk".
- **Removed (270).** These are glosses of another word:
  - знать the verb had "nobility";
  - смочь had "power";
  - сказа́ть had "speak, talk".

  Other removals are archaic or technical senses in front of the core one, words in another language, and vulgar or
  misleading glosses on neutral words.
- **Replaced (134).** These are typos and broken splits. Examples: "genetive" becomes "genitive", "Diensbote" becomes
  "Dienstbote", and "└ seinen / ihren┘ Lauf nehmen" becomes "seinen Lauf nehmen". Some replacements give the right
  sense: куда́ "wherever" becomes "where (to)", and е́хать "drive" becomes "go (by transport)".
- **Added (134).** These are core meanings a learner needs that the export lacks:
  - the possessive of его́ and её ("his, its", "sein, seine");
  - всё "everything";
  - бу́дет, себе́ and чува́к, which had no English meaning;
  - у меня есть, "I have".
- **Moved first (24).** The core sense now leads, for example стать "become".

## Round 2 (2026-12-20): the corrected cards

The adjudicator read the 336 corrected cards as they now look. Seven points blocked:
- чём (de) had "das";
- смочь (de) had "dürfen";
- гей (de) had the interjection "hey, hei, hü";
- челове́к (de) had the archaic servant sense;
- по (en) had "hit or punch somewhere";
- тот (en) had a bare "the right";
- стра́нный (en) had "queer".

Some non-blocking points were also applied:
- the senses of согла́сный and по́лный are split;
- the formal welcome sense of пожа́ловать comes first;
- the register marks for заткну́ться are added;
- the Swiss and pre-1996 spellings (süss, rauh) are corrected;
- тебя́, его́, её and нас now say "accusative/genitive".

A second reading of seven cards found these:
- по (de) still had "-halber" and "ugs.: für";
- перезвони́ть had its church-bell senses;
- сойти́ (de) had its first sense jumbled;
- заткну́ться (de) understated how rude it is;
- пожа́ловать (de) had the historical rank senses;
- равно́ (de) lacked "egal";
- зайти́ (en) lacked "set (of the sun)".

A third reading found three glosses still misleading: перезвони́ть "ring up", сойти́ "pass, be taken" without "for",
and пожа́ловать (de) "willkommen sein". They were applied as the adjudicator worded them. After round 3, 562 lines
were applied, and every line found its gloss in the real export (567 after round 4).

- **Blocking left: none.**
- **Not done here.** The meanings of words with no meaning in the export come from Wiktionary (#717). Those were not
  seen, because kaikki.org is not reachable from the cloud. They are read with `gaps.tsv` before the packs are pinned
  (round 4, D29). The file can correct them too: its pack column takes `enwiktionary-ru-en` and `dewiktionary-ru-de`.

## Round 4 (2026-12-21): vulgar, slang and derogatory meanings stay, labelled

The owner ruled (2026-12-21, Russian plan §8): swear words, slurs and vulgar meanings stay in the dictionaries,
labelled and never first; stoplists only steer the decks. The file gained the action `label` (a register label from a
fixed list in front of the gloss, the gloss moved to a sense after the neutral ones; the build fails if a labelled
sense would come first; `TestGlossOverrideLabels`), and a test that no remove or replace line gives vulgarity, a slur
or derogation as its reason (`TestGlossOverridesKeepVulgarMeanings`). Every line that removed such a meaning was
reread (the grep for vulg, obscen, slur, derog, offens, and the slang and pejorative lines): 12 words. The builder
sorted each into a real vulgar or slang meaning of the Russian word (kept, labelled), a wrong translation (still
removed or replaced) or a coarse translation of a neutral word (kept, labelled, last, as the neutral one is there).
Two native-Russian teacher agents (ru-teacher-1, of German-speaking adults; ru-teacher-2, of English-speaking adults;
`claude -p --effort high`, no tools) read the changed lines with the export's text and the resulting cards, and an
adjudicator decided. **Agent reviews only; no person has reviewed these lines.**

- **Kept and labelled** (the cards as built from the real export):
  - име́ть (de): haben; besitzen | (salopp) bumsen | (derb) vögeln | (vulgär) ficken. Both teachers split the three
    verbs by their Duden register, mildest first; the builder's single "vulgär" sense was not kept.
  - круто́й (en): steep; … | tough; (slang) badass | cool (slang keeps its place, see below). план (de): … | (Slang)
    Cannabis (Marihuana etc.). дыша́ть (de): … | (Slang)
    schnüffeln; (Slang) sniffen (Duden: Jargon; to sniff glue). T2's "schnüffeln (Klebstoff, Lösungsmittel)" not taken
    (sniffen beside it makes the sense clear).
  - приду́рок (en): Fool | Jerk | (vulgar) Douche; (vulgar) Wanker. The builder had Douche as slang; T2 and the adjudicator:
    vulgar in the insult sense (Oxford, Merriam-Webster).
  - гей (de): Gay; Schwuler | (abwertend) Homo. пёс (de): Hund | (abwertend) Köter. испо́ртить (de): verderben /
    verpfuschen | … | (salopp) versauen (split off the first gloss).
  - ублю́док (de): Bastard | (derb) Mistkerl | (vulgär) Hurensohn. Bastard is added (it was a replace of Hurensohn);
    Mistkerl (from the round-1 replace of Vollidiot) is labelled, so no coarse gloss leads unlabelled (T2, adjudicator).
- **Wrong translations, still removed or replaced:** душ (en) "douche" (a false friend: душ is a shower; the reason no
  longer calls it vulgar); пу́шка (en) "lies" becomes "bluff (взять на пушку)", labelled colloquial (both teachers: the
  sense lives only in the idiom, прост. in Ozhegov; in its place since the second ruling: gun; cannon; (colloquial) bluff). де́тский (en) keeps its replacements; only the reason is reworded
  (childish is an evaluative meaning, not a vulgar one).
- **Not changed:** the slang glosses of neutral words that are not vulgar or derogatory (стра́нный "rum", отли́чный
  "awesome", интерне́т "interwebs", мно́жество "tons of") stay replaced or removed as in round 1.
- **Flagged for a later check, not decided here:** испо́ртить (en) "mar ruin" → "ruin" drops "mar" (probably "mar ;
  ruin"); whether the English "bastard" on ублю́док needs a label.
- **How it shows.** The label is written in front of every gloss of a labelled sense: the senses rule
  (`docs/contracts/senses`) marks a gloss by its own note, so "(vulgar) Douche; Wanker" would have shown Wanker as an
  everyday meaning. English labels (vulgar, slang, derogatory, offensive) are marked and folded by that rule; the German
  ones (vulgär, derb, salopp, abwertend) are shown as text after the neutral senses but are not yet marks of the rule,
  as with the German Wiktionary's labels (R4). Making them marks is a contract change for a later issue.
- **Blocking left: none.**
- **Second owner ruling (2026-12-21): common slang is a normal meaning.** Only vulgar, obscene, derogatory, offensive
  and slur meanings are labelled and last. The labels slang, colloquial, Slang and umgangssprachlich are now written
  where the gloss stands and move nothing (`inPlaceLabels`; `TestGlossOverrideLabels` covers a slang gloss that stays
  first). Changed cards: круто́й (en) "tough; (slang) badass" in its sense; пу́шка (en) "gun; cannon; (colloquial) bluff
  (взять на пушку)". план and дыша́ть (de) read as before (their slang sense was already the export's last). No label
  changed, so the teachers' decisions stand; the change is the position only, by the owner's rule. On screen, the
  senses rule still marks a gloss noted "(slang)" as `sl` and folds it with the sensitive units (only colloquial is not a
  mark); showing slang unfolded is a contract change for a later issue.

# ru-levels: placement review of the level decks (#718)

`ru-levels` is **OpenRussian levels (not official ТРКИ levels)**: OpenRussian's own A1–C2 word levels from its
database (the owner's export, pinned in `levels-pin.json`), matched to the `ru-words` words by their stressed form
(`levels.go`). A Russian workspace's level decks A1–C2 and the course's level fill come from it. OpenRussian's levels
are not edited; the review's decisions are lines of `levels-overrides.tsv` (a stressed form, its level or `-`, the
reason), which the build reads and lists in `REPORT-levels.md`. Same reviewers as above (`claude -p --effort high`, no
tools; plan §4), each told to act as a native Russian teacher of beginners; the material was the levels as built from
the real export and the real `ru-words`. **Reviewed by agents acting as native-speaker teachers of Russian, not yet by
a person** (`humanReviewed` would be `false`; the pack's notice says so).

## What the export gives

- 5,321 words with a level: A1 83, A2 231, B1 506, B2 1,001, C1 1,502, C2 1,998. 5,296 match a `ru-words` word (5,282
  by the stressed form, 14 by the written form where the review corrected a stress); 25 match none (мем, вай-фай,
  попко́рн, names such as Ко́стя and Во́лга, fragments such as военно, северо) and are left out.
- A1 and A2 are a hand-made beginner list; B1 and above are mostly frequency bands (B2 holds 813 words of rank under
  1,500), so basic words sit high: быть and кни́га at B1, молоко́ at B2, ёлка at C2, the months at C1–C2, and B1 leans
  to war and literary words (солда́т, генера́л, а́рмия, бой).

## Round 1 (2026-12-21): A1–B1, and basic words at B2–C2 or at no level

Both teachers had every A1, A2 and B1 word with its part of speech and OpenRussian's rank, every B2–C2 word with its
rank, and the frequent dictionary words with no level (дверь, арбу́з, пикни́к, кла́ссно, дава́й, ничего́, их). They were
asked to correct clear misplacements only, not to re-level the list or reach the official ТРКИ word counts. Teacher 1
proposed 228 lines, teacher 2 233; they agreed on 214 words, differed on 23, and 111 were one teacher's alone.

- **Applied (adjudicator, 342 lines):** to A1: быть, де́лать, знать, звать (for "меня зовут"), мой, твой, их, э́тот,
  в, на, как, the numbers 1–10, приве́т, пока́, до́брое у́тро, до́брый день, добрый вечер, ру́сский, язы́к, и́мя,
  кни́га, хлеб, молоко́, магази́н, прия́тно, Москва́, до́ма; to A2 as whole sets: the months (октя́брь down from A1 with
  them, next to the weekdays), the seasons, у́тро and ве́чер, 11–19, the tens and hundreds to пятьсо́т, ты́сяча, ноль,
  the ordinals 2–10, the colours with цвет, family (дочь, ба́бушка, де́душка, мужчи́на, ма́льчик, де́вочка), personal data,
  home and furniture, school and classroom, city and transport, food, meals and tableware, clothes, holidays, everyday
  verbs (писа́ть, слу́шать, ходи́ть, е́здить, покупа́ть, помога́ть, звони́ть, учи́ться, изуча́ть, гуля́ть, отдыха́ть …) and
  evaluation words (интере́сно, отли́чно, непло́хо, тепло́, бли́зко, до́рого); to B1: further home, food, travel, hobby
  and work words, ёлка, берёза, the compass points юг and се́вер, арбу́з, пикни́к,
  кла́ссно; up: спа́ржа and шторм to B2, недалёкий (mostly "narrow-minded") to B2, ма́лый to B2, ничто́ to B1, сей, кой,
  таки́ and ро́та to C1, ге́теро and стринги́ to C2; out of the levels: зову́т, чём and ж (forms, not lemmas), не́сколькие.
- **Not applied (adjudicator):** ку́шать up to B1 (round 1; changed in round 2), прости́те to A1 (changed in round 2),
  чтоб to B2 and лейтена́нт alone to B2 (single steps; the military ranks stay together), Герма́ния and неме́цкий to A2
  (learners' home countries vary; англи́йский and ру́сский carry the pattern), a line for the unlevelled дверь (the same
  card as дверь at A2). Where the teachers differed the adjudicator kept sets together (all colours, tableware,
  transport and frequency adverbs at A2; hobby verbs at B1).
- **The teachers' homograph worry, answered by the builder:** the card of a written form is its first `ru-words` word,
  and for every pair named the common word is first (`homograph-order.tsv`): писа́ть, лека́рство, выходи́ть,
  просыпа́ться, помо́чь, пора́, пода́ть, у́жин. The rare twin keeps OpenRussian's level, which the server never shows
  (`REPORT-levels.md` lists these five forms).
- **Blocking left: none.**

## Round 2 (2026-12-21): the A1 and A2 decks after round 1, and the words still without a level

Both teachers read the A1 (116 words) and A2 (409) decks as built after round 1 and placed the dictionary words still
without a level that round 1 had asked for. The adjudicator decided 31 lines (two replaced round-1 lines: ноль and
тепло́ now A1). The builder's prompt for the adjudicator lost the round's short brief through a quoting error; it had
the teachers' answers, the decks and the builder's facts, and decided every point.

- **Applied:** его́ and её to A1 with он, она́, их, мой, твой; апте́ка, кафе́, ноль, тепло́, the question words когда́,
  како́й, почему́, отку́да, the conjunctions а and но, пло́хо (with хорошо́), рабо́тать (with рабо́та) and прости́те to
  A1; четы́реста and шестьсо́т–девятьсо́т (completing the hundreds), ва́нная, шарф, помидо́р, ви́лка, моро́женое, весь and
  всё (with все) to A2; восто́к and за́пад to B1 with юг and се́вер; ку́шать up to B1 (register-marked; есть is A1).
- **Not applied:** the family words to A1 (A1 is the survival layer; the family set is whole at A2), all compass points
  to A2, the aspect pairs (купи́ть, помо́чь at A1 for survival chunks; покупа́ть, помога́ть at A2), сказа́ть and куда́
  to A1.
- **Blocking left: none.**

Result (`REPORT-levels.md` of the real build): 370 lines (28 words placed that had no level, 4 taken out); A1 131,
A2 408, B1 518, B2 915, C1 1,394, C2 1,910 words, which the server's import resolves to 5,230 entries (homographs are
one card) with none skipped.

## Follow-ups (outside this pack)

- **Dictionary data (`ru-words`):** "добрый вечер" (now A1) had no stress marks (до́брый ве́чер; fixed in
  `stress-overrides.tsv` by the R17 deck review, #726); стринги́ should be стри́нги (`stress-overrides.tsv`; neither
  blocking).
- **Missing headwords:** наш, ваш, своё, во, со (#717, `ru-forms`); the teachers also missed дешёво.
- **The есть card** covers "there is" and "to eat": the course should make sure learners meet the verb.
- **B1 stays a frequency band** with a war and literary lean; the course (R16) should not draw its B1 words from it
  unfiltered.
- **A level row cannot name its entry**: words of one written form are one card (R5a.4); a row that named its
  `ru-words` key would let за́мок and замо́к, or the noun and the verb стать, have levels of their own.

# First meanings (#799)

The first meaning of every card of the Top 2000 and the A1–B1 levels (2,236 words), in English and German, built
locally from the pinned export (50e210c) and the levels asset `data-2026-12-21/words-levels.csv` (size and SHA-256
match `levels-pin.json`). Sole question: is the first meaning shown right for a learner? The German cards were then
read by native-German reviewers. **Agent reviews only; no person has reviewed these lines.**

- **Round 1 (2026-12-21):** ru-teacher-1 and ru-teacher-2 (`claude -p --effort high`, no tools) read five lists of
  about 450 cards and the issue's special items (гуля́ть, стул, the starter-set review's first meanings, испо́ртить,
  ублю́док, the hand notes on негр, цыга́н and their families, кавка́зец, чернота́, инвали́д); ru-adjudicator decided
  368 lines (200 first, 74 replace, 42 add, 44 label, 8 remove), appended to `gloss-overrides.tsv`. They changed 138
  English and 140 German cards.
- **Not applied:** испо́ртить (en) "mar" (the adjudicator: "spoil, corrupt, ruin" is a right first meaning; a sense
  "mar" alone would read as a separate meaning); дива́н, ма́льчик, телефо́н, ро́зовый, нос (later senses only).
- **Round 2 (2026-12-21), the 140 changed German cards:** two native-German reviewers (de-reviewer-1, a lexicographer
  who worked on Duden's Universalwörterbuch; de-reviewer-2, a Volkshochschule teacher of Russian to German adults;
  `claude -p --effort high`, no tools) read each card before and after round 1, with round 1's lines (25 and 34
  points, 3 and 3 blocking). The adjudicator (a native-German lexicographer fluent in Russian, so the Russian-side
  questions were his too) decided every point. With round 3's fixes, 18 round-1 lines are edited, 3 deleted and 49 added (their
  reasons end in `(#799 round 2)` or `(#799 round 3)`). Applied:
  - Labels by Duden's scale: гуля́ть "sich einen hinter die Binde kippen" umgangssprachlich and in its drinking sense
    (salopp had moved it among the sexual senses), "es (mit jemandem) treiben" umgangssprachlich, bumsen salopp (as on
    име́ть, #778); дерьмо́ "(derb) Scheiße", then the four insults for a person together as abwertend (register
    labels alone would have put Scheiße in one sense with Dreckskerl); шля́па "(salopp) Schlappschwanz";
    негритя́нка "(diskriminierend) Farbige" (Duden: often felt as discriminating); umgangssprachlich on blaumachen,
    Schlafmütze, veräppeln, link "shady", boah, Kumpel, Freundchen, Promenadenmischung; "(salopp) Saufabend",
    "(abwertend) Lümmel".
  - Wrong or invented German: пе́рец "(vulgär) Pullermann (als Benennung des männlichen Gliedes)" becomes
    "(salopp) Schwanz (Penis)" (Pullermann is nursery language, never vulgär); гуля́ть "(mit jemandem) auf die Bude
    gehen" (not a German idiom) becomes "fremdgehen", "mit jemandem gehen" (to date) is added, "Aufstand haben (von
    Kranken)" becomes "wieder auf den Beinen sein"; ублю́док leads with "Mischling (bei Tieren)", not the jokey
    Promenadenmischung; дружо́к "kleiner Freund" (a euphemism for penis) becomes "Freund (Koseform)", first.
  - чернота́ (people): the round-2 adjudicator took its slur to mean people from the Caucasus and Central Asia only,
    removed "Schwarze", "Farbige" and "Neger" and added "(diskriminierend) Kanaken (…)"; round 5 below corrects the
    referent. негритя́нка loses "Afrikanerin" (африка́нка).
  - Clearer fronts: предста́вить "sich etwas vorstellen; jemanden vorstellen" (bare "sich vorstellen" reads as
    представиться); созда́ть "schaffen (schuf, geschaffen)"; взя́ться "sich an etwas machen" first; заключённый
    "Häftling" first; ну́жный "nötig"; уезжа́ть "wegfahren" and худо́й "dünn" as one gloss each (a replace does not split
    on " ; "); пиро́г adds "Pirogge; Pastete", сыно́к "mein Junge (Anrede)"; молоде́ц "Gut gemacht!".
  - Articles and spelling left in the first sense: Vorgesetzter, Insasse, Häftling, älteste, jüngste, untere,
    ehemalige, schlimmste, Sekret, siebente, dritte (bare, like the other ordinals); Anlass, Entschluss, misshandeln,
    "in Russisch", Ausschluss; "Voraussetzungen (Fähigkeiten, Anlagen)" without the English "specs".
- **Not applied:** the grammar notes left in later senses of его́, их, мне, меня́, ему́ (#778's adjudicator kept them
  on purpose; the first sense is now a translation); "erschaffen" first on созда́ть (elevated); a label on дерьмо́'s
  front "Dreck" (a front gloss is never labelled).
- **Rounds 3 and 4 (the adjudicator, re-reading the 35 cards round 2 changed, then the six his round-3 lines changed):**
  round 3 found two blocking faults of round 2's own lines (" ; " inside a replaced gloss on уезжа́ть and худо́й;
  дерьмо́'s mixed sense) and three minor ones (es treiben, "für" in чернота́'s note, Lümmel); all applied. Round 4:
  **blocking left: none.**
- **Round 5 (2026-12-21): чернота́, чу́рка and the related slur words.** Trigger: the owner passed on one native
  Russian speaker's remark that чернота́ targets Black foreigners and perhaps Arabs, and that чу́рка is the word for
  people from Central Asia and the Caucasus (one person's remark, weighed, not a ruling). Two ru-teachers and two
  de-reviewers read чернота́, чу́рка, кавка́зец, хач, чернома́зый and чурба́н in both languages; the adjudicator decided.
  - Russian facts as decided: чернота́ (people) is a collective slur for dark-skinned non-Slavs: in Russia mostly
    people from the Caucasus and Central Asia (the slang dictionaries, all four reviewers), also Black people and
    Arabs (the remark, growing among younger speakers), so the card names both; чу́рка "block of wood", rude "dimwit",
    and today the strongest slur for Central Asians, also for people from the Caucasus; хач a slur for people from the
    Caucasus (first Armenians) with no neutral meaning; чернома́зый "dirty-faced", contemptuous "swarthy", as a noun a
    racist slur for Black and other dark-skinned people (not a word for Roma); чурба́н "block", insult "blockhead";
    кавка́зец neutral (unchanged).
  - English: descriptive glosses with the slur label, not English slurs ("wog", "darkie", "blacks" each narrow or
    shift the referent). German: „Kanake“ (a living umbrella slur for "southern" migrants) with a note on the
    referent; „Neger“ restored on чернота́, labelled diskriminierend.
  - Cards now: чернота́ en "blackness | (slur) dark-skinned people, as a group (mainly from the Caucasus and Central
    Asia, also Black people and Arabs)", de "Schwärze; Dunkelheit; Finsternis | (diskriminierend) Kanaken (für Menschen
    aus dem Kaukasus und Zentralasien, auch für Araber); (diskriminierend) Neger"; чу́рка en "block of wood | (slur)
    person from Central Asia or the Caucasus | (derogatory) blockhead" (was "chock"), de "Holzklotz; Klotz |
    (diskriminierend) Kanake (für Menschen aus Zentralasien und dem Kaukasus) | (abwertend) Vollidiot" (was
    "Kaukasier | Vollidiot", a neutral word on the front of a slur); хач, which has no neutral meaning, leads with an
    unlabelled description ("racist slur for people from the Caucasus", „rassistisches Schimpfwort für Menschen aus
    dem Kaukasus“) and then the labelled slur sense (it showed „Kaukasier; Kaukasusbewohner“, and no English meaning);
    чернома́зый leads with "dirty-faced" / „mit schmutzigem Gesicht“, the slur and the contemptuous "swarthy" labelled
    („Zigeuner-“ removed: wrong referent); чурба́н loses „Ekelpaket“ and „Stummel“ (wrong referents), its insults
    labelled.
  - Not applied: "darkies", "wog" (English slurs that narrow the referent); „Dunkelhäutige“ for чернота́ (neutral German
    for a hate word); the dog breed for кавка́зец (outside this issue); чурба́н as a variant of чу́рка (rare).
  - The cards built from the real export are the ones the adjudicator predicted. **Blocking left: none.** The хач
    pattern (a descriptive first gloss for a word that is only a slur) is the adjudicator's, within the current build
    rule that a labelled meaning is never first; the owner may decide otherwise later.
- All 1,016 lines of the file find their gloss in the real export ("1016 applied; finding nothing: 0"), and no
  labelled meaning comes first.
- **How the labels order in this tool.** Here every label but slang, colloquial, Slang and umgangssprachlich moves its
  gloss to a sense after the neutral ones, so a `salopp` or `derb` gloss comes after the neutral senses. The app's
  display (#789.2, `docs/contracts/senses`) keeps salopp and derb in place as register labels; it does not move
  them back, so these cards show them where this tool put them.

# ru-decks: the theme decks' words and meanings (#726)

The review of the Russian theme decks (`plugins/data/ru-decks/REVIEW.md`, four rounds: the two teachers, native German
and English reviewers for the false friends, the adjudicator) changed three files of this tool: two stresses in
`stress-overrides.tsv` (до́брый ве́чер, роди́тели; `levels-overrides.tsv` and the topic label of до́брый ве́чер follow its new
key), and 205 lines of `gloss-overrides.tsv` (marked "R17 deck review"): the meanings the deck words show, above all
the false friends' meanings, which repeated the look-alike (ко́нкурс "Konkurs", мармела́д "Marmelade", нове́лла "novel"),
two unlabelled vulgar senses (пе́рец, класть, labelled and moved last as the owner's ruling says), and register and
spelling fixes. The decks themselves come from `theme-decks.json` (`decks.go`).

## Merge with #726 (2026-12-21)

#799 (first meanings) and #726 (the theme decks) corrected 17 words independently; merged, their lines repeated or
contradicted each other (до свида́ния twice, two replaces of one gloss on уезжа́ть and проспе́кт, журна́л's "magazine"
removed by one and put first by the other). For each word all old lines were replaced by one set at the end of
`gloss-overrides.tsv`, decided by the German adjudicator (12 German cards) and ru-adjudicator (5 English cards), who saw
the export's card, each review's card and both reviews' lines (`claude -p --effort high`, no tools). Kept lines keep
their reasons; changed ones end in "(#799 merge with #726)". **Agent decisions only.**

- **Same change in both (one line kept):** меню́ "Speisekarte", фрукт "Obst" and "(umgangssprachlich) Früchtchen", до
  свида́ния "goodbye", реши́ть's spelling.
- **#726's version:** здра́вствуйте "Guten Tag (zu jemandem, den man siezt, oder zu mehreren)"; муж "Ehemann („mein
  Mann“)"; проспе́кт "breite Hauptstraße; Boulevard; Avenue | Prospekt; Broschüre"; по-ру́сски drops "in russisch".
- **#799's version:** пе́рец "(abwertend) Lümmel | (salopp) Schwanz (Penis)" (Pullermann is nursery language);
  реши́ть "entscheiden" first; слу́шать "hören (Musik, Radio)"; уезжа́ть "wegfahren" (#726's single gloss kept
  "fortfahren", continue); вокза́л "railway station; train station | station building"; до́брый день "good afternoon;
  hello | good day"; ноль "zero; nought | nil" (#726's replaces put "a; b; c" on the front as one gloss).
- **Both together:** кабине́т "Arbeitszimmer; Zimmer; Büro; Fachraum | Sprechzimmer (beim Arzt); Behandlungszimmer"
  (Zimmer kept: "Zimmer 205"); пиро́г "Pirogge; gefüllter Kuchen (süß oder herzhaft); Pastete" as three glosses;
  журна́л "magazine; periodical; journal (scholarly); logbook; register (e.g. class register)".
- The file: 1,199 lines, all applied to the real export ("finding nothing: 0"); no labelled meaning first; no " ; "
  inside a gloss. **Blocking left: none.**

## мат word families in the ru-frequency stoplist (#799, 2026-12-22)

The #789 adjudicator asked for whole мат word families in `frequency-stoplist.tsv`, not single entries, so a мат word
cannot enter a deck when the counts move. The stoplist gained `family:` lines (a regular expression over the written
form in lower case, ё as е; whole lemmas) and `keep:` lines (words that only look like one). Seven families: хуй, пизда,
блядь, ебать (only at the start or after a prefix, so небо, тебе, учебник, хлеб, ребёнок stay), мудак/мудила/мудо (not
мудрый), манда/мандавошка (not мандарин, мандат), залупа. Checked by hand against the whole `ru-words` and
`ru-words-wiktionary` of the 2026-12-22 build (run 51054792157): 205 written forms match; nine are kept (себе,
себестоимость, себуано, втихую, всухую, бляшка, бляха, бляха-муха, блямба); the other 196 are all мат. The adjudicator's
other examples (рубля, корабля, оскорблять, страхуй, команда, Херсон, хлеб, ребёнок, мудрый) match no family; хрен and
хер are not stopped (coarse, not мат). No word of today's Top 2000 changes: its мат words were already stopped one by
one; мудак (2994), ёбаный (3138) and пиздец (4774) were the nearest.

Words shown with no meaning: of the 196, one (блядоход) has no English meaning and 183 have no German one; a German
learner then sees the English meanings, labelled, where an English pack is installed. German meanings for them are not
written here.


## Course follow-ups and aspect partners (2026-12-22)

What was reviewed: the `ru-levels` follow-ups of the course review (`plugins/data/ru-course/REVIEW.md`: core words at
≈ B1, до́лжный for до́лжен, рубль and банкома́т in the wrong ≈ A1 units, off-topic words in a2-nature, a2-free-time and
a2-health, ча́сто too late) and round 5's data follow-up (#721): the aspect partners of frequent verbs. The units were
filled again from the final packs of the 2026-12-22 data (run 51115056380) and a draft of moves shown before and after;
the verb worklist was the 170 verbs of rank ≤ 3000 whose first partner does not list them first. Same two teachers as
the course review (`ru-teacher-1`, `ru-teacher-2`) and its adjudicator, as agents, not yet a person.

- **Levels** (`levels-overrides.tsv`, round 3): тот, тут, до́лжен, сейча́с, за́втра, вчера́, ча́сто, каранда́ш, уче́бник,
  тетра́дь, Петербу́рг (the a1-about-me text has из Петербу́рга), напра́во, нале́во, спра́ва, сле́ва to ≈ A1; свой (the свой
  vs его́/её́ contrast is A2 grammar: adjudicator over teacher 1), сам, дать, взять, жизнь, мо́ре, банкома́т and the nature
  words лес, река́, де́рево, гора́, не́бо, пти́ца, о́зеро, приро́да, живо́тное to ≈ A2 (both teachers, blocking: a2-nature was
  13 numerals of 25 words; it now has 17 nature words); эскала́тор, креди́тная ка́рта to ≈ B1; до́лжный and мем out.
- **Topics** (`server/internal/topics/labels/ru.json`): счёт food first, креди́тная ка́рта shopping, суперма́ркет city
  first (the a1-town text asks for one), the four directions city first (they land together in a1-town), поли́ция city
  first (a2-city, not a2-health); new labels for о́зеро, приро́да, живо́тное, до́лжен. The course's a1-what-i-do gained the
  topic school and a1-town position.
- **Part of speech:** спра́ва is an adverb (`pos-overrides.tsv`), not a noun.
- **Aspect partners** (`aspect-overrides.tsv`, new; the build applies it to `ru-words` and counts lines that find no
  verb): 220 lines, the 170 verbs and 50 partners their pairs need (verbs the export writes without stress, such as
  выходи́ть, писа́ть, попада́ть, stressed; чита́ть–прочита́ть, игра́ть–сыгра́ть). Every main pair points both ways. Rulings:
  идти́–пойти́ and везти́–повезти́ are shown as pairs (teacher 2 and the adjudicator: learners need пойду́, пошёл; teacher 1
  called пойти́ ingressive); biaspectual verbs, verbs with no perfective and the rare homographs (избе́гать, попа́дать,
  опи́сать, стро́ить "make threefold" is строи́ть's) get none; delimitative and ingressive verbs (поговори́ть, поспа́ть,
  замолча́ть …) point at their base verb, which does not point back, so they show none; пусть and боли́т (not verbs) none.
- **Not applied:** moving 11–19 to ≈ A1 (teacher 1): ≈ A1 has one numbers unit, so they scattered into other units; the
  numerals ≈ A2's two number units cannot hold still end a2-free-time and a2-nature. проконтроли́ровать and
  застре́ливать are only in `ru-words-wiktionary`, so контроли́ровать and застрели́ть keep the export's lists. One
  spelling holds one list: хвата́ть shows схвати́ть, so хвати́ть "be enough" shows none; сходи́ть shows сойти́ only.
- **Not done (follow-ups):** flags for impersonal and motion verbs, and dropping the gender of plural-only nouns from the
  data (round 5).
- **Blocking left: none.**
