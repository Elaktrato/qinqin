// The pure parts of the example sentence review of the filed Tatoeba packs (Russian #720,
// scripts/ru-sentence-review.mjs; European Portuguese #744, scripts/pt-sentence-review.mjs): reading the review sample
// a packs run writes (review-<lang>.tsv), batching it, reading the agents' answers, deciding, and turning the
// decisions into lines of server/tools/tatoeba/skip-<lang>.tsv. The scope that leaves the sentence itself out is named
// by the language's code (ru, pt); the default is Russian.

/** The columns of review-ru.tsv before the translations (one column per pack, named by its meaning language). */
const SAMPLE_HEAD = ['rank', 'key', 'word', 'id', 'text'];

/** What a verdict's scope leaves out: the sentence everywhere (its language's code), one pack's translation, or the sentence under one word. */
export const scopes = (lang) => new Set([lang, 'en', 'de', 'word']);

/** The language names a skip line's reason starts with. */
const SENTENCE = { ru: 'the Russian sentence', pt: 'the Portuguese sentence' };
const VERDICTS = new Set(['keep', 'skip']);
export const MAX_REASON = 300;

/** parseSample: review-ru.tsv -> {packs: ['en', 'de'], items: [{n, rank, key, word, id, text, en, de}]}. */
export function parseSample(text) {
	const lines = text.split('\n').filter((l) => l !== '');
	if (lines.length === 0) throw new Error('the review sample is empty');
	const head = lines[0].split('\t');
	if (SAMPLE_HEAD.some((h, k) => head[k] !== h) || head.length <= SAMPLE_HEAD.length)
		throw new Error(`the review sample's header is ${JSON.stringify(head)}, want ${SAMPLE_HEAD.join(', ')} and one column a pack`);
	const packs = head.slice(SAMPLE_HEAD.length);
	const items = lines.slice(1).map((l, k) => {
		const f = l.split('\t');
		if (f.length !== head.length) throw new Error(`review sample line ${k + 2}: ${f.length} columns, want ${head.length}`);
		const it = { n: k + 1, rank: Number(f[0]), key: f[1], word: f[2], id: Number(f[3]), text: f[4] };
		if (!Number.isInteger(it.id) || it.id <= 0 || !it.key) throw new Error(`review sample line ${k + 2}: no sentence id or key`);
		packs.forEach((p, j) => (it[p] = f[SAMPLE_HEAD.length + j]));
		return it;
	});
	return { packs, items };
}

/** batches: items in groups of size, numbered from 1. */
export function batches(items, size) {
	const out = [];
	for (let i = 0; i < items.length; i += size) out.push({ n: out.length + 1, items: items.slice(i, i + size) });
	return out;
}

/**
 * itemLine: one item as the agents read it; a sentence with a held word (rank 0, the Portuguese heldWords: listed
 * under each of its words) says so.
 */
export function itemLine(it, packs) {
	const tr = packs.map((p) => `${p}: ${it[p] ? it[p] : '(not in this pack)'}`).join(' | ');
	const held =
		it.rank === 0 ? ', held: a word of this sentence has a meaning only Brazil uses; check that it is used in its European meaning' : '';
	return `${it.n} | word: ${it.word} (${it.key.split('|')[1] ?? ''})${held} | ${it.text} | ${tr}`;
}

/**
 * readVerdicts: an agent's answer text -> item number -> {v, s?, r?}. One JSON object a line; other lines are ignored.
 * A skip needs a scope (lang names the sentence's own) and a reason; a line that does not parse is left out (the item
 * is asked again).
 */
export function readVerdicts(text, lang = 'ru') {
	const valid = scopes(lang);
	const out = new Map();
	for (const line of String(text).split('\n')) {
		const t = line.trim().replace(/^```(json)?$/, '');
		if (!t.startsWith('{')) continue;
		let a;
		try {
			a = JSON.parse(t);
		} catch {
			continue;
		}
		if (!Number.isInteger(a?.n) || !VERDICTS.has(a.v)) continue;
		if (a.v === 'keep') {
			out.set(a.n, { v: 'keep' });
			continue;
		}
		const r = typeof a.r === 'string' ? a.r.trim().replace(/\s+/g, ' ').slice(0, MAX_REASON) : '';
		if (!valid.has(a.s) || !r) continue;
		out.set(a.n, { v: 'skip', s: a.s, r });
	}
	return out;
}

/** flagged: the items at least one teacher wants to skip (the adjudicator's work). */
export function flagged(items, a, b) {
	return items.filter((it) => a.get(it.n)?.v === 'skip' || b.get(it.n)?.v === 'skip');
}

/**
 * decide: both teachers keeping keeps; any skip goes to the adjudicator, whose answer decides; without the
 * answers needed the item is undecided.
 */
export function decide(a, b, c) {
	if (!a || !b) return { v: 'undecided' };
	if (a.v === 'keep' && b.v === 'keep') return { v: 'keep', by: 'both' };
	if (!c) return { v: 'undecided' };
	return { ...c, by: 'adjudicator' };
}

/** skipLine: a decided skip -> its skip-<lang>.tsv line (id, key or *, pack or *, reason). */
export function skipLine(it, d, lang = 'ru') {
	const key = d.s === 'word' ? it.key : '*';
	const pack = d.s === 'en' || d.s === 'de' ? d.s : '*';
	const what = { [lang]: SENTENCE[lang], en: 'the English translation', de: 'the German translation', word: `as an example of ${it.word}` }[d.s];
	return `${it.id}\t${key}\t${pack}\t${what}: ${d.r.replace(/\t/g, ' ')}`;
}

/** mergeSkip: the skip list text with the new lines added, a line already there (same id, key, pack) not repeated. */
export function mergeSkip(text, lines) {
	const have = new Set(
		text
			.split('\n')
			.filter((l) => l && !l.startsWith('#'))
			.map((l) => l.split('\t').slice(0, 3).join('\t'))
	);
	const add = [];
	for (const l of lines) {
		const k = l.split('\t').slice(0, 3).join('\t');
		if (have.has(k)) continue;
		have.add(k);
		add.push(l);
	}
	const base = text === '' || text.endsWith('\n') ? text : text + '\n';
	return { text: base + add.map((l) => l + '\n').join(''), added: add.length };
}
