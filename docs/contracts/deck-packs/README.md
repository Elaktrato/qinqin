# Deck packs

Ready-made decks a project writes for one language (#726): themes such as numbers, family, food or false friends,
shown under **Flashcards → Ready-made decks** beside the level decks (levels packs) and the starter decks (frequency
packs). A deck pack is not a level scheme: its words get no level badge, join no character map and no placement, and
one word may sit in several decks (Russian plan, ruling R17.1).

## The pack

A pack of type `decks`, format `decks-json`, one language (`language`), with the usual manifest fields, licence and
attribution. Its one data file is `decks.json`:

```json
{
  "version": 1,
  "language": "ru",
  "decks": [
    {
      "id": "numbers",
      "title": {"en": "Numbers", "de": "Zahlen"},
      "note": {"en": "Cardinal numbers first, then ordinals.", "de": "Erst die Grundzahlen, dann die Ordnungszahlen."},
      "entries": [{"key": "оди́н|other", "form": "один", "reading": "оди́н"}]
    }
  ]
}
```

- `version` is 1; `language` a two- or three-letter code equal to the manifest's.
- `decks`: 1 to 64 decks, in the order the client lists them. `id`: 1 to 40 of `a-z`, `0-9` and `-`, unique in the
  pack. `title`: per interface language (`en` required; a key is a language code such as `de` or `zh-Hans`), at most
  200 bytes each; a client shows its interface language's and falls back to `en`. `note` (optional): the same shape,
  at most 600 bytes each, shown on the deck's page above its words.
- `entries`: 1 to 1000 words in study order. `form` (required) is the written form, `reading` (optional) the reading
  as the dictionary gives it (a Russian word's stressed form), `key` (optional) the dictionary's entry key (ru-words:
  `<stressed form>|<part of speech>`, `docs/wiki/Data-pack-format.md`); each at most 200 bytes.
- `decks.json` is at most 1 MiB, UTF-8; unknown members are refused, and so is anything after the object.

Fixture: `pack.json` (valid and refused files; Go: `server/internal/deckpacks/contract_test.go`).

## Resolution

The server stores `decks.json` as imported and resolves a deck's words when it is asked for, against the installed
server dictionaries, so the pack may be installed before or after its dictionary:

1. An entry with a `key` is the live word entry of the pack's language with that entry key.
2. Otherwise, or when no live word has the key, `form` and `reading` resolve as a level list's word does: the word
   entry with that written form and reading (one whose reading is exactly the given one first: the stressed за́мок and
   замо́к fold to one plain reading, so only the exact stress tells them apart), else the best word of the written form.
   A key is still the surer way: a Russian deck gives keys.
3. An entry that resolves to nothing is left out; so is one that resolves to a word already earlier in the same deck.
   The same word may be in several decks.

Fixture: `resolution.json` (Go: `server/internal/deckpacks/contract_test.go`).

## Routes

- `GET /api/deck-packs[?language=<code>]` (public, like the other pack lists): `{"packs": [...]}`, every installed
  deck pack (of the language) by pack id, each `{packId, name, version, language, license, attribution, notice,
  decks: [{id, title, note, size}]}`; `size` is the number of entries the deck lists (before resolution); `note` is
  `{}` when the deck has none.
- `GET /api/deck-packs/{id}` (signed in): the pack with the manifest id `id`, the same credits and
  `decks: [{id, title, note, entries}]`, each entry the base fields of `POST /api/entries/bases` plus `gloss` (the
  entry's one gloss, as a starter deck's); 404 `not_found` for a pack that is not installed.

## A learner's copy

Adding a theme deck makes an ordinary owned deck, as a level deck's copy: its id is
`d-thm-<slug(packId)>-<fnv1a32(packId NUL deckId)>` (`decks/system-deck-ids.json`), its name
`<deck title> · <pack name>`, and its `source` the level variant `{type: "level", packId, level: <deck title in
English>}`, which names where it came from ("Copied from …"); no new source variant. Known words are skipped, as in
every ready-made deck.
