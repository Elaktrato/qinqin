// The Wiktionary pitch extraction (#451).
//   node --test scripts/prepare-wiktionary-pitch.test.mjs
//
// scripts/testdata/kaikki-Japanese-pitch.jsonl is a hand-made stand-in for the kaikki.org Japanese extract, in
// wiktextract's English-edition schema: the Tokyo accent of ja-pron as wiktextract keeps it, the kana of the line
// "(Tokyo) ねꜜこ [nékò] (Atamadaka – [1])" in a sounds item's `other` (or `ipa`). Written for the tests (CC BY 4.0,
// qinqin contributors), not copied from Wiktionary; the accents are those of common dictionaries, facts.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { gunzipSync } from 'node:zlib';
import { accentOf, readEntries, rows, tsv } from './prepare-wiktionary-pitch.mjs';

const script = fileURLToPath(new URL('./prepare-wiktionary-pitch.mjs', import.meta.url));
const fixture = fileURLToPath(new URL('./testdata/kaikki-Japanese-pitch.jsonl', import.meta.url));

test('accentOf reads the downstep from the position of ꜜ; plain kana is heiban', () => {
	assert.deepEqual(accentOf('ねꜜこ'), { reading: 'ねこ', downstep: 1 });
	assert.deepEqual(accentOf('はしꜜ'), { reading: 'はし', downstep: 2 });
	assert.deepEqual(accentOf('さくら'), { reading: 'さくら', downstep: 0 });
	assert.deepEqual(accentOf(' きょꜜう '), { reading: 'きょう', downstep: 1 }, 'きょ is one mora');
	assert.deepEqual(accentOf('コꜜーヒー'), { reading: 'コーヒー', downstep: 1 });
	assert.deepEqual(accentOf('おととꜜい'), { reading: 'おととい', downstep: 3 });
});

test('accentOf drops malformed accents by reason and ignores what is no accent', () => {
	assert.deepEqual(accentOf('はꜜしꜜ'), { drop: 'marks' });
	assert.deepEqual(accentOf('ꜜはし'), { drop: 'mark-first' });
	assert.deepEqual(accentOf('きꜜょう'), { drop: 'mark-in-mora' });
	assert.deepEqual(accentOf('き・ょうꜜ'), { drop: 'not-kana' });
	assert.deepEqual(accentOf('ꜜ'), { drop: 'not-kana' });
	for (const v of ['[nékò]', '/ne.ko/', '', 'neko', 'さく ら', 42, null, undefined]) assert.equal(accentOf(v), null, String(v));
});

test('the fixture gives the expected rows, merged, sorted, with counts', async () => {
	const { rows: list, stats } = rows(await Array.fromAsync(readEntries(fixture)));
	assert.deepEqual(list, [
		['雨', 'あめ', '1'],
		['一昨日', 'おととい', '3,0'],
		['川', 'かわ', '1'],
		['今日', 'きょう', '1'],
		['今日', 'こんにち', '0'],
		['桜', 'さくら', '0'],
		['猫', 'ねこ', '1'],
		['橋', 'はし', '2'],
		['箸', 'はし', '1'],
		['コーヒー', 'コーヒー', '1'],
		['テレビ', 'テレビ', '1']
	]);
	assert.deepEqual(stats, {
		lines: 18,
		japanese: 16,
		values: 19,
		taken: 14,
		dropped: { marks: 1, 'mark-first': 1, 'mark-in-mora': 1, 'not-kana': 1, term: 1 },
		rows: 11
	});
});

test('at most 16 accents per reading, in first-seen order', () => {
	const kana = 'あ'.repeat(21);
	const sounds = Array.from({ length: 20 }, (_, i) => ({ other: kana.slice(0, i + 1) + 'ꜜ' + kana.slice(i + 1) }));
	const { rows: list } = rows([{ word: '亜', lang_code: 'ja', sounds }]);
	assert.deepEqual(list, [['亜', kana, Array.from({ length: 16 }, (_, i) => String(i + 1)).join(',')]]);
});

test('a line that is not JSON is refused with its number', async () => {
	await assert.rejects(Array.fromAsync(readEntries(fixture, ['{"word": "x"}', '{oops'])), /line 2/);
});

test('tsv writes the header with the extract date and one row per line', () => {
	const text = tsv([['猫', 'ねこ', '1']], '2026-12-01');
	assert.equal(text, '# term\treading\taccents — Wiktionary contributors, CC BY-SA 4.0; kaikki.org extract of 2026-12-01; see ATTRIBUTION.md\n猫\tねこ\t1\n');
	assert.throws(() => tsv([], '2026-1-1'), /extract date/);
});

test('the command writes the same gzip bytes twice and prints the counts', () => {
	const dir = mkdtempSync(join(tmpdir(), 'wikt-pitch-'));
	try {
		const run = (out) => execFileSync(process.execPath, [script, fixture, '2026-12-01', join(dir, out)], { encoding: 'utf8' });
		const log = run('a.tsv.gz');
		run('b.tsv.gz');
		const a = readFileSync(join(dir, 'a.tsv.gz'));
		assert.deepEqual(a, readFileSync(join(dir, 'b.tsv.gz')));
		const text = gunzipSync(a).toString('utf8');
		assert.match(text, /^# term\treading\taccents/);
		assert.equal(text.split('\n').filter((l) => l && !l.startsWith('#')).length, 11);
		assert.match(log, /wiktionary-pitch: 11 rows from 14 accents \(19 accent values in 16 Japanese entries of 18 lines; dropped: marks 1, mark-first 1, mark-in-mora 1, not-kana 1, term 1\)/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});
