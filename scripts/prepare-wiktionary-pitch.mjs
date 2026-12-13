#!/usr/bin/env node
// Build the pitch.tsv.gz of the Japanese pitch-accent pack wiktionary-pitch (#451) from Wikimedia's dump of English
// Wiktionary (pages-articles, MediaWiki XML export; Wiktionary's text is CC BY-SA 4.0 and GFDL, the pack uses
// CC BY-SA 4.0).
//
//   bzip2 -dc enwiktionary-<YYYYMMDD>-pages-articles.xml.bz2 | node scripts/prepare-wiktionary-pitch.mjs - <dump-date> <out/pitch.tsv.gz>
//
// The input is a file, or stdin when the path is `-`. It is read as a stream, one page at a time (the decompressed
// dump is about 10 GB). Called by scripts/fetch-wiktionary-pitch.sh, which checks the dump against its pin
// (scripts/wiktionary-pitch.pin.json). The rows follow docs/contracts/pitch/ (format pitch-tsv): term, reading,
// accents (downstep numbers, comma-separated, first seen first).
//
// What is taken (plan docs/superpowers/plans/2026-12-06-451-wiktionary-pitch.md, Amendment 2026-12-13): the Tokyo
// accents the ja-pron templates of each page's ==Japanese== section state, read as Wiktionary's Module:ja-pron reads
// them. Pages of namespace 0 only, no redirects; the term is the page title. Readings are the positional params (no
// <resp:…> respelling, no dots or spaces), or the title when there is none. Accent N (acc/accent, acc2/accent2, …)
// belongs to reading N, or to the last reading when there are fewer. An accent with a place (accN_loc) whose display
// text is not Tokyo, Tōkyō, Tokyo dialect, Tōkyō dialect or 東京 is dropped; h is 0, a is 1, o is the number of morae, digits are the downstep; compound or phrase accents
// (kana, +, >>, spaces, p) and anything else are dropped and counted by reason. One (term, reading) keeps its
// downsteps in first-seen order (exact repeats dropped, at most 16). Output is sorted by reading, then term (code
// unit order), gzipped with no timestamp, so the same dump gives the same bytes.
import { createReadStream, writeFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import { gzipSync } from 'node:zlib';
import { morae } from './prepare-unidic-pitch.mjs';

const ENTITIES = { lt: '<', gt: '>', amp: '&', quot: '"', apos: "'" };

/** decodeEntities decodes XML's named entities and numeric character references; anything else stays. */
export function decodeEntities(s) {
	if (!s.includes('&')) return s;
	return s.replace(/&(lt|gt|amp|quot|apos|#[0-9]+|#x[0-9a-fA-F]+);/g, (all, e) => {
		if (e[0] !== '#') return ENTITIES[e];
		const n = e[1] === 'x' ? parseInt(e.slice(2), 16) : parseInt(e.slice(1), 10);
		return n <= 0x10ffff ? String.fromCodePoint(n) : all;
	});
}

// The level-2 heading, spaces and HTML comments allowed after it.
const JAPANESE = /^==[ \t]*Japanese[ \t]*==[ \t]*(?:<!--[\s\S]*?-->[ \t]*)*$/m;
const LEVEL2 = /^==[^=]/m;

/** japaneseSection returns the text of the level-2 ==Japanese== section (after its heading), or null. */
export function japaneseSection(text) {
	const m = JAPANESE.exec(text);
	if (!m) return null;
	const rest = text.slice(m.index + m[0].length).replace(/^\r?\n/, '');
	const end = LEVEL2.exec(rest);
	return end ? rest.slice(0, end.index) : rest;
}

/** closing returns the index of the `}}` that closes the `{{` at i, or -1. */
function closing(s, i) {
	let depth = 0;
	while (i < s.length) {
		if (s.startsWith('{{', i)) {
			depth++;
			i += 2;
		} else if (s.startsWith('}}', i)) {
			depth--;
			if (depth === 0) return i;
			i += 2;
		} else i++;
	}
	return -1;
}

/** templates returns the inside (between the outer braces) of every {{name …}} in text; an unclosed one ends the search. */
export function templates(text, name) {
	const out = [];
	const re = new RegExp('\\{\\{\\s*' + name.replace(/[.*+?^${}()|[\]\\-]/g, '\\$&') + '\\s*(?=[|}])', 'g');
	let m;
	while ((m = re.exec(text))) {
		const end = closing(text, m.index);
		if (end === -1) break;
		out.push(text.slice(m.index + 2, end));
		re.lastIndex = end + 2;
	}
	return out;
}

const REF_OPEN = /<ref(?=[\s>/])/iy;
const REF_CLOSE = /<\/ref\s*>/gi;

/** topLevel returns the positions in s of the characters of chars outside {{ }}, [[ ]] and <ref>…</ref>. */
function topLevel(s, chars) {
	const at = [];
	let curly = 0;
	let square = 0;
	for (let i = 0; i < s.length; ) {
		if (s.startsWith('{{', i)) {
			curly++;
			i += 2;
		} else if (curly > 0 && s.startsWith('}}', i)) {
			curly--;
			i += 2;
		} else if (s.startsWith('[[', i)) {
			square++;
			i += 2;
		} else if (square > 0 && s.startsWith(']]', i)) {
			square--;
			i += 2;
		} else if (s[i] === '<' && ((REF_OPEN.lastIndex = i), REF_OPEN.test(s))) {
			const gt = s.indexOf('>', i);
			if (gt === -1) break;
			if (s[gt - 1] === '/') {
				i = gt + 1;
				continue;
			}
			REF_CLOSE.lastIndex = gt;
			const close = REF_CLOSE.exec(s);
			i = close ? close.index + close[0].length : s.length;
		} else {
			if (curly === 0 && square === 0 && chars.includes(s[i])) at.push(i);
			i++;
		}
	}
	return at;
}

/** splitParams splits a template's inside on its top-level `|`: the name first, then each param as written. */
export function splitParams(inner) {
	const out = [];
	let from = 0;
	for (const i of topLevel(inner, '|')) {
		out.push(inner.slice(from, i));
		from = i + 1;
	}
	out.push(inner.slice(from));
	return out;
}

/**
 * args sorts split params into positional ones (numbered from 1, an explicit `2=` included) and named ones, all
 * trimmed; a param is named when it has a top-level `=`.
 */
export function args(parts) {
	const positional = {};
	const named = {};
	let n = 0;
	for (const p of parts.slice(1)) {
		const eq = topLevel(p, '=')[0];
		if (eq === undefined) {
			positional[++n] = p.trim();
			continue;
		}
		const key = p.slice(0, eq).trim();
		const value = p.slice(eq + 1).trim();
		if (/^[1-9][0-9]*$/.test(key)) positional[key] = value;
		else named[key] = value;
	}
	return { positional, named };
}

const joins = new Set([...'ぁぃぅぇぉゃゅょゎァィゥェォャュョヮ']);
// The places that mean the Tokyo accent, compared with a place's display text (lower case).
const TOKYO = new Set(['tokyo', 'tōkyō', 'tokyo dialect', 'tōkyō dialect', '東京']);

/**
 * placeName reduces an accN_loc value to the text a reader sees: {{w|X|Y}} and [[X|Y]] (also [[w:X|Y]]) give Y, or
 * X without Y; other templates, tags and bold or italic quotes are removed; spaces are collapsed and trimmed.
 */
export function placeName(loc) {
	return loc
		.replace(/\{\{\s*w\s*\|([^|{}]*)(?:\|([^|{}]*))?[^{}]*\}\}/g, (_, x, y) => y ?? x)
		.replace(/\[\[([^|\]]*)(?:\|([^\]]*))?\]\]/g, (_, x, y) => y ?? x)
		.replace(/\{\{[^{}]*\}\}/g, '')
		.replace(/<[^>]*>/g, '')
		.replace(/'{2,}/g, '')
		.replace(/\s+/g, ' ')
		.trim();
}
const ACCENT = /^(acc|accent)([0-9]*)(_loc)?$/;

