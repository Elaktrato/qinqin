# Translating qinqin

qinqin's interface speaks English, German, Spanish, Croatian, Japanese and Simplified Chinese (`zh-Hans`). Every string the web app shows comes from one message catalogue, so adding a language is a new catalogue folder and a reviewed translation — no code changes. Each person chooses their language in Settings → Account (Language, Interface language; "Browser default" follows the browser), and each workspace may choose its own in Settings → Workspaces (Interface language; "Use my account setting" is the default); the server's mails follow the same settings. The exact rules are `docs/contracts/i18n/README.md`; this page is the translator's summary.

## Adding a language

1. Copy the folder `apps/web/src/lib/i18n/messages/en/` to `messages/<lang>/` (a language tag such as `de`, `zh-Hans`, `pt-BR`), replace its `index.ts` with a copy of `messages/de/index.ts`, and translate the values by hand. The catalogue is one file per key area (`admin.json` holds the `admin.*` keys, written out in full, as in `en/`), so a translator can work area by area. Keep every `{argument}`, every `<tag>…</tag>` and the plural structure (`{count, plural, one {…} other {…}}`, with the plural categories your language uses). `messages/notes/` (one file per area, like the catalogues) explains keys whose context is not obvious. A key you leave out falls back to English, key by key, so a half-translated language stays usable. Create `docs/i18n/<lang>/reviewed.json` holding `{}` (no string checked by a person yet; a test looks for it), beside the language's `GLOSSARY.md` and `REVIEW.md`.
2. Nothing to register in code: the folder is the registration. The list of interface languages is the catalogue folders with an `index.ts` (`catalogueLanguages` in `apps/web/src/lib/i18n/negotiate.ts`), so the new language is negotiable and appears in both language settings (Account and Workspaces) once the folder is there.
3. Run the catalogue test (`npx vitest run src/lib/i18n` in `apps/web`): it checks that every key exists in English with the same arguments and tags, that every plural has exactly your language's CLDR categories, and that no retired key is used. The pseudo-locale test shows any text that is still hard-coded English.
4. Mails: copy `server/internal/mail/messages/en.json` to `<lang>.json` in the same folder and translate the subjects and bodies (reset link, sign-in code, second-step code, address confirmation, test mail, address changed); `go test ./internal/mail` checks them. A subject never contains the code or the link.
5. Android: generate `values-<lang>/strings.xml` with the reference converter (from `apps/web`): `node scripts/i18n-android.mjs src/lib/i18n/messages/<lang> src/lib/i18n/messages/en src/lib/i18n/messages/notes > values-<lang>/strings.xml`. A tag with a script gets Android's `b+` folder name: `zh-Hans` is `values-b+zh+Hans`.

Each translated language keeps a glossary, a review history and a per-string review record in `docs/i18n/<lang>/` (`GLOSSARY.md`, `REVIEW.md`, `reviewed.json`).

No machine bulk translation is committed unreviewed: by someone who reads the language, or, where nobody is available, by agents acting as native teachers, which the language's `docs/i18n/<lang>/REVIEW.md` then says plainly (German, Spanish, Croatian, Japanese and Simplified Chinese have only agent reviews so far). Product names, dictionary and pack names, licences, attributions and book data are never translated.

## Translating on Weblate

People who read a language translate and review on qinqin's [Weblate](https://hosted.weblate.org/projects/qinqin/) project, in the browser, with no git: each string shows its English, the translator note and the checks. Weblate commits to its own copy of the repository and opens a pull request into `develop`; CI runs the catalogue tests on it like on any other change, and a maintainer merges it. Weblate has a component per key area (`admin`, `study`, …) and one for the mails (`mail`); the Android strings are generated from the web catalogue, so they have none.

A string is *translated* when someone wrote it and *approved* when a reviewer of that language confirmed it. Agent translations already in the repository arrive as translated, not approved, so a reviewer can work through a language with Weblate's "Translated, not approved" filter (or `list` below).

