#!/usr/bin/env node
// Build plugins/data/ja-grammar-openjlpt: OpenJLPT's 526 grammar points
// (https://github.com/evanclan/OpenJLPT, CC BY-SA 4.0) as a grammar pack in
// the format of lessons.json (plugins/data/README.md), plus manifest.json and
// a reviewable COVERAGE.md. OpenJLPT plan, Task B
// (docs/superpowers/plans/2026-11-30-openjlpt.md).
//
// Usage:
//
//   node scripts/build-openjlpt-grammar.mjs --openjlpt <dir> [--check]
//       [--overlaps <file>] [--ja-grammar <dir>] [--out <dir>]
//
// --openjlpt is a checkout of OpenJLPT at the commit scripts/openjlpt-grammar/
// pin.json records (never committed); only data/json/grammar/n5..n1.json are
// read, as data, and each must have the pinned SHA-256. --overlaps (default
// scripts/openjlpt-grammar/overlaps.tsv) links points to the ja-grammar
// lessons that teach the same point; corrections.json beside it holds qinqin's
// marked changes to OpenJLPT's text (applied only to the text they were
// written for); --ja-grammar (default
// plugins/data/ja-grammar) is where those lessons are checked. --check builds
// in memory and fails when the committed files differ.
import { createHash } from 'node:crypto';
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

export class OpenJlptError extends Error {}

function fail(message) {
	throw new OpenJlptError(message);
}

export const PACK_ID = 'ja-grammar-openjlpt';
export const TARGET_PACK = 'ja-grammar';

// The pack's levels mirror ja-grammar's ids, names and badges, so the
// Grammar page shows the two packs as one list per level.
export const LEVELS = [
	{ id: 'n5', name: 'Level N5 · First sentences', level: 'N5' },
	{ id: 'n4', name: 'Level N4 · Everyday Japanese', level: 'N4' },
	{ id: 'n3', name: 'Level N3 · Connected speech', level: 'N3' },
	{ id: 'n2', name: 'Level N2 · Nuance and attitude', level: 'N2' },
	{ id: 'n1', name: 'Level N1 · Mastery', level: 'N1' }
];

// The server's limits (server/internal/grammar/schema.go).
const MAX_TITLE = 120;
const MAX_SUMMARY = 300;
const MAX_PATTERN_LINES = 5;
const MAX_PATTERN_LINE = 120;
const MAX_PARAGRAPH = 2000;
const MAX_EXAMPLES = 20;
const MAX_TEXT = 500;
const MAX_SAME_AS = 5;
const MAX_TAGS = 10;
const MAX_TAG = 40;
const TAG = /^[a-z]+(-[a-z]+)*$/;
const ID = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const CONTROL = /[\u0000-\u001f\u007f-\u009f]/;
const KANJI = /[㐀-䶿一-鿿豈-﫿々]/;

const runes = (s) => Array.from(s).length;

function count(haystack, needle) {
	return needle === '' ? 0 : haystack.split(needle).length - 1;
}

function text(path, s, { required = true, max }) {
	if (s === undefined && !required) return '';
	if (typeof s !== 'string') fail(`${path}: must be a string`);
	if (required && s.trim() === '') fail(`${path}: is required`);
	if (CONTROL.test(s)) fail(`${path}: contains a control character`);
	if (runes(s) > max) fail(`${path}: ${runes(s)} characters, at most ${max}`);
	return s.trim();
}

/**
 * readingFromFurigana turns OpenJLPT's ruby notation ({漢字|かんじ}) into the
 * sentence's kana reading. It returns '' when there is nothing to add (a
 * kana-only sentence) or the ruby cannot be trusted: its base text is not the
 * sentence, it is malformed, or kanji are left outside it.
 */
export function readingFromFurigana(furigana, sentence) {
	if (!KANJI.test(sentence)) return '';
	if (typeof furigana !== 'string' || furigana === '') return '';
	let base = '';
	let reading = '';
	const re = /\{([^{}|]+)\|([^{}|]+)\}|([^{}|]+)/gy;
	let m;
	let at = 0;
	while (at < furigana.length) {
		re.lastIndex = at;
		m = re.exec(furigana);
		if (!m) return '';
		if (m[3] !== undefined) {
			base += m[3];
			reading += m[3];
		} else {
			base += m[1];
			reading += m[2];
		}
		at = re.lastIndex;
	}
	if (base !== sentence || KANJI.test(reading)) return '';
	return reading;
}

