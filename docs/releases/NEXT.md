# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.10.0's are in
[`v0.10.0.md`](v0.10.0.md).

## Upgrading

- A reverse proxy that sets its own `Permissions-Policy` must now allow `microphone=(self)` for speaking practice
  (#213); qinqin's own header does.

## Changes

- **The new frame (#356, #398).** qinqin is organised in five places — Study, Read, Dictionary, Progress and
  Community — shown as the phone's new default bottom bar and as icons in the desktop top bar. The top bar has the
  logo (Home), a bell with a dot while something is new, the workspace flag (on a phone a sheet with "Add a
  language") and the avatar. Study gathers Decks, Practice, Grammar, Scripts, Courses, Journal and the mistake
  notebook; Community gathers friends, groups, challenges, assignments, the shared journal and announcements.
  Admin moves to Settings. A bottom bar still on the old default (Home, Decks, Reader, Search) becomes the five
  places; a bar you arranged stays. The offline notice is now a note inside the frame. Your workspace order is
  yours to set in Settings → Workspaces and syncs to every device. Contract 135, no migration.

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
