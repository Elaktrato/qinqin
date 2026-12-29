# Translating qinqin

qinqin's interface speaks English, German, Spanish, French, Italian, European Portuguese (`pt`), Russian, Croatian, Japanese, Korean, Lithuanian, Malay, Simplified Chinese (`zh-Hans`) and Traditional Chinese (`zh-Hant`). Every string the web app shows comes from one message catalogue, so adding a language is a new catalogue folder and a reviewed translation — no code changes. Each person chooses their language in Settings → Language (**All workspaces**, Interface language; "Browser default" follows the browser), and each workspace may choose its own on the same screen (**In this workspace**; "Use my account setting" is the default); the server's mails follow the same settings. The exact rules are `docs/contracts/i18n/README.md`; this page is the translator's summary.

## Adding a language

1. Copy the folder `apps/web/src/lib/i18n/messages/en/` to `messages/<lang>/` (a language tag such as `de`, `zh-Hans`, `pt-BR`), replace its `index.ts` with a copy of `messages/de/index.ts`, and translate the values by hand. The catalogue is one file per key area (`admin.json` holds the `admin.*` keys, written out in full, as in `en/`), so a translator can work area by area. Keep every `{argument}`, every `<tag>…</tag>` and the plural structure (`{count, plural, one {…} other {…}}`, with the plural categories your language uses). `messages/notes/` (one file per area, like the catalogues) explains keys whose context is not obvious. A key you leave out falls back to English, key by key, so a half-translated language stays usable. Create `docs/i18n/<lang>/reviewed.json` holding `{}` (no string checked by a person yet; a test looks for it), beside the language's `GLOSSARY.md` and `REVIEW.md`.
2. Nothing to register in code: the folder is the registration. The list of interface languages is the catalogue folders with an `index.ts` (`catalogueLanguages` in `apps/web/src/lib/i18n/negotiate.ts`), so the new language is negotiable and appears in both language settings (Account and Workspaces) once the folder is there.
3. Run the catalogue test (`npx vitest run src/lib/i18n` in `apps/web`): it checks that every key exists in English with the same arguments and tags, that every plural has exactly your language's CLDR categories, and that no retired key is used. The pseudo-locale test shows any text that is still hard-coded English.
4. Mails: copy `server/internal/mail/messages/en.json` to `<lang>.json` in the same folder and translate the subjects and bodies (reset link, sign-in code, second-step code, address confirmation, test mail, address changed); `go test ./internal/mail` checks them. A subject never contains the code or the link.
5. Android: generate `values-<lang>/strings.xml` with the reference converter (from `apps/web`): `node scripts/i18n-android.mjs src/lib/i18n/messages/<lang> src/lib/i18n/messages/en src/lib/i18n/messages/notes > values-<lang>/strings.xml`. A tag with a script gets Android's `b+` folder name: `zh-Hans` is `values-b+zh+Hans`.

Each translated language keeps a glossary, a review history and a per-string review record in `docs/i18n/<lang>/` (`GLOSSARY.md`, `REVIEW.md`, `reviewed.json`).

No machine bulk translation is committed unreviewed: by someone who reads the language, or, where nobody is available, by agents acting as native teachers, which the language's `docs/i18n/<lang>/REVIEW.md` then says plainly (German, Spanish, French, Italian, Portuguese, Russian, Croatian, Japanese, Korean, Lithuanian, Malay, Simplified and Traditional Chinese have only agent reviews so far). Product names, dictionary and pack names, licences, attributions and book data are never translated.

## Translating and reviewing through pull requests

Translations come in as pull requests into `develop`, like any other change, and cost nothing to run: CI checks every one with the catalogue tests, and a maintainer merges it.

1. Read the language's `docs/i18n/<lang>/GLOSSARY.md` first: it fixes the recurring terms (and the tone, such as `tú` in Spanish or `ti` in Croatian).
2. Find what needs a person. From `apps/web`, `node scripts/i18n-review.mjs list <lang>` lists each string with its English, its translation and the translator note (`--area study` narrows it, `--state agent` or `--state edited` picks a state, `--csv` gives a sheet). `status` shows how far every language is.
3. Edit `apps/web/src/lib/i18n/messages/<lang>/<area>.json` (and `server/internal/mail/messages/<lang>.json` for the mails). Without git, GitHub's pencil button on a file edits it in the browser and opens the pull request for you, from a fork if you cannot push here. Keep every `{argument}` and `<tag>`, give each plural exactly your language's categories, and keep the file's layout (tabs, keys sorted; a test holds every catalogue to it, so a diff shows only the strings that changed).
4. Open the pull request into `develop`, titled like `i18n(es): study area reviewed`. CI runs the catalogue tests, which say when an argument, a tag or a plural is off; `npx vitest run src/lib/i18n` in `apps/web` runs them before you push.

