// The runner of the example sentence reviews of the filed Tatoeba packs (Russian #720, scripts/ru-sentence-review.mjs;
// European Portuguese #744, scripts/pt-sentence-review.mjs), a maintainer step like the picture review: `run` needs the
// `claude` command line and is never part of a build or a test. Each script gives its language, reviewers, task, work
// folder and skip list; main() does plan, run and apply (the scripts' headers say how).
import { spawn } from 'node:child_process';
import { existsSync, mkdirSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { batches, decide, flagged, itemLine, mergeSkip, parseSample, readVerdicts, skipLine } from './sentence-review-lib.mjs';

/**
 * main runs one command (argv: plan | run <a|b|c> | apply, then options) of a language's review. cfg: {lang, reviewers:
 * {a, b, c}, task, dir (default work folder), skip (the skip list), rule, note (the batch files' rule and note), script}.
 */
export async function main(cfg, argv) {
	const [cmd, ...rest] = argv;
	if (cmd === 'plan') plan(cfg, opts(cfg, rest));
	else if (cmd === 'run') await run(cfg, rest[0], opts(cfg, rest.slice(1)));
	else if (cmd === 'apply') apply(cfg, opts(cfg, rest));
	else {
		console.error(`usage: node scripts/${cfg.script} plan --sample <review-${cfg.lang}.tsv> | run <a|b|c> | apply  [--dir <work dir>] (see the header)`);
		process.exit(2);
	}
}

function opts(cfg, a) {
	const o = { sample: '', dir: cfg.dir, size: 40, jobs: 4, batches: null, skip: cfg.skip };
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

function plan(cfg, o) {
	if (!o.sample) throw new Error(`plan needs --sample <review-${cfg.lang}.tsv>`);
	const { packs, items } = parseSample(readFileSync(o.sample, 'utf8'));
	mkdirSync(o.dir, { recursive: true });
	for (const b of batches(items, o.size)) {
		writeJson(join(o.dir, `batch-${String(b.n).padStart(3, '0')}.json`), {
			version: 1,
			rule: cfg.rule,
			note: cfg.note,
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

function prompt(cfg, stage, packs, todo, batch) {
	const head = `You are ${cfg.reviewers[stage]}\n\n${cfg.task}`;
	if (stage !== 'c') return `${head}\n\n${todo.map((it) => itemLine(it, packs)).join('\n')}`;
	const a = readVerdicts(batch.a.join('\n'), cfg.lang);
	const b = readVerdicts(batch.b.join('\n'), cfg.lang);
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
function pending(cfg, stage, batch) {
	const have = readVerdicts(batch[stage].join('\n'), cfg.lang);
	const scope =
		stage === 'c' ? flagged(batch.items, readVerdicts(batch.a.join('\n'), cfg.lang), readVerdicts(batch.b.join('\n'), cfg.lang)) : batch.items;
	return scope.filter((it) => !have.has(it.n));
}

async function run(cfg, stage, o) {
	if (!cfg.reviewers[stage]) throw new Error('run needs a stage: a, b or c');
	const files = batchFiles(o.dir).filter((f, k) => !o.batches || o.batches.includes(k + 1));
	let next = 0;
	const worker = async () => {
		while (next < files.length) {
			const file = files[next++];
			for (let attempt = 0; attempt < 3; attempt++) {
				const batch = readJson(file);
				if (stage === 'c' && (pending(cfg, 'a', batch).length || pending(cfg, 'b', batch).length)) {
					console.log(`${file}: teachers a and b first`);
					break;
				}
				const todo = pending(cfg, stage, batch);
				if (todo.length === 0) break;
				const answer = await ask(prompt(cfg, stage, batch.packs, todo, batch));
				const got = readVerdicts(answer, cfg.lang);
				const lines = todo.filter((it) => got.has(it.n)).map((it) => JSON.stringify({ n: it.n, ...got.get(it.n) }));
				batch[stage].push(...lines);
				writeJson(file, batch);
				console.log(`${file} ${stage}: ${lines.length} of ${todo.length} answered`);
			}
		}
	};
	await Promise.all(Array.from({ length: Math.max(1, o.jobs) }, worker));
}

function apply(cfg, o) {
	const lines = [];
	const counts = { keep: 0, skip: 0, undecided: 0, flagged: 0, byScope: {} };
	for (const file of batchFiles(o.dir)) {
		const batch = readJson(file);
		const [a, b, c] = ['a', 'b', 'c'].map((s) => readVerdicts(batch[s].join('\n'), cfg.lang));
		counts.flagged += flagged(batch.items, a, b).length;
		for (const it of batch.items) {
			const d = decide(a.get(it.n), b.get(it.n), c.get(it.n));
			counts[d.v]++;
			if (d.v !== 'skip') continue;
			counts.byScope[d.s] = (counts.byScope[d.s] ?? 0) + 1;
			lines.push(skipLine(it, d, cfg.lang));
		}
	}
	if (counts.undecided > 0) throw new Error(`${counts.undecided} items are undecided: run a, b and c to the end first`);
	const before = existsSync(o.skip) ? readFileSync(o.skip, 'utf8') : '';
	const merged = mergeSkip(before, lines);
	writeFileSync(o.skip, merged.text);
	console.log(JSON.stringify({ ...counts, added: merged.added, file: o.skip }));
}