/** reading turns a ja-pron reading into plain kana: no <resp:…> respelling, no dots, no ASCII spaces. */
const reading = (r) => r.replace(/<resp:[^>]*>/g, '').replace(/[. ]/g, '');

/**
 * accents applies Module:ja-pron's rules to one template's args: for each non-empty accent value, in accent order,
 * {reading, downstep} or {drop: reason} (not-tokyo, complex, bad-value, not-kana, past-end).
 */
export function accents({ positional, named }, title) {
	const readings = Object.keys(positional)
		.map(Number)
		.sort((a, b) => a - b)
		.map((k) => positional[k])
		.filter((r) => r !== '')
		.map(reading);
	if (readings.length === 0) readings.push(reading(title));
	const byN = new Map();
	for (const [key, value] of Object.entries(named)) {
		const m = ACCENT.exec(key);
		if (!m) continue;
		const n = m[2] === '' ? 1 : Number(m[2]);
		if (n < 1) continue;
		const slot = byN.get(n) ?? {};
		const field = m[3] ? 'loc' : 'value';
		// acc wins over accent when both are set.
		if (m[1] === 'acc' || slot[field] === undefined || slot[field] === '') slot[field] = value;
		byN.set(n, slot);
	}
	const out = [];
	for (const n of [...byN.keys()].sort((a, b) => a - b)) {
		const { value = '', loc = '' } = byN.get(n);
		if (value === '') continue;
		if (loc !== '' && !TOKYO.has(placeName(loc).toLowerCase())) {
			out.push({ drop: 'not-tokyo' });
			continue;
		}
		let kind;
		if (/^[0-9]+$/.test(value) || value === 'h' || value === 'a' || value === 'o') kind = 'ok';
		else if (/[ぁ-ゖァ-ヺー+\s]|>>|p/.test(value)) kind = 'complex';
		else kind = 'bad-value';
		if (kind !== 'ok') {
			out.push({ drop: kind });
			continue;
		}
		const r = readings[Math.min(n, readings.length) - 1];
		const count = morae(r);
		if (count < 1 || joins.has(r[0])) {
			out.push({ drop: 'not-kana' });
			continue;
		}
		const downstep = value === 'h' ? 0 : value === 'a' ? 1 : value === 'o' ? count : Number(value);
		if (downstep > count) {
			out.push({ drop: 'past-end' });
			continue;
		}
		out.push({ reading: r, downstep });
	}
	return out;
}