/** cores: the pattern's alternatives without 〜 and a full-width （note）, e.g. "〜せる / 〜させる" → せる, させる. */
function cores(pattern) {
	return pattern
		.replace(/（[^）]*）/g, '')
		.split(/\s*[／/]\s*/)
		.map((raw) => raw.trim().replace(/^[〜～]/, ''))
		.filter((alt) => alt !== '');
}

/**
 * deriveFocus is the part of an example the lesson highlights: the longest
 * alternative of the pattern (〜 and a full-width （note） dropped) that is at
 * least two characters long and occurs exactly once in the sentence, so あそこ
 * wins over the そこ inside it; '' when none does (a conjugated or
 * discontinuous pattern, or a one-character particle that could hit inside a
 * word).
 */
export function deriveFocus(pattern, sentence) {
	const alts = cores(pattern).sort((a, b) => runes(b) - runes(a));
	for (const alt of alts) {
		if (/[〜～…]/.test(alt) || runes(alt) < 2) continue;
		if (count(sentence, alt) === 1) return alt;
	}
	return '';
}

/** splitTop splits at " / " outside brackets ((), （）, [], {}). */
function splitTop(s) {
	const out = [];
	let depth = 0;
	let start = 0;
	for (let i = 0; i < s.length; i++) {
		const c = s[i];
		if ('(（[{'.includes(c)) depth++;
		else if (')）]}'.includes(c)) depth = Math.max(0, depth - 1);
		else if (depth === 0 && s.startsWith(' / ', i)) {
			out.push(s.slice(start, i));
			start = i + 3;
			i += 2;
		}
	}
	out.push(s.slice(start));
	return out.map((x) => x.trim()).filter(Boolean);
}

/**
 * patternLines is the lesson's pattern block from OpenJLPT's formation. The
 * formation's " / " separates both whole alternatives and the choices inside
 * one slot ("Noun + に + 行く / 来る / 帰る", the brace layouts "Verb-plain /
 * i-Adj / Noun + でしょう"), so it is split into lines only when every piece
 * names the grammar point (one of its alternatives; a te- or ta-form slot
 * supplies the pattern's leading て, で, た or だ), never inside brackets;
 * otherwise the line stays as OpenJLPT wrote it.
 */
export function patternLines(pattern, formation) {
	const points = cores(pattern).flatMap((c) => c.split(/[〜～…]/)).filter((c) => c !== '');
	const carries = (piece) =>
		points.some((c) => piece.includes(c) || (/^[てでただ]/.test(c) && runes(c) > 2 && piece.includes(c.slice(1))));
	const pieces = splitTop(formation);
	const lines = pieces.length > 1 && pieces.every(carries) ? pieces : [formation.trim()];
	return [...new Set(lines)];
}

/**
 * parseCorrections reads corrections.json: qinqin's marked changes to
 * OpenJLPT's text, [{example, field: "translation", from, to, why}]. `from`
 * is the text the change was written for; the build refuses to apply it to
 * anything else.
 */
export function parseCorrections(raw) {
	let list;
	try {
		list = JSON.parse(raw);
	} catch (err) {
		fail(`corrections.json: not valid JSON: ${err.message}`);
	}
	if (!Array.isArray(list)) fail('corrections.json: want a list');
	return list.map((c, i) => {
		const at = `corrections.json[${i}]`;
		if (c === null || typeof c !== 'object') fail(`${at}: must be an object`);
		if (typeof c.example !== 'string' || !ID.test(c.example)) fail(`${at}.example: not an example id`);
		if (c.field !== 'translation') fail(`${at}.field: ${JSON.stringify(c.field)}, want "translation"`);
		const from = text(`${at}.from`, c.from, { max: MAX_TEXT });
		const to = text(`${at}.to`, c.to, { max: MAX_TEXT });
		const why = text(`${at}.why`, c.why, { max: MAX_PARAGRAPH });
		if (from === to) fail(`${at}: changes nothing`);
		return { example: c.example, field: c.field, from, to, why };
	});
}

/** parseOverlaps reads overlaps.tsv: OpenJLPT id → ja-grammar lesson ids. */
export function parseOverlaps(tsv) {
	const out = new Map();
	tsv.split('\n').forEach((line, i) => {
		if (line.trim() === '' || line.startsWith('#')) return;
		const where = `overlaps.tsv line ${i + 1}`;
		const cols = line.split('\t');
		if (cols.length !== 4) fail(`${where}: ${cols.length} columns, want 4`);
		const [id, lessons, confidence] = cols;
		if (!ID.test(id)) fail(`${where}: ${JSON.stringify(id)} is not a point id`);
		if (out.has(id)) fail(`${where}: ${id} is listed twice`);
		if (confidence !== 'high' && confidence !== 'medium') fail(`${where}: confidence ${JSON.stringify(confidence)}, want high or medium`);
		const ids = lessons.split(',');
		if (ids.length > MAX_SAME_AS) fail(`${where}: ${ids.length} lessons, at most ${MAX_SAME_AS}`);
		for (const l of ids) if (!ID.test(l)) fail(`${where}: ${JSON.stringify(l)} is not a lesson id`);
		if (new Set(ids).size !== ids.length) fail(`${where}: a lesson is listed twice`);
		out.set(id, ids);
	});
	return out;
}

