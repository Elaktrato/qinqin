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
  - D17 lemmas whose every sense is obsolete, archaic, dialectal, vulgar, offensive or slang are not added; D18 the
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
