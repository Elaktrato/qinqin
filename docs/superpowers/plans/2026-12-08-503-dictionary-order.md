# #503 Dictionaries: the set order wins everywhere, cards show every dictionary in that order

Issue: [#503](https://github.com/Elaktrato/qinqin/issues/503). Branch `fix/503-dictionary-order` from `develop`.

The owner's decisions (issue text): the order set in Settings → Dictionaries wins in the reader popup, the browser
add-on, the entry page and on every card face; `short` (#373) never outranks it. Cards show every dictionary open, in
order, under its name, with no "Show n more" fold (sensitive senses keep theirs). Cards respect `hiddenDictionaries` and
`lookupHiddenDictionaries` in the card's own workspace and render structured content (`rich`) like the popup.

## Tasks

1. **The rule, tests first (seen red).** `docs/contracts/senses/display.json`: the two #373 cases that pinned "short
   first, the rest folded" change; new cases with a `dictionaryId` per sense (a short dictionary placed second stays
   second; a dictionary with only minor senses keeps its place; a dictionary's senses keep together at its first
   sense; sensitive units last, in the dictionary order). Web `lib/entry/senseDisplay.ts` and Go
   `lexicon.DisplaySenses` implement it; the Go fixture loader reads `dictionaryId`.
2. **Grouping.** `dictionaryGroups` (`lib/entry/entrySenses.ts`) orders groups by each dictionary's first sense in the
   input (the person's order), not by its first display unit: a dictionary whose only units are sensitive keeps its
   place on the entry page and on cards.
3. **Popup and add-on** (`features/reader/entryDisplay.ts`, `EntryCard.svelte`): the short-tag stripping for hidden
   dictionaries goes (nothing to strip any more); `firstVisible` shows the top dictionary's units (at most three),
   the rest in order behind "Show n more senses"; each dictionary's first unit carries its name once the list shown
   spans more than one dictionary. The add-on reuses `EntryCard`, so it follows.
4. **Cards** (`features/flashcards/cards/`): one card view of the person's dictionaries, `cardDictionaries(list,
   workspaceId, current)` (order, names, `hiddenDictionaries`, `lookupHiddenDictionaries` of the card's own workspace:
   the session's, `ctl.sessionWorkspaceId`, else the current one) and `cardSenses(entry, view)` (renamed, ordered,
   hidden dictionaries left out; all kept when that would leave none). `buildVocabFaces`, `buildReverseFront` and the
   writing prompt read it, so every face follows the order. `VocabGloss` carries the gloss's rich tree;
   `CardGlosses` renders it with `RichGloss`. Every card kind that shows the answer gets the `workspaceId` prop from
   `SessionCard`.
5. **Contracts and docs.** `senses/README.md` ("Short senses (#373)" rewritten, "Units, order and folding", "Where
   clients apply it"), `docs/contracts/CHANGELOG.md` entry, contract **162** (`ContractVersion`, the version fixture),
   `settings/dictionary-prefs.json` doc line (cards read the hide settings), the wiki (Reader, Searching-and-entries,
   Flashcards-study-sessions, Dictionary-data-model where they describe the order and the short rule), NEXT.md.
6. **e2e** (not run locally): `sense-display.spec.ts` gains a Japanese case: with the short-meanings pack moved last
   in Settings → Dictionaries' stored order (`dictionaryOrder`), the card back shows the JMdict meaning before it and
   no "more meanings" button.

## Rulings

- Ruling: the popup stays compact by showing **the top dictionary's units only, at most three** (`SENSES_VISIBLE`),
  and folding every lower dictionary behind "Show n more senses", revealed in order three at a time — the first
  meanings shown are always what the learner's first dictionary says, and a one-line pack placed first gives a
  one-line popup — cost if wrong: `firstVisible` fills up to three from the next dictionary (one function).
- Ruling: once the popup's list spans more than one dictionary, each dictionary's first sense starts with the
  dictionary's name (muted, like the part-of-speech chips), so a revealed JMdict sense is not mistaken for the
  monolingual dictionary's; with one dictionary nothing changes (the source line names it) — no new string — cost if
  wrong: the label is dropped.
- Ruling: the rule becomes **dictionary-aware** (optional `dictionaryId` per sense, absent = one dictionary): units go
  dictionary by dictionary, in the order each dictionary's first sense appears; inside one dictionary its everyday and
  short units in sense order, then its minor units; every sensitive unit after all of them, in the same dictionary
  order. Without this, a top dictionary that only has an archaic sense for a word would still drop below the next
  one — cost if wrong: the grouping is a few lines in each implementation.
- Ruling: `short` still names a one-line meaning: **the one gloss of a list** (`gloss`: starter sets, frequency lists,
  an entry's characters, counters) is the first short unit's first gloss when there is one, else the first everyday,
  else the first minor, else the first unit — the gloss the server lists gave before. Those lists have no person's
  order (the server picks one gloss for everyone) and a one-line gloss is what a list wants — cost if wrong: one
  function in Go (and its web twin).
- Ruling: hidden dictionaries on cards are **left out** with no button to reveal them (a card is an answer, not a
  reference; the full entry still has them); when every dictionary would be hidden, all are shown, as the popup does —
  cost if wrong: a reveal button like the popup's.
- Ruling: the reverse card's front and the writing card's prompt stay **plain text** (a short prompt, often a few
  words, where a picture or table would give the answer away or crowd the pad); rich content is rendered on the card
  backs (`CardGlosses`) — cost if wrong: RichGloss in two prompts.
- Ruling: the sensitive fold on cards keeps its existing label "Show n more meanings" (it now only ever holds slang,
  vulgar and derogatory meanings) — no string change — cost if wrong: a new label in three locales.
- Ruling: the AI example request and `GET /api/search`'s first gloss per dictionary follow the new unit order
  (stored dictionary order, no short first) — server lists that are not "the one gloss" have no reason to put a
  short line first — cost if wrong: one Go test each.
- Contract bump: the display rule is one every client follows, so contract **162** — origin/develop has 160 and
  origin/fix/490-client-500 (with #499) has 161.

## Tests changed by the decision

- `senses/display.json`: "会う: a short sense comes first and folds every other unit (#373)" and "a short sense's
  marked gloss is sensitive; minor and sensitive units fold behind the short unit too (#373)" — units now in sense
  order, nothing folded but the sensitive ones; `gloss` unchanged.
- `entryDisplay.test.ts` "shownSenses with a short sense (#373)": the short meaning no longer comes first, nothing
  folds; the hidden-dictionary case is moot (its expectation becomes the plain order).
- `cardView.test.ts` "shows the short meaning of a Japanese word and folds the full dictionary behind "more"
  (#373)": every dictionary open, in order.
- `server/internal/sentences/examples_glosses_test.go` "KeepsGlossesFoldedBehindAShortSense": the dictionary's gloss
  comes first.
- The version fixture and `ContractVersion` (160 → 162).

## Expected screenshot baselines

None of the baselines in `apps/web/e2e/screenshots/baselines` shows a popup with several dictionaries or a card back
with a short-meanings pack, so none should change. A card back whose entry has a rich (Yomitan) sense would, but the
baselines install no Yomitan dictionary.

## Execution record

- Red first: the five new `display.json` cases failed in Go and web before the rule changed; the sensitive-only
  dictionary group test, the popup's `firstVisible`/`dictionaryStart` tests, `cardDictionaries`/`cardSenses`, the hide
  settings and rich content on cards, the reverse front in the order, the card workspace's view on VocabCard and the
  writing prompt's order all failed before their change; green after.
- The popup's existing DOM tests (`EntryCard.dom.test.ts`: "shows everything by default", the lighter style's two
  numbered senses; `EntryCard.prefs.dom.test.ts`: the first meaning from the first dictionary) changed with the
  popup ruling: the second dictionary is behind "Show n more senses". Revealing hidden dictionaries now shows every
  sense at once (no second button), so that test is unchanged.
- `server/internal/api/sense_display_internal_test.go` "ListGlossesWithAShortSense": search hits list the
  dictionaries in stored order (the short dictionary second); the one gloss stays the short one.
- Local: full `apps/web` vitest (1205 files, 21,622 tests) and `npm run check` green; Go `lexicon`, `sentences`,
  `api`, `counters`, `dict` green; `node --test scripts/` green. The e2e case was type-checked (`tsc -p e2e`), not run.