/**
 * topicTags are OpenJLPT's topic tags of a point (#373; its controlled
 * vocabulary, schema/grammar.schema.json), in OpenJLPT's order: lowercase ids,
 * at most MAX_TAGS, none twice; [] when the point has none.
 */
function topicTags(at, tags) {
	if (tags === undefined || tags === null) return [];
	if (!Array.isArray(tags) || tags.length > MAX_TAGS) fail(`${at}.tags: want a list of at most ${MAX_TAGS}`);
	for (const t of tags) {
		if (typeof t !== 'string' || !TAG.test(t) || t.length > MAX_TAG) fail(`${at}.tags: ${JSON.stringify(t)} is not a tag id`);
	}
	if (new Set(tags).size !== tags.length) fail(`${at}.tags: a tag is listed twice`);
	return [...tags];
}

/**
 * toLesson maps one OpenJLPT point onto a lesson: the pattern is the title,
 * the meaning the summary, the formation's alternatives the pattern lines,
 * the reading (when the pattern has kanji) and the notes the body, the
 * examples keep their sentence, ruby reading and translation, and OpenJLPT's
 * topic tags are kept (#373; romaji is left out). No exercise
 * answers are invented: no distractors, so the lesson practises word order.
 */
export function toLesson(p, sameAs) {
	if (p === null || typeof p !== 'object' || Array.isArray(p)) fail('a point must be an object');
	const id = p.id;
	if (typeof id !== 'string' || !ID.test(id) || id.length > 128) fail(`point id ${JSON.stringify(id)} is not a valid id`);
	const at = `point ${id}`;
	const level = LEVELS.find((l) => l.level === p.level);
	if (!level) fail(`${at}: level ${JSON.stringify(p.level)} is not N5 to N1`);
	const pattern = text(`${at}.pattern`, p.pattern, { max: MAX_TITLE });
	const reading = text(`${at}.reading`, p.reading, { required: false, max: MAX_TITLE });
	const meaning = text(`${at}.meaning`, p.meaning, { max: MAX_SUMMARY });
	const formation = text(`${at}.formation`, p.formation, { max: MAX_PARAGRAPH });
	const notes = text(`${at}.notes`, p.notes, { required: false, max: MAX_PARAGRAPH });

	let lines = patternLines(pattern, formation);
	if (lines.length > MAX_PATTERN_LINES) {
		lines = [...lines.slice(0, MAX_PATTERN_LINES - 1), lines.slice(MAX_PATTERN_LINES - 1).join(' / ')];
	}
	lines.forEach((l, i) => {
		if (runes(l) > MAX_PATTERN_LINE) fail(`${at}.formation line ${i + 1}: ${runes(l)} characters, at most ${MAX_PATTERN_LINE}`);
	});

	const body = [];
	if (reading) body.push(`Reading: ${reading}`);
	body.push(notes || meaning);

	if (!Array.isArray(p.examples) || p.examples.length < 1 || p.examples.length > MAX_EXAMPLES) {
		fail(`${at}.examples: want 1 to ${MAX_EXAMPLES} examples`);
	}
	const examples = p.examples.map((e, i) => {
		const ep = `${at}.examples[${i}]`;
		if (e === null || typeof e !== 'object') fail(`${ep}: must be an object`);
		const ja = text(`${ep}.ja`, e.ja, { max: MAX_TEXT });
		const en = text(`${ep}.en`, e.en, { max: MAX_TEXT });
		const furigana = text(`${ep}.furigana`, e.furigana, { required: false, max: MAX_TEXT * 4 });
		return {
			id: `${id}-${i + 1}`,
			text: ja,
			reading: readingFromFurigana(furigana, ja),
			translation: en,
			focus: deriveFocus(pattern, ja),
			distractors: []
		};
	});

	const lesson = { id, level: level.id, title: pattern, summary: meaning, pattern: lines, body, examples };
	if (sameAs && sameAs.length > 0) lesson.sameAs = sameAs.map((l) => `${TARGET_PACK}:${l}`);
	const tags = topicTags(at, p.tags);
	if (tags.length > 0) lesson.tags = tags;
	return lesson;
}

