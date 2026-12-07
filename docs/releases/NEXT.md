# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.11.0's are in
[`v0.11.0.md`](v0.11.0.md).

## Upgrading

- **The Android app needs Android 8.0 or newer (#426).** Capacitor 9 raised the lowest Android version from 7.0 to
  8.0, so a phone on Android 7.0 or 7.1 cannot install this APK; v0.10.1's APK keeps working there. Install the new
  APK over the old one as usual: the server address and the sign-in stay.
- **Building the APK** needs the Android SDK platform 37 (the Android Gradle Plugin installs it when missing) and,
  for Android Studio, version 2026.1.4 or newer. JDK 21 as before.

## Changes

- **Android toolchain (#426):** Capacitor 9.1.0 (`@capacitor/app` 9.0.2), the Android Gradle Plugin 9.4.1 and
  Gradle 9.9.2, upgraded together (Gradle 9 alone fails with the Android Gradle Plugin 8; this replaces Dependabot's
  #384). compileSdk 37, minSdk 26; targetSdk stays 36, because an app targeting Android 17 needs a new runtime
  permission to reach a server on the home network, which the app does not ask for yet. The unused Cordova module is
  gone, AndroidX libraries follow Capacitor 9's versions, and R8 stays off for the release build.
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
