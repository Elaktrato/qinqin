// The UniDic pitch extraction (#182) and the pins of the bundled pack.
//   node --test scripts/prepare-unidic-pitch.test.mjs
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { gunzipSync } from 'node:zlib';
import { csv, features, hiragana, morae, rows, tsv } from './prepare-unidic-pitch.mjs';

const root = new URL('../', import.meta.url);
const read = (p) => readFileSync(new URL(p, root));

// A UniDic 2.1.2 feature row (26 fields) with the fields the extraction reads.
const feat = ({ pos1 = '名詞', pos2 = '普通名詞', cForm = '*', orth, orthBase = orth, kanaBase, aType }) =>
	[pos1, pos2, '一般', '*', '*', cForm, kanaBase, orthBase, orth, kanaBase, orthBase, kanaBase, '和', '*', '*', '*', '*', kanaBase, kanaBase, kanaBase, kanaBase, '*', '*', aType.includes(',') ? `"${aType}"` : aType, 'C1', '*'].join(',');

// sysdic packs feature strings into a minimal MeCab sys.dic layout.
function sysdic(list) {
	const feats = Buffer.concat(list.map((s) => Buffer.concat([Buffer.from(s, 'utf8'), Buffer.from([0])])));
	const tokens = Buffer.alloc(16 * list.length);
	let off = 0;
	list.forEach((s, i) => {
		tokens.writeUInt32LE(off, i * 16 + 8);
		off += Buffer.byteLength(s, 'utf8') + 1;
	});
	const head = Buffer.alloc(72);
	const da = Buffer.alloc(8);
	head.writeUInt32LE(da.length, 24);
	head.writeUInt32LE(tokens.length, 28);
	head.writeUInt32LE(feats.length, 32);
	return Buffer.concat([head, da, tokens, feats]);
}

test('csv keeps a quoted comma inside its field', () => {
	assert.deepEqual(csv('a,"4,0",b'), ['a', '4,0', 'b']);
	assert.deepEqual(csv('"x""y",z'), ['x"y', 'z']);
});

test('morae and hiragana follow docs/contracts/pitch/morae.json', () => {
	const f = JSON.parse(read('docs/contracts/pitch/morae.json'));
	for (const c of f.cases) {
		assert.equal(morae(c.reading), c.morae.length, c.reading);
		assert.equal(hiragana(c.reading), c.key, c.reading);
	}
	for (const r of f.invalid) assert.equal(morae(r), -1, r);
});

test('base forms are taken, merged and sorted; the rest is left out', () => {
	const buf = sysdic([
		feat({ orth: '橋', kanaBase: 'ハシ', aType: '2' }),
		feat({ orth: '箸', kanaBase: 'ハシ', aType: '1' }),
		feat({ pos1: '動詞', pos2: '一般', cForm: '終止形-一般', orth: '食べる', kanaBase: 'タベル', aType: '2' }),
		feat({ pos1: '動詞', pos2: '一般', cForm: '連用形-一般', orth: '食べ', orthBase: '食べる', kanaBase: 'タベル', aType: '2' }),
		feat({ pos2: '固有名詞', orth: '東京', kanaBase: 'トウキョウ', aType: '0' }),
		feat({ pos1: '補助記号', orth: '！', kanaBase: '', aType: '*' }),
		feat({ orth: '雨', kanaBase: 'アメ', aType: '*' }),
		feat({ orth: '長', kanaBase: 'ナガ', aType: '5' }),
		feat({ pos1: '感動詞', pos2: '一般', orth: 'ああ', kanaBase: 'アア', aType: '1,0' }),
		feat({ pos1: '副詞', pos2: '一般', orth: 'ああ', kanaBase: 'アア', aType: '1' }),
		feat({ orth: 'テレビ', kanaBase: 'テレビ', aType: '1' }),
		'too,short'
	]);
	const { rows: got, stats } = rows(features(buf));
	assert.deepEqual(got, [
		['ああ', 'ああ', '1,0'],
		['食べる', 'たべる', '2'],
		['テレビ', 'てれび', '1'],
		['橋', 'はし', '2'],
		['箸', 'はし', '1']
	]);
	assert.equal(stats.dropped, 1); // 長 ナガ 5: past the last mora
	const text = tsv(got);
	assert.match(text, /^# term\treading\taccents/);
	assert.equal(text.split('\n').length, got.length + 2);
});

test('a sys.dic whose sizes do not add up is refused', () => {
	const buf = sysdic([feat({ orth: '橋', kanaBase: 'ハシ', aType: '2' })]);
	assert.throws(() => [...features(buf.subarray(0, buf.length - 1))], /sizes/);
});

test('the bundled pack is pinned: BSD text, manifest, gzip without timestamp', () => {
	const line = read('plugins/data/UPSTREAM.sha256')
		.toString()
		.split('\n')
		.find((l) => l.endsWith('  unidic-pitch/LICENSE'));
	assert.ok(line, 'no unidic-pitch/LICENSE line in UPSTREAM.sha256');
	const sum = createHash('sha256').update(read('plugins/data/unidic-pitch/LICENSE')).digest('hex');
	assert.equal(line.split('  ')[0], sum);
	const m = JSON.parse(read('plugins/data/unidic-pitch/manifest.json'));
	assert.equal(m.type, 'pitch');
	assert.equal(m.format, 'pitch-tsv');
	assert.equal(m.license, 'BSD-3-Clause');
	const gz = read('plugins/data/unidic-pitch/pitch.tsv.gz');
	assert.equal(gz.readUInt32LE(4), 0, 'gzip mtime must be 0');
	const text = gunzipSync(gz).toString('utf8');
	assert.match(text, /\n橋\tはし\t2\n/);
	assert.match(text, /\n箸\tはし\t1\n/);
	const script = read('scripts/fetch-unidic-pitch.sh').toString();
	assert.match(script, /UPSTREAM\.sha256/);
	assert.match(script, /db9d4572d9fdd4d00a97949d4b0741ec480ee05a7e7e2e32f547500dae27b245/);
});
