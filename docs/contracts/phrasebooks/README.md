# Phrasebooks

A phrasebook holds useful sentences of one study language sorted by situation: what a traveller says at the station,
in a café, at the pharmacy or in an emergency, each with its reading, its translation and an optional note, and the
phrases the learner is likely to hear back. The app shows it under Courses → Phrasebook, reads a phrase aloud with
the learner's voice, shows one phrase full screen for a local person to read ("Show this") and keeps the whole
phrasebook on the device for offline use. One pack per language: `<lang>-phrasebook` (`plugins/data/`).

## The pack

Type `phrasebook`, format `phrasebook-json`, one language. The data file is `phrasebook.json` (at most 4 MiB):

```json
{
 "version": 1,
 "language": "ja",
 "mark": "旅行会話",
 "translations": ["en"],
 "situations": [
  {
   "id": "essentials",
   "tip": {"en": "すみません works for 'excuse me', 'sorry' and to call a waiter."},
   "phrases": [
    {"text": "すみません。", "reading": "sumimasen.", "translation": {"en": "Excuse me."}},
    {"text": "少々お待ちください。", "reading": "shōshō omachi kudasai.", "translation": {"en": "One moment, please."}, "hear": true}
   ]
  }
 ]
}
```

- `version` is `1`; `language` the pack's language (the manifest's).
- `mark` (optional): a short word in the study language for the phrasebook's card on the Courses page (at most 48
  bytes, no line break; absent: the language's name).
- `translations`: the explanation languages (interface language codes), `"en"` first, no repeats, at most 12. Every
  `translation`, `note` and `tip` gives exactly these languages. The app shows the interface language's text, else
  English. An English phrasebook gives each phrase as its own `en` translation; the app shows no translation that
  is the phrase itself.
- `situations`: ids from [`situations.json`](situations.json) only, each at most once, in that list's order (a pack
  may leave some out). The app names a situation in the interface language; the pack holds no titles.
- A situation: `phrases` (1 to 40) and an optional `tip`.
- A phrase: `text` (the study language, required), `reading` (romaji, pinyin, a stressed spelling; `""` where the
  language needs none), `translation`, optional `note` (a line for the learner) and optional `hear` (`true`: a phrase
  the learner hears, such as the waiter's question; absent: one the learner says). No two phrases of a situation have
  the same `text`.

### Limits

`text`, every translation and every note at most 300 bytes (`text` also at most 200 characters, the longest text the natural voice speaks), `reading` at most 400, a tip at most 600 bytes per
language; no line breaks in any of them; required texts not blank; at most 1,000 phrases in a pack; unknown members
refuse the file. The fixture [`pack.json`](pack.json) holds files the format accepts and refuses (Go:
`server/internal/phrasebooks/contract_test.go`; web: `features/courses/phrasebook/phrasebook.contract.test.ts`).

## Routes

- `GET /api/phrasebooks?language=` (public, like the other pack lists: a pack's credits are public): the installed
  phrasebooks of the language, or of every language, by pack id: `packId`, `name`, `version`, `language`,
  `license`, `attribution`, `notice`, `hash` (the sha256 of `phrasebook.json`), `mark` (`""` for none), `translations` and `phrases` (the
  count), all three recorded when the pack is imported, so the list reads no phrasebook.
- `GET /api/phrasebooks/{id}` (signed in): the list's fields and `situations`, as in the file.

The service worker keeps both answers (`lib/pwa/sw/classify.ts`), so a phrasebook opened once opens offline.

## Audio offline

A phrase plays with the learner's voice for running text (the AI voice, the server's natural voice, the device
voice; `audio/`). "Keep audio offline" asks the natural voice for every phrase of a situation once and keeps the
clips on the device (IndexedDB `qinqin-phrasebook-audio`, per server origin, language and text); an offline play uses
a kept clip first, else the device voice. Clearing the phrasebook's audio removes them.
