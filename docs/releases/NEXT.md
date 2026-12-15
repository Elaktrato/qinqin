# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.12.1's are in
[`v0.12.1.md`](v0.12.1.md).

## Upgrading

- **Docker without the compose file:** the image now sets `QINQIN_TRUSTED_PROXIES=none`, as `docker-compose.yml`
  already did. If you run the image some other way behind a reverse proxy and left the variable empty, set it to your
  proxy's address or `private`, or everyone shares one sign-in limit
  ([Reverse proxy and trusted proxies](https://github.com/Elaktrato/qinqin/wiki/Admin-proxy-and-rate-limiting#trusted-proxies-and-client-addresses)).
- **From v0.12.x, tested end to end (#425):** an in-app update through the host agent and a manual one (new
  `QINQIN_IMAGE`, same compose file) keep accounts, sessions, cards, reviews, books, profile pictures and the off-site
  backups; the server then runs as uid 10001 (see *Non-root server* under Security). Nothing to do for a named volume
  or a bind mount root owns. A bind-mounted data directory your own account owns needs `chown -R` of what the old
  server wrote in it before the first start, or the container restarts with a log line naming the file and the `chown`.
- **The way back after an update** (previous image, pre-update server backup) now ends with a `chown`
  ([Backup, recovery and the command line](https://github.com/Elaktrato/qinqin/wiki/Admin-backup-and-recovery#restoring-a-server-backup-offline)):
  a server backup stores no owner, so one restored as root (any backup, old or new) leaves root's database in the
  directory uid 10001 owns, and the new image then refuses to
  start with a log line that names the file and the `chown` to run. After running an older image on the data, stop it
  and run that `chown -R` before you start the new one again: files the older image wrote as root are not all checked.
- **Servers upgraded from v0.12.x or earlier** lack the bundled pitch pack `wiktionary-pitch` (new in v0.13.0) until
  `qinqin seed` runs once (`docker compose exec qinqin qinqin seed`); Server admin → Health names it. **Run seed** on
  the Updates page refreshes installed packs only.

## Changed

- **Syncing applies all of a device's changes or none of them (#587).** When the server failed partway through a sync,
  part of what a phone or browser sent was saved and the rest was not. Now a sync is saved whole or not at all, and the
  device simply sends it again. Large syncs are also faster.
- **A restored server no longer takes over the old server's off-site backups (#579).** A server backup now turns
  scheduled off-site backups off in its copy of the database, so a restore on a second machine does not write to the
  same storage and delete the old server's backups. Server admin → Backups says so; turn the schedule on again there
  when the restored server replaces the old one.
- **`QINQIN_PUBLIC_URL` is the public address for everything (#578).** Links in mails and push reminders, and the
  Health page's public URL check, now use `QINQIN_PUBLIC_URL` when it is set, as passkeys already did; the public URL
  of the email settings is the fallback. A fresh server with `QINQIN_SECRET`, `QINQIN_PUBLIC_URL` and a first backup
  now shows a green Health page.
- **Check my understanding (#235).** With your own AI key, the end of a chapter in the reader offers up to five
  questions about it at your level, in the text's language with English on tap. Multiple choice is graded on the
  spot; a short answer gets a short, kind explanation from the AI with the sentence that answers it. Only the
  chapter's text is sent.
- **Group admins get a dashboard for their group (#382).** The group's Activity page starts with the group's totals:
  members, how many studied in the last 7 and 30 days, a daily chart of active members or reviews, open reports and
  waiting dictionary corrections. Like the server dashboard, it shows numbers only, never a member's own.
- **The lookup popup says where a meaning comes from (#381).** Meanings from a group or personal dictionary are
  labelled "Group dictionary" or "Personal dictionary", and a meaning an approved correction changed says "Corrected
  on this server" or "Corrected in your group", as on the word's page. Furigana in the reader follow an approved
  reading correction too.
- **Updates switch maintenance mode on and off by themselves (#380).** Pressing Update now puts the server into
  maintenance before the restart, so learners do not write while it is updated, and the new version ends it once it
  runs. A failed update leaves maintenance on, with a notice on the update page, until an administrator has checked
  the server. Maintenance you switched on yourself stays as you set it.
- **Better short meanings on Japanese cards (#383).** The short English meanings shown first on Japanese cards and in
  the lookup popup (Waller's, via OpenJLPT) were reviewed: about a hundred that were wrong or misleading now say what
  the word means (掛ける was only "to call by phone", カンニング "cunning", 混ぜる "to be mixed", 書留 "writing down"),
  Waller's notation such as "(abbreviation)" is gone, a word has at most five short meanings, and a word read two ways
  no longer shows the other reading's meaning (汚す よごす showed "to disgrace" first). The full JMdict meanings are a
  tap away as before. For administrators: the updated pack
  (`ja-glosses-openjlpt`, version `openjlpt@0d1d341+fixes@7e43b6c`) comes in with **Settings → Admin → Updates → Run seed**
  ([Data and licences](https://github.com/Elaktrato/qinqin/wiki/Data-and-licences)).
- **A new start for the Japanese course.** It no longer jumps into kanji: its first units explain how Japanese is
  written (hiragana, katakana and kanji in one sentence, no spaces) and how it sounds (the beat, long vowels, っ and
  ん, pitch), then teach hiragana with the first phrases, numbers and counting, katakana (then ask whether to keep
  showing **romaji** or read **kana only**), the first kanji with their on and kun readings, days, dates and time,
  counters and prices, and first sentences, with short explanation pages, quick checks and sentences to build. For
  client authors: a Japanese course may ask `choice: "reading"` (contract 179)
  ([Courses](https://github.com/Elaktrato/qinqin/wiki/Courses)).
- **A new start for the Chinese course.** The course no longer opens with characters. Its first units ask which
  characters you want to learn (**simplified** or **traditional**) and how you want to see the sounds (**pinyin**,
  **bopomofo** or both), with what each is and where it is used, then explain the sounds and the tones, pinyin spelling
  or the bopomofo symbols (whichever you chose), and teach numbers and counting, the first characters and stroke order,
  dates and time, measure words and first sentences, with short explanation pages, quick checks and sentences to build
  from tiles. With **traditional** chosen, the course shows its characters, words and texts in traditional characters
  (Settings → Reading aids → **Chinese characters**). The **Scripts** trainer now teaches **bopomofo** in Chinese
  workspaces, and the Reader's traditional view uses Taiwan's standard forms (吃, not 喫). For client authors: course
  lesson kinds `note` and `build`, a unit's `for`, the workspace setting `script` (contract 172)
  ([Courses](https://github.com/Elaktrato/qinqin/wiki/Courses)).
- **Taiwan's Mandarin in the Chinese course (#567–#572).** Learners of **traditional** characters or of **bopomofo**
  alone now learn Taiwan's readings: 星期 shows ㄒㄧㄥ ㄑㄧˊ (xīngqí), and the course's words show Taiwan's reading
  where it differs (垃圾 lèsè, 危险 wéixiǎn). Words in course lessons now also show their **bopomofo**. Those learners
  hear a **Taiwan voice** (zh-TW) when the device has one, and the Scripts trainer speaks bopomofo with it. The bopomofo
  chart gains the **tone marks** with their keys (6 ˊ, 3 ˇ, 4 ˋ, 7 ˙; Space for the 1st tone). Without a voice, a
  lesson now says how many listening checks it left out and links to **Settings → Sound**. New practice in the start
  section: hearing initials and finals, two-syllable tone pairs, and numbers that sound alike (四/十, 七/吃, 两/六);
  the strokes page notes that Taiwan's stroke order differs for a few characters. For client authors: `taiwan` and a
  word's `bopomofo` in the filled course (contract 178).

- **Feature switches per workspace.** **Settings → Features** gains **Applies to**: switch Decks, the Reader, the
  Journal, Grammar, Scripts, Practice, Courses or Stats on or off in the current workspace only, or in **All
  workspaces** (the default every workspace follows until you switch a feature there). The navigation, the pages and
  the home widgets follow the workspace you are in; nothing is deleted. For client authors: the workspace-settings key
  `features` (`features/switches.json` `workspace`, contract 171; no server change)
  ([Settings](https://github.com/Elaktrato/qinqin/wiki/Settings-tour#features)).
- **PDFs in the Reader (#469).** **Add your own text → File** now takes a PDF (up to 20 MB and 2,000 pages): a
  textbook, a graded reader, a worksheet. It is read **on your device** (pdf.js, loaded only then, in a worker that
  runs no script or form of the PDF) and becomes one chapter per page, titled **p. 12**, read with the usual lookup,
  furigana or pinyin, bookmarks and highlights; a Japanese PDF set vertically opens as vertical text. Pages that are
  pictures of text (a scan) are read page by page with your server's text recognition or your own AI key, each page's
  picture beside its text so you can correct it; each page is one read of your hourly limit. Only the pages' text goes
  to the server (and counts towards your storage): the PDF and its pages **stay on that device**, where each chapter
  has **Show the page**. For administrators: `POST /api/library/import` takes kind `pdf` (contract 167); the web build
  carries pdf.js in its own folder (about 3.4 MB, not precached)
  ([Reader](https://github.com/Elaktrato/qinqin/wiki/Reader#a-pdf)).
- **Open the video at a sentence's line (#554).** The source line of a sentence added from the video page ("From
  *title*, 10:05", on the word's page and on a card's answer) now opens the video page at that line: choose the video
  file again (it was never kept; the length is checked as on reopening) and it opens paused there, with the line on
  screen. Once the video text is removed from your library the line is plain text. For client authors:
  `reader/sentence-sources.json` gains the video link and `videoAt` (contract 170; no server change)
  ([Video with subtitles](https://github.com/Elaktrato/qinqin/wiki/Video#cards-from-a-video)).
- **Clips on cards from a video (#554).** A word added from the video page keeps the sound of its line: the page cuts
  the line from your video **on that device** (playing it once, unheard, at normal speed; at most 15 seconds) and
  keeps it there, never uploaded, synced or backed up (up to 50 MB per person on a device, the oldest go first; gone
  with the video text from that device's library and on sign-out). A small play button after the sentence's source
  line plays it on the word's page and on the card while you study; elsewhere the card is as before. Nothing changes
  on the server ([Video with subtitles](https://github.com/Elaktrato/qinqin/wiki/Video#cards-from-a-video)).
- **Video study tools (#554).** The video player gains **previous** and **next line** beside **Replay line**, and a
  **Study tools** sheet: **pause after each line**, a slower **speed** (0.75× or 0.5×), an **A–B loop** by lines
  (one line, or from one line to another) and a **second subtitle**, such as a translation in any language, hidden
  under the line until you show it. The second subtitle file is read by your server, which keeps nothing; its lines
  stay on that device. On a computer the page has keys (Space or K, `,` and `.`, R, P, T, L, S, F), listed under `?`
  and changeable in **Settings → Keyboard**. For administrators: `POST /api/library/import` takes `lines=1`, which
  reads a subtitle file and stores nothing (contract 169)
  ([Video with subtitles](https://github.com/Elaktrato/qinqin/wiki/Video#study-tools)).
- **Video with subtitles (#470, first stage).** In a Chinese or Japanese workspace, **Read → Add text → Watch a
  video with subtitles** plays a video from your device with its `.srt`, `.vtt` or `.ass` subtitle file. The subtitle
  bar under the video shows the current line; tap a word to pause and look it up in the Reader's popup (the bottom
  sheet on a phone), and **Add to deck** saves the line as the card's example sentence with its time on the video
  ("From *title*, 10:05" on the word's page). **Replay line** plays the line again; furigana and pinyin follow the
  Reader's **Readings over words**; **Full screen** keeps the subtitles. **The video never leaves your device**: only
  the subtitles are saved, as a text in your library linked to the video's file name and length, and your place in
  it is that text's reading position; opening it again asks for the video file. Watched time counts as reading in the
  heatmap and goals. For administrators: `POST /api/library/import` takes the video's name and length with a subtitle
  file, subtitle chapters keep their cue times, saved sentences may keep a line's time (contract 168, migration 123)
  ([Video with subtitles](https://github.com/Elaktrato/qinqin/wiki/Video)).
- **Look up from a photo (#467).** In a Chinese or Japanese workspace, the camera icon in Search's field opens **Look
  up from a photo**: take a photo of a sign, a menu or a page (or choose one), draw a box around the text if you like,
  and read it with your server's text recognition (the default) or your own AI key. The words appear beside the photo,
  each tappable for the Reader's lookup with **Add to deck**, and the lookup counts in your history; vertical Japanese
  reads as in the journal. The page says which engine read the text and that it can misread. The photo is read in
  memory and **never kept on the server**; **Send to Reader** keeps the text as a Reader text and the photo on that
  device only. A read on the server counts toward the same 60 an hour as the journal's offline reading; without a
  connection the page says that reading needs the server. For administrators: a new route, `POST /api/recognize`
  (contract 166), with the journal's limits, and nothing written under `/data`
  ([Searching and entries](https://github.com/Elaktrato/qinqin/wiki/Searching-and-entries#look-up-from-a-photo)).
- **Android app: Android 17 and a server on your local network (#459).** The app now targets Android 17, which lets
  an app reach devices on the local network only with the person's permission ("Nearby devices"). On an Android 17
  phone, a server on a local address (`192.168.…`, `10.…`, `*.local`, a bare name such as `nas`, the same list
  as for plain `http://`) first shows why and **Allow access**, which opens Android's prompt. Refused, the screen says
  the server can't be reached without it and how to allow it later (**Open settings**); a saved local server whose
  permission was refused or taken back shows the same step instead of a timeout. A server on the internet with
  `https://` never needs it, and older Android versions see no change. See
  [Android › Server address](https://github.com/Elaktrato/qinqin/wiki/Android#server-address).
- **Android app: a home-screen widget and app shortcuts (#468).** A resizable **Today's study** widget shows the current
  workspace's cards due now, the new cards left today and your streak, with the time they were counted; a tap opens
  the study sheet, **Look up** opens Search with the keyboard up and **Add a word** opens Search to find the word to
  add. The app hands the numbers to the widget when it opens, after a session, after a sync and on a workspace switch;
  the widget never contacts the server, so it works offline and over http. When your next learner day starts it says
  **Open to update** instead of yesterday's numbers. Signing out (and Change server) clears it. Long-press the app
  icon for **Study**, **Look up** and **Add a word** next to **Change server**. Day and Night, English, German and
  Japanese. See [Android › Home-screen widget and shortcuts](https://github.com/Elaktrato/qinqin/wiki/Android#home-screen-widget-and-shortcuts).
- **Japanese pitch accents: a second pack from Wiktionary fills readings UniDic lacks (#451).** The new bundled pack
  `wiktionary-pitch` (CC BY-SA 4.0, Wiktionary contributors) holds 47,515 readings with the Tokyo accent that
  Wiktionary's Japanese entries state (the `acc=` numbers of the `ja-pron` templates), built from Wikimedia's dump of
  English Wiktionary of 2026-12-01 by `scripts/fetch-wiktionary-pitch.sh`. UniDic's accent is still shown where UniDic
  has the reading; Wiktionary fills the readings it lacks, many loanwords and compounds. The pitch line credits each
  pack it used (see [Data and licences](https://github.com/Elaktrato/qinqin/wiki/Data-and-licences#pitch-accents-from-wiktionary)).
- **Home: edit the home page where it is (#493).** **Edit home page**, at the end of Home, switches it into an edit
  mode in place, like a dashboard editor; **Done** leaves it. Every change saves as you make it, and a removed widget
  comes with a short **Undo**. On a wide screen each widget keeps its content under a bar with a drag handle, Move
  up, Move down and × (remove), and a side panel lists the widgets that are not shown (drag one into the grid at a
  place, or **Add** puts it at the end) with a second tab for the **Bottom bar**. On a phone the widgets become
  compact cards (press and hold, or the handle, to drag), **Add widget** opens a sheet of the hidden ones, and the
  **Bottom bar** section follows. Remove, Move up, Move down and Add are buttons, so nothing needs a drag; focus stays
  on the button used, every change is announced, and nothing animates with reduced motion. The Activity widget's
  heatmap layout is chosen on its card. **Settings → Home and navigation is gone**: `/settings?tab=layout` and
  `?tab=home` open Home in edit mode (`#bottom-bar` at the bottom bar), Appearance has an **Edit home page** row, and
  the bottom bar's **Edit the bar** goes there too. Your stored layout and bar stay as they were (the same
  `home-layout` and `nav-layout` rows; no contract change). Edit mode reads your layout fresh as it opens (and when
  you come back to the tab), so a change made on another device is never overwritten by an old copy; **Done** waits
  for a save that is under way and stays open, with **Retry**, if it failed. A new workspace's **How would you like
  to start?** is listed too, above the widgets: × takes it off Home just like its **Not now** (for that workspace, on
  this device), with **Undo**, and the hidden widgets' list brings it back, after a **Not now** as well. See
  [Editing the home page](https://github.com/Elaktrato/qinqin/wiki/Finding-your-way#editing-the-home-page).
- **The app loads faster without a compressing proxy.** The server now sends the web app brotli- or gzip-compressed
  (copies made when the app is built), so the first visit to the sign-in page downloads about 1 MB instead of 3 MB,
  and installing or updating the offline app costs about a third as much. A reload revalidates the service worker and
  the start-up scripts instead of downloading them again. The binary grows by about 5 MB. A proxy that compresses
  already keeps working as before.
- **Natural voice wording.** Server admin's **Speech** tile is now called **Natural voice**, like its page, Settings and
  Sources (German „Natürliche Stimme", Japanese 「自然な音声」). After **Empty cache** the note reads "The clip cache has been
  emptied." In Japanese, Settings → Sound and speaking's section is now 「自然な音声（サーバーで作成）」; in German, Say it's
  model label is „Vorlage · natürliche Stimme" and its privacy line says the server „erzeugt" the voice.
- **The pitch-accent credit read like the accent (#504).** The small line under the pitch-accent lines said "Pitch
  accent: UniDic accent types, BSD-3-Clause", as if that were the word's accent. It now reads as a credit, "Pitch
  accent from UniDic accent types (BSD-3-Clause)", in smaller, quieter type (German „Tonhöhenakzent aus …“; the
  Japanese 「アクセント出典：…」 already read as a credit).
- **The browser add-on shows pitch accents (#504).** With the Pitch-accent lines aid on, the add-on's lookup popup
  now draws a Japanese word's pitch accent, as the reader does. The server lets an access token read an entry's
  pitch (`GET /api/entries/{id}/pitch`, read scope); nothing else an access token may do changed.
- **The browser add-on is lighter on long pages and on settings changes.** Pointing at a word reads only the text
  around it, so a page with one very long block (a chat log, an endless feed) no longer slows each lookup: on a block
  of 100,000 short pieces of text a pointer rest took about 8 ms before and well under 1 ms now. Changing the trigger
  key no longer reloads the lookup frame of every open tab; changing the server, the token or the workspace still does,
  and saving the settings again still retries a frame that could not reach the server.
- **Entry page: a wide parts tree widened the page.** A character with many parts (群) laid its parts out in one row
  that ran past the column and made the whole page scroll sideways. The tree now scrolls inside its own box, with
  its connector lines intact, and the page keeps its width on a desktop and a phone.
- **Writing cards write the card's own character.** In a study session the writing pad no longer asks for the
  previous card's character when the next card had been prepared ahead (a regression from v0.12.0's faster card change).
- **A step under every section heading (#505).** Content no longer sits right on the line under a section heading
  (the meanings under "Meanings · JMdict", the home widgets, settings, stats, admin and the other pages): every section
  heading keeps the same 1rem step from its line to the content below, whatever holds it.
- **Entry page: the readings are a table.** The header names each reading type once and lists all its values after
  it, in reading order: "On | グン" and "Kun | む.れる、む.れ、むら、むら.がる" instead of "Kun:" before every value.
  Words get the same rows (Pinyin, Bopomofo, Kana). Values in Japanese or Chinese script are joined with 、, pinyin
  and romaji with a comma; each pinyin value keeps its play button, a romanisation hidden in Settings has no row,
  and on a phone a long row wraps between values, never inside one.
- **Journal: "Ideas for today" once.** On a computer the journal list showed "Today's idea" and an "Ideas for today"
  link above Write today's entry as well as the Ideas for today margin beside it. The margin is now the one place
  for ideas there; on a phone the entries column keeps only the "Ideas for today" link, which opens the ideas
  sheet. With AI off on the server, the disabled Get ideas is described by the note under it for screen readers.
- Home: tapping a day in the streak panel now chooses it instead of opening Stats; the line under the days shows
  that day's date and study time, and the date opens that week in Progress → Your week. Today is chosen at first;
  the arrow keys move between days. In the Android app (and on phones) a pressed button, link or panel no longer
  turns translucent blue; it presses in slightly instead.
- **Learners no longer see the server secret's name (#540).** Messages that a learner can see (Account →
  Two-factor, Settings → AI, the web push and authenticator errors) no longer name `QINQIN_SECRET`. They say the
  server is not set up for the feature and to ask the administrator. Server admin pages, the server log and
  `qinqin secret` still name it; Server admin → Health says whether it is missing or invalid.
- **Interface language (#549):** a page load keeps to the browser languages it started with. A page that was being left
  could still follow the account's language with the languages the browser reported then, and under an emulated
  locale (the e2e suite's Japanese browser) it saved English for the next start, which then opened in English. A change
  of the browser's languages now applies from the next page load.

- **A restored server is healthy again (v1.0 checks, #425).** A server backup does not hold `/data/fonts`, so after a
  restore the bundled reading fonts (Atkinson Hyperlegible, OpenDyslexic) lacked their files and the health check
  reported two problems. The first start after a restore now writes them back from the image. Personal and server
  backups also name the release that wrote them (`appVersion`; it said 0.3.0), the sign-in page no longer shows a
  passkey error in browsers that offer passkey autofill without an authenticator, and the wiki gives the exact Docker
  commands to restore a server backup into the compose volume and to decrypt an off-site backup
  ([Backup and recovery](https://github.com/Elaktrato/qinqin/wiki/Admin-backup-and-recovery)).
- **Sign-ins and account changes no longer fail while the server is busy writing.** A sign-in, password change, invite
  or other account change that ran while another request, a sync or a background job wrote to the database could fail
  with "Internal error."; such changes now wait their turn. Parallel requests also reuse their database connections
  instead of opening new ones, which makes busy moments a little faster.
- **Every "internal error" leaves a line in the server log.** Before, most of these answers logged nothing. Each
  one now writes `api: internal error on <method> "<route>": <cause>`, with the route pattern and never the
  address, so an administrator can find what failed
  ([Troubleshooting](https://github.com/Elaktrato/qinqin/wiki/Troubleshooting)).
- **Metrics label browser requests by their route.** Requests from the web app (signed in with the session cookie)
  were all counted under `route="/api/"` in `qinqin_http_requests_total` and the other HTTP metrics (and under
  `/hanzi/` or `/fonts/` for those paths); they now carry their route pattern (`/api/workspaces/{id}`),
  like requests with an access token. Those of them that match no API route (404 and 405 answers) now count under
  `route="unmatched"` instead of `/api/`, as requests without the cookie already did. The browser add-on's preflight
  requests (`OPTIONS`) count under the route they ask about instead of `/api/`. Dashboards that grouped by `route` see
  the browser traffic spread over the API's routes from this release ([Metrics](https://github.com/Elaktrato/qinqin/wiki/Admin-metrics)).
- **Faster frequency ranks and pinyin.** Matching words to frequency-pack rows no longer compares every word with
  every row: ranking 500 words for "most frequent first" study takes about half the time, and segmenting long texts
  spends less on frequencies. Pinyin conversion is about three times faster and allocates about a sixth of the memory
  per call.
- **The app opens faster.** The first page no longer loads every feature: the decks, the reader, the journal, grammar,
  scripts, Practice and courses load when you open them, the Home and Stats widgets with Home and Stats, and each
  Settings screen (the server admin's included) when you open it. The first load is about 40% smaller (1.6 MB
  instead of 2.8 MB of scripts and styles). Everything is still kept for offline use once the app is installed.
- **Faster word splitting in the reader.** Reading a Chinese or Japanese text into words now fetches the dictionary
  data for the whole text up front in a few batched reads, instead of several reads for every character. A long
  Japanese chapter (5,000 characters) is split in about 1 s instead of about 1.8 s, a Chinese one in about 0.3–0.5 s
  instead of about 0.85 s; the words found are exactly the same.
- **Browser add-on: no popup for a word you already left.** If the pointer left a word, or the trigger key was let go,
  before the add-on's lookup frame was ready, the frame still opened a popup for that word once it connected. It now
  only shows the word you are on.
- **Smaller app updates.** When a new version of the app installs itself for offline use, it keeps the files that
  did not change instead of downloading the whole app again (about 2 MB instead of 7 MB after a small release).
- **Android app: less work per native call, and no white frame in dark mode.** Release builds no longer write
  every call between the web app and the phone (and its answer) to the system log, which also meant copying large
  answers such as read-aloud audio and backup files once more just to log them. Before the page appears, the app's
  view now shows qinqin's Day or Night colour instead of white.
- **Faster database reads (#585).** The server now keeps the database statements it runs most often ready on each
  connection instead of preparing them again for every request. Small reads, which most requests are, take about a
  quarter of the time they did.
- **A faster friends page (#589).** The "new cards today" number a friend shares no longer reads their whole review
  history (about 160 ms at 100,000 reviews, now under 1 ms), and the friends list asks the database about a third
  less per friend. The update adds one database index, built once at the first start (it can take a few seconds on
  a large server).
- **Faster English search in the dictionary (#588).** Searching by meaning (an English word in a Japanese or
  Chinese dictionary) now looks the word up in a full-text index instead of reading every entry of the language: on
  the full JMdict a search such as "water" takes about 10 ms instead of 150 ms, and one with no match under 1 ms.
  The results and their order are the same. The update builds the index once at the first start (a second or two
  for the full JMdict) and it takes about 13 MB of disk for it.
- **A failing background job no longer stops the server (#596).** The janitors and the other jobs that run on a
  timer (session and photo clean-up, reminders, held pushes, announcement mails, the inactive account policy, the
  off-site backup schedule, the rule-table watch, the upload sweeper) now share one loop. If one pass of a job
  crashes, the server logs it with the details and the job runs again at its next interval, instead of the whole
  server exiting.
- **Deleting a group clears its accepted-correction notices (#591).** A member's inbox no longer keeps "your
  correction was accepted" items for a deleted group's corrections, which opened nothing and named the gone group.

## Dependencies

Every dependency at its newest version on 2026-12-11 (record: `docs/superpowers/plans/2026-12-11-deps-upgrade.md`);
no major version moved; two tests were adapted to jsdom 31.2, which now behaves like a browser (matchMedia, pointer capture).

- **Go modules:** anthropic-sdk-go 2.21.0, golang.org/x/net 0.65.0, x/crypto 0.61.0, x/image 0.49.0, x/text 0.45.0,
  x/sys 0.51.0; Go stays 1.27.5 (the newest release).
- **Web:** Playwright 1.66.0 (Chromium 160 for the end-to-end tests), SvelteKit 3.5.2, Vite 8.4.2, jsdom 31.2.0,
  @axe-core/playwright 4.14.1. TypeScript stays 6 (svelte-check 4 does not take 7 yet).
- **Android:** Capacitor 9.1.1, the Android Gradle Plugin 9.5.3, Gradle 9.9.4, androidx.webkit 1.18.0.
- **Speech engine:** siphasher 1.0.5 (`ort` 2.0.0-rc.15 and jpreprocess 0.17.0 are already the newest).
- **Image:** Node 26.15.0 for the web build stage; the Go build stage moves to `golang:1.27-alpine3.25`.
- **CI:** govulncheck v1.11.0. Every action was already at its newest release.

## Security

- **Found by the second independent security review (#424) and fixed**, each with a test that failed first; the report
  is [`docs/security/review-v0.13.md`](../security/review-v0.13.md):
  - *Medium:* with emailed codes as the only second step, adding a passkey or an authenticator app, a new access
    token, linking an account, changing the email address, deleting the account and turning emailed codes off ask for
    a code mailed for that change (**Email me a code** under the field), not the password alone. This closes the
    v0.10.0 known issue about turning emailed codes off. For client authors: `POST /api/account/confirm/code`,
    `emailStep` on `/api/auth/me`, the error `code_required` (contract 173, migration 124).
  - *Medium:* a journal entry shared with a group stops reaching that group when its author leaves it.
  - *Medium:* importing a text (an epub or a web page) counts what is stored towards the books quota.
  - *Medium:* the code that confirms an email address has the same attempt limit as the sign-in code.
  - *Medium:* a personal restore keeps the newest three safety exports and the oldest of the last 7 days, no more.
  - *Low:* unfriending ends the pair's journal shares with each other; journal photos and text recognition refuse
    pictures too large once decoded; signing out no longer leaves a copy of a read that was still loading in the
    browser's offline cache; web pages can no longer start the browser add-on's lookups; other apps on an Android phone can no longer make the app forget its server; the image no longer believes
    forwarded client addresses by default.
- **Hardening from the threat model:**
  - *Android:* moving to a new phone no longer copies the app's data, the saved server and the signed-in session
    included (#581). From Android 12, turning off backups no longer covered device-to-device transfer. Sign in again
    on the new phone.
  - *Audit log:* installing a pack (uploaded, staged or fetched), adding a study language, adding or changing a shared
    AI endpoint, switching natural voices on or off, and a group admin removing a shared book or adding or removing a
    group dictionary are now in the audit log (#583). A test keeps every new admin route in it, or says why not.
  - *Host update agent:* with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/) installed on the
    host, the agent checks the image's signature in the registry before it changes anything (a release tag must be
    signed by qinqin's release workflow at that tag, `latest` by a run on `main`), refuses one that fails, and pulls and
    starts the digest it checked (#582). `VERIFY_SIGNATURE=require` in `/etc/qinqin-update.conf` refuses updates without cosign.
    **Upgrading:** copy the new `qinqin-update.sh` to `/usr/local/sbin/`; with cosign installed the agent no longer
    goes back to a release before v0.11.0, which was not signed.
  - *Non-root server:* the server no longer runs as root in the container but as the user `qinqin` (uid 10001, #574).
    **Upgrading:** nothing to do for the data volume: at the first start the container gives `/data` to that user
    (and the directories `QINQIN_BACKUP_LOCAL_DIR` and the host agent's shared directory, with the `qinqin-backup-*`
    archives in the first), then drops to it; the log says how many entries it changed. Files you mount for the
    server, such as a `QINQIN_*_FILE` secret, must be readable by uid 10001 (on the first start the server stays on
    uid 0 until it is; the log names it). A directory mounted below `/data` is not changed; the log names it with the `chown` to run.
    `docker compose exec qinqin qinqin …` commands run as that user too. A `cap_drop` must keep `CHOWN`, `SETUID`
    and `SETGID`. Under rootless Docker or Podman set `QINQIN_RUN_AS=` (empty) before the first start of the new image, which keeps
    the old behaviour. A
    bind-mounted data directory that another non-root user owns (your own account, say) is left alone and the server
    runs as that user, so files the old root server wrote in it need `chown -R` to that user (or to `10001:10001`)
    on the host before the first start of the new image; the log names the first one; a
    backup or agent directory another user owns is left alone and the first start stays on uid 0; the log says which
    `chown` moves it to the new user.
  - *Text recognition as its own user:* Tesseract, which reads the photos sent for offline reading, runs as a second
    user, `qinqin-helper` (uid 10002, `QINQIN_HELPER_AS`), with no access to the data or the server, and gets the photo
    on standard input instead of a temporary file (#574). **Upgrading:** nothing to do with the image's own models. A
    `QINQIN_TESSERACT` or `TESSDATA_PREFIX` of your own (models in `/data`, say) must be usable by uid 10002; until it
    is, the log says so and Tesseract runs as the server's user as before.
