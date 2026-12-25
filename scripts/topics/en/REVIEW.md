# English topic labels: teacher review

`server/internal/topics/labels/en.json` gives the 3,514 English words of the batches their topics (the 49 themes of
`docs/contracts/topics/topics.json`), so the English course can fill its units by theme. Built by
`node scripts/build-topic-labels.mjs` from the batches in this folder; the agent step is `scripts/topic-agents.mjs`
(`plan en` / `run en <stage>` with `--en <englishpacks build>`). CC BY-SA 4.0 (keyed to English Wiktionary's English
entries, the words chosen with FrequencyWords' list; `scripts/topics/NOTICE.md`). **Reviewed by agents acting as
teachers of British English, not yet by a person** (`humanReviewed: false`).

## The words

- **A1–B1 of the `en-levels` placements** (`server/tools/englishpacks/levels-placements.tsv`): 574, 1,054 and 1,886
  words, in level then file order, each keyed by the `en-words` entry its form resolves to (the first entry of the
  dictionary with that written form, the one the level import picks: `book|noun`, not `book|verb`).
- The agents read each word with its part of speech and its first four English definitions from the release packs of
  data-2026-12-25. Labels are whole words: no sense rows and no reading; a word with two common meanings in different
  themes gets both topics in `t`. No picture hints.

## Who labelled and reviewed

`en-labeller` suggested the topics; `en-teacher-1` (teaching adults in Germany) and `en-teacher-2` (training teachers
in Zagreb, watching for rare, dated or American senses) reviewed every word independently; `en-adjudicator` decided
the 162 words where they disagreed (`scripts/topics/reviewers.json`). Result: 3,295 labels confirmed by both teachers,
57 changed by both alike, 162 adjudicated.

## What the review caught

- British meanings first: *cheers* (thanks), *text* (a text message), *paper* (a newspaper too), *programme* (media),
  *primary* (primary school), *cycle* (a bike), *round* (of drinks), *rocket* (the salad leaf), *pitch* (football);
  American ones dropped (*cell* a phone, *server* a waiter).
- Time with prepositions: *on* (on Monday) and *at* (at six) also get calendar and time.
- Comment and manner adverbs (*luckily*, *honestly*, *properly*, *badly*, *secretly*) are qualities, not grammar
  words; loose qualities and actions on nouns (*stick*, *handle*, *symbol*, *powder*) went.
- Fruit and vegetables are food only (*onion*, *garlic*, *olive*), as in the other languages.

**Dictionary follow-ups**, fixed in the data build of data-2026-12-25.1: the definitions the agents saw were wrong or
missing for *Mr* (a radiation unit), *cafe* (a South African sense only), *ad* (the tennis sense), *blonde* (a film
lamp), *CD*, *panda* (a priest), which now have their everyday meaning first (`server/tools/englishpacks/gloss-overrides.tsv`);
and the level forms *sum*, *fur*, *daily* and *submarine* resolved to a rare part of speech (determiner, preposition,
noun, adjective). With that build they resolve to the usual one, so their labels are rekeyed (each batch's `round2`):
*sum* stays numbers, *fur* is animals and clothing, *daily* time, *submarine* transport.
