# Browser add-on (#58)

The rules the qinqin server and the browser add-on (`apps/extension/`, built from the web code under
`apps/web/src/lib/features/reader/addon/`) share. A future client in a browser extension follows them too.

## The token

The add-on signs in with a **personal access token** (`auth/README.md`, "Personal access tokens") the learner makes
on the Account page: scope `write`, **no workspace limit** (the study pull and push span workspaces, so a limited
token is refused there with `token_workspace`). The add-on never sees or stores the password. Revoking the token on
the server ends the add-on's access at its next request (401 `unauthorized`).

The token is checked with `GET /api/workspaces` (`GET /api/auth/me` stays session-only, as the tokens spec rules).

## The routes (`routes.json`)

The add-on calls only the routes in `routes.json`; its transport refuses any other `/api/` path before sending,
and any URL that is not an `/api/` path of the configured server. Every route there takes an access token with the
listed scope (the Go test fails otherwise). One route's token rule was opened for the add-on:
`GET /api/entries/{id}/pitch` takes a read token (#504), so the lookup popup draws the pitch-accent lines.

## What leaves the page

The content script cuts the sentence around the hovered character (the reader's sentence rule,
`sentenceSpan` in `lib/features/reader/sentence.ts`: sentence-final punctuation, closing marks, line breaks, at
most 200 code points) and hands the add-on's frame **only that sentence**, the hovered code-point offset in it and
the character's rectangle (`messages.json`, `point`). The frame sends the server what the reader sends: the 12
code points from the offset (`GET /api/lookup`, `LOOKUP_WINDOW`), dictionary text for nested lookups, and the
sentence itself only when the learner adds the word or saves the sentence (`POST /api/entries/{id}/sentences`). The
workspace's automatic sentence saving (`reader.saveSentences`, `reader/README.md` "Saved sentences") **never runs in
the add-on**: a hover is not an action. A sentence saved from a page has **no source** (#280's source is a library
book place); the page's address, title and other text are never sent.

The content script never reads the stored settings (they hold the token): it asks the add-on's background whether
the add-on is set up, whether lookups are switched on and for the trigger key (`pageSettings`, below), and the
background sends every tab that much, and only that, when the settings or the switch change. The token lives in the
add-on's storage and its frame, options and toolbar panel pages only; no page shows it except the options page's
token field.

## The stored state and the toolbar panel (#372)

The add-on keeps two items in `storage.local`:

- `settings`: `{server, token, workspaceId, trigger}` (read leniently, member by member, `readSettings`), written
  whole by the options page and merged (`workspaceId` only) by the toolbar panel.
- `enabled`: the toolbar panel's on/off switch. Only `false` is off; anything else, or nothing stored, is on. It is
  apart from `settings` so the options page's save keeps it and a pause reloads no frame. It survives restarts.

The **toolbar panel** (`popup.html`, the manifest's `action.default_popup`, Chromium and Firefox) reads both items,
checks the token with `GET /api/workspaces` (the options page's check), and writes the switch and the workspace. It
sends no runtime message: the background sees both changes in storage, pushes `pageSettings` to every tab, and paints
the toolbar icon (the add-on's icon when on, a dimmed copy when off) at every start of the background and on every
change of `enabled`. The panel shows "not set up" while the server or the token is missing, the server refuses the
token (401) or the token is limited to one workspace, or the token has no workspace; it never renders the token.

The content script looks up only while `configured` **and** `enabled`. When a push turns either off, it closes an open
popup (`close`) and stops; when a push turns them on, it looks up again without a reload.

## The origins (`origins.json`)

`QINQIN_EXTENSION_ORIGINS` lists the add-on origins the server answers with CORS headers:

- unset or blank: the add-on's own Chromium origin, `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg` (fixed by
  the public key in the Chromium manifest);
- `none` (any case): no CORS at all;
- otherwise a comma list of exact origins, each `chrome-extension://` and 32 letters `a`–`p`, or `moz-extension://`
  and a lower-case UUID. Blanks around items and empty items are ignored, duplicates kept once. The default is not
  added to a list. Anything else (a web origin, `*`, a trailing slash) stops the server at start.

Firefox gives every installation its own `moz-extension://<UUID>`: the add-on's options page shows it, and the
operator adds it to the list.

## CORS (`cors.json`)

- Only a request whose `Origin` is in the list, to a route whose token rule is not `noTok`, gets CORS headers.
- A preflight (`OPTIONS` with `Access-Control-Request-Method`) for such a route and method is `204` with
  `Access-Control-Allow-Origin: <origin>`, `Access-Control-Allow-Methods: <the method>`,
  `Access-Control-Allow-Headers: Authorization, Content-Type` and `Access-Control-Max-Age: 600`.
- Any other preflight gets no `Access-Control-*` header, so the browser refuses it (it is answered as the server
  answers an `OPTIONS` without an origin: 404 or 405).
- A real request that qualifies carries `Access-Control-Allow-Origin: <origin>` and
  `Access-Control-Expose-Headers: Retry-After`, whatever its status (a 401 too, so the add-on can read it).
- Every answer to an allowed origin has `Vary: Origin`. `Access-Control-Allow-Credentials` is never sent: the server
  has no cookies, a request carries its bearer token or nothing.

## The frame messages (`messages.json`)

The content script (in the page) and the frame (the add-on's `frame.html` in an iframe the content script adds)
talk over a private `MessageChannel`. The content script opens the frame at `frame.html#<key>` (16 random bytes,
hex) and, once it has loaded, posts `{"qinqin": 1, "type": "connect", "key": <key>}` with one `MessagePort` to the
frame's window, targeted at the add-on's origin. The frame takes the first such message that comes from its parent
with its own key and ignores every other; after that both sides only read their port, never `window` messages.
Knowing the key proves nothing by itself (a page that embeds `frame.html` chooses it), so the frame also checks it
with the add-on's background (next section) before it reads the settings or starts a session. Every message on the port is `{"qinqin": 1, "type": ..., ...}`; a message of another shape is
ignored. `messages.json` lists valid and invalid messages of each type; `parseFrameMessage` and
`parsePageMessage` (`addon/protocol.ts`) decode them.

### The frame key

`frame.html` must be web-accessible (the content script puts it in the page), so any page could embed it with a key
of its own and post the connect message as its parent. The key therefore counts only when the add-on's own content
script registered it with the add-on's **background** (Chromium: a service worker; Firefox: a background script),
over `runtime.sendMessage`, which no web page can call:

- `{"qinqin": 1, "type": "registerFrame", "key": <key>}`, from the content script, on every load of its frame and
  before it posts the connect message. The background keeps the key in `storage.session` with the tab; it refuses a
  sender without a tab or on one of the add-on's own pages.
- `{"qinqin": 1, "type": "claimFrame", "key": <key>}`, from the frame when the connect message arrives. `true` only
  for a registered key, **once**, at most 30 s after it was registered, from the add-on's `frame.html` and, when the
  browser names one, in the tab that registered it. On `false` the frame closes the port and does nothing more: no
  settings read, no token, no session, no answer.
- `{"qinqin": 1, "type": "pageSettings"}`, from the content script: `{"qinqin": 1, "type": "pageSettings",
  "configured": <bool>, "enabled": <bool>, "trigger": "shift"|"alt"|"ctrl"|"none"}`. The background sends the same
  message to every tab when the settings or the `enabled` switch change. A message without `enabled` (a background
  older than #372) reads as on; an `enabled` that is not a boolean makes the message invalid.

A key is `^[0-9a-f]{32}$`; any other message is not the background's and gets no answer. `parseWorkerMessage` and
`parsePageSettingsMessage` (`addon/workerProtocol.ts`) decode these messages; the add-on builds the ones it sends with
`workerMessage` from the same file. Chromium also marks the
web-accessible resources `use_dynamic_url`, so a page cannot load `frame.html` by the add-on's published id at all
(the content script's own frame still loads). Firefox has no such option (its origin is per installation); the key
check above is the guard there, and it holds alone in Chromium too.

### The messages on the port

Page to frame:

- `point` `{sentence, offset, anchor: {x, y, w, h}}`: the pointer rests on code point `offset` of `sentence` (at
  most 200 code points; `offset` inside it) with the trigger key held; `anchor` is the character's viewport
  rectangle.
- `noWord`: the pointer is on no word (or the trigger key was released).
- `close`: close every popup (Escape, a click outside, a scroll, the page hidden).

Frame to page:

- `ready`: the frame has loaded.
- `shown` `{start, end}`: a popup is open for code points `[start, end)` of the last `point`'s sentence (the page
  highlights them).
- `popups` `{rects: [{x, y, w, h}]}`: the popups' viewport rectangles; the iframe takes pointer events only while
  the pointer is inside one.
- `left`: the pointer left the popups (the iframe stops taking pointer events).
- `closed`: no popup is open.
