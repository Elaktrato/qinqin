#!/usr/bin/env node
// The teacher review of the European Portuguese example sentences (#744), a maintainer step like the picture review:
// `run` needs the `claude` command line and is never part of a build or a test. It reads the review sample a
// portuguese-packs run writes (review-pt.tsv: every sentence the two packs show for the most frequent words, with both
// translations) and writes the decided removals into server/tools/tatoeba/skip-pt.tsv, which the next build reads
// (server/tools/tatoeba/REVIEW-pt.md says when and how). The runner is scripts/sentence-review-cli.mjs, shared with
// the Russian review.
//
//   node scripts/pt-sentence-review.mjs plan --sample <review-pt.tsv> [--dir <work dir>] [--size 40]
//       splits the sample into <dir>/batch-NN.json (default dir plugins/upstream/pt-sentence-review, git-ignored).
//   node scripts/pt-sentence-review.mjs run <a|b|c> [--dir <work dir>] [--jobs 4] [--batches 1,3]
//       a and b: two teachers review every item independently; c: the adjudicator decides every item either flagged,
//       with both answers (plan §4). Answers go into the batch files; a batch is asked again for missing answers.
//   node scripts/pt-sentence-review.mjs apply [--dir <work dir>] [--skip server/tools/tatoeba/skip-pt.tsv]
//       adds a skip line for every decided removal and prints the counts for REVIEW-pt.md.
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { main } from './sentence-review-cli.mjs';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');

/** The reviewers of the Portuguese plan §4 (docs/superpowers/plans/2026-12-20-portuguese-plan.md). */
export const REVIEWERS = {
	a: 'pt-teacher-1: a native speaker from Lisbon with fifteen years of teaching Português Língua Estrangeira to adults (A1–B2, CAPLE exam preparation), strict about European Portuguese usage, the 1990 spelling as Portugal applies it (ação, ótimo, but facto, receção, contacto), clitic placement and register (tu, você, o senhor), and quick to flag Brazilianisms.',
	b: 'pt-teacher-2: a native speaker from Porto who lived in Germany, teaches Portuguese to German- and English-speaking adults and writes graded readers; checks the English and German translations and false friends (constipação, puxar, pretender) as well as the Portuguese.',
	c: 'pt-adjudicator: the head of a Português Língua Estrangeira department at a Portuguese university, who decides every point the two teachers raised.'
};

export const TASK = `A language-learning app teaches European Portuguese (the Portuguese of Portugal, with the 1990 spelling as Portugal applies it) and shows Portuguese example sentences under a dictionary word, each with its translation, to learners from A1 to B1 whose own language is English or German. The sentences come from Tatoeba (written by volunteers, mostly Brazilians: Tatoeba does not tell the two varieties apart) and were filed under the word automatically: a program found that one of the sentence's words is a form of the dictionary word. A filter already dropped sentences with obvious Brazilian markers (Brazilian words, the progressive with a gerund, a pronoun before the verb at the start); what is left must be checked by you. Each line below is one sentence as it is shown under one word; the English and the German translation are shown in two separate packs (an English learner sees only the English one).

Decide for every line:
- "keep": natural, correct European Portuguese that a teacher in Portugal would accept as an example of this word for a learner, with a translation that says the same. A neutral sentence that is correct in both Portugal and Brazil is kept.
- "skip" with a scope:
  - "pt": the Portuguese sentence itself is Brazilian Portuguese (a Brazilian word, meaning, construction, clitic placement such as "eu me chamo" or "ele se chama" where Portugal says "chamo-me" and "chama-se", or a Brazilian spelling), uses a spelling from before 1990 (acção, óptimo), or is unnatural, wrong (grammar, spelling, word choice), unidiomatic, archaic or so odd that a learner should not copy it, or unsuitable for a general audience (vulgar, offensive, sexual, violent, hateful). Você in a neutral or polite sentence is not Brazilian by itself; a gente is normal in Portugal too.
  - "en" or "de": the Portuguese is fine, but that translation is wrong, misleading or teaches a wrong meaning.
  - "word": the sentence is fine, but it does not show this word (the program filed it under the wrong word, for example "como" (I eat) under the adverb "como" (how), or a name under the common word it spells), or it is a misleading example of it.
Some words are marked "held": they have a meaning only Brazil uses (fato: a suit in Portugal, a fact in Brazil; propina: tuition fees in Portugal, a bribe in Brazil; rapariga: a girl in Portugal, an insult in Brazil). Their sentences are shown only after this review, and are marked "held" under each of their words: skip with "pt" every sentence that uses such a word in its Brazilian meaning.
Be critical, as a teacher choosing what learners read first, but do not skip a good sentence for being simple or short. Line format: number | the dictionary word (part of speech) | the Portuguese sentence | en: … | de: ….

Answer with one JSON object per line and nothing else, one line per item, in the same order: {"n": <number>, "v": "keep"} or {"n": <number>, "v": "skip", "s": "pt" | "en" | "de" | "word", "r": "<short reason in English>"}.`;

if (process.argv[1] === fileURLToPath(import.meta.url)) {
	await main(
		{
			lang: 'pt',
			reviewers: REVIEWERS,
			task: TASK,
			dir: join(root, 'plugins/upstream/pt-sentence-review'),
			skip: join(root, 'server/tools/tatoeba/skip-pt.tsv'),
			rule: 'tatoeba/pt-review',
			note: 'European Portuguese example sentences shown for the most frequent words (#744). a and b: the two teachers, c: the adjudicator (scripts/pt-sentence-review.mjs). Answers: {n, v: keep|skip, s: pt|en|de|word, r}.',
			script: 'pt-sentence-review.mjs'
		},
		process.argv.slice(2)
	);
}
