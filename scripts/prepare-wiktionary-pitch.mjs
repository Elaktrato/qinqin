#!/usr/bin/env node
// Build the pitch.tsv.gz of the Japanese pitch-accent pack wiktionary-pitch (#451) from the kaikki.org Japanese
// extract of English Wiktionary (made by wiktextract; Wiktionary's text is CC BY-SA 4.0 and GFDL, the pack uses
// CC BY-SA 4.0).
//
//   node scripts/prepare-wiktionary-pitch.mjs <kaikki.org-dictionary-Japanese.jsonl> <extract-date> <out/pitch.tsv.gz>
//
// Called by scripts/fetch-wiktionary-pitch.sh, which checks the extract against its pin
// (server/tools/wiktionary/pin.json). The rows follow docs/contracts/pitch/ (format pitch-tsv): term, reading,
// accents (downstep numbers, comma-separated, first seen first).
//
// What is taken (plan docs/superpowers/plans/2026-12-06-451-wiktionary-pitch.md, Rulings 2-4): only the Tokyo
// accent Wiktionary's ja-pron template states. wiktextract keeps it as the kana of the line
// "(Tokyo) ねꜜこ [nékò] (Atamadaka – [1])", a sounds item {"other": "ねꜜこ"} (or "ipa" when the line also says
// IPA). A value of kana only with at most one downstep mark ꜜ (U+A71C) is an accent: the downstep is the number of
// morae before ꜜ, no ꜜ is heiban (0). A value with ꜜ that is not well formed is dropped and counted by reason;
// anything else (bracketed IPA, romaji) is no accent. The term is the entry's word, the reading the kana as written.
// One (term, reading) keeps its downsteps in first-seen order (exact repeats dropped, at most 16). Output is sorted
// by reading, then term (code unit order), gzipped with no timestamp, so the same extract gives the same bytes.
import { createReadStream, writeFileSync } from 'node:fs';
import { createInterface } from 'node:readline';
import { pathToFileURL } from 'node:url';
import { gzipSync } from 'node:zlib';
import { morae } from './prepare-unidic-pitch.mjs';

const MARK = 'ꜜ';
const joins = new Set([...'ぁぃぅぇぉゃゅょゎァィゥェォャュョヮ']);
const anyKana = /[ぁ-ゖァ-ヺー]/;

/**
 * accentOf reads one sounds value: {reading, downstep} for an accent, {drop: reason} for a malformed one
 * (marks, mark-first, mark-in-mora, not-kana), null for a value that is no accent.
 */
export function accentOf(value) {
	if (typeof value !== 'string') return null;
	const s = value.trim();
	if (!s.includes(MARK)) return morae(s) > 0 ? { reading: s, downstep: 0 } : null;
	const at = s.indexOf(MARK);
	if (s.indexOf(MARK, at + 1) !== -1) return { drop: 'marks' };
	const reading = s.slice(0, at) + s.slice(at + 1);
	if (morae(reading) < 1) return { drop: 'not-kana' };
	if (at === 0) return { drop: 'mark-first' };
	if (joins.has(s[at + 1])) return { drop: 'mark-in-mora' };
	return { reading, downstep: morae(s.slice(0, at)) };
}

const badTerm = (t) => t === '' || Buffer.byteLength(t, 'utf8') > 200 || /[\u0000-\u001f\u007f]/.test(t);

/** collector applies the selection one parsed entry at a time (add); finish returns the sorted rows and counts. */
export function collector() {
	const byKey = new Map();
	const stats = { lines: 0, japanese: 0, values: 0, taken: 0, dropped: { marks: 0, 'mark-first': 0, 'mark-in-mora': 0, 'not-kana': 0, term: 0 }, rows: 0 };
	function add(e) {
		stats.lines++;
		if (e === null || typeof e !== 'object' || e.lang_code !== 'ja' || typeof e.word !== 'string') return;
		stats.japanese++;
		if (!Array.isArray(e.sounds)) return;
		const term = e.word;
		for (const s of e.sounds) {
			if (s === null || typeof s !== 'object') continue;
			for (const field of ['other', 'ipa']) {
				const a = accentOf(s[field]);
				if (a === null) continue;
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

/** rows applies the selection to parsed extract entries: [term, reading, accents][] sorted, and counts. */
export function rows(entries) {
	const c = collector();
	for (const e of entries) c.add(e);
	return c.finish();
}

/**
 * readEntries yields the parsed lines of a JSONL extract (blank lines skipped); a line that is not JSON throws with
 * its number. lines replaces the file's lines (tests).
 */
export async function* readEntries(file, lines) {
	const src = lines ?? createInterface({ input: createReadStream(file, { encoding: 'utf8' }), crlfDelay: Infinity });
	let n = 0;
	for await (const line of src) {
		n++;
		if (line.trim() === '') continue;
		try {
			yield JSON.parse(line);
		} catch (err) {
			throw new Error(`${file}: line ${n} is not JSON (${err.message})`);
		}
	}
}

/** tsv writes the pitch.tsv text with its header comment. */
export function tsv(list, extractDate) {
	if (!/^\d{4}-\d{2}-\d{2}$/.test(extractDate ?? '')) throw new Error(`extract date ${JSON.stringify(extractDate)} is not YYYY-MM-DD`);
	const head = `# term\treading\taccents — Wiktionary contributors, CC BY-SA 4.0; kaikki.org extract of ${extractDate}; see ATTRIBUTION.md\n`;
	return head + list.map((r) => r.join('\t') + '\n').join('');
}

/** summary is the line the command prints. */
export function summary(stats) {
	const d = Object.entries(stats.dropped).map(([k, v]) => `${k} ${v}`).join(', ');
	return `wiktionary-pitch: ${stats.rows} rows from ${stats.taken} accents (${stats.values} accent values in ${stats.japanese} Japanese entries of ${stats.lines} lines; dropped: ${d})`;
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
	const [src, date, out] = process.argv.slice(2);
	if (!src || !date || !out) {
		console.error('usage: prepare-wiktionary-pitch.mjs <extract.jsonl> <extract-date YYYY-MM-DD> <out/pitch.tsv.gz>');
		process.exit(2);
	}
	const c = collector();
	for await (const e of readEntries(src)) c.add(e);
	const { rows: list, stats } = c.finish();
	const text = tsv(list, date);
	if (list.length === 0) {
		console.error('wiktionary-pitch: no accents found; check the extract (see the plan, Ruling 2)');
		process.exit(1);
	}
	writeFileSync(out, gzipSync(Buffer.from(text, 'utf8'), { level: 9 }));
	console.log(summary(stats));
}
