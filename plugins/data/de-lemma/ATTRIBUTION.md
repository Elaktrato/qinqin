# German lemmatizer rules

The rule table the lemmatizer uses for German: suffix rewrites that lead a regular inflected form (Kindern, machte,
sammelst, kleinsten, arbeitete) back to its dictionary form, so lookups and the API's segmentation find the word.
Format: `docs/contracts/lemma/README.md` (format 2). The table has one word class that matches every entry (the German
dictionaries carry no part of speech), and chains at most two rewrites (Kindern → Kinder → Kind).

What it does not do: strong and mixed verbs (ging, gegangen), the `ge-` participle (gemacht), umlaut plurals (Häuser)
and comparatives (größer). The German dictionary packs (dewiktionary-hr, de-hr-ai) give those forms short entries of
their own; `server/tools/germanpacks` uses this table to decide which forms need one.

## Authorship and licence

- Author: written for qinqin by the project (2026-12-18). No rules were copied from other lemmatizers or grammar books.
- Licence: CC BY-SA 4.0 (`LICENSE`). Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin
