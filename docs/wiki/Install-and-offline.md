# Install as an app and study offline

qinqin is an installable web app (PWA). The Android app is this same web app in a native shell ([The Android app](Android)).

## Requirements

HTTPS, or `http://localhost` on the same machine. Over plain HTTP (including a LAN address such as `http://192.168.1.20:8080`) browsers do not allow installing or offline use: the site works as before, without installing, offline study or offline dictionaries, and Settings → About and licences says so ("This server is reached over plain HTTP, so qinqin works as an ordinary website here." and "Offline use needs https: over plain http the app works only while it reaches the server."). Ask your administrator for an HTTPS address ([Reverse proxy, rate limiting and trusted proxies](Admin-proxy-and-rate-limiting)). The Android app is the exception: on a plain-http server on your own network it runs its built-in web app, which works offline ([The Android app](Android#plain-http-servers-the-built-in-web-app)).

## Installing

- Chrome or Edge (Android, desktop): Settings → About and licences, **Install qinqin**, or the browser's own install entry.
- iPhone and iPad (Safari): Share, then Add to Home Screen. Safari has no install button, so the app has none.
- Firefox for Android: menu, Install. Firefox on the desktop cannot install web apps.

## What works offline

The app opens. Your decks and today's study queue (the cards a session started now would hold, plus the next 50 new cards, within your daily limits and vacation days) are saved on the device whenever you use the app online, and then up to 200 more of the cards **Study all** would add (due reviews first), so a Study all session offline has its words too; a larger Study all session offline shows only the saved ones (500 words at most in all). Offline you study those real cards and grade them; the reviews wait on the device, each saved to the device's database before it counts as saved, so closing or killing the app right after a grade does not lose it. The day, vacation and limits follow the same rules offline: the time zone you set is saved with your data, and "today" is computed on the device.

A line at the top says what is happening: "You're offline. Study works with saved cards.", "You're offline. 3 reviews are saved on this device and will be sent when you're back online." (once cards you added or changed wait too: "3 reviews and 2 new cards waiting to be sent when you're back online."), "Can't reach the server. Showing saved data from …" (when the device is online but the server does not answer; while the device itself is offline the line stays "You're offline", even when pages come from the saved copies), and "Everything saved offline is sent." once they have left. Your theme is remembered on the device too, so the app starts in your colours ([Appearance and themes](Appearance-and-themes)).

Opening the app does not wait for the server either: the app and Home show at once from what the device saved last time for your sign-in (your account, your workspaces, the switched-on features, your study data and history), and the server's answers replace them as they arrive, so a count can change a moment after Home appears when something changed on another device. If a refresh fails, a quiet line under the Home head says the numbers may be out of date. Without the installable app's offline support (plain HTTP) the app waits for the server as before.

Your study data is read page by page (the paged sync pull), and each page is saved as its own copy, so offline study reads the same pages in the same order; preparing for offline use reads them all. Online, the app keeps your study data in memory and asks the server only for what changed since (one small request), so the saved pages are refreshed when the app first opens a workspace, when it prepares for offline use, and at least every five minutes while you use it: a card you added online in the last few minutes of a long session may be missing from an offline reload until you are online again. The stroke-order animations of characters you have opened online are saved too: the server now serves them from its stroke data pack, one file per character, so a character never opened online has no animation offline. Font pack slices (the pieces of an installed hanzi or kanji face) are saved the same way, once the page has shown their characters online. Pictures of words (the Pictures visual aid) work offline too: while the aid is on, preparing for offline use also downloads the installed images packages of the workspace language as data packages (about 0.5 MB for OpenMoji and 1.6 MB for Mulberry Symbols, once, and again only when a pack changes), checks them and keeps them on the device; offline, a card or a word page of a saved word shows its picture from them. Once you have opened Practice exams online, every level is kept on the device and an exam can be started offline, and a handed-in exam waits on the device like a review. The dictionaries you keep on the device work offline too (next section).

## Offline dictionaries

Switch **Keep on this device** on for a dictionary and the app downloads it into the browser's database, so search, the word pages and the Reader's lookup popup work without a connection. The switch is on each dictionary's page and in Settings → Dictionaries and packs; Settings → About and licences, **Offline dictionaries**, lists what is kept, offers the main dictionary of the workspace language (CC-CEDICT for Chinese, JMdict and KANJIDIC2 for Japanese) and the stroke order data of that language. The download runs in the background, in a worker, one piece at a time (a stopped download goes on later), shows its progress and is checked before it replaces the copy on the device. Your personal and group dictionaries can be kept too, for as long as you may see them.

Size, before you switch it on: the download is small, the copy on the device is not, because the device builds the indexes the server would otherwise answer from.

| Dictionary | Download | On the device (before the browser's own compression) |
|---|---|---|
| CC-CEDICT | 7.6 MB | about 146 MB |
| JMdict | 13.5 MB | about 243 MB |
| KANJIDIC2 | 0.5 MB | about 11 MB |

Offline, from the kept dictionaries:

- **Search** shows "Offline results": written forms, readings (pinyin with or without tones, kana or romaji) and meanings. A meaning matches only from the start of a word ("book" finds "bookstore", "ookstore" finds nothing), and levels and frequencies are not shown, so the order and the hits can differ from the server's.
- **A word's page** shows "Offline copy": the readings, meanings, characters and variants, your approved corrections, and stroke order when its data is kept. Example sentences, levels, notes and recordings need a connection: your note, the shared mnemonics and stroke order without kept data say so in a quiet line (no error, no Try again) and load once you are back online.
- **The Reader's lookup popup** shows "Offline match": the longest word that starts where you tap, with Japanese inflections taken back to the dictionary form (食べました → 食べる). It works on text that is already open, pasted or shared ("Look up in qinqin" on Android opens the offline search); books themselves are not kept offline. The match can differ from the server's, which also weighs frequencies.

**Updates.** When the server's copy of a kept dictionary changes (a new import, your corrections), the app downloads the new one by itself. On a metered or data-saving connection (where the browser can tell: Chrome and the Android app) it waits and shows **Update available (size)** instead. The rules that take Japanese inflections back are a small package of their own (about 10 to 40 KB), always kept up to date.

**Signing out** keeps the server's dictionaries and stroke data on the device for the same server (they hold nothing personal) and deletes your personal and group dictionaries, your corrections and everything else of yours. Another server, or **Clear offline data**, deletes all of it.

## Adding and changing cards offline

Offline you can add a word to a deck (from search, a word's page or the Reader's popup), and suspend, bury or move a card; a study session plans the new card the same day, within your daily limits, and its companion cards when the session learned them online. The change shows at once and waits on the device with the reviews ("1 new card waiting to be sent…"). Back online the cards go first, then the reviews. If another device added the same word meanwhile, the two become one card in both decks; if it deleted the card, a change made offline is dropped with a note ("1 card change was dropped: the card was deleted on another device."), while a word added offline brings the card back. A change the server refuses is dropped with a note too. Deleting cards, and deck, settings and limit changes, still need a connection.

## What does not work offline

Books in the Reader, the journal, grammar lessons, settings changes, deleting cards, deck changes, level sessions, and companion cards a word does not have yet after an offline reload (sentence, writing, tone, reverse and cloze cards; the session says "Companion cards return when you are online."). Audio is not saved: offline, a listening, dictation or speaking card uses the device voice, and a speaking card without any model still records you (the recording stays on the device online or offline). The server's natural voice is made on the server, so it is not there offline either: your device's voice speaks instead, and a clip already played since you opened the app plays again. Nothing of it is downloaded for offline use.

## Sync

A review is sent when you grade it, a card change when you make it. If the server cannot be reached it waits on the device, kept for your account only, and is sent when the browser goes online, when you return to the app, and once a minute while the app is open. A review sent twice still counts once, and a card sent twice is still one card. There is no background sync: on iOS and in any browser, reviews leave the device when you next open the app.

## Several people on one device

Saved data is kept per sign-in: a different user gets an empty saved copy and the old one is deleted. The same user signing in again also starts with an empty copy. Signing out deletes the saved copies (the server's kept dictionaries stay, see [Offline dictionaries](#offline-dictionaries)); if reviews or card changes have not been sent, qinqin asks first and names them ("Not sent yet: 3 reviews and 2 new cards.": **Stay signed in**, the default, or **Sign out and delete them**). Reviews left behind by a session that ended otherwise stay on the device for that user only and are sent after the same user signs in again; they are deleted after 30 days. They are never sent under another account.

## Signed-out sessions

If your session was revoked while you were offline (it expired, you ended it on another device, an administrator forced a password change), you can keep studying the saved cards until the device reaches the server. Then the server refuses the session, the saved copies are deleted and you sign in again; the waiting reviews are sent after that sign-in. A session that must first change its password or set up two-step sign-in never studies: the app shows only the page you may use, and waiting reviews stay on the device.

## Updates

A new version downloads in the background (only the files that changed: the app keeps the ones the new version shares with the one you have, and of the interface languages only the ones this device used in the last 30 days; another language downloads the first time you switch to it online) and a bar says "A new version of qinqin is available. Reload". Nothing changes under an open page until you press Reload.

## Settings → About and licences

Shows the install button (or "qinqin is installed on this device"; on iPhone and iPad the Share hint), what is saved for offline use ("Offline: ready - 70 cards saved at 09:12", or "not prepared yet"), the storage in use, **On this device** (the kept dictionaries, the cards saved for offline study, the stroke order files and the picture packages, with their sizes, and what waits to be sent), **Offline dictionaries**, and **Clear offline data** (saved copies and kept dictionaries; waiting reviews and card changes are kept).

## Limits, honestly

Safari may delete a site's saved data after about a week without use (installed home-screen apps are treated more kindly) or under storage pressure; kept dictionaries then download again. If the browser did not promise to keep the files, Settings says so ("The browser did not promise to keep these files."). A review or card change that has not been sent is only as safe as the device: open the app online to send them. An offline answer appears once the request to the server has failed, so how fast it appears depends on how fast the browser gives up. Safari has no install prompt and no background sync. Study reminders by web push are optional and need HTTPS (on iPhone, the Home Screen app): see [Reminders](Reminders). Private browsing windows keep nothing.

**Tested in a browser:** CI studies offline in Chromium after the service worker has cached the app and today's cards, and checks that each review reaches the server exactly once when the browser is back online. It also keeps a sample dictionary, then offline searches, opens the word, looks it up in the Reader's popup, adds it and studies it, and checks that the server then holds the card once and its review once (also at phone width). **Not verified in a browser by the developers:** installation on Android, iOS and desktop, offline behaviour on real devices, other browsers and the update flow. These are covered by unit and component tests and by checks of the served files and headers.
