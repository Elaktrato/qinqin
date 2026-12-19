# Browser add-on

The qinqin lookup add-on brings the [Reader](Reader)'s lookup popup to any web page in Chrome, Edge (and other
Chromium browsers) and Firefox. Hold **Shift** and point at a word in your workspace's language (Chinese, Japanese, German): the reader's popup opens
beside it, with your own server's dictionaries, the word's state (new, learning, known), nested lookups (Shift over a
word inside the popup), **Add to deck** with the page sentence as the example, **I know this**, **Save this
sentence** and **Reading card**.

It is not in the Chrome Web Store or on addons.mozilla.org: you install the zip from a
[GitHub release](https://github.com/Elaktrato/qinqin/releases) by hand.

## What it sends, and to whom

- It talks only to **your own qinqin server**, with a **personal access token** you make there. It never asks for
  or stores your password.
- **Only the sentence you point at** leaves the page, and only to your server: the lookup sends the few characters
  from the one you point at (as the reader does), and **Add to deck**, **Save this sentence** and **Reading card**
  send that sentence. The page's address, title and other text are never sent. A sentence saved from a web page has
  no "where it was read" link.
- When a page opens, the add-on reads your list of workspaces from your server. Your cards and review history (what
  the popup's word state, ring and deck buttons are made from) are read only when you first look up a word on that
  page.
- Nothing is shown on the page itself (no furigana or pinyin over the page): the popup is the only thing the add-on
  draws, and the word you point at is lightly highlighted while its popup is open.
- Lookups from the add-on are not added to your lookup history yet.

## Install

Download `qinqin-addon-chromium-<version>.zip` or `qinqin-addon-firefox-<version>.zip` and `SHA256SUMS` from the
release. To check the download: `sha256sum -c --ignore-missing SHA256SUMS`.

### Chrome, Edge and other Chromium browsers

1. Unzip `qinqin-addon-chromium-<version>.zip` into a folder you keep (the browser loads it from there; deleting the
   folder removes the add-on).
2. Open `chrome://extensions` (Edge: `edge://extensions`) and turn on **Developer mode**.
3. **Load unpacked** and choose the folder (the one with `manifest.json` in it).
4. The add-on's id is `keaehilnhkohflebpfgbkgehngcoecpg`, the one a qinqin server allows by default. Its options page
   opens from **Details → Extension options**, or from the add-on's toolbar panel (**Settings**).

To update, unzip the new release over the folder and press the reload button on the add-on's card.

### Firefox

Firefox only keeps unsigned add-ons until it closes:

1. Open `about:debugging#/runtime/this-firefox`.
2. **Load Temporary Add-on…** and choose `qinqin-addon-firefox-<version>.zip` (or `manifest.json` in the unzipped
   folder).
3. Open the add-on's options from `about:addons` (the add-on's **…** menu → **Options**), or with **Inspect** →
   the options page.

Repeat this after every restart. A signed version that stays installed needs a Mozilla add-ons account, which is the
project owner's step. Firefox 128 or newer.

**Firefox gives every installation its own address** (`moz-extension://` and a random id). Your server must allow it
(next section): the options page shows it under **This add-on's address**. A temporary add-on can get a new address
when it is loaded again, so check that line after each load and pass a changed address on to the server's operator.
(Chromium's address is fixed.)

Firefox may also ask you to allow the add-on on websites: in `about:addons`, open the add-on's **Permissions** tab and
turn on access to all websites (the content script needs it to see what you point at; nothing is sent until you
hover with the trigger key).

## Set it up

1. On your qinqin server, open **Settings → Account → Access tokens** and make a token with **Read and write** access
   and **All workspaces** (the add-on adds cards, which is a write, and its study sync spans workspaces; a token
   limited to one workspace is refused). Choose an expiry; you can revoke the token there at any time. See
   [API access tokens](API-Access-tokens).
2. In the add-on's options: your **server address** (`https://qinqin.example.org`), the **access token**, then
   **Check**. "Connected." means the server took the token. Plain `http://` works only for a server on your own
   network (`localhost`, `192.168.…`, `10.…`, a name without dots or ending in `.local`), as in the Android app: the
   add-on sends the token with every request, and over plain http anyone on the way could read it.
3. Choose the **workspace**: lookups use its study language, and new cards go to it.
4. Choose the **trigger key**: Shift (default), Alt (Option), Ctrl, or none (look up on plain hover; a held Ctrl
   or Cmd still leaves the page alone). Inside a popup, Shift always looks up the popup's words, as in the reader.
5. **Save**. Pages opened from now on use the new settings (reload a page that was already open).

**Forget the token** removes it from the add-on; revoke it on the server too if you no longer need it.

## The toolbar panel

Click the add-on's button in the browser's toolbar (in Chrome and Edge, pin it from the puzzle-piece menu first) to
open a small panel:

- **Workspace**: the workspace lookups use (its study language) and new cards go to. The same choice as on the
  options page.
- **Look up words** (On / Off): pauses or resumes lookups on every page at once, without reloading them. An open
  popup closes when you turn it off. The add-on remembers it after a browser restart, and the toolbar button is
  dimmed (grey) while lookups are off.
- Under it, the key to hold ("Hold Shift and point at a word to look it up."), as set on the options page.
- **Settings** opens the options page; **Search** opens a field, and the word opens in your server's search in a new
  tab; **Report a problem** opens [Report a problem](Problem-reports) on your server (no GitHub account needed);
  **Help** opens this page.

Until the add-on has a server address and an access token, or while the server refuses the token, the panel says
**Not set up yet** and offers **Open settings**. If the server cannot be reached, the panel says so; the switch still
works. The panel never shows the token.

The panel, the options page and the popups use your browser's language when qinqin has it (English, German,
Spanish, Croatian, Japanese, Simplified Chinese), English otherwise.

## Use it

- Hold the trigger key and move the pointer onto a word. The popup closes when you move away (after a short grace,
  so you can reach it), press **Escape**, click elsewhere or scroll.
- Move into the popup to use its buttons; hold Shift over a word in a definition for a nested popup.
- Links in the popup that lead into qinqin (a word's page) open your server in a new tab.
- Touch screens: the add-on looks up with a mouse or touchpad pointer only.

## For server operators: allowing the add-on (CORS)

The add-on calls your server from its own address, so the server must allow that address (CORS). The setting is the
environment variable `QINQIN_EXTENSION_ORIGINS` ([Environment variables](Admin-environment-variables)):

- **Unset** (the default): the Chromium add-on, `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg`, is allowed.
  Chrome and Edge users need nothing else.
- **A comma list** of exact add-on addresses replaces the default. To allow Firefox users, list their addresses and
  keep the Chromium one if you want it:

  ```
  QINQIN_EXTENSION_ORIGINS=chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg,moz-extension://0b5c9a4e-8f1d-4c2b-9e3a-7d6f5e4c3b2a
  ```

  Each item is `chrome-extension://` and 32 letters a–p, or `moz-extension://` and a lower-case UUID. Anything else (a
  web address, `*`, a trailing slash) stops the server at start, with the reason in the log. Restart the server after
  changing it.
- **`none`**: no add-on is allowed.

Only the routes that already take an access token answer the add-on (the **Token** column of
[API routes](API-Routes)); every request still needs a valid token, and the server sets no cookies, so allowing an
address lets no page act as a signed-in user.

## Troubleshooting

- **"The server could not be reached"**: check the address (with `https://`), that the server is up, and that it
  allows this add-on's address (above). A Firefox user sees this until the operator adds their address.
- **"The server did not accept this token"**: the token is wrong, expired or revoked. Make a new one.
- **"This token is limited to one workspace"**: make a token for **All workspaces**.
- **No popup on a page**: lookups are switched off in the toolbar panel (the button is grey), the add-on is not set
  up (no server, token or workspace saved), the trigger key is not held, the text is in a form field or an image.
  Pages of the browser itself (`chrome://`, the web stores, `about:` pages) do not run add-ons. In Firefox, check the
  add-on's website permission (above).

## Building it yourself

`npm --prefix apps/web ci`, then `node scripts/build-extension.mjs` writes the unpacked add-ons
(`apps/extension/dist/chromium` and `.../firefox`), the two zips and `SHA256SUMS`. One commit built with one
toolchain gives byte-identical zips. See [Development](Development).

The add-on's code lives in `apps/web/src/lib/features/reader/addon`, and `index.ts` there is its one entry point:
`apps/extension/src` imports only that (and two stylesheets), so a change to the web app that the add-on depends on
shows in that file. The `addon` job of the CI runs the add-on's unit tests, its build test and its end-to-end test on
every pull request ([record 0004](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0004-web-folder-rules.md)).
