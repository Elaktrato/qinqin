# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

- **Behind a reverse proxy, set `QINQIN_TRUSTED_PROXIES`** (#330 review): `docker-compose.yml` now trusts no
  forwarded header unless you set it, because Docker's userland proxy can make any client arrive from a private
  address and forge `X-Forwarded-For`. Set `private` for Caddy, Traefik or nginx on the Docker network or the host
  (and publish the port on loopback, `QINQIN_PORT=127.0.0.1:8080`, or not at all), or your proxy's address; otherwise
  everyone behind the proxy shares one sign-in limit. The server logs a hint when it ignores a forwarded header
  from a private address ([Trusted proxies](../wiki/Admin-proxy-and-rate-limiting.md#trusted-proxies-and-client-addresses)).

- **New passwords follow a password policy** (#316): at least 12 characters with a number, an uppercase and a
  lowercase letter and a special character, not the username and, when a list is installed, not a common password. Existing passwords keep
  working; an administrator can require new ones (Settings → Admin → Security). `QINQIN_BOOTSTRAP_PASSWORD`,
  `qinqin adduser` and `qinqin recover` follow it too. Migration 080 adds the two policy settings.

- Sessions now end 365 days after sign-in (#325): anyone who signed in more than a year ago signs in again once after
  the upgrade. Migration 076 changes the address index only (every stored address is kept).
- The server now creates its files for its own user only, and at start removes group and other access from the data
  directory, the database and `backups/` (#328). A host user other than root who read the data directory directly
  needs root (or a group ACL) from now on.

- The two reading fonts (Atkinson Hyperlegible and OpenDyslexic, about 540 KB) ship as font packs in the image;
  `qinqin serve` installs them at start when they are not installed yet (an administrator's uninstall is kept), so no
  re-seed is needed (#234).
- Migration 072 adds the update log (#153, #155) and **switches the release check off** unless an administrator had
  switched it on themselves: tick Settings → Admin → Updates → **Check for new releases** again if you want it. Fresh
  instances start with it off. The compose file now passes `QINQIN_IMAGE` into the container; redeploy with the new
  `docker-compose.yml` so the Updates page knows your tag.
- Uploads now have deadlines (#324): an upload that sends nothing for 60 s, or runs past 2 to 30 minutes depending on
  its kind, is stopped with 408 `upload_timeout`. Install very large packs over a slow link with `qinqin seed`
  ([Upload limits](../wiki/Admin-upload-limits.md)).
- Migration 065 adds the search index of the learners' own texts (#308). The first start after the upgrade indexes
  every journal entry, library book, note and own sentence in the background; the database grows by about three to
  five times the indexed text.

## New

- **Friends** (#236, `/friends`, Settings → Account): ask people from your groups or by exact user name or email
  (the form never says whether an account exists), choose what friends see (streak, today's goal, this week's
  numbers, the current course section; all off), send "Keep going!" or "Study together?" nudges (muted per friend,
  20 a day) and take on a shared goal for the week. The administrator switches it off with the new **Friends**
  permission's default; **Contact other members** (`directContact`) turns on #329's contact rule. Migration 092.
- **Group challenges** (#334, `/challenges`, Settings → Account): time-limited goals for a group. Group admins make
  them (and members, if a group admin allows it); everyone who joins sets their own target in one of their own
  workspaces (reviews, minutes read, course lessons, grammar points, journal entries, days in a row, a course unit or
  a level). Participants and group admins see progress numbers only; an optional shared total and an optional
  ranking of comparable targets; in-app notices when a target is met and near the end. Gated by the **Friends and
  challenges** permission (`social`). Migration 101, contract 115.
- **Journal sharing** (#59, `/shared-journal`, the journal editor's **Share this entry**): share an entry with
  friends and groups; readers comment and suggest corrections marked like the AI review's, and the author accepts,
  dismisses or replies to each (accepting never edits the entry). Photos are never shared. New activity shows in the
  app and, for the first unseen notice, by push or email through the reminder channels. The new **Journal sharing**
  permission (`shareJournal`) switches it off per group or by default. Migration 094.
- **Shared library** (#322, the library's **Share** and **Shared with you**): share a book or text with your groups;
  members read it through their own copy with every reader feature, their progress, bookmarks and highlights private,
  and the text is stored once under the sharer's quota. Group highlights are off by default: the sharer allows them
  per group and each reader chooses to show their own. The share panel says the sharer is responsible for the right
  to share; group admins remove a book from their group, and shared books can be reported. The new **Shared
  library** permission (`shareTexts`) switches it off per group or by default. Migration 095.
- **Shared mnemonics** (#332, the entry page under **Your note**): share a mnemonic or note on an entry with one of
  your groups or everyone on the server, named or anonymously (the author is never shown to other learners or group
  admins; server administrators see it on a report); upvote with visible counts, copy one into your own note (it links
  back), edit and withdraw your own; the interface language's mnemonics come first; kept offline with the entry. The
  new **Shared mnemonics** permission (`shareNotes`) switches it off per group or by default. Migration 096.
- **Dictionary corrections** (#333, the entry page's **Suggest a correction**, `/corrections`, Settings → Admin →
  Corrections, a group's page): suggest a correction of a reading, a meaning, a part of speech, a measure word or an
  example for the server or one of your groups, with a reason and a source; server administrators or the group's
  admins approve (also edited), reject or revert it with a note. Approved corrections form a layer over the
  dictionaries in the entry, lookup and entry-bases answers, labelled on the page and reportable; a dictionary update that
  changes the corrected value flags the correction for review instead of losing it. Corrections of share-alike
  dictionaries keep their licence, others are CC BY 4.0; the approved ones export as a file for upstream. Migration 097.
- **Maintenance mode** (#340, Settings → Admin → Maintenance, `qinqin maintenance on|off|status`,
  `QINQIN_MAINTENANCE`): a read-only state with a message for everyone before an update or a restore. Reading and
  studying go on (reviews wait on the device and are sent afterwards), administrators sign in and do the maintenance
  work (updates, backups, repairs); every other change answers 503 `maintenance`. Migration 084.
- **Password policy and incident tools** (#316, Settings → Admin → Security): the sign-up, reset and change forms tick
  each password rule as it is met; the administrator raises the minimum length and may set a maximum age (off by
  default). **Sign everyone out**, and **Act on selected** in the user list: require new passwords at the next
  sign-in and/or sign people out on every device, with or without their access tokens, with an optional email to
  them. Re-authenticated with password plus second step or a passkey, rate-limited and audited.
- **Groups with group admins** (#313, Settings → Admin → Groups, `/groups`): server administrators make groups (a
  family, a class, a team), add members and name one or more group admins, a role below the administrators. Group
  admins invite people by username (they accept or decline) or with invite links, remove members and can lock leaving
  (for a class); their links create new accounts only when the administrator allows it for the group. Members see the
  group and its group admins, never the member list; group admins never see anyone's study data. Every change is in
  the audit log; deleting an account ends its memberships; a personal backup lists your groups for information.
  Groups are the base for the permissions, defaults and classes that follow.
- **Inactive accounts** (#341, Settings → Admin → Inactive accounts): an administrator can have accounts that are not
  used for a long time warned by email, then disabled and/or deleted with all their data. Off by default; suggested: a
  warning at 11 months, deletion at 12. A preview shows who would be affected before it can be switched on; every
  step waits for the date the warning named; accounts that cannot be warned are only disabled, never deleted;
  administrators, group admins and exempt accounts are never touched. Migration 088 starts keeping each account's last
  activity (taken at the upgrade from sessions, tokens and synced rows).

- **Registration with approval** (#321, Settings → Admin → Security and → Sign-ups): a fourth registration mode in
  which anyone may ask for an account and an administrator approves or denies it, optionally into groups and with a
  message sent by email. Until then no account exists (sign-in says the sign-up waits); a sign-up nobody decides is
  deleted after 30 days. Administrators see the count on the Sign-ups tab and get at most one email an hour. Spam
  protection without a CAPTCHA: a hidden field, 3 sign-ups an hour per address, 30 in all, 200 waiting at most.
  **Every invite link now expires within 90 days**; links that never expired get 30 days from the upgrade.

- **Announcements** (#320, Settings → Admin → Announcements, a group's page, the account menu's Announcements):
  administrators announce to everyone or to groups, group admins to their own group; a dismissible banner at the top
  of the app (important ones also on the sign-in page when they go to everyone), a start and end, optional
  translations and, with a mail server, one email per confirmed address. Migration 085 adds the tables.
- **Safety for the social features** (#329, Settings → Privacy, Settings → Admin → Reports, a group's page): block
  a person you can see (both ways, silently; lifted in Settings → Privacy → Blocked people), report a person (later
  also shared content) with a reason and a note; server administrators see every report with the reporter, a group's
  admins the group's reports without the reporter and never one about themselves; dismiss, hide content, warn (a
  banner the person sees once, never naming the reporter) or disable the account, all in the audit log. Daily
  limits per person for reports and the coming social actions. Every later social feature must pass the new
  interaction check (`docs/contracts/safety/`). Migration 089 adds the tables.
- **Permissions per group** (#319, Settings → Admin → Groups): per group, allow or deny uploading your own books and
  texts, AI features with your own key, changing the interface language and changing the theme (the reading and
  accessibility settings always stay free), with server defaults for everyone else. In several groups, any group's
  allow is enough unless another group denies; group admins can only turn things off for their group. The server
  enforces every permission (`403 permission_denied`); the app hides what is not allowed and says why. Every change
  is audited.
- **Shared decks** (#142, Flashcards → Shared decks, contract 112): share one of your decks with everyone on the
  server or one of your groups, as a word list with a licence (CC BY 4.0, CC BY-SA 4.0 or CC0); browse, preview and
  import what others shared. Updates merge by card: your own changes stay, words the author removed are tagged
  `removed-by-author`, nothing is deleted; words no dictionary here has are skipped and listed. Decks also download
  as a file that another qinqin server can import. Publishing is the new group permission **Share decks**; an
  administrator can require approval (off by default). Blocks and reports apply. Migration 098.
- **Classes and assignments** (#187, contract 114): a class is a group and its group admins are the teachers. They
  assign shared decks, texts shared with the group, grammar lessons and course units, with an optional note and due
  date, and see only whether each student is done (never scores, answers or study history). Students find them on
  the group page and under **Assigned to me** (account menu); grammar lessons and course units count as done by
  themselves, decks and texts are marked done. Migration 100.
- **Group activity feed** (#335, contract 116): a group's page shows the milestones its members chose to share with
  it in the last 30 days: streaks of 7 days and more, course units, sections and courses finished, levels completed
  and decks published, never study history or counts. Everything is off until you switch each kind on and share with
  a group (under **Your sharing** on the group page, with a preview of exactly what the group sees). One reaction
  (👏), no comments; report and block apply. The new group permission **Activity feed** (`shareActivity`) turns it
  off. Migration 102.
- **Ratings and comments on shared decks** (#336, contract 113): after importing a shared deck you can rate it (1 to
  5 stars, one rating each) and comment on it; its author replies. Decks show their average, number of ratings and
  importers, and the list sorts by newest, best rated or most imported. Report and block apply; moderators can hide a
  comment. Migration 099.
- **Server dashboard** (#338, Settings → Admin → Dashboard, first in the list): totals for the whole server on one
  page, each linking to its section: accounts and how many studied in the last 7 and 30 days, a chart of people who
  studied, reviews, new accounts and journal entries per day over 30 or 90 days, storage, health check results,
  maintenance mode, the inactive account rules, waiting emails, the last off-site backup and update, failures since
  the server started (the same counters as `/metrics`), open reports, waiting sign-ups and the audit log per action.
  Nothing on it names a person.
- **User overview** (#315, Settings → Admin → Overview): per person, numbers only: days since they last studied,
  reviews in the last 7 and 30 days, storage used, groups, account state and sign-in state (second factors, live
  sessions, last sign-in, access tokens and their expiry); filter, sort, a 30-day chart per person and a CSV export.
  Group admins see their active members' activity numbers on the group page, which members are told when they join.
  Never decks, cards, journal, notes, books or study history (contract 100).
- **Defaults for new accounts and members** (#314, Settings → Admin → Groups, a group's page): the server and each
  group set what a new account or member starts with: interface language, theme and appearance, feature switches,
  workspaces with decks (the Starter deck, level decks), study settings and a daily goal. A default never overwrites
  a choice someone made; the order is the person's own choice, the groups in the order joined, the server, the app.
  "Apply to existing members" fills in what nobody chose and adds decks, after showing how many people it changes;
  it is audited.
- **Secrets at rest** (#328): a new page lists where every secret lives and how it is protected
  ([Secrets at rest](../wiki/Admin-secrets.md)). `qinqin secret status` counts the values sealed with
  `QINQIN_SECRET`, `qinqin secret rotate` re-seals all of them under a new secret in one transaction (a wrong old
  secret changes nothing) and `qinqin secret forget-unreadable` clears values no secret opens, for example after
  restoring a backup made under another secret, which `serve` now reports at start. Personal access tokens expire
  after 90 days unless their creator picks another lifetime; `QINQIN_TOKEN_DAYS` and `QINQIN_TOKEN_MAX_DAYS` change
  the default and lower the longest, and the token list warns a week before a token expires (contract 89).

- **Scheduled off-site backups** (#233, Settings → Admin → Backup): the whole server is backed up daily or weekly at a
  set time to S3-compatible storage (AWS, Backblaze B2, MinIO, Hetzner…), a WebDAV folder (Nextcloud, ownCloud) or a
  directory on the server (`QINQIN_BACKUP_LOCAL_DIR`), keeping the newest 7 by default. Every backup is encrypted with
  age before it leaves, to a key only the administrator's passphrase opens: the server never stores the passphrase.
  Status, recent runs, **Back up now**, a **restore test** that checks the newest backup end to end without touching
  live data, a mail to the administrators when a scheduled backup fails, and `qinqin backup-decrypt` to restore on any
  machine (contract 80, migration 071).
- **Prometheus metrics** (#158), off by default: `QINQIN_METRICS_ADDR` opens a separate listener (never the app's
  port) that serves `/metrics` with request rates, latency and errors by route pattern, requests in flight, sync
  rounds, sign-in failures and throttles, pack imports, server backups, the mail queue, AI calls, release checks, the
  database and WAL size and the Go runtime. Any address but loopback needs a bearer token
  (`QINQIN_METRICS_TOKEN` or `_FILE`). No personal data in any label. Scrape config, a compose override and Grafana
  queries: [Metrics](../wiki/Admin-metrics.md). New Go dependency `prometheus/client_golang` (Apache-2.0).
- **Reading settings** (Settings → Appearance → Reading, #234): interface text size (up to 150 %) and study text size
  (up to 200 %) set separately, line, letter and word spacing (letter and word spacing for Latin text only), a font for
  Latin text (**Atkinson Hyperlegible** or **OpenDyslexic**, both SIL OFL, bundled unmodified), high-contrast light and
  dark themes at 7:1 that follow the device's contrast setting, and a **reading ruler** in the reader that marks the line
  you are reading (also in vertical text). Per account, with a live preview (contract 78).
- **Apply an update from Settings** (#153, #155): Settings → Admin → Updates can install a new release through a
  deployment provider that you set in the server's environment (off by default; qinqin never gets the Docker socket):
  a Portainer stack webhook, a Watchtower sidecar or a host agent (a systemd path unit, `deploy/host-agent/`). It asks
  for a confirmation, your password (and code), and a server backup from the last hour (or an explicit skip), waits
  up to 10 minutes for the new version, logs every attempt, shows the way back when it fails, and offers **Run seed**
  for bundled packs the new image changed. Without a provider the page shows the exact manual steps. New admin routes
  under `/api/admin/update/` (contract 79).
- **More from OpenJLPT** (#373): Japanese words get up to two example sentences each from OpenJLPT's Tatoeba
  picks (13,714, pack `ja-sentences-openjlpt`), with their Tatoeba id and, where OpenJLPT gives one, a furigana
  reading; they feed the sentence, cloze and Read the sentence cards. Japanese cards and the reader popup show
  Waller's short meaning first (pack `ja-glosses-openjlpt`) with the full JMdict meanings behind "more"; the entry
  page keeps JMdict in full, and hiding the dictionary in a workspace brings the full popup back. The Grammar list
  filters by topic (OpenJLPT's tags, shared with qinqin's own lessons through the same point) and a lesson shows its
  topics (contract 81). Run `qinqin seed` to install the new packs on an existing server.
- **Sign-in services and linked accounts** (#337): an administrator adds OpenID Connect services (Keycloak,
  Authentik, Authelia, Google, Microsoft) in Settings → Admin → Sign-in; people sign in with **Continue with …**,
  link and unlink them in Settings → Account → Linked accounts, and new accounts can come through a service where the
  registration mode and the service allow it. Linking needs your password; an email address never links an account
  by itself. Needs `QINQIN_PUBLIC_URL` (HTTPS); a service on your LAN needs `QINQIN_OIDC_ALLOW_PRIVATE=1`. Not yet in
  the Android app.
- **Passkeys** (#156): add passkeys in Settings → Account and sign in with your fingerprint, face or device PIN, with no
  password; a passkey is also the second step after a password and can confirm sensitive changes (access tokens,
  removing passkeys, deleting the account). Bound to the server's public address: set `QINQIN_PUBLIC_URL` (new) or the
  public address in Admin → Email, HTTPS with a domain name. An administrator's two-step reset removes them. Not yet in
  the Android app. Migration 073, contract 85.

- **Watch out on grammar lessons** (#375): a grammar lesson lists your own journal corrections on that point — what
  you wrote, the correction and a link to the entry — when a reviewed entry has a grammar mistake that adds the
  lesson's form. Only your own, computed from your current reviews (nothing new is stored); conservative by design.
  New route `GET /api/journal/watch-out/{pack}/{lesson}` (contract 86).

- **Japanese vertical text (縦書き)** (#150): a Japanese book can be read top to bottom, right to left, as one column
  that scrolls sideways; Display → **Writing direction**, remembered per book. An epub that declares vertical opens
  that way. Up to two digits stand upright (縦中横); lookup, ruby, highlights, bookmarks, the reading position and read
  aloud work as before. Chinese books are unchanged (contract 72).

- **Character origins** (#230): the entry page of a hanzi or kanji, and a course lesson's character card, show how
  the character's shape came about — its kind (pictogram, phono-semantic compound, …), its parts with their roles
  (meaning, sound) linked to their own entries, and Wiktionary's explanation, credited and linked (CC BY-SA 4.0); a
  simplified character without its own origin shows its traditional form's. New pack type `origins` (uploadable),
  routes `GET /api/entries/{id}/origin` and `GET /api/origin-packs` (contract 75). The data pack is generated from
  Wiktionary on a maintainer's machine; until it is installed nothing is shown.

- **Vertical Japanese in the journal's photo import** (#152): in a Japanese workspace, tick **Vertical Japanese**
  before **Read offline** to read a page written top to bottom with Tesseract's `jpn_vert` model, which the image now
  ships (3 MB, Apache-2.0, fetched and checksum-checked at build time). `POST /api/journal/transcribe` takes
  `layout: "vertical"`; the capabilities answer gains `ocr.verticalReady`.
- **Wiktionary converter** (#202, maintainers): `server/tools/wiktionary` turns kaikki.org extracts of English
  Wiktionary into packs: the character origins for #230 (`han-origins-wiktionary`, CC BY-SA 4.0, generated once the
  owner pins the Chinese extract) and, for local use, a dictionary from any language. The origin record is contract 71.

  owner pins the Chinese extract) and, for local use, a dictionary from any language. The origin record is contract 74.
- **A toolbar panel for the browser add-on** (#372): click the add-on's button for the lookup workspace, a big
  **Look up words** On/Off switch for every page (remembered after a restart; the button is dimmed while off), the
  trigger key, and Settings, Search (on your server, in a new tab) and Help. It says when the add-on is not set up.
  The add-on's pages now use the browser's language (English, German, Japanese). Contract 77 (`addon/`).
- **Find a character by drawing it** (#70): Search → Draw a character, in any stroke order; results follow every stroke
  and open the entry. Dictation cards can be answered by hand (**Write by hand**). New public route
  `GET /api/stroke-shapes?language=` (contract 68).
- **Translation exercises** (Practice → Translation, Chinese and Japanese workspaces, #307): pick a sentence (a Tatoeba
  example sentence of a word in your cards, credited; a line of a course unit you started; or a sentence your own AI
  writes at a level, marked as AI), translate it into the language you study, and your AI (your own key, Settings → AI)
  marks mistakes and suggestions in the journal's style, explains them in your explanation language and gives model
  translations; ask follow-up questions about each correction. Every exercise counts like a drill answer (heatmap,
  goals, XP, streak); a mistake puts the sentence into the mistake notebook and the **Translation** drill brings it
  back, self-graded against the model translations. Only the sentence, its original and your translation are sent.
- **Health checks** (#309): `qinqin doctor` on the server and Settings → Admin → Health check the database (integrity,
  dangling rows, migrations, the write-ahead log), the packs (manifests, licence files, audio and font files, leftover
  rows), the download packages (current and intact), the search index, the settings (`QINQIN_SECRET` able to decrypt
  what is stored, email, web push, the public URL and the reverse proxy headers), the disk, the last server backup and
  the bundled packs (missing ones, with the `qinqin seed` hint, and their pinned checksums). Each finding has a level,
  one line and its fix; `--fix` and the page's buttons apply the safe repairs (checkpoint, rebuild download packages,
  rebuild the search index), never deleting user data. `--json` for scripts; exit code 1 on a problem. New admin
  routes `GET /api/admin/health`, `POST /api/admin/health/repair` (contract 87).
- **Storage overview** (#310): Settings → Admin → Storage shows where the disk space goes: the total and free space,
  each category (database, packs, imported dictionaries, download packages, books and texts, journal photos, profile
  pictures, AI audio, backups before a restore, cache, temporary files), the database by table group, each person and
  each pack, the largest items and files of deleted accounts. Sizes and counts only, never a file's content or name.
  Measured on request in the background and kept for 10 minutes. Actions: clear one person's AI audio, remove older
  pre-restore copies (each person's newest stays). New admin routes under `/api/admin/storage` (contract 73).
- **Storage quotas, files and cleanup** (#317): administrators can set storage quotas (off by default) for the
  server, a group or a person, in total or for books and texts, journal photos and profile pictures; an upload over a
  quota is refused with `quota_exceeded` (413) and nothing is ever deleted by a quota. Settings → Account → Storage
  shows your own usage and a notice near a limit. Settings → Admin → Storage adds a metadata-only file list (kind,
  owner, size, date) and a one-step, audited removal of orphaned files (also `qinqin doctor --remove-orphans`).
- **Dictionaries for everyone, a group or just yourself** (#318): add a Yomitan dictionary for yourself in Settings →
  Data, or for your group on the group page (group admins). Only you, or the group's members, see it in lookups,
  search and on entry pages, labelled; administrators see only its name and size. It counts towards the storage of
  whoever added it, and a group can turn "Add own dictionaries" off (new permission key `importDictionaries`).
  Migration 090, contract 103.
- **Search your own texts** (#308): the search page also finds the query in your journal, books and imported texts,
  notes and own sentences, inside words too, by kana, romaji or pinyin and in every form of a Japanese verb; results
  open at their place (the reader at the paragraph). Contract 70.

- **Your own themes** (#311, contract 90): Settings → Appearance → Make your own theme. Start from any theme, change its
  colours with pickers or hex, see them on a live preview of a card, the reader and its popup, buttons and tags, and
  watch the contrast check: a text colour below 4.5:1 cannot be saved. Your themes stay private to your account (up to
  32), appear under "Your themes" in the theme lists, download as a theme file (import it back) or as a theme pack an
  administrator can install for everyone. Theme files carry colours only; anything else is refused.

## Fixed

- **Deleting a group removes its library shares and journal share targets** (review): they stayed behind as orphan
  rows.
- **The limit of 20 open challenges per group holds under parallel requests** (review): the count and the insert are
  now one statement; before, simultaneous creates could all pass the count.
- **Accepting a friend's shared goal across a week boundary** (review server-2): when one friend's week had already
  started and the other's had not (time zones), answering with the same minutes made a new proposal instead of
  accepting it.
- **Restoring a personal backup keeps what you share** (review server-1): journal shares (with other people's comments
  and corrections), challenge targets, published decks, reminder facts and reactions to milestones now follow the
  restored workspace's new id. Before, the next visit to the shared journal deleted the shares, you dropped out of
  your challenges and re-publishing a deck made a second deck.
- **Shared decks: updates interrupted half-way** (#142): when the server kept a newer version of one of your cards
  (changed on another device a moment before), an update could save the new version of your copy without that
  word, and later updates then treated it as one you had taken out. The update now finishes the missing words.
- **Shared decks: words you took out** (#142, contract 118): a word you had taken out of your copy came back when
  the author dropped it in one version and brought it back in a later one. It now stays out.
- **Shared decks: the `removed-by-author` tag** (#142, contract 118): importing or updating one shared deck could
  take away the tag another shared deck had put on a card both share. Only the deck that tagged a card takes the tag
  away now, and only when no other deck still has it tagged.
- **Phone bottom bar and taps** (#188): a tap on a button right after typing in a field brought the bottom bar back
  while the tap was still being delivered, so in the Android app a button just above the keyboard could miss the
  tap. The bar now comes back only after the tap is over (it still steps aside at once).
- **Shared deck updates and workspaces** (#142): switching workspace while **Update my copy…** was open could write
  that workspace's update into the workspace switched to. The question now closes on a switch, and **Update** plans
  again from the copy's current rows.
- **Hidden romanisation no longer flashes at start**: while the app loads the workspace list (and with it the
  romanisation setting), no pinyin, bopomofo or romaji is shown; a learner who set them to Never saw them for a moment
  on a page that painted first.
- **Groups: accepting an invitation could answer "internal error"** when the person's other requests wrote at the
  same moment (seen once in CI). Every group change now takes the database's write lock first, so it waits for the
  other write instead of failing.
- **Safety contract** (contract 119): `docs/contracts/safety/rules.json` lists `deck` and `deckComment` among the
  kinds a report may name, as the server has accepted since #142 and #336.
- **The Docker image carries the Go dependency licence texts**: `/usr/share/licenses/qinqin-go/` holds the
  `LICENSE`, `NOTICE` and `COPYING` files of every Go module compiled into the server and the Go standard library's
  licence (`LICENSING.md`, "Dependencies"); the image build collects them with `go-licenses` and fails when one is
  missing.
- **Stroke player** (#18): **Play** draws the strokes one by one over the outline (before, the whole character stayed
  drawn and one stroke flickered); **Play** after **Pause** plays every stroke again; the page no longer jumps by
  about 37 px when the stroke data arrives; the progress line is empty while **Loop** runs. Checked in a real browser
  in light and dark at 360 px (`e2e/tests/stroke-player.spec.ts`).
- **Host update agent** (#330 review infra-1): the agent, which runs as root on the host, no longer follows links the
  container leaves in the shared updates directory: it moves the request into its own root-only directory before
  reading it, refuses anything but a plain file and replaces `status.json` instead of writing through it. Before, a
  compromised container could make it drop a file into any host directory or overwrite a host file. Reinstall
  `qinqin-update.sh` from this release.
- **Catalogue imports** (#330 review infra-2): the Aozora and Gutenberg client now refuses the same addresses as every
  other outbound request (cloud metadata, carrier-grade NAT, NAT64 and 6to4 forms of loopback and link-local), not
  only private and loopback ones.
- **Lookup add-on and plain http** (#330 review webclient-1): the add-on takes an `http://` server only on your own
  network (as the Android app does) and says why on its options page; it sends its access token with every request,
  which plain http to a public server would expose. A saved public `http://` address is dropped: enter the server's
  `https://` address again.
- **Shared decks and the contact rule** (#330 review authz-2): the shared-deck list and a deck's comments now leave
  out people the contact rule keeps apart (for example two members of a class with direct contact switched off),
  not only blocked people; opening such a deck already answered "not found".
- **Challenges and the contact rule** (#330 review authz-2, contract 124): a challenge's page leaves out the
  participants a group's rules keep you from contacting (not named, not ranked, not in the total you see).
- **Catalogue imports and storage quotas** (#330 review uploads-1): a book imported from Aozora or Gutenberg now
  counts towards the books quota like an uploaded one; over the quota the import is refused before anything is
  downloaded.
- **Personal and group dictionaries and storage quotas** (#330 review uploads-3): such a dictionary now counts what
  it unpacks to, not the size of its zip (a small zip could fill the database far past the quota), and may unpack to
  at most 256 MiB. Dictionaries added before the upgrade keep the size they were counted with. An epub counts the
  chapters it stores when they are larger than the file.

## Security

- **Administrator re-authentication** (#330 review accounts-1, contract 120): administrators whose second step is a
  passkey now give a recovery code with the password (or confirm with the passkey) for every re-authenticated admin
  action, as the bulk actions already asked; every such action offers **Confirm with a passkey instead**.
- **Passkey sign-in under load** (#330 review accounts-2): anonymous passkey sign-in options and provider sign-ins
  can no longer fill the server's in-memory stores and lock everyone out of passkeys (separate, per-client capped
  pools; IPv6 clients counted per /56 there).
- **Provider sign-in and existing addresses** (#330 review accounts): a provider sign-in tells that an address has
  an account only where it could otherwise make one.
- **Changing your address with a passkey account** (#330 review accounts): it asks for your second step (a recovery
  code or the passkey) as an account with an authenticator does.
- **Restoring a backup and storage quotas** (#330 review uploads-2, contract 126): a restore checks the backup's
  books against your books quota (your current books, which it replaces, not counted) and stops before anything
  changes when they do not fit. A book file in a backup must be a list of chapters within the limits of an epub
  import; a hand-edited archive with anything else is refused when it is checked.
- **Restoring a backup follows your group's permissions** (#330 review authz-1, contract 125): without the
  permission to change the interface language or the theme, or to upload books and texts, a personal restore keeps
  the current language, own themes and theme choice and leaves the backup's books out, and says so when it is done.
  Before, a restore set them anyway, also from an edited archive.
- **Moderation scopes** (#330 review authz-3, migration 103, contract 121): a hide belongs to whoever made it. A
  group admin's **Show again** lifts only their own group's hide; before, it lifted any hide of the item, including
  one the server's administrators made, for every group the item is shared with. Hides made before the upgrade from
  a group's queue stay that group's; every other one becomes the server's.
- **Security policy, threat model and hardening guide** (#330): `SECURITY.md` says how to report a vulnerability
  privately (GitHub's **Report a vulnerability**), which versions get fixes (the latest release line) and what to
  expect; `docs/security/threat-model.md` names the assets, actors, trust boundaries and existing controls; the wiki
  page [Hardening a server](../wiki/Admin-hardening.md) is a checklist for self-hosters.
- **A content security policy** (#326, contract 99): the web app runs only its own scripts and styles, talks only to
  its own server, cannot be framed and uses Trusted Types; the API's answers allow nothing. Every response also
  carries `nosniff`, `no-referrer`, COOP and CORP `same-origin` and a narrow `Permissions-Policy`, and
  `Strict-Transport-Security` when `QINQIN_PUBLIC_URL` is an https address. Violations are reported to the server log
  (`csp: …`). **Remove any `Content-Security-Policy` your reverse proxy adds** for qinqin.
- **Accounts and sessions review** (#325, contract 82): trying addresses on the registration form or in Settings no
  longer tells anyone whether an address has an account: an address belongs to the account that confirms it with the
  mailed code (migration 076), and only then is a conflict shown. Creating an access token asks for the authenticator
  code too; a session ends a year after sign-in; changing the password, a reset or signing out everywhere also ends a
  sign-in that was waiting for its second step; new recovery codes are written to the audit log.

- **The permission table** (#323, contract 77): every API route now declares whose data it reaches (server data,
  your own, one of your objects by id, one of your workspaces, a single-use ticket, shared, admin), next to who may
  call it and the access token rule. `docs/contracts/auth/permissions.json` lists them all and the wiki's API routes
  page has an Owner column. A test signs in as a second user with real objects and checks that every route that
  names an object or a workspace answers 404 to anyone else (sessions, access tokens and administrators alike), that
  no answer carries the other user's data, and that a personal backup holds only its owner's data.
- `POST /api/events/batch` no longer confirms that another account's event id exists (it answered `duplicates: 1`).
- One upload intake for every upload (#324): sizes stopped while the file arrives, the type judged by the content,
  every zip checked for bombs, unsafe names, duplicates and links before a file in it is read, file names kept only
  for display; every parser has a fuzz test.
- **The supply chain is checked** (#327): a `security` workflow runs `govulncheck`, `npm audit` (with registry
  signatures), a licence check of every dependency and a Trivy scan of the image on every pull request and daily;
  the release image is scanned before it is pushed and ships with an SPDX and a CycloneDX SBOM and BuildKit
  provenance; actions are pinned to commits and base images to digests; Dependabot proposes updates weekly. The
  build now uses Go 1.26.11 (`toolchain` line): 1.26.0's standard library had 33 vulnerabilities reachable from
  qinqin's code (TLS, X.509, HTTP); OpenTelemetry (pulled in by the AI client) moves to 1.47.0.
