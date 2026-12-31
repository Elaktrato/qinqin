# European Portuguese grammar explained in English: review notes (#740)

`humanReviewed: false`. The 91 lessons of ≈ A1–B1 and the 12 sounds-and-spelling lessons were written for qinqin by an AI model and **reviewed by agents
acting as native-speaker teachers of European Portuguese, not yet by a person**; the manifest's attribution and notice
say so. The owner reviews and corrects them later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Syllabus (the builder, 2026-12-20).** 63 grammar points in qinqin's own selection and order (32 at ≈ A1, 31 at
   ≈ A2), each with a short content brief, following the plan's scope for P14 (articles and contractions, gender and
   plural, possessives with the article, ser, estar and ficar, tu, você and o senhor, estar a, the pretérito perfeito
   and imperfeito, the European meaning of the pretérito perfeito composto, polite requests with the imperfeito,
   object pronouns and where they go, por and para, a gente, diminutives, comparison, numbers and time); no textbook,
   website, Camões publication or QuaREPE list was used. ≈ A1–A2 came first (#780); ≈ B1 (28 points: the presente do
   conjuntivo after wishes, doubt, impersonal phrases, conjunctions and in relative clauses, the futuro do conjuntivo,
   the imperfeito do conjuntivo and conditions with se, the personal infinitive, mo and lho, mesoclisis to recognise,
   more on pronoun placement, the mais-que-perfeito, the passive and the double participles (aceite), reported speech,
   o qual and cujo, haver de, the gerund in Portugal, andar a and ficar a, cause and concession, connectors, qualquer
   and cada, verbs with prepositions, more uses of ser, estar and ficar, comparison, formal address) went through the
   same process afterwards.
2. **Draft.** Chunks of four points were drafted by an AI model (Claude) with a writing guide: European Portuguese as
   the norm (vocabulary, grammar, the 1990 spelling as Portugal applies it), Brazilian forms only in the explanation and
   labelled, IPA readings only where the sound teaches something, whole-word gaps whose wrong answers must be wrong in
   European Portuguese, a stated `noOrder` for every example, one or two contrast examples per lesson, the build's
   limits.
3. **Spelling check.** A list of pre-1990 spellings (acção, óptimo, capital months) and Brazilian words and forms
   (ônibus, contato, conosco, dezesseis, gerunds) flagged every hit in every round; the flags went to the teachers and
   the adjudicator, who checked each (most were labelled mentions in the explanation, or the English word "time").
4. **Two teachers, independently** (`claude -p --effort high`, no tools), with each chunk in full:
   - `pt-teacher-1`: a native speaker of European Portuguese from Lisbon, fifteen years teaching Português Língua
     Estrangeira (PLE) to adults from A1 to B2, including CAPLE exam preparation, strict about European usage, the
     1990 spelling as Portugal applies it, clitic placement and register (tu, você, o senhor), quick to flag
     Brazilianisms;
   - `pt-teacher-2`: a native speaker of European Portuguese from Porto who lived in Germany, teaches Portuguese to
     German- and English-speaking adults and writes graded readers; checks the translations, false friends and the
     pronunciation notes and IPA.
5. **Adjudicator** (`pt-adjudicator`: the head of a PLE department at a Portuguese university), who saw both reviews,
   the spelling check and the builder's hard facts (the build's limits and rules) and decided every point, then
   returned the corrected lessons.
6. **Applied and checked** by the builder: the build (`scripts/build-grammar-pack.mjs --pack pt`, including the IPA
   rule of `checkIpa` and the stated word order) after every round, and a new round of both teachers and the
   adjudicator on every chunk until a round had **no blocking point** (rounds 2 to 8).
7. **Cross-check with the German pack.** `pt-grammar-de` was written from these lessons and reviewed again by the same
   teachers (as teachers of German speakers), who changed some Portuguese examples there. The adjudicator compared every
   difference in three passes. 24 were real problems here and took the German pack's Portuguese (mostly a `noOrder`
   that had to be true because the same words allow a second correct order, and wrong choices that were also correct
   without a named subject: estás, estou, tem, deves, tens de; a Brazilian gerund as a wrong choice; one IPA reading
   added); one change went the other way (`a1-adjectives-7`), and the passes disagreed on `a1-ir-infinitive-5` (see
   "By hand"). The chunks with them had further rounds until no
   blocking point was left. For ≈ B1 the same three passes took 18 fixes into this pack (wrong choices that were also
   correct, such as a future-subjunctive form identical to the infinitive, and `noOrder` for clauses that can swap) and
   3 the other way; the last pass's decisions (wrong choices and `noOrder` only) were applied without a further round.
   The other differences are equally good choices and stay; the two packs teach the same 91 points with the same lesson
   ids.

## Rounds

| Lessons | Rounds | Points per round: applied (blocking) / rejected |
|---|---|---|
| a1-gender, a1-articles, a1-indefinite, a1-plural | 6 | r1: 28 (10) / 0; r2: 13 (1) / 0; r3: 5 (1) / 0; r4: 6 (0) / 1; r5: 10 (1) / 0; r6: 5 (0) / 0 |
| a1-adjectives, a1-subject-pronouns, a1-address, a1-ser | 6 | r1: 25 (6) / 2; r2: 16 (2) / 4; r3: 13 (1) / 1; r4: 15 (3) / 0; r5: 12 (0) / 3; r6: 6 (0) / 3 |
| a1-estar, a1-ser-estar, a1-present-ar, a1-present-er-ir | 4 | r1: 25 (10) / 2; r2: 18 (4) / 1; r3: 8 (0) / 3; r4: 9 (0) / 1 |
| a1-negation, a1-questions, a1-contractions-de-em, a1-contractions-a-por | 4 | r1: 38 (14) / 1; r2: 14 (3) / 3; r3: 19 (1) / 0; r4: 10 (0) / 1 |
| a1-possessives, a1-demonstratives, a1-ter, a1-ir | 8 | r1: 26 (11) / 0; r2: 22 (5) / 0; r3: 16 (4) / 2; r4: 4 (0) / 5; r5: 7 (0) / 2; r6: 8 (2) / 1; r7: 15 (1) / 1; r8: 4 (0) / 3 |
| a1-irregular-1, a1-irregular-2, a1-estar-a, a1-ir-infinitive | 3 | r1: 27 (15) / 1; r2: 11 (2) / 2; r3: 14 (0) / 3 |
| a1-gostar-de, a1-ha, a1-numbers, a1-time | 4 | r1: 28 (5) / 1; r2: 5 (0) / 1; r3: 6 (2) / 3; r4: 5 (0) / 1 |
| a1-days-dates, a1-prepositions-place, a1-reflexive, a1-conjunctions | 3 | r1: 25 (8) / 0; r2: 11 (4) / 0; r3: 7 (0) / 1 |
| a2-direct-pronouns, a2-indirect-pronouns, a2-clitic-placement, a2-prepositional-pronouns | 5 | r1: 33 (11) / 2; r2: 14 (4) / 1; r3: 17 (7) / 1; r4: 14 (2) / 1; r5: 9 (0) / 1 |
| a2-perfeito-regular, a2-perfeito-irregular, a2-imperfeito, a2-perfeito-imperfeito | 2 | r1: 19 (3) / 5; r2: 11 (0) / 1 |
| a2-perfeito-composto, a2-participles, a2-ja-ainda, a2-futuro | 4 | r1: 26 (2) / 3; r2: 8 (0) / 3; r3: 6 (2) / 3; r4: 6 (0) / 5 |
| a2-polite-requests, a2-condicional, a2-imperative-tu, a2-imperative-polite | 5 | r1: 32 (6) / 1; r2: 20 (8) / 3; r3: 16 (4) / 2; r4: 7 (0) / 2; r5: 3 (0) / 2 |
| a2-obligation, a2-comparatives, a2-superlatives, a2-por-para | 8 | r1: 29 (8) / 2; r2: 15 (3) / 3; r3: 18 (5) / 2; r4: 10 (3) / 4; r5: 9 (2) / 2; r6: 7 (0) / 2; r7: 11 (0) / 2; r8: 5 (0) / 2 |
| a2-time-expressions, a2-periphrases, a2-a-gente, a2-diminutives | 6 | r1: 30 (8) / 2; r2: 16 (2) / 1; r3: 10 (1) / 1; r4: 12 (0) / 1; r5: 8 (1) / 2; r6: 8 (0) / 3 |
| a2-indefinites, a2-relatives, a2-saber-conhecer, a2-ficar | 3 | r1: 24 (8) / 2; r2: 14 (0) / 2; r3: 9 (0) / 2 |
| a2-se-impersonal, a2-adverbs, a2-answers | 5 | r1: 25 (8) / 0; r2: 13 (2) / 0; r3: 14 (4) / 0; r4: 9 (2) / 2; r5: 10 (0) / 0 |
| b1-conjuntivo-forms, b1-conjuntivo-wishes, b1-conjuntivo-doubt, b1-conjuntivo-impersonal | 4 | r1: 30 (12) / 1; r2: 14 (6) / 1; r3: 8 (0) / 3; r4: 7 (0) / 1 |
| b1-conjuntivo-conjunctions, b1-conjuntivo-relative, b1-futuro-conjuntivo, b1-imperfeito-conjuntivo | 8 | r1: 20 (11) / 2; r2: 24 (5) / 1; r3: 12 (3) / 4; r4: 12 (1) / 1; r5: 7 (0) / 3; r6: 4 (0) / 1; r7: 6 (1) / 4; r8: 4 (0) / 3 |
| b1-conditions, b1-personal-infinitive, b1-clitic-contractions, b1-mesoclisis | 3 | r1: 27 (11) / 1; r2: 14 (2) / 2; r3: 11 (0) / 1 |
| b1-clitic-placement-2, b1-mais-que-perfeito, b1-passive, b1-double-participles | 4 | r1: 24 (9) / 2; r2: 27 (4) / 1; r3: 19 (5) / 0; r4: 14 (0) / 0 |
| b1-reported-speech, b1-relatives-2, b1-haver-de, b1-gerund | 6 | r1: 23 (8) / 1; r2: 19 (0) / 2; r3: 17 (1) / 1; r4: 11 (3) / 1; r5: 6 (0) / 1; r6: 6 (0) / 2 |
| b1-andar-ficar, b1-cause-concession, b1-connectors, b1-qualquer-cada | 5 | r1: 38 (14) / 1; r2: 12 (1) / 1; r3: 16 (1) / 1; r4: 14 (0) / 2; r5: 10 (0) / 1 |
| b1-verb-prepositions, b1-ser-estar-3, b1-comparison-2, b1-formal-address | 6 | r1: 44 (12) / 1; r2: 18 (3) / 1; r3: 18 (2) / 1; r4: 11 (1) / 2; r5: 11 (2) / 0; r6: 5 (0) / 1 |

In all: 1646 points applied (340 of them blocking), 178 rejected. The last round of every row had no blocking point.

## By hand (the builder)

- `a1-ir-infinitive-5`: the third cross-check preferred the German pack's gap (vou, against vou ir), while the second
  had rejected vou ir as a wrong choice because it is heard in colloquial speech in Portugal and is the norm in
  Brazil. The builder kept this pack's gap (ao cinema against o cinema, no cinema, à cinema) in both packs: it is
  clearly wrong in every wrong choice, and the lesson's body still explains vou ir.
- `a1-prepositions-place` (round 2): the adjudicator's list of key words was over the build's 12; the fix call cut it
  to 12 and the next round re-checked it.
- **Key words** (after the review, ruling P14.6): lessons that list vocabulary or a whole class of words name none
  (`a1-prepositions-place`); a lesson keeps only its own point's words (`a1-ter`: ter, not fome, sede, frio;
  `a2-a-gente`: gente; `a2-answers`: pois; `a2-adverbs` without melhor and pior, which are `a2-comparatives`;
  `a2-periphrases` without estar; `a2-obligation` without the form preciso). For ≈ B1 the same rule: none for the
  lessons that list verbs or general words (`b1-conjuntivo-wishes`, `b1-conjuntivo-impersonal`, `b1-clitic-placement-2`,
  `b1-double-participles`, `b1-verb-prepositions`), and a lesson keeps its own words (`b1-conjuntivo-doubt`: talvez,
  duvidar; `b1-comparison-2`: cada, quanto; `b1-cause-concession` without porque and como). The German pack has the
  same key words.
- `b1-andar-ficar-1` (after the review): the wrong choice estudando (A Rita anda estudando alemão) is correct in
  Brazil and heard in southern Portugal, so by ruling P14.5 it became em estudar, in both packs.
- IPA readings: ASCII g was written as the IPA letter ɡ (U+0261) after each round (`norm.py`), and precomposed õ, ẽ,
  ĩ, ũ are accepted as the vowel and the combining tilde.

## Blocking corrections (applied)

Each line: the round, the lesson, where, and the adjudicator's reason.

