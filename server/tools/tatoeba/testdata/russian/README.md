# Test data of the Russian sentence packs (#720)

Everything here is **hand-made for the tests**: the sentences, translations, ids (9000001 and up, above Tatoeba's
own), user names, tags and reviews are invented and are not copied from Tatoeba; `ru-words/` and `ru-forms/` are
written in the formats of the `ru-words` and `ru-forms` packs (#710, #716) and are not copied from OpenRussian or
OpenCorpora; `downloads.html` is a stand-in for Tatoeba's downloads page, not its text. Licence: CC0 1.0, like the
project's other hand-written samples.

- `*_sentences_detailed.tsv`, `sentences_CC0.tsv`, `links.tsv`, `tags.tsv`, `user_languages.tsv`,
  `users_sentences.tsv`: the files the `russian` command reads, in the column layout of Tatoeba's exports.
- `skip-ru.tsv`: a skip list with a line for both packs, one for the English pack under one word, and one that
  matches nothing.
- `golden/`: the packs and reports the tool must write from these files with the shipped `rules.json`
  (`UPDATE_GOLDEN=1 go test ./tools/tatoeba -run TestRussianMatchesGolden` rewrites them).
- `review/`: the teacher review of the fixture's sample (`golden/reports/review-ru.tsv`) by
  `scripts/ru-sentence-review.mjs`, with every answer, and the skip list its `apply` wrote (`../../REVIEW-ru.md`,
  round 0).
