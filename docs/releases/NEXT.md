# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.15.0's are in
[`v0.15.0.md`](v0.15.0.md).

## Upgrading

(nothing yet)

## What's new

- **Faster grammar and Health pages.** The grammar list is now sent compressed and only once while no grammar pack
  changes (a repeat visit gets "not modified"), and the Sources page no longer downloads every lesson of every
  language. Settings → Admin → Health runs the slow database checks in the background about once a day instead of
  reading the whole database at each visit (12 s with every language installed), says how old they are, and "Check
  again" runs them now.
