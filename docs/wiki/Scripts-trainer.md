# Scripts: learn the writing system first

**Scripts** (`/scripts`, a tile of the Study place) teaches the writing system of the workspace's language before its words: **hiragana and katakana** for Japanese, **bopomofo** (zhuyin, ㄅㄆㄇㄈ) for Chinese, **Hangul** for Korean and the **Cyrillic** alphabet for Russian. It is a core feature: it is on until you switch it off in [Settings → Features](Settings-tour#features). It appears **only** in a workspace whose language has a writing system to teach (the language profile decides; Spanish workspaces do not show it).

It is **not a flashcard deck**. Nothing is added to your decks or the study queue, and the cards' scheduling never sees it. It keeps its own progress per workspace.

## The chart

Each writing system has a chart grouped as the system is taught:

- **Kana**: the basic 46, then dakuten (が, ざ, …), handakuten (ぱ, …) and the combinations (きゃ, …), for hiragana and katakana separately.
- **Hangul**: consonants, tense consonants, vowels and compound vowels, plus **Build a syllable**: pick a first consonant, a vowel and an optional final consonant (batchim) and see the block and how it reads.
- **Bopomofo**: the 37 symbols in three groups, the 21 initials, the 3 medials (ㄧ ㄨ ㄩ) and the 13 finals, each with its pinyin spelling, the character the voice says for it (its traditional name, 玻 for ㄅ) and its key on the standard (Dai-Chien) bopomofo keyboard; and the four tone marks, each shown as ma in its tone (ˊ má, key 6; ˇ mǎ, 3; ˋ mà, 4; ˙ ma, 7; Space types the 1st tone, which has no mark). The voice is a Taiwan one (zh-TW) when the device has it, else any Chinese voice. The Chinese course's start section sends learners who chose bopomofo here.
- **Cyrillic**: vowels, consonants and the two signs. Letters that look like Latin letters but sound different (В, Н, Р, С, У, Х) are marked, and notes describe italic and handwriting forms (д, и, п, т).

Each cell shows the letter and its romanisation; its frame says how well you know it (not seen, learning, known; a ✓ marks known, a dashed frame learning, a darker frame due for review). Each system's chart says how many of its letters you know and how many are due ("12 of 46 known"). Tap a cell for its sheet: its sound (the play button), **On the keyboard** (the key that types it), **Tell it apart** (its note, and a mark when it looks like a Latin letter but sounds different), its stage, and for kana **Write it**, which opens the Write mode.


**Romaji hidden.** With **Show romaji** on **Never** (Settings → Reading aids → Romanisation), the kana charts show the letters without their romaji: tap a letter to hear it and see its romaji. **Recall**, **Type** and **Write** ask with the sound (the play button) and keep the romaji behind **Show romaji**. **Recognise** and **Read** answer by choosing a romaji, so they are not offered while it is hidden. Hangul and Cyrillic are not affected.
## Practice

Under the chart, the first mode is the main button ("Recognise · 5 due" while letters are due) with the second beside it; the others are listed under **More ways to practise** (for Hangul with **Build a syllable**). Five modes (four for Hangul and Cyrillic), ten questions a round, feedback after each:

- **Recognise**: see the letter, choose its sound.
- **Recall**: see the sound, choose the letter.
- **Read**: read example words (and for Hangul, syllable blocks built from the jamo you have practised) and choose how they sound.
- **Type**: see the sound and type the letter with your keyboard (a Japanese input method, the Korean 2-set layout, the Russian ЙЦУКЕН layout). A hint shows the key.
- **Write** (hiragana and katakana): see the sound and draw the letter stroke by stroke on the writing pad. Wrong strokes are refused as in a flashcard; the **Stroke hint** and **Show the strokes** buttons help, and after 3 misses on a stroke that stroke alone is shown faintly until you draw it; strokes that flow into each other (き's third and fourth, さ's last two, こ, い) may be drawn in one motion, but a round answer counts as right only when the letter is finished with at most one wrong stroke and no help. It needs the Japanese stroke data (KanjiVG) installed on your server, otherwise the mode is not offered and the page says why; digraphs such as きゃ are left to the other modes.

Each round starts with what is due, then up to five new letters in chart order, then the weakest ones. A letter is **known** after three correct answers, the second at least 10 minutes and the third at least a day after the one before (a letter is promoted only when it is due, so repeating it in one sitting does not climb). After that the waits grow: 3 days, 7 days, 21 days. A wrong answer sends the letter back to be asked again within a minute.

Sound comes from your device's voice (the browser's speech synthesis, or Android's text-to-speech in the app); the play button appears only when the device has a voice for the language. Installing a voice: [Settings → Sound and speaking](Settings-tour).

## Progress, stats and the heatmap

Your progress is **derived from your answers**, which are stored as `script` study events (system, item, mode, right or wrong). Every answer counts as activity on the [heatmap](Stats-and-heatmap) as "Script practice", and the **Script practice** widget on Home shows how many letters of each system you know. Answers given offline wait in the browser and are sent on the next visit.

## Not here yet

- **Write mode for Hangul and Cyrillic**: KanjiVG, the source of the kana strokes, has no Hangul or Cyrillic, and qinqin has not written stroke data for them.
- **Audio recordings**: only the device voice.

## Data and licence

The charts, example words and key hints are written by the qinqin project and released under CC BY 4.0 (credit "qinqin contributors"). The Write mode's stroke order comes from KanjiVG (CC BY-SA 3.0), a separate data pack on your server. See [Data and licences](Data-and-licences).
