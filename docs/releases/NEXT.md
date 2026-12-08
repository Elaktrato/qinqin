# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.11.0's are in
[`v0.11.0.md`](v0.11.0.md).

## Upgrading

(nothing yet)

## Fixed

- A workspace's interface language now shows as soon as it is saved, and the account's language on every start:
  since the session moved to a cookie, each start was read as signed out and opened in the browser's language, so
  Settings → Workspaces → Interface language (and the account's) stayed in the phone's language after saving (#484).
