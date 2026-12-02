# Users, registration and invites

All of this lives in **Settings → Admin** (`/settings?tab=admin`), which only administrators see. Its sections are Users, Overview, Groups, Invites, Email, Security, Backup, Storage, Health and Updates (`/settings?tab=admin&section=users` and so on).

## The first administrator

Nobody becomes administrator by registering. On the first start the server creates the administrator `admin` (or the name in `QINQIN_BOOTSTRAP_ADMIN`) before it opens the port and prints a one-time password in its log; that admin must choose a new password at the first sign-in ([Deploying](Admin-deploying#the-bootstrap-administrator)). With `QINQIN_BOOTSTRAP_ADMIN=off` you create the admin with `qinqin adduser --admin --username <name>` in the container; until a user exists, registration is closed whatever the mode. The default mode `closed` refuses everyone but an administrator.

## Registration and email policy (Admin → Security)

Who may create an account:

- `closed` (the default): nobody registers; administrators create accounts.
- `invite`: only people holding an invite link.
- `open`: anyone who reaches the server.

The **email policy** decides whether addresses are collected: `off` (the default: nothing personal is asked or shown), `optional`, or `required` (new accounts need one; existing accounts are only asked, never locked out).

Opening registration or lowering the email policy asks for your own password again (see "Re-authentication" below); tightening does not.

Account rules the server enforces: usernames are 3 to 32 letters, digits, dots, underscores or hyphens, unique regardless of case and width (`Bob`, `bob` and a fullwidth `Ｂob` are one name; a name mixing Latin with Cyrillic or Greek letters is refused). New passwords follow the password policy: at least 12 characters (an administrator may ask for more) with a number, an uppercase and a lowercase letter and a special character, not the username and, when a list is installed, not a common password (at most 256 characters). Settings → Admin → Security → Passwords raises the minimum length (12 to 128) and sets an optional maximum age (off by default; a sign-in after it asks for a new password). The policy applies to new passwords; existing ones are checked only when you require new passwords or the maximum age passes. Email domains are stored in their ASCII (punycode) form, so `bücher.de` and `xn--bcher-kva.de` are one address; a part before the `@` with non-ASCII letters is refused.

## Invites (Admin → Invites)

**Create invite link** with 1 to 100 uses, an expiry of 1, 7, 30 or 90 days or never, and an optional note. The link has the form `https://your-server/register#invite=...` and is shown **once**, when created; the server keeps only a hash, and the token sits in the URL fragment, which browsers never send to a server. **Revoke** a link at any time. While registration is `closed` invites are kept but inactive ("Invites do not work while registration is closed"). An expired, used up, revoked or unknown link all get the same answer.

## The user overview (Admin → Overview)

Settings → Admin → **Overview** (`/settings?tab=admin&section=overview`, #315) helps you see who is studying and who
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
two-step sign-in, require a password change, delete, groups) stay in **Users**.

Activity is computed on request and kept for a minute; everything else is read fresh each time. There is no streak:
a streak depends on each person's goals, vacation days and freezes and is worked out in their app.

**Group admins** see an **Activity** section on their group's page (`/groups/<id>`): for each active member (not
invitations still open, not disabled accounts) only the username, role, join date and the same three activity
numbers. Members are told this when they accept an invitation or join with a link. A group admin of one group gets
"not found" for any other group, a plain member "forbidden". API: `GET /api/admin/user-overview`,
`GET /api/admin/user-overview/{id}`, `GET /api/groups/{id}/overview`
([docs/contracts/user-overview](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts/user-overview)).

## Groups (Admin → Groups)

Groups bring people on one server together: a family, a class, a book club, a team (#313). A person can be in several groups. Later features build on them: permissions per group, defaults for new members, the [user overview](#the-user-overview-admin--overview), classes and sharing.

- **Create** a group with a name (unique, up to 80 characters) and a description. **Manage** opens it: rename it, change the description, **lock leaving** (members cannot leave on their own, for example a class), and allow its group admins' invite links to **create new accounts** (off by default; registration must not be closed). The list flags a group that has **no group admin**.
- **Members**: add any account at once and choose its role, **Member** or **Group admin**; change a role or remove anyone. A group can have several group admins. **Users → Groups** shows one person's groups and adds or removes them there too.
- **Group admins** (a role below the server administrators) manage their own group on its page (`/groups/<id>`): they invite an existing account by its exact username (the person accepts or declines), remove plain members, lock or unlock leaving, edit the description and make invite links. They cannot rename or delete the group, make other group admins, reach another group, or touch anyone's account, password, two-step sign-in or deletion, and they never see anyone's decks, journal or study history; they see their members' activity as numbers ([below](#the-user-overview-admin--overview)).
- **Invite links** of a group add their user to it. A group admin's link always expires (1 to 90 days) and works only while they are still a group admin; it creates accounts only when the group allows new accounts. An administrator's link (Admin → Invites with a group) may create accounts in any case. Members join with the link at `/groups#join=...`.
- **Leaving**: members leave a group on its page unless leaving is locked. The last group admin cannot leave; name another one first. **Deleting** a group (typed name and your password) removes its memberships and invite links, never an account or study data. A deleted account's memberships go with it; a group whose last group admin was deleted stays, without one.
- Group admins can also write **announcements** to their group (below).
- Making someone a group admin, allowing new accounts and deleting a group ask for your password again (below). Every change is in the audit log with who made it.

## Announcements (Admin → Announcements)

A message to everyone or to groups (#320): planned maintenance, a new course, a class note. It shows as a banner at the top of the app until each person dismisses it or it ends; the account menu's **Announcements** lists the current and past ones.

- **Write**: a title, a text (plain text; web addresses such as `https://…` become links, nothing else is formatted), the text's language, **Info** or **Important**, a start (empty: now) and an optional end. **Who sees it**: everyone, or chosen groups. The audience is worked out each time someone opens the app: a person who joins a group later sees its announcements, one who leaves no longer does; a person only asked to join sees none.
- **Translations**: optionally the same title and text in other languages; everyone sees the one for their interface language, else the main text.
- **Important announcements to everyone** also show on the sign-in page. Group announcements never do.
- **Email** (needs a [mail server](Admin-email-and-security)): one mail per person, only to confirmed addresses, in their language, after the start; it skips people who already dismissed the banner and is paced by the server's hourly mail limit. The subject names only your site.
- **Group admins** write to their own group on the group's page; such an announcement belongs to the group (any of its group admins edits or deletes it) and cannot be emailed. Here you see them too and can edit or delete them.
- **Delete rules**: deleting a group deletes its own announcements and those that went to that group only (never widening them to everyone). A deleted account's dismissals go; announcements it wrote stay without an author. The server backup holds announcements; a personal backup does not.
- At most 200 server announcements and 50 per group are kept. Every change is in the audit log (by id, never the text).
### Permissions per group

What members of a group may do (#319). Four permissions exist today: **Upload books and texts** (your own files, pasted text, subtitles or a web page; books from the built-in sources stay available), **AI features with your own key**, **Change the interface language** and **Change the theme** (light or dark mode, themes and accents; the reading and accessibility settings in Appearance always stay free).

- **Default permissions** (Admin → Groups, below the list): what people may do when no group decides, that is people in no group and groups set to "Server default". Everything is allowed out of the box, as before.
- **A group's permissions** (Manage → Permissions): per permission **Server default**, **Allow** or **Deny**. A person in several groups gets a permission if any of their groups allows it, **unless one of them denies it**: a deny always wins. Invitations not yet accepted do not count.
- **Group admins can only narrow**: on the group's page they turn a permission off for their group (a deny for its members, themselves included); they can never turn on what you do not give. Their narrowing shows as "Turned off by a group admin" in your view, and **Turn back on** lifts it.
- **Server administrators** are never restricted by a group.
- **The server enforces every permission**: a request for something not allowed answers `403 permission_denied`, whatever the app shows, also for access tokens. The app hides what is not allowed and says why ("Your group's settings …"). Turning off the language or the theme keeps each person's current choice.
- Every change (a default, a group's value, a narrowing, lifting one) is in the audit log with who made it. Deleting a group deletes its permissions; the server backup holds them.

## Users (Admin → Users)

- **Create user**: username, an optional email, a temporary password (**Generate** makes one) and the **Administrator** box. The new user must choose their own password at the first sign-in; their session can do nothing else until then. Ticking Administrator asks for your own password as well.
- **Reset link**: shown once, valid 24 hours by default (1 to 168), usable once, one live link per user. Using it sets the password, signs the person out of every device and signs them in on that one. **Revoke reset link** cancels a pending one. Pending links also die with every containment action: a password change, a forced change, disabling, signing out everywhere, `qinqin recover`, using a link.
- **Require password change**, **Disable** / **Enable**, **Make admin** / **Remove admin**, **Sign out everywhere** (ends the user's sessions and revokes their [access tokens](API-Access-tokens)). Disabling deletes the account's sessions; enabling never brings them back. Forcing a password change signs the user out everywhere.
- **Reset two-step sign-in**: for someone who lost their authenticator and recovery codes. The action appears only for another user who has a second step (an authenticator app or emailed codes); your own are in Settings → Account. The dialog says what happens: their authenticator app and all its recovery codes are removed, emailed codes are turned off, they are signed out on every device, their personal access tokens are revoked and pending reset links stop working. They then sign in with the password alone, or set up a second step again if the server requires one. Make sure the request really comes from them.
- **Remove profile picture**: for a user who has one (the list shows each picture beside the name). It asks you to confirm (no password needed) and is recorded in the audit log ("removed the profile picture"); the user can upload a new one.
- **Delete**: a preview lists what goes (below).
- **The last active administrator** cannot be demoted, disabled or deleted ("The last administrator cannot be removed"); the server enforces this even when two administrators act at the same moment.

A disabled account answers `account_disabled` when the right password is given, so the person knows why; a wrong password still gets the usual 401. This tells someone who already holds the password that the account exists and is disabled, which was judged better than a mystery refusal.

### What deleting an account removes

The same list applies when an administrator deletes someone and when people delete themselves (Settings → Account, with their password and username typed). Removed in one step: workspaces, study events, flashcards and decks, journal entries with their reviews, topic ideas and settings, settings rows (notes, lookup history, known words, goals, exam targets, vacations, layouts, appearance), feature switches, edited dictionary entries, sentences the user added, library books with their bookmarks, highlights and files, the search index of their own texts, journal photo drafts and their files, the profile picture and its files, AI keys and selection, AI usage records, time-zone history, sessions, reset links, invites the account created, and its group memberships (the groups stay).

**Kept**: AI endpoints the account registered as administrator (their creator becomes nobody), installed packs, languages and dictionaries, and the audit log (the name in it becomes `deleted user #<id>`). The last active administrator cannot delete themselves.

### Re-authentication

These actions ask for **your own password again** and, if you have an authenticator app, a current code from it or an unused recovery code:

- making someone an administrator (also by creating them as one);
- removing admin from, or disabling, another administrator;
- setting or removing anyone's email address in Admin → Users (your own too);
- deleting another user;
- issuing a reset link;
- resetting someone's two-step sign-in;
- saving or removing the email settings;
- a Security change that lowers a protection (turning required two-step sign-in off, allowing sign-in by emailed code, opening registration, lowering the email policy) or signs everyone else out;
- a server backup;
- making someone a group admin, allowing a group's invite links to create accounts, deleting a group.

An administrator whose only second step is an emailed code gives the password alone, so give administrators an authenticator app. Wrong codes here have their own budget (10 per 15 minutes, 30 a day) and do not lock you out of signing in. The exact rules are in `docs/contracts/auth/README.md` ("Administration") and `admin-reauth.json`.

## Audit log (Admin → Security, Recent activity)

Lists who did what, newest first (**Load older** pages back), never a password, token or address. An hourly janitor drops rows older than 180 days.

## Locked out as administrator

Run `qinqin recover` in the container ([Backup, recovery and the command line](Admin-backup-and-recovery#the-command-line)).

## Related

[Email, two-step sign-in and security](Admin-email-and-security), [Accounts and sign-in](Accounts-and-sign-in) (the user's side).
