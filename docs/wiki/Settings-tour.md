# Settings tour

Settings is in the account menu (the avatar at the top right, your profile picture or your initial; on a phone with the side menu, also the **Settings** link at the bottom of the menu). `/settings` is a list grouped by what you want to do: **Search settings** at the top, your account (your picture and name), then **Learning** (Daily study, Cards and hints, Reading aids, Sound and speaking, What you already know, Time off, Scheduling — with the workspace's flag, since most of them are per workspace), **Your app** (Look and feel, Language, Notifications, Parts of the app, Keyboard shortcuts), **Workspaces and content** (Workspaces, Dictionaries, AI), **Account** (Privacy and blocked people, Your data, Developer access), **Help** (Report a problem, About) and, for administrators, **Server** (Server admin), with **Sign out** at the bottom. Every row has a line under its name saying what its screen holds (Daily study: "Daily limits, study day, notes on cards"). Each row opens its screen, with a back link (on a wide screen, where the list stays beside it, only screens one level further down have one); the screen is part of the address (`/settings?tab=study`), so you can bookmark or share it, and older addresses still land (`?tab=layout` and `?tab=home` open the home page's edit mode). On a wide screen the list stays beside the open screen.

**Search settings** finds a screen by what you remember of it: its name, its line, or a word people search for (type `pinyin`, `vacation`, `dark mode`, `backup` or `2fa`). Each word you type must start a word of the screen's text (in Chinese, Japanese and Korean it may stand anywhere); letter case and accents do not matter. The screens found replace the list, each with the screen it sits under (Storage used: "Your data"); the screens whose name matches come first. Administrators also find the Server admin pages by name or by a word such as `smtp`, `invite` or `budget`, each marked "Server admin".

Fields look the same everywhere in the app: a field is a filled box with an edge all round (a thicker edge in the focus colour while you type in it), its label sits above it in the text colour, and a section heading is larger and bolder, with a line under it, so a heading, a label and a field never look alike.

## Workspaces

Your workspaces in your order: drag a row by its grip, or use its up and down buttons; the workspace sheet, the menu and the side menu follow it on every device. Tap a workspace to rename it or, at the bottom, **Delete workspace** (you type its name to confirm); add one under **New workspace** ([Workspaces and languages](Workspaces-and-languages)). A workspace's own interface language is under [Language](#language).

## Language

The language of the interface (`/settings?tab=language`), in two parts:

- **All workspaces** → **Interface language**: the language of menus, buttons and messages, and of the mails the server sends you, in every workspace that doesn't choose its own. "Browser default" follows your browser's language settings; choosing a language and pressing **Save language** stores it on the server for every device, and reloads the page, which opens again where you were on it. Settings stays in the language of the workspace you are working in. A browser that blocks site storage keeps its current language on that page until you reload; your other devices and the mails already use the new one. The interface is in English, German, Spanish, Croatian, Japanese, Korean, Lithuanian, Malay or Simplified Chinese ([Translating qinqin](Translating-qinqin)). Chinese and Japanese study text keeps its own language whatever the interface language, so screen readers pronounce it and the hanzi and kanji font picks the right forms. Dates and numbers follow your device's region (an English interface without a region shows "16 Nov 2026").
- **In this workspace** → **Interface language in this workspace** (the workspace you are in): "Use my account setting", the default, or one of the interface languages, for example a Japanese workspace in Japanese for immersion and a Chinese one in English. **Save for this workspace** stores it with the workspace for every device and reloads the page when the language changes, and switching to a workspace with another language reloads once into it, straight away, without first showing that workspace in the old language; reminder mails about that workspace follow it too.

A group's settings can fix the interface language; then the screen says so instead of offering the choice.

## Sound and speaking

