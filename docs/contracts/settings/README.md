# Settings: workspace settings keys and the user-global keyed rows

Two kinds of shared settings a second client reads and writes. Design:
`docs/superpowers/specs/2026-11-17-v040p-contract-gaps-design.md` (Q10; issue #109).

Fixtures:

- `workspace-settings.json` — `keys` (the key table below), `parse` (how the web reads each key from a
  workspace's `settings`; web: `lib/audio/settings.test.ts`, `lib/workspace/dictionaryVisibility.test.ts`,
  `lib/features/reader/displaySettings.test.ts`) and `merge` (`PUT /api/workspaces/{id}` with
  `{"settings": patch}` over a stored object; Go: `server/internal/api/contract_settings_test.go`).
  `"$string:n"` is a JSON string of n `x` characters.
- `core-rows.json` — the user-global rows `home-layout` and `activity-view` (a keyed row, `keyed/`)
  (web: `lib/widgets/layout.test.ts`, `lib/activity/viewPrefs.test.ts`).
- `widget-options.json` — the user-global row `widget-options` (a keyed row, `keyed/`): `row` (an example),
  `parse` (`value` → the heatmap layout read) and `write` (`stored` + `layout` → the row written) (web:
  `lib/widgets/options.test.ts`; Go: `cmd/qinqin/core_rows_test.go`,
  `internal/backup/widget_options_test.go`).
- `nav-layout.json` — the user-global row `nav-layout` (a keyed row, `keyed/`) (the phone navigation): `row` (an
  example), `defaults` and `oldDefault` (#356), `parse` (`value` → `{phone, bar}` read), `write` (`stored` +
  `change` → the row written), `parents` (a member's place) and `items` (visible section ids + `bar` → the bottom
  bar's items, the More rows and the current item; `bar: null` is the default pins) (web:
  `lib/frame/navLayout.test.ts`, `lib/frame/barItems.test.ts`; Go: `cmd/qinqin/core_rows_test.go`,
  `internal/backup/nav_layout_test.go`).
- `workspace-order.json` — the user-global row `workspace-order` (#398, a keyed row, `keyed/`): `row` (an example),
  `parse` (`value` → the order read), `write` (`stored` + `order` → the row written), `apply` (the server's list +
  the order → the list shown), `move` and `moveTo` (one place up or down, or to an index → the order written) (web:
  `lib/workspace/order.test.ts`; Go: `cmd/qinqin/core_rows_test.go`).
- `home-prompts.json` — the user-global row `home-prompts` (a keyed row, `keyed/`): `row` (an example), `snoozeDays`,
  `parse` (`value` → the stamps read), `write` (`stored` + `change` → the row written), `snooze` (is the level-check
  offer snoozed for a language at `now`) and `card` (which unseen milestones Home's card may name) (web:
  `lib/home/homePrompts.test.ts`; Go: `cmd/qinqin/core_rows_test.go`).
- `dictionary-prefs.json` — the workspace-settings keys `dictionaryOrder`, `dictionaryNames` and
  `lookupHiddenDictionaries` (#397, below): `parseOrder`, `parseNames`, `parseLookupHidden`, `label` (the name shown),
  `namePatch`, `rank` and `moveTo` (Settings → Dictionaries), `lookup` (the reader popup and hover lookup) and `entry`
  (the full entry) (web: `lib/workspace/dictionaryPrefs.test.ts`; Go: the backup remap, `backup/remap.json`).
- `romanisation.json` — the workspace-settings key `romanisation` (#284, below): `parse`, `shown` (the rule
  `isReadingShown`), `textType` (a plain reading string typed by its script), `languages` (the switches of a
  language, its profile's `romanisations`) and `patch` (web: `lib/languages/romanisation.test.ts`; Go:
  `internal/lang/romanisation_test.go`, the types against the profiles).
- `ipa-cards.json` — the workspace-settings key `ipaCards` (#745, below): `parse` and `readings` (which readings a
  card shows on its front and its back) (web: `lib/languages/ipaCards.test.ts`).
- `interface-language.json` — the workspace-settings key `interfaceLanguage` (#297, below): `parse` (settings → the
  workspace's own setting), `resolve` (workspace, account, browser and catalogues → the interface language) and
  `reminder` (the setting of a mail about several workspaces) (web: `lib/i18n/workspaceLanguage.test.ts`; Go:
  `internal/i18n/workspace_test.go`).
- `mastery-map.json` — the workspace-settings key `masteryMap` (#163, below): `parse`, `resolve` (the grading a
  language and its installed packs give a stored setting), `studySet` (the levels of a pack the map shows) and
  `patch` (web: `lib/stats/mapGrading.test.ts`; Go: `internal/levels/mastery_map_test.go`, the default packs against
  the bundled level packs).
- `tones.json` — the workspace-settings key `tones` (#300, below): `parse`, `languages` (where Settings shows the
  switches: the profiles with tones) and `patch` (web: `lib/exercises/toneSettings.test.ts`; Go:
  `internal/lang/tone_settings_test.go`, the languages against the profiles).

## Workspace settings

Every workspace carries one JSON object `settings` (`GET /api/workspaces`, the pull v2 `workspaces`
collection). Keys in use:

| Key | Shape | Default (absent or malformed) | Owner (web) | Written by |
| --- | --- | --- | --- | --- |
| `reader` | object | `reader/display-settings.json` (its own parse rules; not repeated here); `writingModes` per book: `reader/vertical.json` | `features/reader/displaySettings.ts` | reader display options |
| `hiddenDictionaries` | array of dictionary ids | none hidden; only positive integers count, others are ignored, duplicates collapse; anything but an array hides nothing | `dictionaryVisibility.ts` | the dictionary visibility switches |
| `dictionaryOrder` | array of dictionary ids | the server's order; only positive integers count, each once; dictionaries it does not name follow in the server's order; see `dictionary-prefs.json` | `workspace/dictionaryPrefs.ts` | Settings → Dictionaries and packs (drag, move up/down) and a dictionary's page (position), the whole list |
| `dictionaryNames` | object: dictionary id (decimal string) → name | none: the pack's name; a key that is not a canonical positive id, or a name that is not a string, blank or over 80 characters, is ignored; trimmed; see `dictionary-prefs.json` | `workspace/dictionaryPrefs.ts` | a dictionary's page (a name at a time, by merge patch; `null` removes it) |
| `lookupHiddenDictionaries` | array of dictionary ids | none left out; the `hiddenDictionaries` id rule | `workspace/dictionaryPrefs.ts` | a dictionary's page, "In the reader and hover lookup" |
| `audioAutoplay` | boolean | `false` (anything but a boolean) | `audio/settings.ts` | audio settings |
| `audioDeviceVoice` | boolean | `true` (anything but a boolean) | `audio/settings.ts` | audio settings |
| `gradeHaptics` | boolean | `true` (anything but a boolean) | `native/haptics.ts` | Settings > Study > Feedback |
| `hints` | object: hint kind → card kind → `always` \| `hint` \| `never` | per cell the default of `cards/hints.json` (absent, unknown or invalid cells included) | `features/flashcards/face/hints.ts` | Settings > Study > Hints (a cell at a time, by merge patch) |
| `starter` | object `{enabled: boolean, scope: "base" \| "all"}` | `enabled` false and `scope` `base`, member by member (anything but a boolean, or a scope that is neither, is the default) | `starter/starter.ts` | Settings > Study > Starter mode; Home's Starter offer |
| `visualAids` | object: aid (`pictures`, `toneColors`, `toneContour`, `anatomy`, `grammarDiagrams`, `wordMaps`, `pitchAccent`) → boolean | each switch alone: `true` (absent, not a boolean, unknown members ignored; `toneContour` is `false` when only `toneColors: false` is stored); see `aids/visual-aids.json` | `aids/visualAids.ts` | Settings > Study > Visual aids (a switch at a time, by merge patch) |
| `romanisation` | object: romanisation type (`pinyin`, `bopomofo`, `romaji`) → `always` \| `never` | each type alone: `always` (absent, unknown or invalid members ignored); see `romanisation.json` | `languages/romanisation.ts` | Settings > Study > Romanisation (a type at a time, by merge patch) |
| `ipaCards` | `back` \| `never` | `back` (absent or unknown values too); see `ipa-cards.json` | `languages/ipaCards.ts` | Settings > Reading aids > IPA on cards (a language whose profile has `ipa`: Portuguese, Spanish, English) |
| `grammarLanguage` | string: a language code (its lower-case primary subtag is read) | absent (or not a code): the workspace's meaning language, else the interface language, each only when a grammar pack offers it; see `grammar/explanation.json` | `features/grammar/explanation.ts` | Grammar page > Explanations in (when the language's lessons come in more than one explanation language, #766) |
| `script` | string `"simplified"` or `"traditional"` | `"simplified"` (anything but `"traditional"`); Chinese workspaces only, other languages ignore it | `languages/hanScript.ts` | Settings > Reading aids > Chinese characters; the Chinese course's `choice: "script"` note |
| `setupStart` | boolean | `false` (anything but `true`) | `starter/startOffer.ts` | Setup step 2 (where you start) sets it when the answer was acted on ("new", or "some" with a level declared); Home's start offer then leaves out "Find my level first" and "I know some already" |
| `interfaceLanguage` | string: a language tag (`i18n/language-tags.json`, not empty) | absent: the account's interface language (`""`, `null`, a malformed tag or any other value reads the same); see `interface-language.json` | `i18n/workspaceLanguage.ts` | Settings > Workspaces > Interface language (`null` clears it) |
| `masteryMap` | object `{grading, includeOutside, levels}` | each member alone: the language's default grading, `includeOutside` false, every level; see `mastery-map.json` | `stats/mapGrading.ts` | Stats → Characters (a member at a time, by merge patch) |
| `tones` | object `{showSandhi: boolean, gradeSpoken: boolean}` | `showSandhi` true, `gradeSpoken` false, member by member (anything but a boolean is the default); see `tones.json` | `exercises/toneSettings.ts` | Settings > Study > Tones (a switch at a time, by merge patch; Chinese workspaces) |
| `dictation` | object `{slow: boolean, freeReplays: integer}` | `slow` false, `freeReplays` 3, member by member (anything but a boolean is false; a finite number is rounded half up and clamped to 0–10, anything else is 3); see `cards/dictation.json` `settings` | `features/flashcards/cards/dictation.ts` | Settings > Study > Dictation (a member at a time, by merge patch) |
| `writing` | object `{answer: "draw" \| "type"}` | `answer` `"draw"` (anything but `"type"`); see `cards/writing-typed.json` `settings` | `features/flashcards/cards/writingTyped.ts` | Settings > Study > More study options > Writing cards (languages with writing cards: Chinese, Japanese) |
| `conjugation` | object `{families: {<family>: boolean}}` | each family alone: its default for the workspace's language, Japanese `conjugation/families.json` (polite, polite-past, negative, past, te-form on; the rest off), German, Spanish, Portuguese, Russian and Lithuanian the tenses of `conjugation/tables.json` `families`, Korean its `korean` families (polite and formal on, connective off); not a boolean, unknown members ignored; see `conjugation/settings.json` | `exercises/conjugationSettings.ts` | Settings > Study > Conjugation (a family at a time, by merge patch; Japanese, Korean and table-language workspaces) |
| `readNext` | object `{target: integer}` | `target` 95; a finite number is rounded half up and clamped to 90–98, anything else is 95; see `readnext/target.json` | `features/reader/readNext/target.ts` | the Read next section of the library (#183, by merge patch) |
| `readAloud` | object `{rate: number, shadowing: boolean}` | `rate` 0.9, snapped to the nearest of 0.6, 0.75, 0.9, 1, 1.25 (anything but a finite number is 0.9); `shadowing` false (anything but a boolean), member by member; see `reader/read-aloud.json` | `features/reader/readAloud.ts` | the reader's read-aloud bar (#232, a member at a time, by merge patch) |
| `aiVoice` | object `{enabled: boolean, provider: string, model: string, voice: string, speed: number}` | `enabled` false (anything but `true`; the owner's "off by default"), `provider`/`model`/`voice` `""` (anything but a string; trimmed; over 200 characters reads as `""`), `speed` 1 snapped to the nearest of 0.75, 0.9, 1, 1.25 (ties to the slower; anything but a finite number is 1), member by member; on = enabled with a provider; see `audio/ai-voice.json` | `audio/aiVoice.ts` | Settings > Workspaces > Audio > AI voice (#301, a member at a time, by merge patch) |
| `features` | object: core feature id → boolean | none: every feature follows the account's switch (`GET /api/features`); each member alone, anything but a boolean follows the account, anything but an object reads as none; see `features/switches.json` `workspace` | `features/workspaceSwitches.ts` | Settings → Features, "Applies to" the workspace (a switch at a time, by merge patch; the account's value writes `null`) |
| `practiceDrills` | object: drill id → boolean | none: every drill that applies shows; `false` hides a drill in this workspace's Practice list and weakest round, anything else (or a drill not named) shows; anything but an object reads as none; see `drills/switches.json` | `features/practice/drillSwitches.ts` | Setup (study goals, every drill of the workspace's language at once) and Settings → Features, Practice drills (a drill at a time, by merge patch; showing writes `null`) |
| `naturalVoice` | string `"female"`, `"male"` or `"off"` | `"female"` (anything else); `"off"` is "Device voice only"; see `speech/README.md` | `audio/settings.ts` | Settings > Workspaces > Audio > Natural voice (from the server), shown only when the server offers it for the workspace's language |

Readers ignore keys they do not know, and a writer never removes them: clients change settings only by a
**merge patch**, never by writing the whole object. A restore remaps the dictionary ids of `hiddenDictionaries`, `dictionaryOrder`, `lookupHiddenDictionaries` and
`dictionaryNames` (`backup/`).

**Merge** (`PUT /api/workspaces/{id}` `{"settings": patch}`; also `name`; at least one of the two; no other
member): the patch must be a JSON object and is merged into the stored object by RFC 7396 (SQLite
`json_patch`): a member replaces the stored value, a new member is added, a `null` member deletes its key, an
object value is merged recursively, an array or scalar value replaces. `{}` changes nothing (the stamp still
moves). The **merged** object (the bytes of its JSON text) may be at most 64 KiB (`maxSettingsBytes`): above
it the answer is 413 `too_large` and nothing changes; deleting keys in the same patch makes room. A
non-object patch, and `settings: null` without a name, are 400 `bad_request`. Unknown and foreign workspaces
are 404 `workspace_not_found`. The request body itself is at most 16 KiB (`maxWorkspaceBody`): above it the
answer is 413 `too_large` and nothing changes — a settings object larger than one request is built by several patches.

Before the merge the server decodes the patch into a JSON object and encodes it again (Go `map[string]any`):
members come out in alphabetical order, numbers pass through a 64-bit float (an integer above 2^53 loses
precision), and `<`, `>`, `&` are escaped as `\u003c`, `\u003e`, `\u0026` — six bytes each toward the 64 KiB cap.
Compare stored settings as JSON values, never as text.

## Show IPA on cards (`ipaCards`, #745)

A language whose profile has `ipa` (`languages/profiles.json`: Portuguese, Spanish since #207, English since contract 301) shows its words' IPA readings on a card
with the answer only (`back`, the default) or not at all (`never`). On a card's front an IPA reading is never shown and
never a hint, whatever the mode (`cards/hints.json`); the word page and the lookup popup always show it. German's IPA
stays a plain reading (its profile has no `ipa`). One rule, `cardReadings` (`languages/ipaCards.ts`), for every card.

## Hidden romanisation (`romanisation`, #284)

A learner may hide each romanisation of the workspace's language: **romaji** (Japanese), **pinyin** and
**bopomofo** (zhuyin; Chinese), each on its own: `{"romanisation": {"pinyin": "never"}}`. Modes `always` (the
default) and `never`; each member is read alone and anything else is `always`. The types with a switch are the
profile's `romanisations` (`languages/profiles.json`); kana, on, kun and pack-defined types are never hidden.

- **One rule** (`isReadingShown(type, prefs)`): a reading is shown unless its (trimmed, lower-cased) type is a
  romanisation whose mode is `never`. The server keeps deriving and sending every reading (`internal/lang`); only
  the client hides them. Searching by romaji or pinyin and typing through the IME are unchanged.
- **Plain reading strings** (a word list's reading, a sentence's reading line, a book's own ruby) are typed by their
  script (`readingTypeOfText`): Bopomofo letters are `bopomofo`, Latin letters the language's Latin romanisation
  (`pinyin` in Chinese, `romaji` in Japanese), anything else (kana, hanzi) is not romanisation.
- **Asking counts as a hint**: on a flashcard a hidden reading is the last hint step (`cards/hints.json`, kind
  `romanisation`); the kana trainer shows a hidden romaji on tap or behind its hint control.
- Where it applies (every client): the entry page, search results, the lookup popup and sheet, the reader's
  readings and ruby, word lists, the stats tooltip, every flashcard kind, Starter mode, grammar examples, the
  writing-system trainer, and every new screen. Tone colours (`visualAids`) and furigana (`reader.readings`,
  `reader.bookRuby`) keep their own switches.

Ruling: Android reads `romanisation` with the same rule and fixture, and writes one type at a time by merge patch —
cost: none.

## Interface language per workspace (`interfaceLanguage`, #297)

A workspace may choose its own interface language: `{"interfaceLanguage": "de"}`. Without one it uses the account's
(`me.interfaceLanguage`, `i18n/README.md`), which without one follows the browser or device.

- **The setting that applies** (`resolve`): in a workspace, its own setting, else the account's; outside a workspace
  (signed out: the browser; an account with no workspace yet) the account's. That setting, else the browser's or
  device's languages, is negotiated by `i18n/negotiate.json` against the catalogues that exist. A tag without a
  catalogue is English, not the account's language (as for the account setting).
- **Choices:** a client offers "use my account setting" (the key removed: `null` in the merge patch) and one choice
  per interface catalogue it has. Readers treat `""` and any value that is not a well-formed tag as "use my account
  setting"; the server stores the key like any other and validates nothing.
- **Web:** the catalogue is chosen once per page load, before the app mounts (`i18n/README.md`), from a mirror in
  localStorage: per workspace the workspace's own setting (`qq.interfaceLanguage.workspace.<id>`, removed when it has
  none), and the account's resolved language (`qq.interfaceLanguage`). A start in a remembered workspace (offline
  too) opens in its language. Switching to a workspace with another language, or changing the setting, reloads once,
  under the guard of the account setting: only when the next start would pick the language, its catalogue differs
  from the running one, and no language reload happened at this start. Settings → Account and Admin are in the same
  page load and keep the running language. Android is the web app and follows the same rule.
- **Server text** (`reminder`): a reminder mail counts every workspace with live facts (`reminders/`). Each one's
  applying setting is taken; when they all agree that one is used, else (or with none) the account's. Every other
  mail and page (account mails, the unsubscribe page) uses the account's. The mail catalogue negotiates it as before.

Ruling: one key in the workspace's settings, not a keyed row or a column — it syncs, merges and backs up with the
other per-workspace preferences — cost: no server-side validation on write.
## The mastery map's grading (`masteryMap`, #163)
The character map (Stats → Characters) goes by **one grading** per workspace:
`{"masteryMap": {"grading": "pack:hsk-chars", "includeOutside": false, "levels": {"hsk-chars": [0, 1, 2]}}}`.
- **`grading`**: a built-in grouping of the language (`ja`: `grade`, `freq`, `strokes`; `zh`: `common`, `hkgrade`,
  `strokes`) or an installed level pack of the language as `pack:<packId>` (never `hsk-mini`, `jlpt-mini` or
  `joyo-grades`, which is the built-in `grade`). Anything else, or a pack that is not installed, is the **default**:
  the first installed pack of `defaultPacks` (`zh`: `hsk-chars`, `hsk-words`; `ja`: `jlpt-kanji`), else the first
  installed pack whose id starts with `defaultPackPrefix` (`hsk-`, `jlpt-`), else the language's first built-in
  (`common`, `grade`).
- **`includeOutside`** (default `false`): with a pack grading, off shows only the characters of the pack's levels (the
  map, its "X of Y learned" counts and the stage bars); on, every other character of the language joins as a last
  section "Outside <grading>". A built-in grouping always shows every character in its own sections.
- **`levels`**: the study set per pack, the level `ord`s to show; absent means every level. Ords the pack no longer
  has are ignored, and a set that keeps none is every level. A character belongs to one level by the scheme rule (its
  own glyph first, then a variant form, lowest level first); a character whose level is not in the set is not shown.
- Ids are pack ids and level ords, never database ids, so the setting needs no remap on restore.
- The map's Level select (a browse focus, remembered per device) narrows within the study set: all study levels, one
  of them, or "Outside" while it is included.
- It is the map's only: level sessions, the level check, courses and the Home widget "Characters" ignore it.
Writes are merge patches of one member (`patch`); "every level" deletes the pack's set (`null`).
Ruling: Android reads `masteryMap` with the same rule and fixture — cost: none.
## Tone sandhi (`tones`, #300)
Two switches per workspace for tone exercises (the Tones card, the tone-pair drill #180), steering the rules of
`tones/` (citation and spoken tones):
- **`showSandhi`** ("Show tone sandhi", default `true`): an answer shows a sandhi syllable's spoken tone beside its
  citation tone (`bù → bú`). `false`: sandhi is never shown, only citation tones.
- **`gradeSpoken`** ("Grade spoken tones", default `false`): grade the spoken tones only. `false`: a syllable is
  right with its citation tone or its spoken tone.
Each member is read alone; anything but a boolean is its default. Settings shows them for a language whose profile
has tones. Clients that do not know the key grade citation tones only, as before.

## User-global keyed rows

All are keyed rows (`keyed/`) with `workspaceId: null` (one per user, shared by every device,
last write wins; `sync/`).

**`home-layout`** — `{"version": 1, "widgets": [widget id, ...]}`: the home widgets in order.

- Read (`parseLayout`): an object with an integer `version` ≥ 1 and an array `widgets`; entries that are not
  non-empty strings are dropped; a **newer version is read leniently** (its string ids count). Anything else
  (or no row) is no layout: the default `defaultLayout` (`course-continue` (#225), `activity-heatmap`,
  `flashcards-summary`, `daily-goal`, `study-plan` (#226), `weekly-summary`) applies; a widget that has nothing to show
  (no course for the language, no exam target) renders nothing. An empty list stays empty.
- Show (`resolveLayout`): stored ids in order, each once (first position wins), skipping ids that are
  unknown, unavailable (feature off, another language) or not on the surface. Skipped ids **stay stored**.
- Write (`serializeLayout`): always `version: 1` with the ids as given.
- Widget ids the web registry knows (`widgets`), in registry order (the core widgets, then each feature's in the
  feature order, #295): `daily-goal`, `weekly-summary`, `flashcards-summary`, `word-states`, `reading-time`,
  `scripts-progress`, Courses' `course-continue` (#225), then Stats' `activity-heatmap`, `character-map-summary`, `summary-numbers`, `reviews-per-day`, `review-forecast` (#304).

Ruling: Android shares `home-layout` with the web (one per user) and keeps every widget id it does not know
stored, in place — a per-platform key would be a new row type and the web already keeps unknown ids — cost: a
widget only one platform has occupies a slot the other skips.

**`activity-view`** — `{"version": 1, "scope": "workspace" | "all"}`: the heatmap's scope. Every activity type
counts (the per-type filter and its `hidden` list are gone, contract 218).

- Read (`parseActivityView`): only `version: 1` objects are read (any other version, or no row, is the
  default `{scope: "workspace"}`); an unknown scope is `workspace`; a `hidden` member an older client wrote is
  ignored.
- Write: `{version: 1, scope}`.

Ruling: Android writes `activity-view` with `version: 1` only — cost: none.

**`widget-options`** — `{"version": 1, "activity-heatmap": {"layout": "garden" | "month" | "week"}}`: options of
individual home widgets, one member per widget id. Today only the activity heatmap has one: its home layout
(Garden grid, Month calendar, This week; design §9 "Home"). No row = `garden`.

- Read (`parseWidgetOptions`): an object with an integer `version` ≥ 1; a **newer version is read leniently**
  (its `activity-heatmap.layout` counts when it is one of the three). A non-object row, a missing or
  non-integer `version`, a version below 1, an `activity-heatmap` that is not an object or an unknown layout
  reads as `garden`. Other members (top-level and inside `activity-heatmap`) are ignored for reading.
- Write (`withHeatmapLayout`): the stored object with only `activity-heatmap.layout` replaced. **Every other
  key is kept**, top-level and inside `activity-heatmap`; `version` is kept when it is an integer ≥ 1, else 1;
  a non-object row is replaced by a fresh version 1 row; an `activity-heatmap` that is not an object is
  replaced by `{"layout": …}`.
- Re-read before write (`saveHeatmapLayout`): a writer reads the row fresh (`find`) right before it `put`s, and
  applies its change to that copy, never to the copy it loaded with the page — so keys another device wrote
  meanwhile survive. Last write wins between two writes that race.
- Stats keeps the garden grid; the layout applies to the home page only (until #105 decides Stats).
- The server stores the row like any user-global keyed row (no code of its own); a restore brings it back
  unchanged.

Ruling: `widget-options` is a row of its own, not a member of `home-layout`, because the `home-layout` writer
rewrites the whole row (`serializeLayout`) and would drop added fields — cost: one more row per user.

Ruling: Android reads and writes `widget-options` the same way (lenient read, unknown keys kept, re-read before
write) — cost: none.

**`nav-layout`** — `{"version": 1, "phone": "bar" | "drawer", "bar": [section id, ...]}`: the phone frame's
navigation (below 720 px) and the sections pinned to its bottom bar, in order. Design:
`docs/superpowers/specs/2026-11-22-phone-bottom-bar-design.md` (issue #188) and the v0.11.0 redesign §8 (#356).
No row = `{phone: "bar", bar: ["study", "reader", "search", "stats", "community"]}` (the five places). Desktop and
tablet widths ignore it (the desktop top bar shows the same places as icons). Section ids are the frame's
(`lib/frame/sections.ts`) and keep their meaning, so stored pins do too:

- the **places**: `study` (Study), `reader` (Read), `search` (Dictionary), `stats` (Progress), `community`
  (Community); Study shows while one of its members does, Community always;
- `home` (Home: the logo; in the bar only when pinned);
- the **members** of Study (`parents`): `flashcards`, `practice`, `grammar`, `scripts`, `courses`, `journal` — a
  core feature's slug, shown by its feature switch and language rule; on the bar only when pinned or under More;
- any other id (a plugin's section): top level, like a place.

- Read (`parseNavLayout`): an object with an integer `version` ≥ 1; a **newer version is read leniently** (its
  `phone` and `bar` count). A non-object row, or a missing, non-integer or below-1 `version`, is the defaults.
  `phone` other than `"bar"` or `"drawer"` (missing, unknown, not a string) is `"bar"`. `bar`: only non-empty
  strings count, each once (the first wins); a missing or non-list `bar` is the default pins; an empty list stays
  empty. **The old default** (`oldDefault`: exactly `["home", "flashcards", "reader", "search"]`, the #188 default
  that rows written by its editor hold) reads as the new default (#356): only people still on the old default
  move; every other stored bar is kept as it is.
- Show (`barItems`, the `items` cases): pins count when the section is visible; ids not visible (switched off,
  unknown) are **skipped and stay stored**, so they return in their place when the section does. The bar's list is
  the visible pins in their order, then the unpinned **top-level** sections (the places, a plugin's section) in
  frame order, Home excepted. At most **five items**: five or fewer are all shown and there is no More. Otherwise
  the first **four**, then **More**, whose rows are the rest of the list, then the unpinned members in frame order.
  The current item is the current section's own item, else its place's (a member's page marks Study), else More
  when the section or its place is one of its rows, else none (Settings, Sources, the account pages; Home when it
  is not pinned).
- Write (`withNavLayout`): the stored object with only the changed members (`phone`, `bar`) replaced. **Every
  other key is kept**; `version` is kept when it is an integer ≥ 1 (so a newer version is never written back as
  1), else 1; a non-object row is replaced by a fresh version 1 row. A member not changed is not added (changing
  only `phone` on no row writes no `bar`, which keeps reading as the default pins). The written `bar` holds
  non-empty strings, each once.
- Re-read before write (`saveNavLayout`): like `widget-options`, a writer reads the row fresh (`find`) right
  before it `put`s. Last write wins between two writes that race.
- The server stores the row like any user-global keyed row (no code of its own); it syncs, and a restore brings
  it back unchanged.

Ruling (#356): an unpinned place still shows after the pins — the places are the frame's own navigation, and a
bar without one would leave its pages reachable only through the side menu or the desktop — cost: switching a
place's "In the bar" off moves it to the end rather than out.

Ruling (#356): only a bar exactly equal to the old default moves to the new one, on read; nothing is rewritten on
the server — cost: a person who deliberately chose those four pins gets the five places (the editor's Reset and
pins bring theirs back in two taps).

**`workspace-order`** (#398) — `{"version": 1, "order": [workspace id, ...]}`: the person's order of their
workspaces, which the workspace switcher sheet (phone), the workspace menu (desktop), the side menu and Settings →
Workspaces follow. No row = the server's order (`GET /api/workspaces`).

- Read (`parseWorkspaceOrder`): an object with an integer `version` ≥ 1 (a newer version is read leniently);
  `order`: positive integers only, each once (the first wins); anything else is the empty order.
- Apply (`applyWorkspaceOrder`): the ordered ids that still exist, in order, then every other workspace in the
  server's order (a new workspace goes last; a deleted one drops out). The selection's fallback (no or a stale
  stored workspace) is the first workspace in this order.
- Move (`moveWorkspace`, `moveWorkspaceTo`): from the list shown, one place up or down (clamped at the ends) or to an
  index (the drag screen of #366); the whole order is written.
- Write (`withWorkspaceOrder`): the stored object with `order` replaced, every other key kept, `version` kept when
  it is an integer ≥ 1; re-read before write (`saveWorkspaceOrder`), last write wins.
- The server stores it like any user-global keyed row; it syncs. A restore brings it back unchanged; restored
  workspaces get new ids, so their order falls back to the server's order.

Ruling: a keyed row, not a column or a route — the order is the person's view, not the workspace's; the keyed
store already syncs and backs up user-global rows — cost: ids are not remapped on a restore (above).

Ruling: Android reads and writes `workspace-order` the same way — cost: none.

Ruling: Android reads and writes `nav-layout` the same way (its phone frame follows `phone` and `bar`; lenient
read, unknown keys kept, re-read before write) — cost: none.

**`home-prompts`** (owner request 2026-12-08) — `{"version": 1, "levelCheck": {"zh": "2026-12-08T09:30:00.000Z"},
"milestonesHiddenAt": "2026-12-08T09:30:00.000Z"}`: when the person last dismissed Home's two prompts. No row = never.

- `levelCheck`: workspace language → when the level-check offer's "Not now" was chosen. The offer stays away for
  **30 days** (`snoozeDays`) in every workspace of that language, on every device; a stamp ahead of the clock (another
  device) counts as now-or-later and snoozes too. Another language's check is offered on its own.
- `milestonesHiddenAt`: when the milestones card's "Hide" was chosen, in any workspace. Home's card names only unseen
  milestones reached after it (`milestones/README.md`, "What is shown").
- Read (`parseHomePrompts`): an object with an integer `version` ≥ 1 (a newer version is read leniently); a stamp is
  a non-empty string that parses as a date (RFC 3339), anything else is no stamp; `levelCheck` members with an empty
  language drop.
- Write (`withHomePrompts`): the stored object with the changed stamps, **never moving a stamp back** (the later of
  stored and new wins), every other key kept, `version` kept when it is an integer ≥ 1, else 1; re-read before write.
- The web also keeps the last known row on the device (localStorage `qinqin.homePrompts.<userId>`): a dismissal lands
  there first and the next successful read writes what the row lacks back into it.
- The server stores it like any user-global keyed row (no code of its own); it syncs and a restore brings it back.

Ruling: one synced row, not localStorage per workspace (the old level-check key `qinqin.levelcheck.dismissed.<id>`,
read once more and turned into a snooze) — a dismissal must hold across workspaces and devices — cost: one more row
per user, holding only time stamps and language codes the server never reads.

Ruling: Android reads and writes `home-prompts` the same way — cost: none.

**`appearance`** — the person's theme, accent and adjustments: a third user-global keyed row, specified
with the themes in [`themes/README.md`](../themes/README.md) ("The `appearance` row", fixture `themes/appearance.json`).

## The person's dictionaries (`dictionaryOrder`, `dictionaryNames`, `lookupHiddenDictionaries`, #397)

Per workspace and per person, synced and backed up with the workspace; nothing changes a dictionary for anyone else
(server, group and personal dictionaries alike; the pack's own name stays on Sources, the licence notes and the
admin's lists).

- **Order:** the entry groups its meanings by dictionary in this order, each named; the reader popup and hover lookup
  list their senses in it, so the first meaning is the first dictionary's. Dictionaries the order does not name
  follow in the server's order. A move writes the whole order of the dictionaries shown, then the stored ids of
  dictionaries not shown (another language's, an uninstalled one), so a reinstall keeps its place.
- **Names:** shown instead of the pack's name on the entry, the popup and in Settings. An empty name removes the
  member (`null` in the merge patch).
- **In the reader and hover lookup** (`lookupHiddenDictionaries`): off leaves the dictionary's senses out of the
  popup; the full entry keeps them. A lookup it would leave empty keeps them. "Use this dictionary" stays
  `hiddenDictionaries` (its senses fold behind a button everywhere).

Ruling: three keys beside `hiddenDictionaries` rather than one object — the order was already read by the entry
(#361), and each member is written alone by merge patch — cost: three remap rules instead of one.
