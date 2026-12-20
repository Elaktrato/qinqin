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
