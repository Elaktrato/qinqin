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
  are real nouns whose frequency belongs to the adverb and the particle (the frequency item, #715).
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
