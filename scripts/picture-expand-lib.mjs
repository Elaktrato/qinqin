// Picture candidates for words without a picture (pure parts): which OpenMoji and Mulberry pictures may show a
// beginner word of any study language, how two teachers and an adjudicator pick one, and the manual.tsv rows the
// picks become. The I/O is scripts/picture-expand.mjs.
import { normalizeGloss, normalizeLabel } from './picture-match.mjs';

/** At most this many candidates per word: the reviewer picks one or none. */
export const MAX_CANDIDATES = 6;
const MAX_REASON = 300;

const fold = (s) => String(s ?? '').normalize('NFKC').trim().toLowerCase();
const kana = (s) => s.replace(/[ァ-ヶ]/g, (c) => String.fromCharCode(c.charCodeAt(0) - 0x60));
const nativeKey = (lang, s) => (lang === 'ja' ? kana(fold(s)) : fold(s));

function add(map, key, value) {
	if (!key) return;
	const list = map.get(key) ?? [];
	if (!list.includes(value)) list.push(value);
	map.set(key, list);
}

/**
 * candidateIndex: concepts ({pack, id, label, tags, pos, native}) -> lookups by native name, native keyword, English
 * label and English tag. A concept is named `${pack}|${id}`.
 */
export function candidateIndex(concepts, lang) {
	const ix = { name: new Map(), keyword: new Map(), label: new Map(), tag: new Map(), byKey: new Map() };
	for (const c of concepts) {
		const key = `${c.pack}|${c.id}`;
		ix.byKey.set(key, c);
		const n = c.native?.[lang];
		if (n?.name) add(ix.name, nativeKey(lang, n.name), key);
		for (const k of n?.keywords ?? []) add(ix.keyword, nativeKey(lang, k), key);
		add(ix.label, normalizeLabel(c.label), key);
		for (const t of c.tags ?? []) add(ix.tag, normalizeLabel(t), key);
	}
	return ix;
}

/**
 * candidatesFor: the pictures that may show one word ({forms[], senses: [[gloss...]...]}), best evidence first: the
 * CLDR name in the word's language (100), a CLDR keyword (70), a gloss of the first two senses equal to the
 * picture's English name (first gloss 90, later 60), or to one of its English tags (40). A verb gloss ("to eat")
 * matches verb pictures only. OpenMoji ranks before Mulberry at equal evidence (one picture style where there is a
 * choice). At most MAX_CANDIDATES.
 */
export function candidatesFor(word, ix, lang) {
	const score = new Map();
	const why = new Map();
	const put = (key, s, w) => {
		if (s > (score.get(key) ?? 0)) (score.set(key, s), why.set(key, w));
	};
	for (const f of new Set(word.forms.map((x) => nativeKey(lang, x)))) {
		for (const k of ix.name.get(f) ?? []) put(k, 100, 'name');
		for (const k of ix.keyword.get(f) ?? []) put(k, 70, 'keyword');
	}
	word.senses.slice(0, 2).forEach((sense, n) => {
		sense.forEach((raw, j) => {
			const g = normalizeGloss(raw);
			if (!g) return;
			const fits = (k) => (ix.byKey.get(k).pos === 'verb') === g.verb;
			for (const k of (ix.label.get(g.text) ?? []).filter(fits)) put(k, n === 0 && j === 0 ? 90 : 60, 'gloss');
			for (const k of (ix.tag.get(g.text) ?? []).filter(fits)) put(k, 40, 'tag');
		});
	});
	return [...score.entries()]
		.sort((a, b) => b[1] - a[1] || (a[0].startsWith('openmoji|') ? 0 : 1) - (b[0].startsWith('openmoji|') ? 0 : 1) || a[0].localeCompare(b[0]))
		.slice(0, MAX_CANDIDATES)
		.map(([key, s]) => ({ key, score: s, basis: why.get(key) }));
}

/** readPicks: agent answer lines -> item number -> {v: 'pick', c} | {v: 'none'}, with an optional reason. */
export function readPicks(lines, counts = new Map()) {
	const out = new Map();
	for (const a of lines) {
		if (!Number.isInteger(a?.i)) continue;
		let verdict;
		if (a.v === 'none') verdict = { v: 'none' };
		else if (a.v === 'pick' && Number.isInteger(a.c) && a.c >= 1 && (!counts.has(a.i) || a.c <= counts.get(a.i))) verdict = { v: 'pick', c: a.c };
		else continue;
		if (typeof a.r === 'string' && a.r.trim()) verdict.r = a.r.trim().slice(0, MAX_REASON);
		out.set(a.i, verdict);
	}
	return out;
}

const same = (a, b) => a.v === b.v && (a.v !== 'pick' || a.c === b.c);

/** decidePick: two teachers who agree decide; otherwise the adjudicator (c) does; without answers it is undecided. */
export function decidePick(a, b, c) {
	if (!a || !b) return { v: 'undecided' };
	if (same(a, b)) return a.v === 'pick' ? { v: 'pick', c: a.c, by: 'both' } : { v: 'none', by: 'both' };
	if (!c) return { v: 'disputed' };
	return c.v === 'pick' ? { v: 'pick', c: c.c, by: 'adjudicator' } : { v: 'none', by: 'adjudicator' };
}

/**
 * pickRows: decided items -> the manual.tsv rows of each pack ({pack, language, target, sense, concept, note}).
 * Every row is for the whole word (sense 0): the newer languages' meanings come from packs that number their senses
 * differently (topics-lib.mjs senseRows), and a picture a teacher picked for the word's main meaning fits them all.
 */
export function pickRows(items) {
	const rows = [];
	for (const it of items) {
		const d = it.decision;
		if (d?.v !== 'pick') continue;
		const cand = it.candidates[d.c - 1];
		if (!cand) continue;
		const [pack, concept] = cand.key.split('|');
		// a Korean note names no headword: krdict's text stays out of the CC BY-SA 4.0 packs (LICENSING.md, "Korean data")
		const note = it.language === 'ko' ? `pictures review: ${cand.name}` : `pictures review: ${it.word} = ${cand.name}`;
		rows.push({ pack, language: it.language, target: it.target, sense: '0', concept, note });
	}
	return rows;
}