- r1 `a1-gender` (body[2]): The false '-o sound' claim is removed and the -ão rule is added. A moto is left out because in Portugal the everyday word is a mota. Merged with teacher-2 #4 (o programa added).
- r1 `a1-plural` (summary, pattern[1], body[1]): Rule fixed for unstressed -el and for -il. Merged with teacher-2 #14 and fitted under 300 characters.
- r1 `a1-gender` (pattern[2], body[1]): O coração is common and masculine, so the -ção rule needs the exception.
- r1 `a1-gender` (a1-gender-5 noOrder): A portuguesa é estudante is a correct sentence.
- r1 `a1-indefinite` (a1-indefinite-1 noOrder): É uma grande casa is correct.
- r1 `a1-indefinite` (a1-indefinite-4 noOrder): São umas bonitas flores is correct.
- r1 `a1-indefinite` (a1-indefinite-6 noOrder): The example is replaced (teacher-1 #6). The new sentence also allows another order, so noOrder is true.
- r1 `a1-indefinite` (a1-indefinite-2 noOrder): Um bilhete só, por favor is also correct, so noOrder is true.
- r2 `a1-indefinite` (example a1-indefinite-3 noOrder): 'Demora uns dez minutos a viagem' is natural spoken European Portuguese with the same words. The exercise would mark a correct answer wrong.
- r3 `a1-articles` (body[2]): The rule was false for European Portuguese: article + name is normal third-person address (A Ana quer um café? said to Ana). No article applies only when calling or greeting someone by name. Example a1-articles-7 (Bom dia, Ana!) …
- r5 `a1-articles` (example a1-articles-1, distractors): A bare generic Café é bom... is normal in Brazil and occurs in slogans and casual speech in Portugal, so it cannot be marked wrong. The distractor is replaced with As café.
- r1 `a1-adjectives` (body[0]): Melhor, pior, maior and menor are invariable, so the -or rule needed this exception. I merged it with teacher-2 #1 and #2. I narrowed 'whatever the ending' to nationalities in a consonant or -ão, because belga and árabe are …
- r1 `several` (noOrder of a1-adjectives-2, a1-subject-pronouns-1, a1-subject-pronouns-5, a1-ser-1, a1-ser-5): The same words in another order are correct. The builder rule does not depend on the case or punctuation of the tiles.
- r1 `a1-ser, a1-address, a1-subject-pronouns` (noOrder of a1-ser-4, a1-ser-3, a1-address-1, a1-subject-pronouns-4): These need the same fix but were not listed. Coordinated subjects swap (A Rita e o Miguel são do Porto), vocatives move (Rui, tu és inglês?; Inês, tu moras em Braga?), and the new clauses in -4 can swap.
- r1 `a1-ser` (body[2]): 'Countries work the same way' was false. Merged with teacher-2 #12. I kept the Inglaterra note, because English learners need 'Sou de Inglaterra'.
- r2 `a1-subject-pronouns, a1-address` (a1-subject-pronouns-3, a1-address-2 to a1-address-6 noOrder): Verb-subject order in European yes/no questions is grammatical, so correct answers would have been rejected. Set noOrder true for all six.
- r2 `a1-subject-pronouns` (a1-subject-pronouns-2 noOrder): 'Moro em Braga e sou a Rita' (clauses swapped) is also grammatical. By the same logic as teacher-2 #6, set noOrder true.
- r3 `a1-ser` (a1-ser-2 noOrder): Tile comparison may ignore case, and 'Pedro é o médico' is a grammatical second order, so noOrder is set to true. This is the safe choice whichever way the app compares tiles.
- r4 `a1-adjectives` (body[2], sentences on novo): The rule that novo before the noun means 'new to you, not brand-new' is false (o novo hospital). Replaced with teacher 1's wording, merged with teacher 2's 'the latest one, replacing an older one'. Kept the sentence on O Rui é …
- r4 `a1-adjectives` (example a1-adjectives-7, distractor 'um amigo grande'): O Tiago é um amigo grande is grammatical. We cannot be sure the translation is shown, so it may be a second correct answer. Replaced it with 'um grande amiga'. The placement practice moves to the new example a1-adjectives-8.
- r1 `a1-estar` (example a1-estar-3 noOrder): 'O Pedro e a Ana estão em Braga.' uses the same words and is equally correct, so noOrder is now true.
- r1 `a1-ser-estar` (example a1-ser-estar-3 noOrder): 'Aqui está o telemóvel.' has the same words and is natural.
- r1 `a1-present-er-ir` (body[1]): Seguir/sigo is a stem-vowel change (e becomes i), not just spelling. Text merged with teacher-2 #7.
- r1 `a1-present-er-ir` (example a1-present-er-ir-5 reading): Final -s before a vowel is /z/ with a linking mark, as in a1-present-ar-3. The old reading showed a wrong pronunciation.
- r1 `a1-estar` (example a1-estar-6 noOrder): 'O Tiago está em Faro, mas é de Lisboa.' has the same words and is natural, so noOrder is true.
- r1 `a1-present-ar` (example a1-present-ar-3 noOrder): 'Em casa nós falamos português.' has the same words and is natural, so noOrder is true.
- r1 `a1-present-er-ir` (example a1-present-er-ir-8 noOrder): 'Eu prefiro café, mas o Rui prefere chá.' has the same words and is equally correct.
- r2 `a1-present-ar` (example a1-present-ar-6, noOrder): O comboio sempre chega tarde is grammatical European Portuguese ('after all'), so the word-order exercise would reject a correct sentence. noOrder set to true.
- r2 `a1-present-er-ir` (example a1-present-er-ir-5, reading): The glide in muito is nasal in European Portuguese: /ˈmũj̃tu/. This also makes it consistent with /ɐ̃j̃/ in the same line.
- r2 `a1-estar` (example a1-estar-5, noOrder): Até logo, está bem. uses the same words and is also correct, so noOrder must be true.
- r2 `a1-ser-estar` (example a1-ser-estar-4, noOrder): A estação é onde? is a normal spoken European Portuguese question with the same words, so noOrder must be true.
- r1 `a1-negation` (a1-negation-8 noOrder): Ninguém aqui fala inglês and Ninguém fala inglês aqui are both correct. Set noOrder to true.
- r1 `a1-negation` (a1-negation-4 and -6 noOrder): Em casa não está ninguém and Não bebo nem café nem chá are correct. We cannot rely on tile punctuation or capitals, so set noOrder to true.
- r1 `a1-questions` (a1-questions-1 noOrder; body[0]): Fala o senhor inglês? is grammatical, if formal. Set noOrder to true. Body now says 'don't need to swap'.
- r1 `a1-contractions-de-em` (body[2] last sentence): The old test was false (dou flores). Merged with teacher-2 #12: no/do go before a noun, não before a verb, and dou is a verb.
- r1 `a1-contractions-de-em` (a1-contractions-de-em-3 noOrder): Moro num pequeno apartamento is correct and natural.
- r1 `a1-contractions-a-por` (a1-contractions-a-por-2, -3, -7 noOrder): Amanhã vou à praia, Às nove começa a aula and Vou a Lisboa amanhã are all correct. Set noOrder to true.
- r1 `a1-negation` (a1-negation-4 noOrder): Same fix as teacher-1 #2.
- r1 `a1-negation` (a1-negation-6 noOrder): Same fix as teacher-1 #2.
- r1 `a1-contractions-a-por` (a1-contractions-a-por-2 noOrder): Same fix as teacher-1 #12.
- r1 `a1-contractions-a-por` (a1-contractions-a-por-7 noOrder): Same fix as teacher-1 #12.
- r1 `a1-negation` (a1-negation-2 noOrder): Não sou inglesa, não uses the same words and is very natural European Portuguese. Set noOrder to true.
- r2 `a1-negation` (body[2], memory tip): The tip contradicted body[1] and would make learners reject Não fumo nunca and Não está ninguém em casa. The rule is now based on what stands before the verb. Merged with teacher-2 #1.
- r2 `a1-questions` (body[1], subject position): In European Portuguese a bare question word requires verb-subject order. Onde a Ana mora? is now labelled Brazilian.
- r3 `a1-contractions-de-em` (examples -2, -6, -7 noOrder): Na mesa está o livro, Nas malas estão os livros and No centro não moro are all correct. noOrder set to true.
- r1 `a1-possessives` (body[0], last sentences): Correct: vosso is the everyday possessive for vocês in Portugal, and the old text described Brazil. Merged with teacher-2 #1 and kept the note that vosso is rare in Brazil.
- r1 `a1-possessives` (example a1-possessives-5, noOrder): A minha mala é azul. is correct with the same words, so by the builder's rule noOrder must be true. We cannot rely on punctuation staying on the tiles.
- r1 `a1-possessives` (example a1-possessives-2, noOrder): A casa pequena é minha. is correct, so noOrder is now true.
- r1 `a1-possessives` (example a1-possessives-6, noOrder): Está a sua filha em casa? is a natural European Portuguese question with the same words, so noOrder must be true.
- r1 `a1-ter` (example a1-ter-1, noOrder): Eu tenho uma irmã e um irmão. is also correct, so noOrder is now true.
- r1 `a1-ter` (example a1-ter-2, noOrder): O Pedro tem um novo carro. is grammatical, so noOrder is now true.
- r1 `a1-ir` (example a1-ir-5 distractors): ir de pé is a real expression (travel standing), so it is not wrong. ao pé is ungrammatical here and a real learner confusion.
- r1 `a1-ir` (body[1]): The 'come back' rule contradicted a1-ir-4 and a1-ir-5. Adopted the 'stay or spend time' rule and lightly rephrased it, merged with teacher-1 #10.
- r2 `a1-possessives` (body[2]): 'Always' was false because of de ele + infinitive. The rule is now limited to the possessive meaning, using teacher-2's wording.
- r2 `a1-possessives` (example a1-possessives-1 noOrder): 'Em Lisboa mora o meu irmão' is a correct second order, so noOrder is now true. We cannot rely on the case of the tiles to exclude it.
- r2 `a1-demonstratives` (example a1-demonstratives-3 noOrder): noOrder is now true and the sentence is kept. The proposed replacement also allows a fronted order: 'Perto da Sofia mora aquela rapariga'.
- r2 `a1-ter` (example a1-ter-3 noOrder): 'No Algarve nós temos uma casa' is a natural second order, so noOrder is now true.
- r3 `a1-possessives` (example a1-possessives-3, noOrder): As tuas chaves estão onde? is normal colloquial European Portuguese, so another order is correct. The app's handling of capitals and punctuation is not a builder fact, so noOrder is set to true. The question stays, because it is …
- r3 `a1-possessives` (example a1-possessives-7, distractors): A bicicleta dela is grammatical, and nothing guarantees the translation is visible, so it is replaced. Used teacher 2's set, because a seu bicicleta tests agreement with the owner, which is the real trap. The body now explains …
- r3 `a1-ir` (body[3]): The old rule was false: em is normal after ir for the vehicle (vou no comboio das oito), and body[2] uses it itself. Only em for the destination is Brazilian.
- r6 `a1-demonstratives` (example a1-demonstratives-7 distractors; body[3]): Agreed. 'aquilo que tens na mão' is defensible as the neutral relative, so it is not a safe wrong choice. I replaced it with 'este', which is clearly ungrammatical here. I also changed body[3] so it rules out este next to esse; …
- r6 `a1-demonstratives` (body[0], last two sentences): Agreed. Using esse/isso for things near the speaker is Brazilian. The European three-way system must be the norm and fit examples 1, 2, 4 and 7. Teacher's text used as proposed.
- r7 `a1-demonstratives` (example a1-demonstratives-4 distractors): Agreed: O que é este/esta? can be defended when a noun is understood, and body[0] teaches that use. estes and estas are ruled out by agreement with é. Two distractors is within the 2-4 range.
- r1 `a1-irregular-1` (body[1]): 'I come from Lisbon' reads as origin, which is Sou de Lisboa. Retranslated as 'I'm coming from Lisbon' and added the ser contrast.
- r1 `a1-irregular-2` (body[0]): The o in podemos is unstressed /u/. Merged with teacher-2 #4 wording, including posso /ˈpɔsu/.
- r1 `a1-irregular-2` (body[2]): Rule was false (pôs; the tilde forms). Rephrased as 'Of the forms in this lesson' because the infinitive is not a present form. Kept the pôs note.
- r1 `a1-estar-a` (body[1]): 'O que fazes? Leio o jornal.' is unnatural for 'now'. Merged with teacher-2 #7: ir in the simple present, state verbs, and the natural estar a exchange.
- r1 `a1-estar-a` (example a1-estar-a-2 noOrder): 'Nós estamos em casa a jantar' is correct and natural; noOrder set to true.
- r1 `a1-estar-a` (example a1-estar-a-5 noOrder): 'Os miúdos estão no jardim a brincar' is correct and natural; noOrder set to true.
- r1 `a1-ir-infinitive` (body[0]): 'Nothing goes between them' is false (Vamos todos jantar, Vou-te ligar); the real rule is no preposition.
- r1 `a1-ir-infinitive` (example a1-ir-infinitive-1 noOrder): 'Eu vou com a Inês jantar' is natural spoken European Portuguese; noOrder set to true.
- r2 `a1-estar-a` (body[1], verbs of state): The rule was wrong: estar a gostar is everyday standard European Portuguese. Merged with teacher-2 #4. Ter is limited to 'have, own', conhecer is added, and gostar is shown in both uses.
- r1 `a1-gostar-de` (body[2], last sentence): The rule 'de goes only with gostar' is false (precisar de, ter medo de). Merged with teacher-2 #2 as 'of these four verbs, only gostar takes de'.
- r1 `a1-gostar-de` (a1-gostar-de-1 noOrder): 'Do Porto gosto muito.' is a natural topicalised order, so noOrder is now true.
- r1 `a1-ha` (a1-ha-6 noOrder): 'Na praça está a farmácia.' is grammatical in a description, so noOrder is now true.
- r1 `a1-numbers` (a1-numbers-3 and a1-numbers-7 noOrder): A fronted place with the subject after the verb is correct in both, so noOrder is now true.
- r1 `a1-time` (a1-time-3, a1-time-4, a1-time-7 noOrder): Fronting the time phrase is very natural, so noOrder is now true. a1-time-1 and a1-time-6 stay false.
- r3 `a1-gostar-de` (summary + body[0]): Correct: 'gosto do café' means a particular coffee, and the lesson never said when a common noun takes an article. The summary now models do/da with Porto and Rita, which always take the article, and shows the general case 'gosto …
- r3 `a1-gostar-de` (summary): Same problem as teacher-1 #1. The model pair is taken from this proposal (gosto do Porto, gosto da Rita), and a short no-article example (gosto de café) is added. Graded as blocking: the old summary taught a wrong model for 'I …
- r1 `a1-days-dates` (pattern[2]): In Portugal the first of the month is normally a cardinal (1 de maio, said um de maio). Primeiro is the Brazilian norm, and o primeiro de maio reads as the holiday.
- r1 `a1-days-dates` (body[1]): Rule reversed to fit European usage. The wording is slightly softened: the plain number is the usual form, primeiro is also heard and is the Brazilian norm.
- r1 `a1-days-dates` (example a1-days-dates-6): The example rested on the primeiro rule. The new one also practises no dia, which the lesson teaches but never practised.
- r1 `a1-days-dates` (example a1-days-dates-4 distractors): Em 12 de março is accepted standard usage, so it was a second correct answer. No 12 is a useful near-miss for no dia 12.
- r1 `a1-reflexive` (example a1-reflexive-1 noOrder): Sou do Porto e chamo-me Pedro is an equally correct order, so noOrder is set to true.
- r1 `a1-reflexive` (example a1-reflexive-5 noOrder): Ao lado da janela eles sentam-se is also grammatical (a fronted phrase does not cause proclisis), so noOrder is set to true.
- r1 `a1-conjunctions` (example a1-conjunctions-6 noOrder): Estou cansado, vou então para casa is also acceptable, so noOrder is set to true.
- r2 `a1-days-dates` (example a1-days-dates-3 text and translation; body[2]): Correct: sempre after the verb can mean 'after all', so the distractor No sábado gave a second right answer. Costumar marks the habit, so No sábado now clashes. The body is rewritten to match and includes teacher 2's clash …
- r2 `a1-days-dates` (example a1-days-dates-3 text, translation, cloze): Same fix as teacher-1 #1. No comma after Ao sábado, to match No sábado vou a Sintra and Ao sábado levantamo-nos tarde elsewhere.
- r2 `a1-days-dates` (body[2], third sentence): Kept the sentence explaining why costumar needs ao sábado. Dropped the warning about sempre as 'after all': the example no longer uses sempre, and at A1 it adds load without need.
- r2 `a1-reflexive` (example a1-reflexive-7 noOrder): Do nome não me lembro is a natural topicalised order in European Portuguese, so noOrder is now true.
- r1 `a2-direct-pronouns` (body[1]): An -ir infinitive does not always go without an accent: verbs in -uir/-air take an acute (incluí-lo). Added pô-lo and named both accents.
- r1 `a2-direct-pronouns` (example a2-direct-pronouns-3 noOrder): The reversed sentence order is natural, so noOrder is now true.
- r1 `a2-indirect-pronouns` (example a2-indirect-pronouns-6 noOrder): Took the alternative: kept the text and set noOrder true, as with the other 'X? ...' examples.
- r1 `a2-indirect-pronouns` (example a2-indirect-pronouns-1 noOrder): The reversed sentence order is natural, so noOrder is now true.
- r1 `a2-prepositional-pronouns` (body[0]): 'de eles' must contract to deles. Replaced with 'por eles'.
- r1 `a2-prepositional-pronouns` (body[2]): 'para eu' + infinitive is correct. Merged with the teacher-2 #14 wording.
- r1 `a2-prepositional-pronouns` (summary, pattern[0], body[0]): si for polite you is the European norm. Used teacher-1's summary and teacher-2's pattern line, and added an example.
- r1 `a2-direct-pronouns` (example a2-direct-pronouns-3): Kept the two-sentence text and set noOrder true.
- r2 `a2-clitic-placement` (example a2-clitic-placement-3): Took the second option. Quem te ensina português? has only one valid word order, so the ordering exercise stays useful. New id a2-clitic-placement-8 in the same position.
- r2 `a2-direct-pronouns` (example a2-direct-pronouns-6 noOrder): Eu conheço-a da escola. A Inês? fits the tokens and is correct, so noOrder is now true.
- r2 `a2-indirect-pronouns` (example a2-indirect-pronouns-2 noOrder): The two sentences can swap and the result is still correct, so noOrder is now true.
- r2 `a2-clitic-placement` (example a2-clitic-placement-2 noOrder): Não o conheço. O Pedro? fits the tokens and is correct, so noOrder is now true.
- r3 `a2-indirect-pronouns` (example a2-indirect-pronouns-7, translation): Escrevo-lhe here is a decision or near future, not an action in progress (that would be estou a escrever-lhe).
- r3 `a2-indirect-pronouns` (example a2-indirect-pronouns-5, noOrder): Dou-lhe a ele o livro, não a ela is also correct; noOrder set to true.
- r3 `a2-clitic-placement` (example a2-clitic-placement-1, noOrder): Sou de Braga e chamo-me Beatriz is equally correct; noOrder set to true.
- r3 `a2-prepositional-pronouns` (example a2-prepositional-pronouns-1, noOrder): É para mim este presente? is natural European Portuguese; noOrder set to true.
- r3 `a2-prepositional-pronouns` (example a2-prepositional-pronouns-5, noOrder): Sem ela não vou is correct and natural; noOrder set to true.
- r3 `a2-prepositional-pronouns` (example a2-prepositional-pronouns-6, noOrder): Posso ir consigo, senhor Costa? is also correct; noOrder set to true.
- r3 `a2-prepositional-pronouns` (example a2-prepositional-pronouns-7, noOrder): Este café é para si, Dona Teresa is also correct; noOrder set to true.
- r4 `a2-direct-pronouns` (a2-direct-pronouns-1 noOrder): Espera-te o Tiago à porta is normal verb-subject order in European Portuguese, so set noOrder true. Teacher 2's claim that no exercise accepts a second order is overruled.
- r4 `a2-prepositional-pronouns` (a2-prepositional-pronouns-4 noOrder): Muito gosto de ti and De ti gosto muito are grammatical, so set noOrder true.
- r1 `a2-perfeito-irregular` (body[0], 'The eu form ends in -e or -i'): The rule is false for fiz, pus, vim and quis. Replaced with the stress on the stem, merged with teacher-2 #2; IPA kept only for tive and pude.
- r1 `a2-imperfeito` (example 3, noOrder): 'Era muito grande a casa dos meus avós' is natural European Portuguese with the same words. The builder rule requires noOrder true, and false could reject a correct answer.
- r1 `a2-participles` (body[0]): The old text implied that vindo is not a gerund, which is false. Teacher-1's wording is used, with an EP example (Tenho vindo cá muitas vezes).
- r3 `a2-participles` (example a2-participles-5, translation): I've been seeing Pedro suggests dating, which the Portuguese does not mean. I keep seeing Pedro at the café gives the repeated-sightings sense of tenho visto.
- r1 `a2-imperative-tu` (a2-imperative-tu-7 noOrder): Está o bebé a dormir is natural EP word order, so the same words build a second correct sentence. noOrder set to true.
- r1 `a2-imperative-polite` (a2-imperative-polite-2 distractors): Teachers in Portugal do use the presente as a classroom directive (abrem os livros), so abrem could be a second right answer. Replaced by abriu.
- r1 `a2-imperative-polite` (a2-imperative-polite-5 noOrder): Não se preocupe, tudo está bem. is correct. noOrder set to true.
- r1 `a2-imperative-tu` (a2-imperative-tu-2 noOrder): The same tokens build Abre a janela, Rita, por favor., which is correct. noOrder set to true.
- r1 `a2-imperative-polite` (a2-imperative-polite-8 noOrder): The same tokens build Por favor, sente-se, o médico já vem., which is correct. noOrder set to true.
- r2 `a2-condicional` (example a2-condicional-1 distractors): No teu lugar can also mean 'instead of you', so falei and falarei both give correct sentences. Falaste does not agree with eu.
- r2 `a2-condicional` (example a2-condicional-7 distractors): With the 'instead of you' reading, vou and fui are both possible. Vais, foste and ir are all wrong with eu.
- r2 `a2-condicional` (example a2-condicional-4 distractors): 'O Tiago disse que viriam à festa' is natural Portuguese, so viriam is a second correct answer. It was replaced with the non-finite vindo.
- r2 `a2-condicional` (example a2-condicional-5 distractors): 'A Inês disse que trariam o bolo' is grammatical, so trariam is a second correct answer. It was replaced with trazendo.
- r2 `a2-condicional` (body[3]): The old rule produced the wrong '*disse que telefonar-lhe-ia'. The teacher's text was kept and merged with teacher-2's 'short form far-, dir-, trar-'. The example now uses the lesson's own Tiago sentence.
- r3 `a2-polite-requests` (examples -1, -2, -4, -5, noOrder): Each has a natural second order, and body[1] even teaches Por favor at the start. We cannot rely on the check being punctuation-sensitive, so noOrder is now true. -3 has no natural alternative and stays false.
- r3 `a2-imperative-tu` (examples -1, -4, -5, -6, -8, noOrder): All have natural reorderings (Por favor, fala…; …, Pedro; Está frio lá fora, põe…; …, Tiago; Eu ajudo-te, não te preocupes). noOrder is now true. -3 stays false.
- r3 `a2-imperative-tu` (example a2-imperative-tu-7, distractors): Não falaste tão alto can be read as reassurance, so falaste goes. Falar is not used either: Não falar tão alto works as an infinitive instruction in Portugal. New set: fala | falares | falando.
- r3 `a2-imperative-polite` (examples -1, -2, -3, -7, noOrder): Natural alternatives exist (Desculpe, por favor, fale…; …, meninos; Por favor, diga-me…; A casa é sua, esteja…). noOrder is now true. -4 (the order of the steps carries meaning) and -6 stay false.
- r1 `a2-obligation` (example a2-obligation-3, distractors): Preciso falar contigo is accepted by reference grammars and common in Brazil, so it is a second correct answer. I used teacher-2's set (Preciso que, Preciso a, Preciso em); Preciso para works equally well.
- r1 `a2-obligation` (example a2-obligation-4, noOrder): O Rui precisa de um novo carro is correct and still fits the translation.
- r1 `a2-superlatives` (example a2-superlatives-1, noOrder): The prenominal form a mais bonita vila de Portugal is grammatical.
- r1 `a2-superlatives` (example a2-superlatives-6, noOrder): O restaurante melhor da cidade is marked but grammatical, and the body itself says 'usually'. It must not be graded wrong.
- r1 `a2-por-para` (body[2], last two sentences): 'To' is often a in European Portuguese. Merged with teacher-2 #11: in order to, meant for, heading for, due by.
- r2 `a2-obligation` (example a2-obligation-7 noOrder): 'À noite tu não deves beber café' and 'Tu à noite não deves beber café' are natural, so the ordering task would reject correct answers. Set noOrder true.
- r2 `a2-superlatives` (example a2-superlatives-2 noOrder): 'O mais alto da turma é o Rui' is natural and uses the same words. Set noOrder true.
- r2 `a2-por-para` (examples a2-por-para-1, -2, -6, -7 noOrder): Fronted adverbials are natural: 'Às seis vou para casa', 'Para ler preciso de óculos', 'Por causa da chuva ficámos em casa', 'Duas vezes por semana vou ao ginásio'. Set noOrder true.
- r3 `a2-obligation` (a2-obligation-5 noOrder): A Ana deve estar no comboio, não atende is natural, uses the same words and has the same meaning.
- r3 `a2-comparatives` (a2-comparatives-6 noOrder): É melhor este bolo do que o outro is natural European Portuguese when choosing between two things.
- r3 `a2-superlatives` (a2-superlatives-3, -4, -5 noOrder): Verb before subject with an evaluative adjective is natural in all three, so each has a second correct order.
- r3 `a2-por-para` (a2-por-para-3, -4 noOrder): É para ti este presente and É para sexta-feira o relatório are both natural with the same meaning.
- r3 `a2-por-para` (a2-por-para-5 noOrder): Entrou o gato pela janela, with the verb before the subject (normal with entrar), is grammatical with the same words and meaning, so noOrder is now true.
- r4 `a2-por-para` (body[0], last sentences): The absolute rule was false and invites 'para mim ler', which is non-standard in Portugal. Merged with teacher-2 #5. The rule is taught with eu, and the personal infinitive after tu (para tu leres) is only flagged for later, to …
- r4 `a2-comparatives` (examples -1, -5, -7 noOrder): Swapping the two compared nouns gives grammatical sentences ('A tua casa é mais pequena do que a minha'). Emphatic orders such as 'Mais pequena do que a tua é a minha casa' are also possible, so noOrder is set to true and the …
- r5 `a2-obligation` (a2-obligation-6 noOrder): É preciso não trazer nada is a grammatical reordering of the same words, so noOrder must be true.
- r5 `a2-obligation` (a2-obligation-6 and a2-obligation-7 distractors): Não deves trazer nada and Tu não tens de beber café à noite are correct sentences. Nothing guarantees the translation is visible during the cloze, so deves and tens de become the ungrammatical tens in both examples.
- r1 `a2-time-expressions` (example a2-time-expressions-3, distractors): Agreed: durante março with the habitual present is a second correct answer. I used teacher 2's fix (desde o ano passado). It keeps durante as a real trap instead of the weak dentro de.
- r1 `a2-time-expressions` (example a2-time-expressions-3, text, translation, distractors): Durante o ano passado clashes with the present tense, so desde is now the only answer. The desde/durante contrast is kept.
- r1 `a2-time-expressions` (body[2]): Desde há cinco anos is normal European Portuguese, so 'never a number of years' was false. I merged this with teacher 2 #3: desde on its own needs a starting point; desde há is mentioned and the learner is told to use há.
- r1 `a2-a-gente` (example a2-a-gente-6, noOrder): A gente não sabe ainda a resposta is natural European Portuguese, so a second word order is correct.
- r1 `a2-a-gente` (example a2-a-gente-3, noOrder): Nós temos com o diretor uma reunião is a grammatical second order, so noOrder is set to true.
- r1 `a2-diminutives` (body[0]): The ending follows the final vowel, not the gender (o problema, o probleminha), so the rule was false. I also added that -zinho/-zinha is chosen by gender.
- r1 `a2-diminutives` (example a2-diminutives-6, noOrder): Espere um só minutinho, por favor is also correct, so noOrder is set to true.
- r2 `a2-time-expressions` (example a2-time-expressions-2, noOrder): A Ana há dois anos que estuda português is fully idiomatic European Portuguese with the same words, so the word-order exercise would mark a correct answer wrong. Set noOrder to true.
- r3 `a2-a-gente` (example a2-a-gente-4, distractors): 'A gente gosta muito da sua rua' is fully grammatical (your/his/her street), so it is a second correct answer. 'nosso, nosso, nossas' are agreement errors with rua and test the same point.
- r5 `a2-time-expressions` (example a2-time-expressions-6): With tem de (presente), há + time = 'for' gives a defensible reading. The imperative pague rules out há and desde. Daqui a is not added because it would also be correct.
- r1 `a2-relatives` (a2-relatives-5 distractors): 'Não percebi quem disseste' is acceptable spoken EP, so quem cannot be a wrong choice. The new choices are que and o qual. o qual needs a noun before it, so it is clearly wrong here.
- r1 `a2-relatives` (a2-relatives-5 noOrder): 'Não percebi que o disseste' uses the same words and is correct EP, so noOrder is now true.
- r1 `a2-relatives` (a2-relatives-6 noOrder): 'Chegou o comboio atrasado, o que é normal' is the same words and is natural EP, with the verb before the subject. noOrder is now true.
- r1 `a2-saber-conhecer` (body[1]): The old claim was false: consiga and the other subjunctive forms have i. The rule is now limited to the present indicative. It is merged with teacher-2 #2, using 'vowel' because the change is heard as well as written.
- r1 `a2-saber-conhecer` (a2-saber-conhecer-6 distractors): 'Posso nadar, mas hoje não posso' can be defended as correct (allowed in general, not today). The new choices are Conheço and Sabo. Sabo is a real learner error, and Consigo is not used because it would also be correct.
- r1 `a2-saber-conhecer` (a2-saber-conhecer-6 noOrder): 'Hoje não posso, mas sei nadar' is the same words and is correct, so noOrder is now true.
- r1 `a2-ficar` (a2-ficar-4, a2-ficar-5, a2-ficar-6 noOrder): Each sentence has a correct alternative order with the same words: 'Pode ficar com o troco, obrigado', 'Fica-te muito bem esse casaco' and 'Fiquei muito contente quando ouvi a notícia'. noOrder is now true for all three.
- r1 `a2-se-impersonal` (example a2-se-impersonal-1 distractors): Fala-me and fala-te make valid sentences, so they must go. Se fala is not used: 'Aqui se fala português' is possible in emphatic or written EP. Used teacher-2's set: falam-se | falas-te | falo-me. Examples 3-5 already test se …
- r1 `a2-adverbs` (example a2-adverbs-2 distractors): 'Resolvi o problema fácil' is a correct sentence. New wrong choices: fácilmente | facilamente.
- r1 `a2-adverbs` (example a2-adverbs-4, body[2]): With a noun after the gap, 'falas muito bom português' is acceptable. Moving português in front removes the second answer. noOrder stays true because 'Falas muito bem português' is also correct.
- r1 `a2-answers` (examples a2-answers-1 to -6 noOrder): The two turns can be swapped and still give correct Portuguese, so noOrder is set to true for examples 1-6.
- r2 `a2-se-impersonal` (body[1], sentence on when the verb is singular): The rule is false: in Estas casas vendem-se depressa the noun comes before the verb and the verb is plural. I added that example and reworded the rule as: no such noun at all means a singular verb. The teacher's wording (nothing …
- r2 `a2-se-impersonal` (body[2], quick test): Subjects are usually dropped, so Levanta-se às sete would fail the old test. The eu-form test gives the right answer.
- r3 `a2-answers` (a2-answers-7 noOrder): Other orders are also correct: Às dez o comboio sai, não é? and Às dez sai o comboio, não é? are plain EP, and O comboio não sai às dez, é? is colloquial EP. So noOrder must be true.
- r3 `a2-se-impersonal` (a2-se-impersonal-2 noOrder): Tile rendering is not guaranteed. Como se diz em português "fork"? and Em português, como se diz "fork"? are natural, so noOrder is true.
- r3 `a2-se-impersonal` (a2-se-impersonal-7 noOrder): Às sete o Pedro levanta-se is correct EP with the clitic after the verb, so noOrder is true.
- r3 `a2-se-impersonal` (a2-se-impersonal-4 noOrder): Perto da praia alugam-se quartos is a fully natural second order.
- r4 `a2-adverbs` (body[2], last two sentences): Recommending Estás bem? (tu) for people you don't know well teaches the wrong form of address. Kept the point that Está boa? / Estás boa? is a normal greeting. Did not tie the 'hot' meaning to ser in general, since Ela é boa …
- r4 `a2-adverbs` (body[2], last sentence): Same address error as teacher-1 #3. Added Está bem? / Como está? for people you don't know well. Did not add 'with a woman you don't know well, use bem', because it wrongly suggests that Está boa? as a greeting is risky.
- r1 `b1-conjuntivo-forms` (body[0], last sentence): Espero que eu chegue has the same subject in both clauses, which the next lesson calls wrong. É preciso is impersonal, so the new examples are correct, and they avoid the chegue spelling change before body[1] explains it.
- r1 `b1-conjuntivo-forms` (pattern[2], body[1]): Adding endings to vá and dê gives the wrong forms vámos and dêm. The full forms and the AO90 spelling deem are added. The body wording is made a little clearer: 'need care in' instead of 'also change in'.
- r1 `b1-conjuntivo-forms` (example b1-conjuntivo-forms-4, noOrder): Teacher 1's preamble point. If tiles lose case and punctuation, 'Espero que no comboio das oito haja lugares' is also correct. Setting noOrder true is the safe choice.
- r1 `b1-conjuntivo-forms` (example b1-conjuntivo-forms-5, noOrder): Same reasoning as the preamble point: 'Com os alunos é preciso que sejas paciente' is also correct.
- r1 `b1-conjuntivo-wishes` (body[1]): 'Never' is false for deixar, where the object plus infinitive is the everyday form. The Oxalá sentences are kept.
- r1 `b1-conjuntivo-wishes` (body[1], body[0]): Same fix. The deixar note goes only in body[1], following teacher 1's wording, so it is not repeated in body[0].
- r1 `b1-conjuntivo-wishes` (example b1-conjuntivo-wishes-6, noOrder): If case is dropped, 'À noite os meus pais não querem que eu saia' is also correct, so noOrder is set to true.
- r1 `b1-conjuntivo-wishes` (example b1-conjuntivo-wishes-7, noOrder): Teacher 1's preamble point. 'Oxalá no fim de semana faça sol!' is also correct, so noOrder is set to true.
- r1 `b1-conjuntivo-doubt` (example b1-conjuntivo-doubt-6, noOrder): 'Não acho que sair seja boa ideia agora' uses the same tiles and is correct.
- r1 `b1-conjuntivo-impersonal` (example b1-conjuntivo-impersonal-7, noOrder): If case is dropped, 'Antes de um exame é importante dormir bem' is also correct, so noOrder is set to true.
- r2 `b1-conjuntivo-doubt` (body[0]): The text as written leads to *Lamento de não poder ir. Lamentar takes the infinitive directly.
- r2 `b1-conjuntivo-doubt` (examples b1-conjuntivo-doubt-1 noOrder): Tenho pena que possas não vir à festa is grammatical, so noOrder must be true. b1-conjuntivo-doubt-4 remains as the word-order item.
- r2 `b1-conjuntivo-impersonal` (examples b1-conjuntivo-impersonal-4 noOrder): Chegar is unaccusative, so É possível que chegue o voo atrasado is correct and the same words allow other orders.
- r2 `b1-conjuntivo-impersonal` (examples b1-conjuntivo-impersonal-6 noOrder): É verdade que em Braga vive o Miguel is marked but correct European Portuguese, so the exercise would reject a valid answer.
- r1 `b1-conjuntivo-conjunctions` (summary; body[0] first sentence): The tense of the conjuntivo follows the main verb, so the 'always presente' rule was false. The proposed summary was over 300 characters, so it was shortened to two sentences (250 characters). It keeps the corrected rule and the …
- r1 `b1-conjuntivo-conjunctions` (body[1]): Embora and caso keep the conjuntivo with one subject, and example 3 contradicted the old rule. Merged with teacher-2 #3, keeping the apesar de + infinitive alternative.
- r1 `b1-conjuntivo-conjunctions` (example 8 distractors): Depois que + futuro do conjuntivo (jantar) is grammatical, which made it a second correct answer. Replaced with Depois a | Depois | Depois da.
- r1 `b1-futuro-conjuntivo` (example 6 text): 'em nossa casa' is the Brazilian pattern. Changed to the European 'na nossa casa'; the translation is unchanged.
- r1 `b1-imperfeito-conjuntivo` (example 4 noOrder): 'Era importante que estivessem todos a horas.' is correct with the same words and the same first and last tokens.
- r1 `b1-conjuntivo-conjunctions` (summary): Same issue as teacher-1 #1. A shortened wording is used to respect the 300-character limit.
- r1 `b1-conjuntivo-conjunctions` (body[0] first sentence): Same false 'always presente' rule. Teacher 2's wording is used, with 'as in this lesson' from teacher 1.
- r1 `b1-imperfeito-conjuntivo` (example 6 noOrder): 'Os meus pais queriam que eu não saísse sozinho.' is grammatical with the same words and the same first and last tokens, so it would be marked wrong.
- r2 `b1-imperfeito-conjuntivo` (example 7 distractors): After a pretérito perfeito, para que nós percebamos is acceptable when the purpose still lies ahead, so it is a second correct answer. Replaced it with percebíamos.
- r2 `b1-conjuntivo-conjunctions, b1-futuro-conjuntivo` (noOrder, examples listed): The build rule counts words, so we cannot rely on tiles keeping punctuation. Set noOrder true on every example with a correct alternative order. These are conjunctions 1-6 and 8 and futuro 2, 3 and 5-8.
- r2 `b1-conjuntivo-conjunctions` (examples 1-6, 8 noOrder): These sentences have correct alternative orders, so noOrder is now true. This is the same fix as teacher-1 #13.
- r2 `b1-futuro-conjuntivo` (examples 2, 3, 5-8 noOrder): These sentences have correct alternative orders, including pode entrar já / já pode entrar in example 5, so noOrder is now true.
- r2 `b1-imperfeito-conjuntivo` (example 7 distractors, body[2]): Same fix as teacher-1 #8 and #9: percebamos was replaced with percebíamos, 'usually' added, and the exception named.
- r3 `b1-conjuntivo-relative` (example b1-conjuntivo-relative-5, noOrder): 'Nas mudanças, a Inês precisa de alguém que a ajude' uses the same words and is correct. Applied the same standard as teacher-1 #8 and teacher-2 #4, so noOrder is now true.
- r3 `b1-imperfeito-conjuntivo` (example b1-imperfeito-conjuntivo-3, noOrder): 'O chefe fala como se fosse o Tiago' is a correct reordering of the same words, so noOrder is now true.
- r3 `b1-imperfeito-conjuntivo` (example b1-imperfeito-conjuntivo-1, noOrder): 'Queria que viesses connosco jantar' is natural EP, and we cannot assume punctuation stays on the tiles, so noOrder is now true. The text is kept rather than replaced.
- r4 `b1-futuro-conjuntivo-7` (distractors): Se foste ao Porto, visita a Ribeira is defensible for someone already on the trip, so it is not clearly wrong. Replaced with vás (se + presente do conjuntivo), which is clearly wrong in European Portuguese and is a typical …
- r7 `b1-conjuntivo-conjunctions` (body[2], parenthesis): Agreed that 'always wrong' is false and antes que is not limited to set phrases. The proposed 'always use the infinitive' contradicts the teacher's own point, so the new text says same-subject para que occurs mainly in formal …
- r1 `b1-conditions` (summary): The summary contradicted example 6 and body[0]. The proposed text was over 300 characters, so I shortened it to two sentences that keep all three cases (265 chars).
- r1 `b1-conditions` (examples 2, 4, 5, 6 noOrder): We cannot rely on the tiles keeping capitals and punctuation, and the se-clause can follow the main clause. Set to noOrder true.
- r1 `b1-conditions` (b1-conditions-7 noOrder): Não sei se vem o Pedro ao jantar is correct European Portuguese. Set to noOrder true.
- r1 `b1-personal-infinitive` (body[2]): The old text listed gostar de and ter de as direct, and that allowed temos de sairmos. Fixed-preposition verbs are now separated from free prepositions.
- r1 `b1-personal-infinitive` (examples 2, 4, 6 noOrder): The fronted or moved clauses are correct. Set to noOrder true.
- r1 `b1-clitic-contractions` (b1-clitic-contractions-4 noOrder): Pedi à avó a receita is equally correct. Set to noOrder true.
- r1 `b1-clitic-contractions` (examples 1, 3, 6 noOrder): The sentence swap, the object swap and the clause swap all give correct sentences. Set to noOrder true.
- r1 `b1-clitic-contractions` (b1-clitic-contractions-5 noOrder): Same reasoning as example 1: Podes dar-lhos? O Tiago precisa dos bilhetes. is correct. Set to noOrder true.
- r1 `b1-mesoclisis` (examples 2, 3, 5, 6, 7 noOrder): The fronted, swapped and moved orders are correct. Set to noOrder true.
- r2 `b1-conditions` (body[2], quick test): Correct, and it blocks: the test sends every condition to the conjuntivo and contradicts body[0], the summary and example 6. Merged with teacher-2 #1. T1's note that an indirect question can take the futuro is kept and extended …
- r1 `b1-clitic-placement-2` (example b1-clitic-placement-2-3, distractors; body[0]): Many speakers in Portugal accept enclisis with bare todos, so conhecem-na is not clearly wrong. Replaced the wrong choices with lhe conhecem and a conhece. Added one sentence to body[0]: you will hear the pronoun after the verb …
- r1 `b1-mais-que-perfeito` (examples -1, -3, -4, -5, noOrder): tinha já começado, não tínhamos ainda jantado, tinha já lido and já ela o tinha comprado are correct in European Portuguese, even with capitals and punctuation kept on the tiles. noOrder is now true for all four.
- r1 `b1-passive` (body[0]): Full names of well-known people normally take no article (escrito por José Saramago). The old sentence was false in exactly the register this passive belongs to.
- r1 `b1-clitic-placement-2` (example b1-clitic-placement-2-6, noOrder): O Pedro está outra vez a ligar-te. is correct with the same tiles.
- r1 `b1-clitic-placement-2` (example b1-clitic-placement-2-3, distractors): The problem is real. I used teacher-1's lhe conhecem instead of conhecem-a, which still shows the disputed enclitic position and mixes it with a form error.
- r1 `b1-mais-que-perfeito` (example -1, noOrder): já o filme tinha começado and o filme tinha já começado are both correct. noOrder is now true.
- r1 `b1-mais-que-perfeito` (example -3, noOrder): não tínhamos ainda jantado is correct. noOrder is now true.
- r1 `b1-mais-que-perfeito` (example -4, noOrder): tinha já lido is correct in European Portuguese. noOrder is now true.
- r1 `b1-mais-que-perfeito` (example -5, noOrder): mas já ela o tinha comprado is correct. noOrder is now true.
- r2 `b1-clitic-placement-2, b1-mais-que-perfeito, b1-passive, b1-double-participles` (noOrder of examples -1 (clitic), -2 (mais-que-perfeito), -2 and -4 (passive), -3, -7 and -8 (double participles)): A fronted adverbial gives a second correct order with the same words. The build cannot accept alternative orders and we cannot assume the tiles keep capitals and punctuation, so these examples are now noOrder true.
- r2 `b1-mais-que-perfeito` (example b1-mais-que-perfeito-7, noOrder): O comboio já partiu, temos por isso de apanhar o próximo is also correct, so noOrder is now true.
- r2 `b1-double-participles` (example b1-double-participles-4, noOrder): Estavam as luzes da sala acesas and As luzes da sala estavam acesas quando chegámos are also correct, so noOrder is now true.
- r2 `b1-passive` (example b1-passive-6, noOrder): A carta foi ontem enviada, mas ainda não chegou is natural European Portuguese, and Ontem a carta foi enviada is also possible, so noOrder is now true.
- r3 `b1-passive` (example b1-passive-1, word order): A second order with the same words is correct (Este livro de Coimbra foi escrito por uma professora). The new text would still allow a verb-first order if tiles ignore capitals, so the text is kept and noOrder is set to true.
- r3 `b1-passive, b1-double-participles` (examples b1-passive-3 and b1-double-participles-1, word order): The builder facts do not say whether tiles are case-sensitive, and verb-subject order is normal in European Portuguese. noOrder is set to true in both examples.
- r3 `b1-passive` (example b1-passive-1, noOrder): A second correct order exists, so noOrder is set to true.
- r3 `b1-double-participles` (example b1-double-participles-1, noOrder): Tua can move (pela tua direção), and verb-first order is also possible. noOrder is set to true and the text is kept.
- r3 `b1-double-participles` (example b1-double-participles-3, distractors): The resultative reading tinha acesa a lareira is marked but grammatical. Tinha acendida tests the lesson's point that the participle does not agree after ter.
- r1 `b1-relatives-2` (summary + body[0]): Por and sem are not longer prepositions. The real split is a, de, em, com versus the rest, and a razão/o motivo por que is standard European Portuguese. I also added from teacher-2 #5 that o qual is correct after the short …
- r1 `b1-haver-de` (body[2]): 'Open future with no fixed date' is a false rule: Amanhã hei de falar com ele is normal European Portuguese. 'Lifelong dream' misdescribes the effect, which is emphatic determination. I added the presente-for-timetables point …
- r1 `b1-gerund` (b1-gerund-7 noOrder): Não faças barulho, está o bebé a dormir is natural European Portuguese, so the tiles have a second correct order. I set noOrder to true.
- r1 `b1-reported-speech` (body[2], first sentence): 'Keep normal statement order' is the English rule. In Portuguese, Perguntou onde morava o Pedro is correct and very natural, so the old rule marked correct Portuguese as wrong.
- r1 `b1-reported-speech` (b1-reported-speech-6 noOrder): With verb-subject order now taught, the tiles also give O polícia perguntou-me onde morava eu, which is grammatical European Portuguese. I set noOrder to true.
- r3 `b1-relatives-2` (example b1-relatives-2-5 text/translation): The floating todas allows a second correct order in a word-order exercise. Dropping todas makes the order unique and matches body[2].
- r4 `b1-relatives-2` (body[1]): The rule was false: cleft sentences (Foi o Pedro quem fez isto) are standard European Portuguese. Applied the corrected rule, reworded so it does not open with 'Without a preposition' twice in a row.
- r4 `b1-haver-de` (example b1-haver-de-2 distractors): Vais ver que hei de gostar is grammatical and natural, so it is a second correct answer. Replaced hei with havemos, which lacks de and is wrong. Há de was rejected as a replacement too, because it is grammatical with a null …
- r4 `b1-haver-de` (example b1-haver-de-2 noOrder): Hás de ver que vais gostar deste restaurante is fully natural and uses the same words, so noOrder is now true.
- r1 `b1-andar-ficar` (body[1], pronoun placement): The rule as written was false. Proclisis after não, nunca, já and after linking words is now stated, with examples.
- r1 `b1-andar-ficar` (body[2], estar a vs andar a): The old rule was false and would make learners avoid Estou a estudar alemão. The new text keeps the Estou a conduzir contrast.
- r1 `b1-connectors` (example 1): Muito could move to barato, giving a second correct order. Muito is removed and the translation adjusted.
- r1 `b1-connectors` (example 2 distractors): The no entanto, porém and contudo readings are coherent. Porque and pois reverse the cause, and embora + indicative is ungrammatical.
- r1 `b1-connectors` (example 6 distractors): 'Cheap. However, it includes lunch' is a valid reading. The replacements give a false result or rephrasing.
- r1 `b1-connectors` (example 7 distractors): Além disso is acceptable. Used T2's set (por isso instead of ou seja), because loose spoken ou seja could also pass.
- r1 `b1-qualquer-cada` (example 5 noOrder): Vou todos os dias ao ginásio de manhã is fully natural. noOrder set to true.
- r1 `b1-qualquer-cada` (example 3 noOrder): The alternative order is grammatical. noOrder set to true.
- r1 `b1-cause-concession` (body[1], infinitivo pessoal): The 'different subject' rule leads to *apesar de estar cansados. Merged with T1 #7, keeping the spoken apesar dos ... note.
- r1 `b1-cause-concession` (example 3 noOrder): Vem connosco jantar amanhã is natural. noOrder set to true.
- r1 `b1-connectors` (example 3 distractors): Loose spoken ou seja can pass. Replaced it with embora (ungrammatical with the indicative) rather than porém, which only duplicates no entanto.
- r2 `b1-andar-ficar` (body[1], clitic rule): 'Other linking words' wrongly includes e and mas, which would produce *e se pôs a rir. The rule is now limited to subordinating words, with an e example and a main-clause example. Merged with teacher-1 #1.
- r3 `b1-qualquer-cada` (example b1-qualquer-cada-6, noOrder): The tile case handling is not guaranteed. As irmãs da Rita vivem ambas em Braga uses the same words and is correct, so noOrder is now true. It costs only an ordering exercise.
- r1 `b1-verb-prepositions` (summary): The summary wrongly said every preposition contracts, which example 2 (com o) contradicts. The proposed text was over 300 characters and four sentences, so it is cut to two sentences (271 characters): em, de and a contract, com …
- r1 `b1-verb-prepositions` (example b1-verb-prepositions-5, word order): Vou pensar nisso e digo-te depois is equally correct, so the word order exercise is set to no (noOrder true).
- r1 `b1-ser-estar-3` (example b1-ser-estar-3-6, distractors): A louça ficou a lavar is acceptable colloquial European Portuguese. Both teachers agree to replace it with em, and para is correctly avoided.
- r1 `b1-ser-estar-3` (examples b1-ser-estar-3-2 and b1-ser-estar-3-6, word order): Está para chegar o comboio and Ficou por lavar a louça are natural European Portuguese, and the body itself uses this order in Ficaram muitas perguntas por responder. Both are set to noOrder true.
- r1 `b1-comparison-2` (example b1-comparison-2-1, word order): Os preços cada vez estão mais altos is an acceptable split form, so the word order exercise is set to no.
- r1 `b1-comparison-2` (examples b1-comparison-2-3 and b1-comparison-2-6, word order): Por favor, liga-me o mais depressa possível and Havia mais de cem pessoas na festa are equally correct, so both are set to noOrder true.
- r1 `b1-formal-address` (example b1-formal-address-3, word order): Por este meio can move and the sentence stays correct, so the word order exercise is set to no.
- r1 `b1-formal-address` (body[1]): Factual error on agreement, which example 3 tests. Fixed with the teacher-2 #13 wording.
- r1 `b1-formal-address` (examples b1-formal-address-1, -4, -7, word order): Por favor, o senhor doutor pode assinar aqui?, Obrigado pela mensagem, caro João and Trata-me por tu, conhecemo-nos há anos! are all correct, so all three are set to noOrder true.
- r2 `b1-verb-prepositions` (body[1], first sentence): Correct: pelo is por + o, and a contracts only with aquele/aquela/aquilo. Merged with teacher-2 #1 so that por (pelo, pela) is named as a contracting preposition. The ele/ela sentence now has its own forms (dele, nela) before the …
- r2 `b1-ser-estar-3` (example b1-ser-estar-3-1, noOrder): Este bolo da festa é para a Sofia uses the same tokens and is correct, so noOrder is set to true.
- r3 `b1-formal-address` (body[2], last sentence): The old sentence seemed to call the correct Fiz isto por ti wrong. It now names Trata-me por ti.
- r3 `b1-verb-prepositions` (example b1-verb-prepositions-6, noOrder): Com isso não concordo nada is also correct, so the builder rule requires noOrder true, whatever the checker does with capital letters.
- r4 `b1-comparison-2` (example b1-comparison-2-5 noOrder): Choveu tanto que ficou a rua cheia de água is acceptable spoken European Portuguese and can be built from the same tiles, so noOrder must be true.
- r5 `b1-verb-prepositions` (body[2], sentences on na casa da / em casa de): Correct. In Portugal 'someone's home' is em casa de / a casa de without the article, and na casa / à casa means the building, usually described. The rule was reversed and leaned Brazilian. I merged this with teacher-2 #1 and …
- r5 `b1-verb-prepositions` (body[2], same sentences): Same correct finding as teacher-1 #1. Merged into one text using teacher-2's building examples (na casa de férias da Ana, à casa nova dos meus pais).

## Not applied, and why

- r4 `all` (lengths, contrast counts, focus, noOrder, adjudicator): I checked these and changed nothing. The a1-plural summary is 290 characters, within the limit. Each lesson has 1–2 contrast examples. Every focus occurs exactly once in its text, and the noOrder values are acceptable.
- r1 `a1-ser` (pattern[1], teacher-1 #11): The pattern lines are independent models, not one speaker; Lisboa and Porto cannot both be one person either. Professor next to inglesa usefully shows that sou serves both genders.
- r1 `a1-subject-pronouns, a1-address` (spelling check: time, adjudicator): False positive: this is the English 'all the time'. Both teachers agree.
- r2 `a1-adjectives` (a1-adjectives-7 distractor 'um amigo grande', teacher-2 #3): This is the lesson's contrast example, and its translation 'great friend' is part of the item. Telling great friend from big friend is exactly the point. 'uma amigo grande' would only test gender.
- r2 `a1-subject-pronouns` (spelling check body[1]: time, adjudicator): This is the English word 'time' in English prose, a false positive (both teachers agree).
- r2 `a1-address` (spelling check body[2]: time, adjudicator): This is the English 'all the time', a false positive.
- r2 `a1-ser` (spelling check summary and body[0]: time, adjudicator): This is the English 'the time and the day', a false positive.
- r3 `a1-subject-pronouns, a1-address, a1-ser` (spelling check (4 flags for 'time'), adjudicator): False positives: 'time' is the English word in the English prose ('all the time', 'the time'), not a Brazilian form. No change needed.
- r5 `a1-subject-pronouns` (body[1], spelling flag 'time', adjudicator): False positive: this is the English word time ('all the time'), not Brazilian time = equipa.
- r5 `a1-address` (body[2], spelling flag 'time', adjudicator): False positive: this is the English word time ('all the time').
- r5 `a1-ser` (summary and body[0], spelling flags 'time', adjudicator): False positives: this is the English word time ('gives the time').
- r6 `a1-subject-pronouns` (body[1] spelling flag 'time', adjudicator): False positive: this is the English word in 'all the time', as both teachers say.
- r6 `a1-address` (body[2] spelling flag 'time', adjudicator): False positive: this is the English word in 'all the time'.
- r6 `a1-ser` (summary and body[0] spelling flag 'time', adjudicator): False positive: this is the English word in 'gives the time'.
- r1 `a1-present-er-ir` (example a1-present-er-ir-4 translation, teacher-2 #10): Replaced by teacher-1 #8. A habit is the clearer use of the presente here.
- r1 `a1-present-ar` (spelling check: time, adjudicator): English word, not Portuguese; nothing to change. The new 'trabalhando' in body[1] is labelled Brazilian.
- r2 `a1-present-ar` (spelling-check flags (pattern[2], body[1], body[2]), adjudicator): False positives, as both teachers say: 'time' is the English word, and 'trabalhando' is labelled Brazilian in body[1].
- r3 `a1-ser-estar` (example a1-ser-estar-4, teacher-2 #1): Same diagnosis as teacher-1 #2, but Onde fica a estação? with ficam/fico/ficas still tests only person agreement, not the lesson's choice of verb. Teacher 1's sentence was used instead.
- r3 `a1-present-ar` (spelling check: 'time' in pattern[2], body[1], body[2], adjudicator): False positive: this is the English word in 'time word'. Both teachers agree.
- r3 `a1-present-ar` (spelling check: 'trabalhando' in body[1] and as a wrong choice in a1-present-ar-7, adjudicator): In body[1] it is explicitly labelled Brazilian. As a distractor it is ungrammatical in the gap in either variety, so it is a valid wrong choice. Both teachers agree.
- r4 `a1-present-ar` (spelling check: 'time' in pattern[2], body[1], body[2]; 'trabalhando' in body[1], adjudicator): False positives, as both teachers say. 'time' is the English word in 'time word', and 'estou trabalhando' is explicitly labelled as Brazilian, next to the European 'estou a trabalhar'.
- r1 `a1-questions` (spelling check: body[1]; a1-contractions-a-por summary and body[0], adjudicator): False positives. 'time' is the English word in 'tell the time' and 'What time is it?'. Both teachers agree.
- r2 `a1-questions` (body[1], spelling flag 'time', adjudicator): False positive: this is English 'What time is it?'.
- r2 `a1-contractions-a-por` (summary, spelling flag 'time', adjudicator): False positive: this is English 'to tell the time'.
- r2 `a1-contractions-a-por` (body[0], spelling flag 'time', adjudicator): False positive: this is English 'to tell the time'.
- r4 `a1-contractions-de-em` (whole lesson, teacher-1 #4): Teacher 2 found real problems in this lesson (#4, #5), and those are applied.
- r3 `a1-possessives` (teacher 2's remark that final punctuation fixes word order, adjudicator): We cannot rely on how the app tokenises the sentence. noOrder follows whether another order is correct Portuguese (see teacher-1 #1).
- r3 `a1-ir` (spelling check: body[1] time, body[2] ônibus and trem, adjudicator): False positives. 'time' is an English word in the English prose. Ônibus and trem are labelled Brazilian and are written in correct Brazilian spelling.
- r4 `a1-demonstratives` (whole lesson, teacher-2 #4): No point raised, so no change. The lesson still gets teacher-1 #1.
- r4 `a1-ter` (IPA in body[0] and a1-ter-5; distractors of a1-ter-7, teacher-2 #5): Confirmation only, nothing to change. I agree: tem /ˈtɐ̃j̃/, têm /ˈtɐ̃j̃ɐ̃j̃/, fome /ˈfɔmɨ/ and crianças /kɾiˈɐ̃sɐʃ/ are right for the standard, and adding tem/têm to a1-ter-7 would create hidden correct answers.
- r4 `a1-ir` (spelling flags and distractors, teacher-2 #6): Confirmation only, nothing to change. I agree that no distractor is a hidden correct answer: a casa and no autocarro are not offered, and ao pé needs de.
- r4 `a1-ir` (spelling check: body[1] time; body[2] ônibus, trem, adjudicator): False positives, as both teachers say. 'time' is the English word in the explanation. ônibus and trem are explicitly labelled Brazilian next to autocarro and comboio, so they are allowed in prose.
- r4 `all` (lengths, focus, distractors, contrast counts, IPA symbols, adjudicator): I checked these and found no further problems. Each focus occurs once, contrast counts are 1–2, the reading in a1-ter-5 uses only allowed symbols, and all fields are within the limits after the edits.
- r5 `a1-ir` (body[1], spelling flag 'time', adjudicator): False positive: it is the English word in 'to spend some time'. No change.
- r5 `a1-ir` (body[2], spelling flags 'ônibus' and 'trem', adjudicator): False positive: both words are explicitly labelled Brazilian and set against autocarro and comboio, and ônibus is the correct Brazilian spelling. No change.
- r6 `a1-ir` (spelling check: time, ônibus, trem, adjudicator): False positives: English 'time', and Brazilian words explicitly labelled as Brazilian. No change.
- r7 `a1-possessives` (example a1-possessives-7 distractors, teacher-2 #3): The builder does not guarantee the translation is shown. Without it, a bicicleta dela is a grammatical second answer. Kept the current set, as the teacher suggests for that case. body[2] already explains the dele/dela trap.
- r8 `a1-demonstratives` (spelling check, body[0], moça, adjudicator): False positive. The word is explicitly labelled as what Brazilians say. No change.
- r8 `a1-ir` (spelling check, body[1], time, adjudicator): False positive. This is the English word time in to spend some time. No change.
- r8 `a1-ir` (spelling check, body[2], ônibus and trem, adjudicator): False positive. Both words are explicitly labelled Brazilian and correctly spelt as Brazilian forms. No change.
- r1 `a1-irregular-2, a1-estar-a, a1-ir-infinitive` (spelling check flags, adjudicator): All four flags are false positives. 'time' is the English word, and 'trabalhando' is labelled Brazilian or regional in the prose.
- r2 `a1-irregular-2` (whole lesson, teacher-1 #5): The lesson does get one change, the saber/conhecer note from teacher-2 #3. I found nothing else wrong.
- r2 `a1-irregular-2, a1-estar-a, a1-ir-infinitive` (spelling-check flags, adjudicator): All false positives. 'time' is the English word, and 'trabalhando' is explicitly labelled as Brazilian and regional.
- r3 `a1-irregular-2` (spelling check: summary 'time', adjudicator): False positive: this is the English word in 'all the time'.
- r3 `a1-estar-a` (spelling check: body[1] 'trabalhando', adjudicator): Already labelled as Brazilian and regional, with estar a + infinitive given as the norm.
- r3 `a1-ir-infinitive` (spelling check: body[1], body[2] 'time', adjudicator): False positive: this is the English word in 'time word'.
- r1 `a1-numbers, a1-time` (spelling check flags, adjudicator): False positives: the dezesseis forms are labelled Brazilian or are deliberate wrong choices, and time is the English word.
- r2 `a1-numbers, a1-time` (spelling check flags, adjudicator): False positives. Dezesseis, dezessete and dezenove are labelled Brazilian in the prose or used as intended wrong choices. 'time' is the English word in the English explanation.
- r3 `a1-numbers` (spelling check: dezesseis, dezessete, dezenove, adjudicator): These are false positives, as both teachers say. In body[0] the forms are labelled as Brazilian, and in examples 2 and 6 they are deliberate wrong choices that really are wrong in European Portuguese.
- r3 `a1-time` (spelling check: time, adjudicator): False positive: 'time' is the English word in the English explanation.
- r3 `a1-numbers, a1-time, a1-ha` (IPA (teacher-2 note), adjudicator): Nothing to change. I checked the IPA: /dɨzɐˈsɐjʃ/, the reading of a1-numbers-2, /ˈɛ ˈumɐ i ˈmɐjɐ/, /a ˈumɐ/, /aʒ ˈduɐʃ/ and há /a/ versus the article /ɐ/ are all correct for Lisbon and use only allowed symbols.
- r4 `a1-ha, a1-numbers, a1-time` (spelling-check flags, adjudicator): Both teachers agree, and I confirm. 'time' is the English word in the English explanation. dezesseis, dezessete and dezenove are labelled as Brazilian in a1-numbers body[0]. As wrong choices in a1-numbers-2 and a1-numbers-6 they …
- r3 `a1-days-dates` (body[1] spelling check: Maio, Dezembro, adjudicator): False positives, as both teachers say. Holiday names (Primeiro de Maio, Primeiro de Dezembro) keep capitals under the 1990 agreement as Portugal applies it. All months used as months are lower case.
- r1 `a2-direct-pronouns, a2-indirect-pronouns` (-, teacher-2 #16): No change proposed.
- r1 `a2-prepositional-pronouns` (spelling check: conosco in body[1] and example 3, adjudicator): Labelled as Brazilian in the prose, and a correct wrong choice. No change.
- r2 `a2-prepositional-pronouns` (spelling check: conosco in body[1] and example -3, adjudicator): In body[1] conosco is labelled Brazilian. In example -3 it is a deliberately wrong choice, and it is wrong in European Portuguese. No change.
- r3 `a2-prepositional-pronouns` (spelling check, body[1] conosco, adjudicator): False positive: the prose explicitly labels conosco as the Brazilian spelling.
- r4 `a2-prepositional-pronouns` (body[1] spelling check: conosco, adjudicator): False positive. Conosco is explicitly labelled as the Brazilian spelling next to connosco, so no change.
- r5 `a2-prepositional-pronouns` (body[1] conosco (spelling check), adjudicator): False positive: conosco is explicitly labelled as the Brazilian spelling next to the European connosco. Both teachers agree.
- r1 `a2-perfeito-irregular` (example 3, word order, teacher-2 #4): 'O João nada disse' drops the tile não, so it is not the same words. No natural order of all five tiles exists other than the target, so noOrder stays false.
- r1 `a2-perfeito-regular` (spelling check: time in body[1], adjudicator): False positive: time is the English word.
- r1 `a2-perfeito-irregular` (spelling check: time in body[1], adjudicator): False positive: time is the English word (spent time there).
- r1 `a2-imperfeito` (spelling check: time in summary, body[1] and body[2]; lendo in body[1], adjudicator): Time is English. Lendo is explicitly labelled Brazilian and set against estava a ler.
- r1 `a2-perfeito-imperfeito` (spelling check: time in body[1], adjudicator): False positive: time words is English.
- r2 `a2-perfeito-regular, a2-perfeito-irregular, a2-imperfeito, a2-perfeito-imperfeito` (spelling check flags (time, lendo), adjudicator): These are false positives. Every 'time' is the English word in English prose. 'lendo' appears only in estava lendo, which is labelled as Brazilian and regional European usage.
- r1 `a2-perfeito-composto` (spelling check: body[1] 'time', example 1 'trabalhando', adjudicator): False positives. 'time' is the English word. trabalhando is only a wrong choice and is ungrammatical after ter in both varieties.
- r1 `a2-ja-ainda` (spelling check: body[0] 'time', adjudicator): False positive. 'time' is the English word.
- r1 `a2-futuro` (spelling check: body[2] 'time', adjudicator): False positive. 'time' is the English word.
- r2 `a2-perfeito-composto` (spelling check: body[1] 'time', example 1 'trabalhando', adjudicator): These are false positives. 'time' is English prose, and 'trabalhando' is a deliberate ungrammatical distractor, not taught as a form.
- r2 `a2-ja-ainda` (spelling check: body[0] 'time', adjudicator): False positive: 'all the time' is English prose.
- r2 `a2-futuro` (spelling check: body[2] 'time', adjudicator): False positive: 'all the time' is English prose.
- r3 `a2-perfeito-composto` (spelling check: body[1] time; example 1 wrong choice trabalhando, adjudicator): False positives. Time is the English word in English prose. Trabalhando is a deliberate wrong choice, and tenho trabalhando is ungrammatical, so it is correctly wrong.
- r3 `a2-ja-ainda` (spelling check: body[0] time, adjudicator): False positive: the English word time in the English prose.
- r3 `a2-futuro` (spelling check: body[2] time, adjudicator): False positive: the English word time in the English prose.
- r4 `a2-futuro` (example id a2-futuro-8, teacher-1 #2): Example ids must be kept, because progress data may depend on them. The gap in numbering is harmless.
- r4 `a2-perfeito-composto` (spelling check: body[1] 'time', adjudicator): False positive: this is the English word in 'time words'.
- r4 `a2-perfeito-composto` (spelling check: a2-perfeito-composto-1 distractor 'trabalhando', adjudicator): A deliberate wrong choice. 'Tenho trabalhando' is ungrammatical in both varieties, so it is a valid distractor.
- r4 `a2-ja-ainda` (spelling check: body[0] 'time', adjudicator): False positive: this is the English 'all the time'.
- r4 `a2-futuro` (spelling check: body[2] 'time', adjudicator): False positive: this is the English 'all the time'.
- r1 `a2-polite-requests` (body[2] spelling flag 'time', adjudicator): False positive: English word in 'a past time phrase'. Both teachers agree.
- r2 `a2-polite-requests` (example a2-polite-requests-5, teacher-2 #1): This fixes the same problem as teacher-1 #1, and that fix was applied. The past-tense podia is already practised in example 2, while podias was not practised anywhere.
- r2 `a2-polite-requests` (spelling check body[2] 'time', adjudicator): This is a false positive: 'time' is the English word in 'A past time phrase'. Both teachers agree, so nothing was changed.
- r2 `all` (teacher-1 note on word-order tiles, adjudicator): The tiles keep their punctuation and capitals, so none of the listed examples has a second correct order. All noOrder values were checked and none was changed.
- r3 `a2-polite-requests` (spelling check, body[2] 'time', adjudicator): False positive: 'time' is the English word in 'A past time phrase'. Both teachers agree, so no change.
- r3 `a2-condicional` (whole lesson, teacher-1 #3): Not a correction (no points). Teacher-2's points on this lesson are decided separately.
- r4 `a2-polite-requests` (body[2] spelling flag 'time', adjudicator): False positive. This is the English word in 'A past time phrase', not Brazilian time (team). Both teachers agree.
- r4 `a2-imperative-tu` (a2-imperative-tu-7 distractor 'falando', adjudicator): False positive. The gerund is a wrong choice that is ungrammatical as a command and is never taught as a norm. Both teachers agree.
- r5 `a2-polite-requests` (spelling check, body[2] 'time', adjudicator): False positive: this is the English word in 'a past time phrase'. Both teachers agree.
- r5 `a2-imperative-tu` (spelling check, a2-imperative-tu-7 distractor 'falando', adjudicator): False positive: the gerund is a deliberate wrong choice and is clearly wrong as a command. It is not taught as a norm.
- r1 `a2-comparatives` (whole lesson, teacher-2 #5): The examples are sound, but I applied the body additions from teacher-1 #6 and #7.
- r1 `a2-superlatives, a2-por-para` (spelling check flags, adjudicator): Both teachers agree these are false positives: óptimo is labelled as the pre-1990 spelling, and every 'time' is English.
- r2 `a2-obligation` (body[2] last sentence, teacher-2 #3): The same problem is fixed by teacher 1's clearer split. Glossing não deves as 'not allowed' blurs advice and prohibition.
- r2 `a2-superlatives` (body[1] óptimo (spelling check), adjudicator): False positive. Óptimo is cited on purpose as the pre-1990 spelling and labelled as such.
- r2 `a2-por-para` (summary, pattern[1], body[1], body[2] 'time' (spelling check), adjudicator): False positive. This is the English word time, not the Brazilian noun.
- r3 `a2-superlatives` (spelling check, body[1] óptimo, adjudicator): False positive. Óptimo is cited explicitly as the pre-1990 spelling, and ótimo is the taught form.
- r3 `a2-por-para` (spelling check, time in summary, pattern[1], body[0-2], adjudicator): False positive. These are the English word time in the explanations.
- r4 `a2-superlatives` (body[1] spelling flag 'óptimo', adjudicator): False positive: it is quoted deliberately and labelled as the pre-1990 spelling.
- r4 `a2-por-para` (summary, pattern[1], body[0-2] spelling flags 'time', adjudicator): False positive: this is the English word in the explanation, not Portuguese time.
- r4 `a2-obligation` (teacher-2 IPA note (body[0], a2-obligation-2 reading), adjudicator): No change needed: checked, the Lisbon IPA is correct (têm /ˈtɐ̃j̃ɐ̃j̃/, receção with open /ɛ/) and uses only allowed symbols.
- r4 `a2-obligation` (teacher-2 note on contrast distractors in -6 and -7, adjudicator): No change needed: these are contrast items, and 'deves' and 'tens de' are wrong against the translation, which is the contrast the items test.
- r5 `a2-superlatives` (body[1] óptimo (spelling check), adjudicator): False positive. Óptimo is cited only as the pre-1990 spelling, and ótimo is the form taught.
- r5 `a2-por-para` (summary, pattern[1], body[0-2] time (spelling check), adjudicator): False positive. Time is the English word in the explanation, not the Brazilian time.
- r6 `a2-superlatives` (body[1], spelling flag óptimo, adjudicator): False positive. Óptimo is quoted only as the older spelling, next to the correct ótimo, so no change is needed.
- r6 `a2-por-para` (summary, pattern[1], body[0-2], spelling flag time, adjudicator): False positive. Every flagged 'time' is the English word in the English explanation, not Brazilian time (team).
- r7 `a2-superlatives` (body[1], spelling flag óptimo, adjudicator): False positive: óptimo is explicitly named as the older spelling, and the lesson uses ótimo.
- r7 `a2-por-para` (summary, pattern[1], body[0]-[2], spelling flag time, adjudicator): False positive: every hit is the English word 'time' in the explanation. Portuguese time or fato does not occur.
- r8 `a2-superlatives` (body[1], óptimo (spelling check), adjudicator): False alarm, as both teachers say. Óptimo is cited only as the pre-1990 spelling, next to the current form ótimo.
- r8 `a2-por-para` (summary, pattern[1], body[0]-[2], time (spelling check), adjudicator): False alarm. This is the English word time in the English explanation, not Portuguese time or a gerund. Fato does not occur.
- r1 `a2-time-expressions` (spelling check, all nine flags (also a2-periphrases, a2-diminutives), adjudicator): All nine flags are the English word 'time' in the English prose. None is Portuguese. The new Brazilian gerund vivendo in a2-periphrases body[1] is labelled as Brazilian.
- r1 `a2-a-gente` (example a2-a-gente-4, focus, teacher-1 #11): Moving the gap to gosta would add a fourth verb-agreement gap (examples 2, 5 and 6 already test this). The sentence still shows nossa with a gente. Teacher 2's distractor change handles the concern.
- r2 `a2-time-expressions` (spelling check: time in summary, pattern[0-2], body[0-1]; also a2-periphrases summary/body[0] and a2-diminutives summary, adjudicator): False positives: every flagged 'time' is the English word in English prose, not the Brazilian 'time' (team). Both teachers agree.
- r3 `a2-time-expressions, a2-periphrases, a2-diminutives` (spelling-check flags (10), adjudicator): Both teachers agree, and the text confirms: every flag is the English word 'time' in the English explanation, not Brazilian 'time' (team). No change.
- r4 `a2-time-expressions, a2-periphrases, a2-diminutives` (spelling-check flags, adjudicator): All ten flags are the English word 'time' in English prose. They are false positives, so nothing changes.
- r5 `a2-time-expressions` (whole lesson, teacher-1 #5): Not agreed: teacher-2 #1 found a defensible second answer (há) in example 6, now fixed. Nothing else to change.
- r5 `a2-time-expressions` (spelling check, all 10 flags (also a2-periphrases and a2-diminutives), adjudicator): False positives: every flag is the English word 'time' in English prose, not Brazilian time ('team'). Both teachers agree.
- r6 `a2-time-expressions` (spelling check: summary, pattern[0-2], body[0-2], adjudicator): False positives. Each flag is the English word 'time' in the English prose ('length of time', 'stretch of time'), not Brazilian 'time' (team). Both teachers agree. No change.
- r6 `a2-periphrases` (spelling check: summary, body[0], adjudicator): False positives: English 'time' in 'stands in time'. No change.
- r6 `a2-diminutives` (spelling check: summary, adjudicator): False positive: English 'all the time'. No change.
- r1 `a2-saber-conhecer` (spelling check, body[0] 'time', adjudicator): False positive. 'time' is the English word in 'for the first time', and both teachers agree.
- r1 `a2-ficar` (spelling check, body[0] 'time', adjudicator): False positive. 'time' is the English word in 'all the time', and both teachers agree.
- r2 `a2-saber-conhecer` (spelling check body[0]: time, adjudicator): False positive. This is the English word in 'for the first time', not Portuguese time.
- r2 `a2-ficar` (spelling check body[0], body[2]: time, adjudicator): False positives. These are the English phrases 'all the time' and 'at that time'.
- r3 `a2-saber-conhecer` (body[0], spelling flag 'time', adjudicator): False positive: this is the English word in 'for the first time'. Both teachers agree.
- r3 `a2-ficar` (body[0] and body[2], spelling flags 'time', adjudicator): False positives: these are the English words in 'all the time' and 'at that time'. Both teachers agree.
- r4 `a2-answers` (whole lesson, teacher-2 #5): No point raised; nothing to apply.
- r4 `a2-se-impersonal, a2-adverbs, a2-answers` (all fields, adjudicator): Checked everything else: lengths, focus occurrence, distractors, noOrder, contrast counts (1, 2, 1), forbidden characters, EP norms. No further changes needed. The edited paragraphs stay under 2000 characters.
- r1 `b1-conjuntivo-wishes` (body[2], spelling flag 'time', adjudicator): False positive. 'time' is the English word in the gloss 'on time'. Both teachers agree.
- r2 `b1-conjuntivo-wishes` (body[2] spelling flag 'time', adjudicator): False positive. It is the English word in the gloss 'on time', and both teachers agree.
- r3 `b1-conjuntivo-wishes` (body[2] 'time', teacher-2 #4): No change needed. Both teachers agree this is a false positive: 'time' is the English word in the gloss 'on time'.
- r3 `b1-conjuntivo-wishes` (spelling check flag body[2] 'time', adjudicator): False positive: the word is English in a gloss, not Brazilian time = team.
- r3 `b1-conjuntivo-doubt` (whole lesson, teacher-2 #5): The teacher raised no points for this lesson, so there was nothing to apply.
- r4 `b1-conjuntivo-wishes` (body[2] spelling flag 'time', adjudicator): False positive, as both teachers note. 'time' is the English word in the gloss 'on time', not Brazilian time (EP equipa). No change.
- r1 `b1-conjuntivo-relative` (whole lesson, teacher-2 #11): Teacher 1 #5 found a valid improvement to example 5, which was applied. The rest of the lesson is correct.
- r1 `b1-conjuntivo-conjunctions, b1-futuro-conjuntivo` (spelling flags 'time' in body[2], body[1] and body[2], adjudicator): False positives: 'time' is the English word ('every time', 'all the time'). No change needed; both teachers agree.
- r2 `b1-conjuntivo-conjunctions, b1-futuro-conjuntivo` (spelling check flags 'time', adjudicator): All four flags are the English word 'time' in English prose. There is no Portuguese time or fato in the lessons.
- r3 `b1-conjuntivo-relative` (whole lesson, teacher-2 #2): The lesson did need changes: teacher-1 #4 and the adjudicator's noOrder fix on example 5.
- r3 `b1-futuro-conjuntivo` (whole lesson, teacher-2 #3): Teacher-1 #5 to #7 are valid improvements, so the lesson did need changes.
- r3 `b1-conjuntivo-conjunctions` (body[2], spelling flag 'time', adjudicator): False positive: this is the English word in 'every time'.
- r3 `b1-futuro-conjuntivo` (body[0], body[1], body[2], spelling flags 'time', adjudicator): False positives: English 'if there is time', 'all the time' and 'every time'.
- r4 `b1-conjuntivo-conjunctions, b1-futuro-conjuntivo` (spelling check: conjunctions body[2]; futuro body[0], body[1], body[2], adjudicator): False positives: every hit is the English word 'time' in the English explanation. There is no Portuguese 'time' or 'fato' anywhere.
- r5 `b1-futuro-conjuntivo` (summary, teacher-2 #2): The current summary (the eu and ele forms look like the infinitive) is accurate. The proposed 'its forms look like the infinitive' is not true of falares or falarem.
- r5 `b1-conjuntivo-conjunctions` (spelling check body[2], adjudicator): False positive: 'time' is the English word in the English explanation. Both teachers agree.
- r5 `b1-futuro-conjuntivo` (spelling check body[0], body[1], body[2], adjudicator): False positives: 'time' is English in every case ('if there is time', 'all the time', 'every time it rains'). Both teachers agree.
- r6 `b1-conjuntivo-conjunctions, b1-futuro-conjuntivo` (spelling-check flags: 'time' in conjunctions body[2] and futuro-conjuntivo body[0], body[1], body[2], adjudicator): False positives, as both teachers say. Every hit is the English word 'time' (every time, all the time, if there is time). It is never Portuguese time, and fato does not occur. The body[0] hit has gone anyway with teacher-1 #2.
- r7 `b1-conjuntivo-conjunctions` (example -8 distractors, teacher-2 #3): Depois que is a real conjunction (Depois que jantarmos, vamos ver um filme is acceptable, and normal in Brazil), so it is not a safe wrong choice. The lesson does not claim depois que does not exist. The current distractors are …
- r7 `b1-conjuntivo-conjunctions` (spelling check body[2] 'time', adjudicator): False positive. This is the English word in 'every time you mean'. Both teachers agree.
- r7 `b1-futuro-conjuntivo` (spelling check body[1] 'time', adjudicator): False positive. This is the English word in 'all the time'.
- r7 `b1-futuro-conjuntivo` (spelling check body[2] 'time', adjudicator): False positive. This is the English word in 'every time it rains'.
- r8 `b1-conjuntivo-conjunctions` (body[2], spelling flag 'time', adjudicator): False positive. This is the English word time in English prose (every time you mean). Both teachers agree.
- r8 `b1-futuro-conjuntivo` (body[1], spelling flag 'time', adjudicator): False positive. This is the English phrase all the time.
- r8 `b1-futuro-conjuntivo` (body[2], spelling flag 'time', adjudicator): False positive. This is the English phrase every time it rains.
- r1 `b1-conditions` (spelling check body[0] 'time', adjudicator): False positive: 'time' is the English word in the gloss (if we have time).
- r2 `b1-conditions` (spelling check, body[0], 'time', adjudicator): False positive: 'time' is the English gloss in 'se tivermos tempo (if we have time)', not a Portuguese form. Both teachers agree. No change.
- r2 `b1-mesoclisis` (example 5, text, teacher-1 #7): Agreed on the register problem, but teacher-2 #7 fixes it while keeping the focus and distractors, so there is less churn. T2's version is used instead.
- r3 `b1-conditions` (body[0], spelling flag 'time', adjudicator): False positive: the English word in the gloss 'if we have time'.
- r1 `all` (noOrder of clitic-2-1, mqp-2, passive-2, passive-4, double-3, -4, -7, -8, teacher-2 #14): Both reviewers' main word-order points assume the tiles keep capitals and punctuation, and nothing in the build facts says the checker strips them. On that assumption none of these orders can be built. If the app ever ignores …
- r1 `b1-mais-que-perfeito` (spelling check: lendo in example -4, adjudicator): False positive. tinha lendo is a deliberate wrong choice and is never presented as a norm.
- r2 `b1-clitic-placement-2` (example b1-clitic-placement-2-7, teacher-2 #4): The lesson already has the maximum of 8 examples. The a + infinitive rule is already tested by example -6 (wrong choice te ligar). Example -7 illustrates the para + infinitive rule from body[1], and ver-te is not offered as a …
- r1 `b1-haver-de, b1-gerund` (spelling-check flags, adjudicator): All flags are false positives. 'time' is English prose. Falando, fazendo and indo are gerunds named as the topic of the lesson, and the Brazilian use is labelled as Brazilian.
- r2 `b1-gerund` (spelling check: time, falando, fazendo, indo, adjudicator): False positives. 'Time' is the English word. The gerunds are the subject of the lesson, and the Brazilian or regional use is labelled. 'Indo' in pattern[1] is the ending -indo.
- r2 `b1-haver-de` (spelling check: time in body[1], adjudicator): False positive: the English word 'time'.
- r3 `b1-haver-de, b1-gerund` (spelling-check flags, adjudicator): All flags are false positives. Time is English prose; falando, fazendo, indo and -indo are gerunds or endings taught in a lesson that labels the Brazilian use. Fato does not appear.
- r4 `b1-haver-de, b1-gerund` (spelling check (10 flags), adjudicator): Both teachers agree, and I confirm it: every 'time' is the English word, and falando, fazendo, saindo and indo are gerunds the gerund lesson is teaching, with the Brazilian and regional use labelled. No change.
- r5 `b1-gerund, b1-haver-de` (spelling-check flags, adjudicator): All flags are false positives: 'time' is the English word, and falando, fazendo and indo are the gerunds the lesson teaches. Brazilian use is labelled as Brazilian. No change needed.
- r6 `b1-haver-de` (example b1-haver-de-2 text and body[1], teacher-2 #2): 'Vais ver que hás de gostar' is natural European Portuguese: vais ver que often frames a confident prediction with haver de. The proposed sentence-initial 'Hás de' would also break the lower-case focus and distractors.
- r6 `b1-haver-de, b1-gerund` (spelling-check flags, adjudicator): False positives. 'time' is the English word. falando, fazendo, saindo and indo are gerunds or endings cited as forms. Progressive gerund uses are labelled Brazilian or regional.
- r1 `b1-andar-ficar` (body[2], spelling check 'estudando', adjudicator): The flag is not a problem: the form is explicitly labelled as Brazilian (and regional) in the prose.
- r2 `b1-andar-ficar` (spelling check: body[2] and b1-andar-ficar-1 'estudando', adjudicator): Both flags are fine. The prose labels the gerund as Brazilian or regional, and as a wrong choice '*anda a estudando' is ungrammatical in every variety.
- r3 `b1-andar-ficar` (spelling check: estudando in body[2] and example 1, adjudicator): No change needed. In body[2] estudando is labelled as Brazilian or regional and not the norm. In example 1 it is a deliberate wrong choice that the lesson explains.
- r4 `b1-connectors` (whole lesson, teacher-1 #5): No point raised, so nothing to apply.
- r4 `b1-andar-ficar` (spelling check: estudando in body[3] (was body[2]) and in b1-andar-ficar-1 distractors, adjudicator): False positives, as both teachers say. In the body the gerund is labelled Brazilian or regional, and as a distractor it is meant to be wrong in European Portuguese.
- r5 `b1-andar-ficar` (body[3]: time, estudando; b1-andar-ficar-1 wrong choice estudando, adjudicator): All three spelling-check flags are fine. 'time' is English. 'estudando' is labelled as Brazilian or regional in the text. As a wrong choice it is the form the lesson teaches you to reject. No change needed.
- r1 `b1-comparison-2` (summary and body[0], spelling flag 'time', adjudicator): False positive: 'time' is the English word in 'over time', as both teachers note.
- r2 `b1-formal-address` (example b1-formal-address-3, focus, teacher-1 #8): The gap is already consistent. In example 3 the full stop stays in the text after the gap, so the options correctly have none. In example 4 no full stop follows the gap, so 'Exma.' needs its own. A focus with the full stop would …
- r3 `b1-comparison-2` (summary and body[0], spelling flag 'time', adjudicator): False positive: this is the English word in 'over time'. Both teachers agree, so no change.
- r4 `b1-comparison-2` (summary and body[0], spelling flag 'time', adjudicator): False positive, as both teachers say: this is the English word in 'over time'. No change.
- r4 `b1-comparison-2` (example b1-comparison-2-2, two mais tiles, teacher-2 #7): There is no content change to make. The two tiles are the same string, so an app that checks text accepts either order. Tile handling is an app question, passed on to the developers.
- r6 `b1-comparison-2` (summary and body[0], spelling flag 'time', adjudicator): False positive. 'time' is the English word in 'change over time' and 'over time', not Portuguese time or fato. Both teachers agree.

## Sounds and spelling (#738)

The 12 lessons of the first level (tagged `pronunciation`) were made the same way, after ≈ B1: a syllabus of the
sounds of European Portuguese and how they are written (the plan's P10), a draft with a guide for these lessons (every
example a word or short phrase with its IPA; the gap asks for the spelling and its wrong answers are spellings a
learner who writes what they hear would produce, never a pre-1990 or Brazilian spelling), the same two teachers and the adjudicator in rounds until no blocking point was left (the teachers checked every IPA
transcription and every description of a sound), and a cross-check with the German pack (one IPA fix taken from it:
`sounds-weak-a-7`, muito /ˈmũj̃tu/ with the nasal glide, re-checked in one more round). IPA readings were brought to
one Unicode form (NFC) in both packs.

| Lessons | Rounds | Points per round: applied (blocking) / rejected |
|---|---|---|
| sounds-ipa, sounds-stress, sounds-weak-a, sounds-weak-e | 4 | r1: 35 (7) / 1; r2: 20 (7) / 0; r3: 21 (0) / 0; r4: 11 (0) / 1 |
| sounds-weak-o, sounds-open-closed, sounds-nasal, sounds-nasal-diphthongs | 5 | r1: 15 (5) / 2; r2: 17 (1) / 2; r3: 17 (3) / 3; r4: 8 (1) / 3; r5: 6 (0) / 2 |
| sounds-s-z-x, sounds-lh-nh-ch, sounds-l-r, sounds-diphthongs | 4 | r1: 36 (7) / 0; r2: 15 (1) / 0; r3: 11 (1) / 0; r4: 11 (0) / 0 |

In all: 223 points applied (33 of them blocking), 14 rejected. The last round of every row had no blocking point.

Blocking corrections (applied):

- r1 `sounds-ipa` (body[1]): Weak o as /u/ appears in almost every reading but was never explained, so learners cannot decode the IPA. Merged with teacher-2 #1: /u/, /i/, /j/, /w/ and closed /e/, /o/ are now explained.
- r1 `sounds-stress` (pattern[0]): Ends in a vowel contradicted the -i/-u rule and could not explain the accent on ténis. Endings are now listed explicitly, including -ens.
- r1 `sounds-stress` (pattern[1], body[1]): -is/-us and -im/-um were missing. The pattern was shortened to stay under 120 characters, and body[1] now says why ténis needs its accent.
- r1 `sounds-weak-e` (pattern[1], body[1]): Lisbon ex- before a consonant is /ɐjʃ/, not a short vowel plus sh. The pattern now covers initial e before s only, and explicar is described correctly.
- r1 `sounds-ipa` (pattern[0], body[1]): Weak o was added to pattern[0]. Closed e and o are explained in body[1] only, because the pattern line would exceed 120 characters.
- r1 `sounds-stress` (pattern[0], body[0]): Same as teacher-1 #4 and #6.
- r2 `sounds-stress` (body[1], pattern[1]): 'A nasal vowel or diphthong such as' contradicts -am, -em and -ens in body[0]. The endings are now listed explicitly with their plurals, and aviões was added as an example.
- r2 `sounds-stress` (body[1]): The rule as stated is false for também and parabéns, both very frequent words. The fix uses teacher-2 #3's wording, which also gives parabéns.
- r2 `sounds-stress` (pattern[2], body[1]): The body sentence was added as proposed. The proposed pattern line ran to about 140 characters, so it was rewritten to 115 with '(not -ém: também)'.
- r2 `sounds-stress` (body[2]): As a general rule it is false for falar, papel and avião. It is now limited to the esta/está pair.
- r2 `sounds-weak-e` (body[0]): Roses has no i. The sound is the second e of roses.
- r2 `sounds-weak-e` (pattern[1], body[1]): Initial em- and en- before a consonant are nasal (entrar, embora). The pattern line is shortened to fit 120 characters and says '+ consonant' so that enorme is not covered. The ex- rule stays in the body only, since there is no …
- r1 `sounds-nasal` (summary, pattern[0], pattern[1], body[0]): Correct: final -am and -em are diphthongs, so the rule as written is false. Summary shortened to two sentences. Body sentence merged with teacher-2 #5, which also covers final ã. Pattern lines use teacher-2's wording.
- r1 `sounds-nasal` (body[2] last sentence): The rule over-generalises: it would give cása and cãpo. Replaced by teacher-2 #6, which limits it to a stressed final a. Upgraded to blocking because it teaches a false spelling rule.
- r1 `sounds-nasal` (pattern[0], pattern[1]): Same issue as teacher-1 #1. Teacher-2's wording is used; both lines are under 120 characters.
- r1 `sounds-nasal` (body[0]): Added the warning about final -am/-em and the rule that a final nasal a is written ã (not irmam).
- r1 `sounds-nasal` (body[2]): The old rule was false: cása, cãpo. Changed 'never ã' to 'normally', because derived forms such as irmãzinha have ã before a consonant.
- r2 `sounds-open-closed` (summary, pattern[0], body[1]): Correct: before a final m or ns (também, parabéns, têm) the accent marks only stress and the vowel is /ɐ̃j̃/. Merged with teacher-2 #4. The pointer now names the nasal-diphthong lesson, because the very next lesson is …
- r3 `sounds-nasal` (body[1], first sentences): Learners already say velar /ŋ/ before /k/ in cinco, so that is not their error. The real error is a full m/n at the word end or before s, v. A short nasal transition before stops is normal in Lisbon. 'add a clear n' changed to …
- r3 `sounds-open-closed` (body[1], exception sentence): In têm the circumflex marks the plural, not the stress. The sentence contradicted the nasal-diphthongs lesson. Lightly reworded.
- r3 `sounds-nasal` (body[1]): Same error as teacher-1 #1. Fixed with teacher-1's fuller rewrite, which also covers the normal nasal transition before stops.
- r4 `sounds-nasal-diphthongs` (sounds-nasal-diphthongs-5 reading): In European Portuguese a final s is voiced to /ʒ/ before a voiced consonant. This matches the course's own os amigos /uz‿.../. I checked the other readings and none has the same problem.
- r1 `sounds-l-r` (pattern[1], body[1]): The rule contradicted pattern[2] and did not cover porta. Merged with teacher-2 #7 and #8. The pattern was shortened to 116 characters.
- r1 `sounds-diphthongs` (example 2 translation, body[0]): pouco means little, not much. 'A little' is um pouco.
- r1 `sounds-diphthongs` (pattern[1], body[1], example 5 reading): The glide is nasal: /ˈmũj̃tu/. This also matches em /ɐ̃j̃/ elsewhere in the course.
- r1 `sounds-l-r` (body[1]): European final r is always pronounced, often with a faint vowel after it, and the body now labels r-dropping as Brazilian. The falá distractor stays because it is now explained as wrong for Portugal.
- r2 `sounds-diphthongs` (pattern[1], pattern[2], body[1]): The oi/ói rule was false for joia, heroico and the beginner word dezoito /dɨˈzɔjtu/. The proposed pattern[1] would be 138 characters, so pattern[1] is unchanged and the exceptions were added to the ói entry in pattern[2]. In …
- r3 `sounds-s-z-x` (pattern[0], body[0]): Correct: s that closes a syllable after a consonant is /ʃ/ (constante /kõʃˈtɐ̃tɨ/), so 'after a consonant' alone was false. The proposed pattern line was 128 characters, so I shortened it to 119 ('s at word start, ...'). In …

Not applied, and why:

- r1 `all` (general, teacher-1 #18): In sounds-weak-a-5 the distractor a gives a valid phrase, a porta, in a non-contrast example (see teacher-2 #13).
- r4 `sounds-ipa` (body[0] spelling check: Janeiro, adjudicator): False positive, as both teachers say. Rio de Janeiro is a place name and keeps its capital J. Only month names are lower case.
- r1 `sounds-weak-o` (body[1] spelling flag 'time', adjudicator): False positive: 'time' is the English word in 'most of the time', not Portuguese. Both teachers agree.
- r1 `sounds-nasal` (body[0] spelling flag 'time', adjudicator): False positive: 'time' is part of the English gloss 'tempo (weather, time)'.
- r2 `sounds-weak-o` (spelling check body[1] 'time', adjudicator): False positive: this is the English word in 'most of the time'. Both teachers agree.
- r2 `sounds-nasal` (spelling check body[0] 'time', adjudicator): False positive: this is the English gloss in 'tempo (weather, time)'.
- r3 `sounds-weak-o` (spelling check body[1]: time, adjudicator): False positive: English 'most of the time'.
- r3 `sounds-open-closed` (spelling check body[1]: gênero, adjudicator): False positive: explicitly labelled Brazilian, next to the European género.
- r3 `sounds-nasal` (spelling check body[0]: time, adjudicator): False positive: English gloss of tempo.
- r4 `sounds-weak-o` (body[1] spelling flag 'time', adjudicator): False positive: this is the English word in 'most of the time'.
- r4 `sounds-nasal` (body[0] spelling flag 'time', adjudicator): False positive: this is the English gloss 'weather, time'.
- r4 `sounds-open-closed` (body[1] spelling flag 'gênero', adjudicator): The form is explicitly labelled Brazilian, next to the European género.
- r5 `sounds-nasal-diphthongs` (body[1], teacher-1 #5): Not needed: teacher-1 #2 now explains /ʒ/ before l in an earlier lesson and names as explicitly.
- r5 `sounds-weak-o, sounds-open-closed, sounds-nasal` (spelling-check flags (time, gênero), adjudicator): False positives, no change: 'time' is the English word, and gênero is explicitly labelled Brazilian next to the European género.

## Follow-ups

- A human native teacher's review (`humanReviewed` stays false until then).
- The IPA readings draw in a fallback font until the IPA face (P12, #739) is in.
- The device voice that plays the examples prefers a European Portuguese (pt-PT) voice (P1, #735); a device with only
  a Brazilian voice reads them with Brazilian sounds, and Settings → Audio says so.
- A per-workspace choice of the explanation language, so a learner sees only `pt-grammar` or only `pt-grammar-de`
  (today the Grammar page lists both packs, each under its own name).
- Lingua Libre recordings for the sounds lessons' words come with P18 (#751).

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of European Portuguese, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the readings. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/pt-grammar-*.md` in the project files).

Seven agents, one per fragment, each reading the English and the German pack together. The main finding: the two packs had drifted apart since the German pack was written, with a different sentence, gap or wrong answers in about 40 examples and a few examples in one pack only. Every example is now the same in both packs (only translations, and the quoted word of *a2-se-impersonal-2*, differ); where the two versions differed, the reviewer kept the clearer exercise and updated the explanation that quotes it. Real errors among them: *a1-conjunctions-6* (*nem* gave a second right answer), *sounds-weak-a-6* (*falámos* also fitted), *a1-days-dates-3* (*No sábado* with *costuma*), *a1-time-2*, *b1-clitic-placement-2-9* (the non-word *ver-ti*), *b1-futuro-conjuntivo-3*. Other fixes: *lhe* is not doubled with *ao senhor*; *de um* is the usual written form, not *dum*; *olhar* has an open o; *velho* /ˈvɛʎu/; the German *a1-address* had the roles of *a menina* reversed.

## Points found while writing the Korean lessons (2026-12-31)

The agents who wrote and reviewed `pt-grammar-ko` listed statements here that were wrong or too absolute. One agent checked
every point, in a reference where it found one: 20 fixed, 2 rejected. A fresh agent then read the corrected lessons and made
4 more fixes (0 blocking), which were not reviewed again. Only explanation text changed; the examples, answers and readings are the same, and the lessons
explained in other languages were not changed. Each decision with its source, and what could only be judged from an agent's own
knowledge: `docs/superpowers/reviews/2026-12-31-romance-grammar-source-fixes/`.
