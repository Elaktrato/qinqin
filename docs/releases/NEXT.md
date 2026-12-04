# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.10.0's are in
[`v0.10.0.md`](v0.10.0.md).

## Upgrading

(nothing yet)

## New

- **Japanese pitch accent data (#182).** A new pack type `pitch` holds the pitch accent of each reading (the mora the
  pitch falls after, several accents per reading). The bundled `unidic-pitch` pack takes the accent types of UniDic
  2.1.2 (BSD 3-clause); `qinqin seed` installs it. The server serves an entry's accents at
  `GET /api/entries/{id}/pitch` and builds the `pitch` data package for offline use; the Sources page credits the pack.
  The pitch lines on entries and cards come with #281. Kanjium's accent list is not bundled (its source is not
  stated) but can be installed as a local pack (`docs/sources.md`, "Pitch accent"). Contract 128, migration 105.
