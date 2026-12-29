# FAQ

**Is there a cloud version?** No. qinqin is self-hosted: you or someone you trust runs the server.

**Which languages can I study?** Chinese (simplified or traditional), Japanese, Korean, German, Russian, European Portuguese, Spanish (of Spain), Italian, French, Lithuanian, Malay and British English, each with dictionaries, grammar lessons, a course, ready-made decks and Starter words; any other language can have a workspace with your own decks and texts. What each one has is in [Workspaces and languages](Workspaces-and-languages#what-each-language-has). An administrator installs a language's dictionaries under Server admin → Packs ([Data packs on the server](Admin-data-packs)).

**Who can see my data?** The server's administrator can read the database file and take server backups, which contain password hashes and secrets sealed with the server secret. Other users cannot see your data: your edits, sentences, books, highlights and journal are private to your account.

**What leaves the server?** Nothing by itself. AI text, photos and speaking takes leave only when you press an AI button (or switch the AI voice on), to the provider you made active, or to the provider your administrator chose when your AI comes from the server. Reader imports contact Aozora Bunko or Gutenberg when you ask. Email goes through the server's own SMTP settings.

**Do I need an AI key?** No. Only the AI features need one: the journal's review, topic ideas, conversation partner and AI photo reading, translation practice, comprehension questions and Explain this sentence in the Reader, AI example sentences, the AI voice and **Check if it was understood** after a speaking take. Everything else works without one, and offline photo reading (Tesseract) needs no key either. Until you have a key, the AI buttons, panels and drills are not shown at all (no hint points to them); Settings → AI, where you add one, is always there. You can bring your own key, or your administrator may provide AI for your group with the server's key and a monthly budget ([AI from your server](Journal-and-AI#ai-from-your-server)); the server owner decides which providers are allowed ([AI providers and offline OCR](Admin-AI-and-OCR)). AI features have not yet been tested with real keys by the project owner.

**Why can I not register?** The default registration mode is closed. Ask an administrator for an account or an invite link. On a server where sign-ups need approval, yours waits until an administrator approves it ("Waiting for approval").

**Can I use qinqin offline?** Partly: install it as an app over HTTPS and your decks and today's queue work offline. See [Install as an app and study offline](Install-and-offline).

**Is there an Android app?** Yes: the web app in a native shell that opens your own server. Its APK comes with each release on GitHub, for sideloading; it is not in the Play Store or F-Droid yet ([The Android app](Android)). It also studies offline on a plain-http server on your own network.

**Does a vacation hurt my streak?** No. Vacation days neither extend nor break it, and no reviews pile up ([Decks, limits and vacation](Flashcards-decks-limits-vacation)).

**Why does my "today" look wrong?** Set your time zone in Settings → Daily study.

**Can I move to another server?** Yes: download your data and restore it there ([Your data](Your-data)); administrators can move the whole server with a backup and the same `QINQIN_SECRET` ([Backup, recovery and the command line](Admin-backup-and-recovery)).

**A word is missing from the dictionary.** Dictionaries are packs. An administrator can install more; local-only packs are possible ([Data packs on the server](Admin-data-packs), [Data and licences](Data-and-licences)). Words missing when restoring a backup are reported and can be restored later.

**Are the HSK lists licensed?** They are included with attribution at the owner's decision; the legal status has not been verified ([Data and licences](Data-and-licences)).

**Can I downgrade?** No. Migrations are one-way. Keep a backup from before each upgrade ([Upgrading](Admin-upgrading)).

**Which version should I run?** Pin a release tag such as `ghcr.io/elaktrato/qinqin:v0.15.0`; every release has notes on the repository's Releases page ([Deploying](Admin-deploying#release-images-and-versions)).

**Can I translate the interface?** Yes: the interface speaks English, German, Spanish, French, Italian, European Portuguese, Russian, Croatian, Japanese, Korean, Lithuanian, Malay, Simplified Chinese and Traditional Chinese, and a new language is one catalogue folder ([Translating qinqin](Translating-qinqin)). The Simplified Chinese texts were translated and reviewed by AI agents acting as native teachers; no person has reviewed them yet, so corrections are welcome.

**Which interface language do I get?** Your browser's or phone's language when qinqin has it (a browser set to mainland Chinese gets Simplified Chinese), else English. Choose another in Settings → Profile and sign-in (**Interface language**), or per workspace in Settings → Workspaces.

**Where do I report a bug?** On the repository's [issue tracker](https://github.com/Elaktrato/qinqin/issues).
