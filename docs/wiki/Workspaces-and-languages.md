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

Settings → Workspaces (`/settings?tab=workspaces`) lists your workspaces in your order (drag a workspace by its grip, or use its up and down arrow buttons), marks the current one, and says "No dictionary" or "No level lists" for a workspace whose language lacks them. The menu's **Manage workspaces** and the drawer's **+** open it.

- **New workspace**: pick a language and, optionally, a name ("e.g. Novels"), then **Create workspace**. The language list contains the built-in Chinese and Japanese, languages an administrator registered, and languages with installed data; a language without a dictionary is marked "(no dictionary installed)". You can choose only a known language; an administrator adds others (Server admin → Languages, see [installing packs](Admin-data-packs)).
- **Rename** changes the name.
- **Interface language in this workspace** sets the language of menus, buttons and messages while you work in that workspace, and of reminder mails about it; **Use my account setting** follows Settings → Account → Language.
- **Delete** is offered while you have more than one workspace ("Your only workspace cannot be deleted; create another one first"). The dialog counts what goes, on every device: the books in its library with their bookmarks and highlights, its flashcards and decks, its recorded reviews and the rest of its study history. You confirm by typing the workspace's label. Your other workspaces are not touched, and it cannot be undone. Kept, because they belong to you rather than to a workspace: your own entry edits, your own example sentences, feature switches and other account-wide settings.
- If you delete a workspace in one browser tab, another tab that still shows it notices on its next request, shows "This workspace was deleted — switched to …" and falls back to your first workspace; reviews queued offline for it are dropped with a notice.

## Per-workspace settings

- **Dictionaries** (Settings → Dictionaries and packs): their order (it wins in lookups, on entry pages and on every card), a name of your own, on or off, and whether they show in the reader and hover lookup (and on cards), per workspace. This is a filter in the app (the server still sends them).
- **Sound and speaking** (Settings → Sound and speaking, for the current workspace): **Play audio on reveal** (pronunciation after a flashcard's answer), **Use device voice when no recording exists**, the **Natural voice (from the server)** where the server offers one for the language, and the optional **AI voice** ([AI voices](Journal-and-AI#ai-voices)). The microphone settings on the same screen belong to the device, not the workspace.
- **Features** (Settings → Features): **Applies to** sets whether a switch counts for all your workspaces or only this one ([Settings tour](Settings-tour#features)).

## Language-specific features

- The **Characters** tab of Stats (the mastery map), character level sessions, the radical and part lookup and stroke order exist only in Chinese and Japanese workspaces.
- **Tone** cards are only offered in Chinese workspaces.
- The **Reader** takes Chinese, Japanese and German books; its import sources are matched to the workspace language: Aozora Bunko for Japanese, Project Gutenberg for Chinese, Japanese and German texts (see [Reader](Reader)). The server already lists Project Gutenberg's Russian and Portuguese works for the Reader's coming Russian and Portuguese support; Portuguese books there are marked "Older spelling", since most were written before the spelling reforms of 1911, 1945 and 1990, and some of them are Brazilian Portuguese.
- **Russian** (`ru`) has its meanings in English or German, from the dictionaries installed (each dictionary is one language pair; the meanings in your interface language come first, then English). Search ignores stress marks and takes е for ё (`еще` finds ещё, `молоко́` finds молоко), and so do typed answers on cards: stress is never typed, е is right for ё, and the card then shows the word with its ё. A transliteration in Latin letters is never an answer. Words are shown with their stress (кни́га) on every screen; a word's page names a noun's gender (in its colour with Gender colours on) and animacy and a verb's aspect with its partner, and cards show the gender or aspect as a small mark (m, f, n, m/f, pl; impf, pf), and the Reader draws it in running text by its **Stress marks** setting (see [Reader](Reader)); the stress is never a reading hint on a card, where it would give the answer away, and sentence dictation ignores stress marks you type. Without a Russian keyboard on the device, the keyboard button at the end of an answer field (reverse, cloze and dictation cards, the Cyrillic trainer's Type mode) or of the search field opens on-screen Cyrillic keys under it: ЙЦУКЕН with ё and ъ, or, with the **Phonetic** key pressed, the phonetic order (ЯВЕРТЫ: each letter on the Latin key that sounds alike), plus the hyphen, Space and Backspace (and Search in Search). It is off until you press the button, and it stays on or off, in the order you chose, for that workspace on that device. While it is open a phone's own keyboard stays down.
- **Portuguese** (`pt`) is European Portuguese, the Portuguese of Portugal, with its meanings in English or German from the dictionaries installed (each dictionary is one language pair). Its study text is marked `pt-PT`, so screen readers and the device voice use European Portuguese: the device voice prefers a voice of Portugal, and when the device has only a Brazilian voice, that one speaks and Settings → Audio says "No European Portuguese voice on this device"; with no Portuguese voice at all the device voice stays silent (in the Android app Settings → Audio says so). Search ignores accents, the tilde and the cedilla (`cafe` finds café, `acao` ação, `caf` finds the words it begins) and finds a spelling from before the 1990 spelling agreement as today's (`acção` finds ação, `óptimo` ótimo) when the query is no word as typed. Typed answers on cards work the same way: a slip of the accents (`cafe` for café) or an older spelling (`acção` for ação) is right and the card shows the correct spelling, but where the accent makes another word (avô/avó, e/é, a/à, por/pôr, tem/têm, pode/pôde, esta/está: the dictionary's words and a short reviewed list of such pairs) it has to be typed, and an older spelling that is itself a word (facto for fato) is wrong. The past tense's -ámos may be typed without its accent (falamos for falámos is corrected), never the other way round. A Brazilian word (ônibus for autocarro) is wrong. With the Portuguese word forms installed
(`pt-forms`), another form of the same word counts as another word too (mantém for mantêm is wrong; numero for número
is corrected); fôrma, dêmos and sentámo-nos may be typed without their accent (forma, demos, sentamo-nos are
corrected), never the other way round; a missing or extra hyphen or space is corrected (cor de rosa for cor-de-rosa)
unless it makes another word (pedia for pedi-a); and a spelling with the hyphens the 1990 agreement dropped is taken
as an older spelling (fim-de-semana for fim de semana, auto-estrada for autoestrada, pára-quedas for paraquedas). In the Reader and the browser add-on a
conjugated or inflected word opens its dictionary word with the form named (fui: ir and ser), a verb with its pronouns
joined by hyphens opens the verb and the pronoun (chama-se, dar-lhe-ei), and a contraction its parts (do: de and o).
