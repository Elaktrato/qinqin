// Tests of the Kanji Kentei level generator (kanken-kanji):
//   node --test scripts/prepare-kanken-levels.test.mjs
// Fixtures are hand-written; the committed pack is checked against the
// committed joyo-grades pack (KANJIDIC2 school grades).
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { PackError } from './prepare-level-packs.mjs';
import { JOYO_FORMS, KANKEN_NOTICE, LEVELS, kankenLevels, kankenLevelsWithMissing, parseExamLists } from './prepare-kanken-levels.mjs';

const script = fileURLToPath(new URL('./prepare-kanken-levels.mjs', import.meta.url));
const repoPacks = fileURLToPath(new URL('../plugins/data', import.meta.url));

const RS = `/// doc
pub const LEVEL_02: &str = "\\
二一\\
三";

/// more doc
pub const LEVEL_01: &str = "\\
一四叱\\
五";
`;

const TINY = [
	['LEVEL_02', '2級', 3],
	['LEVEL_01', '1級', 4]
];

test('parseExamLists reads each constant across line continuations', () => {
	const lists = parseExamLists(RS);
	assert.deepEqual([...lists.keys()], ['LEVEL_02', 'LEVEL_01']);
	assert.deepEqual(lists.get('LEVEL_02'), ['二', '一', '三']);
	assert.deepEqual(lists.get('LEVEL_01'), ['一', '四', '叱', '五']);
});

test('kankenLevels keeps a kanji in its easier level, adds the jōyō form, drops what KANJIDIC2 lacks and sorts by frequency then code point', () => {
	const kd = new Map([
		['一', {}],
		['三', { freq: 5 }],
		['二', { freq: 9 }],
		['五', { freq: 1 }],
		['叱', {}],
		['𠮟', {}]
	]);
	assert.deepEqual(kankenLevelsWithMissing(parseExamLists(RS), kd, TINY), {
		levels: [
			{ name: '2級', entries: ['三', '二', '一'] },
			{ name: '1級', entries: ['五', '叱', '𠮟'] }
		],
		missing: ['四'],
		merged: []
	});
});

test('kankenLevels folds a compatibility ideograph into the kanji of an easier level', () => {
	const lists = parseExamLists('pub const LEVEL_02: &str = "神";\npub const LEVEL_01: &str = "\uFA19海";');
	assert.deepEqual(
		kankenLevelsWithMissing(lists, new Map([['神', {}], ['海', {}]]), [
			['LEVEL_02', '2級', 1],
			['LEVEL_01', '1級', 2]
		]),
		{ levels: [{ name: '2級', entries: ['神'] }, { name: '1級', entries: ['海'] }], missing: [], merged: ['\uFA19'] }
	);
});

test('kankenLevels refuses a count other than the pinned one, a missing or unknown constant, and a duplicate', () => {
	const lists = parseExamLists(RS);
	assert.throws(() => kankenLevels(lists, new Map(), [['LEVEL_02', '2級', 4], TINY[1]]), /3 kanji, want 4/);
	assert.throws(() => kankenLevels(lists, new Map(), [TINY[0]]), /unexpected constant LEVEL_01/);
	assert.throws(() => kankenLevels(lists, new Map(), [...TINY, ['LEVEL_03', '3級', 1]]), /no LEVEL_03/);
	const dup = parseExamLists('pub const LEVEL_02: &str = "一一三";\npub const LEVEL_01: &str = "四五六七";');
	assert.throws(() => kankenLevels(dup, new Map(), TINY), PackError);
});

test('CLI fails naming the missing crate and writes nothing', () => {
	const dir = mkdtempSync(join(tmpdir(), 'qq-kanken-'));
	try {
		const r = spawnSync('node', [script, join(dir, 'no-crate'), dir], { encoding: 'utf8' });
		assert.notEqual(r.status, 0);
		assert.match(r.stderr, /kanji 2\.0\.0 crate/);
		assert.equal(existsSync(join(dir, 'kanken-kanji')), false);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('CLI refuses an exam_lists.rs other than the pinned one', () => {
	const dir = mkdtempSync(join(tmpdir(), 'qq-kanken-'));
	try {
		mkdirSync(join(dir, 'crate', 'src'), { recursive: true });
		writeFileSync(join(dir, 'crate', 'src', 'exam_lists.rs'), 'pub const LEVEL_10: &str = "一";\n');
		const r = spawnSync('node', [script, join(dir, 'crate'), dir], { encoding: 'utf8' });
		assert.notEqual(r.status, 0);
		assert.match(r.stderr, /differs from the pinned file/);
		assert.equal(existsSync(join(dir, 'kanken-kanji')), false);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

const kankenDir = join(repoPacks, 'kanken-kanji');
const read = (id, f) => JSON.parse(readFileSync(join(repoPacks, id, f), 'utf8'));

test('the committed pack agrees with the jōyō school grades and the pinned counts', { skip: !existsSync(kankenDir) }, () => {
	const manifest = read('kanken-kanji', 'manifest.json');
	assert.equal(manifest.id, 'kanken-kanji');
	assert.equal(manifest.language, 'ja');
	assert.equal(manifest.type, 'levels');
	assert.equal(manifest.notice, KANKEN_NOTICE);
	for (const f of ['LICENSE', 'LICENSE-kanji-crate', 'ATTRIBUTION.md']) assert.ok(existsSync(join(kankenDir, f)), f);

	const { unit, levels } = read('kanken-kanji', 'levels.json');
	assert.equal(unit, 'character');
	assert.deepEqual(
		levels.map((l) => l.name),
		LEVELS.map(([, name]) => name)
	);
	const all = levels.flatMap((l) => l.entries);
	assert.equal(new Set(all).size, all.length, 'a kanji in two levels');
	const nfc = all.map((c) => c.normalize('NFC'));
	assert.equal(new Set(nfc).size, all.length, 'two entries are the same text after NFC');
	// 2級 holds the four jōyō table forms beside the crate's; 準1級 loses the
	// 75 compatibility ideographs NFC folds into kanji already listed and the 4 old
	// forms KANJIDIC2 lacks (ATTRIBUTION.md), 1級 the 396 準1級 repeats.
	const want = LEVELS.map(([, , n]) => n);
	want[9] += JOYO_FORMS.size;
	want[10] -= 79;
	want[11] -= 396;
	assert.deepEqual(
		levels.map((l) => l.entries.length),
		want
	);

	const joyo = new Map(read('joyo-grades', 'levels.json').levels.map((l) => [l.name, new Set(l.entries)]));
	const set = (names) => new Set(levels.filter((l) => names.includes(l.name)).flatMap((l) => l.entries));
	const same = (a, b, what) => assert.deepEqual([...a].sort(), [...b].sort(), what);
	['10級', '9級', '8級', '7級', '6級', '5級'].forEach((name, i) => same(set([name]), joyo.get(`Grade ${i + 1}`), `${name} = Grade ${i + 1}`));
	same(set(['4級', '3級', '準2級', '2級']), new Set([...joyo.get('Secondary'), ...JOYO_FORMS.keys()]), '4級 to 2級 = Secondary');
});
