# Russian example sentences: teacher review notes (#720)

`ru-sentences-tatoeba-en` and `ru-sentences-tatoeba-de` show Tatoeba's sentences as their owners wrote them; the
project chooses which ones a learner meets and under which word. The plan's §4 asks that choice to be reviewed by
agents acting as native Russian teachers, for the sentences shown for the most frequent words. Removals go into
`skip-ru.tsv` beside this file, with the reason; Tatoeba's text is never edited. **Reviewed by agents acting as
native-speaker teachers of Russian, not yet by a person** (the packs' notice says so).

## Who reviews

Two teachers, independently, and an adjudicator who sees both answers (`claude -p --effort high`, no tools; plan §4;
the prompts are in `scripts/ru-sentence-review.mjs`):

- `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ to adults, ТРКИ A1–B1, strict about
  grammar, ё, stress and natural register;
- `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to
  German- and English-speaking adults and writes graded readers; checks the English and German translations too;
- `ru-adjudicator`: the head of an РКИ department; decides every line either teacher wants to skip.

Each line is one sentence as it is shown under one word, with its English and German translation. The answer is
`keep`, or `skip` with a scope: `ru` (the Russian is unnatural, wrong or unsuitable: left out of both packs under
every word), `en` or `de` (that translation is wrong: left out of that pack), or `word` (a good sentence, but not an
example of this word, such as the name Том filed under том "volume": left out under that word only).

## What is reviewed

`review-ru.tsv`, which every build writes: every sentence either pack shows for the `reviewWords` (1,500) most frequent
words. "Frequent" is how many of the filtered Tatoeba sentences are filed under the word (Tatoeba's own frequency);
`ru-frequency` (R5a, merged since) can replace it in a later change. The plan's acceptance names the Starter words and the
≈ A1–A2 course words; neither exists yet, and they are among the most frequent words.

## Round 0 (2026-12-21): the fixture

The real files cannot be downloaded from the cloud sessions (Tatoeba answers 403), so the review step was built and
run on the hand-made fixture (`testdata/russian/`): 62 lines (sentences shown under 27 words). The batches with every
answer are in `testdata/russian/review/`, the skip list `apply` wrote is `testdata/russian/review/skip-ru.tsv`, and
`TestRussianReviewSkipList` checks the build reads it.

- **Both teachers flagged the same 6 lines**, and the adjudicator agreed: Я, я пью (a stutter, not a model sentence;
  `ru`), Я читаю том (a bare том without saying which volume is unnatural and reads as the name; `ru`), Его кот пьёт
  under он (его here is the possessive "his", not a form of the pronoun; `word`), И Том читает under и (a sentence that
  starts with и reads as "Tom is reading too"; `word`).
- **One line split the teachers**: Москва старая (teacher 2: a bare long-form predicate sounds odd; teacher 1: fine).
  The adjudicator kept it.
- **Applied:** 4 skip lines (two sentences everywhere, two under one word). The other 56 lines were kept.
- **What this says about the real data:** OpenCorpora files the possessive его, её, их under он, она, они (the form
  index cannot tell "his" from "him"), so many sentences with a possessive will be filed under the pronouns. The review
  catches them word by word; if the first real round finds many, a rule that leaves the possessive readings unfiled is a
  follow-up (it is not made now: the rule would also drop good examples of the pronouns' genitive and accusative).

## Round 1 (2026-12-22): the first real build

`review-ru.tsv` of run 51054792157: 12,730 lines (every sentence shown for the 1,500 most frequent words). The two
teachers each read every line, in twelve batches, run as agents because `claude -p` is not signed in on the cloud
sandbox (the same task text as `scripts/ru-sentence-review.mjs`). The adjudicator decided the 840 lines either flagged.
115 were kept, and 732 skips were decided: 260 Russian sentences (unnatural, bookish, truncated or unsuitable), 157 English
and 169 German translations, and 146 sentences filed under the wrong word. Most of the wrong-word skips sit under rare
nouns that share a form with a common verb or adjective (той, ра́да, нача́л, смог, победи́т, настоя́щее, но́вое). They are
skipped line by line; a filing rule for them is a possible follow-up. After the lines `skip-ru.tsv` already had are
taken out, 718 lines were added. The next run's `report-ru.txt` shows which lines matched.

## Round 2 (2026-12-22): the sentences that came in after round 1

Run 51063307112 brought 725 sentences into `review-ru.tsv` in place of those round 1 skipped. Both teachers read them
all. Most of their skips were sentences filed under the wrong word, and nearly all of those sat under 13 entries. The
cause is that a form spelled like an entry's headword is filed under that entry (смог the noun "smog", not the verb
смочь), so every skipped sentence was replaced by another of the same kind. The rules' `skipWords` now has 12 of
them (смог, нача́л, наде́л, победи́т, той, ра́да; но́вое, ма́ленькая, люби́мая; and the export's inflected forms
и́мени, прие́хали, се́мью). The test fixture's том "volume" keeps its sentences, so том got 10 skip lines (sentences
about the name Том, which both teachers marked). The adjudicator decided the other 77 flagged lines: 17 kept, 60 skip
lines added.

## Round 3 (2026-12-22): the sentences after round 2 and the part-of-speech corrections

Run 51070054817 (with the part-of-speech corrections of #842) had 116 sentences in `review-ru.tsv` that no earlier
round had read. Both teachers read them all and flagged 36; the adjudicator decided all 36 as skips (14 for the
Russian, among them three violent ones one teacher kept, 19 filed under the wrong word, such as настоящий under
настоя́щее "the present", 1 English and 2 German translations). 36 skip lines added, marked `(round 3)`.

## Round 4 (2026-12-22): том and настоящее, and the last new sentences

Run 51073264597 brought 33 sentences no round had read. 20 sat under том and настоя́щее, and every sentence shown
under those two nouns was another word: в том, о том (the case of тот) and настоящее имя (the adjective настоящий).
They are forms of both lemmas, and the lemma spelled like the word won the tie. Skip lines only brought the next five
of the same kind, so the rules gain `preferLemmas` (`rules.json`): a form of several lemmas goes to the one named
(том → тот, настоящее → настоящий). A form with one reading is filed as before, so the fixture's том "volume" keeps its
sentence. The adjudicator decided the other 10 flagged lines: 9 skips (violent or suicide content, and Чьим сыном является
Том?, stilted for kinship) and one kept (господина Пети: Petit, an indeclinable surname).

## Round 5 (2026-12-22): after `preferLemmas`

Run 51076293480 shows no sentence under том or настоя́щее any more. It brought 29 sentences no round had read: the
next ones under уби́ть and поко́нчить, and two words that joined the sample (нау́ка, пережива́ть). Both teachers read
them all; the adjudicator decided the 9 they flagged: 8 skips (four about suicide, Терпение - мать наук, which is no
Russian saying, доктор наук as "doctor", and Не переживай as "Don't work yourself into a tizzy") and Я убью Тома! kept
as an everyday exclamation. Most Tatoeba sentences with поко́нчить are about suicide, so each skip brings the next one
into its five.

## Round 6 (2026-12-22): the last new sentences

Run 51081306332 brought 8 unread sentences: four more about suicide under поко́нчить, and four under нау́ка and
пережива́ть. Both teachers skipped the four поко́нчить ones and Что есть наука? (bookish; Что такое наука? is the
normal question); the adjudicator kept Английский - язык науки. with "eine Sprache der Wissenschaft" (Russian has no
article to say which). 5 skip lines added, and поко́нчить joins `skipWords`, so its sentences no longer refill its five.

## Round 7 (2026-12-22): the sample's last word

Run 51083833012 brought 7 unread sentences, all at the end of the sample (Что такое наука?, and сыр, which became its
1,500th word). The adjudicator left out the German translations Iß Käse! and Eßt den Käse! (spelling from before 1996)
and kept the rest. The sentences that come in after a round sit at the sample's end; the next data refresh reads them.

## Running the real review (after the first `russian-packs` run)

1. **Get the sample.** From the run's `russian-packs-report` artifact (`review-ru.tsv`), or from the job log, where the
   build step prints it gzipped and base64-encoded between markers:

   ```sh
   gh api repos/Elaktrato/qinqin/actions/jobs/<job id>/logs > job.log
   sed -n '/--- review-ru.tsv.gz.b64 begin ---/,/--- review-ru.tsv.gz.b64 end ---/p' job.log | sed '1d;$d' \
     | sed -E 's/^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z //' | base64 -d | gunzip > review-ru.tsv
   ```

2. **Review it** (from the repository root; the work folder is git-ignored; about 7,000 lines in 40-line batches):

   ```sh
   node scripts/ru-sentence-review.mjs plan --sample review-ru.tsv
   node scripts/ru-sentence-review.mjs run a --jobs 4
   node scripts/ru-sentence-review.mjs run b --jobs 4
   node scripts/ru-sentence-review.mjs run c --jobs 4
   node scripts/ru-sentence-review.mjs apply
   ```

   `run` asks a batch again (up to three times) for answers that are missing or do not parse; run a stage again to
   finish what is left. `apply` refuses while a line is undecided, adds one line to `skip-ru.tsv` for every decided
   removal (a line already there is not repeated) and prints the counts.
3. **Record the round here** (the counts, what kind of sentences were left out, anything that points at a filing rule),
   commit `skip-ru.tsv` and this file in a pull request, and run the workflow again on it (label `russian-packs`).
   `report-ru.txt` of that run shows the skip lines that matched; the zips of that run are the ones to pin.
4. **Later builds** bring new and changed sentences: review the lines of the new `review-ru.tsv` whose id is not in the
   last round's sample (`plan` takes any sample file), and add a round here.
