# Russian grammar explained in English: review notes (#714)

`humanReviewed: false`. The 61 lessons of ≈ A1–A2 were written for qinqin by an AI model and **reviewed by agents
acting as native-speaker teachers, not yet by a person**; the manifest's attribution and notice say so. The owner
reviews and corrects them later, in use. Licence: CC BY 4.0 (`LICENSE`).

## How it was made

1. **Syllabus (the builder, 2026-12-20).** 61 grammar points in qinqin's own selection and order (31 at ≈ A1, 30 at
   ≈ A2), each with a short content brief; no textbook, website or ТРКИ publication was used. ≈ B1 (about 30 more
   points: чтобы, the conditional with бы, если, indirect questions with ли, carrying verbs нести/носить, prefixed
   motion in full, себя and друг друга, кто-то/кто-нибудь, никто не, participles and gerunds to recognise, the passive)
   follows in a later change.
2. **Draft.** Sixteen chunks of four points were drafted by an AI model (Claude) with a writing guide: stress rules,
   whole-word gaps whose wrong answers must be wrong, one or two contrast examples per lesson, the build's limits.
3. **Dictionary check.** Every stressed word (examples, titles, summaries, patterns, explanations) was compared
   with the stressed forms of the OpenRussian export (`Badestrand/russian-dictionary` @ `50e210c`, CC BY-SA 4.0; used
   for checking only, nothing of it is in the pack). The differences went to the teachers and the adjudicator with
   every round.
4. **Two teachers, independently** (`claude -p --effort high`, no tools), with each chunk in full:
   - `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ to adults, ТРКИ elementary to
     first level (A1–B1), strict about stress, ё and natural register;
   - `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to
     German- and English-speaking adults and writes graded readers; checks the English translations and false
     friends as well as the Russian.
5. **Adjudicator** (`ru-adjudicator`: the head of an РКИ department at a Moscow university), who saw both reviews,
   the dictionary check and the builder's hard facts (the build's limits and rules) and decided every point, then
   returned the corrected lessons.
6. **Applied and checked** by the builder: the build (`scripts/build-grammar-pack.mjs --pack ru`, including the
   stress rule of `checkStress`) after every round, and a new round of both teachers and the adjudicator on every
   chunk until a round had **no blocking point** (rounds 2 to 9; the A2 chunk with the instrumental and the pronouns
   took nine).
7. **Cross-check with the German pack.** `ru-grammar-de` was written from these lessons and reviewed again by the
   same teachers (as teachers of German speakers), who changed some Russian examples there. The adjudicator compared
   every difference: four were real problems here and took the German pack's Russian (`a1-pronouns-4`: the
   capital Вы gave the answer away against lower-case choices; `a1-numbers-7`: the gap now tests три я́блока;
   `a2-po-4`: по суббо́ту is a real construction, so it is no wrong answer; `a2-imperative-5`: Сади́ться! is a
   possible command), and one change here went the other way (the dash in Ива́н — врач?). The chunks with them had
   another round each until no blocking point was left. The other differences are equally good choices and stay.

## Rounds

| Lessons | Rounds | Points per round: applied (blocking) / rejected |
|---|---|---|
| a1-gender, a1-eto, a1-pronouns, a1-questions | 6 | r1: 23 (2) / 1; r2: 6 (1) / 1; r3: 6 (0) / 0; r4: 5 (1) / 3; r5: 3 (1) / 0; r6: 4 (0) / 0 |
| a1-plural, a1-possessives, a1-adjectives, a1-present-1 | 2 | r1: 14 (2) / 0; r2: 8 (0) / 0 |
| a1-present-2, a1-present-stems, a1-negation, a1-prep-location | 2 | r1: 25 (9) / 0; r2: 11 (0) / 2 |
| a1-v-or-na, a1-prep-about, a1-acc-things, a1-acc-direction | 3 | r1: 18 (0) / 0; r2: 7 (2) / 0; r3: 9 (0) / 0 |
| a1-here-there, a1-u-menya-est, a1-net-gen, a1-pronoun-objects | 2 | r1: 17 (6) / 0; r2: 11 (0) / 2 |
| a1-numbers, a1-time, a1-past, a1-future-budu | 3 | r1: 18 (1) / 1; r2: 15 (0) / 1; r3: 9 (0) / 1 |
| a1-modal, a1-mozhno-nado, a1-reflexive, a1-nravitsya | 3 | r1: 24 (3) / 1; r2: 14 (1) / 1; r3: 2 (0) / 2 |
| a1-adverbs, a1-conjunctions, a1-with, a2-prep-plural | 4 | r1: 24 (5) / 0; r2: 17 (0) / 1; r3: 10 (2) / 1; r4: 10 (0) / 2 |
| a2-acc-people, a2-gen-of, a2-gen-prepositions, a2-gen-plural | 3 | r1: 29 (8) / 1; r2: 19 (2) / 1; r3: 10 (0) / 2 |
| a2-quantity, a2-dative-to, a2-dative-feel, a2-po | 5 | r1: 33 (12) / 2; r2: 20 (2) / 1; r3: 12 (1) / 2; r4: 13 (0) / 1; r5: 6 (0) / 3 |
| a2-instr-role, a2-instr-means, a2-instr-place, a2-pronoun-cases | 9 | r1: 29 (8) / 0; r2: 13 (1) / 3; r3: 12 (1) / 1; r4: 9 (1) / 1; r5: 12 (2) / 1; r6: 10 (2) / 1; r7: 10 (4) / 1; r8: 5 (2) / 3; r9: 6 (0) / 1 |
| a2-adj-cases, a2-svoy, a2-aspect, a2-aspect-past | 2 | r1: 22 (4) / 2; r2: 12 (0) / 0 |
| a2-aspect-future, a2-aspect-pairs, a2-imperative, a2-idti-hodit | 4 | r1: 28 (4) / 0; r2: 11 (2) / 1; r3: 12 (0) / 1; r4: 3 (0) / 0 |
| a2-ehat-ezdit, a2-hodil-byl, a2-motion-prefixes, a2-short-adj | 6 | r1: 27 (12) / 0; r2: 15 (3) / 0; r3: 12 (3) / 0; r4: 12 (1) / 0; r5: 11 (1) / 0; r6: 6 (0) / 0 |
| a2-comparative, a2-superlative, a2-kotoryi, a2-dates | 3 | r1: 27 (3) / 1; r2: 19 (4) / 1; r3: 7 (0) / 3 |
| a2-time-expr | 3 | r1: 16 (0) / 0; r2: 8 (2) / 0; r3: 6 (0) / 1 |

