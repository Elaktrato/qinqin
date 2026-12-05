# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.10.0's are in
[`v0.10.0.md`](v0.10.0.md).

## Upgrading

- **The web app's session moves to a cookie** (#377): nobody has to sign in again. The first time the new version
  opens, it trades the session token it kept in the browser's storage for an `HttpOnly` cookie (the token is replaced,
  so a copy of the old one stops working; tabs take turns). A server in maintenance mode postpones the move to the
  next start. A script that signed in with a password from a page of the site itself now gets the cookie instead of a
  token; scripts should use an [access token](https://github.com/Elaktrato/qinqin/wiki/API-Access-tokens). The cookie
  is `Secure` when the browser reached the site over https
  ([Hardening](https://github.com/Elaktrato/qinqin/wiki/Admin-hardening)). Scripts and the browser add-on are
  unchanged.

- A reverse proxy that sets its own `Permissions-Policy` must now allow `microphone=(self)` for speaking practice
  (#213); qinqin's own header does.

## Changes

- **Getting started in the new look (#368, #405).** Sign in, sign up, the second sign-in step, the emailed code, the
  password reset and the forced password change, two-step setup and the recovery codes, and the level check follow
  the new design (an eye shows the password, one-time codes in six cells, the server's password rules in two columns).
  A new account goes on to **Setup**: the languages and the app language, where you start (brand new, the levels you
  know, or the placement test), a daily goal (and a reminder in the Android app) and the features — it writes what
  Settings would. The Android app's first screen takes the house colours and speaks English, German or Japanese.

- **The study session's new look (#359).** Every card kind, the grammar review and the drills follow the new design:
  a thin progress line, the task as a coloured tag, answer choices as underlined buttons that say in words which one
  was right. A long press on a card (or its options button) opens a menu: undo the last grade, edit the card, open
  the entry, **Not today** (the card comes back tomorrow; undoable), stop showing it, report a problem. The end of a
  session shows how the grades split, the cards that gave you trouble (each to its entry), today's goal and what
  comes next, with "10 more cards" and "Practise the hard ones". Review ahead, cram and the focus sessions share one
  view, "More ways to study". Contract 140 (`extra.buried` on card rows), no migration.

- **The new frame (#356, #398).** qinqin is organised in five places — Study, Read, Dictionary, Progress and
  Community — shown as the phone's new default bottom bar and as icons in the desktop top bar. The top bar has the
  logo (Home), a bell with a dot while something is new, the workspace flag (on a phone a sheet with "Add a
  language") and the avatar. Study gathers Decks, Practice, Grammar, Scripts, Courses, Journal and the mistake
  notebook; Community gathers friends, groups, challenges, assignments, the shared journal and announcements.
  Admin moves to Settings. A bottom bar still on the old default (Home, Decks, Reader, Search) becomes the five
  places; a bar you arranged stays. The offline notice is now a note inside the frame. Your workspace order is
  yours to set in Settings → Workspaces and syncs to every device. Contract 138, no migration.

- **Session cookie** (#377): the web app keeps its session in an `HttpOnly`, `SameSite=Strict` cookie (`Secure` on
  https) instead of `localStorage`, so a script injected into the page can no longer read the token. The cookie holds
  only half of the session and the page the other half (its key, sent with every request against cross-site request
  forgery), so neither another service on the same host nor a page script holds a working credential; a forged
  request from another site counts as signed out.
  Contract 136; new route `POST /api/auth/session/cookie`.

- **Changing a confirmed email address needs both addresses (#378).** Settings, Account no longer replaces a
  confirmed address after the password alone: the current address gets a link to agree or cancel, the new one a code,
  and the address changes only when both agree (24 hours). Without a mail server a confirmed address is changed by an
  administrator. Every step is audited. Contract 137, migration 107.

- Speaking feedback groundwork (#213): the pitch of a recording is tracked on the device (nothing is uploaded) and
  compared with the model clip, Mandarin tones per syllable and the Japanese downstep. The card screens follow.

- **Japanese pitch accent data (#182).** A new pack type `pitch` holds the pitch accent of each reading (the mora the
  pitch falls after, several accents per reading). The bundled `unidic-pitch` pack takes the accent types of UniDic
  2.1.2 (BSD 3-clause); `qinqin seed` installs it. The server serves an entry's accents at
  `GET /api/entries/{id}/pitch` and builds the `pitch` data package for offline use; the Sources page credits the pack.
  The pitch lines on entries and cards come with #281. Kanjium's accent list is not bundled (its source is not
  stated) but can be installed as a local pack (`docs/sources.md`, "Pitch accent"). Contract 132, migration 105.

- **Bring cards from Anki** (#60): import an Anki package (`.apkg`, `.colpkg`) or a text export with your review
  history, from the Decks page. Notes are matched to your dictionaries; the schedule carries over through FSRS.

- **Profiles and the Community place (#364).** Your profile (from the account menu) and the profiles of your friends,
  your group admins or members and anyone with a friend request: name, photo, a line about you, your languages and the
  numbers you share. **What others see** gives every part its own audience (only me, friends, friends and groups,
  everyone); every part starts private, and what you shared with friends before stays exactly that. Nobody can open a
  profile by browsing. Community gets the tabs Activity, Groups, Friends and Shared. Contract 146, migration 116.

- **Notifications (#365).** The bell opens an inbox of what happened: friend requests (accept right there), cheers,
  upvotes, comments and replies, journal corrections, group challenges, announcements and accepted corrections. Push
  follows Settings → Notifications (a switch per kind, held during quiet hours). Contract 146, migration 117.

- **The lookup history, drawing a character, the map's stats (#361, #399).** The lookup history has the tabs Today,
  This week and All; tap words to select them, then add them to a deck (chosen in a sheet) or forget them. Drawing a
  character lists its matches with your stage under each. On Progress → Characters a character now opens its stats
  page, which links on to the entry. No contract change, no migration.
