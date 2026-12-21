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
import { spawn } from 'node:child_process';
import { existsSync, mkdirSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { batches, decide, flagged, itemLine, mergeSkip, parseSample, readVerdicts, skipLine } from './ru-sentence-review-lib.mjs';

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

function opts(a) {
	const o = { sample: '', dir: join(root, 'plugins/upstream/ru-sentence-review'), size: 40, jobs: 4, batches: null, skip: join(root, 'server/tools/tatoeba/skip-ru.tsv') };
	for (let i = 0; i < a.length; i += 2) {
		const k = a[i].replace(/^--/, '');
		if (!(k in o) || a[i + 1] === undefined) throw new Error(`unknown option ${a[i]}`);
		o[k] = k === 'size' || k === 'jobs' ? Number(a[i + 1]) : k === 'batches' ? a[i + 1].split(',').map(Number) : resolve(a[i + 1]);
	}
	return o;
}

const batchFiles = (dir) =>
	readdirSync(dir)
		.filter((f) => /^batch-\d+\.json$/.test(f))
		.sort()
		.map((f) => join(dir, f));
const readJson = (p) => JSON.parse(readFileSync(p, 'utf8'));
const writeJson = (p, v) => writeFileSync(p, JSON.stringify(v, null, 1) + '\n');

function plan(o) {
	if (!o.sample) throw new Error('plan needs --sample <review-ru.tsv>');
	const { packs, items } = parseSample(readFileSync(o.sample, 'utf8'));
	mkdirSync(o.dir, { recursive: true });
	for (const b of batches(items, o.size)) {
		writeJson(join(o.dir, `batch-${String(b.n).padStart(3, '0')}.json`), {
			version: 1,
			rule: 'tatoeba/ru-review',
			note: 'Russian example sentences shown for the most frequent words (#720). a and b: the two teachers, c: the adjudicator (scripts/ru-sentence-review.mjs). Answers: {n, v: keep|skip, s: ru|en|de|word, r}.',
			packs,
			batch: b.n,
			items: b.items,
			a: [],
			b: [],
			c: []
		});
	}
	console.log(`${items.length} sentences shown under ${new Set(items.map((i) => i.key)).size} words, ${Math.ceil(items.length / o.size)} batches in ${o.dir}`);
}

function prompt(stage, packs, todo, batch) {
	const head = `You are ${REVIEWERS[stage]}\n\n${TASK}`;
	if (stage !== 'c') return `${head}\n\n${todo.map((it) => itemLine(it, packs)).join('\n')}`;
	const a = readVerdicts(batch.a.join('\n'));
	const b = readVerdicts(batch.b.join('\n'));
	const lines = todo.map((it) => `${itemLine(it, packs)}\n   teacher 1: ${JSON.stringify(a.get(it.n))}\n   teacher 2: ${JSON.stringify(b.get(it.n))}`);
	return `${head}\n\nAt least one of two teachers wants to skip each line below; their answers follow each line. Weigh both and decide every line yourself, with the scope that fits.\n\n${lines.join('\n')}`;
}

function ask(text) {
	return new Promise((ok, fail) => {
		const p = spawn('claude', ['-p', '--effort', 'high', '--tools', '', '--no-session-persistence', '--output-format', 'text'], { stdio: ['pipe', 'pipe', 'pipe'] });
		let out = '';
		let err = '';
		p.stdout.on('data', (d) => (out += d));
		p.stderr.on('data', (d) => (err += d));
		p.on('close', (code) => (code === 0 ? ok(out) : fail(new Error(`claude exited ${code}: ${err.slice(0, 500)}`))));
		p.stdin.end(text);
	});
}

/** pending: the items of a batch the stage has not answered (for c: only the flagged ones). */
function pending(stage, batch) {
	const have = readVerdicts(batch[stage].join('\n'));
	const scope = stage === 'c' ? flagged(batch.items, readVerdicts(batch.a.join('\n')), readVerdicts(batch.b.join('\n'))) : batch.items;
	return scope.filter((it) => !have.has(it.n));
}

async function run(stage, o) {
	if (!REVIEWERS[stage]) throw new Error('run needs a stage: a, b or c');
	const files = batchFiles(o.dir).filter((f, k) => !o.batches || o.batches.includes(k + 1));
	let next = 0;
	const worker = async () => {
		while (next < files.length) {
			const file = files[next++];
			for (let attempt = 0; attempt < 3; attempt++) {
				const batch = readJson(file);
				if (stage === 'c' && (pending('a', batch).length || pending('b', batch).length)) {
					console.log(`${file}: teachers a and b first`);
					break;
				}
				const todo = pending(stage, batch);
				if (todo.length === 0) break;
				const answer = await ask(prompt(stage, batch.packs, todo, batch));
				const got = readVerdicts(answer);
				const lines = todo.filter((it) => got.has(it.n)).map((it) => JSON.stringify({ n: it.n, ...got.get(it.n) }));
				batch[stage].push(...lines);
				writeJson(file, batch);
				console.log(`${file} ${stage}: ${lines.length} of ${todo.length} answered`);
			}
		}
	};
	await Promise.all(Array.from({ length: Math.max(1, o.jobs) }, worker));
}

function apply(o) {
	const lines = [];
	const counts = { keep: 0, skip: 0, undecided: 0, flagged: 0, byScope: {} };
	for (const file of batchFiles(o.dir)) {
		const batch = readJson(file);
		const [a, b, c] = ['a', 'b', 'c'].map((s) => readVerdicts(batch[s].join('\n')));
		counts.flagged += flagged(batch.items, a, b).length;
		for (const it of batch.items) {
			const d = decide(a.get(it.n), b.get(it.n), c.get(it.n));
			counts[d.v]++;
			if (d.v !== 'skip') continue;
			counts.byScope[d.s] = (counts.byScope[d.s] ?? 0) + 1;
			lines.push(skipLine(it, d));
		}
	}
	if (counts.undecided > 0) throw new Error(`${counts.undecided} items are undecided: run a, b and c to the end first`);
	const before = existsSync(o.skip) ? readFileSync(o.skip, 'utf8') : '';
	const merged = mergeSkip(before, lines);
	writeFileSync(o.skip, merged.text);
	console.log(JSON.stringify({ ...counts, added: merged.added, file: o.skip }));
}

const [cmd, ...rest] = process.argv.slice(2);
if (cmd === 'plan') plan(opts(rest));
else if (cmd === 'run') await run(rest[0], opts(rest.slice(1)));
else if (cmd === 'apply') apply(opts(rest));
else {
	console.error('usage: node scripts/ru-sentence-review.mjs plan --sample <review-ru.tsv> | run <a|b|c> | apply  [--dir <work dir>] (see the header)');
	process.exit(2);
}
