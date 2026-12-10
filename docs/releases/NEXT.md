# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.11.0's are in
[`v0.11.0.md`](v0.11.0.md).

## Added

- **A natural voice, made by your server (Kokoro).** Where a word has no recording and no AI voice, the server can now
  speak it itself with the Kokoro voice models: Japanese (Kokoro-82M v1.0, a female and a male voice) and Chinese
  (Kokoro-82M v1.1-zh, a female and a male voice). It is the same voice on every device and in every browser, and it
  comes before the phone's own voice on Android too (recording → AI voice → natural voice → device voice), so the
  model sounds the same everywhere. Learners choose **Female**, **Male** or **Device voice only** in Settings → Sound
  and speaking, with a sample to play. It needs the connection to your server: offline your device's voice speaks as
  before. Spanish stays on the device voice. It reads every play button that would otherwise use the device voice
  (the entry page, the cards, read aloud); a play waits at most 4 seconds for the server, then the device voice speaks.
  In Say it the natural voice is the model's sound wave too, labelled **Model · natural voice**, and Play the model
  plays exactly that clip (one request serves both).
  - **Made on the server, not in the browser.** The browser only plays an ordinary audio file from your own server;
    no speech engine runs in the browser and the Content-Security-Policy is unchanged. The text to speak travels only
    in the request body, never in a URL or a log; the shared clip cache holds no text and no account.
  - **For administrators:** the image now carries the speech engine (`qinqin-speech` and Alpine's ONNX Runtime,
    about +58 MB, about 21 MB to download; `--build-arg WITH_SPEECH=0` leaves it out), but no voice. Install the
    voices in Server admin → Packs → **Available to install** (`kokoro-ja` about 110 MB to download and 138 MB on
    disk, `kokoro-zh` about 128 MB): the server downloads the pinned files and checks every size and checksum, and only
    when you press Install. Without internet: `qinqin packs fetch <id>` on another machine, then
    `qinqin seed --packs`; `QINQIN_PACK_FETCH=off` hides the list. Server admin → **Speech** switches the voice on or
    off and shows each language, the engine and the clip cache (with **Empty cache**).
  - **Memory and CPU:** about 400 MB per language while it is loaded (it unloads after 10 minutes without use,
    `QINQIN_SPEECH_IDLE`), about a second of CPU per new word; a word played before comes from the clip cache
    (500 MB at most by default, `QINQIN_SPEECH_CACHE_MB`). The queue and per-learner limits keep a busy server
    bounded. A server without the packs runs nothing. See
    [Data packs on the server](https://github.com/Elaktrato/qinqin/wiki/Admin-data-packs#the-natural-voice-speech-packs)
    and [Deploying](https://github.com/Elaktrato/qinqin/wiki/Admin-deploying#the-natural-voice).
  - **Licences:** the models are Apache-2.0 (the Japanese pack also carries naist-jdic, BSD-3-Clause style), credited
    with their training data on the Sources page under Natural voice and in each pack; the speech front ends are a port
    of misaki and stay Apache-2.0. Speech packs and clips are not in server backups: after a restore, reinstall the
    packs from Available to install. Contract 164.

## Fixed

- **Announcements: creating, editing or deleting one could answer "internal error"** when another of your requests
  wrote at the same moment (seen once in CI, while the page saved your time zone). Every announcement change now
  takes the database's write lock first, so it waits for the other write instead of failing; such a failure is also
  logged on the server now.
- **Dictionaries: your order wins everywhere (#503).** A dictionary you put first in Settings → Dictionaries and
  packs (a monolingual Yomitan dictionary such as Daijirin, say) now answers first in the Reader's lookup, the
  browser add-on, on the word page and on every flashcard; the short JLPT meanings ("likeable" for 好き) no longer
  jump ahead of it and sit wherever you place them. The lookup shows your first dictionary's meanings and the others,
  in your order, after "Show more senses", each starting with its name. Cards now show every dictionary at once, in
  your order and under its name, without "Show n more meanings" (which is kept only for slang, vulgar and derogatory
  meanings); they leave out the dictionaries you switched off or keep out of lookups in the workspace you study in,
  and show a Yomitan dictionary's formatting as the lookup does. Contract 162.
- **Home: dismissed prompts stay dismissed.** In "What you are learning", "Not now" on the level-check offer now puts
  it away for 30 days in every workspace of that language, on every device, and "Hide" on the milestones card keeps
  it away in every workspace until a new milestone is reached; it then names only the new ones (the older ones stay
  in Progress → Milestones). Before, the level check came back in another workspace or on another device, and each
  workspace showed its own "You reached 8 milestones" card. Both are now remembered with the account. Contract 163.
- Settings → Study → Romanisation in a Japanese workspace is now called "Romaji" and says that it does not hide
  furigana (they keep their own setting in the reader); the intro no longer sits right on the first switch's label.
- **Android: bottom buttons under the navigation bar (#483).** On a phone that draws the app edge to edge (the
  Android app, and a phone browser or the installed app), the course player's Continue button and the other bars
  pinned to the bottom of a view (the study session's answer buttons, lesson and practice docks, action bars, the
  read-aloud bar) now stay above the phone's own navigation bar, with gesture or 3-button navigation. At the top,
  a scrolled page no longer shows through the status bar under the clock.
- **Study cards on a phone (#486).** The tags above a card are one line again: the task, then at most three outline
  tags (level first, "+n" for the rest), a long one cut short. A deck named after its level ("HSK 3.0 (characters) ·
  HSK 1") no longer shows beside the level tag that says the same. The writing pad takes the height this frees (the
  Hint button and the character dots now share a line). The readings in a hint are the readings table again, one row
  per reading system with its label, and hidden romanisation stays hidden. On the tone card three syllable pads fit
  side by side and the row of 1–5 under each pad is gone: swipe, tap and the 1–5 keys still work, and a small button
  on each pad picks its tone without a gesture (for screen readers, switch access and anyone who cannot swipe).
  Between cards there is no "Loading card…" flash: the next card is prepared while the current one shows, and the
  card options button stays in the top bar. A card that comes back adds one to the total ("3 / 21" instead of
  "3 / 20, 1 to repeat"), and the progress bar uses the same total.
- **Android: "Webpage not available" on an offline start.** Opening the app without a connection could now and then
  end on Chrome's "Webpage not available" page instead of your saved study data: the offline copy was not ready in
  time for the very first page. The app now tries that page once more a second later, which opens it from the offline
  copy; if that fails too, it shows its own screen with Retry and Change server, never Chrome's error page.
- **Grammar practice ended on a bare "500 Internal Error" (#490).** A grammar lesson practice (and a grammar review)
  that ended on word-order exercises could break as it moved on, and the page showed SvelteKit's "500 / Internal
  Error" instead of the result. It now reaches the result. When a page does break, the app shows its own page,
  "Something went wrong on this page", with Reload and a link Home, and the server log gets one line naming the
  page's route and the error (no address, no account, nothing you were studying); see
  [Troubleshooting](https://github.com/Elaktrato/qinqin/wiki/Troubleshooting).
- **Home and course page polish.** The course widget's first line no longer touches its heading's rule; the activity
  widget's type tabs no longer show a scrollbar on a desktop (a click brings a cut-off tab into view); the course
  page's "Find your place" link lines up with the text around it; a course section named after its level says it
  once ("≈ N5", not "≈ N5 · ≈ N5"); the course page's koi swim in their own band at the end of the page instead of
  behind its text; and a level deck whose words are all in your decks makes Study this level the main button and
  says so.
- **Some pages used a narrower column on a desktop.** Challenges, Assignments, Announcements, the Groups tab of
  Community, a group and its subpages, a challenge, Sharing and the study plan now use the same column width as the
  other pages, so their titles, rows and empty states line up with the rest. In the Design editor's preview, the
  menu bar sample is inset like the content above it.
- **Android emulator job: Chromium's error page no longer passes as the app.** When the WebView showed "Webpage not
  available … net::ERR_EMPTY_RESPONSE" (chrome-error://) instead of the app, the driver's start and render checks
  took its text for the app, and the run showed several confusing step failures (among them "Cannot read properties
  of undefined (reading 'getRegistrations')"). That step now fails once, saying the WebView showed Chromium's error
  page instead of the app, not served by the service worker; the service worker probes answer on such a page.
- **Courses: lessons open faster, with a loading state.** A lesson read its words' meanings twice (once for the
  unit, once more for the lesson) and asked the server again on every open; it now reads them once and keeps them, per
  workspace, for the session (until its dictionary settings change or the entry is edited), so a lesson opened again
  starts at once. The study history and the voice check, and a test's words and
  grammar, load side by side. While a lesson loads, grey lines in its shape pulse gently (still, with reduced motion)
  instead of a bare "Loading…" under "Courses"; Close stays usable.
- **Dictation cards no longer scroll while you write by hand.** When a dictation card opened, its answer field was
  scrolled to the middle of the screen a moment later even if you had already tapped "Write by hand", so the page
  could move under your pen mid-stroke. The field is now centred only while it still has focus.

## Upgrading

- The image is about 58 MB larger: it now carries the natural voice's speech engine (Alpine's `onnxruntime` and its
  libraries). Build with `--build-arg WITH_SPEECH=0` to leave it out. Nothing runs and nothing is downloaded until an
  administrator installs a speech pack. The database gains the speech tables (migration 122) on the first start.

## Changes

- **Entry page: the actions are icons.** "Add to deck" is a + in the accent, "I know this" a check (in the accent
  once the word is marked known), "Edit" a pencil and "Share" the share icon, all the same size, so the row fits on a
  phone. Each name shows on hover and keyboard focus and is read out by screen readers.
- Home: the activity widget's types are one row you swipe sideways instead of four wrapped rows; a soft
  fade at the edge shows there is more, and the arrow keys move between them. Other long tab rows (packs, the mistake
  notebook, the admin filters, the script modes, Community and more) scroll the same way, with the selected tab kept
  in view.
  The Flashcards widget no longer has its own Study button: Study all at the top of Home and on the Study place
  (Study in the bottom bar) opens the same sheet. (#487)
## Fixed
- **Courses: no empty listening lesson** (#488). The first unit of the bundled Chinese and Japanese courses ("Sounds
  and tones", "The sounds of Japanese") had only a listening lesson and no words, so it opened on "There is nothing to
  practise in this unit yet". A part with nothing to practise is no longer served or shown, and without a voice for
  the language listening lessons are left out of the path and its counts, with one line on the course page saying
  they appear once a voice is set up (Settings → Sound and speaking). Units still complete without them. Contract 160.
- Home no longer waits for the server every time the app opens: the app and Home show at once from what the device
  saved last time for your sign-in (account, workspaces, features, study data and history) and refresh behind it;
  the installed app also opens its pages without asking the network first. On a slow phone connection Home appears
  in a fraction of the time it took before (#485).
- Short action labels such as "Change" (変更) no longer break onto two lines beside a long title on a phone; the title
  wraps instead (Progress → Characters, the Graded readers list). A phone-width check now catches a
  wrapped action label in English, German and Japanese (#489).
- The step names on a course path no longer split inside a word ("Gramma / tik"): a name may be wider than its step,
  centred under it, breaks between words and is hyphenated in the interface language when a word still does not fit
  (#489).
- Sources: the pack tables read in the content column. Pack names have the same size as the other cells, a licence
  such as "CC BY-SA 4.0" or "Unicode License v3" keeps to one line, and long attributions (URLs included) wrap
  instead of being cut off, with every credit in full. Your corrections page now has its intro under the title, above
  the list or the empty state, and the grammar page's tab title is in the interface language ("Grammatik · qinqin").
- Small screen fixes: in Settings → Keyboard the "in a text field" note sits on its own line, so the key lines up
  with the other rows; the AI tab's link to the journal settings has the row's chevron only, no second arrow;
  Features no longer repeats its title under the back bar; the Sources tables give pack names room for two or three
  lines instead of five; and on a word page the mastery ring has its own column, so a long readings line (with its
  play button) wraps before the ring and its label instead of running under them.
## Changes

- **Say it: compare the sound waves (#492).** After a take you see your recording as a sound wave, drawn as rounded
  bars like a voice message, labelled "You" with its length; where the word has a model recording, the model's wave
  ("Model") sits above it on the same time line. **Overlay** draws both on one row (the model's bars as outlines,
  yours filled and see-through). Under **Play**: the model, your recording, or both together, lined up as drawn; the
  bars fill in as it plays (no moving play head with reduced motion), and pressing the playing button again stops it.
  Drag your recording sideways to line it up, or move it with the arrow keys (10 ms a step, the position read out);
  Align snaps it to the analysis's best match as a start. The pitch lines are now a switch (**Show pitch**, off by
  default) instead of the main view. Without a recording the voice that reads the word out is the model's wave too
  (#519), labelled by voice: the **AI voice** when you switched it on (its clip is the one Play the model plays, not
  fetched twice; while it is cooling down after a failure it is skipped), else the server's **natural voice** where
  your server offers it (the same: one clip for the wave and Play the model), else the **device voice** in the Android
  app, spoken into a short file on the phone and deleted as soon as it is read. In a browser the device voice cannot
  be captured: then only your wave shows, with a note that the comparison needs a recorded model. On the speaking cards and everywhere Say it appears (entry page,
  vocab answer, reader, grammar examples); everything stays on the device and nothing is kept beyond Keep my
  recordings.
- **Grammar list:** each lesson row is stacked — the pattern, its meaning under it, then the quieter "same point as" note —
  so every row starts at the same edge on a phone. A check at the end of the row marks the lessons you have finished
  (a practice run, not just opening the lesson); screen readers hear it as "Done". (#491)
- A workspace's interface language now shows as soon as it is saved, and the account's language on every start:
  since the session moved to a cookie, each start was read as signed out and opened in the browser's language, so
  Settings → Workspaces → Interface language (and the account's) stayed in the phone's language after saving (#484).
