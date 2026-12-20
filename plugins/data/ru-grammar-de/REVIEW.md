# Russian grammar explained in German: review notes (#714)

`humanReviewed: false`. The 61 lessons of ≈ A1–A2 were written for qinqin by an AI model and **reviewed by agents
acting as native-speaker teachers of Russian and by agents acting as native German speakers, not yet by a person**;
the manifest's attribution and notice say so. Licence: CC BY 4.0 (`LICENSE`).

## How it was made

1. **From the reviewed English-explained lessons.** After the review of `ru-grammar` (its `REVIEW.md`) had no
   blocking point left, an AI model (Claude) wrote each lesson again for German speakers (`guide`: keep the Russian,
   write the title, summary, pattern, explanation and translations in German as a German teacher of Russian would,
   compare with German cases, articles, du and Sie, name the traps German speakers fall into, drop English-only
   remarks). A check confirmed that the drafts kept every Russian example unchanged.
2. **Four reviewers, independently** (`claude -p --effort high`, no tools), with each chunk of four lessons in full:
   - `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ to adults, ТРКИ elementary to
     first level (A1–B1), strict about stress, ё and natural register; here as a teacher of German-speaking learners;
   - `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to
     German- and English-speaking adults and writes graded readers; checks the German translations and false friends;
   - `de-reviewer-1`: a native German speaker from Hamburg, an editor of course books for adult education
     (Volkshochschule), strict about correct, natural standard German and consistent terms;
   - `de-reviewer-2`: a native German speaker from Leipzig who teaches Russian at a Volkshochschule; checks that the
     explanations are clear for German learners and that each translation says what the Russian says.
   The dictionary check of `ru-grammar` (OpenRussian stressed forms, for checking only) went with every round.
3. **Adjudicator** (`ru-adjudicator`, the head of an РКИ department), who saw the four reviews and the builder's hard
   facts, followed the German reviewers on the German language, decided every point and returned the corrected
   lessons.
4. **Applied and checked** by the builder: the build (`--pack ru-de`, with the stress rule) after every round; when it
   refused a lesson (five summaries over 300 characters after round 1), the adjudicator shortened it with the smallest
   change and the next round re-checked it. Rounds repeated until a round had **no blocking point** (rounds 1 to 8).
5. **Cross-check with the English pack.** The review here changed some Russian examples. The adjudicator compared
   every difference with `ru-grammar`: four were real problems there and went into `ru-grammar` (see its
   `REVIEW.md`); one change there went the other way (`a1-questions-5`: the dash in Ива́н — врач?, re-checked here in
   one more round). The other differences are equally good choices (a sentence a German speaker needs, a clearer
   contrast) and stay; the two packs teach the same 61 points with the same lesson ids.
6. **Key words**: the same rule as in `ru-grammar` (no key words for lessons that list vocabulary; not быть, есть,
   and not на, с, до for the time expressions).

## Rounds

| Lessons | Rounds | Points per round: applied (blocking) / rejected |
|---|---|---|
| a1-gender, a1-eto, a1-pronouns, a1-questions | 8 | r1: 49 (4) / 2; r2: 45 (2) / 1; r3: 28 (6) / 0; r4: 23 (1) / 0; r5: 24 (2) / 0; r6: 16 (0) / 2; r7: 20 (2) / 1; r8: 22 (0) / 3 |
| a1-plural, a1-possessives, a1-adjectives, a1-present-1 | 4 | r1: 52 (7) / 0; r2: 27 (4) / 3; r3: 26 (1) / 2; r4: 17 (0) / 0 |
| a1-present-2, a1-present-stems, a1-negation, a1-prep-location | 7 | r1: 64 (3) / 1; r2: 35 (2) / 1; r3: 20 (6) / 2; r4: 15 (4) / 1; r5: 16 (1) / 1; r6: 7 (1) / 2; r7: 17 (0) / 4 |
| a1-v-or-na, a1-prep-about, a1-acc-things, a1-acc-direction | 5 | r1: 59 (4) / 0; r2: 38 (9) / 1; r3: 31 (2) / 2; r4: 17 (2) / 1; r5: 19 (0) / 1 |
| a1-here-there, a1-u-menya-est, a1-net-gen, a1-pronoun-objects | 3 | r1: 47 (5) / 0; r2: 43 (2) / 3; r3: 25 (0) / 1 |
| a1-numbers, a1-time, a1-past, a1-future-budu | 5 | r1: 53 (7) / 1; r2: 33 (1) / 1; r3: 27 (2) / 1; r4: 32 (2) / 1; r5: 23 (0) / 2 |
| a1-modal, a1-mozhno-nado, a1-reflexive, a1-nravitsya | 2 | r1: 65 (11) / 1; r2: 36 (0) / 1 |
| a1-adverbs, a1-conjunctions, a1-with, a2-prep-plural | 3 | r1: 53 (4) / 2; r2: 29 (1) / 1; r3: 23 (0) / 2 |
| a2-acc-people, a2-gen-of, a2-gen-prepositions, a2-gen-plural | 2 | r1: 84 (4) / 1; r2: 45 (0) / 2 |
| a2-quantity, a2-dative-to, a2-dative-feel, a2-po | 3 | r1: 85 (4) / 2; r2: 30 (1) / 2; r3: 32 (0) / 2 |
| a2-instr-role, a2-instr-means, a2-instr-place, a2-pronoun-cases | 4 | r1: 64 (13) / 1; r2: 37 (5) / 1; r3: 21 (1) / 1; r4: 15 (0) / 1 |
| a2-adj-cases, a2-svoy, a2-aspect, a2-aspect-past | 4 | r1: 79 (5) / 0; r2: 54 (4) / 0; r3: 27 (5) / 0; r4: 34 (0) / 1 |
| a2-aspect-future, a2-aspect-pairs, a2-imperative, a2-idti-hodit | 4 | r1: 73 (11) / 0; r2: 27 (2) / 0; r3: 31 (3) / 0; r4: 19 (0) / 0 |
| a2-ehat-ezdit, a2-hodil-byl, a2-motion-prefixes, a2-short-adj | 3 | r1: 68 (12) / 1; r2: 50 (4) / 0; r3: 36 (0) / 0 |
| a2-comparative, a2-superlative, a2-kotoryi, a2-dates | 2 | r1: 68 (1) / 4; r2: 30 (0) / 3 |
| a2-time-expr | 1 | r1: 40 (0) / 0 |

