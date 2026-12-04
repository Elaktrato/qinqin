# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.10.0's are in
[`v0.10.0.md`](v0.10.0.md).

## Upgrading

- A reverse proxy that sets its own `Permissions-Policy` must now allow `microphone=(self)` for speaking practice
  (#213); qinqin's own header does.

## Changes

- **Changing a confirmed email address needs both addresses (#378).** Settings, Account no longer replaces a
  confirmed address after the password alone: the current address gets a link to agree or cancel, the new one a code,
  and the address changes only when both agree (24 hours). Without a mail server a confirmed address is changed by an
  administrator. Every step is audited. Contract 139, migration 107.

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
