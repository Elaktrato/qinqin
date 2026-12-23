# Test data of the Lithuanian sentence packs (#206)

Everything here is **hand-made for the tests**: the sentences, translations, ids (9000001 and up, above Tatoeba's
own), user names, tags and reviews are invented and are not copied from Tatoeba; `lt-words/` and `lt-forms/` are
written in the formats of the `lt-words` and `lt-forms` packs and are not copied from Wiktionary; `downloads.html` is a
stand-in for Tatoeba's downloads page, not its text. Licence: CC0 1.0, like the project's other hand-written samples.

- `*_sentences_detailed.tsv`, `sentences_CC0.tsv`, `links.tsv`, `tags.tsv`, `user_languages.tsv`,
  `users_sentences.tsv`: the files the `lithuanian` command reads, in the column layout of Tatoeba's exports.
- `skip-lt.tsv`: a skip list with one line that matches nothing.
- `golden/`: the packs and reports the tool must write from these files with the shipped `rules.json`
  (`UPDATE_GOLDEN=1 go test ./tools/tatoeba -run TestLithuanianMatchesGolden` rewrites them).