For the current workspace: **Play audio on reveal** (after a flashcard's answer), **Use device voice when no recording exists** (pronunciation buttons appear on entries and, after the answer, on study cards), the natural voice and the AI voice ([AI voices](Journal-and-AI#ai-voices)). In the Android app, where the phone has no Chinese or Japanese voice, the screen says so and **Open voice settings** opens Android's voice settings; a voice you install there is used as soon as you come back.

**Speaking** holds this device's settings for speaking cards: the **Microphone** permission, **How strict** the feedback is (Easy, Normal or Strict; you still grade yourself) and **Keep my recordings** (only on this device, so you can hear how you improved). Recordings stay on the device unless you press **Check if it was understood** ([Flashcards and study sessions](Flashcards-study-sessions)).

**Natural voice (from the server)** shows when your server offers it for the workspace's language (Chinese, Japanese, German, English, Spanish, European Portuguese or Russian; an administrator installs the voices, [Data packs on the server](Admin-data-packs#the-natural-voice-speech-packs)): **Female** (the default), **Male** or **Device voice only**; where the server has only one voice for the language (English, Spanish and Portuguese, or German or Russian with one voice installed) it speaks with that one. The server makes the audio itself, so the voice is the same on every device; where there is no recording or AI voice it reads the play buttons instead of your device's voice. **Play a sample** plays a sentence in the chosen voice. It needs a connection to your server: offline, or while the server is busy, your device's voice speaks, and the line under the choice says so. The credit names the voice models and their licence as stated, with a link to their entry on the Sources page. Nothing is downloaded to your device.

## Home and navigation

No longer in Settings: the home widgets and the phone's bottom bar are edited on the home page itself (**Edit home page** at its end), see [Editing the home page](Finding-your-way#editing-the-home-page). The Stats widgets **Summary**, **Reviews per day** and **Review forecast** (the next 7 days as a strip) can be added there, and so can the Reader's **Read next** (texts at your level, Chinese and Japanese). Settings → Look and feel keeps a row, **Edit home page**, that goes there.

## Look and feel

Your colour theme and adjustments (`/settings?tab=appearance`), saved to your account so every device gets them: **Mode** (System, Light or Dark), then the themes as small colour tiles with the name under each, and the **accent** below them. With the mode on Light or Dark only that mode's themes are shown; on System there is a **Light theme** and a **Dark theme** row of tiles (qinqin Day, Night and Deep, the Neon, Pigments and Pop extras, Catppuccin, Rosé Pine, Nord, Gruvbox, Dracula, Tokyo Night, Everforest, Kanagawa and any installed theme pack), **Corners**, **Spacing** and the **Hanzi and kanji font** (Sans, Serif, Kai), and the water (**Koi in the background**, **Ripples and movement**). Changes show at once and are saved as you make them; **Reset to defaults** is text at the bottom. **Theme** in the account menu switches the theme in one click. The rows under **More**: **Make your own theme** (the theme editor), **Edit home page** (the home page's edit mode: its widgets and the phone bar) and **Easier reading** (text sizes, the Latin font, line, letter and word spacing, contrast and the reading ruler). Everything in detail: [Appearance and themes](Appearance-and-themes).

## Daily study

The workspace's daily study settings (`/settings?tab=study`). Goals live in Progress ([Daily goals](Daily-goals)).

- **Daily limits**: the workspace's **New cards per day** and **Reviews per day**, saved as soon as you change them ("Saved."); a deck can set its own limits in its settings ([Decks, limits and vacation](Flashcards-decks-limits-vacation)).
- **Show my notes on the answer side** (per workspace, on by default): your personal notes on words below a revealed flashcard ([Flashcards: study sessions](Flashcards-study-sessions)).
- **Study day** (time zone). Every "day" in qinqin is your local day, starting at midnight in your time zone: the heatmap, streaks, the daily XP bonus, reading totals, vacation, daily limits, the daily goal, the weekly summary, milestones and the Reader's suggestions for today. The zone is stored on the server, so every device and client agrees. The screen shows your zone; **Change time zone** opens **Search time zones** and the list (IANA names such as Asia/Tokyo), and **Use this time zone** saves the one you picked (**Cancel** closes it again).
  - The first time you sign in, the web app sends your browser's zone if your account has none. If your device's zone later differs, Settings says "This device is set to …" and offers **Use <zone> from now on**; nothing changes by itself.
  - The first zone your account ever gets applies to your whole history, so past days are read once in that zone. Later changes apply from the moment you save: past days never move, a date never repeats (moving west makes the current day longer) and a skipped date simply has no activity. Days with a daylight-saving change are 23 or 25 hours long and still one day.
  - Without a zone, days are UTC. A browser that does not know a zone you used counts that period in UTC and says so.
  - An account can hold only a limited number of zone changes ("This account has too many time zone changes recorded to add another").

## What you already know

