// Generates the handwriting lookup fixtures of contract 69 (#70) in docs/contracts/handwriting/:
//
//   shapes.json  stroke-data medians -> the shape string of a character (the encoding of GET /api/stroke-shapes);
//                Go (strokes) and web (lib/handwriting/shapes.test.ts) encode every case and compare.
//   match.json   the matcher's constants, the shapes of a set of real characters (look-alikes among them) and drawn
//                cases: stroke order reversed or shuffled, strokes backwards, a hand's noise, two strokes joined.
//
// Run: node scripts/make-handwriting-fixtures.mjs (from apps/web, after npm ci). The stroke data is Hanzi Writer's
// (hanzi-writer-data, derived from Make Me a Hanzi, Arphic Public License), as in the writing fixtures. Deterministic.
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { handChar, mulberry32, unitMedians } from './handwriting-ink-model.mjs';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');
const out = join(web, '..', '..', 'docs', 'contracts', 'handwriting');
const data = (ch) => JSON.parse(readFileSync(join(web, 'node_modules', 'hanzi-writer-data', `${ch}.json`), 'utf8'));

// --- The shape encoding (the reference the Go and TypeScript encoders are checked against) ---------------------------

export const POINTS = 6;
export const ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_';
const STEPS = ALPHABET.length - 1;

function resample(ps, n) {
	const d = (a, b) => Math.sqrt((a.x - b.x) * (a.x - b.x) + (a.y - b.y) * (a.y - b.y));
	let total = 0;
	for (let i = 1; i < ps.length; i++) total += d(ps[i - 1], ps[i]);
	if (ps.length === 1 || total === 0) return Array.from({ length: n }, () => ({ ...ps[0] }));
	const step = total / (n - 1);
	const res = [{ ...ps[0] }];
	let seg = 1;
	let at = 0;
	for (let k = 1; k < n - 1; k++) {
		const target = k * step;
		while (seg < ps.length - 1 && at + d(ps[seg - 1], ps[seg]) < target) {
			at += d(ps[seg - 1], ps[seg]);
			seg++;
		}
		const a = ps[seg - 1];
		const b = ps[seg];
		const l = d(a, b);
		const t = l === 0 ? 0 : Math.min(1, Math.max(0, (target - at) / l));
		res.push({ x: a.x + (b.x - a.x) * t, y: a.y + (b.y - a.y) * t });
	}
	res.push({ ...ps[ps.length - 1] });
	return res;
}

const quant = (v) => ALPHABET[Math.floor(Math.min(1, Math.max(0, v)) * STEPS + 0.5)];

/** encodeShape: the medians of one character (1024 box, y up) as its shape string. */
export function encodeShape(medians) {
	return medians
		.map((m) =>
			resample(
				m.map(([x, y]) => ({ x: x / 1024, y: (900 - y) / 1024 })),
				POINTS
			)
				.map((p) => quant(p.x) + quant(p.y))
				.join('')
		)
		.join('');
}

// --- shapes.json ----------------------------------------------------------------------------------------------------

const shapeCases = [];
for (const ch of ['一', '十', '口', '好', '永']) {
	const medians = data(ch).medians;
	shapeCases.push({ name: `${ch}: Hanzi Writer medians`, char: ch, medians, shape: encodeShape(medians) });
}
for (const [name, medians] of [
	['a stroke of one point is six copies of it', [[[512, 388]]]],
	['a stroke of zero length (the same point twice) is six copies of it', [[[100, 800], [100, 800]]]],
	['points outside the box are clamped after resampling', [[[-200, 1000], [1300, -300]]]],
	['a straight stroke: evenly spaced along its length', [[[0, 900], [1024, 900]], [[512, 900], [512, 600], [512, -124]]]],
	['uneven segments: arc length, not vertex count', [[[0, 0], [10, 0], [20, 0], [1000, 0]]]]
]) {
	shapeCases.push({ name, char: '', medians, shape: encodeShape(medians) });
}