const badTerm = (t) => t === '' || Buffer.byteLength(t, 'utf8') > 200 || /[\u0000-\u001f\u007f]/.test(t);
const COMMENT = /<!--[\s\S]*?(?:-->|$)/g;

/**
 * collector applies the selection one page at a time (add: {title, ns, redirect, text}, text still XML-escaped as in
 * the dump); finish returns the sorted rows and the counts.
 */
export function collector() {
	const byKey = new Map();
	const stats = { pages: 0, japanese: 0, templates: 0, values: 0, taken: 0, dropped: { 'not-tokyo': 0, 'not-kana': 0, complex: 0, 'bad-value': 0, 'past-end': 0, term: 0 }, rows: 0 };
	function add(page) {
		stats.pages++;
		// A cheap test first; japaneseSection matches the heading on the decoded text without comments.
		if (page.ns !== 0 || page.redirect || !page.text.includes('Japanese')) return;
		const section = japaneseSection(decodeEntities(page.text).replace(COMMENT, ''));
		if (section === null) return;
		stats.japanese++;
		const term = page.title;
		for (const inner of templates(section, 'ja-pron')) {
			stats.templates++;
			for (const a of accents(args(splitParams(inner)), term)) {
				stats.values++;
				if (a.drop) {
					stats.dropped[a.drop]++;
					continue;
				}
				if (badTerm(term)) {
					stats.dropped.term++;
					continue;
				}
				stats.taken++;
				const key = term + '\t' + a.reading;
				const list = byKey.get(key) ?? [];
				const v = String(a.downstep);
				if (!list.includes(v) && list.length < 16) list.push(v);
				byKey.set(key, list);
			}
		}
	}
	function finish() {
		const out = [...byKey].map(([k, list]) => [...k.split('\t'), list.join(',')]);
		out.sort((a, b) => (a[1] < b[1] ? -1 : a[1] > b[1] ? 1 : a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0));
		stats.rows = out.length;
		return { rows: out, stats };
	}
	return { add, finish };
}

