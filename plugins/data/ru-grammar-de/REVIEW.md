# Russian grammar explained in German: review notes (#714)

`humanReviewed: false`. The 91 lessons of ≈ A1–B1 were written for qinqin by an AI model and **reviewed by agents
acting as native-speaker teachers of Russian and by agents acting as native German speakers, not yet by a person**;
the manifest's attribution and notice say so. Licence: CC BY-SA 4.0 (`LICENSE`).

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
   change and the next round re-checked it. Rounds repeated until a round had **no blocking point** (rounds 1 to 8; ≈ B1 took 2 to 6).
5. **Cross-check with the English pack.** The review here changed some Russian examples. The adjudicator compared
   every difference with `ru-grammar`: four were real problems there and went into `ru-grammar` (see its
   `REVIEW.md`); one change there went the other way (`a1-questions-5`: the dash in Ива́н — врач?, re-checked here in
   one more round). The other differences are equally good choices (a sentence a German speaker needs, a clearer
   contrast) and stay; the two packs teach the same 91 points with the same lesson ids. For ≈ B1 the
   adjudicator found no difference with a blocking problem in either pack.
6. **Key words**: the same rule as in `ru-grammar` (no key words for lessons that list vocabulary; not быть, есть,
   and not на, с, до for the time expressions; for ≈ B1 a lesson keeps only its own point's words).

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
| b1-chtoby, b1-chtoby-want, b1-esli, b1-by-unreal | 5 | r1: 53 (6) / 2; r2: 31 (1) / 1; r3: 22 (3) / 2; r4: 20 (2) / 2; r5: 9 (0) / 1 |
| b1-by-wish, b1-li, b1-reported, b1-carry | 6 | r1: 63 (7) / 1; r2: 42 (8) / 1; r3: 22 (1) / 3; r4: 19 (5) / 0; r5: 15 (1) / 2; r6: 12 (0) / 1 |
| b1-motion-prefixes-2, b1-motion-pairs, b1-sebya, b1-each-other | 3 | r1: 63 (6) / 2; r2: 26 (1) / 1; r3: 21 (0) / 2 |
| b1-to-nibud, b1-ni-ne, b1-nekogo, b1-aspect-negation | 3 | r1: 63 (6) / 1; r2: 49 (7) / 1; r3: 23 (0) / 2 |
| b1-aspect-infinitive, b1-passive-sya, b1-short-participles, b1-long-passive-participles | 5 | r1: 66 (4) / 2; r2: 43 (1) / 1; r3: 32 (2) / 3; r4: 21 (1) / 1; r5: 23 (0) / 1 |
| b1-active-participles, b1-gerunds, b1-plural-cases, b1-numerals-cases | 4 | r1: 66 (8) / 1; r2: 37 (2) / 2; r3: 25 (2) / 2; r4: 20 (0) / 1 |
| b1-time-clauses, b1-cause-concession, b1-comparison-2, b1-impersonal | 2 | r1: 59 (6) / 2; r2: 42 (0) / 3 |
| b1-tot-kto, b1-particles | 5 | r1: 69 (9) / 2; r2: 33 (3) / 2; r3: 25 (1) / 2; r4: 29 (4) / 4; r5: 19 (0) / 3 |

In all: 3387 points applied (270 of them blocking), 127 rejected. The last round of every row had no blocking point.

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
- r1 `b1-chtoby-want` (body[2] что́бy): Latin y instead of ы, a misspelled word exactly where the learner is told to watch бы.
- r1 `b1-chtoby-want` (summary): The old summary described exactly сказа́ть, что, i.e. the contrast case. 272 characters.
- r2 `b1-by-unreal` (body[0]): Removed the comma before „und“ in the list, which was a German punctuation error.
- r3 `b1-esli` (body[2], ли sentence): The original rule hides the fronting and leads to он придёт ли. Merged with teacher-2 #4, german-1 #9 and german-2 #8: the word moves to the front, ли follows directly, both wrong forms are named.
- r4 `b1-chtoby-want` (body[1], case error): Accusative after 'für': 'die vollendeten Formen'. Fixed.
- r1 `b1-li` (body[0]): The literal rule produced *в ли воскресенье and contradicted body[1]. A preposition now counts with its word.
- r1 `b1-li` (body[1]): gerade was read as right now and hid the contrastive focus.
- r1 `b1-reported` (body[1]): The false claim about German is removed. Konjunktiv I, colloquial present and backshift are all named; Russian keeps the tense.
- r1 `b1-carry` (body[0]): Plural agreement fixed (bedeuten) and the doubled außerdem … auch removed.
- r1 `b1-reported` (summary): Now specifies Konjunktiv I and covers Bitten (via In der indirekten Rede …). Shortened for the 300-character limit.
- r2 `b1-reported` (body[1], German comparison): Same problem as teacher-2 #4, german-1 #9 and german-2 #6. Fixed in one combined rewrite, which keeps teacher-1's sentence that что жила́ would mean a past residence.
- r2 `b1-reported` (body[1]): The claims that only Konjunktiv I keeps the tense and that German backshifts like English were wrong. Fixed in the combined rewrite.
- r2 `b1-carry` (body[0], носи́ть = tragen (Kleidung)): Fixes the missing zu with the infinitive. This wording was chosen over german-2 #9 because it is cleaner.
- r2 `b1-carry` (body[0], wohin? + Akkusativ): wohin? does not always take the Akkusativ. The rule is now tied to in.
- r2 `b1-carry` (body[0], zu tragen): Fixed with german-1 #14's wording.
- r2 `b1-carry` (body[2], Wenn du selbst fährst): Selbst fahren could be read as being at the wheel, which is води́ть. Now reads Wenn du selbst irgendwohin fährst, ob am Steuer oder als Fahrgast, keeping the word fahren the paragraph is about.
- r3 `b1-reported` (body[2], бы-Regel): 'Auf keinen Fall бы' contradicted the keep-the-original-form rule and the previous lesson. The rule now says not to add бы, but to keep it when the speaker used it.
- r4 `b1-by-wish` (body[2] „verleiten: я бы бу́ду хоте́ть“): A full sentence after a colon starts with a capital letter, including a cited Russian word.
- r4 `b1-reported` (body[2] „nicht indirekt“ sentence after the colon): Capitalised „Бы“ at the start of the full sentence after the colon.
- r4 `b1-reported` (body[2] „Я wird zu он“): Capitalised the first word of the full sentence after the colon.
- r4 `b1-carry` (body[1] „Achtung: Вожу́“): Capitalised the first word of the full sentence after the colon.
- r4 `b1-reported` (body[1] „wohnten“ ist hier meist Konjunktiv II): Same capitalisation rule as german-2 #4/#5: a full sentence after a colon starts with a quoted word, so it becomes „Wohnten“. This matches „Ob“ heißt ли in b1-li.
- r5 `b1-reported` (body[2], person changes): The rule мой → его́/её is wrong when the possessor is the subject of the subordinate clause, where свой is needed. The rule is now stated with both cases and the brother example. The variant мою́ рабо́ту was left out so it is not …
- r1 `b1-sebya` (summary): The rule was wrong: it would produce я мо́ю себя́. The proposed text exceeded 300 characters, so it was shortened to two sentences: себя́ for all persons, often, with an example, and many German reflexive verbs take -ся. о себе́ …
- r1 `b1-motion-pairs` (body[1]): Broken sentence repaired.
- r2 `b1-each-other` (pattern[0-2]): A complete sentence after a colon starts with a capital letter. This also makes the patterns consistent with the other lessons.
- r1 `b1-nekogo` (body[1] first sentence): Self-contradiction with бы́ло/бу́дет. Used german-1 #14's wording (das eigentliche Verb steht im Infinitiv), which holds in all tenses.
- r1 `b1-aspect-negation` (summary, pattern[2], body[2]): The rule was false: Он не пришёл is perfective. The criterion is now expected/attempted vs simply not happened. Summary shortened to fit 300 chars.
- r1 `b1-ni-ne` (body[0]): Declension now only for никто́/ничто́, никако́й like како́й, adverbs unchanged; Я никуда́ не иду́ glossed.
- r1 `b1-to-nibud` (body[1]): The relative pronoun agreement error is fixed with wenn es um … geht.
- r2 `b1-to-nibud` (body[1], test sentence): The irgend- test contradicted body[2]. It is merged with german-1 #4 so that it also works for questions: egal wer/was, or open whether anyone or anything exists. The note that irgend- alone is no reliable sign is kept.
- r2 `b1-nekogo` (body[2], spelling rule): The rule as written was false as a general rule (Я не зна́ю). It is now limited to the prefix of these words, and the ordinary не is mentioned explicitly.
- r2 `b1-aspect-negation` (body[2], unvollendet in der Vergangenheit): The condition „ohne dass es erwartet war“ was false: Нет, не звони́л is the normal answer. The condition is removed and the question-answer example is added.
- r2 `b1-to-nibud` (summary): The content is applied: a specific person, thing or place, and „egal oder noch offen“. The proposed three sentences ran to about 350 characters, so the summary is reduced to two sentences of 257 characters (limit 300) and the …
- r1 `b1-passive-sya` (body[1] and example b1-passive-sya-4 translation): The sein-passive gloss contradicted the werden rule and the next lesson. 'braucht man' renders за + time exactly.
- r1 `b1-passive-sya` (body[1] and example 4, Suppe): Fixed with 'braucht man' (teacher-2 #4 / german-2 #12), which shows the duration of за + time more clearly.
- r1 `b1-passive-sya` (body[1], Suppe gloss): The sein-passive gloss contradicted the rule.
- r1 `b1-passive-sya` (example b1-passive-sya-4 translation): Same contradiction as #12.
- r2 `b1-long-passive-participles` (body[2]): The old text contradicted the lesson's own spoken examples (люби́мый фильм, откры́тое окно́). It is now fixed.
- r3 `b1-passive-sya` (body[0], past tense): Correct: стро́илась means 'was under construction', not a finished event. Applied your examples and the finished-event rule, combined with german-1 #7. Worded as 'das kurze Passivpartizip eines vollendeten Verbs' to match the …
- r3 `b1-short-participles` (summary, body[1]): Correct: был + perfective short participle is the normal equivalent of 'wurde' for a finished event. The summary was rewritten to fit 300 characters and now uses Дом был постро́ен в про́шлом году́. In body[1] the insertion goes …
- r4 `b1-short-participles` (body[2], second sentence): The rule was wrong: изме́нишь → изменён, оце́нишь → оценён. Added 'meist' and the exceptions, as proposed.
- r1 `b1-numerals-cases` (body[1] во́семь): The rule contradicted its own example. The е now drops only in Gen/Dat/Präp, with instrumental восемью́ (seltener восьмью́).
- r1 `b1-active-participles` (body[1]): Fixes the grammar error. Uses german-2's less absolute wording ('nicht üblich').
- r1 `b1-gerunds` (body[0]): The verbs end in -ся. Only the form ends in -ясь/-ась.
- r1 `b1-gerunds` (body[1]): Corrects the -вшись statement. The gloss now includes 'etwas'.
- r1 `b1-numerals-cases` (body[1]): Uses the teachers' confirmed forms, including the rarer восьмью́.
- r2 `b1-numerals-cases` (summary): Proposed text exceeds 300 characters. Shortened to 293: two sentences naming the accusative of persons/animals and the four oblique cases explicitly.
- r3 `b1-active-participles` (body[2], time rule): The rule must cover simultaneity with the moment of speaking; otherwise it contradicts the later explanation of сидя́щая. Merged with teacher-2 #1 and german-1 #5.
- r3 `b1-active-participles` (body[2]): The restriction applied to the wrong direction. Used german-2 #3's du-wording, which has the same content.
- r1 `b1-impersonal` (example b1-impersonal-1 translation): The translation hid the wish expressed by хо́чется. Now 'Ich würde gern schlafen.', following the German reviewers.
- r1 `b1-time-clauses` (body[2], vollendetes Futur): 'vollendetes Futur' suggests Futur II. Now 'Futur des vollendeten Aspekts'.
- r1 `b1-particles` (body[1] (formerly body[0])): The text said там же and так же mean 'derselbe', which is false. It now says 'drückt Gleichheit aus' and lists derselbe, am selben Ort, zur selben Zeit and genauso.
- r1 `b1-tot-kto` (body[1]): 'auf то' was misleading and could be read as на. The text now says the preposition stands 'vor то'.
- r1 `b1-tot-kto` (body[2]): Merged with german-2 #9. 'ihn' had a wrong reference and 'auf то' was a calque. The text now says 'als den Akkusativ'.
- r2 `b1-tot-kto` (body[2], rule on то before the dass-clause): The rule was too absolute. Now 'meistens то', limited to preposition/Genitiv/Dativ/Instrumental (teacher-2 #4), with the frequent exceptions рад, бояться, надеяться and their translations.
- r2 `b1-tot-kto` (body[3], stress of что): Correct: the function decides. A conjunction is never stressed, even after то. This also answers the note from german-1.
- r2 `b1-tot-kto` (body[1], typical error): Rule first, then the error stated explicitly. The asterisk is not allowed, so the form reads 'nicht о что, sondern о том, что'. „daran, dass“ was dropped per teacher-1 #4.
- r3 `b1-tot-kto` (body[3], pronunciation of что): Correct: only interrogative что is regularly stressed. Relative что is weak and the conjunction is unstressed, so the promised audible contrast was wrong. Replaced with the grammatical test. The new wording avoids the label …
- r4 `b1-tot-kto` (body[1], last sentence (now at the end of body[3])): The claimed 'dass' reading is wrong. The new text says that dropping то makes the sentence colloquial and ambiguous. It merges the wording of both teachers and German-1 and uses teacher-2's example with a complete clause.
- r4 `b1-tot-kto` (example b1-tot-kto-7, distractors): Сде́лай тако́й, как я сказа́л is possible with an omitted noun, so it was a second correct answer. The distractors are now то | тот | что.
- r4 `b1-tot-kto` (body[1], last sentence): The teachers checked the Russian. The neutral wording 'steht то im Nominativ, что dagegen im Akkusativ' is kept and extended with the teachers' explanation.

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
- r1 `b1-chtoby` (dictionary check Толсто́го (body, b1-chtoby-1), adjudicator): False alarm. This is the genitive of the surname Толсто́й, so Толсто́го is correct; то́лстого is the adjective.
- r1 `b1-chtoby-want` (dictionary check кому́ (body[1]), adjudicator): False alarm. кому́ is the dative of кто; ко́му is the noun ком.
- r2 `b1-chtoby, b1-chtoby-want` (dictionary check (Толсто́го, кому́), adjudicator): Both teachers are right that these are false alarms. Толсто́го is the surname Толсто́й, not the adjective то́лстый. кому́ is the dative of кто. No change.
- r3 `b1-chtoby` (body, b1-chtoby-1 reading: Толсто́го (dictionary check), adjudicator): False alarm, as both teachers say: genitive of the surname Толсто́й is stressed on the ending; то́лстого is the adjective то́лстый.
- r3 `b1-chtoby-want` (body: кому́ (dictionary check), adjudicator): False alarm: кому́ (dative of кто) is the only standard stress.
- r4 `b1-chtoby, b1-chtoby-want` (dictionary check (Толсто́го, кому́), adjudicator): False alarms, as both teachers confirm. Толсто́го is the genitive of the surname Толсто́й, not of the adjective то́лстый, and кому́ is the only correct stress. No change.
- r4 `b1-chtoby` (b1-chtoby-5 translation, teacher-2 #2): 'damit wir … fahren können' is the natural German rendering, and both German reviewers accept it. It does not lead to a wrong Russian form, and a parenthetical '(regelmäßig)' does not belong in a translation.
- r5 `b1-chtoby, b1-chtoby-want` (dictionary mismatches Толсто́го (body[0], body[3], b1-chtoby-1) and кому́ (body[2]), adjudicator): Both reviewers are right that these are homographs. Толсто́го is the genitive of the surname Толсто́й, not of the adjective то́лстый, and кому́ is the dative of кто, not of ком. No change.
- r1 `b1-carry` (body[0] кому́, adjudicator): Dictionary mismatch is a false alarm. The dative of кто is кому́; ко́му is from ком. Mark kept.
- r2 `b1-carry` (body[0], к кому́ (dictionary mismatch), adjudicator): False alarm. кому́ is the dative of кто, stressed on the ending; ко́му is the homograph from ком. The mark stays.
- r3 `b1-by-wish` (whole lesson, teacher-2 #1): No point was raised, so there is nothing to apply.
- r3 `b1-li` (whole lesson, teacher-2 #2): No point was raised, so there is nothing to apply.
- r3 `b1-carry` (body[0], к кому́ (dictionary mismatch), adjudicator): The dative of кто is кому́, stressed on the ending; both teachers agree. The dictionary flag is false and the mark stays.
- r5 `b1-by-wish` (n/a, teacher-1 #2): Entry placeholder, see the next decision for b1-reported.
- r5 `b1-carry` (body[0], к кому́ (dictionary mismatch), adjudicator): кому́ is the dative of кто. The dictionary's ко́му belongs to the homograph ком. Both teachers agree, so nothing was changed.
- r6 `b1-carry` (dictionary mismatch body[0] кому́ vs ко́му, adjudicator): False positive; both teachers confirm кому́, and the form ко́му does not exist. The text is unchanged.
- r1 `b1-sebya` (body[0] кому́, adjudicator): The dictionary mismatch is a homograph. кому́ is the dative of кто; ко́му belongs to ком. No change.
- r1 `b1-each-other` (body[0] кому́, adjudicator): Same homograph; кому́ is correct.
- r2 `b1-sebya, b1-each-other` (body[0], кому́ (dictionary mismatch), adjudicator): кому́ is the dative of кто and is correct. ко́му is the homograph from ком; both teachers agree. No change.
- r3 `b1-sebya` (body[0], dictionary flag кому́, adjudicator): кому́ is the dative of кто; ко́му is the dative of the noun ком (homograph). Kept.
- r3 `b1-each-other` (body, dictionary flag кому́, adjudicator): Same homograph: кому́ is the dative of кто. Kept.
- r1 `b1-to-nibud, b1-ni-ne, b1-nekogo` (dictionary mismatches, adjudicator): кому́, никого́, никому́ are correct (ко́му is the dative of ком). -нибудь is an unstressed particle, so one mark on the question word is right.
- r2 `b1-to-nibud, b1-ni-ne, b1-nekogo` (dictionary check (20 mismatches), adjudicator): All are false alarms, as both teachers say. -нибудь is unstressed and one mark goes on the question word. ко́му is the dative of ком („Klumpen“). нико́го and нико́му do not exist. No marks changed.
- r3 `b1-to-nibud, b1-ni-ne, b1-nekogo` (20 dictionary-check flags (кому́, никого́, никому́, куда́-нибудь), adjudicator): All false alarms, as both teachers say. ко́му is the noun ком; нико́го and нико́му do not exist. -нибудь is unstressed under the app convention (кто́-нибудь, что́-нибудь). No change.
- r3 `b1-ni-ne` (-, german-2 #3): No point raised.
- r1 `b1-passive-sya` (example b1-passive-sya-1 reading, на́шей (dictionary mismatch), adjudicator): Both teachers are right: на́шей (possessive) is correct. The dictionary matched the homograph наше́й, the imperative of нашить. No change.
- r1 `b1-aspect-infinitive` (body[1] and example 8, 'noch', german-1 #6): 'noch' adds meaning that is not in у нас есть. Both places now read 'wir haben welches'.
- r2 `b1-passive-sya` (examples[0] reading, dictionary mismatch на́шей, adjudicator): Both teachers are right: на́шей (наш, на́шего, на́шей) is correct and наше́й does not exist. This is a dictionary error, so the reading stays as it is.
- r3 `b1-passive-sya` (DICTIONARY CHECK: на́шей in body[2] and example b1-passive-sya-1, adjudicator): False flag. на́шей is a form of the possessive наш and is stressed on the stem. наше́й is the imperative of наши́ть, a homograph. No change.
- r3 `b1-passive-sya` (example b1-passive-sya-2, translation, german-1 #9): Your note says the current sentence is acceptable. Keeping the passive visible helps in a passive lesson, and 'kaufen' would switch the verb away from продава́ться.
- r3 `b1-aspect-infinitive` (level of all four lessons, german-1 #note): Level and ids are fixed by the builder and cannot change here. Passed to the curriculum owner: the content is ТРКИ-1/B1.
- r4 `b1-passive-sya` (body[2] and example b1-passive-sya-1: на́шей (dictionary check), adjudicator): Dictionary false alarm, as both teachers say. наш is stressed on the stem in all forms (на́ша, на́шей, на́шу); на́шей stays.
- r5 `b1-passive-sya` (DICTIONARY CHECK на́шей (body[2], b1-passive-sya-1), adjudicator): The dictionary form наше́й is the imperative of наши́ть. The possessive на́шей is correctly stressed, so the marks stay.
- r1 `b1-plural-cases` (DICTIONARY CHECK body[0] кому́, adjudicator): Homograph: ко́му is the dative of ком. The dative of кто is кому́. Both teachers agree.
- r2 `b1-active-participles` (examples[b1-active-participles-1].translation, teacher-1 #2): Russian has no article, and 'die Zeitung' is a natural rendering. It matches body[1] (der die Zeitung lesende Student), and both German reviewers accepted the translations.
- r2 `b1-numerals-cases` (examples[b1-numerals-cases-5].translation, teacher-2 #5): Russian omits the possessive when the owner is obvious, and German needs it. 'meine beiden Schwestern' is the natural reading; the German reviewers accepted it.
- r3 `b1-plural-cases` (body[0] кому́ (dictionary check), adjudicator): Homograph. кому́ (dative of кто) is correct; ко́му belongs to ком.
- r3 `b1-numerals-cases` (body[1] сорока́ (dictionary check), adjudicator): Homograph. сорока́ (oblique case of со́рок) is correct; соро́ка means magpie.
- r4 `b1-plural-cases` (example b1-plural-cases-2 distractor 'детями', adjudicator): I checked this and kept it on purpose. Unlike *Прочитая, the regularised *детями is exactly the error the lesson warns against, so it is a useful wrong choice.
- r1 `b1-cause-concession` (body[1] кому́ (dictionary mismatch), adjudicator): кому́ (dative of кто) is correct. ко́му is a different word. Both teachers agree.
- r1 `b1-impersonal` (body[0] кому́ (dictionary mismatch), adjudicator): Same homograph: кому́ from кто is correct.
- r2 `b1-cause-concession` (body[1] кому́ (dictionary mismatch), adjudicator): False positive. кому́ is the dative of кто; ко́му is the dative of ко́ма. Mark kept, as both teachers say.
- r2 `b1-impersonal` (body[0] кому́ (dictionary mismatch), adjudicator): False positive, same homograph as above. Mark kept.
- r2 `b1-time-clauses` (level b1 vs app A1–A2 (german-1 note), adjudicator): level must stay unchanged by the build rules. B1 lessons as the course's top tier are intended.
- r1 `b1-tot-kto` (examples, teacher-2 #5): The lesson already has the maximum of 8 examples, and each one drills a different form. Example 7 already contrasts так with такой, and тако́й, как is explained in body[0] with this very sentence.
- r1 `b1-tot-kto` (body[1], adjudicator): The dictionary mismatch for кому́ is a false positive: кому́ is the dative of кто. ко́му belongs to the homograph ком.
- r2 `b1-tot-kto` (examples, replace -9, teacher-2 #7): There are at most 8 examples, and the freed slot goes to the missing 'dass' contrast (teacher-1 #5). всё, что and тако́й, как stay modelled in body[0].
- r2 `b1-tot-kto` (body[1], dictionary mismatch кому́, adjudicator): кому́ (dative of кто) is correct. ко́му is the homograph from ком 'Klumpen'. Both teachers agree.
- r3 `b1-tot-kto` (body[1], dictionary mismatch кому́ / ко́му, adjudicator): False alarm. кому́ is the dative of кто; ко́му belongs to the noun ком. Both teachers confirm this, so the mark stays.
- r3 `b1-tot-kto` (merge body[2] and body[3], teacher-1 #3): The merged paragraph would be about 2500 chars, over the 2000 limit. Erstens/Zweitens in body[2] and Drittens in body[3] are clear as they are.
- r4 `b1-tot-kto` (body[1], кому́ (dictionary mismatch, twice), adjudicator): кому́ is the dative of кто. The dictionary's ко́му belongs to the homograph ком. Both teachers confirm this, so the text stays unchanged.
- r4 `b1-tot-kto` (body[2]/body[3], contrast examples, teacher-2 #2): A merged paragraph would exceed 2000 characters. A third contrast example would break the limits of 8 examples and 2 contrast examples. Its focus о чём also does not test the indirect-question contrast. The contrast examples are …
- r4 `b1-particles` (body[0], Заходи́ же! translation, german-1 #9): This misreads the Russian: Заходи́ же! means 'komm doch rein'. The example is replaced by Скажи́ же! (Nun sag schon!).
- r4 `b1-particles` (body[0], Заходи́ же! translation, german-2 #9): This misreads the Russian. The example is replaced by Скажи́ же!
- r5 `b1-tot-kto` (body[2]/body[3], teacher-1 #4): Merging all three contrasts into one paragraph would exceed 2000 chars. After the move the three contrasts follow one another without interruption (Erstens at the end of body[2], Zweitens and Drittens in body[3]).
- r5 `b1-tot-kto` (examples, teacher-2 #3): The premise is inaccurate: example 4 (о чём) already tests что in the prepositional. The lesson is at the 8-example cap, and the того example covers accusative = genitive.
- r5 `b1-tot-kto` (body[1] кому́ (dictionary check), adjudicator): кому́ is the standard dative of кто; ко́му is a wrong or dialect entry. No change.

## Follow-ups

- A human review by a native Russian teacher and a German native speaker (`humanReviewed` stays false until then).
- A per-workspace choice of the explanation language, so a German speaker sees only this pack (today the Grammar
  page lists both Russian packs, each under its own name).