const shapesDoc =
	'Contract 69 (#70): the shape string of a character in GET /api/stroke-shapes. Per stroke, in stroke order: the median in the unit box (x/1024, (900-y)/1024), resampled by arc length to `points` points (first and last kept), each coordinate clamped to 0..1, quantised to floor(v*63+0.5) and written as alphabet[q], x then y. A stroke is 2*points characters; a character is its strokes concatenated. Go: server/internal/strokes/shapes_test.go; web: apps/web/src/lib/handwriting/shapes.test.ts. Made by apps/web/scripts/make-handwriting-fixtures.mjs from Hanzi Writer data (Arphic Public License).';
writeFileSync(
	join(out, 'shapes.json'),
	`{"rule":"handwriting/shapes","doc":${JSON.stringify(shapesDoc)},\n"points":${POINTS},"alphabet":${JSON.stringify(ALPHABET)},\n"cases":[\n${shapeCases.map((c) => JSON.stringify(c)).join(',\n')}\n]}\n`
);

// --- route.json -----------------------------------------------------------------------------------------------------

// Two packs registered in this order: a shared Chinese-and-Japanese one and one made for Japanese alone. Synthetic
// medians, so the chosen pack shows in the shape.
const line = (x0, y0, x1, y1) => [[[x0, y0], [x1, y1]]];
const routePacks = [
	{ id: 'shared-strokes', languages: ['zh', 'ja'], chars: { 一: line(100, 400, 900, 400), 人: [...line(500, 800, 150, 50), ...line(500, 500, 900, 50)], 口: line(200, 700, 200, 100) } },
	{ id: 'ja-strokes', languages: ['ja'], chars: { 一: line(80, 420, 940, 380), あ: line(300, 700, 700, 700) } }
];
const bodyFor = (language) => {
	const listing = routePacks.filter((p) => p.languages.includes(language));
	// The pack made for the language: fewest languages first, then registration order (strokes/README.md).
	const order = listing.map((p, i) => ({ p, i })).sort((a, b) => a.p.languages.length - b.p.languages.length || a.i - b.i);
	const chars = {};
	for (const { p } of order) for (const [ch, m] of Object.entries(p.chars)) if (!(ch in chars)) chars[ch] = encodeShape(m);
	const sorted = Object.fromEntries(Object.keys(chars).sort((a, b) => a.codePointAt(0) - b.codePointAt(0)).map((k) => [k, chars[k]]));
	return { language, format: 1, points: POINTS, count: Object.keys(sorted).length, chars: sorted };
};
const routeDoc =
	'Contract 69 (#70): GET /api/stroke-shapes?language= over the installed strokes packs `packs` (registered in this order; `chars` maps a character to its medians). The candidates of a language are the characters of the packs whose manifest lists it; a character several of them carry takes the shape of the pack with the fewest languages, then the one registered first (as GET /hanzi/ with ?lang=). `chars` is in code point order. A language no pack lists answers count 0. Go: server/internal/api/handlers_stroke_shapes_test.go; web: apps/web/src/lib/api/strokeShapes.test.ts (decodes every body).';
writeFileSync(
	join(out, 'route.json'),
	`${JSON.stringify({ rule: 'handwriting/route', doc: routeDoc, packs: routePacks, cases: ['zh', 'ja', 'ko'].map((language) => ({ language, body: bodyFor(language) })) }, null, '\t')}\n`
);

// --- match.json -----------------------------------------------------------------------------------------------------

export const PARAMS = {
	points: POINTS,
	minScale: 0.1,
	reversePenalty: 0.06,
	unmatched: 0.15,
	countWeight: 0.015,
	below: 2,
	above: 3,
	coarsePoints: [0, 3, 5],
	shortlist: 100,
	results: 20
};

