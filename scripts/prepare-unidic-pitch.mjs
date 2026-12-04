#!/usr/bin/env node
// Build the pitch.tsv.gz of the bundled pitch-accent pack unidic-pitch (#182)
// from UniDic 2.1.2's compiled MeCab dictionary (sys.dic, as packaged in the
// unidic-lite 1.0.8 sdist; BSD 3-clause, (c) The UniDic Consortium).
//
//   node scripts/prepare-unidic-pitch.mjs <sys.dic> <out/pitch.tsv.gz>
//
// Called by scripts/fetch-unidic-pitch.sh, which downloads and pins the
// sdist. The rows follow docs/contracts/pitch/ (format pitch-tsv): term,
// reading (hiragana), accents (UniDic's aType, the accent nucleus; several
// values comma-separated, the usual first).
//
// What is taken (plan Ruling 3): every token whose feature row has the 26
// UniDic 2.1.2 fields (dicrc: f[5] cForm, f[8] orth, f[10] orthBase,
// f[18] kanaBase, f[23] aType), is a base form (cForm "*" or 終止形-一般, and
// orth = orthBase), is not a symbol, blank or proper noun, and has an aType.
// The term is orthBase, the reading kanaBase in hiragana. One (term,
// reading) seen with several aTypes (different parts of speech) keeps their
// values joined in first-seen order. Rows whose reading is not kana or
// whose accent is past the last mora are dropped. Output is sorted by
// reading, then term (code unit order), gzipped with no timestamp, so the
// same sys.dic gives the same bytes.
import { readFileSync, writeFileSync } from 'node:fs';
import { gzipSync } from 'node:zlib';
import { pathToFileURL } from 'node:url';

/** csv splits one MeCab feature string (double-quoted fields may hold commas). */
export function csv(s) {
	const out = [];
	let cur = '';
	let quoted = false;
	for (let i = 0; i < s.length; i++) {
		const c = s[i];
		if (quoted) {
			if (c === '"') {
				if (s[i + 1] === '"') {
					cur += '"';
					i++;
				} else quoted = false;
			} else cur += c;
		} else if (c === '"') quoted = true;
		else if (c === ',') {
			out.push(cur);
			cur = '';
		} else cur += c;
	}
	out.push(cur);
	return out;
}

/** features yields every token's feature string of a MeCab sys.dic buffer. */
export function* features(buf) {
	if (buf.length < 72) throw new Error('sys.dic: too short');
	const dsize = buf.readUInt32LE(24);
	const tsize = buf.readUInt32LE(28);
	const fsize = buf.readUInt32LE(32);
	if (72 + dsize + tsize + fsize !== buf.length || tsize % 16 !== 0) throw new Error('sys.dic: sizes do not add up');
	const tOff = 72 + dsize;
	const fOff = tOff + tsize;
	const dec = new TextDecoder('utf-8', { fatal: true });
	for (let i = 0; i < tsize / 16; i++) {
		const start = fOff + buf.readUInt32LE(tOff + i * 16 + 8);
		let end = start;
		while (end < buf.length && buf[end] !== 0) end++;
		yield dec.decode(buf.subarray(start, end));
	}
}

const isKana = (c) => (c >= 0x3041 && c <= 0x3096) || (c >= 0x30a1 && c <= 0x30fa) || c === 0x30fc;
const joins = new Set([...'ぁぃぅぇぉゃゅょゎァィゥェォャュョヮ']);

/** morae counts a kana reading's morae (docs/contracts/pitch/morae.json); -1 when not kana. */
export function morae(reading) {
	if (reading === '') return -1;
	let n = 0;
	let first = true;
	for (const ch of reading) {
		if (!isKana(ch.codePointAt(0))) return -1;
		if (!(joins.has(ch) && !first)) n++;
		first = false;
	}
	return n;
}

/** hiragana turns katakana U+30A1-U+30F6 into hiragana (the reading key). */
export const hiragana = (s) => s.replace(/[ァ-ヶ]/g, (c) => String.fromCharCode(c.charCodeAt(0) - 0x60));

const skipPos1 = new Set(['補助記号', '記号', '空白']);

/** rows applies the selection above to feature strings: [term, reading, accents][] sorted, and counts. */
export function rows(featureStrings) {
	const byKey = new Map();
	const stats = { tokens: 0, taken: 0, dropped: 0 };
	for (const s of featureStrings) {
		stats.tokens++;
		const f = csv(s);
		if (f.length < 26) continue;
		const [pos1, pos2, , , , cForm, , , orth, , orthBase] = f;
		const kanaBase = f[18];
		const aType = f[23];
		if (skipPos1.has(pos1) || pos2 === '固有名詞') continue;
		if (!(cForm === '*' || cForm.startsWith('終止形-一般')) || orth !== orthBase) continue;
		if (aType === '*' || aType === '') continue;
		if (orthBase === '' || /[\t\n\r]/.test(orthBase)) continue;
		const reading = hiragana(kanaBase);
		const n = morae(reading);
		const values = aType.split(',');
		if (n < 1 || !values.every((v) => /^(0|[1-9][0-9]?)$/.test(v) && Number(v) <= n)) {
			stats.dropped++;
			continue;
		}
		stats.taken++;
		const key = orthBase + '\t' + reading;
		const list = byKey.get(key) ?? [];
		for (const v of values) if (!list.includes(v)) list.push(v);
		byKey.set(key, list.slice(0, 16));
	}
	const out = [...byKey].map(([k, list]) => [...k.split('\t'), list.join(',')]);
	out.sort((a, b) => (a[1] < b[1] ? -1 : a[1] > b[1] ? 1 : a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0));
	return { rows: out, stats };
}

/** tsv writes the pitch.tsv text with its header comment. */
export function tsv(list) {
	const head = '# term\treading\taccents — UniDic 2.1.2 aType (BSD 3-clause, © The UniDic Consortium); see ATTRIBUTION.md\n';
	return head + list.map((r) => r.join('\t') + '\n').join('');
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
	const [src, out] = process.argv.slice(2);
	if (!src || !out) {
		console.error('usage: prepare-unidic-pitch.mjs <sys.dic> <out/pitch.tsv.gz>');
		process.exit(2);
	}
	const { rows: list, stats } = rows(features(readFileSync(src)));
	writeFileSync(out, gzipSync(Buffer.from(tsv(list), 'utf8'), { level: 9 }));
	console.log(`unidic-pitch: ${list.length} rows from ${stats.taken} base-form tokens (${stats.tokens} tokens, ${stats.dropped} dropped)`);
}
