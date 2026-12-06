// The Wiktionary pitch extraction (#451).
//   node --test scripts/prepare-wiktionary-pitch.test.mjs
//
// scripts/testdata/kaikki-Japanese-pitch.jsonl is a hand-made stand-in for the kaikki.org Japanese extract, in
// wiktextract's English-edition schema: the Tokyo accent of ja-pron as wiktextract keeps it, the kana of the line
// "(Tokyo) ねꜜこ [nékò] (Atamadaka – [1])" in a sounds item's `other` (or `ipa`). Written for the tests (CC BY 4.0,
// qinqin contributors), not copied from Wiktionary; the accents are those of common dictionaries, facts.
import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { gunzipSync } from 'node:zlib';
import { noticeProblems } from './check-sources.mjs';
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

const fetchScript = fileURLToPath(new URL('./fetch-wiktionary-pitch.sh', import.meta.url));
const repoFile = (p) => readFileSync(new URL('../' + p, import.meta.url));

test('fetch-wiktionary-pitch.sh refuses the shipped, unpinned pin', () => {
	const dir = mkdtempSync(join(tmpdir(), 'wikt-pitch-'));
	try {
		const r = spawnSync('bash', [fetchScript, dir], { encoding: 'utf8' });
		assert.notEqual(r.status, 0);
		assert.match(r.stderr, /placeholder|not pinned/);
		assert.equal(existsSync(join(dir, 'wiktionary-pitch')), false);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('fetch-wiktionary-pitch.sh builds the pack from a pinned extract and refuses a changed one', () => {
	const dir = mkdtempSync(join(tmpdir(), 'wikt-pitch-'));
	try {
		const upstream = join(dir, 'upstream');
		mkdirSync(upstream);
		copyFileSync(fixture, join(upstream, 'kaikki.org-dictionary-Japanese.jsonl'));
		const sha256 = createHash('sha256').update(readFileSync(fixture)).digest('hex');
		const pin = (sum) => {
			const file = join(dir, `pin-${sum.slice(0, 4)}.json`);
			writeFileSync(file, JSON.stringify({
				source: 'https://kaikki.org/dictionary/',
				licence: { checked: '2026-12-02', statement: 'Test statement: same licences as Wiktionary.' },
				extracts: [{ name: 'Japanese', language: 'ja', url: 'https://kaikki.org/dictionary/Japanese/kaikki.org-dictionary-Japanese.jsonl', extractDate: '2026-12-01', sha256: sum, packs: ['wiktionary-pitch'] }]
			}));
			return file;
		};
		const run = (sum) => spawnSync('bash', [fetchScript, join(dir, 'data')], { encoding: 'utf8', env: { ...process.env, WIKTIONARY_PIN: pin(sum), WIKTIONARY_UPSTREAM: upstream } });

		const bad = run('0'.repeat(64));
		assert.notEqual(bad.status, 0);
		assert.match(bad.stderr, /pinned 0{64}; refusing/);

		const ok = run(sha256);
		assert.equal(ok.status, 0, ok.stderr);
		const pack = join(dir, 'data', 'wiktionary-pitch');
		const m = JSON.parse(readFileSync(join(pack, 'manifest.json'), 'utf8'));
		assert.deepEqual(
			{ id: m.id, version: m.version, type: m.type, language: m.language, format: m.format, license: m.license },
			{ id: 'wiktionary-pitch', version: '2026-12-01', type: 'pitch', language: 'ja', format: 'pitch-tsv', license: 'CC BY-SA 4.0' }
		);
		assert.match(m.attribution, /^Wiktionary contributors \(https:\/\/en\.wiktionary\.org\).*extract of 2026-12-01$/);
		assert.deepEqual(noticeProblems(m.notice), []);
		for (const want of ['[Wiktionary](https://en.wiktionary.org)', 'Wiktionary contributors', '[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)', '[kaikki.org](https://kaikki.org/dictionary/)', 'page history', 'same licence', 'Tokyo accent', 'UniDic', 'may contain errors']) {
			assert.ok(m.notice.includes(want), want);
		}
		assert.deepEqual(readFileSync(join(pack, 'LICENSE')), repoFile('server/tools/wiktionary/templates/CC-BY-SA-4.0.txt'));
		const attr = readFileSync(join(pack, 'ATTRIBUTION.md'), 'utf8');
		for (const want of [sha256, '2026-12-01', 'read on 2026-12-02: Test statement', 'ShareAlike', 'wiktionary-pitch: 11 rows']) assert.ok(attr.includes(want), want);
		const text = gunzipSync(readFileSync(join(pack, 'pitch.tsv.gz'))).toString('utf8');
		assert.match(text, /\n猫\tねこ\t1\n/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});
