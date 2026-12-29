# Flashcards: study sessions

Flashcards are part of the app (you can switch them off for yourself in [Settings → Features](Settings-tour#features)). To add a word, open any word or character entry and press **Add to deck**; the card joins the General deck and keeps the entry's first example sentence for context (**Choose a deck** picks another deck). Words also come in from the Reader popup, the Reader's Words tab, the lookup history, and the starter and level decks on the [Decks page](Flashcards-decks-limits-vacation).

## Starting a session

**Study all** on the home page and on the Study place (Study in the bottom bar) opens the **study window** (a bottom sheet on a phone; Escape, the close button or the Android back button closes it). It holds:

- **What**: the decks or the level a session draws from ("All my decks", "My decks · 3 of 4", or a level such as "HSK 3.0 · 3"). It opens **What to study**: **From** **My decks** (each deck with what it has due today; tick the ones to study) or **A level** (a scheme and a level, studied whether or not its words are in your decks). **Advanced: limits, order, card kinds per deck** opens [Advanced settings](#advanced-settings), and **Done** goes back. A line under What says why nothing can start, such as "Nothing is due and no new cards are left in the selected decks"; on a vacation day the vacation line and a link to change it take its place.
- **Mix in**: the **card types** as switches, each with how many of its cards are waiting. Only the types your workspace language has show (Spanish has no Writing or Tone), Reverse and Cloze only when one of your decks switches them on, and only the types that have something to study now in the chosen decks or level, due or new. Before it counts, the server tells the app which of your words can make a Word Salad or Cloze card (an example sentence), a Writing card (a character with stroke order), a Tone card (a clean pinyin reading) or a Reverse card (a gloss), so no card is promised that the session would then drop. A type without cards is left out, with one short line saying why ("Word Salad and Cloze: no example sentences for these words yet."; an administrator is also told that example sentences are installed with `qinqin seed`); your choice of it is kept and the switch comes back once it has cards. At least one visible type stays on. A change is saved at once (only what you changed, so a change made on another device meanwhile stays); right after signing in on a new device the switches wait until your saved setup has arrived.
- **Grammar review** (while Grammar is switched on in Settings → Features), a switch with the number of grammar points to review now: on, a session runs the [grammar review](Grammar-lessons#review) after its cards, and Start is possible with only grammar points due. It is saved with the setup like the card types.
- **Length**: **Today's plan** (the cards a session holds under your limits) or **All due**, which ignores the limits and every daily limit (your own and the default 20 new and 200 reviews per deck) for that one session, in deck and level sessions alike, so every due review and new card is included. Each shows its count. The choice is not saved: the window opens on Today's plan.
- **Start**, with the number of cards (and grammar points) the session will hold.
- Under Start, **Review ahead or cram…** and **Focus session…** open [More ways to study](#more-ways-to-study).

The setup is saved for the workspace on your account, so it is the same on every device and in the Android app, and it is used by every later session. Until you narrow it, every deck of the workspace is studied, new decks included. When something it names is gone (a deck deleted, a level pack removed, a card type the language does not have), the modal falls back for that part alone and says so in one line ("Your level is no longer installed; studying your decks instead"); nothing is changed until you change something. A change made offline is kept on the device ("Not saved yet") and saved when the server can be reached; one the server refuses is dropped and the line says why. Signing out removes such an unsaved change from the device.

**Study this deck** on a deck's page, and **Study this level** on a level deck, study just that deck or level with your limits; they never change the saved setup.

### Advanced settings

**Advanced settings** (`/study/advanced`, from **What** and then **Advanced: limits, order, card kinds per deck** in the study window) has every control; each change is saved at once, and **Back to study** returns to the page you came from with the modal open. A direct visit to `/study` opens the modal over the home page.

- **This session**: what a session would hold ("Today: 18 reviews and 5 new") and the type warnings. The **card types** follow the modal's rule: a type with nothing to study is left out with the reason; Reverse and Cloze show when your decks would have such cards once switched on (the switches on a deck's settings stay available, so a deck can be prepared before it has cards).
- **Limits**: new cards and reviews (a session stops after these counts, reviews first; saved when you leave the field), the **Order of new cards**, the **Order of card types**, and **Scheduling: …**, which opens the [scheduling page](Scheduling-and-FSRS).
- **Session source**: **My decks** or **By level** (see below).
- **Decks**: tick the decks to draw from; **All decks** keeps every deck, including the ones you create later. Creating, renaming and deleting decks is on the [Decks page](Flashcards-decks-limits-vacation).
- **Browse cards**, under the decks, opens the [card browser](#the-card-browser), where you move, suspend, tag, reset or delete many cards at once.
- **Card types**: pick at least one. A session queues only the types you selected, so a Tone-only session never shows a vocab card, and a type with nothing to study says so ("Tone: nothing to study in the selected decks right now"). Reverse and Cloze here switch the type on or off in every deck; the home widget counts the same types.
- **Per-deck settings → Per-deck card types**: the Reverse and Cloze switches of a single deck.

### Order of new cards

The order decides which new cards come first; reviews always come first and in due order (kept roughly when they mix card types, see below), and the daily limits are unchanged. The default is **Random**: the new cards (and, in a level session, the words or characters of the level) are shuffled, so you do not meet them in dictionary or list order. The shuffle is fixed when you press Start: reloading the same session shows the same order. Levels themselves stay in sequence, since a level session studies one level. Other choices: in a deck session "As each deck is set" (each deck's own setting, deck Settings, New cards), "In the order added", "Most frequent first (<list name>)" or "By level: <scheme>"; in a level session **Level order** or, for a word scheme, **Most frequent first** (word frequency does not rank kanji). When the selected decks use different orders and you chose "As each deck is set", the session uses the order added and says so. The frequency choice appears only when a frequency list of the workspace language is installed. The ranks need the server: offline, or when the request fails, the session keeps the order added and shows "Frequency order needs a connection; using the order added". A deck's own setting is unchanged: its default is still the order added.

### Order of card types

A session mixes its card types: instead of all the Vocab cards and then a block of Writing, Tone or Cloze cards, you meet the types interleaved (on the card they are named by what you do, Recognise for Vocab, Write for Writing and so on; see [The session screen](#the-session-screen)). Two cards of the same word are kept apart, so a word's Vocab card straight before its Writing card does not give the answer away: never back to back when the session allows it, and a few cards apart in longer sessions (at least one other card between them when the reviews, or the new cards, of a session number fewer than 8, two below 16, three from 16). A session that cannot keep them apart (say only one word's four types) still starts, as close to that as it can. In a deck session a new word always starts with its Vocab card; its other types follow later in the session. Reviews still come first and in due order (a card moves only a few places, so the most overdue ones stay at the front whatever their type), and an order you chose for new cards (**Most frequent first**, **Level order**) still holds roughly. A session of a single card type keeps its order exactly. The mix is fixed when the session starts, from the study modal or a deck's or level's **Study** button, so reloading the same session keeps it; the next session is mixed differently. Limits, burying and the re-show of Again cards are unchanged.

Choose **Grouped by type** to drill one type at a time: reviews first, then the new cards, each grouped in the order Vocab, Word Salad, Writing, Tone, Reverse, Cloze (a card may move one place so a word is not back to back where one group ends and the next begins). Like the order of new cards, the choice belongs to the setup of this tab. The rule is specified in `docs/contracts/cards/` (Session mix).

### Level sessions

Choose **By level**, pick an installed scheme (HSK, JLPT, Jōyō grades, Kanji Kentei, 通用规范汉字表) and one of its levels; each level shows how far you are ("HSK 2 — 3 of 80 learned", by the same rule as Progress → Characters). A word that already has a card reuses it; the rest get a card in the General deck when you first grade them, so abandoning a level session creates nothing.

- **Word levels** study vocab cards only; the other card types apply to deck sessions.
- **Character levels** (JLPT kanji, Jōyō grades, Kanji Kentei, 通用规范汉字表) have two cards per character: **Vocab** (recognition: the glyph alone, then its readings and meanings) and **Writing** (the readings and meanings, then write the glyph). A character's writing card joins a session only from the learner day after its recognition card was first reviewed; a writing-only session has no such wait. Characters without stroke data or meanings get no writing card, and neither does a character whose writing card you removed (as in deck sessions). The new-card limit counts cards, not characters.

## Card types

| Type | What you do | Needs |
|---|---|---|
| Vocab | See the word; press **Show answer** for its reading (with play), meanings and the example sentence with the word blanked | any word |
| Word Salad | Rebuild the example sentence from shuffled tiles: tap a tile to place it, tap a placed tile to remove it, **Undo**, then **Check** (or **Show answer**). Or drag: a tile from the pool to any place in your sentence, a placed tile to a new place, a placed tile back to the pool (with a mouse, a finger or a pen) | an example sentence |
| Writing | Draw each Han character stroke by stroke (order and direction are checked); **Show strokes** reveals the current character; kana stay visible | Han characters with stroke data from the installed strokes pack |
| Tone | Swipe the tone's shape on each syllable pad (a tap is the neutral tone), press 1 to 5, or use the small button in a pad's corner, which opens its five tones | a Chinese word with pinyin (Chinese workspaces only) |
| Reverse | See the meaning, recall the word; typing, then **Show answer**; the reading is a [hint](#hints) | a word (not a character) with a meaning |
| Cloze | Fill the gap in an example sentence of the word (choose at first, type once learned); the translation is shown, the reading after the answer | a word with an example sentence that contains it |
| Read the sentence | Read a sentence you saved, then **Show meaning** (Space or Enter): its translation, the readings of the words you do not know yet (hidden romanisation stays hidden), and where you read it, linked. Tap a word of the sentence to look it up. Grade yourself. No translation yet? **Add a translation** or **Translate with AI** (your own key, marked "Translated by AI") right on the card | a card you made: **Reading card** in the reader's popup or on the word's page |

- **Read the sentence** cards (#184) exist only when you make them, one per sentence: in the reader, a word you study offers **Reading card** next to **Save this sentence**; on a word's page every sentence of your own has **Reading card**. They go to the word's decks (General when the word is not in study) and are studied like any card, unless you untick **Read the sentence** in the study setup (the chip shows once you have such a card). They are separate from Word Salad, which rotates through the word's dictionary and saved sentences. Removing a word leaves its Read the sentence cards; remove them on the deck page (open the word's row) or remove the sentence on the word's page. A review counts 15 EXP; it does not count toward mastery.
- **Word Salad** tiles can be dragged (#291): while you drag, the other tiles make room and a marker shows where the tile lands; under a finger the tile rides above it, and the page does not scroll. Released away from both rows, a tile goes back where it was; Escape cancels a drag. A quick tap stays a tap. With the keyboard, **Alt+←** and **Alt+→** move a focused placed tile one place, and a screen reader hears "学校 moved to position 2 of 3". Moving tiles before **Check** is not a mistake and not a hint.
- **Word Salad** gets harder as a card settles: new or short-memory cards (stability under 4 days) show word tiles with the translation; middle cards (under 21 days) hide the translation behind **Show translation**, which counts as a hint; long-memory cards (21 days or more) split every word into single characters. The tier is named on the card. If the sentence cannot be cut into words, each character becomes a tile.
- **German typed answers**: a keyboard without ä, ö, ü and ß can type ae, oe, ue and ss on reverse, cloze and dictation cards and in sentence dictation (`Strasse` is right for Straße); a letter left out is still wrong. On a reverse card you may type a noun with its article (`das Haus`), and then only the right article counts, so typing the article practises the gender.
- **Writing by typing**: instead of drawing, you can type the word with your keyboard or an input method (pinyin, kana) and press Enter or **Check**: the whole word as shown, its kana included; a variant form (traditional for simplified) does not count. Right is Good; a wrong or missing character is Again, and the answer marks it (a wrong character struck through, a missing one underlined with dots); **Show answer** with nothing typed counts every character as revealed. Choose it for every writing card in Settings → Study → More study options → **Writing cards**, or press **Type instead** on a card before you draw a stroke or take a stroke hint (**Draw instead** goes back until you type something). **Type instead** is offered also when the pad could not load the first character. A typed review counts like a drawn one, also on the character mastery map. Picking the right character among an input method's candidates is easier than drawing it from memory, so it is an alternative for those who cannot draw, not a shortcut ([Accessibility](Accessibility)).
- **Writing** helps after 3 misses on one stroke: that stroke lights up with its start marked and then stays faintly on the pad until you draw it. Only that stroke is shown, never the rest of the character, and the same happens for any later stroke you miss 3 times. Each of these counts as a hint in the review, like a press of **Next stroke hint**.
- **Joined strokes**: you may draw strokes that flow into each other in one motion, as many people do: き's third and fourth strokes, さ's last two, こ, い, the dots of 心. A join is accepted where a stroke ends near the next one's start or ends pointing at it (its hook or flick leads there); drawing the strokes one by one works as before, and the order still counts.
- **The writing pad** grows with the screen: on a phone it takes the full width where the height allows, and shrinks just enough to keep the feedback line above the buttons at the bottom; on a computer it is a little larger than before. Turning the phone resizes it, also in the middle of a character. The scripts trainer's Write mode uses the same pad.
- **Tone** swipes: up = 1; up-right or right = 2; down then back up = 3; down-right, down, down-left or left = 4; a tap = neutral (5). A character with several readings accepts any of them (行 can be háng or xíng).
- **Tone sandhi** (#300): words are checked against the dictionary's tones, and the tone a syllable is spoken with is right too. In 不客气 the dictionary says bù kè qi, but 不 before a fourth tone is spoken bú, so both 4-4-neutral and 2-4-neutral are right; the same for 一 (一个 yí gè, 一起 yì qǐ; it stays yī alone, at the end, in 第一 and in numbers like 十一) and for third tones in a row (你好 ní hǎo, 展览馆 zhán lán guǎn). The answer shows both where they differ: **bù → bú** (with pinyin hidden, the tone numbers and contours). Settings → Reading aids → **Tones** has two switches per workspace: **Show tone sandhi** (on; off shows only the dictionary's tones) and **Grade spoken tones** (off; on, only the spoken tones are right, and the card says so).
- **Meanings on a card** (#503) come from every dictionary in your meaning language at once (the language of the first dictionary in the order you set in Settings → Dictionaries and packs; a word that language has no meaning for shows the others), in that order, each under its name, with a Yomitan dictionary's formatting as in the Reader's lookup; the answer may scroll on a phone. Only vulgar and derogatory meanings stay behind **Show n more meanings**; slang keeps its place, labelled. A dictionary switched off, or kept out of the reader and hover lookup, is left out (unless that would leave none), as set in the workspace the session studies. The reverse card's prompt and the writing card's meaning come from your first dictionary that has one.

### Companion cards

An example sentence an AI wrote for you ([AI examples](Searching-and-entries#ai-examples), the ones you kept) is marked **AI-written** on every card that shows it: Word Salad, cloze and the vocab answer. Kept AI examples count as your own sentences, so they come before the dictionary's examples.

Sentence (Word Salad), writing and tone cards are **companions** of the vocab cards in the chosen decks. They share the new-card limit and each one is created only when you grade it for the first time, so abandoning a session creates nothing. A word that does not qualify (no sentence, no drawable character, no pinyin) is never planned: the server says which words qualify before the session is planned (asked again after ten minutes). Should a card still turn out unusable when it comes up (a sentence pack removed meanwhile), it is skipped and the next planned companion takes its place (at most `max(30, 2 × new-card limit)` times per session), and the word is not planned for that type again in this sign-in. A Chinese word written with one character (是, 我; a character entry of the dictionary, as in the course's first units) gets its Word Salad, Tone and Cloze cards like any word, its example sentences from `zh-sentences-tatoeba-chars`; it still has one Writing card, which waits for the learner day after its first review, and no Reverse, Listening, Dictation or Speaking card. A word gets one sentence card, and it shows a different sentence each time it comes up: the word's first eight example sentences in turn, your own (saved from the reader, typed on the word's page or kept AI examples) before the dictionary's. A sentence you add joins the turn at once; one that disappears simply drops out. A card that comes back after **Again** in the same session keeps its sentence. A word whose grammar lesson you have passed gets no new sentence or cloze card ([Grammar lessons](Grammar-lessons#review)). Companions are planned in deck sessions only.

### Reverse and cloze cards

They appear once in the setup's **Card types** list. Checking one enables it on every deck at once; **Advanced settings → Per-deck card types** has the switches for a single deck. A deck with neither enabled behaves as before. They are created the first time you grade them, at most one reverse or cloze card per word and session (reverse first). After you answer a reverse or cloze card of a word, the word's other cards are buried until your next learner day, and the other way round ("2 related cards are buried until tomorrow"): they stay due but are left out of the queue and counts. Vocab, sentence, writing and tone cards do not bury each other. Reverse and cloze reviews give XP and count for streaks and the heatmap but not for character mastery.

### Speaking cards

A **Speaking** card (on the card: **Say it**) shows a word and its reading; you say it and grade yourself. Switch it on like Reverse and Cloze (the setup's **Card types**, or a deck's card types); it is planned as a companion of the word's vocab card, at most one opt-in card per word and session, and buries the word's other cards until tomorrow like them. The three round buttons: **Play the model** (the word's recording, the AI voice, your server's natural voice or the device voice, in that order; **P** plays it too), **Record** and **Play your recording**.

- **The microphone** is asked for the first time you press **Record**, never before. While recording, the button turns into **Stop recording** and a line says "Recording…"; a take stops by itself after 20 seconds. The microphone is released as soon as the take ends.
- **After a take** the grades show, with your sound wave, one line of advice and the meaning. The wave is drawn as rounded bars like a voice message, labelled **You** with its length. When the word has a recording from an audio pack, the model's wave (**Model**) is drawn above yours on the same time line; **Overlay** puts both on one row (the model's bars as outlines, yours filled and see-through). Under **Play** you hear the model, your recording or **Both together**, lined up as drawn; the bars fill in as it plays (with reduced motion they stay still), and pressing the playing button again stops it. Drag your recording sideways to line it up with the model, or move it with the arrow keys (10 ms a step; Page Up/Down 100 ms; the position is read out); **Align** snaps it to the analysis's best match as a start. **Show pitch** (off by default) draws the pitch lines over the bars: the model's dashed, yours solid. Without a recording, the voice that reads the word out is the model instead, labelled by voice: **Model · AI voice** when you switched the AI voice on (the same clip **Play the model** plays, so it is not fetched twice); else **Model · natural voice** where your server offers the natural voice for the language ([Settings tour](Settings-tour#sound-and-speaking)): your own server makes it from the word's text and reading (never from your recording, and the line under the buttons says so), and **Play the model** plays exactly the clip the wave was drawn from; else **Model · device voice** in the Android app, where the phone's voice speaks the word into a short file that stays on the phone and is deleted as soon as it is read. The order is the same in the app and in a browser: the server's natural voice comes before the phone's own. Offline, with **Device voice only**, or when the server is busy or fails, the natural voice is skipped and the next voice is the model. In a browser the device voice cannot be captured, so with only that voice there is just your wave, with a note saying the comparison needs a recorded model; a clip that came back silent is never drawn as a flat model wave either (the same note). Overlay and Show pitch stay as you set them for the next take; the waves are only in memory and go with the take. Mandarin words get the tone of each syllable checked ("xiāng: that sounded like tone 3, not tone 1"), Japanese words where the pitch fall is when a pitch-accent pack is installed. The advice never grades for you: the pitch tracking is tuned on synthetic voices and may be wrong for yours. **Record again** as often as you like.
- **Was it understood?** Online, after a take, **Check if it was understood** sends the take to a speech recogniser and shows what it heard, syllable by syllable (Chinese), mora by mora (Japanese) or word by word: heard as meant, the same sound written another way (他 for 她), another tone, another sound, not heard, or heard extra. Where both sides have readings it names the sound that differed (the start sh sounded like s, the end -ng like -n, tone 4 instead of tone 3; a long vowel, っ or ん missed; が heard as か) with a short tip. Before anything is sent the line under the button names who will hear it: your AI provider's transcription (OpenAI or Google Gemini, with your key), or your server's (its AI key, or a Whisper server your administrator added). The take is sent only on that press and kept nowhere; the text you meant is not sent. Speech recognition can be wrong, most of all with single words: it tests whether you were understood, not whether you sound like a native speaker, and the result says so. Without a provider that can transcribe, the card says how to add one. How it compares: [the hearing contract](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/hearing/README.md); what a real sound scorer would take: [Pronunciation scoring research](Pronunciation-scoring-research).
- **How strict** (Settings → Sound and speaking: Easy, Normal, Strict; Normal by default, a setting of this browser for your account) decides how clear a mistake must be before the advice names it. Strict names a wrong tone or pitch fall as soon as the measurement allows; Normal and Easy wait for a clearer one and otherwise say it is hard to tell. "Sounds right" needs the same certainty at every level. The feedback is a guide: you grade yourself.
- **No microphone** (refused, missing or busy) or **no model**: the card says why and still works. **Grade without recording** is always there.
- **Your recordings stay on your device.** Nothing is uploaded unless you press **Check if it was understood**, and the pitch is measured on the device. By default a take is only in memory and gone when you leave the card. With **Keep my recordings** on (Settings → Sound and speaking, off by default, a setting of this browser for your account), the last take of each graded speaking card is kept in this browser (the first take of a word and its two latest, 40 MB at most), and the card offers **Play your first try** so you hear how you improved. Turning it off (after asking) or signing out deletes them. They are not in a backup and never on the server.
- Reviews count for XP (10), streaks, the heatmap and goals, not for character mastery.

**Listening** cards have **Slower** next to the play button (three quarters speed). On the answer of a listening, a dictation or a vocab card, **Say it** opens the same recorder to repeat the word after the model (shadowing). It changes no grade, keeps nothing and is not counted in your statistics.

**Say it** is also on a word's dictionary page (under its readings), in the reader when you select a line (in the selection's popup) and under each example of a grammar lesson. A word is compared with its recording and checked as on a speaking card; a sentence is spoken by the AI voice, the natural voice or the device voice and you see your sound wave beside that voice's (the AI voice, the natural voice, or the device voice in the Android app; in a browser the device voice shows no wave) and, with Show pitch, the pitch lines, without tone or pitch verdicts (they are tuned on words). Nothing asks for audio or the microphone until you press it, and the take is gone when you close it.

## The session screen

A session is an open page, not a card in a box. At the top: a close button (**End session**: back to the page the session was started from, with the study modal open), a thin progress line and the count ("4 / 20"; a card that comes back is one more showing, so an Again turns "3 / 20" into "3 / 21", and the line uses the same total), and the **card options** button, which stays in place, disabled, for the moment between two cards (the next card is prepared while you answer the current one). Every card type then has the same four parts in the same places: the **task name** in the accent colour, then one line of small outlined tags: the level first, then the Word Salad tier, "Again, look 2 of 3" on a re-show or "new", and the deck in the accent colour; at most three, the last place "+n" for the rest, a long tag cut short, and a deck named after its level is not shown twice, the **prompt**, the **answer area** (nothing, an underlined field, choices, word tiles, the writing pad or the tone pads) and, below a thin line, the **answer** (reading and play button, meanings and source, your note). The card types are not colour-coded.

The session names each exercise by what you do; settings, decks and the XP breakdown keep the card type names:

| On the card | Card type |
|---|---|
| Recognise | Vocab |
| Recall | Reverse |
| Fill the gap | Cloze |
| Build the sentence | Word Salad |
| Write | Writing |
| Tones | Tone |
| Listen | Listening |
| Listen and type | Dictation |
| Say it | Speaking |

The actions sit at the bottom of the screen. Before the answer there is one button: **Show answer** (Recognise; Recall while the field is empty; Fill the gap when choosing, where picking a choice is the answer), **Check** (Recall once something is typed, Fill the gap when typing, Build the sentence, Tones) or **Show strokes** (Write; only once the character's stroke data has loaded). After the answer the four grade buttons take its place. **End session** stops early; what you graded is kept.

### Keys

| Card | Keys |
|---|---|
| Recognise | Space or Enter shows the answer, then 1 to 4 grade; P plays the word after the answer |
| Recall | type the word and press Enter to check; Space or Enter outside the field shows the answer; 1 to 4 grade |
| Fill the gap | 1 to 4 pick a choice, or type the word and press Enter; then 1 to 4 grade |
| Build the sentence | tap the tiles in order (or Tab and Enter), then **Check**; 1 to 4 grade once checked |
| Write | draw with mouse, pen or touch, or type the word and press Enter (Check); 1 to 4 grade once done |
| Tones | 1 to 5 set the highlighted syllable's tone (5 is neutral), ← and → move, Backspace clears, Enter checks; then 1 to 4 grade |
| Every card with a hint left | H asks for the next hint (Alt+H inside a text field, where H is a letter) |
| Every card, once one was graded | Z goes back to the card graded before (see [Changing a grade](#changing-a-grade)); there 1 to 4 change its grade and Esc returns |
| Every card you already have | S suspends it (see [Suspending a card](#suspending-a-card)) |
| Every card | a long press on the card, or **Card options** (⋯) at the top, opens the card menu (see [The card menu](#the-card-menu)) |

## Hints

Every card can offer a small **Hint** button (and the H key) that shows one more piece of help each time you press it, in a fixed order: the word's **reading** (kana, pinyin or zhuyin, above the word like furigana), then its **picture**. The picture is offered only for words that have one (a bundled picture set is installed on the server) and while the **Pictures** visual aid is on ([Settings tour](Settings-tour)). The answer of a Recognise, Recall or writing card also shows the picture, with its credit, unless the hint already showed it. The Hint button disappears when no hint is left, and after you answer.

What a card offers is set in Settings → Study → More study options → **Hints**, for each kind of hint and each card type: **Always shown** (part of the front), **As a hint** (hidden until you ask) or **Never**. By default the reading is a hint on Recognise, Build the sentence, Recall and Fill the gap cards, always shown on Write cards (as before) and not offered on Tones (it would be the answer).

With a romanisation hidden (Settings → Reading aids → **Romanisation**), the reading hint shows only the readings you see (kana; zhuyin when only pinyin is hidden), and the hidden romanisation is the **last** hint step: it counts as a hint like the others, and it is never shown on the front or the back unasked. Tones cards with pinyin hidden name each pad by its character and show the answer as the tone number and its contour. In Starter mode a Japanese word starts at the kana (no romaji under it), and a Chinese word is introduced by its picture, sound and characters (zhuyin stands in for pinyin when it is shown).

Asking for a hint costs a little: the suggested grade goes down one step (Easy to Good, Good to Hard; a card you grade yourself is suggested Hard, and Hard and Again stay as they are). One hint or three, the suggestion drops once. You can still press any grade. Hints that are always shown do not count, and neither does the extra help a card has always had (the stroke hint on Write cards, the translation on Build the sentence). The number of hints you used is stored with the review.

## Starter mode

For people who are new to a language (Japanese, Chinese, Russian, European Portuguese, Spanish, Malay, Korean, Lithuanian, German, English, Italian and French so far). You get a short set of common, picturable words, the **Starter words**, in your own decks, and each word starts as a picture with its pronunciation. The more you get to know **that word**, the more of the real script it shows. It is a display rule only: the cards, their history and their schedules are the same with Starter mode on or off.

| Stage | Japanese front | Chinese front | Russian front | Portuguese front | Spanish front | Malay front | Korean front | Lithuanian front | German front | English front | Italian front | French front |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | picture and romaji | picture and pinyin | picture and the word with its stress mark (ко́шка) | picture and the word with its article (o gato) | picture and the word with its article (el gato, el agua) | picture and the word (kucing) | picture and the word, its pronunciation below where it differs (학교 [학꾜]) | picture and the word with its accent marks (vaĩkas) | picture and the word with its article (die Katze) | picture and the word (cat) | picture and the word with its article (il gatto, l'acqua) | picture and the word with its article (le chat, l'eau (f.)) |
| 2 | picture and hiragana with romaji | picture and hanzi with pinyin | the word with its stress mark, picture as a hint | the word with its article, picture as a hint | the word with its article, picture as a hint | the word, picture as a hint | the word with its pronunciation, picture as a hint | the word with its accent marks, picture as a hint | the word with its article, picture as a hint | the word, picture as a hint | the word with its article, picture as a hint | the word with its article, picture as a hint |
| 3 | picture and hiragana | hanzi with pinyin, picture as a hint | the normal card | the normal card | the normal card | the normal card | the normal card | the normal card | the normal card | the normal card | the normal card | the normal card |
| 4 | hiragana, picture as a hint | hanzi, picture as a hint | | | | | | | | | | |
| 5 | kanji with hiragana above (furigana), picture as a hint | the normal card | | | | | | | | | | |
| 6 | the normal card | | | | | | | | | | | |

Loanwords show katakana where hiragana is used above. Words that are normally written in kana stop at stage 4, which is their normal card. "Picture as a hint" means the picture is hidden until you press **Hint** (or H), the same control and the same grading rule as every other hint. The meaning is always on the back, and the play button is on the front at every stage. A Chinese word at stage 1 shows its characters on the back with the meaning, so you have seen them before stage 2 shows them on the front.

A word moves up when you answer it **Good or Easy on a different day** (at least twelve hours after the last answer that counted): one step for the first answer, then at 2, 3, 5 and 7 such answers for Japanese (1, 2, 4 and 6 for Chinese). Russian has no second script to step through and no romanisation on cards, so its stages let go of the picture: it stays on the front until 2 such answers, and the word reaches its normal card at 4. European Portuguese works the same way, and a noun is shown with its article (o gato, a casa, os óculos) so you learn its gender with it; the IPA stays on the back. Spanish (the Spanish of Spain) does the same with el, la, los and las (el gato, la casa, las gafas), and a feminine noun that begins with a stressed a takes el, as Spanish says it (el agua, el hacha; but la abuela). Korean too: the word is shown in Hangul with its standard pronunciation in brackets below it where the sound differs from the spelling (학교 [학꾜], 음악 [으막]), and never in romanisation. Lithuanian works the same way, with the word's accent marks (vaĩkas, rankà) showing where the stress falls and how the syllable sounds (a few words the dictionary has no accent marks for show as written). German too, with der, die or das before a noun (der Hund, die Katze, das Haus) so you learn its gender with it. English (British English) too, with the word as written (cat, railway station), never in IPA; the IPA stays on the back. Italian too, with the noun's article chosen by its first sound (il gatto, lo zaino, l'acqua, la casa) so you learn its gender with it, never in IPA. French (the French of France) too, with le or la before a noun (le chat, la maison), and where the article is elided, which hides the gender, the gender after it as dictionaries write it (l'eau (f.), l'arbre (m.)); never in IPA. **Hard** keeps the word where it is, and **Again** drops it one stage. The first time a word reaches a new stage its card says what changed ("New: now with hiragana").

Turn it on in Settings → Study → More study options → **Starter mode**, or accept the offer on Home when a workspace has nothing in it yet. The same place adds the Starter words to your decks (deck "Starter words") and lets you apply the mode to **the Starter words only** or to **all your vocabulary cards**. Switch it off and every card shows normally; nothing is lost. The Starter words are about 150 everyday words per language with pictures (people, numbers, school, the body, food and drink, home, clothes, transport, places, colours, nature, animals and a few actions), in an order meant for the first weeks; the offer and Settings say how many there are. They were reviewed by agents acting as native-speaker teachers, not yet by a person.

## Your notes on the answer side

When a card's answer is shown, your note on the word (see [Searching and entries](Searching-and-entries#your-note)) appears below the card, for every card type, level sessions included. It never shows before the answer, since a mnemonic often gives it away. Notes are loaded once when a session starts, so a note edited meanwhile in another tab appears in the next session; an offline session shows none, and a session never waits for them. Turn them off per workspace in Settings → Study: **Show my notes on the answer side**.

## Grading

Grade each card **Again**, **Hard**, **Good** or **Easy** (keys 1 to 4). Under each grade its button shows when the card would come back with it (`<1m`, `6m`, `10m`, `1d`, `4d`, `2 mths`, `1.4y`): the same scheduler computes it from the card's history, so the label is the schedule the grade gives. A button's name is what it shows ("Good 10m"), so voice control finds it by what you see; screen readers then hear it in full ("next review in 10 minutes, key 3"), and after a grade a short message confirms it ("Good. Next review in 10 minutes."); focus then moves to the next card's name. A re-show of a card you already graded in this session is practice: its buttons say **practice** instead of an interval, and nothing is recorded.

After a check the exercise suggests a grade: the suggested button gets a faint wash and a full-strength line, is focused and is named "(suggested)"; it never submits one, and never suggests Easy.

| Type | Good | Hard | Again |
|---|---|---|---|
| Word Salad | right on the first check | right after 1 to 2 wrong checks | 3 or more wrong checks, or Show answer |
| Writing | no mistakes (typed: the word right) | mistakes on at most 25 % of the strokes (typed: never) | more mistakes, or a revealed character (typed: a wrong or missing character) |
| Tone | all tones right | one tone wrong | two or more wrong |

## Changing a grade

Clicked **Again** when you meant **Good**? Press **Back** (next to the grade buttons, or the key Z) and the card you graded last comes back with its answer showing, your grade marked ("your grade") and the suggested grade as before; the exercise itself is not repeated. Press Back again to go further: up to the last 20 cards of this session. Choose another grade and it replaces the old one, then you are back on the card you were on; choosing the same grade, or **Return to the current card** (Esc), changes nothing. The card you were on starts again when you come back: an answer you had already revealed stays revealed, but a half-typed answer, half-placed tiles or tones, or a half-drawn character are cleared. At the end of the session **Change the last grade** does the same for the last card, and the card menu's **Undo the last grade** does it from any card.

A changed grade undoes what the old one did in the session: an Again card's re-show is taken out again (unless you already saw it), and changing to Again queues one, a few cards later. The schedule, XP, streak, the daily counts, the heatmap, goals, milestones, Stats and the optimizer's training data all count the card once, with the new grade, and on the same day as before. Burying and the daily limits do not depend on the grade, so they stay as they were.

Back belongs to the open session: after a reload, a workspace switch or a new session the earlier grades stay as they are. It works offline too; the change is sent with the other queued reviews. Nothing is ever edited or deleted: the new grade is a new review that names the one it replaces, so another device (or an older copy of the app that does not know about it yet) sees both until it catches up.

## Suspending a card

A card you never want to see again for now, but do not want to delete, can be **suspended**: no session plans it, it is never due or new, and a suspended word plans no sentence, writing, tone, reverse or cloze card. Its reviews and schedule are kept, so **Unsuspend** brings it back where it was: due at its old due date (at once if that has passed), never as a new card.

- **In a session:** **Stop showing it** in the card menu, or the key S, suspends the card on screen (only that card; a card that does not exist yet, such as a new companion, cannot be suspended, and an offline session offers neither). The next card comes up. Back (Z) shows the suspended card with **Unsuspend** in place of the grades; it then comes again after the card you are on.
- **On a word's page:** **Suspend** next to "In study deck" suspends all of the word's cards; a "Suspended" chip and **Unsuspend** show while any of them is.
- **[Card browser](#the-card-browser)**: select cards and press **Suspend** or **Unsuspend**; the toast undoes it. The **State** filter has **Suspended**. A deck's page does the same for whole words.

The decks list, a deck's page and Stats say how many cards are suspended. Due and new counts, retention ("Recall") and reminders leave suspended cards out; words, cards, word states and mastered words still count them, and on the mastery map a character whose reviewed cards are all suspended keeps its colour with a dashed outline. Suspending syncs with your other devices and is in backups.

## The card menu

A long press on a card, or **Card options** (⋯) next to the count at the top, opens a sheet with the word and what the card is ("Recognise · seen 9 times"):

- **Undo the last grade**: the same as Back (Z), named with the grade and the word ("Good on 苹果").
- **Edit this card**: the word's page with its editor open. **Open the entry**: the word's dictionary page.
- **Not today**: the card is buried until your next learner day and leaves this session; **Undo** in the strip that appears puts it back. Buried cards stay due; the card browser's **Buried until tomorrow** state shows them (a card given a rest from the leech rescue shows **Resting, back on** its day, and Not today leaves its rest as it is). It syncs with your other devices.
- **Stop showing it**: suspends the card (see [Suspending a card](#suspending-a-card)).
- **Report a problem**: the correction form for the word (wrong audio, meaning or reading), inside the sheet.

A card that does not exist yet (a new companion) has no Not today or Stop showing it; offline, only Undo and Open the entry are offered.

## The card browser

The search field at the top of the Decks page (**Search all N cards**; press Enter, with or without words typed) opens the card browser; so do **Browse this deck's cards** on a deck's page and **Browse cards** in [Advanced settings](#advanced-settings). It lists every card of the workspace, one row per card: the word, its reading (hidden with your romanisation setting), the card type, deck, when it is due, the interval, how often you forgot it (lapses: Again after its first review), the last review, its level and its tags. It handles tens of thousands of cards: only the rows on screen are drawn.

- **Search** looks in the written form, the readings and the meanings. **Filters** (above the table on a wide screen, in a sheet behind **Filters** on a phone): decks, card types, state (new, learning, in review, due, suspended, buried until tomorrow), the due range in days from today (−7 to 0 is the last week's overdue cards), lapses at least N, levels and tags (a card must have every ticked tag). Sort by any column (click its header on a wide screen) or with **Sort by** in the filters.
- The filters are part of the page address, so Back, a reload and a bookmark keep them. **Save filter** stores the current filters under a name for this workspace (on all your devices); pick it again from **Saved filters**. Up to 30.
- **Selecting:** tick the box of a row, Shift-click for a range, or **Select all N cards** for every card that matches the filters. On a phone, long-press a card (or press **Select**) to start selecting.
- **Bulk actions** on the selected cards: **Move…** to a deck, **Suspend**, **Unsuspend**, **Reset…** (the cards start over as new cards; their past reviews stay in your history and keep counting for XP and streaks; it asks first and says how many), **Add tag…**, **Remove tag…**, **Cram these cards** (a cram session with exactly the selected cards: practice answers that leave the schedule as it is, see [Review ahead and cram](#review-ahead-and-cram)) and **Delete…** (asks first). The toast's **Undo** takes back the last action. They act on exactly the selected cards, not on a word's other cards.
- **Export…** saves the selected cards (or every card the filters match) as a **CSV** for spreadsheets (one row per card: written form, reading, meaning, decks, tags and sources) or an **Anki package** (`.apkg`: a word's vocab and reverse cards become one note, cloze cards cloze notes; other card types are CSV only and the dialog says how many stay out). **Include the schedule and review history** keeps your progress; without it every card starts new. Audio, pictures and meanings from your own Yomitan dictionaries are left out; the file names the dictionaries and sentences it uses, so keep those credits if you share it. Up to 50,000 cards at a time. The dialog's third choice, **Print or save as PDF**, opens a [printable sheet](Flashcards-decks-limits-vacation#printable-sheets) of the same cards instead (a word list or a writing sheet; the 50,000-card limit is for the files only).
- **A card's panel** (tap or click its word): the entry link, its decks, level and tags (add or remove), whether it is suspended, its schedule (due, interval, stability, difficulty, reviews, lapses) and its review history with the grade and the interval each review gave; reviews from before a reset are marked. **Suspend**/**Unsuspend** and **Reset the schedule** are here too. Back closes it.

Tags are one word each (up to 40 characters, at most 20 per card) and are not case-sensitive. Tags, resets and suspensions sync and are in backups. A reset is ignored by an app version older than v0.10.0.

## Leeches

A **leech** is a card you keep forgetting. A lapse is an **Again** on a card you had already reviewed (answers in review ahead and cram sessions never count). When a card reaches **8 lapses** it becomes a leech: by default it gets the tag `leech` and keeps coming up. The session says so under the card ("Leech: you have forgotten this card 8 times. It is tagged “leech”."), and the end of the session counts the new leeches with a **see them** link.

- **Settings → Study → Scheduling and leeches** sets after how many lapses (3 to 20) a card is a leech and what happens then: **Tag it “leech”** (the default), **Tag it “leech” and suspend it**, or **Do nothing**. The setting is yours, for every workspace, and syncs. Cards that already have that many lapses are marked at your next study session.
- **The card browser** has a **Leeches** entry at the top of its saved filters and **Leeches only** in its filters (next to Lapses): cards tagged `leech` or suspended as leeches. From there you can cram them, edit the word's note, unsuspend them, remove the tag or delete them.
- A card you keep failing after you removed the tag is flagged again every 4 further lapses (half the threshold). A card whose schedule was reset starts over.
- **Back** on the answer that made a card a leech and a grade other than Again takes the leech back.
- **Offline**, the session still tells you; the tag (or the suspension) is written at your next online session or when you open the card browser.

### Leech rescue

More of the same reviews rarely fix a leech, so a leech can get something different. In a session, **Rescue it** follows the leech line (online, until your next grade); in the card browser, a leech's card panel has a **Rescue this leech** section. The choices:

- **Memory hook:** your AI provider writes a short picture or story tying the word's form to its meaning, in your interface language. **Keep as my note** adds it to your note on the word, which shows on the back of its cards while notes show on the answer; **Another one** asks again. Only for word cards, and only while **Use AI features** is on and an AI provider can be used.
- **Learn its characters first:** for a word made of several characters (or a Japanese word with kanji and kana), adds a card for each of its characters you don't study yet, in the leech's decks.
- **Give it a rest:** 3, 7 or 14 days out of your sessions; the card comes back on its own the day after, with its schedule kept (a longer **Not today**). A leech suspended by the leech setting is unsuspended, as the rest replaces the suspension. It stays a leech.
- **Start over:** resets the card's schedule (it is new again; your past reviews still count in your stats) and removes the `leech` tag.

In the card browser, a rest and a fresh start can be undone from the toast. In a session, the card leaves the session (also when it is the card on screen); Back no longer takes the leech back once you rescued it.

## More ways to study

**Review ahead or cram…** and **Focus session…** in the study window open one view, **More ways to study**: pick the way (Review ahead, Cram, Weakest characters, Leeches) and its choices appear under it. **Practise weak characters** on the mastery map (Progress → Characters) and **Practise weak spots** on the home flashcards widget open it on the focus ways.

## Focus sessions

One tap to practise what needs it most:

- **Weakest characters:** the characters of the mastery map below the learned mark (80), weakest first. For each, the session takes the weakest card of every word that contains it, one card per word.
- **Leeches:** the cards tagged `leech` (see Leeches above). Suspended leeches are left out; the choices say how many there are and link to them.
- **Size:** 10, **20** (the default), 50 or 100 cards; for leeches also All. The card types chosen in the study window apply; every deck counts.
- Your answers are **normal reviews**: your schedule and the mastery map follow them, and the leech rule, Back and burying work as in any session. Only cards you have reviewed before are taken (new cards stay with **Start**). Not offered on a vacation day. Works offline from your saved data.

## Review ahead and cram

Before an exam or a trip you can practise without the extra answers changing your schedule. In the study window, **Review ahead or cram…** opens the practice choices in **More ways to study**; they use the decks (or the level) and the card types chosen there.

- **Review ahead:** the cards due in the next 1, 3 or 7 days (or a number you type, up to 365), soonest first. Cards already due are left out: **Start** has those.
- **Cram:** any of your cards, as often as you like: every card of the chosen decks or level (new cards included), or the cards you answered **Again** in the last days. A selection from the card browser can be crammed too.
- **Session size:** 10, 20, 50, 100 or all; no daily limits apply.

Your answers are recorded as **practice**: the schedule stays exactly as it was, new cards stay new, and nothing is buried. Practice still counts: each answer earns 5 XP plus the grade bonus, keeps your streak, and shows on the heatmap as **Flashcard practice** (a goal can count it too). Back (Z) changes a practice grade like any other. Suspended cards are never practised. Practice works offline; the answers are sent when you are back online.

In review ahead you can switch on **Count these as real reviews** (off every time): the answers are then ordinary reviews, and FSRS treats them as early reviews, so the next intervals grow less than they would on the due date. It is not offered on a vacation day.

## Listen hands-free

**Listen hands-free** on the deck list (Flashcards) reads your words out one after the other, for studying while walking, cooking or commuting: the word, a pause to answer in your head, then its meaning.

- **Which words:** the cards you have reviewed at least once, the due ones first (soonest due first), then the ones due next. One word is played once even when it has several cards. Suspended cards and cards buried for today are left out.
- **New words:** a session can also introduce a few words you have not met: the next words of the workspace's course (the words of its path you have neither met in a lesson, marked known nor carded), else the language's Starter set in its order. A new word is said, its meaning follows at once, then the word again; a few words later it comes once more, with the pause to answer like the others. Once its introduction has played to the end, it stays as a **new card** in the course's deck (or the Starter set's), where the course and Study find it; nothing is graded, so it is still new. A new word counts as one of the session's words. With no course or Starter set words left, or when they cannot be read, the session plays your reviewed words alone; a new card written offline waits on the device and is sent once the connection is back.
- **Choices** (kept in this browser): the pause to answer (3, 5 or 8 seconds), the words per session (10, 20 or 40), the new words per session (none, 3 or 5; 3 at first; shown when there are new words to offer), **Say the word again after its meaning**, and **Read an example sentence** (the word's first example sentence, then its translation when it has one, in the language it is written in: a sentence pack's translation language, your meaning language for your own sentences).
- **What it says:** the word as a listening card says it (a Japanese word by its kana reading, a German noun with its article, "der Hund"), then the first two meanings of the first dictionary the card's answer shows, read in the language they are written in (German meanings in German, English ones in English). Each is read by the first voice that can: the word's recording, the AI voice when it is on, the server's natural voice (Japanese, Chinese, German, English, Spanish, Portuguese and Russian), then the device voice. **Use device voice when no recording exists** ([Settings → Sound and speaking](Settings-tour#sound-and-speaking)) applies to the words you study; meanings and translations in another language may always use it. When nothing can read the study language aloud, the page says so and links to **Settings → Sound and speaking**.
- **Controls:** play and pause, previous and next word (previous on the first word starts it again), and **Back to your decks**. Pause holds your place; play starts that word again. Where the browser shows media controls (on the lock screen, a headset or a car), they play, pause and skip too; they appear while a recording, the AI voice or the natural voice plays.
- **The screen stays on** while it plays, so keep the page open. On some phones locking the screen stops the device voice.
- **Nothing is graded:** hearing a word is not recalling it, so the schedule, XP and streak stay as they are; the only thing stored is a new word's new card.

## The end of a session

**Done for now** shows how many cards in how many minutes and your streak day, the XP of the session with your level and the daily bonus, **How it went** (how many answers got each grade), today's goal when one is set, **Gave you trouble** (up to five cards you graded Again or Hard, each linking to its word), and what comes next (cards still due, due later today, tomorrow) with the new leeches. Lines below say when the answers were practice (the schedule has not changed), how many grammar points were reviewed and how many re-shows were not counted. **Back home** returns to the page the session was started from; **10 more cards** starts a cram of ten more from the same decks and card types (practice, the schedule stays as it is), and **Practise the hard ones** crams the trouble cards. A session with nothing to study, or one that could not load, has **Back to study** instead, which returns there with the study modal open.

## Scheduling, XP and streaks

Each grade is written to your study history; the next due date is derived from the card's whole review history with FSRS (see [Scheduling and the FSRS optimizer](Scheduling-and-FSRS)). Nothing schedule-shaped is stored, so two devices merge cleanly.

XP, level and streak are derived from the history per workspace:

- base XP per review: Vocab 10, Word Salad 15, Writing 20, Tone 8 (Reverse and Cloze count too);
- a grade bonus: Good +5, Easy +10, Again and Hard nothing;
- a daily bonus of +10 for each learner day with at least one review;
- 20 XP for each finished [grammar lesson](Grammar-lessons) run or grammar review.

Level L to L+1 costs 100 × L XP, so level 2 starts at 100 XP, level 3 at 300 and level 4 at 600. The streak counts the learner days in a row with a review or a finished grammar lesson (vacation days neither extend nor break it). All days are your days in your time zone ([Settings tour](Settings-tour#study)).

A study-buddy mascot appears in the flashcards widget and the session summary: it grows at levels 5, 10 and 20, and its mood (sleepy, happy, cheering, proud) follows your streak. Its drawings are placeholders for now.

## For client implementers

Card kinds, review parsing, XP and levels, burying and the session plan are specified in `docs/contracts/cards/`, `docs/contracts/study/` and `docs/contracts/scheduler/`. A changed grade is a `review` with `replaces: <id>`; which reviews then count (one per family, the greatest id) is `docs/contracts/events/review-replace.json`. A new card has a deterministic id, `c-<kind>-<entryId>` (for example `c-vocab-42`), so two devices that add the same word offline write the same row. Older cards with random ids can exist twice; every page reads cards through one loader that merges such duplicates at read time (the earliest card survives, the others' reviews and decks join it), without rewriting anything stored.

## Related

[Decks, limits and vacation](Flashcards-decks-limits-vacation), [Stats and heatmap](Stats-and-heatmap), [Install as an app and study offline](Install-and-offline).