A reviewer who reads the language reviews such a pull request on GitHub as usual: comment on a line, suggest a change, approve. Strings a person checked without changing them (an agent translation that was already right) are recorded in the same pull request with `node scripts/i18n-review.mjs mark <lang> --by "<name>" --keys …` or `--area …` (below), so the record arrives with the review. Once a person's translation pull request is merged, the maintainer records what it changed under the translator's name with `mark … --changed-since <merge>^1 --to <merge>`.

A new language that starts this way is a pull request that follows "Adding a language" above: the area files with an `index.ts`, its mail and Android files, and its `docs/i18n/<lang>/` folder.

## Which strings a person has checked

`docs/i18n/<lang>/reviewed.json` records, per key, that a person who reads the language checked it: a 10-digit hash of the English and of the translation they checked, their name and the date. Everything else is agent work. A record goes stale on its own when either text changes, so nothing has to be cleared by hand. Each string is in one of five states:

| State | Meaning |
| --- | --- |
| `missing` | No translation; the English shows. |
| `agent` | Translated, but no person has checked it. |
| `english-changed` | Checked, but the English changed since: check the translation still fits. |
| `edited` | Checked, but the translation changed since: check the new text. |
| `checked` | A person checked this English and this translation. |

From `apps/web` (mails count with the web strings):

```sh
node scripts/i18n-review.mjs status                       # counts per language and state
node scripts/i18n-review.mjs list es --area study         # what still needs a person, with English and notes
node scripts/i18n-review.mjs list es --state edited --csv > es.csv   # a sheet to review outside git
node scripts/i18n-review.mjs mark es --by "Ana" --area study         # record an area as checked by Ana
node scripts/i18n-review.mjs mark es --by "Ana" --keys study.a,study.b
node scripts/i18n-review.mjs mark es --by "Ana" --changed-since origin/develop   # what this branch changed
node scripts/i18n-review.mjs mark es --by "Ana" --changed-since <merge>^1 --to <merge>   # what a merged pull request changed
```

`--changed-since <ref>` compares with where the current branch left `<ref>` (their merge base), so commits only `<ref>` has do not count, and a ref git does not know is an error. When a person's translation pull request is merged, record it with `--changed-since <merge>^1 --to <merge>` (the merge commit) and the translator's name: `--to` counts only what that merge brought, and only strings that still read as it left them, against the same English; a string whose English changed after it was translated (the branch merged an English change in) is left out until someone checks it against today's English. The catalogue tests check that every record is well formed and names only English keys; a renamed or retired key must leave the record in the same change.

## The message format

A small subset of ICU, so the web, Android and the Go mail formatter agree:

- `{name}` inserts an argument as written; numbers and dates arrive already formatted.
- A plural must be the **whole** message: `{count, plural, one {# card} other {# cards}}`, using any of `zero one two few many other` (`other` is required). `#` is the number in the locale's format. Text around a plural, `select`, `=N` exact matches and argument types are not supported: a "no items" state has its own key.
- `<tag>…</tag>` marks a span (a link, bold text); no attributes, no nesting, not inside a plural.
- `'` is a plain apostrophe. A literal `{`, `}`, `<` or `#` outside a plural branch is invalid.

Keys look like `area.part.name` and are **stable** (a key lives in its area's file: `messages/<lang>/<area>.json`): a key whose meaning changes gets a new name, and removed keys are listed in `docs/contracts/i18n/retired-keys.json`. API errors are shown from `apiError.<code>` keys, never from the server's English `message`.

## Which language a person sees

In a workspace that chooses its own interface language, that one; else the account's setting if there is one; else the browser's (or device's) languages in order; each candidate is matched exactly, then a `zh` without a script gets one (`zh-TW`, `zh-HK`, `zh-MO` → `zh-Hant`, every other `zh` → `zh-Hans`), then trailing parts are dropped (`pt-BR` → `pt`). No match means English. Dates and numbers use the interface language with the device's region; English without a region formats like `16 Nov 2026`. Mails use the recipient's setting, else the `Accept-Language` of the request that triggered them, else English; a reminder mail uses the language of the workspaces it counts when they share one (`docs/contracts/settings/interface-language.json`).

The setting is `PUT /api/me/interface-language` ([API reference](API-Reference#study-events-stats-and-features)).
