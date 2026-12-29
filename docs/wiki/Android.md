# The Android app

The Android app is the qinqin web app in a native shell. It has no server of its own: you give it the address of **your** qinqin server and it opens that server's web app, so every screen, rule and feature is the one your server runs, at your server's version. A server update reaches the phone with no app update.

Status: the APK comes with each release (from v0.7.0), for sideloading. It is built and signed by the project owner on their own machine and attached to the GitHub release by hand, not by GitHub's servers. Play Store and F-Droid listings are planned. Building from source: see [Development](Development#android-app).

## Install

The app needs Android 8.0 or newer. Releases up to v0.10.1 also install on Android 7.0 and 7.1; later ones do not (Capacitor 9, which the shell is built on, needs Android 8.0).

1. On the [releases page](https://github.com/Elaktrato/qinqin/releases) open the release you want and download `qinqin-<version>.apk` and `qinqin-<version>.apk.sha256`.
2. Check the download. On a computer, with both files in one folder:

   ```sh
   sha256sum --check qinqin-<version>.apk.sha256
   ```

   It must print `qinqin-<version>.apk: OK`. (On macOS: `shasum -a 256 -c qinqin-<version>.apk.sha256`. On Windows: `certutil -hashfile qinqin-<version>.apk SHA256` and compare with the text in the `.sha256` file.) The checksum shows the file arrived intact; it cannot prove who made it, because it sits beside the APK. Download from the project's releases page only. To check the signature as well, `apksigner verify --print-certs qinqin-<version>.apk` (Android SDK build-tools) prints the signing certificate; every release is signed with the same one, so compare its SHA-256 fingerprint (the `Signer #1 certificate SHA-256 digest` line) with the one printed in the release notes of the first Android release, or with `apps/android/release-fingerprint.txt` in the repository. A release signed with any other certificate is not from the project's key.
3. Copy the APK to the phone, open it, and allow your file manager or browser to install apps when Android asks ("Install unknown apps"). Then open **qinqin**.

Updates: from the release that has it on, the app updates itself ([App updates](#app-updates)). By hand, install the newer APK over the old one; your server address and data stay. Android only installs an update that is signed with the same key and has a higher version, so a release APK never installs over a debug build (uninstall that first).

## App updates

The app asks GitHub for a newer release of itself and, when there is one, offers to install it (#731). Your server is not involved: this is about the app on the phone, which is released with qinqin on GitHub.

- **When it asks.** At most once a day, when the app starts or comes back to the front, and only with a connection. Never in the background, never while offline. It asks for the latest release, which never is a pre-release.
- **What you see.** One small notice under the top bar, **Version X is ready**, with the start of the release notes, **Update** and **Later**. Later hides it until a newer version comes out; nothing else reminds you (no pop-up, no badge, no system notification). Settings, About and licences, **App updates** always shows where things stand: the new version with **Update** and a link to its release notes, or "Up to date" with the day of the last check.
- **Update.** The app downloads the release's `qinqin-<version>.apk` and its `.sha256` from GitHub into its private storage, then checks that the file has the size and the SHA-256 the release names, that it is qinqin at that version, and that it is signed with the same certificate as the installed app (the project's release key, `apps/android/release-fingerprint.txt`). Only then does Android show its own install screen, where you confirm. The file is deleted as soon as Android has it, and whenever anything fails. If you cancel Android's screen, **Update** downloads it again.
- **The first time** Android asks you to allow qinqin to install apps ("Install unknown apps"): the notice's **Allow** opens that setting for qinqin; come back, and the update starts.
- **When something fails** the notice and About say what (no connection, a file that does not match its checksum, a file signed with another key, not enough space, Android refused) and link the release page, where you can download the APK by hand as under [Install](#install).
- **Turning it off.** Settings, About and licences, App updates, **Check for app updates**. Off, the app sends no request to GitHub at all. The switch is kept on the phone, not on your server.

**What GitHub sees:** one HTTPS request a day to `api.github.com` (`GET /repos/Elaktrato/qinqin/releases/latest`) from your phone's IP address, with the fixed user agent `qinqin-android-update-check`; when you press Update, the downloads from `github.com` and GitHub's file hosts (`objects.githubusercontent.com`, `release-assets.githubusercontent.com`). Not sent: your server's address, your account, the app's version, an id or a cookie. GitHub's own [privacy statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement) applies to those requests. No other host is asked, and the app follows no address the answer names outside those hosts.

The notice and the switch are part of the web app, so they come with your server's version (or, on a plain-http server, with the [built-in web app](#plain-http-servers-the-built-in-web-app)): while the server runs a version from before this feature, the app shows neither and does not ask GitHub.

Only the APKs on the releases page update themselves. A build signed with another key (your own build from source) and a debug build never ask. A Play Store or F-Droid build will be made without the updater (`-PqinqinUpdater=off`: no update code and no permission to install apps); such stores update the app themselves.
A new phone: Android's backup and device-to-device transfer do not copy the app's data (the saved server, the signed-in session and the offline copies). Install the app on the new phone, enter your server's address and sign in again; your cards and history come from the server.

## Server address

The first screen ("Welcome to qinqin") asks for your server's address; it speaks English, German, Spanish, French, Italian, European Portuguese, Russian, Croatian, Japanese, Korean, Lithuanian, Malay, Simplified Chinese or Traditional Chinese, following the phone's language. Type the address the way you would in a browser:

- `qinqin.example.org` becomes `https://qinqin.example.org`. A pasted page address (`https://qinqin.example.org/study`) keeps only the server part: qinqin lives at the root of its address.
- **https is required.** Plain `http://` is accepted only for addresses on your own network (`192.168.x.x`, `10.x.x.x`, `172.16-31.x.x`, `localhost`, `*.local`, a bare name such as `nas`, IPv6 `fd..`/`fe80..`/`::1`), with a visible warning: anyone on that network can read what you send. On the Android emulator, the host computer is `http://10.0.2.2:PORT`.
- **Continue** checks the address by asking it who it is (`GET /api/version`) and says it found a qinqin server (the server names its version only to signed-in users); **Open qinqin** then opens it. Clear messages tell you when the server cannot be reached, does not answer in time, has a certificate this phone does not trust, is not a qinqin server (or older than 0.7), or redirects to another address (you can accept the new one in one tap). A warning appears when the app and the server disagree about what the app can do (update the app, or the server).
- Sign in as on the web. The address is kept on the phone; later starts go straight to your server.

**A server on your local network (at home, school or work), on Android 17 and newer:** Android lets an app reach devices on your local network (Wi-Fi or Ethernet) only with your permission, in the **Nearby devices** group. When the address you enter is on your local network (the same list as for plain `http://` above), **Continue** first says why and shows **Allow access**, which opens Android's own prompt; then the check runs. If you refuse, the screen says that a server on your local network can't be reached without it and how to allow it later (Android's settings for qinqin, Permissions, Nearby devices; **Open settings** goes there, and coming back with it allowed carries on). If a saved server on your local network can't be opened because the permission is missing (refused, or taken back later in the settings), the app shows the same step with **Change server** beside it instead of trying the server. A server on the internet with an `https://` address never needs this permission. If your server's public name points at an address on your local network (split DNS, a home-lab domain), the check times out without the permission; the screen then offers it too ("If this server is on your local network …"). Older Android versions need nothing: the app reaches your local network as before.

**A server with its own certificate authority** (Caddy's internal CA, a home-lab or headscale setup): the app trusts Android's built-in certificates **and the certificate authorities you install on the phone** (from v0.8.0-alpha.2; the first alpha trusted only the built-in ones and could not reach such a server). Copy the CA's **root** certificate to the phone and install it once under Settings, Security, Encryption and credentials, Install a certificate, CA certificate (Android needs a screen lock for this; the menu names differ a little between makers). With Caddy the root is `root.crt` under its data directory, `pki/authorities/local/` (in the official container `/data/caddy/pki/authorities/local/root.crt`). Install the root, not a server or intermediate certificate. The browser may already work because you accepted the certificate there; the app does not offer that. A server that sends an incomplete chain (no intermediate certificate) fails in the app although Chrome copes: serve the full chain.

**Change server:** account menu (the avatar), **Change server**, or long-press the app icon on the launcher and choose **Change server**. It forgets the address and returns to the first screen. If the saved server cannot be reached at start, or it answers with something that is not qinqin (an error page, a login or parked-domain page, a captive portal), the first screen comes back with **Try again** and **Change server**. The app asks the saved server who it is on each online start, in the background; being offline never triggers this, so the offline start still opens your decks. If Android System WebView is too old (it lacks the features that keep the app's native features to your server), the app refuses to open a server and says to update it.

## What the app does for you

- The **back button and gesture** close an open menu, dialog or sheet first, then go back in the app's history, and at the first page send the app to the background.
- **Links to other websites** open in your browser, never inside the app.
- The **status and navigation bars** follow the theme (qinqin Day and Night, or yours); the page draws under them and keeps clear of notches and the gesture bar. The keyboard does not cover the field you type in.
- Only your server's address gets the app's native features; no other site can use them.
- The app loads no font from Google Play services (the page draws its own emoji), so an update or restart of Play services does not close it.

### Phone features

Everything below is the same web app; the app only lends it the phone's parts. In a browser the same buttons do what the browser can (or nothing).

- **Device voice.** When a word has no recording and "Use device voice" is on (Settings → Sound and speaking), the app speaks with Android's own text-to-speech: Chinese with a zh-CN voice (else zh-TW or zh-HK), Japanese with a ja-JP voice, slightly slower than normal. If your phone has no voice for a language, Settings → Sound and speaking says so with an **Open voice settings** button: install a voice pack there (Android's text-to-speech settings, your engine, Install voice data). When you come back to the app, it asks the phone again, so the new voice is used without restarting the app. Without a voice no play button is shown rather than one that stays silent. In **Say it**, when neither a recording, the AI voice nor your server's natural voice gives the model, the app has the phone's voice speak the word into a short sound file on the phone, so its sound wave appears above yours to compare (in a browser the device voice cannot be recorded); the file is read at once and deleted, and nothing is sent anywhere. This needs the app version that has it; an older app shows only your wave, as a browser does.
- **Natural voice.** When your server offers the natural voice ([Settings tour](Settings-tour#sound-and-speaking)), it comes before the phone's own voice: a play button plays the word's recording, else the AI voice, else the server's natural voice, else Android's text-to-speech. So the model you hear is the same voice on the phone and on the computer, also on a phone with no Chinese or Japanese voice installed. Offline, or when the server is busy, Android's voice speaks as before. "Device voice only" in Settings → Sound and speaking keeps the phone's voice.
- **Speaking cards.** The app asks Android for the microphone the first time you press **Record** on a speaking card (the system's own prompt, once). Refused, the card says so and still works; allow it later in Android's settings for qinqin, Permissions. Recordings stay on the phone ([Speaking cards](Flashcards-study-sessions#speaking-cards)).
- **Photos for the journal and the photo lookup.** **Take a photo** opens your camera app; **Choose a photo** opens the system picker (the journal's photo to entry and Search's [look up from a photo](Searching-and-entries#look-up-from-a-photo), #467). The app has no camera permission of its own: the camera app takes the picture. The web app still shrinks big photos before uploading.
- **Saving backups.** **Download** in Settings → Account → Your data (and the server backup, and the recovery codes) opens Android's save screen: pick the folder (Downloads is the usual one) and confirm. Cancel there and nothing is saved. A very large backup is held in memory while it is saved; on a phone with little memory prefer downloading it on a computer.
- **Share.** Entry pages and example sentences have a **Share** button (the system share sheet; a browser uses its own share or copies the text). An entry shares its word and first reading only, no dictionary text. Going the other way: **Share** from another app to qinqin, or select a text anywhere and choose **Look up in qinqin**: the lookup opens with that text (up to 200 characters, plain text). If you are not signed in yet it waits until you are.
- **Printing and PDFs.** **Print or save as PDF** (the [printable sheets](Flashcards-decks-limits-vacation#printable-sheets) and the practice exam report) opens Android's print screen: pick a printer, or **Save as PDF** and a folder. This needs the app version that has it: an older app cannot print, since Android's web view ignores the browser's print button, and Print says so.
- **Screen stays on** while a study session runs, and may sleep again at the end of the session or when you leave it.
- **Vibration on grading** (Settings → Study → More study options → Feedback, on by default, per workspace): a short buzz for a grade, a longer one for "Again". Also in phone browsers that support it.

### Home-screen widget and shortcuts

- **Widget.** Long-press the home screen, Widgets, qinqin, **Today's study**. It shows the current workspace's cards due now, the new cards left today and your streak, with the time they were counted; tap it to open the study sheet. **Look up** opens Search with the keyboard up, **Add a word** opens Search to find the word you want to add (add it from its page). It can be resized: a low or narrow widget shows the numbers only. Day and Night follow the phone.
- **Where the numbers come from.** The app hands them to the widget whenever it runs: when it opens, after a study session, after a sync, when it comes back to the front and when you switch workspace. The widget itself never contacts your server, so it works offline and over http, and nothing but these numbers, the workspace's name and two times is kept for it on the phone. When your next learner day starts (midnight in the time zone of Settings → Study), the widget says **Open to update** instead of yesterday's numbers; open the app to count again.
- **Signing out** clears the widget, and so does **Change server**; switching workspace shows the new workspace's numbers.
- **App shortcuts.** Long-press the qinqin icon: **Study**, **Look up**, **Add a word** and **Change server**.

## Offline

Offline start, study, the kept dictionaries and adding cards work as in the browser, through the web app's own service worker and database ([Install and offline](Install-and-offline)): the same decks, queue and outbox, the same limits. With a dictionary kept on the phone, search, a word's page and the Reader's lookup work in airplane mode, and so does **Look up in qinqin** from another app (it opens the offline search). This works over **https** and, with the built-in web app below, over plain **http** on your own network too. The very first start needs the server: nothing is saved yet.

Checked in an Android emulator by CI on a pull request that changes the shell, the web app's door to it, the service worker, the offline and study code or the back-button overlay code (not on every change, and not yet on a physical phone): the service worker registers, the app opens from its cache with the server down in about 1 to 3 seconds, a study session offline is saved, and the reviews reach the server exactly once when it is back, also across app restarts. The same run keeps a sample dictionary on the phone, looks a word up in the Reader's sheet with the server stopped, then in airplane mode searches, opens the word's offline copy, studies the card added offline, and checks that the server holds the card once and its review once.

What is stored on the phone is small unless you keep a dictionary: the app shell (about 3 MB) and the cards the web app prepared (about 20 KB per card, plus the stroke data of the characters you wrote). The images packages of the workspace language are kept for offline pictures (about 2 MB, [Install and offline](Install-and-offline)). A kept dictionary is large on the phone: about 146 MB for CC-CEDICT, 243 MB for JMdict and 11 MB for KANJIDIC2 before the WebView's own compression (downloads of 7.6, 13.5 and 0.5 MB); the switch shows the size first. Audio stays on the server. The WebView allows about 60 % of the phone's free-disk space, so space is not a limit, and the data is in the app's private area: clearing the app's storage in Android's settings (or **Clear offline data** in Settings → About and licences) removes it. The app asks Android to keep it, but the WebView may say no; the data is not removed by Android's cache cleaning. Reviews graded and cards added offline reach the disk a few seconds after the tap: open the app online after an offline session, and do not kill the app in the first seconds after it.

On an https server the session is an `HttpOnly` cookie in the app's private WebView storage, like in a browser (no page script can read it); it is not in backups, and ending the session on the server (Settings, sessions) invalidates it. The app writes its cookies to disk whenever it goes to the background.

The outbox is sent when the app opens, when it returns to the front and when the phone reports a connection; there is no background work.

### Plain-http servers: the built-in web app

A browser allows offline use only over https (or on the same computer), so the server's own web app, loaded over `http://192.168.1.20:8080`, cannot start or study without the server. For such a server (plain `http://` on your own network, the addresses listed under [Server address](#server-address)) the app runs **the web app built into the app** instead: it lives at the app's own address on the phone, which Android treats as secure, so it starts, studies and looks words up offline like an https server, and it talks to your server for everything else.

What differs from an https server:

- **The version.** The built-in web app is the app's version, not the server's: new features arrive with an app update. When the server is too old for it (or refuses the app, see `QINQIN_APP_ORIGINS`), the app uses the server's own web app (online only, as before); when the server is newer, the built-in one keeps working and Settings, About and licences suggests updating the app.
- **The session.** It signs in with a session token kept in the app's private storage instead of the cookie (the cookie cannot reach a server at another address). It is the same session as anywhere else: signing out, ending it in Settings, sessions, or an administrator ends it.
- **Moving to it.** An app that already used such a server (or any server, if it was installed before this version) keeps its own web app until the server has said it takes the built-in one, nothing is waiting to be sent and the app keeps no file only on the phone (a Reader book's photo or PDF, a second subtitle, a video line's sound clip, a kept recording: these are never uploaded and would stay behind); then the app switches the next time it starts, and you sign in once more. Each server gets its own place on the phone, so changing between servers keeps each one's sign-in and saved data apart, as before.
- **The server** must allow the app's address, which it does unless its administrator turned it off ([`QINQIN_APP_ORIGINS`](Admin-environment-variables)).
- Passkeys and sign-in providers are not offered in the app in either case.

An https server keeps using its own web app, with its version and the cookie session.

## Notifications

Study reminders are optional and off until you turn them on (Settings → Notifications): the app schedules them on the phone from the server's plan, with no Google service involved, and asks for the Android notification permission only then. See [Reminders](Reminders).

## For the person running the server

See [Reverse proxy](Admin-proxy-and-rate-limiting#the-android-app) for what a proxy must allow, and [record 0010](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0010-android-shell-and-native-bridge.md) for how the shell works.

## Checking a new build

Before a build with a new toolchain (Capacitor, the Android Gradle Plugin, Gradle, the SDK levels) is merged, the owner installs its debug APK on a real phone and checks, in this order:

1. First run: enter the server address, **Continue** shows the server's version, **Open qinqin** opens it.
2. Sign in.
3. A study session: a few cards, then the summary.
4. A reminder fires at its time, and again after the phone restarted (turn one on for a few minutes ahead, then restart).
5. Tapping the notification opens the app.
6. Sharing text from another app into qinqin.
7. Saving a file (an export) and opening it again.
8. The back gesture: back inside the app, and out of it from the first page.
9. Light and dark: the page and the system bars follow the theme.
10. The home-screen widget: place it, study a few cards, go home: the counts changed; after midnight it says **Open to update**; its buttons and the icon's shortcuts open Study and Search.
11. App updates (on a release build, from the previous release): the notice names the new release, **Allow** opens Android's setting the first time, **Update** downloads it and Android's install screen appears; with **Check for app updates** off, no request goes to GitHub.

The emulator workflow (`android-emulator.yml`) covers the offline start, a study session, the offline dictionary path, the widget's counts before and after a session (through the app; its picture on the launcher is a best-effort screenshot) and the app's update against a fake GitHub (the notice, the refused wrong checksum and wrong key, Android's install screen, the switch off sending nothing); this list is what only a phone shows. Building from source: [Development](Development#android-app).