// Look-alike groups and a few common characters, 1 to 12 strokes.
const CANDIDATES = [
	...'一二三十土士工干千于王玉主',
	...'日曰目白田由甲申',
	...'人入八大太犬天夫',
	...'木本末未术',
	...'己已巳',
	...'口中子了力刀',
	...'好你我永看'
];
const candidates = Object.fromEntries(CANDIDATES.map((ch) => [ch, encodeShape(data(ch).medians)]));

const SCALE = 10000;
const flat = (stroke) => stroke.flatMap((p) => [Math.round(p.x * SCALE), Math.round(p.y * SCALE)]);
// The clean medians placed on the pad: 80 % of it, a little off centre.
const placed = (medians) => medians.map((m) => m.map((p) => ({ x: 0.12 + p.x * 0.8, y: 0.06 + p.y * 0.8 })));

const cases = [];
const add = (name, ink, expect) => cases.push({ name, ink: ink.map(flat), expect });

for (const ch of ['十', '土', '士', '日', '目', '人', '入', '八', '未', '末', '己', '已', '好', '我', '看']) {
	const m = unitMedians(data(ch));
	add(`${ch}: clean, stroke order reversed`, placed(m).reverse(), { first: ch });
}
for (const ch of ['王', '田', '天', '永']) {
	const m = unitMedians(data(ch));
	add(`${ch}: clean, every stroke drawn backwards`, placed(m).map((s) => s.slice().reverse()), { first: ch });
}
let seed = 70;
for (const ch of ['二', '干', '千', '玉', '白', '由', '申', '大', '犬', '夫', '本', '术', '巳', '中', '子', '力', '你', '我']) {
	const m = unitMedians(data(ch));
	add(`${ch}: a hand, order shuffled (seed ${seed})`, handChar(m, mulberry32(seed)), { within: 3, char: ch });
	seed++;
}
for (const ch of ['口', '目', '好', '你']) {
	const m = unitMedians(data(ch));
	add(`${ch}: two strokes joined (seed ${seed})`, handChar(m, mulberry32(seed), { join: true, reverse: 0 }), { within: 5, char: ch });
	seed++;
}
{
	const m = unitMedians(data('看'));
	add('看: the first three strokes only: no candidate below 1 or above 6 strokes', placed(m).slice(0, 3), { strokes: [1, 6] });
	add('看: one stroke: candidates of 1 to 4 strokes', placed(m).slice(0, 1), { strokes: [1, 4] });
	add('a single tap is a dot stroke: candidates of 1 to 4 strokes', [[{ x: 0.5, y: 0.5 }]], { strokes: [1, 4] });
}
add('no ink: no results', [], { empty: true });

const matchDoc =
	'Contract 69 (#70): the handwriting matcher. `params` are its constants (README). `candidates`: character -> shape string (shapes.json encoding) of real Hanzi Writer data (Arphic Public License). Each case: `ink` is the drawing, one flat [x0,y0,x1,y1,...] array per stroke in the order drawn, integers = pad-unit value x `scale` (0..1 across the pad, y down). expect.first: the character ranks first; expect.within + char: the character is among the first `within`; expect.strokes [min,max]: every result has between min and max strokes; expect.empty: no results. Every case also checks: at most params.results results, cost ascending. Go: server/internal/strokes/shapes_test.go (the shapes decode); web: apps/web/src/lib/handwriting/recognise.test.ts. Made by apps/web/scripts/make-handwriting-fixtures.mjs.';
writeFileSync(
	join(out, 'match.json'),
	`{"rule":"handwriting/match","doc":${JSON.stringify(matchDoc)},\n"params":${JSON.stringify(PARAMS)},\n"scale":${SCALE},\n"candidates":${JSON.stringify(candidates)},\n"cases":[\n${cases.map((c) => JSON.stringify(c)).join(',\n')}\n]}\n`
);
console.log(`shapes.json: ${shapeCases.length} cases; match.json: ${Object.keys(candidates).length} candidates, ${cases.length} cases`);
