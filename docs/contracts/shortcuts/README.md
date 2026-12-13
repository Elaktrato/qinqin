# Keyboard shortcuts: the registry, keys, and the learner's own keys

Issue #306 (contract 55). Every keyboard shortcut of the app is declared once, in the registry below; the
handlers ask it whether a key press is a shortcut, the `?` overlay lists it, and Settings → Keyboard lets the
learner remap or reset each shortcut. The learner's keys are stored per account in the user-global keyed row
`shortcuts` (`keyed/`), so they sync, go into a personal backup, come back with a restore and go with the account.
Fixture: [`shortcuts.json`](shortcuts.json) (web: `apps/web/src/lib/shortcuts/*.contract.test.ts`; Go: the
family in `keyed/`, the row in `server/internal/backup/shortcuts_test.go` and
`server/cmd/qinqin/core_rows_test.go`). The server never reads the row.

Widget keys are not shortcuts and are not in the registry: Escape closing a dialog, a sheet, a menu or an inline
editor; arrows, Home and End in a tablist or a menu; Enter submitting a form; Ctrl+Enter sending a message.

## The registry (`shortcuts`, `scopes`)

A shortcut has an `id` (the stored name, never translated), a `scope`, its default `keys` (one or more), and
optionally:
- `fixed: true` — a widget convention (Escape returns, arrows move, Enter checks, hold Shift to scan): listed, never
  remapped, its defaults kept even where they are reserved;
- `field: "alt"` — the hint's rule (and since #229 the replay's, `study.play`, so a dictation card replays with Alt+P
  from its field): in a text field the shortcut is its key with Alt (where the plain key is a
  letter being typed); outside a field the key with or without Alt;
- `hold: true` — the key is held, not pressed (the reader's Shift scan); listed only, matched by its own handler.

A **scope** is a set of shortcuts that are active at the same time on a screen: `study` (the whole session),
`study.flip` (before a front-and-back card is turned), `study.grade` (after the answer, and while looking at an
earlier card), `study.tone` (a tone card being answered), `study.tiles` (word tiles being placed), `choice`
(numbered choices of a cloze card or a grammar question), `reader`, `video` (the video page's player, #554). `global` (Everywhere) is active on every
screen. `with` lists the scopes that can be active together with a scope (symmetric; `global` is with every
scope). Two scopes not listed together are never active at the same moment: the grade digits and the tone or
choice digits belong to different moments of a card.

A client lists, on its overlay, the scopes the current screen has entered first (in registry order), then
`global`. Labels are interface text, not part of the contract.

## Keys (`parse`, `fromEvent`, `reservedCases`)

The written form of a key: optional `Alt+`, then optional `Shift+` (only before a letter), then the key:
- a **letter** (a character with a distinct single upper and lower case, any script): written upper case. Shift
  is part of the key (`B` and `Shift+B` differ); Caps Lock is not.
- a **digit or symbol** (any other single character except a space): written as typed. Shift is never part of
  it: layouts need Shift to type some digits and symbols, so the character decides (`?` on US and German
  keyboards, `1` with Shift on AZERTY).
- a **named key** from `named` (`Space` for the space bar). Shift is never part of it.

Ctrl and Meta can't be written: every press with them is reserved. A key press becomes its written form
(`fromEvent`):
1. An IME composition (`isComposing`, or `keyCode` 229), the keys `Process`, `Dead` and `Unidentified`, a modifier
   key alone, and a name outside `named` are no key (`null`): a capture keeps waiting.
2. Ctrl or Meta held: `reserved`.
3. `Alt+` when Alt is held. With Alt, a letter or digit comes from `key` when that is an ASCII letter or digit,
   else from the physical `code` (`KeyH`, `Digit1`): a Mac types `˙` for Alt+H.
4. A letter: upper case, `Shift+` when Shift is held. A digit, symbol or named key: as it is.

**Reserved** keys can't be taken by a remap (`reserved`): a name in `reserved.names` with or without Alt, a key
in `reserved.keys`, and every Ctrl or Meta press. They keep focus moving (Tab), closing (Escape), scrolling
(Home, End, Page Up/Down, Up/Down), the browser's own keys (F-keys, Alt+←/→ back and forward, Alt+D address bar,
Alt+E/F browser menu, Alt+Space window menu) and the modifiers working.

## Matching a key press (`match`)

A press matches a shortcut when its written form is one of the shortcut's resolved keys, and it is not held
(`repeat`), not handled already (`defaultPrevented`), and not in an IME composition. In a text field (an input
that takes text, a textarea, an editable element; not a closed select) only a `field: "alt"` shortcut matches, and only with
Alt. Handlers add their own guards on top (a card's own input, an open menu, the reader's lookup popup).

## The row `shortcuts` (`row`, `resolve`)

The user-global keyed row `shortcuts`: `{"version": 1, "keys": {"<shortcut id>": "<key>"}}`. Each entry replaces
**all** defaults of that shortcut with one key; a shortcut not named keeps its defaults. No row, not an object,
or no integer `version` ≥ 1: no entries. A newer version is read leniently.

Resolving (the keys every shortcut has now):
1. Each entry, in registry order, is the shortcut's key unless the id is unknown or fixed, the key is not a valid
   written form, it is reserved, or it equals a key that a fixed shortcut or an earlier entry has in a scope
   active at the same time (then the entry is ignored).
2. Every other shortcut keeps its defaults, except a default equal to a learner's key of another shortcut in a
   scope active at the same time: that default is dropped. A shortcut can end up with no key (a later default
   the learner had already taken); it is shown without one.

## A remap (`remap`, `reset`)

Refused, with the first reason that applies: `unknown` (no such shortcut), `fixed`, `reserved` (also a press
with Ctrl or Meta), `invalid` (not a written form), `clash` — another shortcut in the same scope or a scope active at the same time already has
the key after resolving the row without this shortcut's entry; the answer names that shortcut (`other`, the
first in registry order), and the client says its name. Accepted: the entry is written; a key equal to the
shortcut's only default removes the entry instead. A reset removes one entry, or every entry of a known shortcut
(Reset all). Every other member of the row and every entry of an unknown id is kept (a newer client's shortcut).
The client merges its change into a fresh read of the row before writing (last write wins, `keyed/`).