In all: 812 points applied (121 of them blocking), 55 rejected. The last round of every row had no blocking point.

## By hand (the builder)

- `a1-conjunctions` (round 2): a one-letter gap (а) occurs inside other words, which the build refuses; the gaps
  became а Ива́н and а ко́фе, with the same wrong answers. Round 3 and 4 re-checked them.
- `a2-short-adj` (round 3): the summary was over the build's 300 characters; shortened without changing its content.
  Rounds 4–6 re-checked it.
- **Unstressed prepositions** (round 7): обо, надо, подо, передо, изо, ото lean on the next word and carry no stress
  mark (обо мне, передо мной). The first rule asked for a mark on every word of two vowels, so the reviewers had
  written these forms around; the builder's rule and the reviewers' instructions were changed, and round 7 wrote them
  back in (`a2-instr-place`, `a2-pronoun-cases`).
- **Key words** (after the review): the grammar contract's rule that lessons listing vocabulary name no key words
  (pronouns, question words, numbers, times, verb lists) removed them from 11 lessons; быть and есть (also "to
  eat") name no lesson, and на, с and до are not key words of the time expressions. The zh/ja rule that a
  non-contrast gap contains the key word does not fit Russian (a gap holds an inflected form, свою for свой).

## Dictionary differences that stay

All of them are homographs, and both teachers and the adjudicator confirmed the pack's stress in each round:
в сре́ду (Wednesday; среду́ is the accusative of среда́ "environment"), кому́ (ко́му is the dative of ком "lump"),
в аэропорту́ (locative; аэропо́рту is the dative), на́шей (наше́й is a form of another word), Ма́ши (Masha's; маши́ is the
imperative of маха́ть).

## Blocking corrections (applied)

Each line: the round, the lesson, where, and the adjudicator's reason.

- r1 `a1-pronouns` (summary): Capital Вы for the plural states a wrong spelling rule and contradicts body[2]. Fixed with T1's wording.
- r2 `a1-eto` (example a1-eto-3, distractors): Этот used on its own as a pronoun ('this one') is normal when pointing: Этот — мой брат. That gives the gap a second correct answer. Эта and Эти cannot agree with брат, so they are clearly wrong. The answer Это still checks that …
- r4 `a1-eto` (example a1-eto-2 (text, reading, translation)): Что это? Это кошка. is natural for an unidentified thing, so the distractor Что was a second correct answer. With a named pet (Мурка, наша кошка) only Кто fits. Focus Кто still occurs once and the stress marks are checked.
- r5 `a1-questions` (body[0]; a1-questions-5 text and reading): Between two nominative nouns the written norm has a dash, in questions too. a1-eto has just taught this, so 'Ива́н врач?' contradicted it. The dash now appears in body[0] and in example 5. The focus 'Да' still occurs exactly …
- r1 `a1-present-1` (body[0]): The rule as written was false for писа́ть, спать, дава́ть etc. Merged with teacher-2 #6: the rule is limited to the чита́ть type, with counterexamples and the advice to learn the я and ты forms. Now resolved.
- r1 `a1-present-2` (summary): They говоря́т has я, not и, so the summary misstated the rule. 'Change or add' also covers the extra л in люблю́.
- r1 `a1-present-2` (body[0]): The ending of чита́ют is written with ю. The text named the wrong letter.
- r1 `a1-present-2` (body[1]): Without the spelling rule after ж ш ч щ, a learner following the lesson writes видю. The note now comes after all the consonant changes so it also covers прошу́ and плачу́. The example of а in the они́ form is учи́ть, a verb in …
- r1 `a1-present-stems` (summary, body[0]): 'The usual endings' leads learners to write живю and пишю, so the rule was false as stated. Teacher 2's note that ю stays after a vowel or ь (пью, даю́) was added. The summary was split into two sentences so it reads clearly.
- r1 `a1-prep-location` (example a1-prep-location-2 distractors): 'Папа сейчас на работу' is natural ellipsis, which gives a second correct answer. Работой is unambiguously wrong here.
- r1 `a1-prep-location` (example a1-prep-location-2): The second option was chosen: the sentence stays and the distractors change. 'Сидит на работе' adds a colloquial shade ('stuck at work').
- r2 `a1-acc-things` (body[2], first sentence): 'Only for the object' is a false rule and contradicts the next lesson, where в/на take the accusative for direction.
- r2 `a1-acc-direction` (example a1-acc-direction-4): Мы едем в Москве (driving around inside the city) is natural Russian, so the cloze had two right answers. The question куда? forces the accusative. Focus в Москву occurs once.
- r1 `a1-u-menya-est` (body[2]): 'у его́ is always wrong' is false (у его́ бра́та). Now: when he, she or they are the owner it is у него́, у неё, у них, with a preview of у его́ бра́та. Merged with teacher-2 #2.
- r1 `a1-net-gen` (body[1]): окно́ → окна́ and сестра́ → сестры́ were given as stress shifts, but the stress does not move. Rewritten with real shifts (стол, слова́рь) and a warning about the plural stress.
- r1 `a1-net-gen` (pattern[2], body[1]): A gender-based rule gives wrong forms for па́па and дя́дя. The pattern now goes by example words with па́па, and body[1] now goes by noun ending (teacher-2 wording) and mentions па́па and де́душка.
- r1 `a1-numbers` (summary, pattern[2]): 'пять and above' is false for 21–24 and contradicts the body. The summary now says пять to два́дцать and that the last word decides. Pattern[2] reworded with 'to' instead of an ellipsis.
- r1 `a1-mozhno-nado` (body[2]): The absolute claim was false: Не на́до крича́ть! is an everyday 'don't'. The duties meaning is now limited to plans and duties, and the request use is added. A rule or ban is always нельзя́. Merged with teacher-1 #6.
- r1 `a1-nravitsya` (body[2], last sentence): The old rule contradicted Я люблю́ in the same paragraph. The new sentence limits the rule to нра́вится and explains the distractor нра́влюсь. Merged with teacher-2 #11.
- r2 `a1-reflexive` (pattern[2], body[2]): The long цц is correct, but the proposed square brackets are forbidden by the build, so the transcription is written without brackets as 'a long цца'.
- r1 `a1-adverbs` (examples a1-adverbs-4 distractors): «Вы понимаете английский?» is normal Russian, so «английский» was a second correct answer. Replaced it with «английском», which is clearly wrong.
- r1 `a1-conjunctions` (examples a1-conjunctions-4): «хочет гулять, потому что идёт дождь» is a possible sentence. With «у неё нет времени», only но fits. This also brings in the perfective погулять.
- r1 `a1-with` (body[0]): The old rules produced *с Машой, *с мужом and *с матем. Teacher-1's corrected rules are used, with ма́ма → с ма́мой kept.
- r3 `a2-prep-plural` (body[1], irregular plurals): Correct: prepositional plural is о де́тях, stressed on the stem; the dictionary flag is right.
- r1 `a2-gen-of` (example a2-gen-of-1 distractors): Э́то дом бра́ту (dative of recipient) is defensible, so the gap had a second correct answer. Replaced it with брате.
- r1 `a2-gen-of` (body[1], г said like в): The rule was false for мно́го, до́рого and similar words. It is now limited to the endings of adjectives and possessives.
- r1 `a2-gen-prepositions` (body[0], pronouns with н-): The rule was false for я, ты, мы, вы. Now only его́, её, их take н-. Wrote 'have no н-' because меня́ does change from я.
- r1 `a2-gen-plural` (summary): The summary implied нет always takes the plural. Now нет is plural only for 'more than one'. Also added нет бра́та (genitive singular) to body[0].
- r1 `a2-gen-plural` (body[1], first sentence): The rule gave *недел. Added неде́ль, and the exceptions дя́дей and тётей. The -я sentence now comes after the inserted-vowel sentence so 'this' still refers correctly.
- r2 `a2-acc-people` (body[1], sentence on па́па/дя́дя/Ми́ша): As written, it implies feminine agreement (мою́ па́пу). Only the noun declines like a feminine noun. Modifiers stay masculine animate (моего́ дя́дю).
- r2 `a2-gen-plural` (body[1], neuter nouns in -е): The rule was false: полоте́нце → полоте́нец, пла́тье → пла́тьев, се́рдце → серде́ц. It is now limited to мо́ре and по́ле.
- r1 `a2-quantity` (body[1], uncountable nouns): The rule contradicted itself on money. Money is now genitive plural (де́нег) and milk replaces it as the mass-noun example. Same as teacher-2 #1.
- r1 `a2-quantity` (body[1], money): Same fix as teacher-1 #1.
- r1 `a2-dative-to` (body[0], -у/-ю rule): The hard/soft rule predicted *врачю. Now -ю after -ь/-й and -у after any other consonant, including ж ч ш щ. Uses teacher-2's fuller wording.
- r1 `a2-dative-to` (body[0] and pattern[0], masculine in -а/-я): Masculine nouns in -а/-я (па́па, де́душка) take -е; now in body and pattern. Pattern[0] shortened to fit 120 characters, with чему́? added as proposed.
- r1 `a2-dative-to` (body[0]): Both errors fixed (see teacher-1 #5 and #6). Changed the sentence order so -ия comes before the general -а/-я rule and Мари́я no longer contradicts it.
- r1 `a2-dative-to` (pattern[0]): The proposed line was 133 characters. Condensed to 114: кому́? чему́? -у/-ю (masculine) ... -и (-ия, feminine -ь).
- r1 `a2-dative-feel` (example a2-dative-feel-2 distractors): Ивана интере́сно чита́ть is grammatical (Ivan as an author), so it was a second correct answer. Distractors are now Иван, Иваном. Same as teacher-2 #11.
- r1 `a2-dative-feel` (body[2], холо́дный): Wrong stress. The adjective is холо́дный; only the predicative хо́лодно is stressed on the first syllable. The dictionary flag was right.
- r1 `a2-dative-feel` (example a2-dative-feel-2): Same as teacher-1 #7.
- r1 `a2-po` (body[0], Маши́на): Ма́шина means Masha's; the car is маши́на. The dictionary flag was right. Same as teacher-2 #14.
- r2 `a2-quantity` (body[0]): The rule '1 + nominative' was also applied to objects, which is false (одну́ кни́гу). The first sentence now limits the nominative to the subject. The object sentence now notes that 21, 31… follow оди́н. Merged with teacher-2 #1.
- r3 `a2-dative-feel` (summary, body[2], body[0]): The rule as written is false and leads to мне ра́до or мне уста́ло. Both proposals are applied, with я lower-cased inside the parentheses. Body[0] is also narrowed to 'feelings like these', so it no longer states the general rule.
- r1 `a2-instr-role` (body[0], adjective endings): The rule did contradict its own examples. T1's parenthetical is itself wrong: ру́сской and большо́й keep -ой. The text now uses T2's spelling-rule framing: -им after к, г, х, ж, ш, ч, щ, and -ей only for unstressed feminine after …
- r1 `a2-instr-role` (body[0], noun endings): Merged with teacher-2 #2. This is a real rule error, so it is blocking. Added муж — му́жем next to the stressed врачо́м so the stress condition is visible.
- r1 `a2-instr-role` (body[2]; example a2-instr-role-7 text/reading): A dash is the norm between two nominative nouns. Added Он врач to show that a pronoun subject takes no dash.
- r1 `a2-instr-place` (body[2]): Merged with teacher-2 #7, including the 'follow' meaning (Иди́ за мной). As written, the rule would mark correct Russian as wrong.
- r1 `a2-instr-role` (body[0], adjective sentence): Merged with teacher-1 #1. Added the unstressed -ей condition after ж, ш, ч, щ.
- r1 `a2-instr-role` (body[2]; example a2-instr-role-7): Same as teacher-1 #3. 'A dash replaces is' was narrowed to nouns, with a pronoun counterexample.
- r2 `a2-instr-means` (body[1]): As written, the rule 'soft sign, so -ью' is false (день gives днём). It now states that the rule is for feminine nouns in a soft sign. день is masculine and gives днём.
- r3 `a2-instr-means` (example a2-instr-means-4 distractors): Лето мы живём на да́че (accusative of duration, contrasting with зиму) is acceptable Russian, so it was a second correct answer; replaced with Лету, Лета, В лете
- r4 `a2-pronoun-cases` (body[0], обо мне): обо has two vowels but had no stress mark, which breaks the build rule. Marked as о́бо мне, the same lexical-stress convention as пе́ред and пе́редо.
- r5 `a2-instr-place` (body[1]): на́до, по́до, пе́редо put the stress in the wrong place (на́до reads as 'must'). The forms cannot be written unmarked either, because the build requires a mark on every word of two vowels. So the rule is now described without …
- r5 `a2-pronoun-cases` (body[0], last sentence): о́бо мне is wrong: обо is unstressed. As with #5, unmarked обо would break the build's stress rule, so the form is described instead (о adds an unstressed -бо and the stress falls on мне).
- r6 `a2-instr-role` (body[2], э́то exception): Correct. The nominative after это holds only for past forms of быть. As written, the rule produces wrong Russian with стать. I used teacher 1's wording and added the contrast Это стало традицией.
- r7 `a2-instr-place` (body[1]): The forms надо мной, подо мной and передо мной were described but never written. They now appear with no stress mark on the preposition, as the convention requires, plus a model sentence.
- r7 `a2-pronoun-cases` (body[0]): The form обо мне was never shown, so the rule could not be applied. It is now written out with a model sentence. 'Added letters' is used because бо is not only a vowel.
- r8 `a2-instr-means` (pattern[0], body[0], example a2-instr-means-3): Agreed. Мыть ру́ки с мы́лом is standard and very frequent, so body[2]'s rule 'no с before a tool' would brand it an error. Soap replaced by нож throughout. Merged with teacher-2 #2: T2's endings list and pattern gloss, T1's body …
- r8 `a2-instr-means` (pattern[0], body[0] (example sentence and endings list), example a2-instr-means-3): Same issue as teacher-1 #1. Pattern taken as proposed (115 chars). Endings list now нож — ножо́м, каранда́ш — карандашо́м, полоте́нце — полоте́нцем. Body sentence uses Он rather than Па́па so it does not duplicate example 3. …
- r1 `a2-svoy` (pattern[2], body[2]): 'Never свой in the subject' and 'only if both yes' were false rules: they contradict У меня своя комната, dative doers (Мне надо позвонить своей маме) and body[1]. Rewritten around the doer, with both cases mentioned. body[0] now …
- r1 `a2-svoy` (a2-svoy-6 text/reading, pattern[2], body[2]): Noun subject + noun predicate in the nominative: the dash is the norm and must be modelled.
- r1 `a2-aspect-past` (a2-aspect-past-1): Without a single-occasion marker, habitual 'делал ... за час' is correct. вчера removes the second answer.
- r1 `a2-aspect-past` (a2-aspect-past-4 distractors): 'позавтракал и позвонит' is grammatical, so it was a second correct answer. Replaced with позвонили.
- r1 `a2-aspect-pairs` (summary, pattern[1], pattern[2], body[1]): 'Different middle' is false for покупа́ть — купи́ть. Renamed the type to 'different suffix'. The pair now appears as irregular in pattern[2] and body[1], so the pattern still names the pair used in examples 5 and 7.
- r1 `a2-imperative` (pattern[0-2], body[0]): The arrows derived the imperative from the я form, which yields *купли́. The lines now start from the они́ form and stay under 120 chars. ку́пят (я куплю́) → купи́ was added to body[0].
- r1 `a2-idti-hodit` (body[0]): 'Only about going on foot' is a false rule; it conflicts with Идёт дождь and Авто́бус идёт.
- r2 `a2-imperative` (example a2-imperative-2, text, reading and translation): Позвонил мне вечером is a correct colloquial sentence with the subject dropped, so the cloze had a second answer. With пожалуйста, the past, the infinitive and the first-person form are all excluded. The reading was checked …
- r2 `a2-imperative` (example a2-imperative-2 and body[1]): Same fix as teacher-1 #3. body[1] was also aligned with the new example sentence so learners see the same sentence in both places.
- r1 `a2-ehat-ezdit` (summary): Planes take лете́ть/лета́ть. Merged with teacher-2 #1. 'There and back' is limited to the past, to match teacher-2 #5.
- r1 `a2-ehat-ezdit` (summary, body[0]): Same error as teacher-1 #1/#2. Merged text: land travel only, flying is лете́ть/лета́ть, plus teacher-1's note on е́здили for a past trip as a whole.
- r1 `a2-ehat-ezdit` (body[0], last two sentences): Flights to another country are false under the old rule. Merged with teacher-2 #1, including the accurate Ле́том мы е́здили в Ита́лию nuance.
- r1 `a2-ehat-ezdit` (a2-ehat-ezdit-5 distractors): е́дет в Москву́ по́ездом is fully correct, so it was a second right answer.
- r1 `a2-hodil-byl` (body[2]): The two-way 'went' rule leads to Он е́здил в Москву́ for 'went and stayed'. Added пошёл/пое́хал. The gloss is 'has gone' because пое́хал does not guarantee arrival.
- r1 `a2-motion-prefixes` (body[1]): уйти́/вы́йти + куда́? and к + dative are basic. Merged with teacher-2 #8. Приходи́ ко мне was dropped because the imperfective imperative is not taught yet.
- r1 `a2-motion-prefixes` (a2-motion-prefixes-4 distractors): Учи́тель вошла́ is rare because учи́тельница exists, but it is defensible colloquially, so the key was ambiguous.
- r1 `a2-motion-prefixes` (a2-motion-prefixes-7 distractors): Ива́н уже́ ушёл, он сейча́с до́ма is natural, so it was a second correct answer.
- r1 `a2-short-adj` (summary, body[2]): 'Only after the subject' is false (Рад вас ви́деть!). Merged with teacher-2 #13. Upgraded to blocking as a false rule.
- r2 `a2-ehat-ezdit` (body[0], last sentence): The 'only past' restriction is false. Е́хать and е́здить cover a trip as a whole by any transport, in past, present and future. Merged with teacher-2 #1, with examples from both reviews. Treated as blocking because the rule as …
- r2 `a2-hodil-byl` (body[2], пошёл/пое́хал sentence): Correct. Пошёл/пое́хал mean the person set off and has not returned, not that they are 'still there'. The old wording contradicted a2-motion-prefixes body[2].
- r3 `a2-hodil-byl` (example a2-hodil-byl-3, distractors): «Ива́н ходи́л домо́й и слу́шал му́зыку» is grammatical (round trip or habit), so ходил was a second correct answer. The new distractors шла, шли and идёт are each wrong in this sentence. The sentence and body[2] stay as they are.
- r3 `a2-hodil-byl` (example a2-hodil-byl-3): Agreed that ходил was a second answer. The proposed replacement still lets ходил in: «Я его́ уви́дел, когда́ он ходи́л домо́й» is natural ('during his trip home'), as is «ходи́л в магази́н и уви́дел дру́га». So the sentence is …
- r3 `a2-short-adj` (summary and body[2]): 'Never in front of a noun' is false as a word-order rule (Гото́в ли обе́д?). The real restriction is that a short form cannot be an attribute. body[2] is applied as proposed. The summary is merged with teacher-2 #5.
- r4 `a2-hodil-byl` (body[0], last sentence): The old rule was false: with a counted number of trips, был is normal (Я был в Москве два раза). The rule is now limited to habits. Instead of repeating the pool example a third time, the text refers back to it, and a translation …
- r5 `a2-ehat-ezdit` (example a2-ehat-ezdit-3, distractors): Каждое лето мы едем на море is acceptable native usage (narrative present), so the cloze had a second answer. New distractors: ездите, ездят, ездит. Example 7 still tests the aspect contrast.
- r1 `a2-comparative` (body[2]): The nominative-only rule was false. Merged with teacher-2 #1: after чем the item takes the same case as the one it is compared with. Added чем as the only option for вчера́ and здесь, and a clear correction of 'чем Оле́га'.
- r1 `a2-dates` (a2-dates-1 and body[0]): In British English, тре́тий эта́ж is the second floor, so the translation was misleading. Example 1 now uses на тре́тьем ку́рсе and body[0] uses второ́й день. The floor-counting note is kept as cultural information.
- r2 `a2-comparative` (body[2]): Right: the genitive cannot replace чем with prepositional phrases or after бо́лее + adjective. Merged with teacher-2 #1. The у Оле́га example stays in the чем part, and the genitive part now says when чем is required.
- r2 `a2-dates` (example a2-dates-3): The problem is real: Сего́дня пя́того ма́рта is acceptable in speech. A nominative question does not stop people answering пя́того, so the fix is to remove пятого from the distractors (teacher-2 #6). The text stays as it is.
- r2 `a2-dates` (example a2-dates-3, body[3]): Distractors changed to пятый, пятая, пятым, and the speech note was added to body[3]. dates-3 no longer tests nominative vs genitive, so contrast moves to dates-2.
- r2 `a2-time-expr` (body[1], sentence 'In everyday talk Russians usually say весь день…'): Agreed: весь день is not a substitute for 'sometime during the day' and would give a wrong sentence for example 5. Merged with teacher-2 #1 into one sentence: днём or сего́дня for 'sometime during the day', with an example, plus …
- r2 `a2-time-expr` (body[1], same sentence as teacher-1 #2): Same fault as teacher-1 #2, and it is blocking because the rule produces wrong Russian (Я позвоню́ вам весь день). Used T1's 'often just say' wording together with T2's two examples (Я позвоню́ вам сего́дня; Он рабо́тал весь …

## Not applied, and why

- r1 `a1-questions` (-, teacher-1 #11): No change proposed; nothing to apply.
- r2 `a1-eto` (example a1-eto-2, focus and distractors, teacher-2 #1): This conflicts with teacher-1 #3, which replaces the example. The proposal also has the same flaw teacher-1 #2 found: Эта used on its own when pointing (А эта — Анна) is acceptable spoken Russian, so it is not clearly wrong. …
- r4 `a1-gender` (-, teacher-1 #2): The teacher raised no point here.
- r4 `a1-pronouns` (-, teacher-1 #3): The teacher raised no point here.
- r4 `a1-questions` (-, teacher-1 #4): The teacher raised no point here.
- r2 `a1-prep-location` (body[1], dictionary flag аэропорту́, adjudicator): False positive on a homograph. The locative after в/на is в аэропорту́; аэропо́рту is the dative. Both teachers agree, so the text stays.
- r2 `a1-present-stems` (whole lesson, teacher-2 #3): Nothing was proposed here. The lesson still changes under teacher-1 #3 and #4.
- r2 `a1-here-there` (whole lesson, teacher-1 #1): No point raised; nothing to apply.
- r2 `a1-u-menya-est` (whole lesson, teacher-1 #2): No point raised; nothing to apply.
- r1 `a1-time` (title, summary, pattern[1], body[1] x2, body[2]: сре́ду (dictionary check), adjudicator): False positive, and both teachers agree. The weekday is в сре́ду; среду́ is the homograph среда́ 'environment'. The six marks stay unchanged.
- r2 `a1-time` (title, summary, pattern[1], body[1] (3x), a1-time-7 reading: сре́ду, adjudicator): All seven dictionary flags are false positives, as both teachers say. среду́ is the accusative of среда́ meaning 'environment'. The weekday form is в сре́ду. No change.
- r3 `a1-time` (title, summary, pattern[1], body[1] (x3 incl. body[2]), example a1-time-7: dictionary flag сре́ду vs среду́, adjudicator): False alarm from a homograph. The day of the week has the normative accusative сре́ду (в сре́ду); среду́ is the form of среда́ meaning 'environment'. Both teachers agree, and every сре́ду stays.
- r1 `a1-nravitsya` (body[0], dictionary mismatch кому́, adjudicator): False alarm, as both teachers say. кому́ (dative of кто) is stressed on the ending; ко́му is the dative of the homograph ком 'lump'.
- r2 `a1-nravitsya` (body[0], dictionary flag кому́, adjudicator): False positive from a homograph. Both teachers agree, and кому́ is correct.
- r3 `a1-nravitsya` (body[0], кому́ (dictionary mismatch), adjudicator): Both teachers are right. The dative of кто is кому́. Ко́му is a homograph, the dative of ком ('lump'). No change.
- r3 `all` (full check of stress, focus, distractors and contrast counts, adjudicator): I re-read all four lessons for stress marks, grammar, translations, focus uniqueness, distractors and contrast counts. I found nothing else to change.
- r2 `a2-prep-plural` (body[0], dictionary mismatch на́шей vs наше́й, adjudicator): на́шей (prepositional feminine of наш) has stem stress. наше́й is a homograph, the imperative of наши́ть. Kept на́шей.
- r3 `a2-prep-plural` (body[0], dictionary flag на́шей, adjudicator): на́шей (possessive 'our') is correct. The dictionary's наше́й is the homograph imperative of наши́ть. Both teachers agree.
- r4 `a2-prep-plural` (body[0] аэропорту́, adjudicator): Dictionary mismatch is a false alarm. Locative в аэропорту́ has a stressed -у; аэропо́рту is the dative. Lesson kept as is.
- r4 `a2-prep-plural` (body[0] на́шей, adjudicator): Dictionary mismatch is a false alarm. на́шей is the possessive наш; наше́й is the imperative of наши́ть. Lesson kept as is.
- r1 `a2-gen-of` (dictionary check: Ма́ши, на́шей, adjudicator): Both teachers are right: these are homograph false alarms. Ма́ши is the genitive of Ма́ша and на́шей is a form of наш; маши́ and наше́й are imperatives.
- r2 `a2-gen-of` (body, dictionary mismatches Ма́ши and на́шей, adjudicator): Both are homograph false alarms: the dictionary shows the imperatives of маха́ть and наши́ть. Ма́ши (gen. of Ма́ша) and на́шей (from наш) are correct, and both teachers agree.
- r3 `a2-gen-of` (body[0] Ма́ши (dictionary check), adjudicator): Homograph. Ма́ши is the genitive of Ма́ша, and маши́ is the imperative of маха́ть. The lesson's stress is correct, so nothing changes.
- r3 `a2-gen-of` (body[2] на́шей (dictionary check), adjudicator): Homograph. на́шей is a form of the possessive наш, and наше́й is the imperative of наши́ть. The lesson's stress is correct, so nothing changes.
- r1 `a2-dative-to` (dictionary flags summary, pattern[0], body[0]; a2-po body, adjudicator): кому́ is correct. ко́му is the dative of ком (lump), a homograph. Both teachers agree.
- r1 `a2-quantity` (new ско́лько example, teacher-2 #4): Duplicates teacher-1 #4, and the lesson is now at the 8-example limit. Also, the suppletive ребёнок/дети adds noise to a case exercise.
- r2 `a2-dative-to` (summary, pattern[1], body[0]; a2-po body[0], adjudicator): The dictionary flags are false positives. кому́ (dative of кто) is correct; ко́му is the dative of the homograph ком ('lump'). Both teachers agree.
- r3 `a2-dative-to` (dictionary check: кому́ in summary, pattern[1], body[0], adjudicator): False positive. Кому́ is the dative of кто. Ко́му is the homograph from ко́ма. Both teachers agree, so the marks stay.
- r3 `a2-po` (dictionary check: кому́ in body[0], adjudicator): Same false positive. The dative of кто is кому́, so there is no change.
- r4 `a2-dative-to, a2-po` (dictionary mismatches: a2-dative-to summary, pattern, body; a2-po body, adjudicator): Both teachers are right: the pronoun is кому́. ко́му is the dative of the noun ком, so the flags are homograph false positives. Nothing changed.
- r5 `a2-dative-to` (summary, pattern, body: кому́, adjudicator): Dictionary false positive, as both teachers said. кому́ is the dative of кто. ко́му is the dative of the noun ком 'lump'. The mark stays.
- r5 `a2-po` (body[0]: кому́, adjudicator): Same homograph false positive. кому́ is correct.
- r5 `all` (full check, adjudicator): I checked the stress in every reading and in the Russian in title, summary, pattern and body. I also checked focus uniqueness, the distractors, the contrast counts, the lengths and the forbidden characters. No further changes are …
- r2 `a2-instr-means` (body[2], teacher-2 #4): е́хать по́ездом and авто́бусом are not errors, so the note would teach a false contrast. Transport also belongs to the lesson on verbs of motion, not this one.
- r2 `a2-pronoun-cases` (body[0], teacher-1 #6): Correct in substance, but the build requires a stress mark on every word of two or more vowels. обо is an unstressed proclitic in обо мне, so any mark would teach a false stress. The builder should exempt unstressed prepositions; …
- r2 `a2-pronoun-cases` (body[0], teacher-2 #9): Same build conflict as teacher-1 #6: обо, надо, подо and передо are unstressed before мне and мной and cannot be marked correctly. Defer until the builder allows unstressed function words.
- r3 `a2-instr-means` (body[2], dictionary mismatch сре́ду, adjudicator): False homograph match with среда́ 'environment' (среду́); the weekday is normatively в сре́ду, as both teachers say. Kept сре́ду
- r4 `a2-instr-means` (dictionary check, body[2] сре́ду, adjudicator): False alarm. OpenRussian merges the two homographs, and the weekday form сре́ду is correct.
- r5 `a2-instr-means` (body[2], в сре́ду (dictionary MISMATCH), adjudicator): False positive, as both teachers say. в сре́ду is the standard accusative of 'Wednesday'; среду́ belongs to the homograph 'environment'.
- r6 `a2-instr-means` (body[2], dictionary mismatch сре́ду, adjudicator): Both teachers are right: в сре́ду (Wednesday) is the standard form. The dictionary's среду́ is the homograph 'environment'. Nothing is changed.
- r7 `a2-instr-means` (body[2], сре́ду (dictionary mismatch), adjudicator): The dictionary mismatch is a homograph. в сре́ду 'on Wednesday' is correct, and both teachers agree. The stress is kept.
- r8 `a2-pronoun-cases` (whole lesson, teacher-2 #4): No points raised. Adjudicator check found nothing to fix: forms, н-rule, обо мне and stress are all correct.
- r8 `a2-instr-means` (body[2], сре́ду (DICTIONARY CHECK mismatch), adjudicator): Homograph false alarm, as both teachers say. в сре́ду (Wednesday, acc.) is correct. среду́ is the accusative of среда́ 'environment'. No change.
- r8 `a2-instr-role, a2-instr-place, a2-pronoun-cases` (full check of stress, focus/distractors, contrast counts, lengths, forbidden characters, adjudicator): No further errors found. Stress marks follow the rule (ё and one-vowel words unmarked; надо/подо/передо мной unmarked). Each focus occurs once. Contrast counts are 1–2. Lengths are within limits.
- r9 `a2-instr-means` (DICTIONARY CHECK, body[2] сре́ду, adjudicator): OpenRussian matched the homograph среда́ 'environment' (acc. среду́). The day of the week is в сре́ду, as both teachers say. No change.
- r1 `a2-svoy` (a2-svoy-5 distractors, teacher-2 #4): Already solved by teacher-1 #6: своих is now taught, and 'читают своих тексты' is clearly wrong (inanimate noun).
- r1 `a2-aspect-past` (a2-aspect-past-4 focus, teacher-2 #13): The teacher's alternative also tests only form. No imperfective distractor is clearly wrong in a sequence (завтракал / звонил stay grammatical), so the item stays as fixed in #11.
- r2 `a2-aspect-pairs` (whole lesson, teacher-1 #2): The lesson is not point-free. Teacher 2's points 2–4 are valid and have been applied.
- r3 `a2-aspect-future` (example a2-aspect-future-5, distractors, teacher-1 #2): Пожить is a real perfective ('live for a while'), and 'будем пожить' is exactly the буду + perfective error this lesson targets. The lesson never presents жить — пожить as a pair.
- r1 `a2-superlative` (body[1], dictionary MISMATCH на́шей, adjudicator): Both teachers agree, and so do I: на́шей has stem stress. The dictionary flag is wrong, so the text stays as it is.
- r2 `a2-superlative` (body[1] на́шей (dictionary mismatch), adjudicator): на́ш is always stressed on the stem, so на́шей is correct. Both teachers agree, and the dictionary flag is a false alarm.
- r3 `a2-superlative` (example a2-superlative-6, text/reading, teacher-2 #4): Каки́е са́мые интере́сные места́ в Москве́? is the standard, fully natural way to ask this. It also matches the attributive pattern line са́мые интере́сные кни́ги. Not an error.
- r3 `a2-superlative` (body[1], на́шей (dictionary check), adjudicator): Dictionary false alarm, and both teachers agree. на́шей is the correct form of наш. наше́й is the imperative of наши́ть. Stress kept.
- r3 `a2-kotoryi` (body[2], кому́ (dictionary check), adjudicator): Dictionary false alarm, and both teachers agree. кому́ is the dative of кто. ко́му is the dative of ком ('lump'). Stress kept.
- r3 `a2-time-expr` (example a2-time-expr-3, focus and distractors, teacher-2 #1): The diagnosis is the same as teacher-1 #3, which was applied instead. Teacher 1's choices contrast на with no preposition, the actual learner error. Teacher 2's в, до and по are more random, and по plus accusative appears in the …

## Follow-ups

- ≈ B1 (about 30 points, listed above) in this pack and in `ru-grammar-de`.
- A human native teacher's review (`humanReviewed` stays false until then).
- Once R1's stress module is in (#709), check that lookups in the lesson text ignore the stress marks, and consider
  drawing an example's reading in place of its text (the builder guarantees the reading is the text with marks).
- A per-workspace choice of the explanation language, so a learner sees only `ru-grammar` or only `ru-grammar-de`
  (today the Grammar page lists both packs, each under its own name).
