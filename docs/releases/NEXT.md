# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.11.0's are in
[`v0.11.0.md`](v0.11.0.md).

## Upgrading

(nothing yet)

## Changes

- **Pitch accents from Wiktionary (#451):** a second Japanese pitch-accent pack, `wiktionary-pitch` (CC BY-SA 4.0,
  Wiktionary contributors), built from the kaikki.org Japanese extract by `scripts/fetch-wiktionary-pitch.sh` once a
  maintainer pins the extract. With both packs installed UniDic's accent is shown where UniDic has the reading, and
  Wiktionary fills the readings it lacks. Not bundled yet (see [Data and licences](https://github.com/Elaktrato/qinqin/wiki/Data-and-licences#pitch-accents-from-wiktionary)).
- **Push notifications (#407):** a device subscription that keeps failing is now removed after five failed sends
  whether the push was a reminder or a one-off notice (journal sharing, the test push); before, only reminders
  counted. A failure to record a delivery is logged instead of ignored.
- New wiki page [Cryptography](https://github.com/Elaktrato/qinqin/wiki/Cryptography): every algorithm qinqin uses and which are quantum-safe; [Hardening a server](https://github.com/Elaktrato/qinqin/wiki/Admin-hardening#post-quantum-key-exchange-at-the-proxy) now says how to give your reverse proxy the post-quantum key exchange (X25519MLKEM768) and how to check it (#422).
- The server log now names failures it used to drop silently (#408): an AI quota row a key check could not write, an
  update attempt that could not be marked sent, a dangling AI selection that could not be cleared, a reminder outcome
  that could not be recorded, a font import's failed clean-up, and a study-day transaction that could not be rolled
  back (its connection is then closed). A provider error answer that is not JSON is logged with `body=not_json`.
- **API request bodies (#411):** every route that reads a JSON body now answers its errors alike: a member the route
  does not know, or anything after the JSON value, is 400 `bad_request` "Malformed request body." (about 80 routes
  used to ignore unknown members), and a body over the route's cap is 413 `too_large` (a few routes answered 400).
  The app sends only documented members, so nothing changes for it; a script that sends extra members must drop them.
  The sync push and the event batch still accept unknown members (an offline queue from another app version).
- The wiki has a new [Database schema](https://github.com/Elaktrato/qinqin/wiki/Database-schema) page: every table, column, key, index and trigger a server has after all migrations, generated from the migrations themselves (#413).
