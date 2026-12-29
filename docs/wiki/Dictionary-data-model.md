# Dictionary data model

How the server stores dictionary data, for developers and for anyone writing packs. Clients receive the same data as the `lexicon.<lang>` data package ([Data packs on the server](Admin-data-packs#data-packages-what-clients-download); exact schema in `docs/contracts/packages/schemas.json`).

## Entries, forms, readings, senses

The dictionary is stored as `entries`, `forms`, `readings`, `senses`, `entry_links`, `frequency_packs` and `frequency` (migrations 014 to 017).

- An **entry** is one dictionary headword, identified by its source's key within a language and kind (`word` or `character`).
- Its **forms** are the written forms, with flags.
- Its **readings** carry the reading text plus a normalised `plain` form that lookup matches against (kana, pinyin, bopomofo).
- Its **senses** belong to a dictionary and hold the glosses, cross-references and tags, so several dictionaries can gloss one entry. They are stored in the dictionary's order; the order they are **shown** in is a display rule (`docs/contracts/senses/`, `lexicon.DisplaySenses`, `lib/entry/senseDisplay.ts`): vulgar and derogatory glosses last and folded on cards (slang in place, labelled), surname, abbreviation, variant and archaic lines after the everyday ones, so picture mappings and cross-references keep counting stored senses. A sense's reading is a sense tag `reading:<value>`: each CC-CEDICT line's pinyin, each json-pack line's readings, a JMdict sense's `<stagr>`; a card pinned to a reading (`extra.reading`) shows only that reading's senses.
- **Entry links** connect characters to their radical and to variants.
- Every **dictionary** has a **gloss language**, the language its meanings are written in (`dictionaries.gloss_language`, migration 137, from the manifest's `glossLanguage`; `en` when it states none). `GET /api/dictionaries`, the offline catalogue and the lexicon package carry it. The web app gives each gloss its dictionary's language as `lang`, and when a workspace has no dictionary order of its own it shows first the dictionaries an administrator placed in the server's default order of the language (`defaultRank` in `GET /api/dictionaries`, set with `PUT /api/admin/dictionaries/default-order`, kept in `server_meta` `dictionary_default_order` by pack id), then the others: those in the interface language first, then those in English, then the rest, each in the server's order (`lib/workspace/dictionaryPrefs.ts`); a short meaning on cards, lessons and search rows follows that order. Setup can write the order for a language whose dictionaries offer more than one gloss language. Where the server picks one gloss itself (a starter deck's or a character's meaning, a search hit's glosses), it takes the dictionaries in the caller's interface language first (the web app's `X-Qinqin-Interface-Language` header, else the account's setting, else the browser's `Accept-Language`), then English, then the rest: a one-gloss list applies its rule (a short sense first) within the first of those that has a gloss without a vulgar or slang mark (a marked one only when none has), and for the answers cached for everyone (characters, starter decks) a language no installed server dictionary is glossed in counts as English (a local server dictionary counts for a starter deck, which only signed-in users get, not for characters). A server frequency pack's starter deck is built from the server dictionaries alone, local ones included, never from a user's personal or group dictionaries; a personal or group frequency pack's (#318) is built in its own scope, from the owner's or the group's dictionaries and the server's, and its gloss takes the caller's interface language as is. Each sense of an entry, a lookup or a search answer names its own `glossLanguage`.

Per language:

- **Japanese**: one entry per JMdict word (`ent_seq`), with every form and reading, the part-of-speech tags **per sense**, the `uk` flag (usually written in kana) and a priority score derived from JMdict's priority markers. Homographs are separate entries, so 為る and 刷る are two results for する. A JMdict pack in another gloss language (the German or Spanish glosses of the same JMdict file) adds its senses to the same entries, keyed by `ent_seq`: only the senses with a gloss in its language, each with its own part of speech, tags and cross-references (its first kept sense also takes the `uk` tag of the entry's first sense, so the word shows in kana with that pack alone or first); an entry without one is skipped. It leaves the forms, readings, priority and `uk` that the English pack gives, so installing both, in either order, makes the same entries as the English pack alone, and uninstalling one keeps the other's senses. Installed alone (no other dictionary has senses on an entry) it owns the entry as the English pack does, so a newer release replaces its forms, readings and ranking. An entry is shown by its **display form** (`docs/contracts/frequency/display-form.json`): the kana when its first sense is `uk` (事 → こと, 為る → する), never a search-only (`sK`) form (乃 → の), the kana when its spelling has a kanji outside the jōyō table (綺麗 → きれい, 賑やか → にぎやか), and the prefix 御 in kana when JMdict lists that spelling (晩御飯 → 晩ご飯); a starter deck word whose list row is kana shows that kana. Cards keep the form they were added with as their snapshot.
- **Word lists** (levels, sentence packs, starter decks, the Starter sets) name a word by its written form and an
  optional reading. A form that an entry keeps only for searching (JMdict `sK`) never wins over an entry where it is a
  real written form: 虹 (にじ) is the rainbow, not 二次 (#347).
- **Chinese**: one entry per simplified written form; its traditional forms are forms of the same entry (flag `trad`), so 學習 finds 学习. Homograph lines (行 xíng / háng) merge into one entry carrying all readings, with one sense per CC-CEDICT line. Lines that are no everyday meaning (a proper noun, whose pinyin starts with a capital, or a first gloss such as "used in", "surname" or "variant of") come after the others, and so do the readings that have only such lines: 上 reads shàng "up" first, not shǎng ("used in 上聲"), and 中 means "middle" first, not "(bound form) China". The everyday readings are ordered by how many glosses their everyday lines have, most first (看 kàn "to see" before kān "to look after", 说 shuō before shuì, 便宜 pián yi "cheap" before biàn yí "convenient"), and the lines follow their reading. Where that count misleads, a reviewed list (`server/internal/dict/cedict-first.tsv`, about 60 words checked against the HSK 3.0 readings: 告诉 gàosu, 妻子 qīzi, 大夫 dàifu, 雨 yǔ) puts the everyday reading first. A changed order shows after CC-CEDICT is imported again.
- **Characters** (kanji and hanzi) are `character` entries with `radical` and `variant` links.

Entry ids are stable per server, so user data that names an entry (cards, edits, notes) needs no re-keying when packages get new revisions. A personal backup matches words by dictionary identity, not by id, so it restores onto another server.

## Frequency data

A frequency pack is a word-frequency list whose ranks order lookup results and appear as a chip in the popup. It lives in `frequency`, one row per term (optionally tied to one reading) with its rank, grouped by pack in `frequency_packs`.

Frequency order is optional: with no pack, ranking falls back to the kana fit (a kanji word matched only by its kana reading ranks below a kana word), the inflection chain length and the priority score. Two keys apply with or without a pack: longer matches first, and a dictionary phrase without a written form that is just a same-length inflection of a word of at least its priority (すれば of する) comes after it. Packs are ranked by priority (the order first imported): the first pack that has data for any of the entries decides the frequency order, and every pack's rank is shown. The bundled pack is the Jiten list (Japanese); Chinese frequency packs are local-only ([Data and licences](Data-and-licences#frequency-order-and-starter-decks)). The pack file formats are on [Data pack format](Data-pack-format).

## Inflection rule tables

Deinflection (食べちゃった → 食べる) is data, not code: one engine runs a rule table per language (`server/internal/lemma/tables/<lang>.json`, built into the server; Japanese is the first). A table lists suffix rules with word classes, the dictionary part-of-speech tags of each class, compound suffixes (勉強する found by 勉強) and the tags the ranking reads. A language with a table but no code of its own gets deinflection from the table alone. A `lemma-rules` pack adds a table for another language or replaces the built-in one at run time; the bundled `ja-lemma` is the Japanese table as a pack ([Lemmatizer rule tables](Admin-data-packs#lemmatizer-rule-tables)). The format and the Japanese table are shared with other clients in `docs/contracts/lemma/`.

## Character components

The radical and part lookup's data lives in `components` (one row per pack and character: its parts as a JSON array) and `component_parts` (part stroke counts), grouped by pack in `component_packs` (migration 036). They are keyed by glyph, not entry id, so packs import in any order; they are shared lookup data, replaced per pack on import and not synced or exported in a personal backup.

## Pitch accents, origins and historical forms

These are keyed by text, not by entry id, like the components, so their packs import in any order and survive a
dictionary rebuild:

- **Pitch accents** (`pitch_packs`, `pitch_accents`, migration 105): one row per written form and reading of a Japanese
  word with its accents, looked up by the reading in hiragana (`key`). With several packs, each reading takes the
  accents of the first pack by id that has it (`unidic-pitch` before `wiktionary-pitch`;
  [Data and licences](Data-and-licences#pitch-accents-from-wiktionary)). They travel to clients as `pitch.<pack>` data
  packages.
- **Character origins** (`origin_packs`, `origins`, migration 069): one record per character (contract
  `docs/contracts/origins/`).
- **Historical character forms** (`glyph_form_packs`, `glyph_forms`, `glyph_form_svgs`, migration 136, #312): per
  character and script (oracle bone, bronze, seal, clerical) a drawing with its own author, licence and Commons page;
  each drawing is stored once (contract `docs/contracts/glyph-forms/`).

- **Word families** (`family_packs`, `family_links`, migration 150): one row per link of a pack, a word and a word it
  is made from, with their match keys (lower case, ё as е). The server walks them per entry
  (`docs/contracts/families/`).

- **Sayings** (`saying_packs`, `sayings`, migration 153): one row per saying of a pack with its spellings, reading,
  kind, literal meaning, meanings and examples, and the words and text a search matches. The server lists and searches
  them (`docs/contracts/sayings/`).

- **Words that go together** (`collocation_packs`, `collocations`, migration 154): one row per phrase of a pack, the
  word, the phrase, its partner, reading and meaning, with the match keys of the word and the partner (lower case, ё
  as е). The server reads them per entry and for the collocation drill (`docs/contracts/collocations/`).

Origins, historical forms, word families, sayings and words that go together build no data package: the server answers their routes.

## Importers

Importers live in `server/internal/dict/` (`jmdict`, `cedict`, `kanjidic2`, `unihan`, `yomitan` for Yomitan dictionaries and the `json` pack format; the short meanings of `ja-glosses-openjlpt` in `glosses.go`) and write through one lexicon importer; frequency packs are in `server/internal/freq`. Imports are idempotent and write nothing when nothing changed. `entries`, `forms`, `readings`, `senses`, `entry_links` and `frequency_packs` soft-delete; `frequency` rows are replaced per pack on import. Since v0.4.0 none of these travel in the sync pull: a change to them builds a new revision of the language's data package.

The `kanjidic2` and `unihan` importers also store the grade, frequency, stroke, GB2312 and standard-list attributes the character map uses (a database seeded earlier needs a re-seed). KANJIDIC2's pre-2010 `<jlpt>` field is not imported.