function sha256(buf) {
	return createHash('sha256').update(buf).digest('hex');
}

export function manifestFor(pin) {
	const short = pin.commit.slice(0, 7);
	return {
		id: PACK_ID,
		name: 'Japanese grammar points (OpenJLPT)',
		version: `openjlpt@${short}`,
		type: 'grammar',
		language: 'ja',
		license: 'CC-BY-SA-4.0',
		attribution: `Grammar points from OpenJLPT ${pin.release} (commit ${short}), OpenJLPT contributors, CC BY-SA 4.0 (https://github.com/evanclan/OpenJLPT): patterns, meanings, formation, notes, example sentences, readings and translations as written there, a few translations corrected by qinqin. Levels are OpenJLPT's (unofficial; the JLPT publishes no grammar list). Converted for qinqin; the links to qinqin's own lessons are qinqin's.`,
		format: 'json',
		notice:
			`Grammar points from [OpenJLPT](https://github.com/evanclan/OpenJLPT) (release ${pin.release}, commit ${short}), written by the OpenJLPT contributors and released under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/); this pack is shared under the same licence. The explanations and example sentences are OpenJLPT's original writing; qinqin converted them, corrected a few translations (listed in the pack's ATTRIBUTION.md) and added the links to its own lessons that teach the same point.\n\n` +
			`The JLPT publishes no grammar list. The levels are OpenJLPT's placement (“the consensus of common JLPT preparation materials”), not official levels. The lessons have no fill-the-gap answers; practice is word order. Not reviewed by a native speaker for qinqin.`
	};
}

/** renderCoverage: every point per level with the ja-grammar lessons it shares. */
export function renderCoverage(lessons, pin) {
	const lines = [
		'# Japanese grammar points (OpenJLPT) — contents',
		'',
		`Generated by \`scripts/build-openjlpt-grammar.mjs\` from OpenJLPT ${pin.release} (commit ${pin.commit.slice(0, 7)}).`,
		'The last column names the lessons of `ja-grammar` that teach the same point (`scripts/openjlpt-grammar/overlaps.tsv`);',
		'the Grammar page shows such a point with that lesson. Topics are OpenJLPT\'s tags (the Grammar page\'s topic filter).',
		''
	];
	for (const lv of LEVELS) {
		const inLevel = lessons.filter((l) => l.level === lv.id);
		lines.push(`## ${lv.level} (${inLevel.length} points)`, '', '| # | Pattern | Id | Same point in ja-grammar | Topics |', '|---|---------|----|--------------------------|--------|');
		inLevel.forEach((l, i) => {
			const same = (l.sameAs ?? []).map((s) => s.slice(TARGET_PACK.length + 1)).join(', ');
			lines.push(`| ${i + 1} | ${l.title.replace(/[\\|]/g, '\\$&')} | ${l.id} | ${same} | ${(l.tags ?? []).join(', ')} |`);
		});
		lines.push('');
	}
	return lines.join('\n');
}

const json = (v) => `${JSON.stringify(v, null, 2)}\n`;

/**
 * buildPack reads the pinned OpenJLPT grammar files and the overlaps, checks
 * them, and writes (or with check compares) lessons.json, manifest.json and
 * COVERAGE.md in outDir.
 */
