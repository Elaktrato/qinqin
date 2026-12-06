# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.10.0's are in
[`v0.10.0.md`](v0.10.0.md).

## Upgrading

(nothing yet)

## Changes

- **Push notifications (#407):** a device subscription that keeps failing is now removed after five failed sends
  whether the push was a reminder or a one-off notice (journal sharing, the test push); before, only reminders
  counted. A failure to record a delivery is logged instead of ignored.
- The wiki has a new [Database schema](https://github.com/Elaktrato/qinqin/wiki/Database-schema) page: every table, column, key, index and trigger a server has after all migrations, generated from the migrations themselves (#413).
