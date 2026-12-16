# The Android app's bundled web app (#456)

On a server reached over **plain http on a private network**, the Android app runs the web app built into the APK at
an origin of its own, `http://s<16 hex>.localhost` (Capacitor's local server; the name is the first 8 bytes of the
SHA-256 of the server's origin, `BundleMode.hostFor`), instead of loading it from the server: a plain-http origin gets
no service worker, so the server's own web app cannot start or study offline there. A name under `localhost` is a
secure context, and one name per server keeps each server's session, cached data and unsent reviews apart on the
phone, as the server's own origin did. Over https the app
loads the server's web app as before (`docs/architecture/0010-android-shell-and-native-bridge.md`).

## The session

The bundled web app signs in with a **bearer session token**: its requests are cross-site, send no `X-Qinqin-Csrf`,
so a sign-in answers the token in its body (`wantsCookie`, `auth/session-cookie.json`), and every later request sends
`Authorization: Bearer <token>`. The session cookie never counts for a cross-site request. The token is the same
session a browser holds (same lifetime, revoked by sign-out, "end session" and an administrator), kept in the
bundled web app's own storage on the phone.

## CORS (`origins.json`, `cors.json`)

`QINQIN_APP_ORIGINS` lists the origins of the bundled web app (default `http://*.localhost`: any one name under `localhost`; `none` turns it off). An
allowed origin gets CORS answers on every route under `/api/`, `/fonts/` and `/hanzi/` (session-only and admin routes
included: it is the whole web app), never on the web app's pages or `/healthz`, and never with credentials. The
browser add-on's CORS rule (`addon/`) is separate and unchanged. Font files, stroke files and the logo, which are public and cached, answer `Vary: Origin` to
every caller: the server's own page fetches them without `Origin`, and a cached copy without
`Access-Control-Allow-Origin` must not serve the app's request after the phone switches to the built-in web app.
