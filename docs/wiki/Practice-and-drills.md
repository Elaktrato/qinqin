# Practice and drills

**Practice** (`/practice`) is the home of the drills: short exercises that train one thing at a time, apart from your
flashcards, and of the [practice exams](#practice-exams-japanese-chinese-german-korean-spanish-french-italian-english-and-russian). Practice shows in the
navigation once a drill applies to your workspace's language; until then `/practice` says "No drills for this language
yet". Today:

| Language | Drills of its own | Shared drills |
|---|---|---|
| Chinese | [tone pairs](#tone-pairs-chinese), [hear the tones](#hear-the-tones-chinese-and-hear-the-pitch-japanese), [measure words](#measure-words-chinese), [look-alike characters](#look-alike-characters-chinese-and-japanese) | translation, dictation, similar words, words that go together; [practice exams](#practice-exams-japanese-chinese-german-korean-spanish-french-italian-english-and-russian) (HSK 1–6) |
| Japanese | [conjugation](#the-conjugation-drill), [counters and counter readings](#counters-and-counter-readings-japanese), hear the pitch, look-alike characters | translation, dictation, sound pairs, similar words, words that go together; practice exams (JLPT N5–N1) |
| German | [der, die or das](#der-die-or-das-german), [cases, plurals, adjective endings, separable verbs, word order](#german-grammar-drills), [conjugation](#conjugation-in-german-spanish-portuguese-russian-lithuanian-italian-and-french) | translation, dictation, sound pairs, similar words, words that go together; practice exams (A1–B2) |
| Russian | [noun gender, aspect pairs, case endings](#russian-grammar-drills), conjugation | translation, dictation, sound pairs, similar words |
| European Portuguese | [noun gender, plurals, verb forms](#portuguese-grammar-drills), conjugation | translation, dictation, sound pairs, similar words |
| Spanish | [noun gender, plurals, verb forms](#spanish-grammar-drills), conjugation | translation, dictation, sound pairs, similar words |
| Korean | [particles, polite forms, Korean numbers](#korean-drills), [conjugation](#conjugation-in-korean) | translation, dictation, sound pairs, similar words; practice exams (TOPIK I and II) |
| Lithuanian | conjugation | translation, dictation, similar words |
| Malay | [verb prefixes, counting words](#malay-grammar-drills) | translation, dictation, similar words |
| Italian | [noun gender, plurals, verb forms](#italian-grammar-drills), conjugation | translation, dictation |
| French | [noun gender, plurals, verb forms](#french-grammar-drills), conjugation | translation, dictation |
| English | none yet | dictation, similar words |

[Translation](#translation) needs an AI key; every other drill works without one. [Sentence dictation](#sentence-dictation),
[sound pairs](#sound-pairs), [similar words](#similar-words) and [words that go together](#words-that-go-together) are
described below.

## How it works

- Every drill item (a word and a verb form, a noun, a tone pair, a set of look-alike characters) has its **own
  schedule**, worked out with FSRS from your answers, like a flashcard's, but never in the flashcard queue. Drills use
  the default FSRS parameters, not the ones you optimised for flashcards. Vacation days count for drills as for cards.
- The Practice page lists each drill under **Drills** as a row with its description and how many of its items are due
  (or new); the row starts a round. A drill's round has up to 20 questions: the due items first, then up to 10 new ones, then the items that are not due
  yet, weakest first. A wrong answer comes back in the next round.
- **Practise my weakest · N**, at the top, picks the 20 items you are most likely to get wrong right now, from every
  drill (FSRS's "retrievability"). Until you have answered something, a line says so in its place.
- At the end of a round you see how many you got right and the items to practise again. The browser's (or the
  Android app's) back button leaves a round; your answers are already saved.
- Items you answered wrong are also in the [mistake notebook](Mistake-notebook), until you answer them right three
  times in a row.

## Tone pairs (Chinese)

Mandarin tones are easiest to learn in pairs. The drill has the 20 two-syllable patterns: first tone 1 to 4, second
tone 1 to 4 or neutral (1-1, 1-2 … 4-5). Each pair practises real words with that pattern: words from your decks
first, then words from the installed HSK word list (the lowest levels first). A word is used when it is written with
two characters and its dictionary readings agree on one pattern, so words with two different readings are left out.

- **A question** shows the word, with a play button (its recording, or your device's voice). Type the two tones in
  the field (`3 4`, `34`; `0` or `5` is the neutral tone; `ni3 hao3` or `nǐ hǎo` work too), or tap them with the tone
  buttons under each character, then **Check** or Enter. On a phone the field opens the number keyboard and keeps it
  open from one word to the next: Enter checks, Enter again goes on.
- **Grading** follows Settings → Reading aids → Tones, the same switches as the Tones flashcards: by default the dictionary
  (citation) tones are graded, and a tone changed by tone sandhi also counts (你好: 3-3, or 2-3 as spoken). With
  **Grade spoken tones** only the spoken tones are right. With **Show tone sandhi** the answer shows the spoken tone
  after the citation tone (`nǐ → ní`). A word is always practised under its dictionary pattern: 你好 is the pair 3-3.
- **With pinyin hidden** (Settings → Reading aids, romanisation) nothing changes in the exercise: you see the characters,
  and the answer shows tone numbers and tone contours instead of pinyin.
- **Your tone pairs**, a grid on the Practice page, shows each pair's share of right answers over its last 10 answers, marked weak
  (below 60 %), fair or strong (from 85 %); pairs without any word are dimmed. **Practise my weakest pairs** starts a round of
  your weakest pairs (`/practice/tone-pairs/weakest`).

## Hear the tones (Chinese) and hear the pitch (Japanese)

Two listening drills play a word **with no text**: no characters, no pinyin, no kana. The word plays by itself when
the question opens; **Play the word** plays it again and **Slower** plays it at three quarters of the speed. The voice
is the word's recording when it has one, else the voice a play button uses (the AI voice, the server's natural voice,
your device's voice). Without any voice the question says so, and you can still answer. Once you answer, the word
shows with its reading and you can play it again.

- **Hear the tones** has the tone pairs' items and words (the 20 two-syllable patterns, your deck words first, then the
  HSK list), with its own schedule per pair: knowing 3-4 on the page and by ear are trained apart. Mark the two tones
  as in the tone-pair drill (the boxes say *Syllable 1* and *Syllable 2* until you answer). By ear both the dictionary
  tones and the tones as spoken (tone sandhi) count, whatever **Grade spoken tones** says: a word without its own
  recording is played syllable by syllable, in its dictionary tones. The round summary and the mistake notebook name
  a pair by its tones only, so they never give away the next word.
- **Hear the pitch** needs a pitch-accent pack (the bundled `wiktionary-pitch`, or another the admin installs).
  Its items are the four kinds of pattern, heiban, atamadaka, nakadaka and odaka, each practised with words of 2 to 6
  morae of that kind with a single kana reading: words from your decks first (your newest 500 cards), then the
  installed JLPT list. The
  question says how many morae the word has and offers every pattern of that length, drawn as the pitch-accent lines
  draw them (a line over the high morae, a hook where it drops, a slot for a following particle); a tap answers. A
  word with more than one accent in the pack takes any of them. Said alone, a heiban word and an odaka word sound the
  same (they differ only on a particle after the word), so either counts as right for the other, and the answer says
  so. The answer then shows the word, its reading and its pitch line, credited to its pack.

## Sound pairs

**Sound pairs** trains your ear for the sounds that are easy to mix up in Korean, German, Russian, Spanish, European
Portuguese and Japanese. A word plays **with no text**, and you pick it among two or three words that differ only in
that sound: Korean 불 · 뿔 · 풀 (plain, tense and aspirated), German *Miete · Mitte* (long and short vowels), Russian
*был · бил* (ы and и), Spanish *pero · perro* (r and rr), Portuguese *mala · malha* (l and lh), Japanese
おばさん · おばあさん (long vowels) and more. Each contrast has its own schedule; the round summary and the mistake
notebook name it by its sounds (ㅂ · ㅃ · ㅍ), never by a word. After you answer, each word of the set gets a play
button so you can hear them side by side.

The words are the project's own lists, not your decks, so the drill is there from your first day. They are played by
the voice a play button uses (the AI voice, the server's natural voice, your device's voice), so how well you can
hear a contrast depends on that voice: a device voice that reads by spelling rules is fine for these words. Spanish *s · z* (casa · caza)
is asked only of Spain's Spanish (a Latin American workspace, es-419, leaves it out), and it
needs a voice from Spain and the Portuguese sets a European one: a Latin American or Brazilian voice blurs them.
Lithuanian and Malay have no sound pairs yet.

## Similar words

**Similar words** is for words with a similar meaning that are easy to mix up: Chinese 知道 · 认识, Japanese
知る · 分かる, German *wissen · kennen*, Spanish *ser · estar*, Russian *знать · уметь · мочь*, English *say · tell* and
about a hundred more groups in Chinese, Japanese, German, Spanish, Portuguese, Russian, Korean, English, Lithuanian and
Malay. A sentence shows with a gap and its translation, and you pick the word that fits among the group's two to four
words. Then the sentence is filled in (with a play button) and the group is shown side by side: each word's meaning, a
short note on when to use which and one example sentence per word. Each group has its own schedule, so a pair you get
wrong comes back sooner, and every answer asks the group's next sentence.

The groups are the project's own lists, not your decks, so the drill is there from your first day. The notes and
translations are in English; German is also explained in Croatian, and the English sentences are translated into
German and Croatian. A traditional Chinese workspace reads the words and sentences in traditional characters.

A word's page shows the same comparison under **Similar words** when the word is in a group, with its other words
linked and a button to the drill.

## The conjugation drill

In a Japanese workspace, **Conjugation** drills the verbs and adjectives of the words you study (a word counts once
you have reviewed one of its cards), then up to 500 words you marked known without a card (Setup's "I know up to
N4"). Each word has an item per **form family**: polite (〜ます, 〜ません, 〜ましょう),
polite past, plain negative, plain past, て-form, and, when you switch them on in Settings → Study → More study options → Conjugation,
potential, volitional, the conditionals (〜ば, 〜たら), passive and causative. Within a family the questions take turns
through its forms.

- A **new** item, or one you just got wrong, shows a form (書きます) and asks which form it is: tap its name.
  食べられる is both the potential and the passive; either is right.
- After that you **give the form**: type it in kana or kanji with your keyboard's Japanese input and press Enter (an
  Enter that finishes converting does not check), or **Check**. Stuck? **Show choices** offers four forms; a right
  choice counts as right after a hint (Hard). A variant such as 食べれる or 高くありません is right too, and the
  answer shows the standard form.
- The kana reading is shown with every form written in kanji (来ない【こない】); romaji only while Settings → Reading aids →
  Romanisation shows it.
- Irregular verbs (する, 来る, 行く, ある, 問う, the honorific verbs), いい and な-adjectives follow their own rules. Forms
  a verb does not use are not asked (分かる has no potential, ござる only its polite forms). The word class comes from
  JMdict's part of speech, so a dictionary without parts of speech gives no conjugation items. The forms were reviewed
  by agents acting as Japanese teachers, not yet by a person.

### Conjugation in German, Spanish, Portuguese, Russian, Lithuanian, Italian and French

In these workspaces **Conjugation** drills the verbs you study, read from their conjugation tables (the ones the word
page shows; a verb without a table is not asked), then up to 500 verbs you marked known without a card. Each verb has an item per **tense** you switch on in Settings →
Study → More study options → Conjugation; at the start these are on:

| Language | On at the start | Off until you switch them on |
| --- | --- | --- |
| German | present, perfect (Perfekt) | simple past (Präteritum), Konjunktiv II |
| Spanish | present, preterite (pretérito indefinido) | imperfect, future, conditional, present and imperfect subjunctive |
| Portuguese | present, preterite (pretérito perfeito) | imperfect, future, conditional, present, imperfect and future subjunctive |
| Russian | present, future (a perfective verb's), past | |
| Lithuanian | present, past, future | past frequentative, conditional |
| Italian | present, imperfect (imperfetto), future (futuro semplice) | past historic (passato remoto), conditional, present and imperfect subjunctive |
| French | present (présent), imperfect (imparfait), future (futur simple) | past historic (passé simple), conditional (conditionnel), present and imperfect subjunctive |

Within a tense the questions take turns through its persons (European Portuguese vós is never asked; Spanish asks
vosotros). A **new** item, or one you just got wrong, shows a form (hablaste) and asks whose it is: tap the pronoun
(where two persons share the form, as German wir and sie gehen, only the one asked is among the choices, and a wrong
answer names both). After that you **type the form** for
the pronoun shown (tú ___) and press Enter or **Check**; **Show choices** offers up to four forms, one per spelling (Hard when right). Case,
extra spaces and a final full stop do not count. Russian stress marks are optional and е is right for ё; Lithuanian
accent marks are optional too. Spanish, Portuguese, Italian and French accents are spelling, so hablo is not habló, parlo is not parlò and parle
is not parlé. Where a cell has
two forms (Lithuanian einame and einam), the second is right and the answer names the first.

German has tables only for the verbs of the German Wiktionary dictionary (German with Croatian meanings), so a German
workspace with only English meanings gets few or no items.

### Conjugation in Korean

In a Korean workspace **Conjugation** drills the verbs and adjectives you study that the polite-form drill knows (68
common ones, regular and irregular) and every word in -하다, conjugated by rule; other words are not asked. Each word
has an item per family you switch on in Settings → Study → More study options → Conjugation:

| Family | Asks | On at the start |
| --- | --- | --- |
| Polite style (해요체) | present, past: 먹어요, 먹었어요 | yes |
| Formal style (합니다체) | present, past: 먹습니다, 먹었습니다 | yes |
| Connecting forms | and (-고), so (-아서/-어서): 먹고, 먹어서 | no |

A **new** item, or one you just got wrong, shows a form (더워요) and asks which it is (the connecting forms are always
typed, since their names give the ending away). After that you **type the form** for the tense or ending shown and
press Enter or **Check**; **Show choices** offers up to four forms, with the mistakes learners make (덥어요 beside
더워요; Hard when right), and is not offered where there would be only two (always the formal present and -고, often the formal past). The uncontracted
spellings are right too (보아요 for 봐요, 되었습니다 for 됐습니다, 공부하였습니다 for 공부했습니다). Spaces and a final full stop do not count, and letters typed one by one (ㄷㅓㅇㅜㅓㅇㅛ) count as the syllables
they spell.

## Measure words (Chinese)

In a Chinese workspace, **Measure words** asks the measure word (量词) of the nouns you study (a noun counts once you
have reviewed one of its cards): 一 ＿ 书 (book) → 本. The measure words come from the installed CC-CEDICT
dictionary's "CL:" notes, with corrections reviewed by agents acting as Chinese teachers (some nouns are left out,
some lists are put in a better order, a few glosses are clearer); nouns without a note are not asked.

- **Type** the measure word with your keyboard's Chinese input (simplified or traditional), or its pinyin with tones
  (`ben3`, `běn`; toneless pinyin does not count), and press Enter (an Enter that finishes converting does not check);
  a number in front (一本) is fine. **Show choices** offers four; a right choice counts as right after a hint (Hard).
- Every measure word the dictionary lists is right; the answer names the usual one first and the others under "Also
  right". Where 个 is understood but not the standard word (一个猫), it counts as right after a hint, and the answer says
  which word is standard. 个 is never accepted for nouns where it is wrong (一个纸, 一个衣服, 一个水).
- Pinyin and bopomofo show only while Settings → Reading aids → Romanisation shows them. A noun you write in traditional
  characters gets its measure words in traditional characters.

## Counters and counter readings (Japanese)

In a Japanese workspace there are two drills, built on a counters table written for qinqin (32 counters, about 160
nouns; reviewed by agents acting as Japanese teachers, not yet by a person):

- **Counters** asks the counter of the nouns you study: 紙 (paper) → 枚, 本 (book) → 冊. Type the counter in kanji, kana
  or romaji (三枚 is fine too), or **Show choices**. Nouns that two counters fit (ビール: 本 or 杯) take either. Nouns
  that are not in the table are not asked.
- **Counter readings** asks how number + counter is read, with its sound changes: 1本 いっぽん, 3本 さんぼん, 6本 ろっぽん,
  何本 なんぼん, 1人 ひとり, 4人 よにん, 20日 はつか. It does not need your decks: every counter of the table with 1 to 10 and
  何 (dates also 14, 20 and 24; ages 20; o'clock and months 11 and 12), one counter after the other. Type the reading in
  kana or romaji; if your keyboard turns it into kanji (三本), you are asked again in kana. Common variants are right
  too (じっぽん, はちほん, さんかい), and the choices are the classic slips (さんほん, さんぽん, ようか for the 4th).
- Romaji shows only while Settings → Reading aids → Romanisation shows it; kana always shows.

## Words that go together

In a workspace of a language with a collocation pack (Chinese, Japanese, German, Korean, Russian, English, French,
Italian, Spanish, Lithuanian, Portuguese), **Words that go together** shows a typical phrase of a word you study with
one part hidden (eine Entscheidung ＿＿, ＿＿电话, 電話を＿＿), its English meaning where the data has one, and four words to choose from; the right one completes the
phrase (treffen, 打, 切る). Right counts as Good, wrong as Again, and the answer shows the whole phrase with its reading.
A word counts once you have reviewed one of its cards (for Chinese a character card counts too); each word brings up to
three of its phrases. The phrases are the ones of the entry page's [Words that go together](Searching-and-entries#words-that-go-together)
section, from the installed collocation pack; the wrong choices are partners of other words of the pack that fit the
same place and do not appear in the phrase. Without a collocation pack the drill has no questions.

## Look-alike characters (Chinese and Japanese)

**Look-alike characters** trains the characters that are easy to confuse: 未 and 末, 己 and 已, 土 and 士, 晴, 睛, 情,
清 and 请, シ, ツ, ソ and ン, ぬ and め. Each **set** of look-alikes has its own schedule. A set joins once you study one
of its characters (a word or a character you have reviewed: 未来 brings 未/末); in a Japanese workspace the kana sets
are there from the start. A traditional-Chinese workspace (zh-Hant) gets the traditional sets (鳥/烏, 問/間).

- **A question** shows one of the set's characters, large, and asks what it is: tap its meaning (with its pinyin, its
  kana readings, or for a kana the same kana in the other script). The next time the set comes up it shows a word
  with a gap, ＿来 (future), and you tap the character that fills it. The two kinds take turns.
- **The answer** lists every character of the set with its readings, meaning and example word, what to look at ("the
  upper stroke is the shorter one") and the strokes that make the difference drawn in colour (from the installed stroke
  data; the other strokes faded).
- Pinyin, bopomofo and romaji show only while Settings → Reading aids → Romanisation shows them; kana always shows.
- The characters are set large in your hanzi font (Settings → Appearance and layout) for your workspace's script, at a regular
  weight, so the small differences stay visible on a phone.
- **Word pages** name the look-alikes of their characters: "Easily confused with: 末", each a link.

The sets (53 Chinese, 56 Japanese) are written for qinqin (CC BY-SA 4.0) and were reviewed by agents acting as Chinese and
Japanese teachers, not yet by a person.

## Translation

**Translation** (#307) asks you to translate a sentence into the language you study and has your own AI check it
(Settings → AI; the [journal's](Journal-and-AI) explanation language and guidance apply). Without an AI key the drill is
left out of Practice, the drill settings, the mistake notebook and the study page; the exercises made before stay readable:
while there are any, Practice shows a plain **Translation** row (**Your exercises** and how many) that opens their list,
with no way to start a new exercise or the drill's round. With an AI key the **Translation** row on the Practice page opens
the exercise page, **Translate a sentence**:

- Under **Sentences from**, choose a sentence from three sources: **Tatoeba sentences** (English translations of the Tatoeba example
  sentences filed under the words in your cards, credited "Tatoeba · owner" with a link, or "Tatoeba #id" when
  the pack names no owner, CC BY 2.0 FR), **Course
  texts** (the English lines of the reading texts of the course units you have started), or **AI sentences**: choose a
  level and **Write new sentences** asks your AI for five sentences in your explanation language, using some of the
  words you study recently; they are marked as written by AI.
- Type it under **Your translation** (one line, at most 500 characters, through your keyboard's input; Enter while converting
  does not send) and **Check my translation**: one AI call returns the mistakes and suggestions of your answer (as in a
  journal review), a short summary and one to three model translations. A Tatoeba or course sentence also shows the
  original. You can ask **follow-up questions** about each correction and about the whole check, and mark a mistake as
  not a mistake, as in the journal.
- **Your exercises** lists them, newest first, each with its date and how many mistakes it had; an exercise can be
  deleted (**Delete this exercise**). **Sentences to try again**, above the list, starts the Translation drill.

Each exercise is a drill answer: **Again** with a mistake (it goes into the [mistake notebook](Mistake-notebook)),
**Good** without. The **Translation** drill then brings back the sentences you got wrong, on their own schedule: it
shows the sentence, you type or just think the translation, **Show translations** shows the model translations and
the original, and you say **I had it** or **Not yet** (no AI call); **Translate it again and ask the AI** opens a new
exercise of the sentence. Only the sentence, its original and your answer are sent to your provider; the hourly AI
limit applies.

In Russian the corrections, the model translations and the original show their stress, drawn from the dictionaries as
in the Reader (the AI's own stress marks are dropped, so a correction that only adds marks is no correction); your
answer stays as you typed it, and a correction or a model translation not written in Cyrillic is refused as in the
wrong language.

In Portuguese the AI is asked for European Portuguese, as spoken and spelt in Portugal, in its sentences, model
translations and corrections.

## Sentence dictation

**Sentence dictation** plays the sentences you saved: with **Save this sentence** in the reader or a video, in a
grammar lesson or a conversation (your own sentences; AI-written examples are left out). The same sentence saved for
two words is asked once. Each sentence is an item with its own schedule; new ones come newest first.

- **A question** plays the sentence once on its own (where the browser allows it), with **Play** and **Slower**
  (three quarters speed) to hear it again, as often as you like. The voice is the one a sentence gets everywhere: the
  AI voice when you switched it on, your server's natural voice, or your device's voice. Without any of them the
  question says so and asks nothing (no grade, no card moved).
- **Type** what you hear and press **Check** (an empty field is not checked) (or Enter; an Enter that finishes converting does not check). The
  sentence is shown with each word marked heard or missed, the characters you typed that fit no word ("Also typed"),
  its translation and where you read it.
- **What counts:** punctuation, spaces, full-width or half-width forms and capitals never count. A word is heard only
  when you typed it whole, in its place: in Japanese its kana reading counts too (ねこ or ネコ for 猫); in Chinese a
  homophone (他 for 她) is a miss; in Spanish a missing accent is a miss. Without a connection the sentence is cut into
  characters (Chinese, Japanese) or at spaces instead of into dictionary words.
- **The grade:** every word heard and nothing extra is right (Good); at least 80 % of the characters heard, or
  everything heard with something extra, is right after a slip (Hard); less is wrong (Again), and the sentence goes
  into the [mistake notebook](Mistake-notebook).
- **Missed words come up sooner.** After a check, the flashcards of each word you missed (not particles and other
  function words) are due at once, so they come up in your next reviews; the question says how many cards. Their
  memory strength is untouched: the review that follows is an early review, as when you study ahead. Cards you never
  reviewed stay new, and suspended cards stay suspended.
- Offline there are no sentences to dictate (the list comes from the server).

## der, die or das (German)

**der, die or das** asks the article of the German nouns you study: the nouns of your cards whose dictionary entry
names an article (the German dictionary's "das Haus, die Häuser" line). Each noun is an item with its own schedule.

- **A question** shows the noun and three buttons, **der**, **die** and **das**. A noun with two articles (der or die
  See) takes either.
- After you answer, the dictionary line with the article and the plural is shown. A right answer is Good, a wrong one
  Again, and the noun goes into the [mistake notebook](Mistake-notebook).
- With [gender colours](Settings-tour#reading-aids) on, the answer shows the noun in its gender's colour.

## German grammar drills

Five drills for a German workspace. **Cases** and **Plurals** use the nouns of your cards; **Adjective endings**,
**Separable verbs** and **Word order** use sentences written for the app, so they work from your first day. Each
question is an item with its own schedule; a right answer is Good, a wrong one Again, and missed items go into the
[mistake notebook](Mistake-notebook).

- **Cases** puts a noun you study in a short sentence with a gap for its article (Es geht um ___ Hund., Was ist mit
  ___ Hund los?, Ich bin wegen ___ Hundes hier.) and offers **der, die, das, den, dem** and **des**. The noun and its
  article (der Hund) are shown above. Each noun has up to four items: the accusative, the dative and the genitive in
  the singular and the dative plural (den Hunden). The genitive, and the singular of nouns like *der Junge* (den
  Jungen) whose singular may change, are asked only where the dictionary has the noun's whole table (the German
  dictionary with Croatian meanings). Months and a few other nouns that make odd sentences are left out, and mass
  nouns (Reis, Milch) are never asked in the plural. After the answer the case is named.
- **Plurals** asks the plural of a German noun you study (der Hund → die ___) among three or four forms. The wrong ones are what
  the other German plural patterns would make (Hünde, Hunden, Hünder): -e, -er, -en, -s, an umlaut or no change.
- **Adjective endings** asks an adjective's form before a noun (Was ist mit einem ___ Freund?, gut) among -e, -en,
  -er, -es and -em. It covers der, ein (meine in the plural) and no article, the nominative, accusative and dative,
  every gender and the plural: 36 items, each with a few phrases in turn.
- **Separable verbs** shows a verb with its meaning (anrufen, to call) and three sentences: one right, two with the
  usual mistakes (Ich anrufe dich morgen., Ich rufe an dich morgen.). Each verb is asked in the present, after
  *dass* and in the perfect (angerufen, not geanrufen). A few inseparable verbs (verstehen, besuchen, vergessen …)
  are asked the same way, so you learn which never split. The verbs you study come first.
- **Word order** shows a sentence's translation and its blocks shuffled; you tap them into order. It covers the verb
  in second place, questions, modal verbs, separable verbs, the perfect, *deshalb* and *trotzdem*, *weil*, *dass*
  and *ob*, a clause before the main clause, *zu* and relative clauses, from A1 to B1. Commas are added for you.
  Where German allows a second order (Ich glaube nicht, dass er heute kommt.) it counts too. After the answer the
  rule is shown.

Meanings and translations are in Croatian when the app is in Croatian, else in English. The sentences are in
`apps/web/src/lib/features/practice/grammarData/de.json` (CC BY-SA 4.0), reviewed by agents acting as native
teachers (`REVIEW-de.md` beside it), not yet by a person.

## Russian grammar drills

Three drills for a Russian workspace, built from the words of your cards, with the stress drawn on every word. Each
question is an item with its own schedule; a right answer is Good, a wrong one Again, and missed items go into the
[mistake notebook](Mistake-notebook).

- **Noun gender** asks whether a noun you study is masculine, feminine or neuter (buttons in your interface
  language). Nouns of common gender (сирота́), nouns with only a plural (но́жницы) and a few words the dictionary
  lists as nouns that are not (numerals, спра́ва, приве́т) are not asked. With [gender colours](Settings-tour#reading-aids) on, the
  answer shows the noun in its gender's colour.
- **Aspect pairs** shows a verb you study and asks its partner of the other aspect (говори́ть → сказа́ть, or the other
  way round) among four verbs. Only the verbs of a list of 100 common pairs are asked. The wrong choices often share
  the verb's ending (брать: вы́брать), so the prefix is what you look at.
- **Case endings** shows a noun you study, a case and a short sentence with a gap (Э́то для ___., Мы ра́ды ___.,
  Расскажи́ про ___., Что с ___?, Мы говори́м о ___.), and you choose the noun's form for it. Each noun has up to five
  items, one per case after the nominative, in the singular. One form is right, the standard one (о шка́фе, not the
  в шкафу́ form). A case is left out where its sentence would be odd for the noun (Мы ра́ды руке́): the dative (Мы
  ра́ды ___.) is asked only of about a hundred A1–B1 nouns for people, animals, food, weather, events and gifts. After
  the answer the whole sentence is shown.

The pairs and sentences are in `apps/web/src/lib/features/practice/grammarData/ru.json` (CC BY-SA 4.0), reviewed by agents
acting as native Russian teachers, not yet by a person; the words, their forms and meanings come from your Russian
dictionary.

## Portuguese grammar drills

Three drills for a European Portuguese workspace, built from the words of your cards. Each question is an item with its
own schedule; a right answer is Good, a wrong one Again, and missed items go into the
[mistake notebook](Mistake-notebook).

- **Noun gender** shows a noun you study and two buttons, **o** and **a**; after the answer the noun is shown with its
  article (o cão). Nouns that take both articles, nouns with only a plural (calças, óculos) and a few dictionary entries
  that are no noun a learner studies (numerals, cima) are not asked.
- **Plurals** shows a noun you study that ends in -ão, -l or -m with its article (o cão) and asks its plural (os ___)
  among three or four forms: the right one and the ones the other rules of its ending would make (cões, cãos). A noun
  with two plurals (vulcões, vulcãos) is not asked.
- **Verb forms** shows a verb you study, a tense (present, preterite, imperfect, with its Portuguese name) and a person
  (eu ___, tu ___, ele ___, nós ___, eles ___), and you choose the form among the tense's forms. Each verb has up to 15
  items. Vós is not asked; verbs said of no person (chover) and verbs used only with a pronoun (queixar-se) are left
  out. The accents count: falámos (preterite) is not falamos (present).

The articles, person cues and word lists are in `apps/web/src/lib/features/practice/grammarData/pt.json` (CC BY-SA 4.0),
reviewed by agents acting as native European Portuguese teachers, not yet by a person; the words, their forms and
meanings come from your Portuguese dictionary (`pt-words`).

## Spanish grammar drills

The same three drills for a Spanish workspace (the Spanish of Spain), built from the words of your cards.

- **Noun gender** shows a noun you study and two buttons, **el** and **la**; after the answer the noun is shown with
  its article (la casa). A feminine noun that begins with a stressed a takes el in the singular (el agua, el hacha) and
  is never asked, so the drill never teaches la agua; nouns used only in the plural (gafas), numerals, letters,
  months (no article: en julio), person nouns that take both articles (el or la cliente) and words the dictionary also
  lists as nouns (el comer) are not asked either.
- **Plurals** shows a noun you study that ends in a consonant and whose plural changes a letter or an accent, with its
  article (la luz), and asks its plural (las ___) among three or four forms: the right one and the ones made by adding
  -es with and without the word's accents (luces, luzes; canciones, canciónes; exámenes, examenes; árboles, arboles);
  the plain -s form (luzs, cancións) only when there would be fewer than three forms without it. A noun whose plural
  is just -es (ciudades) or -s (casas) is not asked.
- **Verb forms** shows a verb you study, a tense (present, preterite, imperfect, with its Spanish name: the preterite
  is the pretérito indefinido) and a person (yo ___, tú ___, él ___, nosotros ___, vosotros ___, ellos ___), and you
  choose the form among the tense's six forms. Vosotros is asked: it is the plural you of Spain; the él form is also
  the form of ella and usted, the ellos form of ellas and ustedes. Verbs said of no person (llover), verbs like gustar
  and verbs used only with a pronoun (quejarse) are left out.

The meaning shown under a word is its first one that the dictionary does not label archaic, obsolete, dated or as
Latin America's (tomar is not shown as "chiefly Latin America"). The articles, person cues and word lists are in
`apps/web/src/lib/features/practice/grammarData/es.json` (CC BY-SA 4.0), reviewed by AI agents acting as native teachers
of the Spanish of Spain (`REVIEW-es.md`), not yet by a person; the words, their forms and meanings come from your
Spanish dictionary (`es-words`).

## Italian grammar drills

The same three drills for an Italian workspace (standard Italian), built from the words of your cards.

- **Noun gender** shows a noun you study and two buttons with the articles it would take: **il** or **la**, **lo** or
  **la** before s + consonant, z, gn and the like (lo studente), and **un** or **un'** where both definite articles
  would be l' (acqua). After the answer the noun is shown with its article (l'acqua, lo studente). Loanwords that
  begin with h, w, y, k, j or x, nouns beginning with ps, pn or gn and abbreviations (SMS, said l'SMS) are not
  asked, as their article varies; nor are
  nouns used only in the plural (soldi), nouns whose gender changes the meaning (il fine, la fine), person nouns used
  for both sexes (il or la medico), months and words the dictionary also lists as nouns (lunga).
- **Plurals** shows a noun you study whose plural is not just -o to -i, -a to -e or -e to -i, with its article
  (l'amico), and asks its plural (gli ___) among three or four forms: -ci or -chi (amici, laghi), -che or -ce
  (amiche), -cie or -ce (camicie, arance), -i or -ii (negozi, zii), a masculine noun in -a (problemi), the nouns that
  do not change (le città, i film) and irregular plurals (gli uomini, le uova). The wrong choices keep the noun's
  gender (amichi, not the feminine amiche; il duca, i duchi, not duche). Loanwords stay unchanged (i manager), so one
  whose dictionary lists an English plural is not asked; nor are nouns used only in the plural, abbreviations,
  shortened forms (il signor, po'), nouns with two accepted plurals, and the uncountable nouns the word list names
  (il coraggio, il nord, lo stress).
- **Verb forms** shows a verb you study, a tense (present, imperfetto, futuro semplice) and a person (io ___, tu ___,
  lui/lei ___, noi ___, voi ___, loro ___), and you choose the form among the tense's forms (for je ___, only those that fit je or j': je ___ of aller offers
  vais, vas, va and vont). The lui form is also
  the form of lei and the formal Lei. Verbs said of no person (piovere), verbs used in the third person (succedere,
  bastare) and pronominal verbs (chiamarsi, andarsene, esservi) are left out.

The meaning shown under a word is its first one that the dictionary does not label archaic, obsolete or dated. The
person cues and word lists are in `apps/web/src/lib/features/practice/grammarData/it.json` (CC BY-SA 4.0), reviewed by
AI agents acting as native teachers of Italian (`REVIEW-it.md`), not yet by a person; the articles follow the noun's
first sound (`italianArticles.ts`); the words, their forms and meanings come from your Italian dictionary
(`it-words`).

## French grammar drills

The same three drills for a French workspace (the French of France), built from the words of your cards.

- **Noun gender** shows a noun you study and two buttons: **le** or **la** (chat, maison), or **un** or **une** where
  the definite article would be l' and hide the gender (arbre, eau) or the noun begins with h (hôtel, hibou). After
  the answer the noun is shown with its article (une eau, un hibou). Abbreviations (TGV) are not asked; nor
  are nouns used only in the plural (lunettes, vacances), person nouns used for both sexes (un or une élève, un or une
  enfant), the months, est and ouest and words the dictionary also lists as nouns (mieux, pire).
- **Plurals** shows a noun you study whose ending could take more than one plural (also regular ones like pneus), with its article, and asks its plural
  (les ___) among three or four forms: -eaux, -aux and -eux (bateaux, tuyaux, cheveux; but pneus), -oux or -ous
  (bijoux, trous), -aux or -als (chevaux, festivals), -aux or -ails (travaux, détails), the nouns in -s, -x and -z that
  do not change (le bras, les bras; la voix; le nez) and irregular plurals (les yeux, les cieux, messieurs). Where the
  dictionary lists two plurals (yeux, œils) the first is asked and the other is never a wrong choice. Nouns used only
  in the plural and the uncountable nouns the word list names are not asked.
- **Verb forms** shows a verb you study, a tense (présent, imparfait, futur simple) and a person (je ___, tu ___,
  il/elle ___, nous ___, vous ___, ils/elles ___), and you choose the form among the tense's forms (for je ___, only
  those that fit je or j': je ___ of aller offers vais, vas, va and vont). Before a vowel or a mute h the cue is j'___
  (j'aime, j'habite; je hais): the dictionary does not say which h is aspirated, so the project keeps its own list
  (haïr, hurler; le hibou, la hache), which also gives the Starter cards le or la. Verbs said of no person (pleuvoir,
  falloir), pronominal verbs (se laver, s'asseoir) and verbs used almost only with se (se souvenir, se méfier) are left
  out.

The meaning shown under a word is its first one that the dictionary does not label archaic, obsolete, dated,
historical or of a region outside France (Quebec, Belgium, Switzerland; a label that also names France counts as France's). The person cues and word lists are in
`apps/web/src/lib/features/practice/grammarData/fr.json` (CC BY-SA 4.0), reviewed by AI agents acting as native
teachers of French (`REVIEW-fr.md`), not yet by a person; the articles and the list of aspirated h are in
`frenchArticles.ts`; the words, their forms and meanings come from your French dictionary (`fr-words`).

## Malay grammar drills

Two drills for a Malay workspace that need no AI key, built from the words of your cards.

- **Verb prefixes** shows a verb root you study with its meaning (baca, to read) and a short sentence with a gap
  (Adik sedang ___ buku cerita.), and you choose among four forms: the one that fits and three that do not, such as
  the other voice (dibaca for an active sentence, membaca for a passive one), a ber- or ter- form, or a wrong sound
  change of meN- (menbaca for membaca, mentulis for menulis). After the answer the sentence is shown whole with its
  English. A root is found by any of its listed forms, so a card for membaca practises baca too.
- **Counting words** shows a noun you study counted with a number and a gap (tiga ___ kucing), and you choose its
  counting word (penjodoh bilangan) among four: orang for people, ekor for animals, buah for things in general, biji,
  helai, batang, keping and others. Every counting word a teacher accepts for the noun counts as right, and none of
  them is offered as a wrong choice; buah is never a wrong choice for a thing. After the answer the phrase is shown
  whole with what the counting word counts.

The sentences, the counting words and the nouns they count are in
`apps/web/src/lib/features/practice/grammarData/ms.json` (CC BY-SA 4.0): about 100 frequent verb roots with 183
sentences, and 157 everyday nouns. They were written for qinqin and reviewed by AI agents acting as teachers of
Malaysian Malay (`REVIEW-ms.md`), not yet by a person. Only the words that file lists are asked.

## Korean drills

Three drills for a Korean workspace. They do not need your cards: their sentences, verbs and numbers are a list written
for qinqin, so they are there from the first day. Each question is an item with its own schedule; a right answer is
Good, a wrong one Again, and missed items go into the [mistake notebook](Mistake-notebook).

- **Particles** shows a short sentence with a noun and a blank (누가 왔어요? — 친구___ 왔어요.) and four choices, each
  the noun with a particle: the right one, the same particle's other form (친구이: the noun's last sound decides
  between 이 and 가, 은 and 는, 을 and 를) and the two other particles in the form that fits the noun (친구는, 친구를: the
  sentence decides). The sentences make one function clear: the answer to a question asking who or what does something
  (이/가), the answer to a question asking what or whom someone eats, buys or meets (을/를), and a contrast after
  "X는 …. 그런데" (은/는). Where a sentence also allows 은/는 as a contrast (오늘은 시간은 없어요), 에 is offered in
  its place.
- **Polite forms** shows a verb or adjective in its dictionary form (듣다) and asks its polite present (들어요) or
  polite past (들었어요) among up to four forms: the right one, the mistakes its class invites (듣어요 for an irregular
  verb conjugated as a regular one, 이워요 for a regular verb treated as irregular, 먹아요 with the other vowel, 되요 and
  됬어요, 가아요 left uncontracted) and the other tense. Regular verbs, 하다 verbs and the ㅂ, ㄷ, ㅅ, 르, ㅎ and 으
  irregulars; ㄹ verbs are regular in these forms (살아요).
- **Korean numbers** shows a number in digits with its counter (사과 3개, 사무실은 3층, 6월) and asks how it is read:
  native Korean before 개, 명, 살, 시, 마리, 잔, 권 and 시간 (세 개, with 한, 두, 세, 네 and 스무 before a counter, not
  하나, 둘, 셋, 넷, 스물), Sino-Korean before 분, 원, 층, 월, 일 and 개월 (삼 층; June and October are 유월 and 시월).
  From 20 up a count of things or people does not offer the Sino-Korean reading as wrong (이십 명 is heard too), and
  개월 is asked from 6 months up (세 개월 is heard too).

The sentences, verbs with their classes and forms, and counters are in
`apps/web/src/lib/features/practice/grammarData/ko.json` (CC BY-SA 4.0), reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW-ko.md`).

## Practice exams (Japanese, Chinese, German, Korean, Spanish, French, Italian, English and Russian)

**Practice → Practice exams** offers an exam in the style of the JLPT, the HSK, a common CEFR exam or the TOPIK
when the server has an exam pack for the workspace's language (bundled: JLPT N1 to N5, `ja-exam-n1` to `ja-exam-n5`;
HSK 1 to 6, `zh-exam-hsk1` to `zh-exam-hsk6`; German A1 to B2, `de-exam-a1` to `de-exam-b2`; the reading parts of
TOPIK I and II, `ko-exam-topik1` and `ko-exam-topik2`; Spanish, French, Italian, English and Russian A1 to B2,
`es-exam-a1` to `es-exam-b2`, `fr-exam-a1` to `fr-exam-b2`, `it-exam-a1` to `it-exam-b2`, `en-exam-a1` to
`en-exam-b2`, `ru-exam-a1` to `ru-exam-b2`). For Japanese: Pick a **full exam** (vocabulary, grammar and reading; 110 minutes at N1, 105 at N2, 100 at N3, 80 at N4, 60 at N5),
a **short exam** (the same parts, fewer questions, 30 minutes) or **one part only**. There is no listening part.

- Every exam is drawn at random from the pack's questions, type by type; questions you have not had come first. A
  reading text keeps all its questions on one screen with it.
- The timer runs from **Start**. Answers are not shown during the exam; change any answer, flag a question to come
  back to it, and see what is open in the question list and on the check page before you **hand in**. When the time
  ends, the exam is handed in as it stands. If you leave, the exam waits, but the clock keeps going; if the time runs out while you are away, it is handed in the next time you open Practice exams.
  **Show the instructions in my language** translates the exam's Japanese instructions where the pack has them.
- The **report** shows language knowledge and reading on the JLPT's 0–60 scale and an estimate of passing: the
  level's pass mark scaled to the 120 points of the two parts (N1 67, N2 60, N3 64), at least 19 in each part, and, at
  N1–N3, half the pass mark for one part alone. At N4 and N5 the JLPT counts both parts as one section, so the report
  shows one score out of 120 (pass N4 60, N5 54), and a single part is scored on the same 120 scale. Then come the results by question type, every missed question with its
  explanation, the **words to add** as cards (to your general deck) and the **grammar to repeat** with links to its
  lessons. With an AI key, **Ask the tutor** writes a short note on what to work on next. **Print or save as PDF**
  opens a printable report. Earlier reports and a score trend are under **All reports**.

Once you have opened Practice exams online, the app keeps every level on the device, so you can start an exam without
a connection, and a handed-in exam is sent when you are back online.

For Chinese, the exams follow the new HSK (in force from July 2026, the levels of the app's HSK word lists): a
**full exam** has reading (matching replies, words for the gaps, short and mid-length texts, three choices each) and
writing (the character for the pinyin in brackets, typed), 40 minutes at HSK 3. HSK 4 is reading only (its writing
is free writing): words for the gaps, short and mid-length texts with four choices, and sentences to put into the
numbered gaps of a text, 30 minutes. HSK 1 (15 minutes) and HSK 2 (25 minutes, with characters from pinyin) print
the pinyin over every word, as the papers do. HSK 5 (35 minutes) and HSK 6 (40 minutes) are reading only too: cloze
texts (a word for each numbered gap), long texts with four choices, and at HSK 5 parts of a text to put in order
(which part comes in each place), at HSK 6 sentences to put into a text. In the matching parts the options stand beside the questions and each is used
once at most. There is no listening and no free writing. The pack is
written in simplified characters; a workspace that reads traditional sees each exam converted, and a typed character
counts in either script. The **report** scores each section taken out of 100 and estimates a pass at 60% of their
total.

For German, the exams follow the kinds of tasks of common CEFR exams (A1 to B2: 40, 50, 65 and 75 minutes; the levels open on the one
after the level you said you know): **vocabulary** (the word for the gap), **grammar** (the form for the gap, and a
short text with numbered gaps) and **reading** (short messages and signs, notices to match to people's situations, and
a longer text), three choices each, marked a, b, c. Gaps are drawn as a blank line. There is no listening, writing or
speaking. The **report** scores each part taken out of 100 and estimates a pass at 60% of their total; the grammar to
repeat links the lessons of the German grammar pack you have installed (English or Croatian).

Spanish, French, Italian, English and Russian have the same kind of exam at A1 to B2 (40, 50, 65 and 75 minutes), in the
style of the DELE (the Spanish of Spain), the DELF (the French of France), the CELI (standard Italian), the Cambridge
English exams (British English) and the TORFL (ТРКИ): the same parts, three choices marked a, b, c, and the same
report. Explanations are in English and German (for English: English, German and Croatian); the grammar to repeat
links the lessons of the language's grammar pack you have installed (`es-grammar` or `es-grammar-de`, and so on;
`en-grammar-de` or `en-grammar-hr`).

For Korean, the exams follow the reading parts of TOPIK I and TOPIK II, with four choices marked ①–④. **TOPIK I**
(levels 1 and 2) is 60 minutes for 40 questions: what a text is about, a word or form for the gap, a notice to check,
a text to match, the writer's main idea, sentences to put in order, a sentence to place in a text, and texts with two
questions. **TOPIK II** (levels 3 to 6) is 70 minutes for 50 questions: grammar gaps and expressions of the same
meaning, ads and notices, graphs and news items, sentences to put in order, texts with a blank, newspaper headlines,
the main point of a text, a sentence to place, and longer texts (essays, explanations, editorials and fiction) with
two questions. There is no listening or writing. TOPIK has no pass mark but levels set by the score, so the
**report** scores reading out of 100 and shows the level it reaches, the real marks scaled to the reading points:
level 1 from 40 and level 2 from 70 on TOPIK I; level 3 from 40, 4 from 50, 5 from 64 and 6 from 77 on TOPIK II.

A handed-in exam is a study event (`exam`) that keeps a copy of its questions, so its report stays the same when the
pack changes; it counts one point on the heatmap. For developers: `docs/contracts/exam-packs/README.md`.

## What a drill answer counts for

Each answer is saved as a study event (`drill.<drill>`), like a review: it is sent at once, or later when you are
offline. It counts for:

- the **heatmap** and the **weekly summary** (one point per answer, each drill as its own activity), and **daily
  goals** (a goal of drill answers);
- **XP**: 5 per answer, 5 more for a right answer (Good) and 10 for an Easy one;
- your **streak**, and the streak and days-active [milestones](Milestones): a day with a drill answer is a study day.

Practice is a feature you can switch off in Settings → Features; switching it off hides it and deletes nothing. Single drills can be hidden in a workspace too (Settings → Features → Practice drills, or the goals picked in Setup); a hidden drill leaves the list and the weakest round, and its answers stay.

For developers: the conjugation rules are in `docs/contracts/conjugation/`, the measure-word and counter rules in
`docs/contracts/counters/` (the table and its review notes: `server/internal/counters/table/`), the look-alike rules in
`docs/contracts/lookalikes/` (the sets and their review notes: `apps/web/src/lib/features/practice/lookAlikes/data/`), the translation exercises in `docs/contracts/translation/`, the sentence dictation in `docs/contracts/dictation/`; the drill rules are in `docs/contracts/drills/` (item keys, the event, schedules, the rounds, counting) and
[Development](Development#drills) explains how a drill plugs in.
