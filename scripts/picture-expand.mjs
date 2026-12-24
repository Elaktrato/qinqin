#!/usr/bin/env node
// Pictures for more beginner words, in every study language: a maintainer step like the picture review
// (scripts/picture-review.mjs), never part of a build or a test.
//
//   node scripts/picture-expand.mjs plan --db <qinqin.db> --cache <dir> [--skip <tsv>] [--lang <code>]
//       reads a server database seeded with every bundled pack (`qinqin seed --languages all`): the level words
//       of each study language (LEVELS) that no row of scripts/images/<pack>/map.tsv gives a picture yet, with
//       their English meanings, and finds each word's candidate pictures among all OpenMoji and Mulberry pictures
//       (picture-expand-lib.mjs candidatesFor: the CLDR emoji names of the word's language, pinned in
//       scripts/images/pins.json, and the pictures' English names). A pair a review removed is no candidate.
//       Words with candidates go into scripts/images/review/<lang>-expand-NN.json. --skip names words another
//       change maps (language and form, tab-separated: a Starter set in the making). --lang plans one language
//       again next to its answered batches: only words with a candidate no earlier batch offered them, numbered on.
//   node scripts/picture-expand.mjs prompt <batch file> <a|b|c>
//   node scripts/picture-expand.mjs answer <batch file> <a|b|c> <answers.jsonl>
//       the review, as in scripts/picture-review.mjs: two teacher agents (a, b; scripts/images/review/reviewers.json)
//       pick one candidate or none for every word, the adjudicator (c) decides where they differ.
//   node scripts/picture-expand.mjs apply
//       writes the decisions into the batch files and the picked pictures into scripts/images/<pack>/manual.tsv
//       (whole-word rows); then run scripts/build-picture-map.mjs to rebuild the maps.
import { existsSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { DatabaseSync } from 'node:sqlite';
import { MANUAL_HEADER, MAP_HEADER, csvLine, formatTsv, mulberryConcepts, openmojiConcepts, parseTsv, svgLooksPlain } from './images-lib.mjs';
import { fetchPinned, zipExtract, zipList } from './images-io.mjs';
import { candidateIndex, candidatesFor, decidePick, pickRows, readPicks } from './picture-expand-lib.mjs';
import { batches, REMOVED_HEADER } from './picture-review-lib.mjs';
import { overlayAnnotations, parseJsonLines } from './topics-lib.mjs';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const dir = join(root, 'scripts/images/review');
const PACKS = ['openmoji', 'mulberry'];
const BATCH = 300;

/** The words a learner meets first: the levels of each language's word list that the review covers. */
export const LEVELS = {
	zh: { scheme: 'hsk-words', levels: ['HSK 1', 'HSK 2', 'HSK 3', 'HSK 4'] },
	ja: { scheme: 'jlpt-words', levels: ['≈ N5', '≈ N4', '≈ N3'] },
	ko: { scheme: 'ko-levels', levels: ['Beginner', 'Intermediate'] },
	de: { scheme: 'de-levels', levels: ['≈ A1', '≈ A2', '≈ B1'] },
	es: { scheme: 'es-levels', levels: ['≈ A1', '≈ A2', '≈ B1'] },
	pt: { scheme: 'pt-levels', levels: ['≈ A1', '≈ A2', '≈ B1'] },
	ru: { scheme: 'ru-levels', levels: ['A1', 'A2', 'B1'] },
	lt: { scheme: 'lt-levels', levels: ['≈ A1', '≈ A2', '≈ B1'] },
	ms: { scheme: 'ms-levels', levels: ['≈ A1', '≈ A2', '≈ B1'] }
};
const LANGUAGE = {
	zh: 'Mandarin Chinese',
	ja: 'Japanese',
	ko: 'Korean',
	de: 'German',
	es: 'Spanish (of Spain)',
	pt: 'European Portuguese',
	ru: 'Russian',
	lt: 'Lithuanian',
	ms: 'Malay (of Malaysia)'
};

const readJson = (p) => JSON.parse(readFileSync(p, 'utf8'));

function opts(a) {
	const o = { db: '', cache: '', skip: '', lang: '' };
	for (let i = 0; i < a.length; i += 2) {
		const k = a[i].replace(/^--/, '');
		if (!(k in o) || !a[i + 1]) throw new Error(`unknown option or missing value: ${a[i]}`);
		o[k] = a[i + 1];
	}
	return o;
}

/** Every OpenMoji and Mulberry picture the server would accept, with what it shows, as candidateIndex concepts. */
async function allPictures(cache) {
	const pins = readJson(join(root, 'scripts/images/pins.json'));
	const om = JSON.parse((await fetchPinned(pins.openmoji.data, cache)).buf.toString('utf8'));
	const omZip = (await fetchPinned(pins.openmoji.zip, cache)).file;
	const omDir = zipExtract(omZip, join(cache, 'openmoji-svg'));
	const plain = (d, names) => new Set(names.filter((n) => svgLooksPlain(readFileSync(join(d, n + '.svg'), 'utf8'))));
	const omHave = plain(omDir, zipList(omZip).filter((n) => n.endsWith('.svg')).map((n) => n.replace(/\.svg$/, '')));
	const cldr = {};
	for (const l of Object.keys(LEVELS)) {
		const pin = l === 'pt' ? pins.cldr['pt-PT'] : pins.cldr[l];
		cldr[l] = JSON.parse((await fetchPinned(pin, cache)).buf.toString('utf8')).annotations.annotations;
	}
	// Portugal's names first, Brazil's where Portugal gives none (pt-PT lists only what differs)
	const ptBase = JSON.parse((await fetchPinned(pins.cldr.pt, cache)).buf.toString('utf8')).annotations.annotations;
	cldr.pt = overlayAnnotations(ptBase, cldr.pt);
	const groups = new Map(om.map((e) => [e.hexcode, [e.group, e.subgroups].filter(Boolean).join(': ')]));
	const omConcepts = openmojiConcepts(om, cldr, omHave).map((c) => ({ ...c, pack: 'openmoji', shows: groups.get(c.id) ?? '' }));
	const mbCsv = (await fetchPinned(pins.mulberry.data, cache)).buf.toString('utf8');
	const mbZip = (await fetchPinned(pins.mulberry.zip, cache)).file;
	const mbDir = zipExtract(mbZip, join(cache, 'mulberry-svg'));
	const mbAll = zipList(mbZip).filter((n) => n.startsWith('EN-symbols/') && n.endsWith('.svg')).map((n) => n.slice('EN-symbols/'.length, -'.svg'.length));
	const lines = mbCsv.replace(/\r\n/g, '\n').split('\n').filter(Boolean);
	const head = csvLine(lines[0]);
	const category = new Map(lines.slice(1).map((l) => csvLine(l)).map((f) => [f[head.indexOf('symbol-en')], f[head.indexOf('category-en')]]));
	const mbConcepts = mulberryConcepts(mbCsv, plain(join(mbDir, 'EN-symbols'), mbAll)).map((c) => ({ ...c, pack: 'mulberry', shows: category.get(c.file) ?? '' }));
	return [...omConcepts, ...mbConcepts];
}

/** The level words of a language from the seeded database: [{target, forms, reading, level, senses}]. */
function levelWords(db, lang) {
	const { scheme, levels } = LEVELS[lang];
	const rows = db
		.prepare(
			`SELECT e.id, e.ext_key, l.name, l.ord FROM schemes s JOIN levels l ON l.scheme_id = s.id AND l.deleted_at IS NULL
			 JOIN level_members m ON m.level_id = l.id AND m.deleted_at IS NULL JOIN entries e ON e.id = m.entry_id AND e.deleted_at IS NULL
			 WHERE s.pack_id = ? AND s.deleted_at IS NULL AND (e.kind = 'word' OR (? = 'zh' AND m.derived = 0)) ORDER BY l.ord, e.id`
		)
		// a Chinese single-character word is a character entry (one the importer took from a longer word, 萄 of 葡萄, is
		// derived and no word); JLPT's kanji characters are no words (their manual rows would name no dictionary word)
		.all(scheme, lang)
		.filter((r) => levels.includes(r.name));
	const forms = db.prepare(`SELECT text FROM forms WHERE entry_id = ? AND deleted_at IS NULL ORDER BY ord`);
	const readings = db.prepare(`SELECT type, value FROM readings WHERE entry_id = ? AND deleted_at IS NULL ORDER BY ord`);
	const senses = db.prepare(
		`SELECT s.glosses FROM senses s JOIN dictionaries d ON d.id = s.dictionary_id AND d.deleted_at IS NULL
		 WHERE s.entry_id = ? AND s.deleted_at IS NULL AND d.gloss_language = 'en' ORDER BY d.id, s.ord`
	);
	const seen = new Set();
	const out = [];
	for (const r of rows) {
		if (seen.has(r.id)) continue;
		seen.add(r.id);
		const f = forms.all(r.id).map((x) => x.text);
		const rd = readings.all(r.id);
		const kana = lang === 'ja' && f.length === 0 ? rd.filter((x) => x.type === 'kana').map((x) => x.value) : [];
		const glosses = senses
			.all(r.id)
			.map((s) => JSON.parse(s.glosses).filter((g) => typeof g === 'string' && g.trim()))
			.filter((g) => g.length);
		const head = r.ext_key.replace(/\|.*$/, '');
		const word = lang === 'ja' || lang === 'ko' ? (f[0] ?? kana[0] ?? rd[0]?.value ?? head) : (f[0] ?? head);
		out.push({ target: r.ext_key, targets: [r.ext_key, ...f, ...kana], forms: [...new Set([...f, ...kana, ...(r.ext_key.includes(':') ? [] : [head])])], word, reading: rd.find((x) => x.value !== word)?.value ?? '', level: r.name, senses: glosses });
	}
	return out;
}

function readMap(pack) {
	return parseTsv(readFileSync(join(root, 'scripts/images', pack, 'map.tsv'), 'utf8'), MAP_HEADER);
}

async function plan(o) {
	if (!o.db || !o.cache) throw new Error('plan needs --db and --cache');
	if (o.lang && !(o.lang in LEVELS)) throw new Error(`no levels for ${o.lang}`);
	if (!o.lang && readdirSync(dir).some((f) => f.includes('-expand-'))) throw new Error('expand batches exist already; answer them, delete them, or plan one --lang again');
	// with --lang: the candidates each word was already offered, and the batch number to go on from
	const offered = new Map();
	let next = 1;
	for (const f of o.lang ? batchFiles().filter((f) => f.split('/').pop().startsWith(`${o.lang}-expand-`)) : []) {
		const b = readJson(f);
		if (b.items.some((it) => it.decision?.v !== 'pick' && it.decision?.v !== 'none')) throw new Error(`${f}: answer and apply it first`);
		next = Math.max(next, b.batch + 1);
		for (const it of b.items) offered.set(it.target, new Set(it.candidates.map((c) => c.key)));
	}
	const db = new DatabaseSync(o.db, { readOnly: true });
	const concepts = await allPictures(o.cache);
	const name = new Map(concepts.map((c) => [`${c.pack}|${c.id}`, c]));
	const mapped = new Set(PACKS.flatMap((p) => readMap(p).map((r) => `${r.language}\t${r.target}`)));
	const removed = new Set(
		PACKS.flatMap((p) => {
			const f = join(root, 'scripts/images', p, 'removed.tsv');
			return existsSync(f) ? parseTsv(readFileSync(f, 'utf8'), REMOVED_HEADER).map((r) => `${r.language}\t${r.target}\t${p}|${r.concept}`) : [];
		})
	);
	const skip = new Set(o.skip ? readFileSync(o.skip, 'utf8').split('\n').filter(Boolean).map((l) => l.split('\t').slice(0, 2).join('\t')) : []);
	for (const lang of o.lang ? [o.lang] : Object.keys(LEVELS)) {
		const ix = candidateIndex(concepts, lang);
		const items = [];
		let without = 0;
		let total = 0;
		for (const w of levelWords(db, lang)) {
			if (w.targets.some((t) => mapped.has(`${lang}\t${t}`)) || w.forms.some((f) => skip.has(`${lang}\t${f}`))) continue;
			total++;
			const cands = candidatesFor(w, ix, lang).filter((c) => !w.targets.some((t) => removed.has(`${lang}\t${t}\t${c.key}`)));
			// a word whose only candidates share an English tag with it (축하하다 "celebrate": balloon, party popper) is
			// left out: such candidates are rarely the word, and the review is spent where pictures fit
			if (!cands.length || cands.every((c) => c.basis === 'tag')) {
				without++;
				continue;
			}
			if (offered.has(w.target) && cands.every((c) => offered.get(w.target).has(c.key))) continue;
			items.push({
				id: `${lang}|${w.target}`,
				language: lang,
				target: w.target,
				word: w.word,
				reading: w.reading,
				level: w.level,
				senses: w.senses.slice(0, 5).map((g, k) => `${k + 1}) ${g.slice(0, 4).join('; ').slice(0, 160)}`),
				candidates: cands.map((c) => ({ key: c.key, name: name.get(c.key).label.replace(/_/g, ' '), shows: name.get(c.key).shows, set: c.key.startsWith('openmoji|') ? 'OpenMoji emoji' : 'Mulberry symbol', basis: c.basis, score: c.score }))
			});
		}
		for (const b of batches(items, BATCH).map((b) => ({ ...b, n: b.n + next - 1 }))) {
			const doc = {
				version: 1,
				rule: 'images/expand',
				note: 'Level words without a picture and the pictures that may show them (scripts/picture-expand.mjs): word, reading, level, English senses, the candidates (pack|concept, English name, what it shows, how found). a and b: two teacher agents pick one or none, c: the adjudicator where they differ (scripts/images/review/reviewers.json); decision: what was applied.',
				language: lang,
				batch: b.n,
				items: b.items
			};
			writeFileSync(join(dir, `${lang}-expand-${String(b.n).padStart(2, '0')}.json`), JSON.stringify(doc, null, 1) + '\n');
		}
		console.log(`${lang}: ${total} level words without a picture, ${items.length} with candidates, ${without} without one or with English tags only`);
	}
}

const batchFiles = () =>
	readdirSync(dir)
		.filter((f) => /^[a-z]{2}-expand-\d+\.json$/.test(f))
		.sort()
		.map((f) => join(dir, f));

const TASK = `A language-learning app shows a small picture next to a word on flashcards and on the word's page, so that a beginner links the word to its meaning without English. The words below have no picture yet; each line lists the pictures that may show the word, found automatically by their names (most are wrong or weak: an English double meaning, a related but different thing, a picture too abstract to teach anything).

Decide for every line:
- "pick": one candidate clearly shows the word's main meaning, the one a beginner learns first, and a learner would understand it without English. The picture stands for the whole word in every meaning language, so it must fit that main meaning, not a rare sense.
- "none": no candidate does. Choose none when in doubt: no picture is better than a wrong one. Choose none also for a picture that is culturally misleading or offensive, and for words a picture cannot teach (grammar words, abstract ideas), unless a candidate really shows them.

Each candidate gives its English name, its set (OpenMoji: emoji drawn as black outlines; Mulberry: coloured symbols for communication aids) and its category, which tells, for example, the animal "bat" from the baseball bat. Line format: number | word | reading | level | English senses | candidates (k: name [set, category]).

Answer with one JSON object per line and nothing else, one line per item, in the same order: {"i": <number>, "v": "pick", "c": <candidate number>} or {"i": <number>, "v": "none", "r": "<short reason>"}.`;

function itemLine(it) {
	const cands = it.candidates.map((c, k) => `${k + 1}: "${c.name}" [${c.set}${c.shows ? `, ${c.shows}` : ''}]`).join('; ');
	return `${it.i} | ${it.word} | ${it.reading || '-'} | ${it.level} | ${it.senses.join('  ') || '(no English senses)'} | ${cands}`;
}

function pending(stage, batch) {
	const counts = new Map(batch.items.map((it) => [it.i, it.candidates.length]));
	const have = new Set((batch[stage] ?? []).map((x) => x.i));
	if (stage !== 'c') return batch.items.filter((it) => !have.has(it.i));
	const a = readPicks(batch.a ?? [], counts);
	const b = readPicks(batch.b ?? [], counts);
	return batch.items.filter((it) => !have.has(it.i) && decidePick(a.get(it.i), b.get(it.i)).v === 'disputed').map((it) => ({ ...it, _a: a.get(it.i), _b: b.get(it.i) }));
}

function printPrompt(file, stage) {
	const batch = readJson(file);
	const role = readJson(join(dir, 'reviewers.json'))[batch.language].reviewers.find((r) => r.stage === stage).role;
	const todo = pending(stage, batch);
	if (!todo.length) return console.error(`${file}: stage ${stage} has nothing left to answer`);
	const head = `You are ${role[0].toLowerCase()}${role.slice(1)}\n\nThe words are ${LANGUAGE[batch.language]}.\n\n${TASK}`;
	const lines = stage === 'c' ? todo.map((it) => `${itemLine(it)}\n   teacher A: ${JSON.stringify(it._a)}\n   teacher B: ${JSON.stringify(it._b)}`) : todo.map(itemLine);
	const intro = stage === 'c' ? '\n\nTwo teachers disagreed on these lines; their answers follow each line. Weigh both and decide.' : '';
	process.stdout.write(`${head}${intro}\n\n${lines.join('\n')}\n`);
}

function recordAnswers(file, stage, answers) {
	const batch = readJson(file);
	const todo = pending(stage, batch);
	const counts = new Map(batch.items.map((it) => [it.i, it.candidates.length]));
	const ids = new Set(todo.map((t) => t.i));
	const got = parseJsonLines(readFileSync(answers, 'utf8')).filter((x) => ids.has(x.i) && readPicks([x], counts).size === 1);
	batch[stage] = [...(batch[stage] ?? []), ...got];
	writeFileSync(file, JSON.stringify(batch, null, 1) + '\n');
	console.log(`${file.split('/').pop()} ${stage}: ${got.length}/${todo.length} answered, ${todo.length - got.length} still open`);
}

function apply() {
	const all = [];
	const n = {};
	for (const file of batchFiles()) {
		const batch = readJson(file);
		const counts = new Map(batch.items.map((it) => [it.i, it.candidates.length]));
		const [a, b, c] = ['a', 'b', 'c'].map((s) => readPicks(batch[s] ?? [], counts));
		const count = (n[batch.language] ??= { items: 0, pick: 0, none: 0, adjudicated: 0, undecided: 0 });
		for (const it of batch.items) {
			const d = decidePick(a.get(it.i), b.get(it.i), c.get(it.i));
			it.decision = d;
			count.items++;
			if (d.by === 'adjudicator') count.adjudicated++;
			count[d.v === 'pick' || d.v === 'none' ? d.v : 'undecided']++;
			all.push(it);
		}
		writeFileSync(file, JSON.stringify(batch, null, 1) + '\n');
	}
	const rows = pickRows(all);
	for (const pack of PACKS) {
		const file = join(root, 'scripts/images', pack, 'manual.tsv');
		const have = parseTsv(readFileSync(file, 'utf8'), MANUAL_HEADER);
		const known = new Set(have.map((r) => `${r.language}\t${r.target}`));
		const add = rows.filter((r) => r.pack === pack && !known.has(`${r.language}\t${r.target}`)).map(({ pack: _, ...r }) => r);
		// the rows already there keep their order (manual.tsv is also written by hand); new ones follow
		writeFileSync(file, formatTsv(MANUAL_HEADER, [...have, ...add]));
	}
	console.log(JSON.stringify(n));
	console.log(`manual rows ${rows.length}`);
}

const [cmd, ...rest] = process.argv.slice(2);
if (cmd === 'plan') await plan(opts(rest));
else if (cmd === 'prompt' && rest.length === 2) printPrompt(resolve(rest[0]), rest[1]);
else if (cmd === 'answer' && rest.length === 3) recordAnswers(resolve(rest[0]), rest[1], resolve(rest[2]));
else if (cmd === 'apply') apply();
else {
	console.error('usage: node scripts/picture-expand.mjs plan --db <qinqin.db> --cache <dir> [--skip <tsv>] [--lang <code>] | prompt <batch> <a|b|c> | answer <batch> <a|b|c> <answers.jsonl> | apply');
	process.exit(2);
}