In all: 2225 points applied (173 of them blocking), 70 rejected. The last round of every row had no blocking point.

## Blocking corrections (applied)

Each line: the round, the lesson, where, and the adjudicator's reason.

- r1 `a1-pronouns` (body[1]): Dative fixed ('mit Vor- und Vatersnamen'), inside the german-2 #9 sentence structure.
- r1 `a1-questions` (body[2]): The sentence said the opposite of what is meant. Fixed.
- r2 `a1-eto` (body[2] last sentence; a1-eto-2, a1-eto-6): The rustling-noise sentence made Что a second correct answer, so I deleted it and added the sentence calling it a typical mistake. I kept the bare examples: with моя/наша, German 'Wer ist das?' also becomes natural and the …
- r2 `a1-pronouns` (body[1], sentences 3–4): It was misleading to address Verkäufer with first name and patronymic, and 'Diese Anrede' was ambiguous. The groups are now split and the Anrede is named explicitly; the list follows teacher-2's wording.
- r3 `a1-pronouns` (summary): The old summary implied that lowercase вы means plural. The new wording states only the true direction: plural вы is always lowercase. It is 289 characters, within the 300 limit.
- r3 `a1-questions` (example a1-questions-2): Кто он? does not mean 'Was ist er von Beruf?'. Кто он по профе́ссии? matches the German exactly and keeps the кто/was contrast. Focus Кто occurs once; the distractors Что and Где are unchanged.
- r3 `a1-questions` (body[2]): Same mistranslation in the body, now fixed. The closing sentence now names the new example.
- r4 `a1-questions` (body[2]): „nie mit что“ is false (Чем Вы занима́етесь?). The ban now covers only this question. Merged with teacher-2 #4, without the asterisk the builder forbids.
- r5 `a1-eto` (example a1-eto-3, distractors): Spoken Этот мой брат (pointing at one person) is a defensible answer. Replaced with Эта and Эти, which are wrong in every reading. Same fix as teacher-2 #2.
- r7 `a1-eto` (example a1-eto-7): Agreed: Эти gives the possible answer 'Что там? Эти книги.' Fixed by replacing the distractor (teacher-2 #2). I kept the text: 'Что там? Это книги.' is natural Russian, and 'Что это? Это книги.' would put это twice in the text …
- r7 `a1-eto` (example a1-eto-7 distractors): Этот and Эта cannot stand with книги here, so each gap now has exactly one correct answer.
- r1 `a1-plural` (body[0], gender sentence): The ending does not show gender for words in -ь, and the lesson contradicted itself. Merged with teacher-2 #1, german-1 #3 and german-2 #3. I dropped 'Nur', because па́па/дя́дя (a1-adjectives) are also exceptions, and added 'auf …
- r1 `a1-present-1` (body[1], question word order): Example 3 contradicted the rule. Split the rule into yes/no questions and questions with a question word, and kept the contrast with German.
- r1 `a1-present-1` (body[2], auseinanderhalten): The original construction was ungrammatical.
- r2 `a1-adjectives` (body[1]): Presenting рад and за́нят as invariable teaches women a wrong form, and the stress shift in занята́ cannot be guessed. Merged with teacher-2 #2 and german-2 #5.
- r2 `a1-possessives` (body[1]): Москва́ и её у́лицы is Moskau und seine Straßen in German; the Russian gender of the possessor decides. The long nested sentence is split. Merged with german-2 #2.
- r2 `a1-present-1` (body[2]): он also refers to a single person. она́ needs the feminine feature. Same as german-2 #11.
- r3 `a1-adjectives` (body[0]): како́й ends in -ой and каки́е in -ие. 'dieselben Endungen' invites *какый and *какые.
- r1 `a1-negation` (body[2]): The unmarked 'nicht' reversed the meaning of the test. The test is rewritten with quoted „nicht“/„kein“ (see teacher-1 #5).
- r1 `a1-prep-location` (body[1]): The rule was wrong for nouns in -ь, on which this lesson depends.
- r2 `a1-prep-location` (summary): The wrong um-zu reference is fixed. This short wording was chosen.
- r3 `a1-negation` (body[2]): 'ohne Verb' contradicts body[0] and invites *Это нет мой дом. Merged with teacher-2 #2, german-1 #7 and german-2 #5 into one wording.
- r3 `a1-present-stems` (body[1]): The German contrast was unclear. Uses this wording, with 'normalerweise' from teacher-2 #1 in place of 'immer'.
- r4 `a1-present-stems` (body[1], gehen/fahren comparison): „Ich gehe nach Berlin“ usually means moving there (переезжать), so it does not show the trap. I used the teachers' zur-Arbeit example with an explicit bus clause, which shows the vehicle case more clearly than „ins Kino“. Merged …
- r4 `a1-present-stems` (body[1], gehen example): Same issue as teacher-1 #1, with the same merged wording.
- r5 `a1-negation` (body[2], quick test with 'nicht'): The old test sent learners to нет in sentences like 'Ich weiß es nicht'. The new criterion asks whether the negated word is present, which matches the Russian. Combined with the dash from teacher-1 #3.
- r6 `a1-present-2` (summary): Agreed: 'in der Endung ein и' invites *я говори́. The proposed text would come close to the 300-character limit, and German-2's version has three sentences. I rewrote it as two sentences (272 characters) that list all endings and …
- r1 `a1-v-or-na` (body[2]): Rule contradicted на по́чте, на вокза́ле, на заво́де. Merged with teacher-2 #1, german-1 #6 and german-2 #5: the rule is now limited to шко́ла/рабо́та, and the building exceptions are named in a sentence that starts with a German …
- r2 `a1-acc-things` (body[1], last sentence): The old rule was false. In the plural the animate accusative applies to all genders.
- r2 `a1-acc-direction` (body[2], Inselstaaten): Merged with the other three versions: einige Inseln und Inselstaaten, learned one by one, with в Япо́нию as the counterexample.
- r2 `a1-prep-about` (body[2], 'Nach über steht der Akkusativ'): The old sentence contradicted 'über dem Tisch' (Dativ) in the same paragraph.
- r3 `a1-prep-about` (body[2] о nur für Thema): The old sentence contradicted the lesson's own о = an/von.
- r3 `a1-v-or-na` (body[1] на море in the list): Removes the contradiction: мо́ре now has its own sentence.
- r4 `a1-acc-things` (body[0], смотре́ть на): Correct: in German, ansehen and anschauen are synonyms and do not separate the two cases. I used german-2's wording, which covers the same point.
- r1 `a1-here-there` (body[1], last sentence): The rule as written was wrong for смотреть. Merged with teacher-2 #1 and german-1 #3: Смотри́ сюда́ for a direction, Посмотри́ там for searching at a place, plus the legen/liegen hook.
- r1 `a1-here-there` (body[1]): Same problem as teacher-1 #1 and teacher-2 #1. The merged text is used.
- r1 `a1-u-menya-est` (body[2]): Fixes the number agreement error („sind sie der Besitzer“).
- r2 `a1-u-menya-est` (body[2]): The н depends on the preposition у, not on ownership. его собака also expresses belonging.
- r1 `a1-time` (body[2], 'das ist fehlt'): Merged with german-1 #11 and german-2 #10: das deutsche „ist“ fällt … weg.
- r1 `a1-numbers` (summary): Took the frame of german-2 #1. Dropped 'Nach оди́н steht der Nominativ' because оди́н agrees in case (teacher-2 #1). Added runde Zahlen wie сто. The Preise fragment is now a sentence.
- r1 `a1-time` (summary): в + Akkusativ is now limited to 'wann etwas passiert'. Added Сейча́с час / два часа́ from german-2 #6.
- r1 `a1-past` (body[2], 'Ein es gibt es'): States the real trap, an impersonal „es“, and marks the German word.
- r1 `a1-time` (body[2], 'welcher Tag ist'): welcher Tag heute ist.
- r2 `a1-numbers` (body[1], last sentence): The old sentence contradicted в два часа́ in the next lesson. It now names the other cases (Genitiv, Dativ, Instrumental, Präpositiv) as the ones where the number changes.
- r3 `a1-past` (body[1]): The mark on бы́ли contradicted the rule being taught. The new wording shows Neutrum and Plural only in their fused spoken form (не́было, не́были), so no unmarked two-vowel word is left in the body.
- r4 `a1-past` (body[1], Вы бы́ли в Москве́? (…)): The main sentence needs a full stop after the closing parenthesis. Added it.
- r4 `a1-past` (body[2], 'Nur wenn es gar kein Substantiv … бы́ло'): The old rule was wrong: бы́ло also goes with any neuter subject (письмо́, ра́дио). Corrected.
- r1 `a1-mozhno-nado` (body[2], first sentence): The claim about German word order was wrong. The German reviewers' wording is used, with „darf“ and „nicht“ in quotes.
- r1 `a1-nravitsya` (body[2], first sentences): The paragraph wrongly called люблю́ stronger and translated it as Ich liebe Kaffee. Rewritten as general/lasting (люблю́) vs. a concrete impression (нра́вится), with the warning about mapping every „ich mag“ to нра́вится. The …
- r1 `a1-modal` (body[1], körperliches Können): „Können“ suggested a learned skill. Used german-2 #5's simpler wording: Auch wenn dein Körper etwas nicht zulässt.
- r1 `a1-modal` (body[2], aus Gewohnheit): Now reads: gern … grundsätzlich, nicht nur im Moment. This also matches the teachers' point on люби́ть.
- r1 `a1-modal` (body[3], Kontrastbeispiel sentence): Split into two sentences (Mit не уме́ю hieße der Satz …) so the Russian quote does not have to be capitalised.
- r1 `a1-mozhno-nado` (body[2], nicht vor darf): Factual error about German, now corrected.
- r1 `a1-mozhno-nado` (body[2], capitals after colon): Complete sentences after a colon now start with a capital.
- r1 `a1-nravitsya` (body[1], das Buch ist sächlich): Capital letter after the colon.
- r1 `a1-adverbs` (body[2], last two sentences): The э́то restriction and the trap Кни́га хоро́шая, not хорошо́, are added. The German is reworded so it does not suggest Russian has an 'ist'.
- r1 `a1-adverbs` (body[1], знать sentence): Agreement error fixed. The final wording is German-1's, which adds 'hier: können'.
- r2 `a2-prep-plural` (body[2]): The ending -ом belongs to the adjective; the noun ends in -е.
- r1 `a2-gen-plural` (pattern[1], body[0], -ей): The rule as stated is wrong (*дачей). Now limited to masculine nouns. Pattern wording also covers german-1 #27.
- r1 `a2-gen-plural` (pattern[1], body[0]): Merged with teacher-1 #10. Kept зада́ча → зада́ч.
- r1 `a2-acc-people` (body[0]): The rule was stated too generally. Now restricted to the masculine.
- r1 `a2-po` (example a2-po-4 distractors): По суббо́ту is grammatical and this lesson itself teaches it, so it was a second correct answer. It is replaced by субботами.
- r1 `a2-quantity` (body[2]): Orthography error: a full sentence after a colon must start with a capital letter. „Drei Karten“ is now quoted.
- r1 `a2-po` (body[1], immer): A false generalisation (am Telefon sein, beim Fernsehen arbeiten). Now limited to these expressions.
- r2 `a2-quantity` (body[0], last sentence): Correct on the Russian: with accusative prepositions the normal rule holds (на два дня, че́рез пять мину́т), so 'nach einer Präposition' taught a false rule. Changed to 'in einem anderen Kasus als Nominativ oder Akkusativ' for …
- r1 `a2-instr-means` (body[1], genus sentence): Same point as german-1 #12 and german-2 #11. Its wording (German genus, Herbst vs. о́сень) is taken, with „der Herbst“ in quotes.
- r1 `a2-instr-place` (body[2], стоя́ть/лежа́ть sentence): The old wording was a false general rule (стоя́ть в ко́мнате). The new wording follows german-1 #17 („deshalb“).
- r1 `a2-instr-place` (body[2]): Same point as teacher-1 #5 and german-1 #17.
- r1 `a2-instr-role` (summary): Same as german-2 #1. Uses german-2's bracketed form, and the misspelt „Instрументal“ is written in Latin letters.
- r1 `a2-instr-means` (body[1]): The sentence contradicted the Russian-genus explanation just before it.
- r1 `a2-instr-means` (body[2]): „Zeitwort“ means verb. Changed to „bei Jahres- und Tageszeiten“, because „diesen/den Zeitangaben“ would follow the new Verkehrsmittel sentence.
- r1 `a2-instr-place` (body[1]): Factually wrong before: the pronoun gets н-, not the preposition.
- r1 `a2-instr-role` (body[0]): Он врач has no instrumental, so the example contradicted body[3]. Now „Er wurde Arzt“, introduced with „Du sagst“.
- r2 `a2-instr-role` (example a2-instr-role-6 translation): Problem fixed with teacher-1's wording „Maxim wird bald Lehrer sein.“, which keeps the future of бу́дет.
- r2 `a2-instr-means` (body[2]): Period after the question mark removed. „die Frage“ added.
- r2 `a2-instr-place` (body[2]): No comma before „oder“ joining two equal clauses.
- r3 `a2-instr-means` (body[1]): The rule was too broad: with ка́ждый and весь the time word takes the accusative (ка́ждое у́тро, всё ле́то). I used the teacher's text, which also stops calling э́тот an adjective. I moved it after the sentence about German …
- r1 `a2-adj-cases` (body[2]): Latin górod replaced by Cyrillic го́род with U+0301. The German wording follows german-1 #2 and german-2 #2 („das Wort „Stadt““).
- r1 `a2-svoy` (body[0]): The original statement contradicted the lesson. What does not matter is the owner's gender.
- r2 `a2-adj-cases` (body[1], sentence on како́й): Same problem as german-1 #6. The misleading comparison with German 'welcher' is removed and 'was für ein' is added. The и after к is already covered by the spelling rule in the same paragraph.
- r2 `a2-adj-cases` (body[1], како́й): Merged with teacher-1 #1 and german-1 #6.
- r3 `a2-adj-cases` (body[0]): Russian in the body must carry stress marks. The wrong sentence now reads Я пишу́ с карандашо́м.
- r3 `a2-aspect` (pattern[2]): „fertig schreiben“ means дописа́ть. The proposed line has 130 characters, over the 120 limit, so it is shortened to „(Futur: ich werde es schreiben)“ (116 characters). This matches body[2].
- r1 `a2-aspect-future` (example a2-aspect-future-1, translation): Completion must be visible in the example. Used „durch“ as proposed by T2 and G1.
- r1 `a2-aspect-pairs` (body[1]; pattern[2]): „stellen“ is ста́вить — поста́вить. Body fixed as proposed. pattern[2] has no gloss, so it needed no change.
- r1 `a2-imperative` (body[2]): Dropped „unbedingt“ and kept the Russian.
- r1 `a2-aspect-pairs` (body[1]): Same fix as T1#4, using T1's wording.
- r1 `a2-aspect-pairs` (body[1], pattern[2]): Confirmed by both Russian teachers. Fixed with the ста́вить note. Pattern had no gloss.
- r2 `a2-idti-hodit` (body[3]): The absolute rule was false for a routine told step by step. The exception with идти́ is now added, merged with teacher-2 #5.
- r3 `a2-idti-hodit` (body[1]): The rule was too broad: идти́/ходи́ть apply to Bus, Straßenbahn and Zug on a fixed route, while a car takes е́хать. The wording now also states that the vehicle must be the subject.
- r3 `a2-imperative` (body[3]): The text contradicted itself. Merged with german-2 #9, keeping wieder for на ме́сто. Confirmed in Russian: without пожа́луйста, Ся́дьте sounds like a command, and пожа́луйста plus a place makes it neutral.
- r1 `a2-hodil-byl` (example a2-hodil-byl-2, translation): The German ist gefahren reads as пое́хала. Now Olga war gestern auf der Datscha.
- r1 `a2-short-adj` (body[2], opening): Merged with teacher-2 #10. The text now says the long form is the normal predicate for most adjectives and the short form is typical for this group.
- r1 `a2-ehat-ezdit` (body[2], nie идём oder хо́дим): The bus sentence now comes after the ходи́ть rule and is tied to naming the vehicle or leaving the city, with nicht instead of nie.
- r1 `a2-motion-prefixes` (body[0], bei Arbeit, Schule): Ungrammatical German. Replaced with the german-2 #14 wording.
- r1 `a2-motion-prefixes` (body[2], вы́йти heißt): Infinitive clause now has zu, and the article is added.
- r2 `a2-ehat-ezdit` (body[3]): Comma error fixed; the sentence is split.
- r2 `a2-hodil-byl` (body[1]): Only не был is pronounced as one word. The stress is shown in Cyrillic as не́был, не́было, не́были, because the build rule forbids a mark on one-vowel не.
- r2 `a2-motion-prefixes` (summary, body[0]): Personalformen also covers the past tense; the wording is now precise.
- r1 `a2-comparative` (body[2] comma before als): The statement was false. Now reads: comma before 'als' only when a Nebensatz follows. Fixed.

## Not applied, and why

- r1 `a1-pronouns` (-, teacher-1 #3): No change proposed.
- r1 `a1-questions` (example a1-questions-3, teacher-1 #6): Уро́к за́втра. is correct Russian and shows the missing 'ist', which is the point of the lesson. Где stays clearly wrong. The mismatch is fixed in the German translation instead (german-2 #16).
- r2 `a1-questions` (a1-questions-5 distractors, teacher-2 #8): The kinds include clearly-wrong, and Где is that clearly-wrong option. Кто would be ruled out just as easily, and the item has no second correct answer.
- r6 `a1-eto` (example a1-eto-3 distractors, teacher-1 #3): When pointing, Этот — мой брат (this one is my brother) is natural, and the dash is often dropped in informal writing. Этот would be a second correct answer. The gender trap is now covered in body[0].
- r6 `a1-eto` (-, german-1 #2): No change proposed.
- r7 `a1-questions` (example a1-questions-5, teacher-1 #3): The course teaches the dash between two nouns (a1-eto body[1]). I made the two spellings consistent the other way, by adding the dash in body[0] (teacher-2 #3).
- r8 `a1-gender` (-, teacher-1 #2): No point raised.
- r8 `a1-eto` (-, teacher-1 #3): No point raised.
- r8 `a1-pronouns` (-, teacher-1 #4): No point raised.
- r2 `a1-plural` (-, teacher-2 #3): No change proposed.
- r2 `a1-present-1` (-, teacher-2 #4): No change proposed.
- r2 `a1-possessives` (example a1-possessives-4, german-2 #4): Lowercase вы is the normal Russian spelling for formal address outside letters, so there is no вы/Вы mapping. Ihre is a correct reading, and german-1 confirms it.
- r3 `a1-possessives` (a1-possessives-5 distractors, teacher-1 #2): Every item carries its German translation, and 'ihr Sohn' rules out его. его vs её is the core contrast of the lesson, and ей would remove the only similar distractor. There is no male antecedent, so его is also pragmatically odd.
- r3 `a1-possessives` (a1-possessives-5 distractors, teacher-2 #2): The translation is part of every example item, so его is excluded. The item stays as it is (see teacher-1 #2).
- r1 `a1-prep-location` (body[2] аэропорту́ (dictionary mismatch), adjudicator): The locative is в аэропорту́. The dictionary's аэропо́рту is the dative homograph. Both teachers agree, so the stress stays.
- r2 `a1-prep-location` (body[2] в аэропорту́ (dictionary mismatch), adjudicator): в аэропорту́ is the correct locative in stressed -у́. The dictionary's аэропо́рту is the dative, a homograph, so there is no change. Both teachers agree.
- r3 `a1-prep-location` (body[2] аэропорту́, teacher-1 dictionary note): No change needed; the locative в аэропорту́ is stressed on the ending (see adjudicator entry).
- r3 `a1-prep-location` (body[2] аэропорту́ (dictionary mismatch), adjudicator): Homograph false alarm. The locative after в is аэропорту́; аэропо́рту is the dative. Both teachers agree.
- r4 `a1-prep-location` (body[2], аэропорту́ (dictionary mismatch), adjudicator): в аэропорту́ is the locative with stressed -у́, which is correct. The dictionary's аэропо́рту is the dative. Both teachers agree, so no change.
- r5 `a1-prep-location` (body[2], dictionary mismatch аэропорту́, adjudicator): The dictionary form is a homograph (the dative аэропо́рту). After в the locative is аэропорту́. Both teachers agree, so no change.
- r6 `a1-present-2` (body[0], зво́нит (dictionary mismatch), adjudicator): False alarm. The body quotes the colloquial stress зво́нит on purpose as a mistake. The norm звони́т is given in the body and in example 4.
- r6 `a1-prep-location` (body[2], аэропорту́ (dictionary mismatch), adjudicator): False alarm. The dictionary's аэропо́рту is the dative (к аэропо́рту). The locative after в is в аэропорту́, as written.
- r7 `a1-negation` (-, german-1 #4): No point raised.
- r7 `a1-present-stems` (-, german-2 #4): No point raised.
- r7 `a1-present-2` (body[0], зво́нит (dictionary mismatch), adjudicator): Intentional: зво́нит is quoted as the colloquial form that counts as an error. Both teachers agree.
- r7 `a1-prep-location` (body[2], в аэропорту́ (dictionary mismatch), adjudicator): The locative in -у́ is always stressed. The dictionary's аэропо́рту is the dative, a homograph.
- r2 `a1-v-or-na` (body[1], аэропорту́ (dictionary check), adjudicator): False alarm, as both teachers say. в аэропорту́ is the locative in stressed -у; аэропо́рту is the dative.
- r3 `a1-v-or-na` (body[1] аэропорту́ (dictionary mismatch), adjudicator): Both teachers are right: after в/на the locative is в аэропорту́. The dictionary form аэропо́рту is the dative homograph. No change.
- r3 `a1-acc-direction` (example a1-acc-direction-6 distractors, teacher-2 #3): Папа идёт в кухню is acceptable Russian (teacher-1 #4), so it cannot be marked wrong.
- r4 `a1-v-or-na` (body[1], dictionary mismatch аэропорту́, adjudicator): False alarm, as both teachers confirm. в аэропорту́ is the end-stressed locative in -у́. The dictionary's аэропо́рту is the dative. Kept as is.
- r5 `a1-v-or-na` (body[1] аэропорту́ (dictionary mismatch), adjudicator): Both teachers are right. The locative after в/на is в аэропорту́ with stressed -у. The dictionary's аэропо́рту is the dative. No change.
- r2 `a1-net-gen` (-, teacher-1 #5): No point raised.
- r2 `a1-pronoun-objects` (-, teacher-1 #6): No point raised.
- r2 `a1-net-gen` (-, teacher-2 #4): No point raised.
- r3 `a1-here-there` (body[1], (schau mal her!), german-2 #3): Conflicts with german-1 #11. The majority convention in all four lessons is lowercase glosses except questions, so (Schau ihn an!) was lowercased instead.
- r1 `a1-time` (title, summary, pattern, body, a1-time-7: сре́ду (dictionary check), adjudicator): Both teachers are right. в сре́ду is the accusative of среда́ 'Mittwoch'. среду́ belongs to the homograph 'Umgebung'. All seven сре́ду stay.
- r2 `a1-time` (title, summary, pattern[1], body[1], a1-time-7 (сре́ду, dictionary flags), adjudicator): All seven flags are false positives. The dictionary matched the homograph среда́ 'Umwelt' (acc. среду́); for the weekday the normative form is в сре́ду, as both teachers confirm. No change.
- r3 `a1-time` (title, summary, pattern, body, a1-time-7 (dictionary check), adjudicator): These are homographs. The weekday is в сре́ду; среду́ is the accusative of среда́ meaning 'Umgebung'. Both teachers agree.
- r4 `a1-time` (title, summary, pattern[1], body[1] (2x), body[2], a1-time-7 reading: сре́ду (dictionary check), adjudicator): False positive caused by homographs. The weekday среда́ has the accusative сре́ду (в сре́ду); среду́ belongs to среда́ 'Umgebung'. Both teachers agree, so every mark stays.
- r5 `a1-time` (dictionary check: title, summary, pattern, body (3x), a1-time-7, adjudicator): False positives. The weekday is в сре́ду. The form среду́ belongs to the homograph среда́ meaning 'Umgebung'. Both teachers agree, so сре́ду stays everywhere.
- r5 `a1-past` (body[2], german-2 #6): The sentence already shows a visible es through 'oder „Es war Samstag“'. 'Gestern war es Samstag' is less natural.
- r1 `a1-nravitsya` (body[0], кому́, teacher-1 #dictionary): Кому́ is the dative of кто. Ко́му (from ком) is a homograph. No change.
- r2 `a1-nravitsya` (body[0], кому́ (dictionary mismatch), adjudicator): The dative of кто is кому́. The dictionary form ко́му is the homograph from ком ('lump'). Both teachers agree, so nothing changes.
- r1 `a2-prep-plural` (body, аэропорту́, adjudicator): The dictionary mismatch is a false alarm. в аэропорту́ is the locative; аэропо́рту is the dative.
- r1 `a2-prep-plural` (body, на́шей, adjudicator): The dictionary mismatch is a false alarm. The correct form is на́шей; *наше́й does not exist.
- r2 `a2-prep-plural` (dictionary check аэропорту́, на́шей, adjudicator): No change: both are correct, confirmed by both teachers. Teacher 1's claim that наше́й is wrong is itself mistaken; it is the imperative of нашить.
- r3 `a2-prep-plural` (body[0], в аэропорту́, adjudicator): Dictionary mismatch is a homograph. The locative after в/на is аэропорту́; аэропо́рту is the dative. Both teachers confirm.
- r3 `a2-prep-plural` (body[0], в на́шей шко́ле, adjudicator): Dictionary mismatch is a homograph. на́шей is the form of наш; наше́й is the imperative of наши́ть. Both teachers confirm.
- r1 `a2-gen-of` (dictionary flags Ма́ши, на́шей, adjudicator): False positives: the flagged forms are homographs (imperatives of маха́ть and наши́ть). Ма́ши (gen. of Ма́ша) and на́шей (possessive) are correct.
- r2 `a2-gen-of` (dictionary check (Ма́ши, на́шей), adjudicator): False positives from homographs: Ма́ши is the genitive of Ма́ша (маши́ is the imperative of маха́ть), на́шей is the possessive pronoun (наше́й is the imperative of наши́ть). The stress marks stay.
- r2 `a2-gen-prepositions` (words, teacher-2 #11): The builder requires words without stress marks.
- r1 `a2-dative-to` (summary, pattern[1], body[0]: кому́ (dictionary flag), adjudicator): False positive. ко́му is the dative of ком (lump); the dative of кто is кому́. Both teachers agree.
- r1 `a2-po` (body[0]: кому́ (dictionary flag), adjudicator): False positive, as above. кому́ is correct.
- r2 `a2-dative-to` (summary, pattern[1], body[0] (кому́ dictionary mismatch), adjudicator): Homograph false positive: кому́ is the dative of кто, and ко́му is from ком. The mark stays.
- r2 `a2-po` (body[0] (кому́ dictionary mismatch), adjudicator): Homograph false positive. кому́ is correct.
- r3 `a2-dative-to` (summary, pattern[1], body[0] (dictionary check кому́), adjudicator): False positive, as both teachers say: кому́ (dative of кто) is end-stressed. ко́му belongs to the homograph ком. The marks stay.
- r3 `a2-po` (body[0] (dictionary check кому́), adjudicator): Same homograph false positive. кому́ is correct.
- r1 `a2-instr-means` (body[2], dictionary check в сре́ду, adjudicator): Both teachers are right: the weekday is в сре́ду. среду́ is the homograph среда́ (Umwelt). Kept сре́ду.
- r2 `a2-instr-means` (body[2], сре́ду (dictionary mismatch), adjudicator): Homograph: в сре́ду (Wednesday) is correct. среду́ is the accusative of среда́ meaning environment. Both teachers agree.
- r3 `a2-instr-means` (body[2], в сре́ду (dictionary mismatch), adjudicator): Homograph false positive. среда́ meaning Wednesday has the accusative сре́ду (в сре́ду); среду́ is the accusative of среда́ meaning environment. Both teachers agree, so the mark stays.
- r4 `a2-instr-means` (body[2], в сре́ду (dictionary mismatch), adjudicator): сре́ду is the accusative of среда́ 'Mittwoch'. среду́ belongs to the homograph 'Umgebung'. Both teachers agree, so there is no change.
- r4 `a2-aspect-past` (body[1] полчаса́ (dictionary mismatch), adjudicator): полчаса́ is the normative stress (both teachers agree). по́лчаса is colloquial, so the mark is kept.
- r1 `a2-motion-prefixes` (example a2-motion-prefixes-6, text, teacher-1 #6): The Russian is correct and is quoted in body[2]. The mismatch is fixed on the German side by dropping schon (teacher-2 #9, german-2 #18).
- r1 `a2-comparative` (body[1] älter/abgenutzt, german-1 #5): The sentence was removed (teacher-2 #1).
- r1 `a2-comparative` (body[1] älter/abgenutzt, german-2 #7): The sentence was removed (teacher-2 #1).
- r1 `a2-superlative` (dictionary check на́шей, adjudicator): Homograph: на́шей (from наш) is correct; наше́й belongs to наши́ть.
- r1 `a2-kotoryi` (dictionary check кому́, adjudicator): Homograph: кому́ (from кто) is correct; ко́му belongs to ком.
- r2 `a2-comparative` (body[1], 'Auch bei Dingen sagt man', german-2 #3): Moot: the sentence was deleted (teacher-2 #2).
- r2 `a2-superlative` (body and a2-superlative-4, на́шей, adjudicator): The dictionary flag is wrong: наш keeps the stress on the stem (на́шей). Both teachers agree.
- r2 `a2-kotoryi` (body[2], кому́, adjudicator): The dictionary flag is a homograph: ко́му is from ком 'lump'. The dative of кто is кому́.

## Follow-ups

- ≈ B1 in both packs.
- A human review by a native Russian teacher and a German native speaker (`humanReviewed` stays false until then).
- A per-workspace choice of the explanation language, so a German speaker sees only this pack (today the Grammar
  page lists both Russian packs, each under its own name).