A screen of its own under Learning:

- **Mark what you know** (per workspace): tell qinqin what you can already read so that you do not start from zero. Pick a level list (HSK, JLPT, ...), choose **Everything up to** a level and press **Mark as known**: after a confirmation, every word (or character, for a character list) of those levels that is not marked yet becomes known. Or press **Take the placement test**: a short quiz shows words or characters from different levels, you answer **I know it** or **Not sure** (only say yes if you can tell what it means), and it proposes a level; you can change that level and nothing is marked until you press **Mark as known** on the result. Known words are not underlined as new in the Reader, count in Stats and in the word coverage, and starter decks skip them. No flashcards are created, your reviews and the character map do not change, and a word you mark known and later add a card for is scheduled as a new card. Every declaration is listed below with an **Undo**, which removes exactly the marks it made (not marks you made yourself with **I know this**). A new workspace with no cards and no marks offers this on the home page (**Not now** hides the offer on this device). See also [Reader](Reader).
- **Level check** (experimental, per workspace): an estimate of how much of an HSK or JLPT level's vocabulary you cover. It estimates vocabulary and character knowledge only: it is **not** the official exam and does not cover listening, grammar or reading. Pick a level list and a level and press **Start the check**. The words of that level and the levels below it that you know (marked, or well reviewed) or are learning are counted from your own cards and marks; then you answer up to 20 questions, **I know it** or **Not sure**, about words you have not studied yet. The result shows how many entries are known, learning and not started, an estimate with a range, the estimate for each level, and the lowest level that is not covered yet with a **Study** button that starts a study session on it. The estimate leans on your own honesty (say yes only if you can tell what it means) and a small sample, so read it as a rough guide. Nothing is marked or changed; use **What you already know** to mark words. Home offers it, too, once you have studied a few cards in a language with a level list (**Not now** hides the note on this device).

## Time off

A vacation: **1 week**, **2 weeks**, **No end date** or **Until a date**, starting now or on a chosen day (**Start time off** or **Plan time off**), for all or the chosen workspaces. Nothing comes due while you're away and your streak is kept. The periods planned are listed with **End now** or **Cancel** ([Decks, limits and vacation](Flashcards-decks-limits-vacation)).

## Scheduling

When a card counts as a leech and what happens then, and a row to the scheduling page ([Scheduling and FSRS](Scheduling-and-FSRS)).

## Cards and hints

Hints, Feedback, Dictation, Writing cards, Conjugation and Starter mode, each per workspace:

