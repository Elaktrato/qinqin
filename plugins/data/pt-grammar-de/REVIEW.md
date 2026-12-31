# European Portuguese grammar explained in German: review notes (#740)

`humanReviewed: false`. The 91 lessons of ≈ A1–B1 and the 12 sounds-and-spelling lessons were written for qinqin by an AI model and **reviewed by agents
acting as native-speaker teachers of European Portuguese and by agents acting as native German speakers, not yet by a
person**; the manifest's attribution and notice say so. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **From the reviewed English-explained lessons.** After the review of `pt-grammar` (its `REVIEW.md`) had no
   blocking point left, an AI model (Claude) wrote each lesson again for German speakers (guide: keep the Portuguese,
   write the title, summary, pattern, explanation and translations in German as a German teacher of Portuguese would,
   compare with German gender, sein, du and Sie and the German Perfekt, name the false friends, drop English-only
   remarks). A check confirmed that the drafts kept every Portuguese example unchanged.
2. **Four reviewers, independently** (`claude -p --effort high`, no tools), with each chunk of four lessons in full:
   - `pt-teacher-1`: a native speaker of European Portuguese from Lisbon, fifteen years teaching Português Língua
     Estrangeira (PLE) to adults from A1 to B2, including CAPLE exam preparation, strict about European usage, the
     1990 spelling as Portugal applies it, clitic placement and register (tu, você, o senhor), quick to flag
     Brazilianisms;
   - `pt-teacher-2`: a native speaker of European Portuguese from Porto who lived in Germany, teaches Portuguese to
     German- and English-speaking adults and writes graded readers; checks the translations, false friends and the
     pronunciation notes and IPA; here both as teachers of German-speaking learners;
   - `de-reviewer-1`: a native German speaker from Hamburg, an editor of course books for adult education
     (Volkshochschule), strict about correct, natural standard German and consistent terms;
   - `de-reviewer-2`: a native German speaker from Munich who studied in Lisbon and teaches Portuguese at a
     Volkshochschule; checks that the explanations are clear for German learners and that each translation says what
     the Portuguese says.
   The spelling check of `pt-grammar` (pre-1990 and Brazilian forms) went with every round.
3. **Adjudicator** (`pt-adjudicator`, the head of a PLE department at a Portuguese university), who saw the four
   reviews and the builder's hard facts, followed the German reviewers on the German language, decided every point and
   returned the corrected lessons.
4. **Applied and checked** by the builder: the build (`--pack pt-de`) after every round; when it refused a lesson
   (a list of key words over 12, a one-letter gap that also occurred inside another word), the adjudicator fixed it
   with the smallest change and the next round re-checked it. Rounds repeated until a round had **no blocking point**
   (rounds 2 to 7).
5. **Cross-check with the English pack.** The review here changed some Portuguese examples. The adjudicator compared
   every difference with `pt-grammar` in three passes: 24 were real problems there and went into `pt-grammar` (see its
   `REVIEW.md`); one change there went the other way (`a1-adjectives-7`, re-checked here in one more round), and for
   `a1-ir-infinitive-5` the builder kept the English pack's gap in both (see `pt-grammar`'s `REVIEW.md`, "By hand").
   For ≈ B1 the three passes took 18 fixes into `pt-grammar` and 3 into this pack (`noOrder` for clauses that can swap,
   a wrong choice that was also correct), the last pass applied without a further round. The other differences are
   equally good choices (a sentence a German speaker needs, a clearer contrast) and stay; the two packs teach the same
   91 points with the same lesson ids.
6. **Names.** Both German reviewers read the pack's name and the level names (Portugiesische Grammatik auf Deutsch
   (Portugal, ≈ A1–A2); Stufe A1 · Erste Sätze; Stufe A2 · Portugiesisch im Alltag; Stufe B1 · Zusammenhängend
   sprechen): no blocking point; with ≈ B1 the name says ≈ A1–B1, as both asked.
7. **Key words**: the same as in `pt-grammar` (ruling P14.6, its `REVIEW.md`, "By hand"); `a2-superlatives` names
   none, as there.

## Rounds

| Lessons | Rounds | Points per round: applied (blocking) / rejected |
|---|---|---|
| a1-gender, a1-articles, a1-indefinite, a1-plural | 6 | r1: 61 (6) / 1; r2: 32 (2) / 1; r3: 31 (1) / 2; r4: 20 (1) / 1; r5: 22 (1) / 1; r6: 11 (0) / 1 |
| a1-adjectives, a1-subject-pronouns, a1-address, a1-ser | 5 | r1: 75 (14) / 2; r2: 31 (4) / 0; r3: 31 (0) / 6; r4: 31 (2) / 2; r5: 30 (0) / 2 |
| a1-estar, a1-ser-estar, a1-present-ar, a1-present-er-ir | 3 | r1: 71 (3) / 0; r2: 40 (1) / 1; r3: 38 (0) / 1 |
| a1-negation, a1-questions, a1-contractions-de-em, a1-contractions-a-por | 6 | r1: 70 (11) / 0; r2: 40 (2) / 0; r3: 27 (2) / 1; r4: 26 (1) / 1; r5: 27 (2) / 0; r6: 17 (0) / 1 |
| a1-possessives, a1-demonstratives, a1-ter, a1-ir | 2 | r1: 65 (11) / 1; r2: 36 (0) / 1 |
| a1-irregular-1, a1-irregular-2, a1-estar-a, a1-ir-infinitive | 3 | r1: 46 (0) / 2; r2: 36 (3) / 2; r3: 35 (0) / 3 |
| a1-gostar-de, a1-ha, a1-numbers, a1-time | 3 | r1: 42 (6) / 2; r2: 30 (1) / 2; r3: 35 (0) / 2 |
| a1-days-dates, a1-prepositions-place, a1-reflexive, a1-conjunctions | 3 | r1: 57 (8) / 1; r2: 46 (3) / 1; r3: 10 (0) / 2 |
| a2-direct-pronouns, a2-indirect-pronouns, a2-clitic-placement, a2-prepositional-pronouns | 6 | r1: 72 (14) / 1; r2: 43 (1) / 3; r3: 25 (3) / 1; r4: 20 (1) / 1; r5: 26 (1) / 2; r6: 22 (0) / 1 |
| a2-perfeito-regular, a2-perfeito-irregular, a2-imperfeito, a2-perfeito-imperfeito | 4 | r1: 73 (7) / 2; r2: 41 (4) / 1; r3: 40 (1) / 2; r4: 30 (0) / 2 |
| a2-perfeito-composto, a2-participles, a2-ja-ainda, a2-futuro | 5 | r1: 66 (5) / 2; r2: 36 (5) / 3; r3: 24 (3) / 1; r4: 14 (1) / 3; r5: 20 (0) / 1 |
| a2-polite-requests, a2-condicional, a2-imperative-tu, a2-imperative-polite | 5 | r1: 65 (6) / 2; r2: 30 (6) / 2; r3: 20 (2) / 4; r4: 34 (5) / 1; r5: 24 (0) / 1 |
| a2-obligation, a2-comparatives, a2-superlatives, a2-por-para | 5 | r1: 76 (3) / 3; r2: 35 (2) / 0; r3: 34 (1) / 4; r4: 23 (1) / 1; r5: 32 (0) / 2 |
| a2-time-expressions, a2-periphrases, a2-a-gente, a2-diminutives | 2 | r1: 86 (11) / 0; r2: 60 (0) / 0 |
| a2-indefinites, a2-relatives, a2-saber-conhecer, a2-ficar | 5 | r1: 67 (9) / 1; r2: 42 (2) / 1; r3: 40 (2) / 2; r4: 19 (2) / 1; r5: 21 (0) / 0 |
| a2-se-impersonal, a2-adverbs, a2-answers | 4 | r1: 62 (7) / 0; r2: 34 (2) / 0; r3: 21 (7) / 0; r4: 31 (0) / 0 |
| b1-conjuntivo-forms, b1-conjuntivo-wishes, b1-conjuntivo-doubt, b1-conjuntivo-impersonal | 2 | r1: 69 (2) / 0; r2: 48 (0) / 3 |
| b1-conjuntivo-conjunctions, b1-conjuntivo-relative, b1-futuro-conjuntivo, b1-imperfeito-conjuntivo | 7 | r1: 75 (7) / 1; r2: 52 (2) / 2; r3: 50 (4) / 1; r4: 36 (2) / 2; r5: 31 (1) / 2; r6: 35 (5) / 2; r7: 28 (0) / 1 |
| b1-conditions, b1-personal-infinitive, b1-clitic-contractions, b1-mesoclisis | 2 | r1: 63 (6) / 1; r2: 36 (0) / 1 |
| b1-clitic-placement-2, b1-mais-que-perfeito, b1-passive, b1-double-participles | 4 | r1: 70 (6) / 1; r2: 43 (3) / 0; r3: 27 (3) / 0; r4: 24 (0) / 0 |
| b1-reported-speech, b1-relatives-2, b1-haver-de, b1-gerund | 7 | r1: 65 (8) / 1; r2: 45 (3) / 0; r3: 33 (1) / 1; r4: 21 (0) / 1; r5: 21 (3) / 2; r6: 22 (5) / 0; r7: 18 (0) / 3 |
| b1-andar-ficar, b1-cause-concession, b1-connectors, b1-qualquer-cada | 3 | r1: 66 (7) / 1; r2: 48 (2) / 1; r3: 43 (0) / 2 |
| b1-verb-prepositions, b1-ser-estar-3, b1-comparison-2, b1-formal-address | 6 | r1: 76 (12) / 0; r2: 51 (3) / 1; r3: 40 (4) / 1; r4: 35 (2) / 4; r5: 22 (6) / 0; r6: 17 (0) / 0 |

In all: 3887 points applied (296 of them blocking), 129 rejected. The last round of every row had no blocking point.

## Blocking corrections (applied)

Each line: the round, the lesson, where, and the adjudicator's reason.