/** rows applies the selection to pages: [term, reading, accents][] sorted, and counts. */
export function rows(pages) {
	const c = collector();
	for (const p of pages) c.add(p);
	return c.finish();
}

/** page reads one <page>…</page> element: the title decoded, the text as written (XML-escaped). */
function page(xml) {
	const title = /<title>([^<]*)<\/title>/.exec(xml);
	const ns = /<ns>\s*(-?[0-9]+)\s*<\/ns>/.exec(xml);
	const text = /<text\b[^>]*?>([\s\S]*?)<\/text>/.exec(xml);
	return { title: decodeEntities(title ? title[1] : ''), ns: ns ? Number(ns[1]) : -1, redirect: /<redirect\b/.test(xml), text: text ? text[1] : '' };
}

/**
 * readPages yields the pages of a MediaWiki XML export, given as an async iterable of string chunks (a stream with
 * an encoding set), holding at most one page and one chunk in memory.
 */
export async function* readPages(chunks) {
	let buf = '';
	let from = 0;
	for await (const chunk of chunks) {
		buf += chunk;
		for (;;) {
			const end = buf.indexOf('</page>', from);
			if (end === -1) break;
			const start = buf.lastIndexOf('<page>', end);
			if (start === -1) throw new Error('a </page> with no <page>');
			const xml = buf.slice(start, end);
			buf = buf.slice(end + 7);
			from = 0;
			yield page(xml);
		}
		const open = buf.indexOf('<page>');
		if (open > 0) buf = buf.slice(open);
		else if (open === -1 && buf.length > 6) buf = buf.slice(-6);
		from = Math.max(0, buf.length - 7);
	}
	if (buf.includes('<page>')) throw new Error('the input ends inside a page: no </page>');
}

/** tsv writes the pitch.tsv text with its header comment. */
export function tsv(list, dumpDate) {
	if (!/^\d{4}-\d{2}-\d{2}$/.test(dumpDate ?? '')) throw new Error(`dump date ${JSON.stringify(dumpDate)} is not YYYY-MM-DD`);
	const head = `# term\treading\taccents — Wiktionary contributors, CC BY-SA 4.0; Wikimedia dump of ${dumpDate}; see ATTRIBUTION.md\n`;
	return head + list.map((r) => r.join('\t') + '\n').join('');
}

/** summary is the line the command prints. */
export function summary(stats) {
	const d = Object.entries(stats.dropped).map(([k, v]) => `${k} ${v}`).join(', ');
	return `wiktionary-pitch: ${stats.rows} rows from ${stats.taken} accents (${stats.values} accent values in ${stats.templates} ja-pron templates of ${stats.japanese} Japanese pages, ${stats.pages} pages read; dropped: ${d})`;
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
	const [src, date, out] = process.argv.slice(2);
	if (!src || !date || !out) {
		console.error('usage: prepare-wiktionary-pitch.mjs <pages-articles.xml | -> <dump-date YYYY-MM-DD> <out/pitch.tsv.gz>');
		process.exit(2);
	}
	tsv([], date);
	const input = src === '-' ? process.stdin.setEncoding('utf8') : createReadStream(src, { encoding: 'utf8', highWaterMark: 1 << 20 });
	const c = collector();
	for await (const p of readPages(input)) c.add(p);
	const { rows: list, stats } = c.finish();
	if (list.length === 0) {
		console.error('wiktionary-pitch: no accents found; check the dump (' + summary(stats) + ')');
		process.exit(1);
	}
	writeFileSync(out, gzipSync(Buffer.from(tsv(list, date), 'utf8'), { level: 9 }));
	console.log(summary(stats));
}
