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
listed scope (the Go test fails otherwise). No route's token rule was changed for the add-on.

## What leaves the page

The content script cuts the sentence around the hovered character (the reader's sentence rule,
`sentenceSpan` in `lib/features/reader/sentence.ts`: sentence-final punctuation, closing marks, line breaks, at
most 200 code points) and hands the add-on's frame **only that sentence**, the hovered code-point offset in it and
the character's rectangle (`messages.json`, `point`). The frame sends the server what the reader sends: the 12
code points from the offset (`GET /api/lookup`, `LOOKUP_WINDOW`), dictionary text for nested lookups, and the
sentence itself only when the learner adds the word or saves the sentence (`POST /api/entries/{id}/sentences`). A
sentence saved from a page has **no source** (#280's source is a library book place); the page's address, title
and other text are never sent.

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
with its own key and ignores every other (the page cannot read the frame's URL, so it cannot forge the key); after
that both sides only read their port, never `window` messages. Every message on the port is `{"qinqin": 1, "type": ..., ...}`; a message of another shape is
ignored. `messages.json` lists valid and invalid messages of each type; `parseFrameMessage` and
`parsePageMessage` (`addon/protocol.ts`) decode them.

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
