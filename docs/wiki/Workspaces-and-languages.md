# Workspaces and languages

A workspace is one study space with its own language, decks, cards, study history, Reader library, journal, grammar progress and statistics. Keep Chinese and Japanese apart, or split one language into several named workspaces (for example two Chinese ones, "Novels" and "HSK").

## Names and flags

- The name is optional, unique per language ("Another workspace of this language already has that name"), at most 40 characters, and may not contain control or invisible characters (joiners and emoji tag sequences are allowed).
- Without a name a workspace shows its language; several unnamed workspaces of one language are numbered ("Chinese", "Chinese 2").
- The workspace menu, the phone drawer and Settings show a flag per language: China for `zh`, Japan for `ja`, Spain for `es`, Germany for `de`, the letter Я for Russian (`ru`: a letter, not a state flag, since Russian is spoken in many countries), Portugal for Portuguese (`pt`: the European Portuguese of Portugal is the variety taught), a globe for every other language. A single unnamed workspace shows only its flag.

## Default workspaces

The first time you open the app with no workspace you get one unnamed workspace per language that has installed dictionary data. If you already have a workspace nothing is added. Without any dictionary installed, the page asks you to create your first workspace and says that there is no language to choose yet.

## Switching

The flag in the top bar opens the workspace menu: every workspace with its flag, language and name, a check on the current one, and **Manage workspaces**. On a phone the workspaces are the row of flags at the top of the menu drawer. See [Finding your way](Finding-your-way#the-workspace-flag). Every page then shows the chosen workspace: Search searches its language, Decks shows its decks, the Reader its library, Stats its numbers.

## Creating, renaming, deleting

Settings → Workspaces (`/settings?tab=workspaces`) lists your workspaces in your order (drag or **Move up** / **Move down**), marks the current one, and says "No dictionary" or "No level lists" for a workspace whose language lacks them. The menu's **Manage workspaces** and the drawer's **+** open it.

- **New workspace**: pick a language and, optionally, a name ("e.g. Novels"), then **Create workspace**. The language list contains the built-in Chinese and Japanese, languages an administrator registered, and languages with installed data; a language without a dictionary is marked "(no dictionary installed)". You can choose only a known language; an administrator adds others (Server admin → Languages, see [installing packs](Admin-data-packs)).
- **Rename** changes the name.
- **Delete** is offered while you have more than one workspace ("Your only workspace cannot be deleted; create another one first"). The dialog counts what goes, on every device: the books in its library with their bookmarks and highlights, its flashcards and decks, its recorded reviews and the rest of its study history. You confirm by typing the workspace's label. Your other workspaces are not touched, and it cannot be undone. Kept, because they belong to you rather than to a workspace: your own entry edits, your own example sentences, feature switches and other account-wide settings.
- If you delete a workspace in one browser tab, another tab that still shows it notices on its next request, shows "This workspace was deleted — switched to …" and falls back to your first workspace; reviews queued offline for it are dropped with a notice.

## Per-workspace settings

- **Dictionaries** (Settings → Dictionaries and packs): their order (it wins in lookups, on entry pages and on every card), a name of your own, on or off, and whether they show in the reader and hover lookup (and on cards), per workspace. This is a filter in the app (the server still sends them).
- **Audio for this workspace**: **Play audio on reveal** (pronunciation after a flashcard's answer), **Use device voice when no recording exists** and the optional **AI voice** ([AI voices](Journal-and-AI#ai-voices)).

## What each language has

Any language can have a workspace; what it offers depends on the language's profile in the app and on the packs your server installed ([Data packs on the server](Admin-data-packs), [Data and licences](Data-and-licences)). Today:

| Language | Dictionaries and meanings | Levels | Grammar, courses, decks | Practice | Reader | Writing and sound |
|---|---|---|---|---|---|---|
| Chinese (`zh`) | CC-CEDICT (English), HanDeDict (German), Unihan | HSK 3.0, 通用规范汉字表 | grammar ≈ HSK 1 to 7–9, [course](Courses) ≈ HSK 1–4 | tone pairs, hear the tones, measure words, look-alike characters, translation, dictation | yes, with graded readers, Gutenberg and [news feeds](Reader#news-and-feeds) | bopomofo trainer, stroke order, character map, tone cards, natural voice |
| Japanese (`ja`) | JMdict (English, German, Spanish), KANJIDIC2 | estimated JLPT, jōyō grades, Kanji Kentei | grammar ≈ JLPT N5–N1 and OpenJLPT's points, course ≈ N5–N3 | conjugation, counters, counter readings, hear the pitch, look-alike characters, translation, dictation | yes, with graded readers, Aozora Bunko, Gutenberg and news feeds | kana trainer, stroke order, character map, pitch accent, natural voice |
| German (`de`) | German Wiktionary with Croatian meanings (gaps filled by AI, marked), English Wiktionary's English meanings, inflection tables and separable verbs | estimated A1–B2, a frequency list | grammar explained in Croatian ≈ A1–B2, [course](Courses) ≈ A1–B2 | der, die or das, translation, dictation | yes, whole words, Gutenberg and news feeds | gender colours, case colours |
| Russian (`ru`) | OpenRussian words with stress and English or German meanings, Wiktionary meanings beside them, inflection tables, a form index | OpenRussian's A1–C2 | grammar in English or German ≈ A1–B1, course ≈ A1–B1, theme decks | noun gender, aspect pairs, case endings, translation, dictation | yes, through the form index, Gutenberg and news feeds | Cyrillic trainer, on-screen Cyrillic keys, gender and case colours |
| European Portuguese (`pt`) | Wiktionary words with the IPA of Portugal, English or German meanings, conjugation tables, a form index | estimated A1–B2 | grammar in English or German ≈ A1–B1, course ≈ A1–B1, theme decks | noun gender, plurals, verb forms, translation, dictation | yes, through the form index, Gutenberg (older spellings marked) and the add-on | IPA on cards, gender colours |
| Spanish (`es`) | a small demo dictionary (the full Spanish of Spain is being built, #207) | none | none | translation, dictation | Gutenberg books | none |
| Korean (`ko`) | none bundled | none | none | dictation | no | Hangul trainer |
| Malay (`ms`) | none bundled yet | none | none | dictation, translation | no | none |

The German, Russian and Portuguese dictionaries are remote packs like the Chinese and Japanese ones ([Russian](Data-and-licences#russian), [Portuguese](Data-and-licences#portuguese)): the image carries them, and a server installs those of the languages it is for. Flashcards, decks, the journal, stats and the rest work in every language.

## Language-specific features

- The **Characters** tab of Stats (the mastery map), character level sessions, the radical and part lookup and stroke order exist only in Chinese and Japanese workspaces.
- **Tone** cards are only offered in Chinese workspaces.
- The **Reader** takes Chinese, Japanese, German, Russian, Portuguese and Malay books; its import sources are matched to the workspace language: Aozora Bunko for Japanese, Project Gutenberg for Chinese, Japanese, German, Russian, Portuguese and Spanish texts (see [Reader](Reader)). Portuguese books there are marked "Older spelling", since most were written before the spelling reforms of 1911, 1945 and 1990, and some of them are Brazilian Portuguese.
- **Russian** (`ru`) has its meanings in English or German, from the dictionaries installed (each dictionary is one language pair; the meanings in your interface language come first, then English). Search ignores stress marks and takes е for ё (`еще` finds ещё, `молоко́` finds молоко), and so do typed answers on cards: stress is never typed, е is right for ё, and the card then shows the word with its ё. A transliteration in Latin letters is never an answer. The Reader and the browser add-on read a word printed in the spelling from before 1918 as today's (хлѣбъ is хлеб, новаго нового), and so does search when the word as typed finds nothing (`хлѣбъ` finds хлеб, `разсказъ` рассказ). Words are shown with their stress (кни́га) on every screen; a word's page names a noun's gender (in its colour with Gender colours on) and animacy and a verb's aspect with its partner, and cards show the gender or aspect as a small mark (m, f, n, m/f, pl; impf, pf), and the Reader draws it in running text by its **Stress marks** setting (see [Reader](Reader)); the stress is never a reading hint on a card, where it would give the answer away, and sentence dictation ignores stress marks you type. Without a Russian keyboard on the device, the keyboard button at the end of an answer field (reverse, cloze and dictation cards, the Cyrillic trainer's Type mode) or of the search field opens on-screen Cyrillic keys under it: ЙЦУКЕН with ё and ъ, or, with the **Phonetic** key pressed, the phonetic order (ЯВЕРТЫ: each letter on the Latin key that sounds alike), plus the hyphen, Space and Backspace (and Search in Search). It is off until you press the button, and it stays on or off, in the order you chose, for that workspace on that device. While it is open a phone's own keyboard stays down.
- **Malay** (`ms`) is Standard Malay as written in Malaysia, in Latin (Rumi) script; Jawi is not supported. Its study text is marked `ms`, and the device voice prefers a voice of Malaysia. Indonesian (`id`) is a separate language: an Indonesian workspace gets none of the Malay settings, and an Indonesian voice never speaks Malay.
- **Portuguese** (`pt`) is European Portuguese, the Portuguese of Portugal, with its meanings in English or German from the dictionaries installed (each dictionary is one language pair). Its study text is marked `pt-PT`, so screen readers and the device voice use European Portuguese: the device voice prefers a voice of Portugal, and when the device has only a Brazilian voice, that one speaks and Settings → Audio says "No European Portuguese voice on this device"; with no Portuguese voice at all the device voice stays silent (in the Android app Settings → Audio says so). Search ignores accents, the tilde and the cedilla (`cafe` finds café, `acao` ação, `caf` finds the words it begins) and finds a spelling from before the 1990 spelling agreement as today's (`acção` finds ação, `óptimo` ótimo) when the query is no word as typed. Typed answers on cards work the same way: a slip of the accents (`cafe` for café) or an older spelling (`acção` for ação) is right and the card shows the correct spelling, but where the accent makes another word (avô/avó, e/é, a/à, por/pôr, tem/têm, pode/pôde, esta/está: the dictionary's words and a short reviewed list of such pairs) it has to be typed, and an older spelling that is itself a word (facto for fato) is wrong. The past tense's -ámos may be typed without its accent (falamos for falámos is corrected), never the other way round. A Brazilian word (ônibus for autocarro) is wrong. With the Portuguese word forms installed
(`pt-forms`), another form of the same word counts as another word too (mantém for mantêm is wrong; numero for número
is corrected); fôrma, dêmos and sentámo-nos may be typed without their accent (forma, demos, sentamo-nos are
corrected), never the other way round; a missing or extra hyphen or space is corrected (cor de rosa for cor-de-rosa)
unless it makes another word (pedia for pedi-a); and a spelling with the hyphens the 1990 agreement dropped is taken
as an older spelling (fim-de-semana for fim de semana, auto-estrada for autoestrada, pára-quedas for paraquedas). In the Reader and the browser add-on a
conjugated or inflected word opens its dictionary word with the form named (fui: ir and ser), a verb with its pronouns
joined by hyphens opens the verb and the pronoun (chama-se, dar-lhe-ei), and a contraction its parts (do: de and o).
- **Spanish** (`es`) is the Spanish of Spain (#207; the dictionaries, course and decks are on their way). Its study text is marked `es-ES`, so the device voice prefers a voice of Spain; with only a Latin American voice, that one speaks and Settings → Audio says "No voice from Spain on this device". Search ignores accents, the diaeresis and the tilde of ñ (`arbol` finds árbol, `nino` niño), after the words written exactly as typed (`ano` shows ano first, then año). Typed answers on cards accept a slip of the accents with a correction (`arbol` for árbol), but where it makes another word of the dictionary (año/ano, sí/si, tú/tu) it has to be typed.
