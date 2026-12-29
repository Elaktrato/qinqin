# Getting started

## Before your first sign-in

An administrator runs the server (see [Deploying](Admin-deploying)). You need its address and an account. How you get one depends on the server's registration mode:

- **Closed** (the default): an administrator creates your account and gives you a temporary password. At your first sign-in you must choose your own password before anything else works.
- **Invite**: you get an invite link of the form `https://your-server/register#invite=...`. Open it and register.
- **Open**: anyone who reaches the server can register at `/register`.

Nobody becomes the administrator by registering: a new server creates its administrator itself and prints a one-time password in its log ([Deploying](Admin-deploying#the-bootstrap-administrator)). See [Accounts, registration and invites](Admin-users-and-registration).

## Signing in

Open the server's address; signed-out visitors land on `/login`. Enter your username and password. If you set up two-step sign-in a second screen asks for an authenticator code, an emailed code or a recovery code (see [Accounts and sign-in](Accounts-and-sign-in)).

Rules for new accounts: a password of at least 12 characters (an administrator may ask for more) with a number, an uppercase and a lowercase letter and a special character, not the username and, when a list is installed, not a common password (the form shows each rule as it is met); a username of 3 to 32 letters, digits, dots, underscores or hyphens. Usernames are compared without regard to case or to wide and narrow letter forms, so `Bob`, `bob` and a fullwidth `Ｂob` are the same name; a name that mixes Latin with Cyrillic or Greek letters is refused. Older accounts whose names collide under this rule keep working.

If you have forgotten your password and the server has email set up, the sign-in page offers a reset link by mail. Otherwise ask an administrator for a reset link.

## Setup

A new account goes on to **Setup**, three short steps on a screen of their own (no app bars, only the back link and the step dots) (an account an administrator made, one from an invite or from single sign-on gets it on its first visit to the home page, once per device, while its workspaces are untouched) (you can change everything later in Settings):

1. **What are you learning?** Pick one or more languages; each is its own workspace. Pick the app's language too. The other languages of the server leave the workspace switcher (an empty workspace of a language you did not pick is removed, also when the app opened in it before Setup; add a language later under Settings → Workspaces → **New workspace**).
2. **Where are you starting?** For each language: *Brand new*, *I know some already* (choose the level you know: its words and the levels below count as known, as under Settings → What you already know) or *Find my level* (the placement test opens when Setup ends and goes on to Home once answered; Home then asks only how to start, the course or the Starter words). When the language's dictionaries give meanings in more than one language (a Japanese–Spanish dictionary beside the English JMdict), **Meanings in** asks which to show first: the app's language when one is offered, else English. Its dictionaries then come first and the others still show after them (Settings → Dictionaries changes the order).
3. **How much a day?** A daily goal of 10, 20 or 40 minutes of study. In the Android app you can also turn on a reminder on that phone. The same screen goes on with the next two parts:
   - **How do you want to study?** Pick one or more goals: *Learn words* (lessons in order, reverse cards, measure words and counters), *Reading and grammar* (the Reader with its news feeds, Grammar, gap sentences, translation and conjugation), *Listen and speak* (listening, dictation and speaking cards, the tone and pitch drills, the Journal's talk with the AI partner) and *Write* (Scripts, look-alike characters, the Journal). Each goal lists by name what it turns on for the languages you picked (German shows its article and gender drills, Chinese its measure words and tone pairs). Only what the goals name starts on; *Learn words* and *Reading and grammar* are picked to begin with. **Choose each one** lists every area, card type and Practice drill with its own switch. Decks, the dictionary and Community stay on; Stats starts on. **Use AI features**, under the goals, shows only once you have an AI key (your own or your server's) and is on to begin with: switch it off and nothing in the app offers AI (corrections, the conversation partner, AI example sentences, AI voices). Later: areas under Settings → Parts of the app, card types in a deck's settings, drills under Settings → Parts of the app → Practice drills.
   - **Pick a look.** Light, dark or like your device; each choice shows at once; leaving it as it is keeps the look you have. The theme families (qinqin, Catppuccin, Gruvbox, ...), accents, text size and your own themes are under Settings → Look and feel.

An account whose workspaces are all gone sees **Make your first workspace** on the home page, which opens Setup.

## The home page and the menus

After signing in you land on the home page: a greeting, today's date, a search box and your widgets. A new account shows the activity heatmap, the flashcards summary, the daily goal and this week; choose and order them with **Edit home page** at the end of the home page ([Editing the home page](Finding-your-way#editing-the-home-page)). A widget that does not apply to the current workspace's language is left out.

The top bar (on a phone, the bottom bar or the side menu) leads to the five places: Study (Decks, Practice, Grammar, Scripts, Courses and the Journal), Read, Dictionary, Progress and Community. The flag switches workspace, and your avatar opens your profile, Settings, the theme switch, Sources and Sign out. [Finding your way](Finding-your-way) describes the frame in detail.

## A first ten minutes

0. Optional, and the home page offers it on an empty workspace: under Settings → Daily study → **What you already know**, mark the levels you can already read (or take the short placement test) so that known words are not treated as new ([Settings tour](Settings-tour#daily-study)).
1. Search for a word you know ([Searching and entries](Searching-and-entries)) and press **+** (Add to deck) on its entry. Or open **Decks**, pick one of the **Ready-made decks** (a starter or level deck) and press **Add to my decks** to copy a whole list of words in one click ([Decks, limits and vacation](Flashcards-decks-limits-vacation)).
2. Open a deck and press **Study this deck**, or press **Study all** on the home page or the Study place, keep the defaults and press **Start** (it shows how many cards are waiting) in the study modal ([Flashcards: study sessions](Flashcards-study-sessions)).
3. Open the [course](Courses) of your language, a book in the [Reader](Reader) or a lesson in [Grammar](Grammar-lessons), and look words up as you go.
4. Optional: check your time zone under Settings → Daily study, so that "today" matches your day ([Settings tour](Settings-tour#daily-study)).
5. Optional: pick your colours under Settings → Look and feel ([Appearance and themes](Appearance-and-themes)) and your interface language (English, German, Spanish, French, Italian, European Portuguese, Russian, Croatian, Japanese, Korean, Lithuanian, Malay, Simplified Chinese or Traditional Chinese) under Settings → Language (**Interface language**); a workspace can have its own there, under **In this workspace**.
6. Optional: add an authenticator app for two-step sign-in ([Accounts and sign-in](Accounts-and-sign-in)).

## Learning Russian from the alphabet

Russian has its meanings in English or German, and everything below works with either. A first path through it:

1. **Make the workspace.** Pick Russian in Setup (offered once the server has a Russian dictionary), or under
   Settings → Workspaces → **New workspace**. Its emblem in the top bar is the letter Я, and its meanings come from
   the Russian dictionaries your server has, in your interface language first ([Workspaces and languages](Workspaces-and-languages#language-specific-features)).
2. **Learn the letters.** **Scripts** teaches the Cyrillic alphabet: the chart, short reading rules (stress, unstressed
   о, ё, hard and soft consonants) and rounds of Recognise, Recall, Read, Italic and Type ([Scripts](Scripts-trainer)).
3. **Follow the course.** **Courses** opens the Russian course with its start section "Before the words": the letters
   in five groups, each with a Script lesson that sends you to the trainer, then stress and reading rules; then units
   from ≈ A1 to ≈ B1 whose word lessons put their words into the course's deck. **Already know some? Find your place**
   skips what you know ([Courses](Courses)).
4. **Read.** Import a text, an epub or a Project Gutenberg book into the [Reader](Reader). Russian is drawn with a
   stress mark over each word's stressed vowel (Display → Stress marks), and pointing at an inflected word opens its
   dictionary form with the form named (книгами: кни́га, instrumental plural); **Deck** adds it to a deck of your choice.
5. **Study.** **Study this deck** on a deck's page, or **Study all**, goes through your cards; a card shows a noun's
   gender or a verb's aspect as a small mark, and a typed answer takes е for ё and never needs the stress
   ([Flashcards: study sessions](Flashcards-study-sessions)). Decks → Ready-made decks adds the Top 500/1000/2000
   words, the A1–C2 level decks and eight theme decks in one click, and **Starter mode** begins with 150 picturable
   words ([Decks](Flashcards-decks-limits-vacation)). Practice adds gender, aspect-pair and case-ending drills
   ([Practice and drills](Practice-and-drills#russian-grammar-drills)).

The course, the grammar lessons, the theme decks, the Starter words and the trainer come with the server; the words
they use, the form index the Reader looks words up through, the frequency list and levels behind the ready-made decks
and the example sentences are data packs an administrator installs ([Data and licences](Data-and-licences#russian)).
Without them a Russian workspace has the letters, the course's notes and the grammar lessons, but no words to look up
or study. The Russian content written for qinqin was reviewed by agents acting as native Russian teachers, not yet by
a person.

## Learning European Portuguese

Portuguese here is European Portuguese, the Portuguese of Portugal, with its meanings in English or German; everything
below works with either. A first path through it:

1. **Make the workspace.** Pick Portuguese in Setup (offered once the server has a Portuguese dictionary), or under
   Settings → Workspaces → **New workspace**. Its emblem in the top bar is the flag of Portugal, and the device voice
   prefers a voice of Portugal ([Workspaces and languages](Workspaces-and-languages#language-specific-features)).
2. **Learn the sounds.** **Courses** opens the Portuguese course with its start section "Sounds and spelling": a note
   on the Portuguese of Portugal, how to read the IPA the app writes words in (café /kɐˈfɛ/), then stress and the
   written accents, the weak vowels, open and closed vowels, nasal vowels and the special consonants, each a short
   lesson with examples in IPA and fill-the-gap questions, then first phrases and numbers ([Courses](Courses)). The
   same lessons are on the Grammar page ([Grammar lessons](Grammar-lessons)).
3. **Follow the course.** Units from ≈ A1 to ≈ B1 whose word lessons put their words into the course's deck, with a
   short reading text set in Portugal in each unit of ≈ A1 and ≈ A2. **Already know some? Find your place** skips what
   you know.
4. **Read.** Import a text, an epub or a Project Gutenberg book into the [Reader](Reader). Pointing at a conjugated or
   inflected word opens its dictionary form with the form named (fui: ir and ser), and a verb with its pronouns joined
   by hyphens opens the verb and the pronoun (chama-se: chamar and se; dar-lhe-ei: dar, future 1st person singular, and
   lhe); **Deck** adds it to a deck of your choice.
5. **Study.** **Study this deck** on a deck's page, or **Study all**, goes through your cards; a card shows a noun's
   gender as a small mark and the IPA with the answer, and a typed answer forgives a slip of the accents unless the
   accent makes another word (avô, avó) ([Flashcards: study sessions](Flashcards-study-sessions)). Decks → Ready-made
   decks adds the Top 500/1000/2000 words, the estimated ≈ A1–≈ B2 level decks and eight theme decks (Portugal and
   Brazil among them) in one click ([Decks](Flashcards-decks-limits-vacation)). Practice adds the noun gender, plural
   and verb form drills ([Practice and drills](Practice-and-drills#portuguese-grammar-drills)).

The course, the grammar and sounds lessons, the theme decks, the clitic rules and the IPA font come with the server;
the words they use, the form index the Reader looks inflected words up through, the frequency list and levels behind
the ready-made decks and the course's units, and the example sentences are data packs an administrator installs
([Data and licences](Data-and-licences#portuguese)). Without them a Portuguese workspace has the course's notes and the
sounds and grammar lessons, but no words to look up or study. The Portuguese content written for qinqin was reviewed by
agents acting as native European Portuguese teachers, not yet by a person.

## Learning Korean from Hangul

Korean here is the standard Korean of Seoul, written in Hangul, with its meanings in English or Spanish (German
meanings are not there yet; the course, the grammar lessons and the theme decks are explained in English and German).
A first path through it:

1. **Make the workspace.** Pick Korean in Setup (offered once the server has a Korean dictionary), or under
   Settings → Workspaces → **New workspace**. Its emblem in the top bar is the flag of South Korea
   ([Workspaces and languages](Workspaces-and-languages#language-specific-features)).
2. **Learn the letters.** **Scripts** teaches Hangul: the chart (consonants, tense consonants, vowels, compound vowels
   and the double finals), **Build a syllable**, and rounds of Recognise, Recall, Read (with the sound changes: 학교 is
   said [학꾜]), Type (the 2-set layout, or on-screen Hangul keys) and Write, stroke by stroke ([Scripts](Scripts-trainer)).
3. **Follow the course.** **Courses** opens the Korean course with its start section "Before the words": a note on
   Hangul, the letters in groups, each with a Script lesson (a round of the trainer inside the lesson), then syllable
   blocks, final consonants, the main sound changes and first phrases; then the beginner (20 units) and intermediate
   (30) sections, whose word lessons put their words into the course's deck and whose units each end with a reading
   text. The levels are the Basic Korean Dictionary's own, not TOPIK levels. **Already know some? Find your place**
   skips what you know ([Courses](Courses)).
4. **Read.** Import a text, a page or an epub into the [Reader](Reader), or open a graded reader of the beginner or
   intermediate level. Pointing anywhere inside a word opens the word with its particle or ending taken off (교 of
   학교에서 opens 학교, 었 of 먹었습니다 opens 먹다) and names what came off; **Deck** adds it to a deck of your choice.
5. **Study.** **Study this deck** on a deck's page, or **Study all**, goes through your cards; a card shows the standard
   pronunciation in Hangul brackets where it differs from the spelling, never a romanization, and a typed answer does
   not judge spaces ([Flashcards: study sessions](Flashcards-study-sessions)). Decks → Ready-made decks adds the Top
   500/1000/2000 words, the dictionary's level decks, eight theme decks (survival phrases, numbers and counters,
   particles, irregular verbs, false friends …) and the 1,800 education Hanja in one click, and **Starter mode** begins
   with 153 picturable words ([Decks](Flashcards-decks-limits-vacation)). Practice adds the particle, polite-form and
   number-reading drills and conjugation ([Practice and drills](Practice-and-drills#korean-drills)).

The course, the grammar lessons (in English and German), the theme decks, the Starter words, the lemmatizer rules the
Reader takes particles and endings off with (`ko-lemma`), the Hanja characters and deck, the drills and the trainer
come with the server; the dictionary (the Basic Korean Dictionary and English Wiktionary's Korean words), its English
and Spanish meanings, the frequency list and levels behind the ready-made decks and the course's units, and the example
sentences are data packs an administrator installs ([Data and licences](Data-and-licences#korean)). Without them a
Korean workspace has the letters, the course's notes, the grammar lessons, the drills and the Hanja, but no words to
look up or study. The Korean content written for qinqin was written by an AI model and reviewed by agents acting as
native Korean teachers, not yet by a person.