Before you translate, read the language's `docs/i18n/<lang>/GLOSSARY.md`: it fixes the recurring terms (and the tone, such as `tú` in Spanish or `ti` in Croatian). Keep every `{argument}` and `<tag>`, and give each plural exactly your language's categories (Weblate's ICU check and the catalogue tests both say when one is off).

### Setting up the Weblate project (maintainer, once)

1. On [hosted.weblate.org](https://hosted.weblate.org/hosting/) ask for **Libre** hosting (free for public projects under an open licence; qinqin is MIT). Name the project `qinqin`, with this repository's URL and `develop` as the branch, and **GitHub pull request** as the push method, so Weblate never pushes to `develop` itself.
2. Add the first component, named `app` (component discovery then finds it instead of making a second one), from `apps/web/src/lib/i18n/messages/*/app.json`, file format **JSON file**, monolingual base file `apps/web/src/lib/i18n/messages/en/app.json`, source language English, language code style **BCP style using hyphen as a separator** (so new folders are named like `zh-Hans` or `pt-BR`). File format parameters: JSON indentation 1, style **Tabs**, sort keys **case-sensitive**, which is how the files are written already (a catalogue test holds them to it), so a Weblate commit changes only the strings it changed. Set the component's **Language filter** to `^(?!notes$)[^/]*$`.
3. On that component add the **Component discovery** add-on: match `apps/web/src/lib/i18n/messages/(?P<language>[^/]*)/(?P<component>[^/]*)\.json`, base file `apps/web/src/lib/i18n/messages/en/{{ component }}.json`, language filter `^(?!notes$)[^/]*$` (the `notes` folder holds translator notes, not a language), file format JSON file, and copy the add-ons. Then add one more component by hand for the mails: `server/internal/mail/messages/*.json`, base file `server/internal/mail/messages/en.json`, same format and parameters.
4. Check flags for every component (project settings, or each component's **Translation flags**): `icu-message-format, icu-flags:xml`, so Weblate checks arguments, tags and plural syntax as it saves a string (the catalogue tests stay the gate, and also hold each plural to exactly the language's CLDR categories). Turn **Reviews** on in the project's workflow settings and give each language's reviewers the Reviewer role.
5. Install the Weblate GitHub app (or the webhook Weblate shows) so Weblate pulls `develop` after every push.
6. Create an API token for a project admin on Weblate and store it as the repository secret `WEBLATE_TOKEN` (Settings → Secrets and variables → Actions). Then the `weblate-notes` workflow copies `messages/notes/` into the explanations of the source strings on every push that changes them and daily (the first run sends a few thousand notes one by one; if it hits the time limit or Weblate's rate limit, run it again, it carries on where it stopped) (`node scripts/i18n-weblate.mjs notes` from `apps/web` does the same by hand). The notes in the repository are the source of truth: an explanation edited only on Weblate is replaced. Another Weblate server or project name goes into the repository variables `WEBLATE_URL` and `WEBLATE_PROJECT`.

A new language started on Weblate arrives as a folder of area files without an `index.ts`: copy `messages/de/index.ts` into it in the same pull request, which registers the language (see "Adding a language"), and add its mail and Android files and its `docs/i18n/<lang>/` folder.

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
node scripts/i18n-weblate.mjs approved es                  # record what Weblate reviewers approved
```

`--changed-since <ref>` compares with where the current branch left `<ref>` (their merge base), so commits only `<ref>` has do not count, and a ref git does not know is an error. When a person's translation pull request is merged, record it with `--changed-since <merge>^1 --to <merge>` (the merge commit) and the translator's name: `--to` counts only what that merge brought, and only strings that still read as it left them, against the same English; a string whose English changed after it was translated (the branch merged an English change in) is left out until someone checks it against today's English. Strings that arrive through Weblate are recorded with `approved` instead: it records the strings that Weblate reviewers approved and that still read the same in the repository and were approved against the repository's current English (as "Weblate review", since Weblate does not say who approved a string; a string a person is already recorded for keeps their name). Set `WEBLATE_TOKEN` for it too: Weblate allows anonymous callers only about 100 requests a day. The catalogue tests check that every record is well formed and names only English keys; a renamed or retired key must leave the record in the same change.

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