- r1 `a1-articles` (body[1]; summary): Correct: the article goes with a generic subject, while a generic object is often bare (Bebo café). The summary now limits the rule to the subject and also takes in German-1 #10 and German-2 #6.
- r1 `a1-plural` (body[1]): The parenthesis implied that países loses its accent. Fixed together with teacher-2 #9: mês, meses added, and only português and mês drop the accent.
- r1 `a1-plural` (summary, body[2]): Each -ão word has one plural. Summary shortened to stay under 300 characters.
- r2 `a1-articles` (body[0]): The German plural article is not always die (den, der). Rewritten as: same articles for all genders.
- r3 `a1-articles` (body[2] punctuation after quotation): Per German punctuation rules, no full stop follows a closing quotation that ends in a question mark.
- r4 `a1-articles` (example a1-articles-1 noOrder): O café bom é para acordar. is grammatical, so the order exercise would reject a correct answer. noOrder is now true.
- r5 `a1-articles` (body[3]): 'geschriebene Nachrichten' reads as chat messages, which gives a wrong rule. The text now says press and news reports.
- r1 `a1-adjectives` (body[1] melhor/pior/maior/menor): Saying 'nur eine Form' is false because these adjectives have plurals. The text now says one form for both genders, gives the plurals, and adds as melhores amigas.
- r1 `a1-subject-pronouns` (body[0] eles/elas): The rule was false: elas and eles also refer to things. Things now follow the noun's gender, and an example for as mesas is added.
- r1 `a1-subject-pronouns` (body[0] vocês): This contradicted a1-address. Wording merged with german-2 #11.
- r1 `a1-adjectives` (body[1] melhor): Same as teacher-1 #1.
- r1 `a1-adjectives` (body[1] nur eine Form): Same as teacher-1 #1.
- r1 `a1-subject-pronouns` (body[1] jeder Satz): 'jeder Satz' was literally false. The new wording includes German examples.
- r1 `a1-ser` (body[0] names): This contradicted a1-address. The rule now covers only the vocative. Merged with german-2 #26, including the cross-reference.
- r2 `a1-adjectives` (example a1-adjectives-7, distractors): O Tiago é um amigo grande is grammatical, so a learner without the translation has a second correct answer. Distractors are now uma grande amiga, um grandes amigo, um grande amigos. contrast is set to false because the position …
- r2 `a1-adjectives` (body[3], amigo grande vs alto): körperlich groß and großgewachsen read as the same thing. The text now contrasts build with height.
- r2 `a1-adjectives` (body[0], capital after colon): The capitalisation error is fixed. Uses the german-1 #2 wording, where Mädchen starts the clause.
- r2 `a1-subject-pronouns` (body[1], wir wohnen): The example contradicted the claim; du wohnst has an unambiguous ending.
- r4 `a1-adjectives` (body[3], novo): Correct. Um carro novo means brand new by default, as opposed to usado. Merged with teacher-2 #1 (Neuwagen, carros novos e usados). The colloquial o meu carro novo stays as a side note.
- r4 `a1-address` (body[2], Oma): In German this is marked (joking, or talking to small children), not a parallel respectful form.
- r1 `a1-estar` (a1-estar-6 distractors): …, mas estás em Faro is grammatical with a null subject, so it was a second correct answer. Replaced by é, estão, são, which are all wrong with Tiago as the only antecedent.
- r1 `a1-ser-estar` (a1-ser-estar-1 distractors): …, mas hoje estou doente is grammatical. estão doente fails agreement, é and são are wrong.
- r1 `a1-estar` (body[0]): Wrong generalisation: está and estão do not show the person, and it contradicted a1-present-ar.
- r2 `a1-ser-estar` (example a1-ser-estar-6, noOrder): A festa em casa é da Rita is also grammatical, so word order can't be tested. noOrder set to true.
- r1 `a1-negation` (body[0]): nenhum / nenhuma exists, so the rule as written was false. Merged with teacher-2 #1. Added that não still stands before the verb.
- r1 `a1-questions` (body[3]): The conjunction porque is unstressed (reduced vowel). /ˈpuɾkɨ/ was wrong; now /puɾkɨ/.
- r1 `all` (title, summary, body): The builder forbids *, so italics are impossible. German words cited as words are now marked „…“. Portuguese stays unmarked.
- r1 `a1-contractions-de-em` (body[3]): In the example the two words are not adjacent.
- r1 `a1-contractions-a-por` (body[1]): Fixed the ungrammatical ellipsis. Used german-2's shorter parenthesis, which matches example 5.
- r1 `a1-contractions-a-por` (body[2]): Sentence replaced. Next sentence reworded to avoid repeating 'Die meisten'.
- r2 `a1-contractions-a-por` (body[0]): 'Die Uhrzeit sagen' suggests São nove horas, which has no às. Fixed.
- r2 `a1-questions` (body[3]): It was misleading exactly where porque and porquê are being separated. Fixed.
- r3 `a1-negation` (body[0], nenhum): Merged with german-2 #1. Não is required only when nenhum follows the verb. Kept the gloss kein, keine, with kein einziger as the emphatic reading.
- r4 `a1-questions` (summary, pattern[0], body[0]): Changed to 'Ja-nein-Frage' consistently in all three places (§55(2) of the official rules). The slash variant is avoided because slashes in prose mark IPA.
- r5 `a1-questions` (body[3]): Added the missing full stop after (Warum?).
- r1 `a1-ter` (body[1]): ter calor means mir ist heiß; schwitzen is suar. All four reviewers agree.
- r1 `a1-demonstratives` (a1-demonstratives-7 text, body[0], body[3]): Without aí, isto is nearly acceptable. aí anchors isso; the translation already has da. Body quotes updated.
- r1 `a1-demonstratives` (a1-demonstratives-1, -2 noOrder): É muito bonita esta casa / São do Pedro estes livros are correct. Tile case handling is unknown, so noOrder is set to true per the rule.
- r1 `a1-ir` (body[1]): a Lisboa read as article + city contradicted the rule. Also resolves german-2 #21.
- r1 `a1-possessives` (body[2]): ihr (Plural) could be read as ihr = vocês.
- r2 `a1-irregular-2` (body[0]; example a1-irregular-2-2 translation): Information (Adresse, Name) takes saber even though German says kennen; the old rule would produce *conheço a morada. The example translation is changed to 'Ich kenne die Adresse …' so the trap is visible.
- r2 `a1-irregular-2` (body[0]): 'Ich kann jetzt schwimmen' means a learned skill, which is the saber sense. Now reads 'schwimmen gehen'.
- r2 `a1-irregular-1` (body[0]): The ambiguous g in Garage is fixed (merged with german-1 #1).
- r1 `a1-gostar-de` (summary, body[0]): The summary now models do Porto and da Rita instead of a generic gosto do café. The rule for general use without an article goes at the end of body[0], after the place names, so the paragraph still reads in order.
- r1 `a1-gostar-de` (summary): 'folgt auf de der Infinitiv' adopted. The examples now use do Porto and da Rita, following teacher-1 #1.
- r1 `a1-gostar-de` (body[0]): Ungrammatical German, now 'beim deutschen mögen'.
- r2 `a1-gostar-de` (a1-gostar-de-6 noOrder): Inês adora a música is grammatical with the same words, so the exercise must not depend on word order. I set noOrder to true and kept the sentence, because body[3] uses it.
- r1 `a1-days-dates` (example a1-days-dates-3 + body[2]): With costumar, no sábado can also be correct when one coming Saturday is meant, so the exercise had a second right answer. In the new sentence no sábado contradicts itself. body[2] is rewritten around the new example and also …
- r1 `a1-days-dates` (body[1] first sentences): Fixes the verb agreement, uses the term Präposition and avoids the ambiguous 'letzten'.
- r1 `a1-days-dates` (body[1] first of the month): Restructured: the two spoken forms first, then dia um, then holidays (limited to the first of a month, per teacher-1 #2). Brazil is now mentioned next to the date forms.
- r1 `a1-days-dates` (body[2]): Capital after the colon, 'meint', and no causal 'Deshalb'. The sentence is adapted to teacher-1's new contrast example.
- r1 `a1-prepositions-place` (body[2]): Parallel list, and 'Beides' is capitalised.
- r1 `a1-days-dates` (body[1] holidays): 'heißen mit' is ungrammatical. Fixed and limited to holidays on the first of a month.
- r1 `a1-days-dates` (body[1] agreement): Same as German-1 #5; that wording is used.
- r2 `a1-prepositions-place` (body[0]): The rule was false: entrar and pôr take em where German asks Wohin?. I merged this with teacher-2 #3 and the German fixes. Resolved.
- r2 `a1-conjunctions` (a1-conjunctions-6 distractors): Nem (meaning nicht einmal) is marginal but could be defended as a second answer. I replaced it with por que, which is clearly wrong in European Portuguese. Resolved.
- r1 `a2-direct-pronouns` (body[0], article before first names): The sentence said the opposite of what was meant. Used the German reviewers' wording: im Hochdeutschen lässt du ihn weg.
- r1 `a2-direct-pronouns` (body[0], os/as for vocês): Glossing os/as for vocês as Sie was wrong. The list now says euch and marks os/as as more formal than vos.
- r1 `a2-direct-pronouns` (example a2-direct-pronouns-4): ao jantar means zum Abendessen; heute was added meaning.
- r1 `a2-direct-pronouns` (body[1], í rule): The rule as written produced seguí-lo. The rule now requires a pronounced vowel before the i, with segui-lo and consegui-lo as examples.
- r1 `a2-direct-pronouns` (body[0], list of forms): The list was split into shorter sentences, following german-2. Sie is described as o for a man and a for a woman, os/as for vocês = euch, and es is covered in the sentence on things.
- r1 `a2-direct-pronouns` (body[0], article): Same issue as teacher-1 #1.
- r1 `a2-prepositional-pronouns` (body[1], com ele): Used german-2's wording, which avoids reading Für ihn as für.
- r2 `a2-clitic-placement` (body[0], 'Dasselbe gilt für Ja-Nein-Fragen'): 'Dasselbe' pointed to the exception and said the opposite of the rule. The sentences are swapped.
- r3 `a2-indirect-pronouns` (body[1], doubling with a ele / ao senhor): Doubling lhe with ao senhor / à senhora is not standard European Portuguese, and the old text contradicted the lesson on para o senhor. Merged with german-1 #14 (quotes) and german-2 #2 (translation).
- r3 `a2-indirect-pronouns` (body[2], rule 'Lhe gibt es nur bei …'): The 'nur' rule was false: lhe also marks the person something is done for (Compro-lhe um presente) and appears in Dói-lhe a cabeça. The replacement is accurate and fits A2.
- r3 `a2-indirect-pronouns` (body[1]): A complete sentence follows the colon, so it must start with a capital letter (§ 81). The quotes come from #14.
- r4 `a2-indirect-pronouns` (body[1]): Under contrastive focus European Portuguese does accept the undoubled form, so 'klingt falsch' states a wrong rule. Now: lhe 'bleibt am besten im Satz'; without emphasis Dou-lhe o livro, while Dou o livro a ele sounds Brazilian.
- r5 `a2-clitic-placement` (body[0], Ja-Nein-Frage): Spelling issue. Rephrased as 'Fragen ohne Fragewort'.
- r1 `a2-perfeito-irregular` (body[2]): The opening was misleading. It now starts from German 'war'. The rest follows teacher-1 #2 because the Portuguese teachers showed the estive/fui test needs a caveat.
- r1 `a2-perfeito-imperfeito` (body[3]): Misleading ('over time'). Used german-2 #23's wording.
- r1 `a2-imperfeito` (summary, body[0]; a2-perfeito-imperfeito body[0]): The gloss set up the confusion that the lesson warns against. Now 'unvollendete Vergangenheit' in all three places.
- r1 `a2-perfeito-regular` (body[0], body[2]; a2-perfeito-imperfeito body[0]): Same rule as german-1 #27: full sentences after a colon began with a lowercase cited form ('comi heißt', 'comemos und partimos sind', 'estava a ler ist'). Rephrased without a colon.
- r2 `a2-perfeito-irregular` (body[1], Vimos de Braga): Wir kommen aus Braga reads as origin. The gloss is now gerade unterwegs, and Somos de Braga is added for origin. Wording merged with T2#1, G1#5 and G2#2, and du-form kept throughout (Woher jemand stammt, sagst du).
- r3 `a2-perfeito-regular` (body[1], sich ... andauert): Sich cannot be shared with the non-reflexive andauert. Used german-2 #6's order (bis heute andauert oder sich in letzter Zeit wiederholt), which keeps the present tense.
- r1 `a2-perfeito-composto` (example a2-perfeito-composto-7 text; body[2]): Without a subject, esteve and estiveste were also correct. Adding Eu makes all three wrong choices wrong and keeps the simples/composto contrast. Body[2] is updated to match.
- r1 `a2-perfeito-composto` (example a2-perfeito-composto-7): Took the reviewer's own alternative (add Eu, keep the wrong choices), the same fix as teacher-1 #1. Esteve and estiveste stay as plausible wrong choices for the person ending.
- r1 `a2-perfeito-composto` (body[1]): Fixed the wrong 'Deshalb' and admitted the Perfekt. Merged with the teachers' points and german-2 #1/#2.
- r1 `a2-futuro` (summary): Contradiction with body[2] removed. Merged with german-2 #23 and shortened to stay safely under 300 characters ('Wetterberichten' dropped).
- r2 `a2-perfeito-composto` (body[0]): The comma is required before the wer-clause after egal.
- r2 `a2-participles` (example a2-participles-6, noOrder): Eles têm muito dinheiro gasto (resultative ter) is also correct with the same words, so noOrder is now true.
- r2 `a2-ja-ainda` (example a2-ja-ainda-2, noOrder): O Pedro não fumava, mas já fuma is also correct with the same words, so noOrder is now true.
- r2 `a2-futuro` (summary): Fixed the ambiguous 'Nachrichten' and split the sentence. I dropped 'oder das Präsens' and 'dort' to stay under 300 characters (now 287); the body covers the presente.
- r3 `a2-perfeito-composto` (example a2-perfeito-composto-6 noOrder): 'Sim, já comi. Já comeste?' is a correct second order, so noOrder must be true. The exercise is about comi vs tenho comido, not word order.
- r3 `a2-perfeito-composto` (body[2]): The shared reflexive produces 'sich andauert'. Applied with german-1's wording.
- r4 `a2-perfeito-composto` (example a2-perfeito-composto-7 noOrder): Em Paris eu nunca estive and Eu em Paris nunca estive are correct European Portuguese, so the order exercise would reject a correct answer. noOrder set to true.
- r1 `a2-imperative-polite` (body[1]): German ihr is never used for strangers. Same fix as german-1 #24 and german-2 #18.
- r1 `a2-imperative-tu` (body[1]): The Portuguese rule is confirmed: -z drops and o becomes lo; after a nasal sound o becomes no. Added that a becomes á (fá-lo, trá-lo).
- r2 `a2-condicional` (body[1]): The claim that the condicional never follows se is false for se meaning „ob“. The rule is now limited to se meaning „wenn“. The ob example is teacher-2's, because the lhe in Perguntei-lhe is ambiguous.
- r2 `a2-imperative-tu` (body[1]): The ambiguous „aus a wird á“ is resolved. The text now gives all four pronoun forms, with examples merged from all reviewers.
- r3 `a2-condicional` (examples a2-condicional-4 and a2-condicional-5, noOrder): Disse que o Tiago viria à festa and Disse que a Inês traria o bolo are correct reorderings of the same words. By the builder rule noOrder must be true, and only capital letters blocked these orders. a2-condicional-6 has no second …
- r3 `a2-condicional` (body[0]): The absolute rule was wrong for indirect speech (Disse que estava doente), for como se, and for requests. Rewritten with the exceptions, merged with teacher-1 #2 and german-1 #3. The term pretérito imperfeito is now introduced …
- r4 `a2-condicional` (body[0]): The sentence contradicts itself, since poríamos has an accent. Merged with german-1 #5: it now says Zirkumflex auf dem o and explains the accent in the ending.
- r4 `a2-condicional` (body[3]): Nur Vorgestelltes contradicts the future-in-the-past use in body[1]. Merged with german-1 #9 and german-2 #6.
- r1 `a2-superlatives` (body[0], Gruppe): Same as german-1 #20 and german-2 #15. Reworded with 'Bereich ... schließt du mit de an'.
- r1 `a2-superlatives` (body[0]): Same as german-1 #20.
- r2 `a2-por-para` (body[3], meanings of für): German für never means durch, in Richtung or gegen (time). Merged with german-2 #10. por for durch and gegen is now stated separately, as cases where German does not say für.
- r3 `a2-obligation` (body[2], deves/devias): Real problem: both translations were solltest while the text claimed a difference, and wie mit sollen suggested a command. Combined german-2's opening (Rat = solltest) with german-1 #6's explanation that German already uses …
- r4 `a2-obligation` (examples a2-obligation-6 and -7 distractors): We cannot rely on the translation being shown, so podes and tens de are second correct answers. Replaced with é preciso de and tens, both ungrammatical.
- r1 `a2-time-expressions` (body[0], last sentence): Há quanto tempo asks how long, so it is glossed „Wie lange … schon“. Desde quando is added for „Seit wann“. Merged with teacher-2 #1, german-1 #4 and german-2 #1, without the clumsy „…?:“.
- r1 `a2-time-expressions` (body[2], tenho morado): The old rule was wrong: the PPC expresses something that continues or repeats up to now. Merged with teacher-2 #2. The extra Morei sentence is left out because the paragraph already contrasts Morei no Porto há cinco anos.
- r1 `a2-a-gente` (example a2-a-gente-4, noOrder): A gente da nossa rua gosta muito is a correct sentence made of the same words, so noOrder is now true.
- r1 `a2-time-expressions` (body[0]): Merged with teacher-1 #1.
- r1 `a2-time-expressions` (body[2], em vinte minutos): The old translation suggested the daqui a meaning that the sentence is meant to rule out.
- r1 `a2-a-gente` (body[1]): Uses teacher-1's wording, which also gives para nós.
- r1 `a2-time-expressions` (body[2], em): Same as german-1 #9. The lead-in now reads „Em + Zeitspanne“.
- r1 `a2-indefinites` (body[1]): 'Sätze ohne não' contradicted Ninguém sabe / Nada mudou. Now reads 'bejahten Sätzen', merged with the translations from german-1 #4 and german-2 #3.
- r1 `a2-ficar` (body[1]): The rule invited *Quero ficar médico. It is now restricted to adjectives, with the exception for professions and for the future 'werden'.
- r1 `a2-indefinites` (body[2]): todos/todas used alone as a pronoun is A1 material. The rule was false without it. Translations added.
- r1 `a2-indefinites` (body[0]): The singular rule was illustrated with a plural translation. The new wording explains natural German usage.
- r1 `a2-relatives` (body[1]): 'wo' after a place is standard German. Used german-2's wording and added em que for time (teacher-2 #4).
- r2 `a2-relatives` (body[0], Drei Unterschiede): Pronoun placement is not a difference from German. Used german-1 #4 wording.
- r3 `a2-indefinites` (summary, body[1]): The rule as stated produced *Ninguém não disse nada. The exception is now in the summary, worded to fit 300 characters together with german-1 #1. The insertion in body[1] goes right after the preverbal rule. It uses Ninguém disse …
- r4 `a2-indefinites` (body[1]): After sem, algum does not mean „kein“. The lesson's own translation (ohne jeden Zweifel) contradicted the rule.
- r4 `a2-relatives` (body[0]): Proclisis after que is not a difference from German, where the pronoun also comes before the verb. Only two real differences remain.
- r1 `a2-se-impersonal` (example a2-se-impersonal-2, text + translation): The exercise asked German learners for an English word, and it did not match body[0]. Changed to «Gabel» with Portuguese guillemets. Focus and distractors unchanged.
- r1 `a2-se-impersonal` (example a2-se-impersonal-2, translation): Translation is now „Gabel“, and the Portuguese text was changed to match.
- r1 `a2-adverbs` (summary): The old summary taught bom after estar as the default. It now shows Estou bem next to A sopa está boa, and it stays within 300 characters in two sentences.
- r2 `a2-se-impersonal` (body[2]): The correct spelling is Ich-Form. Also used in a2-answers.
- r2 `a2-answers` (summary): The comma before und is gone, and the summary now says 'Não und dem Verb' instead of generalising from one phrase. Written as two sentences.
- r3 `a2-adverbs` (body[3], Faustregel): The rule contradicted Estou bem in body[2]. It is now limited to 'before a noun or after ser', with a pointer back to estar. Merged with teacher-2 #2 and german-2 #7.
- r3 `a2-answers` (body[0]): 'Always the eu-form' was wrong and contradicted Sai in body[1]. The answer now takes the person that fits it. The o senhor sentence is kept, a 3rd-person case (O Rui vem? Vem. A sopa está boa? Está.) is added, and vocês → Vimos …
- r1 `b1-conjuntivo-wishes` (body[3] (was body[2]), first sentence): The general rule was false, because doubt and possibility allow the same subject. The rule is now limited to verbs of wanting, hoping and preferring. Hoffens was added because Espero chegar is one of the examples.
- r1 `b1-conjuntivo-wishes` (body[3]): Same as teacher-1 #1.
- r1 `b1-futuro-conjuntivo` (body[0]): The rule was wrong for irregular verbs. Limited to regular verbs and added contrasts from teacher-1 and teacher-2.
- r1 `b1-conjuntivo-relative` (body[1]): Capital letter after the colon. Merged with the Algarve addition.
- r1 `b1-conjuntivo-relative` (body[0]): Ebenso pointed to the indicativo. Also changed the following auch to manchmal auch.
- r2 `b1-conjuntivo-conjunctions` (body[3], antes que chova): The example contradicted body[2], and antes de chover is equally correct. Replaced with Sai antes que o chefe chegue. Glosses were added for both examples.
- r3 `b1-imperfeito-conjuntivo` (example -1 translation): The translation left out vir, the verb in the gap. Now: Ich hätte gern, dass du zum Abendessen zu uns kommst.
- r3 `b1-futuro-conjuntivo` (body[1]): The rule now refers to an irregular pretérito perfeito. Added that verbs irregular only in the presente are formed like regular verbs: ler, sair, pedir.
- r3 `b1-imperfeito-conjuntivo` (example -8 noOrder): A Sofia quer que vá eu com ela is grammatical European Portuguese with contrastive focus, so noOrder is now true.
- r3 `b1-conjuntivo-conjunctions` (body[1]): The variant is antes que, not antes de. Now: 'Zu antes de gibt es die Variante antes que ..., zu depois de nicht'.
- r4 `b1-conjuntivo-relative` (body[0], body[2]): Correct: what decides is a specific versus a non-specific referent, not whether something exists. As written, learners would pick tem in example 1. The body now matches the summary.
- r4 `b1-futuro-conjuntivo` (body[3]): Correct: bestimmt is the criterion for the indicativo in the relative-clause lesson, so the old wording led learners to the wrong conclusion.
- r5 `b1-imperfeito-conjuntivo` (example b1-imperfeito-conjuntivo-2, distractors): Pedi ao Rui que esperassem is grammatical: the subject of the que-clause need not be the person asked. It is replaced by esperar, which is ungrammatical after que.
- r6 `b1-futuro-conjuntivo` (example b1-futuro-conjuntivo-8 distractors): Quando chover with a generic, forward-looking reading is accepted by many speakers, so chover is a second defensible answer. Chovesse is clearly wrong in this sequence; text and body[3] stay.
- r6 `b1-conjuntivo-relative` (body[0], last sentence): The statement contradicted Procurava ... tivesse. Merged with german-2 #6, using Verb im Hauptsatz instead of Hauptverb.
- r6 `b1-conjuntivo-relative` (body[2], menina): Menina means a girl, not a child of either sex.
- r1 `b1-mesoclisis` (body[0]): As written, 'dieser Verben' limited mesoclisis to dizer, fazer and trazer. The rule now covers every verb. Wording merged with german-2 #16.
- r1 `b1-conditions` (body[2]): 'genauso' could teach that Portuguese also distinguishes wenn and ob.
- r1 `b1-clitic-contractions` (body[0]): The rule said only lo, which contradicts vo-las.
- r1 `b1-clitic-placement-2` (body[1], climbing to first verb): Aprendi-o a fazer is wrong. Climbing is now restricted to voltar a and começar a, mainly after não or nunca.
- r1 `b1-clitic-placement-2` (summary): Fixed the misattached 'nie am Satzanfang' and the 'Wünsche ziehen' claim. Uses 'hängt'. Kept to two sentences.
- r1 `b1-clitic-placement-2` (body[2], end): 'Dasselbe' pointed to the article. The sentences are reordered, and 'die Rita' is not only southern.
- r1 `b1-passive` (body[0] sentence 1): 'womit' read as an instrument. Now 'Akkusativobjekt, also die Person oder Sache, mit der etwas gemacht wird'.
- r1 `b1-double-participles` (body[0], morto): morto is a participle, not 'das Passiv'.
- r1 `b1-mais-que-perfeito` (body[2], Tenho estado doente): The gloss contradicted the rule it illustrates. The sentence is split.
- r2 `b1-clitic-placement-2` (body[1], wishes and exclamations): The old rule was false for exclamations (A Rita ligou-me!) and contradicted body[2]. Only que/como trigger proclisis in exclamations. The paragraph is reworded with German-1 #3: 'Für Wünsche nimmst du', and the counterexample now …
- r2 `b1-mais-que-perfeito` (body[2], sich andauern): The reflexive ellipsis was ungrammatical German.
- r2 `b1-clitic-placement-2` (summary): 'das Pronomen' is named and the article is added ('zwischen a und dem Infinitiv'). The para/de/sem clause is dropped to stay under 300 characters, and the wish wording follows teacher-2 #2.
- r3 `b1-mais-que-perfeito` (example -7 text/translation; body[2]): Without a present anchor, 'já tinha partido' is acceptable in spoken European Portuguese, so the item had a second correct answer. Adopted the anchored sentence. In body[2] it is introduced with 'Um fünf nach acht sagst du:' to …
- r3 `b1-passive` (body[1], pattern[2]): Correct: the ser passive is normal in speech (Fui operado, foi despedido) and se is impossible for a definite person. Softened to 'bei einer bestimmten Person', because Procuram-se voluntários and Precisa-se de empregados show …
- r3 `b1-clitic-placement-2` (body[1]): 'im deutschen' for the language is a capitalisation error; now 'im Deutschen'.
- r1 `b1-haver-de` (example b1-haver-de-2, distractors): Vais ver que hei de gostar is correct European Portuguese, so it gave a second right answer. The distractors are now hás, hás a, hás que.
- r1 `b1-haver-de` (example b1-haver-de-2, noOrder): Hás de ver que vais gostar deste restaurante uses the same words, is correct and is natural. noOrder is now true.
- r1 `b1-relatives-2` (example b1-relatives-2-6, noOrder): Conheço o senhor cuja filha vive em Sintra is correct and has a normal word order. noOrder is now true.
- r1 `b1-reported-speech` (body[1]): Without an object, trennen is ungrammatical. This is the same fix as german-2 #3.
- r1 `b1-relatives-2` (body[0]): Para does not contract, so the example contradicted the rule. I merged this with german-2 #11, kept a, de and em as contracting, and avoided repeating o livro do qual.
- r1 `b1-haver-de` (pattern[1]): The old gloss was a wrong translation of Hás de gostar.
- r2 `b1-reported-speech` (examples -1 and -5, noOrder): Disse o Pedro que… and Perguntou-me a Sofia se… are good European Portuguese narrative order. Only the capital letter on the tile rules them out, and we cannot rely on the comparison being case-sensitive, so noOrder is now true …
- r2 `b1-relatives-2` (body[0], first sentence): As written, the sentence allows o colega com que almocei, which is not standard. The proposed sentence is used, with 'aber' dropped because nothing comes before it to contrast with. The next sentence now says 'für Sachen' before …
- r2 `b1-relatives-2` (examples -1 and -4, noOrder): Teacher-2 #1's case issue applies here too. No Porto fica a empresa para a qual trabalho and É de Braga o colega com quem almocei are correct European Portuguese, so noOrder is now true.
- r3 `b1-reported-speech` (body[3]): Saying se after perguntar or saber 'always' means ob is wrong: Pergunta-me se tiveres dúvidas is conditional. Used the teacher's text, with the term changed to futuro do conjuntivo (Konjunktiv Futur) to match the lesson's naming. …
- r5 `b1-reported-speech` (example b1-reported-speech-3 distractors): After a past disse, the present subjunctive is heard as a command reading, so ligue is not clearly wrong. ligar, ligares and ligado are ungrammatical in the gap.
- r5 `b1-reported-speech` (example b1-reported-speech-4 distractors): The same problem as teacher-1 #1: disse-me que espere ali is a possible spoken command reading. espere is replaced by esperares, which is ungrammatical here.
- r5 `b1-reported-speech` (body[3]): wandert nicht contradicts the alternative onde o Pedro morava; muss nicht is accurate.
- r6 `b1-reported-speech` (body[1], Vorsicht: Um Erlaubnis …): A complete sentence after a colon takes a capital letter.
- r6 `b1-reported-speech` (body[3], Achtung: Se heißt …): Complete sentence after a colon; the lesson capitalises Portuguese words at sentence start (Cujo, Pedir).
- r6 `b1-reported-speech` (body[1], Pedir heißt … / Vorsicht: Um Erlaubnis …): Both are complete sentences after a colon; capitalised. Overlaps german-1 #2.
- r6 `b1-haver-de` (body[0], Lass de nie weg: Hei ir ist falsch.): Complete sentence after a colon; matches 'Hei ohne de ist immer falsch' in body[3].
- r1 `b1-andar-ficar` (title, summary, pattern[1]): 'dabeibleiben' means persist. Used the German reviewers' 'dableiben'. Summary cut to two sentences within 300; pattern kept within 120.
- r1 `b1-cause-concession` (b1-cause-concession-5 noOrder): 'Apesar de a Inês estar cansada, foi ao ginásio.' is correct with the same tokens. Set noOrder to true; the Portuguese is unchanged.
- r1 `b1-cause-concession` (body[3]): Contradicted body[1] and example 5.
- r2 `b1-andar-ficar` (body[0]): Fixes the tense sequence and the ambiguity of 'etwas weiter', and now fits 'Ficas a jantar?'.
- r2 `b1-andar-ficar` (body[1]): 'Wie immer' contradicted the rule. Fixed with german-1 #4's word order and your 'unbetonte Pronomen' phrasing.
- r1 `b1-comparison-2` (body[2]): The rule contradicted its own singular example. Added 'meist' per teacher-2 #4, because invariable possível is also found.
- r1 `b1-verb-prepositions` (body[0]): The claim was false. Used the proposed text with 'Fall' instead of 'Satz', and dropped the now redundant 'Hier ist me die Person ...'.
- r1 `b1-comparison-2` (body[1]): German does have a Konjunktiv Futur. Added german-2's tip to translate with the Präsens.
- r1 `b1-formal-address` (summary): The contradiction is removed. Rewritten as two shorter sentences in du form, because the proposed text was about 300 characters.
- r1 `b1-formal-address` (body[3]): 'singulare' is not German.
- r2 `b1-comparison-2` (example b1-comparison-2-4, noOrder): Tão cansada estava que adormeci no sofá is grammatical emphatic EP, so noOrder must be true. Example 5 already has noOrder true (Tanto choveu que … is also possible).
- r2 `b1-comparison-2` (body[2], o mais … possível): The absolute 'ändert sich nie' contradicted the later possíveis. The rule is now limited to the fixed phrase, and the noun-article case is marked as different. Merged with german-2 #7.
- r3 `b1-ser-estar-3` (body[1]): Listing pressa among the muito nouns teaches the wrong gender. Pressa now stands in the feminine group. The useful contrast o medo vs. die Angst is added. This text is used for the merged fix of all four reviewers.
- r4 `b1-formal-address` (body[0]): The rule is about direct address, not about the title without senhor. Merged with german-1 #12.
- r4 `b1-verb-prepositions` (body[0]): With the accepted additions the paragraph exceeded 2000 characters. Three sentences were tightened (the esquecer exception and the que cross-reference, the pensar a note, and the Esqueci da chave note); it now has about 1930 …
- r5 `b1-verb-prepositions` (example b1-verb-prepositions-9, noOrder): De que é que mais gostaste na viagem? is also correct and natural in European Portuguese, so the same words allow a second order. noOrder is now true.
- r5 `b1-formal-address` (example b1-formal-address-4, translation): deine is removed. Hallo is used instead of Lieber, following the German reviewers and body[2].

## Not applied, and why

- r1 `a1-plural` (body[1], teacher-1 #8): Optional point. Barril is not more A1 than gentil, and gentil is correct and common.
- r2 `a1-gender` (body[0] spelling check, adjudicator): moça is explicitly labelled Brazilian; no change needed.
- r3 `a1-gender` (examples 1-7 distractors, teacher-2 #2): The builder requires 2 to 4 distractors, so keeping only the opposite-gender article is not possible. The os/as option serves as the clearly-wrong kind, and the similar distractor already tests gender on its own.
- r3 `a1-gender` (body[0] moça (spelling check), adjudicator): No change: moça is explicitly labelled Brazilian, and rapariga and menina are taught as European.
- r4 `a1-gender` (spelling check: body[0] moça, adjudicator): No change. moça appears only in a sentence explicitly labelled as Brazilian; both teachers agree.
- r5 `a1-gender` (body[0] (spelling check: moça), adjudicator): No change: moça appears only as an explicitly Brazilian form.
- r6 `a1-gender` (body[0], spelling flag moça, adjudicator): False alarm, as both teachers say. moça appears only inside the bracket explicitly about Brazil and is not taught as the European norm.
- r1 `a1-adjectives` (example a1-adjectives-4, teacher-2 #4): The duplication is real, but teacher-1 #3 fixes it better. It tests azuis, while -o agreement is already tested by example 1.
- r1 `a1-subject-pronouns` (-, teacher-2 #5): No point was raised, so there is nothing to change.
- r3 `a1-adjectives` (spelling check, body[0] moça, adjudicator): Moça is explicitly labelled Brazilian in the prose, so no change is needed.
- r3 `a1-address` (-, teacher-1 #8): No point raised, nothing to change.
- r3 `a1-ser` (-, teacher-1 #9): No point raised, nothing to change.
- r3 `a1-address` (-, teacher-2 #3): No point raised, nothing to change.
- r3 `a1-ser` (-, teacher-2 #4): No point raised, nothing to change.
- r3 `a1-ser` (-, german-2 #12): No point raised, nothing to change.
- r4 `a1-adjectives` (example a1-adjectives-7, teacher-2 #2): This is meant to be a meaning contrast. The required German translation (ein sehr guter Freund) rules out um amigo grande, and the body now explains the pair. No Portuguese change. Builder: confirm the gap screen shows the …
- r4 `a1-adjectives` (body[0], moça (spelling check), adjudicator): False positive. Moça is labelled as Brazilian in the prose, as both teachers note.
- r5 `a1-adjectives` (body[0], spelling flag moça, adjudicator): moça is explicitly labelled as Brazilian in the prose, as both teachers note.
- r5 `a1-adjectives` (example a1-adjectives-7, teacher-1 #3): The example is marked contrast and tests exactly this meaning difference against its German translation, which body[3] teaches. Teacher 2 found no second correct answer. Replacing the distractor with um amigos grande would remove …
- r2 `a1-present-ar` (body[2], spelling check trabalhando, adjudicator): No change. The gerund is explicitly labelled as Brazilian and southern regional and contrasted with estar a. Both teachers agree.
- r3 `a1-present-ar` (body[2] trabalhando (spelling check), adjudicator): False positive. It is labelled as Brazilian and southern regional, and estar a + infinitive is taught as the norm. Both teachers agree.
- r3 `a1-questions` (-, german-2 #2): No point raised; nothing to apply.
- r4 `a1-contractions-a-por` (body[0], german-1 #11): Doing both #11 and #12 would give 5 paragraphs, over the limit of 4. The split in #12 helps more. body[0] is about 1,150 characters and readable.
- r6 `a1-contractions-de-em` (body[1], german-2 #5): The lesson already has the maximum of 4 body paragraphs, so a split would break the build. The paragraph stays under 2000 characters.
- r1 `a1-ir` (body[2] spelling check, adjudicator): ônibus and trem are explicitly labelled Brazilian, and the European forms are taught.
- r2 `a1-ir` (body[2] ônibus, trem (spelling check), adjudicator): Both forms are explicitly labelled Brazilian next to autocarro and comboio, as both teachers note. No change needed.
- r1 `a1-irregular-1` (title and elsewhere, german-2 #1): German-1 confirms that the app consistently uses 'der presente', and Portuguese o presente is masculine. Changing it only in these four rows would break consistency across the app.
- r1 `a1-estar-a` (body[1] spelling flag 'trabalhando', adjudicator): The form is explicitly labelled Brazilian, and the remark on Alentejo and Algarve is accurate. Both teachers agree. No change.
- r2 `a1-irregular-2` (body[1], german-2 #8): Same fix as german-1 #6, whose wording was used.
- r2 `a1-estar-a` (spelling check, body[1] trabalhando, adjudicator): False positive: the form is explicitly labelled Brazilian or regional, and the European norm follows it.
- r3 `a1-irregular-2` (body[0], teacher-2 #3): The same problem is solved more simply with „mehrere Verben“ (teacher-1 #1), which avoids announcing two verbs and then adding a third.
- r3 `a1-estar-a` (-, german-1 #13): No change was proposed, so there is nothing to do.
- r3 `a1-estar-a` (body[1] trabalhando (spelling check), adjudicator): False positive: the gerund is explicitly labelled Brazilian (and regional), and estar a + Infinitiv is taught as the European norm. Both teachers agree.
- r1 `a1-gostar-de` (body[0], teacher-1 #2): Wrong for European Portuguese. The stressed forms of the verb all have open /ɔ/ (gosto /ˈɡɔʃtu/, like gostas, gosta, gostam). Only the noun o gosto has closed /o/.
- r1 `a1-numbers` (spelling check, adjudicator): No change needed. In the body, dezesseis, dezessete and dezenove are labelled Brazilian. As wrong choices in a1-numbers-2 and a1-numbers-6 they are meant to be wrong.
- r2 `a1-gostar-de` (a1-gostar-de-5 translation, german-2 #2): The reviewer calls the current sentence acceptable. 'aufwachen' keeps acordar distinct from levantar-se for learners who map words one to one.
- r2 `a1-numbers` (a1-numbers-3 translation, german-2 #5): Both German reviewers want the change. I took german-1's 'in Nummer dreiundzwanzig' because it is closer to the Portuguese.
- r3 `a1-ha` (a1-ha-6, teacher-2 #5): A farmácia está na praça is correct and natural European Portuguese. The body presents both está and fica, so the Portuguese is kept.
- r3 `a1-numbers` (spelling check flags (body[0], a1-numbers-2, a1-numbers-6), adjudicator): These are false positives. The forms are labelled Brazilian in the prose or used as wrong choices, which is intended.
- r1 `a1-days-dates` (spelling check: body[1] Maio, Dezembro, adjudicator): False positives, as both teachers say. These are holiday names (1.º de Maio, 1.º de Dezembro), which keep the capital under the 1990 agreement. The months themselves are lower case throughout.
- r2 `a1-days-dates` (body[1] spelling check (Abril, Maio, Dezembro), adjudicator): False positives, as both teachers say. These are holiday names (25 de Abril, 1.º de Maio, 1.º de Dezembro), which keep the capital under AO1990 as Portugal applies it.
- r3 `a1-days-dates` (whole lesson, german-1 #1): No point raised; nothing to change.
- r3 `a1-days-dates` (body[1], spelling check: Abril, Maio, Dezembro, adjudicator): False positives, as both teachers confirm. Under AO90 Base XIX, names of festivities keep their capital (o 25 de Abril, 1.º de Maio, 1.º de Dezembro), and ordinary month names in the lesson are already lower case.
- r1 `a2-prepositional-pronouns` (body[1], spelling flag conosco, adjudicator): No change: conosco is labelled Brazilian and contrasted with European connosco.
- r2 `a2-direct-pronouns` (body[1], ausgesprochenen Vokal, german-1 #4): Moot: the whole construir/trair passage is removed under teacher-1 #1.
- r2 `all` (quotation marks for glosses, german-2 #6): Unmarked glosses are the app-wide convention and italics are impossible (no * allowed). Quotation marks stay only where a gloss would otherwise be misread (direct-pronouns body[1], indirect-pronouns body[2]).
- r2 `a2-prepositional-pronouns` (spelling check, conosco (now body[2]), adjudicator): conosco is explicitly labelled as the Brazilian spelling next to the European connosco; no change. Both teachers agree.
- r3 `a2-prepositional-pronouns` (body[2], spelling flag conosco, adjudicator): Conosco appears only as the labelled Brazilian spelling next to European connosco. Both teachers agree, so no change.
- r4 `a2-prepositional-pronouns` (body[2] spelling check: conosco, adjudicator): False positive: the prose labels conosco as the Brazilian spelling next to the European connosco.
- r5 `a2-indirect-pronouns` (body[1], sentences on a ele / a ela, teacher-2 #1): The undoubled Dou o livro a ele is not the European norm; with a stressed pronoun the doubling is standard. I adopted only the remark about Brazilian para ele. Example 5 is unchanged.
- r5 `a2-prepositional-pronouns` (body[2], spelling flag conosco, adjudicator): conosco appears only as the labelled Brazilian spelling next to the European connosco. Both teachers agree.
- r6 `a2-prepositional-pronouns` (body[2], spelling check 'conosco', adjudicator): The flag is a false alarm. conosco is explicitly labelled as the Brazilian spelling next to the European connosco.
- r1 `all` (body, german-1 #28): Marking cited forms is a house-style decision for the whole app, not for this batch. The hardest sentences were rephrased instead.
- r1 `all` (body, german-2 #25): Same as german-1 #28: an app-wide style question. Glosses that are full sentences stay capitalised.
- r2 `a2-imperfeito` (spelling check, body[1], lendo, adjudicator): False alarm. The form is labelled Brazilian and regional, and estava a ler is given as the European standard.
- r3 `a2-perfeito-regular` (example a2-perfeito-regular-3, teacher-1 #1): The clash came from the overstated claim in body[0], which teacher-2 #1 corrects. Partir para in this sense is ordinary spoken European Portuguese, so the example is correct and stays. The everyday meaning zerbrechen is already …
- r3 `a2-imperfeito` (spelling check, lendo, adjudicator): A false positive: the Brazilian and regional use is labelled, and estava a ler is given as the European norm.
- r4 `all` (glosses without quotation marks, german-1 #18): The reviewer makes this conditional on the renderer. The lessons follow one consistent convention: the German meaning in parentheses or after 'heißt'. Adding quotation marks to a single batch would make the lessons inconsistent …
- r4 `a2-imperfeito` (spelling check, body[1] lendo, adjudicator): False positive, as both teachers say: estava lendo is labelled Brazilian and regional, and estava a ler is given as the European norm.
- r1 `a2-ja-ainda` (example a2-ja-ainda-2 noOrder, teacher-2 #6): 'O Pedro já não fumava, mas fuma' is not a natural sentence without agora or outra vez. The ordering exercise tests exactly the já não order, so noOrder stays false.
- r1 `a2-perfeito-composto` (spelling check: trabalhando (example 1), adjudicator): False positive, as both teachers say. Tenho trabalhando is a wrong choice and ungrammatical in every variety. The same applies to temos saindo.
- r2 `a2-perfeito-composto` (spelling check: example a2-perfeito-composto-1, distractor trabalhando (also temos saindo in -4), adjudicator): False positive, as both teachers say. Tenho trabalhando is ungrammatical in European and Brazilian Portuguese, so it is a valid wrong choice and is never taught as a norm.
- r2 `a2-participles` (example a2-participles-5, text and translation, teacher-2 #4): Tenho visto o Pedro no café is complete and natural in European Portuguese. The composto itself carries the repetition, which 'in letzter Zeit öfter' renders. The Portuguese is not wrong, so it stays.
- r2 `a2-participles` (-, german-2 #5): Not a point: it says there are no issues for this lesson. Nothing to apply.
- r3 `a2-perfeito-composto` (example -1 distractor trabalhando (spelling check), adjudicator): Not a spelling issue. *tenho trabalhando is ungrammatical in both varieties, so it is a valid clearly-wrong distractor, as both teachers say. The same applies to saindo in -4.
- r4 `a2-perfeito-composto` (example a2-perfeito-composto-7 text, body[2], teacher-1 #2): Eu nunca estive em Paris is natural European Portuguese, not wrong. The explicit eu also fixes the person against the distractors esteve and estiveste. Examples 1 to 4 already show subject-less sentences.
- r4 `a2-perfeito-composto` (spelling check: trabalhando in a2-perfeito-composto-1, also saindo in -4, adjudicator): False positive. Tenho trabalhando and temos saindo are ungrammatical in both European and Brazilian Portuguese and are offered only as clearly wrong choices.
- r4 `a2-futuro` (example ids (no a2-futuro-4), adjudicator): Example ids must be kept unchanged, and the gap breaks no build rule.
- r5 `a2-perfeito-composto` (example a2-perfeito-composto-1, wrong choice trabalhando (spelling check), adjudicator): False alarm, and both teachers agree. Tenho trabalhando is ungrammatical in both European and Brazilian Portuguese, so it is a valid wrong choice that never counts as correct. The lesson does not teach it as a form. The same …
- r1 `a2-imperative-polite` (body[0], german-2 #17): The gender follows the German term (der Konjunktiv), as with den imperativo. The other lessons were changed to 'den' instead.
- r1 `a2-imperative-tu` (example a2-imperative-tu-7 distractor falando, adjudicator): The spelling-check flag is a false alarm. The gerund is a valid European Portuguese form and is clearly wrong in the gap. Both teachers agree.
- r2 `a2-imperative-tu` (example a2-imperative-tu-7 distractors, teacher-2 #4): In European Portuguese the indicative can be used as an emphatic prohibition (Não falas assim comigo!), and Não falas tão alto also works as a statement, so falas risks being a second correct answer. falando is safely wrong.
- r2 `a2-imperative-tu` (example a2-imperative-tu-7, spelling flag falando, adjudicator): falando is a normal European Portuguese gerund and is clearly wrong in the gap. No change is needed.
- r3 `a2-imperative-tu` (examples a2-imperative-tu-7, wrong choice falando (spelling check), adjudicator): False alarm, as both teachers say. Falando is a normal European Portuguese gerund and has nothing to do with fato/facto. As a command after não it is clearly wrong, so it works as a distractor and needs no label.
- r3 `a2-polite-requests` (whole lesson, teacher-1 #1): No point raised, nothing to change.
- r3 `a2-imperative-polite` (whole lesson, german-1 #9): No point raised, nothing to change.
- r3 `a2-polite-requests` (whole lesson, german-2 #1): No point raised, nothing to change.
- r4 `a2-imperative-tu` (spelling check, a2-imperative-tu-7 falando, adjudicator): False alarm, as both teachers say. It is a wrong choice, not taught as a norm, and it is ungrammatical in European Portuguese.
- r5 `a2-imperative-tu` (a2-imperative-tu-7 distractor falando (spelling check), adjudicator): False positive. falando is an ordinary European Portuguese gerund that is ungrammatical in the gap, so it is a valid wrong choice. Both teachers agree.
- r1 `a2-obligation` (a2-obligation-6 distractors, teacher-1 #4): The example has contrast true. podes is a deliberate meaning contrast that body[3] teaches, and the translation settles it. precisar + infinitive without de is dispreferred in EP but not clearly wrong, so it is unsafe as a wrong …
- r1 `all` (body texts, marking mentioned words, german-1 #34): * is forbidden by the builder, and quotation marks would need an app-wide convention. Instead the stumbling sentences were rephrased locally (Leute, das mehr, für, Für pro, Danke für, Mit einer Uhrzeit).
- r1 `a2-superlatives` (spelling check, body[2] óptimo, adjudicator): False positive. óptimo is quoted on purpose as the pre-1990 spelling; the taught form is ótimo.
- r3 `a2-obligation` (example a2-obligation-1, translation, german-2 #6): bis spät arbeiten is idiomatic (german-1 found all translations natural), and abends is not in até tarde.
- r3 `a2-por-para` (body[3], split, german-1 #20): A fifth paragraph would break the 4-paragraph limit. body[3] is about 1730 characters, under the limit.
- r3 `a2-obligation` (examples a2-obligation-6 and -7 (german-2 note on cloze), adjudicator): These are the lesson's two contrast items. podes and tens de are meant to make the learner tell não podes / não tens de / não é preciso / não deves apart, as body[3] teaches, and the translation decides the answer. Kept.
- r3 `a2-superlatives` (body[2], spelling check óptimo, adjudicator): False positive: óptimo is quoted on purpose as the pre-1990 spelling next to ótimo. No change.
- r4 `a2-superlatives` (body[2] óptimo (spelling check), adjudicator): False positive: óptimo is cited deliberately as the pre-1990 form next to ótimo.
- r5 `a2-por-para` (body[3], german-2 #8): The builder allows at most 4 body paragraphs, and this lesson already has 4.
- r5 `a2-superlatives` (body[2] spelling flag óptimo, adjudicator): False positive. óptimo is quoted deliberately as the pre-1990 spelling, and both teachers confirm this.
- r1 `a2-relatives` (-, teacher-2 #9): Other reviewers found real issues in a2-relatives, so the lesson was changed.
- r2 `a2-indefinites` (examples 6 and 7, focus and distractors, teacher-1 #5): The current items are not wrong. The noun (dias / dia) stays visible, so the proposed chunks would still be decided by agreement. Portuguese is only changed when it is wrong.
- r3 `a2-saber-conhecer` (-, teacher-2 #5): No change proposed. The German reviewers' points on this lesson are decided separately.
- r3 `a2-ficar` (-, teacher-2 #6): No change proposed. The other reviewers' points on this lesson are decided separately.
- r4 `a2-ficar` (body[1], german-2 #7): The paragraph teaches ficar + adjective = „werden“. Translating with „war“ would hide that, and body[3] explains the ambiguity of „war“. The reviewer accepts keeping „ist … müde geworden“.
- r2 `b1-conjuntivo-wishes` (-, teacher-1 #3): No change proposed.
- r2 `b1-conjuntivo-impersonal` (-, teacher-1 #5): No change proposed.
- r2 `b1-conjuntivo-impersonal` (-, teacher-2 #7): No change proposed.
- r1 `b1-imperfeito-conjuntivo` (example 7, teacher-2 #10): Without nós the distractor percebessem becomes a correct answer. The explicit nós is acceptable in European Portuguese.
- r2 `b1-imperfeito-conjuntivo` (example b1-imperfeito-conjuntivo-7 translation, german-2 #15): German-1 confirms the present is the natural German after damit. The past 'verstanden' would also nudge learners towards the distractor percebemos. The Portuguese tense is taught through the main verb, not through the German.
- r2 `b1-conjuntivo-relative` (body[1], moça (spelling check), adjudicator): Moça is explicitly labelled Brazilian in the prose, which is acceptable. No change.
- r3 `b1-conjuntivo-relative` (spelling check: moça, adjudicator): No change needed: the word is clearly labelled Brazilian.
- r4 `b1-conjuntivo-conjunctions` (body[0], german-2 #2): The lesson already has four paragraphs, the build maximum. The paragraph stays within 2000 characters.
- r4 `b1-conjuntivo-relative` (spelling check, body[3] moça, adjudicator): The flag is a false positive: moça is explicitly labelled as Brazilian.
- r5 `b1-conjuntivo-conjunctions` (body[0], german-1 #1): The lesson already has the maximum of 4 body paragraphs, so body[0] cannot be split. Its readability is improved instead through german-1 #2.
- r5 `b1-conjuntivo-relative` (body[2] (formerly body[3]), spelling flag moça, adjudicator): No change. The prose explicitly labels moça as Brazilian, and rapariga is taught as the European norm.
- r6 `b1-futuro-conjuntivo` (whole lesson, teacher-2 #3): Teacher 1 #1 and #2 found real problems in this lesson.
- r6 `b1-conjuntivo-relative` (body[2], spelling check moça, adjudicator): The flag is a false alarm: moça is explicitly labelled as Brazilian.
- r7 `b1-conjuntivo-relative` (body[2], spelling flag moça, adjudicator): False positive. moça is explicitly labelled as the Brazilian word.
- r1 `b1-mesoclisis` (example b1-mesoclisis-7 translation, german-2 #20): The original is idiomatic German and mirrors sem falar. 'vorher ... gesprochen zu haben' adds meaning that is not in the Portuguese.
- r2 `b1-conditions` (body[0], gloss of se tivesse sabido, teacher-2 #1): German wissen needs an object here. Es adds a pronoun just as das does, and wenn ich das gewusst hätte is the idiomatic gloss. The German reviewers did not object.
- r1 `b1-clitic-placement-2` (examples, teacher-2 #4): The lesson already has the maximum of 8 examples. The case is covered in body[0] and body[2].
- r1 `b1-gerund` (spelling check flags, adjudicator): Falando, fazendo and indo are gerunds quoted as forms in a lesson about the gerund, and the Brazilian use is labelled. Nothing changes.
- r3 `b1-gerund` (spelling check, adjudicator): indo, falando and fazendo are gerunds cited in a lesson about the gerund. Brazilian uses (dormindo, correndo, chovendo) are labelled. No change.
- r4 `b1-gerund` (spelling check flags on pattern[1] and body[0] (indo, falando, fazendo), adjudicator): False positives. These are gerund forms (and the ending -indo) cited in a lesson on the gerund, and every Brazilian or regional use is labelled. No change needed.
- r5 `b1-relatives-2` (body[0], der Grund, aus dem, german-1 #4): Correct German, and in the grammar explanation it deliberately mirrors pela qual, as German-2 #4 notes.
- r5 `b1-gerund` (spelling check: indo, falando, fazendo, adjudicator): False alarm: these are gerunds cited in a lesson about the gerund, and the Brazilian use is labelled.
- r7 `b1-haver-de` (-, german-1 #6): No point raised.
- r7 `b1-relatives-2` (-, german-2 #3): No point raised.
- r7 `b1-gerund` (spelling check: pattern[1] indo; body[0] falando, fazendo, indo, adjudicator): False positives. These are the gerund endings and forms the lesson teaches. The Brazilian progressive uses are labelled as Brazilian or regional, so no change is needed.
- r1 `b1-andar-ficar` (spelling check: estudando in body[3] and ex. 1 distractor, adjudicator): Labelled Brazilian/regional in prose. As a distractor it is wrong by design for the European norm.
- r2 `b1-andar-ficar` (body[3], example 1 (estudando), adjudicator): Spelling flag: the gerund is labelled as Brazilian/regional in the prose and is meant to be wrong as a distractor. Kept as is.
- r3 `b1-andar-ficar` (pattern[2], german-1 #2): The line is already exactly 120 characters, and the proposal would make it 137. The summary already gives 'später, schließlich' and 'mit não'.
- r3 `b1-andar-ficar` (body[3]; example b1-andar-ficar-1 distractor, adjudicator): Both spelling-check flags on estudando are fine. In the body it is explicitly labelled Brazilian or regional. As a wrong choice it is the intended error under the EP norm (both teachers agree).
- r2 `b1-verb-prepositions` (body[0], split paragraph, german-1 #6): The lesson already has 4 body paragraphs, the builder's maximum. After the edits the paragraph is about 1880 characters, still within the limit.
- r3 `b1-comparison-2` (whole lesson, german-2 #6): No correction proposed; nothing to change.
- r4 `b1-ser-estar-3` (-, teacher-1 #3): No point raised; nothing to change.
- r4 `b1-comparison-2` (example b1-comparison-2-2, teacher-1 #4): No change to the row needed: noOrder false is right, since there is no second order. String comparison is a matter for the app's checker and is passed on as a note.
- r4 `b1-ser-estar-3` (-, teacher-2 #5): No point raised.
- r4 `b1-formal-address` (-, teacher-2 #6): No point raised.

## Sounds and spelling (#738)

The 12 lessons of the first level (tagged `pronunciation`) were made the same way, after ≈ B1: a syllabus of the
sounds of European Portuguese and how they are written (the plan's P10), a draft with a guide for these lessons (every
example a word or short phrase with its IPA; the gap asks for the spelling and its wrong answers are spellings a
learner who writes what they hear would produce, never a pre-1990 or Brazilian spelling), the four reviewers and the adjudicator in rounds until no blocking point was left (the German explanations compare
the sounds with German ones: sch, the j of Journal, the Zäpfchen-R), and the cross-check with `pt-grammar`. Both
German reviewers read the level name „Laute und Schreibung“ (no blocking point).

| Lessons | Rounds | Points per round: applied (blocking) / rejected |
|---|---|---|
| sounds-ipa, sounds-stress, sounds-weak-a, sounds-weak-e | 5 | r1: 104 (19) / 2; r2: 41 (3) / 1; r3: 45 (4) / 1; r4: 36 (1) / 3; r5: 34 (0) / 2 |
| sounds-weak-o, sounds-open-closed, sounds-nasal, sounds-nasal-diphthongs | 3 | r1: 91 (5) / 3; r2: 49 (2) / 2; r3: 24 (0) / 1 |
| sounds-s-z-x, sounds-lh-nh-ch, sounds-l-r, sounds-diphthongs | 7 | r1: 97 (3) / 0; r2: 47 (3) / 0; r3: 50 (3) / 0; r4: 23 (1) / 1; r5: 31 (3) / 0; r6: 29 (2) / 2; r7: 27 (0) / 0 |

In all: 728 points applied (49 of them blocking), 18 rejected. The last round of every row had no blocking point.

Blocking corrections (applied):

- r1 `sounds-ipa` (body[1]): Only the closed stressed e becomes /ɐ/ before a palatal. Open e stays /ɛ/, as in velho /ˈvɛʎu/. The old rule taught a false pronunciation.
- r1 `sounds-ipa` (body[0]): The absolute 'always sch' contradicted /uz/ and /ʒ/ just before it. Merged with the other three reviewers' points: sch at the end of a sentence and before voiceless consonants, with the example os livros /uʒ ˈlivɾuʃ/.
- r1 `sounds-weak-a` (sounds-weak-a-7 reading): The nasal diphthong in muito needs a nasal glide, consistent with /ɐ̃j̃/ and /õj̃/ elsewhere in the app.
- r1 `sounds-weak-a` (sounds-weak-a-6): Without a time word, falámos is also a correct answer. 'Hoje em dia' rules out the past. The translation is 'Heutzutage', since hoje em dia means nowadays.
- r1 `sounds-ipa` (body[0], body[2], body[3]; sounds-weak-a body[0]): Fixed the gender error and uses 'die Lautschrift' throughout, as in the title, also in the last sentence of body[3]. Took german-2 #7's point that a transcription cannot fit a video.
- r1 `sounds-stress` (title): Wrong comma before 'und'.
- r1 `sounds-weak-a` (body[1]): Banane has two a, not three. Factual error.
- r1 `sounds-weak-e` (body[2]): Wrong word, and a misleading claim: die Rita is colloquial throughout the German-speaking area.
- r1 `sounds-ipa` (body[2], body[3]): Gender error fixed with 'die Lautschrift', not 'Umschrift', to match the title and german-1.
- r1 `sounds-stress` (body[1]): Comma error and an overlong sentence. Used german-1's split version.
- r1 `sounds-weak-a` (body[0]): Gender error fixed with 'die Lautschrift'.
- r2 `sounds-stress` (pattern[1]): Correct: plurals in -res/-zes (flores, mulheres) are stressed on the penultimate syllable, so only the nasal plurals keep final stress. The proposed line has more than 120 characters. Shortened and merged with german-1 #7 and …
- r2 `sounds-stress` (pattern[2]): The arrow was reversed and wrong for país, falámos and chá. The proposed line has more than 120 characters, so it is shortened to 'Betonung gegen die Regel → Akzent: …' (116 characters).
- r2 `sounds-weak-e` (pattern[1], body[2], body[3]): The lesson defined schwaches e as /ɨ/ and then called /i/ a schwaches e. It now uses unbetontes e consistently for the spelling. The pattern line has 113 characters.
- r3 `sounds-weak-e` (body[3]): The rule was false and would produce *Chamo-me a Rita. Applied with 'zum Beispiel', since these are not the only article-less contexts.
- r3 `sounds-weak-e` (pattern[1], pattern[2]): The pattern stated a false rule for ex-. The proposed line was over 120 characters, so the line now ends with en-/em- and the /i/ case (educado) opens pattern[2] (118 and 107 characters).
- r3 `sounds-ipa` (body[1]): 'der oder das' is a false equivalence (o sol, die Sonne).
- r3 `sounds-weak-e` (pattern[1]): Same as teacher-2 #1, split across pattern[1] and pattern[2] for length.
- r4 `sounds-ipa` (body[1], velho /ˈvɛʎu/ (note by german-1)): German-1 is right. In Lisbon, the norm this lesson declares, the stressed e before a palatal is /ɐ/ in velho too: /ˈvɐʎu/. The contrast taught a wrong Lisbon form. Changed it to 'betontes e', with tenho and velho as examples.
- r1 `sounds-nasal` (body[0]): Fixed the miscount using german-1 #30 wording (Erstens/Zweitens).
- r1 `sounds-weak-o` (body[1]): In Portugal olhar is /ɔˈʎaɾ/, so it moves to the /ɔ/ list. Unstressed closed /o/ is now tied to ou. Wording merged with german-1 #9/#10 and german-2 #4/#5.
- r2 `sounds-open-closed` (body[0] /ɔ/): Lisbon /ɔ/ is at least as open as the o in 'Sonne'; telling learners to round more pushes them towards /o/. Used teacher-2's shorter wording.
- r1 `sounds-s-z-x` (body[0], body[3]): Same issue as teacher-2 #1 and german-2 #1. The voiced s anchors are now marked as northern, southern learners get their own note, and the anchor is English zoo or northern Rose plus a larynx check. The reisen/reißen pair is …
- r2 `sounds-lh-nh-ch` (body[1]): The rule was wrong. Merged with teacher-2 #3: encher and related words, plus en- formations from ch words (encharcado from charco), keep ch.
- r2 `sounds-diphthongs` (body[3]): 'es kann auch sein' was misreadable. Quotation marks added and merged with teacher-2 #5.
- r3 `sounds-diphthongs` (pattern[2]): The line read as a false general rule. Proposed text exceeded 120 characters, so eu/éu moved to pattern[0], pattern[1] now says oi → meist /oj/, and pattern[2] says: in einzelnen Wörtern auch oi ohne Akzent → /ɔj/: joia, comboio, …
- r4 `sounds-lh-nh-ch` (body[1], viola sentence): In Portugal the orchestral viola is viola d'arco; violeta is only a dictionary synonym. Merged with the German reviewers' wording (german-1 #7, german-2 #3).
- r5 `sounds-s-z-x` (body[1]): 'immer mit de' is a false rule: bare 'Gosto.' and 'gosto que…' take no de. The rule now applies only before a noun or infinitive, which is accurate and teachable.
- r5 `sounds-lh-nh-ch` (body[1]): Same false rule, same fix. The German translation from german-1 #6 is added here too.
- r5 `sounds-s-z-x, sounds-lh-nh-ch` (body[1]): Valid point; used teacher-1's clearer wording (vor einem Substantiv oder Infinitiv).
- r6 `sounds-l-r` (body[3], last sentence): The rule as stated produced rrua in a rua. Now limited to the word interior, and word-initial r is stated explicitly.
- r6 `sounds-lh-nh-ch` (body[0]): The contradiction with sounds-s-z-x is fixed: s/z leave the e closed, x changes it (teacher-2 #3 confirms the rule). 'geschlossen' replaced by 'ein geschlossenes /e/' to avoid a clash with /ɐ/.

Not applied, and why:

- r1 `sounds-ipa` (body[1], german-2 #13): The English wet example is gone; teacher-2 #2 replaces it with German au.
- r1 `sounds-ipa` (body[0] spelling flag Janeiro, adjudicator): Part of the place name Rio de Janeiro, so the capital is correct.
- r2 `sounds-ipa` (body[0], spelling-check flag Janeiro, adjudicator): False positive: Janeiro is part of the place name Rio de Janeiro, so the capital is correct. Only the month is written janeiro. Both teachers agree.
- r3 `sounds-ipa` (body[0], spelling check, adjudicator): Janeiro is part of the city name Rio de Janeiro, so the capital is correct (both teachers agree).
- r4 `sounds-ipa` (spelling check, body[0] Janeiro, adjudicator): False positive. It is part of the city name Rio de Janeiro, not the month; both teachers agree.
- r4 `sounds-weak-a` (spelling check, body[0] acção, adjudicator): False positive. It is quoted on purpose as the former spelling next to ação.
- r4 `sounds-weak-e` (spelling check, body[2] recepção, adjudicator): False positive. It is quoted on purpose as the former spelling next to receção.
- r5 `sounds-ipa` (spelling check (all four lessons), adjudicator): All four flags are false alarms, as both teachers say. Rio de Janeiro is a place name, econômico is labelled Brazilian, and acção and recepção are labelled as pre-1990 spellings.
- r5 `sounds-ipa` (body[0] s passage and new pattern[3], teacher-2 #2): Each sound is described in German words where it appears (sch, j in Journal, z in zoo), and the text already points ahead. Moving the passage would push body[2] to the 2000-character limit, and pattern is capped at 3 lines. …
- r1 `sounds-weak-o` (examples -7, -9, teacher-1 #4): These are contrast examples built on the minimal pair. The learner hears the audio, which ends in /u/ or /ɐ/, and sees the translation. The body explicitly trains this (Hör auf das Wortende). The partner form is the point of the …
- r1 `sounds-nasal-diphthongs` (examples -3, -4, teacher-1 #10): Same as teacher-1 #4. These are contrast examples where the audio and the translation decide, and body[2] tells the learner to listen to the ending.
- r1 `sounds-open-closed` (body[2] gênero (spelling check), adjudicator): gênero is explicitly labelled Brazilian next to the European género. No change needed.
- r2 `sounds-weak-o, sounds-nasal-diphthongs` (examples -7, -9, -3, -4 distractors, teacher-2 #1): These are the lessons' contrast items: by design the visible translation decides between the minimal pair. Replacing the paired word with a misspelling would remove the contrast being taught.
- r2 `sounds-open-closed` (spelling check: gênero, adjudicator): False positive: the form is explicitly labelled Brazilian (teacher-2 says the same).
- r3 `sounds-open-closed` (body[2], spelling flag gênero, adjudicator): False positive: gênero appears only in a parenthesis labelled Brazilian. The lesson teaches the European género. No change.
- r4 `sounds-diphthongs` (body[1], 'obwohl das o offen bleibt', german-2 #5): In Portugal, paroxytone éi (ideia) is /ɐj/, not open, so 'der Vokal' would teach something wrong. After teacher-1 #4 the clause concerns ói only; reworded as 'auch wenn das o offen ist'.
- r6 `sounds-s-z-x` (body[1], german-1 #3): The gosto note is removed (german-2 #1). 'Nomen' is now the only term left in these lessons.
- r6 `sounds-lh-nh-ch` (body[1], german-1 #9): The note is removed (teacher-2 #4 / german-2 #4).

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

Reviewed together with `pt-grammar` (see its REVIEW.md, which describes the drift between the two packs that this round removed). German-only fixes: the roles in *a1-address* (waiters call young women *a menina*), the *velho* / *espelho* readings in *sounds-ipa* and *sounds-lh-nh-ch*, „der … do conjuntivo“ throughout b1, and several translations.

## Corrections carried over from the English pack (2026-12-31)

23 texts of `pt-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 15 made the same statement and were corrected, 8 did not. A fresh agent then reviewed the decisions of all
German-explained Romance packs together (4 changed, 1 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.