export async function buildPack({ openjlptDir, overlapsFile, correctionsFile, jaGrammarDir, outDir, pin, check = false }) {
	const lessons = [];
	const ids = new Set();
	const perLevel = {};
	const overlaps = parseOverlaps(await readFile(overlapsFile, 'utf8'));
	const raw = [];
	for (const lv of LEVELS) {
		const rel = `data/json/grammar/${lv.id}.json`;
		const buf = await readFile(join(openjlptDir, ...rel.split('/')));
		const want = pin.files?.[rel];
		if (sha256(buf) !== want) fail(`${rel}: SHA-256 ${sha256(buf)} is not the pin's ${want} (update scripts/openjlpt-grammar/pin.json deliberately)`);
		let points;
		try {
			points = JSON.parse(buf.toString('utf8'));
		} catch (err) {
			fail(`${rel}: not valid JSON: ${err.message}`);
		}
		if (!Array.isArray(points)) fail(`${rel}: want a list of points`);
		perLevel[lv.id] = points.length;
		for (const p of points) {
			if (p?.level !== lv.level) fail(`${lv.id}.json: point ${JSON.stringify(p?.id)} says level ${JSON.stringify(p?.level)}`);
			if (ids.has(p.id)) fail(`point ${p.id} is listed twice`);
			ids.add(p.id);
			raw.push(p);
		}
	}
	const jaLessons = new Set(JSON.parse(await readFile(join(jaGrammarDir, 'lessons.json'), 'utf8')).lessons.map((l) => l.id));
	for (const [id, targets] of overlaps) {
		if (!ids.has(id)) fail(`overlaps.tsv: ${id} is not an OpenJLPT point`);
		for (const t of targets) if (!jaLessons.has(t)) fail(`overlaps.tsv: ${id}: ${t} is not a ja-grammar lesson`);
	}
	for (const p of raw) lessons.push(toLesson(p, overlaps.get(p.id)));
	const examples = new Map(lessons.flatMap((l) => l.examples.map((e) => [e.id, e])));
	const corrections = parseCorrections(await readFile(correctionsFile, 'utf8'));
	for (const c of corrections) {
		const e = examples.get(c.example);
		if (!e) fail(`corrections.json: ${c.example} is not an example of the pack`);
		if (e[c.field] !== c.from) fail(`corrections.json: ${c.example} ${c.field} no longer reads ${JSON.stringify(c.from)} (OpenJLPT changed it)`);
		e[c.field] = c.to;
	}

	const files = {
		'lessons.json': json({
			levels: LEVELS.map((lv) => ({ id: lv.id, name: lv.name, schemeLevels: [{ scheme: 'jlpt-kanji', level: lv.level }] })),
			lessons
		}),
		'manifest.json': json(manifestFor(pin)),
		'COVERAGE.md': renderCoverage(lessons, pin)
	};
	if (check) {
		for (const [name, content] of Object.entries(files)) {
			let have = '';
			try {
				have = await readFile(join(outDir, name), 'utf8');
			} catch {
				// missing counts as stale
			}
			if (have !== content) fail(`${name} is stale: run node scripts/build-openjlpt-grammar.mjs --openjlpt <dir>`);
		}
	} else {
		await mkdir(outDir, { recursive: true });
		for (const [name, content] of Object.entries(files)) await writeFile(join(outDir, name), content);
	}
	const focus = lessons.reduce((n, l) => n + l.examples.filter((e) => e.focus !== '').length, 0);
	return { lessons: lessons.length, perLevel, overlaps: overlaps.size, focus, corrections: corrections.length };
}

async function main(argv) {
	const args = [...argv];
	const flag = (name) => {
		const i = args.indexOf(name);
		if (i < 0) return '';
		const value = args[i + 1] ?? '';
		if (!value || value.startsWith('--')) fail(`${name} needs a value`);
		args.splice(i, 2);
		return value;
	};
	const openjlpt = flag('--openjlpt');
	const overlaps = flag('--overlaps');
	const ja = flag('--ja-grammar');
	const out = flag('--out');
	const check = args.includes('--check');
	if (!openjlpt || args.some((a) => a !== '--check')) {
		fail('usage: node scripts/build-openjlpt-grammar.mjs --openjlpt <dir> [--check] [--overlaps <file>] [--ja-grammar <dir>] [--out <dir>]');
	}
	const root = fileURLToPath(new URL('..', import.meta.url));
	const pin = JSON.parse(await readFile(join(root, 'scripts', 'openjlpt-grammar', 'pin.json'), 'utf8'));
	const outDir = out ? resolve(out) : join(root, 'plugins', 'data', PACK_ID);
	const result = await buildPack({
		openjlptDir: resolve(openjlpt),
		overlapsFile: overlaps ? resolve(overlaps) : join(root, 'scripts', 'openjlpt-grammar', 'overlaps.tsv'),
		correctionsFile: join(root, 'scripts', 'openjlpt-grammar', 'corrections.json'),
		jaGrammarDir: ja ? resolve(ja) : join(root, 'plugins', 'data', TARGET_PACK),
		outDir,
		pin,
		check
	});
	const levels = Object.entries(result.perLevel).map(([k, v]) => `${k} ${v}`).join(', ');
	console.log(`${result.lessons} points (${levels}), ${result.overlaps} linked to ja-grammar, ${result.focus} examples with a highlighted pattern, ${result.corrections} corrections`);
	console.log(check ? `${outDir} is current` : `wrote ${outDir}`);
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
	main(process.argv.slice(2)).catch((err) => {
		console.error(err instanceof OpenJlptError ? `build-openjlpt-grammar: ${err.message}` : err);
		process.exit(1);
	});
}
