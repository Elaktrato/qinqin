# Accounts, registration and invites

All of this lives in **Settings → Server admin** (`/settings?tab=admin`), which only administrators see. Its home groups the sections in three rows: **People** (Accounts, Who needs help, Roles, Groups, Sign-up, which also holds the invites), **Server** (Security, Sign-in providers, Packs, Languages, AI, Natural voice, Email, Backups, Updates, Health check) and **Content** (Defaults, Storage, Moderation, Announcements, Inactive accounts, Branding and legal pages). Each has its own address (`/settings?tab=admin&section=users` for Accounts, and so on).

## The first administrator

Nobody becomes administrator by registering. On the first start the server creates the administrator `admin` (or the name in `QINQIN_BOOTSTRAP_ADMIN`) before it opens the port and prints a one-time password in its log; that admin must choose a new password at the first sign-in ([Deploying](Admin-deploying#the-bootstrap-administrator)). With `QINQIN_BOOTSTRAP_ADMIN=off` you create the admin with `qinqin adduser --admin --username <name>` in the container; until a user exists, registration is closed whatever the mode. The default mode `closed` refuses everyone but an administrator.

## Registration and email policy (Admin → Sign-up and Admin → Security)

Who may create an account (Server admin → Sign-up and invites → **Who can make an account**):

- `closed` (**Closed**, the default): nobody registers; administrators create accounts.
- `invite` (**By invite**): only people holding an invite link.
- `approval` (**With approval**): anyone may ask for an account, but it exists only once an administrator approves it in **Sign-up** (below). An administrator's invite link skips the approval.
- `open` (**Open**): anyone who reaches the server.

The **email policy** (Server admin → Passwords and two-step → **Email addresses**) decides whether addresses are collected: `off` (the default: nothing personal is asked or shown), `optional`, or `required` (new accounts need one; existing accounts are only asked, never locked out).

Opening registration (closed → invite → with approval → open, any step up) or lowering the email policy asks for your own password again (see "Re-authentication" below); tightening does not.

Account rules the server enforces: usernames are 3 to 32 letters, digits, dots, underscores or hyphens, unique regardless of case and width (`Bob`, `bob` and a fullwidth `Ｂob` are one name; a name mixing Latin with Cyrillic or Greek letters is refused). New passwords follow the password policy: at least 12 characters (an administrator may ask for more) with a number, an uppercase and a lowercase letter and a special character, not the username and, when a list is installed, not a common password (at most 256 characters). Settings → Server admin → Passwords and two-step → Passwords raises the minimum length (12 to 128) and sets an optional maximum age (off by default; a sign-in after it asks for a new password). The policy applies to new passwords; existing ones are checked only when you require new passwords or the maximum age passes. Email domains are stored in their ASCII (punycode) form, so `bücher.de` and `xn--bcher-kva.de` are one address; a part before the `@` with non-ASCII letters is refused.

## Invites (Admin → Sign-up)

**Create invite link** with 1 to 100 uses, an expiry of 1, 7, 30 or 90 days, and an optional note. Every invite expires within 90 days (#321): a forgotten link stops working on its own. Links made before this rule that never expired got 30 days from the upgrade. The link has the form `https://your-server/register#invite=...` and is shown **once**, when created; the server keeps only a hash, and the token sits in the URL fragment, which browsers never send to a server. **Revoke** a link at any time. While registration is `closed` invites are kept but inactive ("Invites do not work while registration is closed"). An expired, used up, revoked or unknown link all get the same answer.

## Sign-ups (Admin → Sign-up)

With registration set to **With approval** (#321), a person who fills in the register form gets a "Waiting for approval" page instead of an account. Until an administrator decides, **no account exists**: the person cannot sign in (signing in with the chosen password only says the sign-up is waiting), no session, access token, reset link or data can exist for them, and their username counts as taken. Nothing is checked or told about the email address they typed (it is stored unconfirmed, as for any new account).

- **The list** shows each waiting sign-up's username, email address (if given), when it was made and when it will be deleted, and the group of a group admin's invite. The tab label shows how many wait, so you see it from any Admin section. When mail is set up, administrators with a confirmed address also get an email that sign-ups wait, at most one an hour, naming nobody.
- **Approve** creates the account with the username, password and address the person chose (the address stays unconfirmed until they confirm it) and can add it to groups; a group admin's invite pre-selects its group. **Deny** deletes what they entered; they can sign up again. Both can send an optional **message** (up to 500 characters) in the decision email, when mail is set up and the person gave an address. The message is sent, never stored.
- **Expiry:** a sign-up nobody decides is deleted after 30 days, without an email.
- **Invites in this mode:** an administrator's invite link makes the account at once; a group admin's link (of a group that allows new accounts) puts the person in the queue with its group pre-selected.
- **Sign-ups through a sign-in service** (#379): with a service that allows new accounts ([Sign-in services](Admin-email-and-security#sign-in-services-openid-connect)), signing up there waits here too, marked **Through** the service. Approving makes an account without a password, linked to the service account, with the groups the service's group rules map to pre-selected. A rule that maps to the administrator role is shown (**Administrator at** the service) but never applied by the approval: promote the account under **Accounts** afterwards if that is meant.
- **Spam protection:** the form has a hidden field that only bots fill (they get the same answer and nothing is stored); at most 3 sign-ups an hour from one address and 30 an hour in all are accepted; at most 200 may wait. There is no CAPTCHA and no third party sees your visitors.
- **Audit log:** approvals (naming the new account), denials and expiries (naming nobody: the person never had an account). The message is never logged.
- **Stored data:** waiting sign-ups are server data: they are in the server backup and in nobody's personal export. Their client address is never stored.

## Who needs help (Admin → Who needs help)

Server admin → **Who needs help** (`/settings?tab=admin&section=overview`, #315) helps you see who is studying and who
might need help. **Only numbers are shown**, never anyone's decks, cards, journal, notes, books, searches or study
history. Per person:

- **Activity:** how many whole days since they last studied ("in the last 24 hours", "3 days ago", "never") and their
  flashcard reviews in the last 7 and 30 days (a changed grade counts once).
- **Account:** email (hidden while the email policy is `off`), administrator, disabled, a password change pending, when
  the account was created, and their groups.
- **Storage:** their total from the last [storage](Admin-storage) measurement (opening the overview starts one when
  it is missing or old).
- **Sign-in state:** which second factors they have (authenticator app, emailed codes, passkeys), live sessions, the
  last sign-in (the start of their newest live session: no history is kept, so it is unknown after signing out
  everywhere), last seen, unexpired access tokens and the soonest expiry.

Filter by name or email, group, "not studied for 7, 14, 30 or 90 days" and "without two-step sign-in"; sort by any
column; **Export as CSV** saves every person matching the filter (the column names are the API's field names, the
same in every language; text a spreadsheet would run as a formula is defused). **Details** shows the last 30 days as
a small chart (in the person's own time zone, by the same rules as their heatmap), their sessions with the device
label, and their access tokens by scope and expiry, never by name. The actions (disable, sign out everywhere, reset
two-step sign-in, require a password change, delete, groups) stay in **Accounts**.

Activity is computed on request and kept for a minute; everything else is read fresh each time. There is no streak:
a streak depends on each person's goals, vacation days and freezes and is worked out in their app.

**Group admins** see an **Activity** section on their group's page (`/groups/<id>`): for each active member (not
invitations still open, not disabled accounts) only the username, role, join date and the same three activity
numbers. Members are told this when they accept an invitation or join with a link. A group admin of one group gets
"not found" for any other group, a plain member "forbidden". API: `GET /api/admin/user-overview`,
`GET /api/admin/user-overview/{id}`, `GET /api/groups/{id}/overview`
([docs/contracts/user-overview](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts/user-overview)).

Above the list, the **group's dashboard** (#382) shows the group's totals for its group admins: members, group admins
and open invitations, how many members studied in the last 7 and 30 days, a chart of active members or reviews per
UTC day (30 or 90 days), open reports about the group's content, dictionary corrections waiting for the group, and the
size of the group's own dictionaries. Totals only, never a member's own number. So that no total shows one person's days, the daily chart ends yesterday, a past day never changes (someone leaving changes nothing), a member counts only from when they joined, the chart starts on the first day by whose end four members had joined, and a day on which fewer than four studied, or only one to three reviewed, is left blank. API: `GET /api/groups/{id}/dashboard`
([docs/contracts/dashboard](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts/dashboard)).

## Groups (Admin → Groups)

Groups bring people on one server together: a family, a class, a book club, a team (#313). A person can be in several groups. Later features build on them: permissions per group, defaults for new members, the [user overview](#who-needs-help-admin--who-needs-help), classes and sharing.

- **Create group** with a name (unique, up to 80 characters) and a description. Each group in the list opens its own page (`/settings?tab=admin&section=groups&id=<id>`): under **Settings** rename it, change the description, **lock leaving** (members cannot leave on their own, for example a class), and allow its group admins' invite links to **create new accounts** (off by default; registration must not be closed). The list flags a group that has **no group admin**.
- **Members**: add any account at once and choose its role, **Member** or **Group admin**; change a role or remove anyone. A group can have several group admins. **Accounts → (an account) → Groups** shows one person's groups and adds or removes them there too.
- **Group admins** (a role below the server administrators) manage their own group on its page (`/groups/<id>`): they invite an existing account by its exact username (the person accepts or declines), remove plain members, lock or unlock leaving, edit the description and make invite links. They cannot rename or delete the group, make other group admins, reach another group, or touch anyone's account, password, two-step sign-in or deletion, and they never see anyone's decks, journal or study history; they see their members' activity as numbers ([below](#who-needs-help-admin--who-needs-help)).
- **Invite links** of a group add their user to it. A group admin's link always expires (1 to 90 days) and works only while they are still a group admin; it creates accounts only when the group allows new accounts. An administrator's link (Admin → Sign-up, an invite with a group) may create accounts in any case. Members join with the link at `/groups#join=...`.
- **Leaving**: members leave a group on its page unless leaving is locked. The last group admin cannot leave; name another one first. **Deleting** a group (typed name and your password) removes its memberships and invite links, never an account or study data. A deleted account's memberships go with it; a group whose last group admin was deleted stays, without one.
- Group admins can also write **announcements** to their group (below).
- Making someone a group admin, allowing new accounts and deleting a group ask for your password again (below). Every change is in the audit log with who made it.

## Announcements (Admin → Announcements)

A message to everyone or to groups (#320): planned maintenance, a new course, a class note. It shows as a banner at the top of the app until each person dismisses it or it ends; the bell (Notifications, `/announcements`) and **Announcements** under Community → Activity list the current and past ones.

- **Write**: a title, a text (plain text; web addresses such as `https://…` become links, nothing else is formatted), the text's language, **Info** or **Important**, a start (empty: now) and an optional end. **Who sees it**: everyone, or chosen groups. The audience is worked out each time someone opens the app: a person who joins a group later sees its announcements, one who leaves no longer does; a person only asked to join sees none.
- **Translations**: optionally the same title and text in other languages; everyone sees the one for their interface language, else the main text.
- **Important announcements to everyone** also show on the sign-in page. Group announcements never do.
- **Email** (needs a [mail server](Admin-email-and-security)): one mail per person, only to confirmed addresses, in their language, after the start; it skips people who already dismissed the banner and is paced by the server's hourly mail limit. The subject names only your site.
- **Group admins** write to their own group on the group's page; such an announcement belongs to the group (any of its group admins edits or deletes it) and cannot be emailed. Here you see them too and can edit or delete them.
- **Delete rules**: deleting a group deletes its own announcements and those that went to that group only (never widening them to everyone). A deleted account's dismissals go; announcements it wrote stay without an author. The server backup holds announcements; a personal backup does not.
- At most 200 server announcements and 50 per group are kept. Every change is in the audit log (by id, never the text).
### Permissions per group

What members of a group may do (#319). The permissions: **Upload books and texts** (your own files, pasted text, subtitles or a web page; books from the built-in sources stay available), **AI features with your own key**, **Change the interface language**, **Change the theme** (light or dark mode, themes and accents; the reading and accessibility settings in Appearance always stay free), **Add own dictionaries**, **Friends and challenges** (#236, #334: friends, sharing study numbers, nudges and [group challenges](Group-challenges); turning the default off switches them off for the whole server, and a person without it is out of reach for others too) and **Contact other members** (off: members reach only their group admins and server administrators, never each other).

**Share decks** (#142) is one more: publishing your own flashcard decks for others ([Shared decks](Flashcards-decks-limits-vacation#shared-decks)). Importing shared decks stays free. The sharing features each have their own permission too: **Journal sharing** (sharing journal entries and reading, commenting on and correcting what others share), **Shared mnemonics** (notes on entries for a group or the whole server), **Shared library** (library books shared with groups) and **Activity feed** (milestones shared with groups). As with Friends and challenges, a person without one is also out of reach for others there.

- **Default permissions** (Admin → Roles): what people may do when no group decides, that is people in no group and groups set to "Server default". Everything is allowed out of the box, as before, except **AI from the server** (`aiServerKey`, [AI provided by the server](Admin-AI-and-OCR#ai-provided-by-the-server)), which you allow for the groups whose AI you pay for.
- **A group's permissions** (the group's page → **Permissions**): per permission **Server default**, **Allow** or **Deny**. A person in several groups gets a permission if any of their groups allows it, **unless one of them denies it**: a deny always wins. Invitations not yet accepted do not count.
- **Group admins can only narrow**: on the group's page they turn a permission off for their group (a deny for its members, themselves included); they can never turn on what you do not give. Their narrowing shows as "Turned off by a group admin" in your view, and **Turn back on** lifts it.
- **Each change is saved at once**: "Saved." says the server stored it (and stays until the next change answers); a change the server refuses is put back, with the reason, so a switch never shows a value that was not stored (#446).
- **Server administrators** are never restricted by a group.
- **The server enforces every permission**: a request for something not allowed answers `403 permission_denied`, whatever the app shows, also for access tokens. The app hides what is not allowed and says why ("Your group's settings …"). Turning off the language or the theme keeps each person's current choice.
- Every change (a default, a group's value, a narrowing, lifting one) is in the audit log with who made it. Deleting a group deletes its permissions; the server backup holds them.

### Defaults for new accounts and members

What a new account, or a new member of a group, starts with (#314): the **interface language**, the **theme and
appearance** (a copy of your own: **Use my current appearance**), **feature switches** (on, off or no default) and
**workspaces** (a language and an optional name) with **decks** (the Starter deck, level decks) and **study
settings** copied from one of your own workspaces of that language (study switches such as hints and romanisation,
daily limits and card kinds, the daily goal).

- **Where:** the server's defaults in Server admin → **Defaults** (**Defaults for new accounts**), a group's on its page in Server admin → Groups (**Defaults for new members**); a group
  admin edits their group's defaults on the group's page.
- **A default never overwrites a choice someone made.** It fills only what a person has not set; once they change
  something it is theirs. Resetting a setting (for example the appearance) counts as a choice too.
- **Order:** a person's own choice, then the groups in the order they joined, then the server's defaults, then the
  app's. A value that came from a lower default (the server's) is replaced when the person joins a group with its
  own default for it.
- **When:** when an account is created (also through a group's invite link, by an administrator or with
  `qinqin adduser`) and when someone joins a group. **Apply to existing members** (or accounts) fills in what
  existing people have not chosen and adds the decks; pick the parts, **Check how many**, then **Apply**. It never
  removes a deck or changes what someone picked; it is in the audit log.
- **Decks** are added by the app the next time the person opens it online (each deck once; deleting it later is
  their choice). A deck whose pack is not installed is skipped.
- **Your own themes are private**: a default never uses one (the built-in theme stands in).
- Turning off **Change the theme** or **Change the interface language** does not lock the default: a member who has
  not chosen gets the group's default and keeps it; one who chose keeps theirs.
- Deleting a group deletes its defaults; the server backup holds them.

## Branding and legal pages (Server admin → Branding)

Your server's own name, logo and accent colour, and its legal pages (#339).

- **Name, colour and logo**: the **Server name** (at most 60 characters) and logo show on the sign-in screens, the name
  also in the browser tab next to qinqin and in mails (without a name, mails name the server by its web address). The
  logo (a JPEG, PNG or WebP of at most 5 MB) is redrawn as a PNG of at most 512 px a side; the colour (`#rrggbb`) draws a band across the top of the sign-in screens. The qinqin name and licences stay on About and Sources.
- **Legal pages**: terms of use, privacy policy and imprint, in Markdown (headings, lists, bold, italics, links, quotes;
  HTML shows as text), one text per language tag such as `en`, `de` or `zh-Hant` (at most 8 languages and 50,000
  characters each). Readers get their own language, else English,
  else the first one written. Each page that has a text is linked from the sign-in screens and the account menu, and
  is open to anyone at `/legal/terms`, `/legal/privacy` and `/legal/imprint`.
- **Accepting the terms** (**Everyone must accept the terms of use**, once the terms of use have a text): new users tick the terms when they sign up; everyone else, you included, is
  asked to accept them straight away: open sessions show the terms screen at their next step, and access tokens stop
  working until their owner accepts. A person who does not accept can still
  download their data and delete their account from that screen. When you change the terms, tick **Publish as a
  new version** to ask everyone again; a fix that changes nothing (a typo) keeps the version. Each acceptance is kept with
  its version and time, goes into the person's backup and is deleted with the account.
- Every change is in the activity log (`branding_changed`, `legal_page_changed`).

## Inactive accounts (Admin → Inactive accounts)

Accounts that are not used for a long time can be warned by email, then disabled and/or deleted with all their data (#341). **Off by default.** The suggested timeline is a warning at 11 months and deletion at 12.

- **Use** is a sign-in or any synced activity (every request the app or a script makes with a session or an access token). Using the account starts the count again, also after a warning.
- **Steps**: the warning always comes first; then disabling, deleting, or both, each after its own number of months (1 to 120, each later than the one before).
- **The warning** is one email to the confirmed address with the date of each next step and a link to the sign-in page. Every step waits for the date the email named, so a person always gets the full notice, also when you switch the policy on late or shorten it. When disabled, a person gets a second email naming the deletion date. Deleting is the normal account deletion (everything the deletion preview lists). Emails count against the server's hourly mail limit; a warning that could not be sent is tried again, and nothing happens until one went out.
- **Without a confirmed address** (or without a mail server, or with email addresses off) nobody can be warned: such accounts are **disabled, never deleted**, and never sooner after you switch the policy on than a warning's notice.
- **Never touched**: administrators (also disabled ones), group admins, accounts you disabled yourself, accounts you mark as exempt, members of groups you choose, and (optional, on by default) accounts with an active access token.
- **Preview first**: the page shows who would be warned, disabled or deleted, and when, before it lets you switch the policy on; switching on asks for your password and second step (or a passkey), like the bulk actions. Mark accounts as exempt from the preview's list.
- A disabled account cannot sign in: re-enable it under Accounts, which starts its count again.
- The policy runs every hour. Every step is in the audit log ("System sent a warning about the unused account", and so on); the email address and the dates are not.

## Accounts (Server admin → Accounts)

Settings → **Server admin** opens the admin home: the server's totals (people, active this week, storage, open
reports; never a name) and every admin section as an icon grid in three groups, People, Server and Content (#367).
**Log** in its head opens the activity log. **Accounts** lists everyone with a search, the filters All, Admins,
Disabled and No two-step, and **Select** for the bulk actions; **New** makes an account; each row opens the
account's page with every action below. Destructive actions open a confirm sheet at the bottom of the screen.

- **New account**: user name, an optional email, a temporary password (**Generate** makes one), the role (Member or Administrator) and the groups to add them to (**Add to groups**), then **Create account**. The page then shows the user name and the temporary password to hand over, with **Copy both**, **Open the account** and **Create another account**. The new user must choose their own password at the first sign-in; their session can do nothing else until then. Creating a server admin asks you to confirm it's you.
- **Make a password reset link**: shown once, valid 24 hours by default (1 to 168), usable once, one live link per user. Using it sets the password, signs the person out of every device and signs them in on that one. **Take back a reset link** cancels a pending one. Pending links also die with every containment action: a password change, a forced change, disabling, signing out everywhere, `qinqin recover`, using a link.
- **Server role** (Member or Admin, under **Role**; confirmed with **Make admin** or **Make member**), **Make them choose a new password**, **Disable account** / **Enable account**, **Sign out everywhere** (ends the user's sessions and revokes their [access tokens](API-Access-tokens)). Disabling deletes the account's sessions; enabling never brings them back. Forcing a password change signs the user out everywhere. **Select** on the list does the same for several accounts at once (**Sign out or new passwords**).
- **Groups**: the account's groups with its role in each; **Add to a group** and **Remove from** a group work here too.
- **Reset two-step sign-in**: for someone who lost their authenticator and recovery codes. The action appears only for another user who has a second step (an authenticator app, emailed codes or passkeys); your own are in Settings → Profile and sign-in. The dialog says what happens: their authenticator app and all its recovery codes are removed, their passkeys are removed, emailed codes are turned off, they are signed out on every device, their personal access tokens are revoked and pending reset links stop working. They then sign in with the password alone, or set up a second step again if the server requires one. Make sure the request really comes from them.
- **Remove profile picture**: for a user who has one (the list shows each picture beside the name). It asks you to confirm it's you and is recorded in the audit log ("removed the profile picture"); the user can upload a new one.
- **Delete account and data**: a preview lists what goes (below); you type the user name to confirm.
- **The last active administrator** cannot be demoted, disabled or deleted ("The last administrator cannot be removed"); the server enforces this even when two administrators act at the same moment.

A disabled account answers `account_disabled` when the right password is given, so the person knows why; a wrong password still gets the usual 401. This tells someone who already holds the password that the account exists and is disabled, which was judged better than a mystery refusal.

### What deleting an account removes

The same list applies when an administrator deletes someone and when people delete themselves (Settings → Profile and sign-in, with their password and username typed). Removed in one step: workspaces, study events, flashcards and decks, journal entries with their reviews, topic ideas and settings, settings rows (notes, lookup history, known words, goals, exam targets, vacations, layouts, appearance), feature switches, edited dictionary entries, sentences the user added, library books with their bookmarks, highlights and files, the search index of their own texts, journal photo drafts and their files, the profile picture and its files, AI keys and selection, AI usage records, time-zone history, sessions, reset links, invites the account created, its group memberships (the groups stay), and its friendships, friend requests, nudges and shared goals (#236).

**Kept**: AI endpoints the account registered as administrator (their creator becomes nobody), installed packs, languages and dictionaries, and the audit log (the name in it becomes `deleted user #<id>`). The last active administrator cannot delete themselves.

### Re-authentication

These actions ask for **your own password again** plus your second step: with an authenticator app a current code from it or an unused recovery code, with a passkey as your second step an unused recovery code. Or press **Confirm with a passkey instead** and use your passkey alone, or **Confirm with** your linked sign-in account (a fresh sign-in there, plus your code unless that provider is trusted for two-step sign-in; #367). Every one of them opens the same confirm sheet, which says that the action is noted in the activity log; the linked-account way is not offered while the form holds a secret you typed (a client secret, a mail password, a backup passphrase) or a dry run:

- making someone an administrator (also by creating them as one);
- removing admin from another administrator;
- disabling any account, requiring a new password (it signs them out), signing an account out everywhere, removing a profile picture, taking someone out of a group (#367: every action that locks someone out, signs them out or removes their data);
- setting or removing anyone's email address in Server admin → Accounts (your own too);
- deleting another user;
- issuing a reset link;
- resetting someone's two-step sign-in;
- saving or removing the email settings;
- a Security change that lowers a protection (turning required two-step sign-in off, allowing sign-in by emailed code, opening registration, lowering the email policy) or signs everyone else out;
- a server backup;
- making someone a group admin, allowing a group's invite links to create accounts, deleting a group;
- the bulk actions, saving the inactive account policy switched on, the off-site backup settings and key, applying an update, adding, changing or removing a sign-in provider;
- uninstalling a pack, a dictionary, a level scheme or a sentence pack, removing a study language, pruning the safety copies, removing orphaned files, clearing a person's AI voice clips, taking a shared deck down, disabling an account from a report, and removing a shared AI endpoint (#367, contract 149); making a problem-report reader key (contract 260). Hiding reported content, warning and dismissing stay one tap: a hide is undone by Unhide.

An administrator whose only second step is an emailed code gives the password alone, so give administrators an authenticator app. Wrong codes here have their own budget (10 per 15 minutes, 30 a day) and do not lock you out of signing in. The exact rules are in `docs/contracts/auth/README.md` ("Administration") and `admin-reauth.json`.

## Activity log (Server admin → Activity log)

Lists who did what, newest first and by day, under the filters All, Admin actions, Sign-ins and Reports (**Show older entries** pages back), never a password, token, address or IP. Nobody can edit or delete an entry; an hourly janitor drops rows older than 180 days.

## Locked out as administrator

Run `qinqin recover` in the container ([Backup, recovery and the command line](Admin-backup-and-recovery#the-command-line)).

## Related

[Email, two-step sign-in and security](Admin-email-and-security), [Accounts and sign-in](Accounts-and-sign-in) (the user's side).

## Reports and blocking

Safety for the social features (#329). Everything starts private; these are the tools against abuse.

- **Blocking**: anyone can block a person they can see (a group admin of their group; a group admin the group's members; an administrator anyone). A block works both ways and is silent: neither reaches the other (friend requests, comments, shares as those features arrive) or sees what the other shares. Each person manages their list in Settings → Privacy and blocked people. Blocks are not in the audit log.
- **Reporting**: Report next to a person (and later on shared content) opens a dialog with a reason (spam, harassment, hate, sexual content, violence, self-harm, personal information, impersonation, something else) and an optional note. The dialog says who reads it; the reported person is never told who reported. The app always says "sent", whether or not the report was kept (a report about someone the reporter cannot see is dropped), so a report never confirms that an account exists. 20 reports per person per day.
- **Admin → Moderation**: three tabs, **Reports**, **Corrections** (dictionary corrections waiting for a decision, [Dictionary corrections](Dictionary-corrections)) and **Shared decks** (decks waiting for approval, **Approve** or **Decline**). **Reports** lists every report, open or closed, with who reported. **Dismiss**, **Hide** (content only: hidden from everyone but its owner, kept for review), **Show again**, **Warn** (the person sees the reason and your optional message once as a banner, from "the server's administrators") and **Disable account** (as Server admin → Accounts → Disable: signed out everywhere; never an administrator).
- **Group admins** see the reports filed in their group on the group's page, without who reported, and never a report about themselves (that one only reaches you). They can dismiss, hide, show again and warn; disabling accounts is yours. **Show again** lifts only their group's own hide: content you hid (or another group's admins hid, for example a book shared with several groups) stays hidden until you show it again, which lifts every hide.
- **Audit log**: `report_created` (the reporter, the report's id) and `report_action` (who, about whom, what), never a note or a message.
- **Delete rules**: a deleted account's blocks (either side) and warnings go; reports about it go; reports it made stay without the reporter. A deleted group leaves its reports with you. The server backup holds all of it; a personal backup lists the person's blocks and warnings for information only.
