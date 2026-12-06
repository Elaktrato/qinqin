# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.10.0's are in
[`v0.10.0.md`](v0.10.0.md).

## Upgrading

(nothing yet)

## Changes

- The server log now names failures it used to drop silently (#408): an AI quota row a key check could not write, an
  update attempt that could not be marked sent, a dangling AI selection that could not be cleared, a reminder outcome
  that could not be recorded, a font import's failed clean-up, and a study-day transaction that could not be rolled
  back (its connection is then closed). A provider error answer that is not JSON is logged with `body=not_json`.
