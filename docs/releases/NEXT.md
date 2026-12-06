# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.10.0's are in
[`v0.10.0.md`](v0.10.0.md).

## Upgrading

(nothing yet)

## Changes

- **Push notifications (#407):** a device subscription that keeps failing is now removed after five failed sends
  whether the push was a reminder or a one-off notice (journal sharing, the test push); before, only reminders
  counted. A failure to record a delivery is logged instead of ignored.
- The server log now names failures it used to drop silently (#408): an AI quota row a key check could not write, an
  update attempt that could not be marked sent, a dangling AI selection that could not be cleared, a reminder outcome
  that could not be recorded, a font import's failed clean-up, and a study-day transaction that could not be rolled
  back (its connection is then closed). A provider error answer that is not JSON is logged with `body=not_json`.
- The wiki has a new [Database schema](https://github.com/Elaktrato/qinqin/wiki/Database-schema) page: every table, column, key, index and trigger a server has after all migrations, generated from the migrations themselves (#413).