- **Hints** (per workspace): for each kind of hint (the reading, the written form on listening cards, and the picture), whether a flashcard shows it **Always shown**, **As a hint** (behind the Hint button or the H key) or **Never**. **All cards** sets it for every card type at once (it says **Mixed** when they differ); **Choose per card type** opens the list of card types ([Flashcards: study sessions](Flashcards-study-sessions#hints)). The choice is synced and part of your backup.
- **Feedback**: **Vibrate briefly when I grade a card**, offered only where the device can vibrate (the Android app, a phone browser).
- **Dictation**: **Free replays** (how often a dictation card may play the word again before a replay counts as a hint) and **Play slowly (0.75×)**.
- **Writing cards** (per workspace, Chinese and Japanese): **Draw the characters** (the default) on the writing pad, or **Type the word** with a keyboard or an input method (pinyin, kana), for example with a screen reader or when drawing is hard. A single card can still switch with **Type instead** or **Draw instead** ([Flashcards: study sessions](Flashcards-study-sessions#card-types), [Accessibility](Accessibility)).
- **Conjugation** (per workspace, Japanese, Korean, German, Spanish, Portuguese, Russian, Lithuanian, Italian and French): which form families the [conjugation drill](Practice-and-drills#the-conjugation-drill) asks. Japanese: polite, polite past, plain negative, plain past and て-form (on at the start), potential, volitional, conditionals (〜ば, 〜たら), passive and causative (off). The other languages: their tenses, with the present and the common past on at the start, the future too in Russian, Lithuanian, Italian and French ([the table per language](Practice-and-drills#conjugation-in-german-spanish-portuguese-russian-lithuanian-italian-and-french)). Korean: the polite and formal styles (on at the start) and the connecting forms -고 and -아서/-어서 (off) ([Korean](Practice-and-drills#conjugation-in-korean)). Each switch is saved on its own.
- **Starter mode** (Japanese, Chinese, Russian, European Portuguese, Spanish, Malay, Korean, Lithuanian, German, English, Italian and French): **Show words step by step (Starter mode)** starts each Starter word as a picture with its pronunciation and shows more of the real script as you learn it; **Applies to** **The Starter words only** or **All my vocabulary cards** ([Courses](Courses)).

## Reading aids

Per workspace: romanisation, IPA on cards and tones; **Visual aids** has its own screen under it.

- **Visual aids** (per workspace): a switch per aid, all on by default, with a preview. Only the aids that apply to the workspace's language are listed (a Japanese workspace has no tone colours, a German one only pictures, gender and case colours). **Pictures** shows a picture of the word on its page and on the answer of a card, where the server has one; offline too, once the app has prepared for offline use ([Install and offline](Install-and-offline)). **Report picture** under a picture says it is wrong (it shows something else, is hard to recognise, is offensive, or something else): that picture is no longer shown to you for that word, and the next one, if any, takes its place. **Tone colours** draws each pinyin syllable in the colour of its tone. **Tone contour** is its own switch: a small line under each syllable that shows the tone’s shape, so you never depend on colour alone (if you had turned Tone colours off before, the contour starts off too). **Character anatomy** lists the parts a character is built from, with their meanings, on a word’s page and after a writing card (it needs a components pack: Japanese kanji have one built in). **Grammar diagrams** draws an example sentence of a grammar lesson as labelled blocks (subject, predicate, object, particles), where the lesson has one ([Grammar lessons](Grammar-lessons)). **Pitch-accent lines** draws a line over the kana of a Japanese word, running over the high morae and hooking down where the pitch drops, on a word's page, on the answer of a card and in the reader's popup, where a pitch pack has the word. **Gender colours** draws a German, Russian or Portuguese noun in the colour of its gender, masculine (der) blue with a solid underline, feminine (die) orange with a dashed one, neuter (das) green with a dotted one (the underline and the name a screen reader hears mean colour is never the only cue), on a word's page and on cards, and a German noun also in its article line and in the reader's popup, where the dictionary gives the gender; a noun of two genders (der/die See) or of common gender stays plain, and so does a noun whose meanings differ in gender (der Gehalt the content, das Gehalt the salary) except on a card pinned to one of them. **Case colours** draws each row of a German or Russian declension table on its page in the colour of its case (nominative blue, genitive purple, dative orange, accusative yellow, instrumental blue-violet, prepositional brown); every row is also named, so colour is never the only cue. **Word maps** shows the words around a word on its page: words with the same character, related words, opposites and look-alikes ([Searching and entries](Searching-and-entries)). They are saved with the workspace, synced and part of your backup. Colours follow your theme and the system’s forced-colours mode; nothing moves.
- **Chinese characters** (per workspace, Chinese only): **Simplified** (the default) or **Traditional**. The [course](Courses) shows its characters, words, examples and texts in it (converted to Taiwan's standard forms); the course's first unit asks for it.
- **Romanisation** (per workspace, Chinese and Japanese only): **Show pinyin** and **Show bopomofo** (zhuyin) for Chinese, **Show romaji** for Japanese, each **Always** (the default) or **Never**. A hidden romanisation appears nowhere: not on word pages, in search results, the reader's popup and ruby, word lists, Stats, flashcards or the kana trainer. On a card it is the last [hint](Flashcards-study-sessions#hints); Tones cards ask for the tones of the characters and answer with tone numbers and contours. Searching by typing romaji or pinyin still works, and switching back to Always shows everything again. Tone colours and furigana keep their own switches.
- **IPA on cards** (per workspace, Portuguese, Spanish and English): **Show IPA on cards** **With the answer** (the default) or **Never**. A card never shows the IPA on its front or as a hint; word pages and the reader's popup always show it.
- **Tones** (per workspace, Chinese only): **Show tone sandhi** (on by default) shows, on a Tones card's answer, the tone a syllable is spoken with beside the dictionary's tone where they differ (不 in 不客气: fourth, spoken second); off, only the dictionary's tones are shown. **Grade spoken tones** (off by default) makes only the spoken tones right; off, the dictionary's tones are graded and a spoken tone is right too ([Flashcards: study sessions](Flashcards-study-sessions#card-types)).

## Parts of the app

Switch **Decks** (flashcards), the **Reader**, the **Journal**, **Grammar**, **Scripts**, **Practice** (the drills), **Courses**, **Stats** or **Community** (friends, groups and the board) off for yourself. A switched-off feature's page, navigation link and widgets are hidden for you only; nothing is deleted, and reviews and reading time from another device still count in your stats and goals. Switch it back on at any time.

**AI features**, the last switch, hides everything the AI does for you: the Journal's corrections, ideas, follow-up questions and *Talk it through*, AI reading of photos and scanned PDFs (they are read offline), the Reader's comprehension check and Explain this sentence, AI example sentences and sentence translations, the translation drill, the weekly coach's note, AI voices and the pronunciation check. Corrections and sentences the AI made before stay. Your AI keys under Settings → AI stay as they are. The same controls are left out while you have no AI key (your own, or one your administrator provides), without a hint pointing to Settings → AI.

**Practice drills**, under the features, shows or hides each drill of the current workspace's language in Practice (Setup hides the drills of the goals you did not pick). Hiding a drill deletes nothing: its answers still count.

**Applies to** chooses where a switch counts. The current workspace (by its name, the default) switches a feature in
that workspace only: a Japanese workspace can keep Scripts and Courses while a Chinese one hides them. **All
workspaces** sets the default, which every workspace follows until you switch the feature there yourself. A feature
switched in the workspace itself says **Only in this workspace** and no longer follows the default; set it to the
default's value there and it follows the default again. The pages, the navigation and the home widgets follow the switches of the
workspace you are in.

**Stats** off hides the Stats pages (Overview, Week, Characters), the Stats section in the bars and the menu, and the Stats widgets on the home page and in its edit mode: Activity, Characters, Summary, Reviews per day, Review forecast and Words. Your streak, XP and daily goal stay where you study (the Flashcards widget, the study session, the Daily goal widget), and so do the **This week** widget, the weekly summary notification and the milestone cards.

## Keyboard shortcuts

The keyboard shortcuts (`/settings?tab=keyboard`), grouped by where they work. Everywhere and Study are open; the other groups are folded and open with a tap on their name, and a group with a changed key starts open. Press **?** anywhere for the list of keys.

## Notifications

Opt-in study reminders (due cards, a goal not met, a streak at risk) by email, web push or, in the Android app, device notifications, with times and quiet hours. Everything is off until you turn it on. Where to send them comes right under the switch, and while reminders are on but nothing can reach you (no working email, no browser or device turned on), a warning there says so. Quiet hours start at 22:00–07:00 when you turn them on. See [Reminders](Reminders).

## AI

**Your providers**: keys and model per provider, the active provider (**Make active**, **Test key**, **Change model**, **Remove**), **Add a provider**, and this hour's usage ([Journal and AI providers](Journal-and-AI)). A row links to the journal settings (correction guidance, explanation language). Administrators find a row **Custom endpoints** that opens Server admin → AI.

Where your administrator provides AI for your group, the screen shows **AI from your server** at the top, and you need no key of your own: the provider and model, this month's calls and tokens against your budget, the day the budget starts again, a notice when it is nearly or wholly used, and that what you send goes to the provider with your administrator's key under the provider's terms ([AI from your server](Journal-and-AI#ai-from-your-server)). Where you may also add your own key, it is used first and never counts toward the budget.

## Profile and sign-in

The Profile and sign-in screen is a list of rows: **Name and profile** (your [profile](Accounts-and-sign-in#profile-picture) and picture), **Email** (shown shortened, for example "el…@example.org"; it opens Ways to sign in), **Password** (the current one, the new one twice, **Sign out on other devices**, on by default), **Two-step sign-in** (**Ways to confirm it’s you**, the recovery codes left and **Make new recovery codes**, turning a way off as red text), and **Ways to sign in** (passkeys, linked accounts and the email address with its confirmation). Below them **Signed in on** lists your devices, each with **Sign out**, then **Sign out everywhere else** and **Sign out everywhere** (after a confirmation); signing devices out revokes your access tokens too, and the screen says so when you have any. The interface language is on its own screen, [Language](#language). Groups, friends and group challenges are in the [Community](Finding-your-way) place. **Privacy and blocked people**, **Your data** and **Developer access** are rows of their own in the Account group of the list. See [Accounts and sign-in](Accounts-and-sign-in), [Your data](Your-data) and [Install as an app and study offline](Install-and-offline).

## Privacy and blocked people


**Blocked people** (#329): the people you blocked, with **Unblock**. You block someone where the app shows them (Report or Block next to a group's admins on the group's page, and next to members for a group admin). A block works both ways and silently: neither of you can reach the other or see what the other shares, and they are not told. See [Accounts, registration and invites](Admin-users-and-registration#reports-and-blocking).

## Your data

Back up, restore and download your data ([Your data](Your-data)), **Storage used** (how much your books, journal photos and pictures take, and your limits if the server sets [quotas](Admin-storage#quotas)), **On this device** (the offline copies, under About), and **Delete my account** at the bottom.

## Developer access

Personal access tokens for your own scripts ([API access tokens](API-Access-tokens)).

## Dictionaries

The dictionaries of the current workspace's language that you can look up in (the server's, your groups' and your own) in your order: drag a row or use its up and down buttons; the first one answers first on a word's page, in the reader's popup and the browser add-on, and on every flashcard (cards show every dictionary at once, in this order). Tap one for its page: **Name** (a name only you see, in this workspace; empty brings its own name back, which stays on Sources and in the licences), **Use this dictionary** (off folds its meanings behind a button), **In the reader and hover lookup** (off: only on the full entry page, not on flashcards either), **Position in lookups**, the **Workspaces** of its language that use it, who has it and the licence; your own dictionary can be removed there. **Add a dictionary** adds a Yomitan file for yourself (only you see it; it counts towards your storage). All of this is per workspace, synced and in your backups.

Administrators install and remove packs and register or remove languages in Server admin → **Packs** and **Languages** (#367): dictionaries, level lists, sentences, frequency lists, grammar lessons, audio, character components, stroke data, themes and fonts. Each pack shows its licence, its data package (revision, size, state, or the error of a failed build), and a theme pack its measured contrast. See [Data packs on the server](Admin-data-packs) ([Packs and Languages](Admin-data-packs#server-admin--packs-and-languages-administrators), [Languages](Admin-data-packs#languages)).

Other users do not see these two parts. What it changes reaches everyone: a new dictionary adds meanings to entries and lookups, a level list adds badges, level decks and the Level filters, a frequency list adds frequency chips, the frequency order and starter decks, a grammar pack adds lessons, a theme pack adds themes to Appearance, a font pack adds the faces of the Hanzi and kanji font. The **Sources** page (account menu) lists everything installed, with credits and licences, for every user.

**Data packages** are the downloadable form of the installed data, built by the server for native clients such as the planned Android app (`GET /api/packages`). The web app does not download them; it reads dictionaries from the server while online ([Install and offline](Install-and-offline)).

## Server admin (administrators)

The admin home shows the server totals and lists the pages in six groups, each row with a line saying what it holds: **People** (Accounts, Sign-up and invites with the waiting registrations, #321, Groups, Permissions, Learner activity), **Sign-in and security** (Passwords and two-step, External sign-in), **Learning content** (Languages, Packs, Natural voice, Defaults for new accounts), **Server** (Email, AI, Branding and legal pages, Storage, Inactive accounts), **Community and feedback** (Reports and reviews, Problem reports, Announcements) and **Maintenance** (Health check, Backups, Updates, Activity log, Server totals). Each has its own address (`/settings?tab=admin&section=users` for Accounts, and so on); without a section, the home opens. See [Accounts, registration and invites](Admin-users-and-registration) (also Who needs help, groups, announcements and moderation), [Email, two-step sign-in and security](Admin-email-and-security), [Backup, recovery and the command line](Admin-backup-and-recovery), [Storage overview](Admin-storage), [Health checks](Admin-health) and [Updates and the release check](Admin-updates).

## About

The version of this server's qinqin, the source code, where the dictionary data comes from (with the licences), **All sources and licences** (the Sources page), **Report a problem**, and the app on this device (install, offline use).

## Report a problem

Tell the server's administrators about something that does not work, wrong content or an idea, without a GitHub account; with your consent the app's details go along (no account, no study content). **Your reports** shows what became of each. See [Problem reports](Problem-reports).
