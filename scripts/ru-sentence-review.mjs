#!/usr/bin/env node
// The teacher review of the Russian example sentences (#720), a maintainer step like the picture review: `run` needs
// the `claude` command line and is never part of a build or a test. It reads the review sample a russian-packs run
// writes (review-ru.tsv: every sentence the two packs show for the most frequent words, with both translations) and
// writes the decided removals into server/tools/tatoeba/skip-ru.tsv, which the next build reads
// (server/tools/tatoeba/REVIEW-ru.md says when and how).
//
//   node scripts/ru-sentence-review.mjs plan --sample <review-ru.tsv> [--dir <work dir>] [--size 40]
//       splits the sample into <dir>/batch-NN.json (default dir plugins/upstream/ru-sentence-review, git-ignored).
//   node scripts/ru-sentence-review.mjs run <a|b|c> [--dir <work dir>] [--jobs 4] [--batches 1,3]
//       a and b: two teachers review every item independently; c: the adjudicator decides every item either flagged,
//       with both answers (plan §4). Answers go into the batch files; a batch is asked again for missing answers.
//   node scripts/ru-sentence-review.mjs apply [--dir <work dir>] [--skip server/tools/tatoeba/skip-ru.tsv]
//       adds a skip line for every decided removal and prints the counts for REVIEW-ru.md.
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { main } from './sentence-review-cli.mjs';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');

/** The reviewers of plan §4 (docs/superpowers/plans/2026-12-20-russian-plan.md). */
const REVIEWERS = {
	a: 'ru-teacher-1: a native Russian speaker from Moscow with fifteen years of teaching РКИ (Russian as a foreign language) to adults, ТРКИ elementary to first level (A1–B1), strict about grammar, ё, stress and natural register.',
	b: 'ru-teacher-2: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to German- and English-speaking adults and writes graded readers; checks the English and German translations and false friends as well as the Russian.',
	c: 'ru-adjudicator: the head of an РКИ department, who decides every point the two teachers raised.'
};

const TASK = `A language-learning app shows Russian example sentences under a dictionary word, each with its translation, to learners from A1 to B1 whose own language is English or German. The sentences come from Tatoeba (written by volunteers) and were filed under the word automatically: a program found that one of the sentence's words is a form of the dictionary word. Each line below is one sentence as it is shown under one word; the English and the German translation are shown in two separate packs (an English learner sees only the English one).

Decide for every line:
- "keep": natural, correct Russian that a teacher would accept as an example of this word for a learner, with a translation that says the same.
- "skip" with a scope:
  - "ru": the Russian sentence itself is unnatural, wrong (grammar, spelling, word choice), unidiomatic, archaic or so odd that a learner should not copy it, or unsuitable for a general audience (vulgar, offensive, sexual, violent, hateful). Writing е for ё is normal Russian, not an error.
  - "en" or "de": the Russian is fine, but that translation is wrong, misleading or teaches a wrong meaning.
  - "word": the sentence is fine, but it does not show this word (the program filed it under the wrong word, for example the name Том under том "volume"), or it is a misleading example of it.
Be critical, as a teacher choosing what learners read first, but do not skip a good sentence for being simple or short. Line format: number | the dictionary word (part of speech) | the Russian sentence | en: … | de: ….

Answer with one JSON object per line and nothing else, one line per item, in the same order: {"n": <number>, "v": "keep"} or {"n": <number>, "v": "skip", "s": "ru" | "en" | "de" | "word", "r": "<short reason in English>"}.`;

await main(
	{
		lang: 'ru',
		reviewers: REVIEWERS,
		task: TASK,
		dir: join(root, 'plugins/upstream/ru-sentence-review'),
		skip: join(root, 'server/tools/tatoeba/skip-ru.tsv'),
		rule: 'tatoeba/ru-review',
		note: 'Russian example sentences shown for the most frequent words (#720). a and b: the two teachers, c: the adjudicator (scripts/ru-sentence-review.mjs). Answers: {n, v: keep|skip, s: ru|en|de|word, r}.',
		script: 'ru-sentence-review.mjs'
	},
	process.argv.slice(2)
);
