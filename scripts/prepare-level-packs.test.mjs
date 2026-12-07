// Tests of the level pack converter's parsing rules:
//   node --test scripts/prepare-level-packs.test.mjs
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { gzipSync } from 'node:zlib';
import {
	GRADE_LEVEL_MAX,
	HSK30_NOTICE,
	JLPT_KANJI_NOTICE,
	OLD2_N3_MAX_FREQ,
	PackError,
	approxJlptLevels,
	calibrate,
	easiestWordLevel,
	gapLevel,
	hskWordLevels,
	KANJI_OVERRIDES,
	parseJMdictUk,
	parseKanjidic2,
	parseOpenJlptKanji,
	parseOpenJlptVocab,
	records
} from './prepare-level-packs.mjs';

const script = fileURLToPath(new URL('./prepare-level-packs.mjs', import.meta.url));

// assertValidNotice mirrors the server's manifest notice rules
// (dict.ValidateNotice): at most 4,000 bytes, paragraphs separated by a
// blank line, and every link written [text](https://host...).
function assertValidNotice(notice) {
	assert.equal(typeof notice, 'string');
	assert.ok(notice.length > 0, 'notice is empty');
	assert.ok(Buffer.byteLength(notice, 'utf8') <= 4000, 'notice is over 4,000 bytes');
	assert.equal(notice, notice.trim());
	assert.doesNotMatch(notice, /[\u0000-\u0008\u000b-\u001f\u007f]/);
	assert.doesNotMatch(notice, /\n{3,}/);
	const link = /\[([^[\]\n]+)\]\(([^()\s]*)\)/g;
	for (const [, , url] of notice.matchAll(link)) assert.match(url, /^https:\/\/[^/?#\s]+/);
	assert.doesNotMatch(notice.replace(link, ''), /\]\(/, 'malformed link');
}

/** kanjidic2XML builds a minimal KANJIDIC2 file: one <character> per spec. */
function kanjidic2XML(chars) {
	const body = chars
		.map(({ literal, grade, freq, jlpt }) => {
			const misc = [
				grade === undefined ? '' : `<grade>${grade}</grade>`,
				'<stroke_count>4</stroke_count>',
				freq === undefined ? '' : `<freq>${freq}</freq>`,
				jlpt === undefined ? '' : `<jlpt>${jlpt}</jlpt>`
			].join('\n');
			return `<character>\n<literal>${literal}</literal>\n<codepoint><cp_value cp_type="ucs">0</cp_value></codepoint>\n<misc>\n${misc}\n</misc>\n</character>`;
		})
		.join('\n');
	return `<?xml version="1.0" encoding="UTF-8"?>\n<!DOCTYPE kanjidic2 [\n<!ELEMENT literal (#PCDATA)>\n]>\n<kanjidic2>\n<header><file_version>4</file_version><database_version>2026-315</database_version><date_of_creation>2026-11-11</date_of_creation></header>\n${body}\n</kanjidic2>\n`;
}

// The synthetic fixture: OpenJLPT-shaped kanji and vocabulary lists (made-up
// levels, not Waller's) and KANJIDIC2 fields, one kanji per rule. 日 and 語
// are on Waller's lists with KANJIDIC2 fields that would put them elsewhere:
// Waller's level wins.
const KANJI_FILES = {
	n5: [
		{ character: '日', level: 'N5' },
		{ character: '分', level: 'N5', supplementary: true }, // its easiest Waller word 自分 is N5, easier than the route allows: KANJIDIC2 (old 4 → N5)
		{ character: '誰', level: 'N5', supplementary: true } // its only word 誰 is usually written in kana: KANJIDIC2 (grade 8 → N1)
	],
	n4: [{ character: '語', level: 'N4' }],
	n3: [{ character: '畑', level: 'N3', supplementary: true }], // the word 畑 is N3 here: placed by it
	n2: [],
	n1: [
		{ character: '岡', level: 'N1', supplementary: true }, // no Waller word uses it: KANJIDIC2 (grade 4 → N3)
		{ character: '闇', level: 'N1', supplementary: true } // no Waller word: KANJIDIC2 (no frequency → N1)
	]
};
const VOCAB_FILES = {
	n5: [
		{ word: '自分', reading: 'じぶん', level: 'N5', jmdict_id: 1 },
		{ word: '誰', reading: 'だれ', level: 'N5', jmdict_id: 2 }
	],
	n4: [],
	n3: [{ word: '畑', reading: 'はたけ', level: 'N3', jmdict_id: 3 }],
	n2: [],
	n1: [{ word: '分', reading: 'ぶん', level: 'N1', jmdict_id: 4 }]
};
const FIXTURE_KANJI = [
	{ literal: '日', grade: 1, freq: 1, jlpt: 4 },
	{ literal: '語', grade: 8, freq: 2400, jlpt: 1 }, // Waller N4 kept
	{ literal: '分', grade: 2, freq: 24, jlpt: 4 }, // supplementary, by its word: N5
	{ literal: '畑', grade: 3, freq: 1176, jlpt: 3 }, // old 3 → N4
	{ literal: '的', grade: 4, freq: OLD2_N3_MAX_FREQ, jlpt: 2 }, // old 2, at the cut → N3
	{ literal: '坊', grade: 8, freq: OLD2_N3_MAX_FREQ + 1, jlpt: 2 }, // old 2, beyond the cut → N2
	{ literal: '璽', grade: 8, jlpt: 2 }, // old 2, no frequency → N2
	{ literal: '吾', grade: 9, freq: 1828, jlpt: 1 }, // old 1 → N1 (even a name kanji)
	{ literal: '岡', grade: 4, freq: 463 }, // grade 4 → N3
	{ literal: '誰', grade: 8, freq: 1933 }, // supplementary, by its word: N5
	{ literal: '闇', grade: 8 }, // jōyō, no frequency → N1
	{ literal: '伊', grade: 9, freq: 1300 }, // jinmeiyō, no old level: not listed
	{ literal: '彦', grade: 10 }, // jinmeiyō: not listed
	{ literal: '乂' } // no grade, no old level: not listed
];

/** openjlptTexts is the fixture as the file texts parseOpenJlptKanji and parseOpenJlptVocab read. */
const openjlptTexts = (files) => Object.fromEntries(Object.entries(files).map(([n, list]) => [n, JSON.stringify(list)]));

test('parseKanjidic2 reads literal, grade, frequency and the old JLPT level', () => {
	const kd = parseKanjidic2(kanjidic2XML(FIXTURE_KANJI));
	assert.equal(kd.size, FIXTURE_KANJI.length);
	assert.deepEqual(kd.get('分'), { grade: 2, freq: 24, old: 4 });
	assert.deepEqual(kd.get('闇'), { grade: 8, freq: null, old: null });
	assert.deepEqual(kd.get('乂'), { grade: null, freq: null, old: null });
	assert.throws(() => parseKanjidic2('<kanjidic2></kanjidic2>'), (err) => err instanceof PackError && /no <character>/.test(err.message));
});

test('gapLevel maps the old four-level scale, splitting old level 2 by frequency', () => {
	assert.equal(gapLevel({ grade: 2, freq: 24, old: 4 }), 'N5');
	assert.equal(gapLevel({ grade: 3, freq: 1176, old: 3 }), 'N4');
	assert.equal(gapLevel({ grade: 4, freq: OLD2_N3_MAX_FREQ, old: 2 }), 'N3');
	assert.equal(gapLevel({ grade: 4, freq: OLD2_N3_MAX_FREQ + 1, old: 2 }), 'N2');
	assert.equal(gapLevel({ grade: 8, freq: null, old: 2 }), 'N2');
	assert.equal(gapLevel({ grade: 9, freq: 1828, old: 1 }), 'N1');
	assert.equal(gapLevel({ grade: null, freq: null, old: 1 }), 'N1');
});

test('gapLevel derives a level from the school grade for jōyō kanji without an old level', () => {
	for (const [level, maxGrade] of GRADE_LEVEL_MAX) {
		assert.equal(gapLevel({ grade: maxGrade, freq: 100, old: null }), level, `grade ${maxGrade}`);
	}
	const lastMax = GRADE_LEVEL_MAX[GRADE_LEVEL_MAX.length - 1][1];
	for (let grade = lastMax + 1; grade <= 8; grade++) {
		if (grade === 7) continue; // KANJIDIC2 has no grade 7
		assert.equal(gapLevel({ grade, freq: 100, old: null }), 'N1', `grade ${grade}`);
	}
	// A jōyō kanji with neither a frequency nor an old level goes to N1.
	assert.equal(gapLevel({ grade: 1, freq: null, old: null }), 'N1');
	assert.equal(gapLevel({ grade: 8, freq: null, old: null }), 'N1');
});

test('gapLevel lists no jinmeiyō or grade-less kanji without an old level', () => {
	assert.equal(gapLevel({ grade: 9, freq: 1300, old: null }), null);
	assert.equal(gapLevel({ grade: 10, freq: null, old: null }), null);
	assert.equal(gapLevel({ grade: null, freq: 2000, old: null }), null);
	assert.equal(gapLevel({ grade: null, freq: null, old: null }), null);
});

test('parseOpenJlptKanji splits Waller kanji from the supplementary ones and checks the files', () => {
	const { levels, supplementary } = parseOpenJlptKanji(openjlptTexts(KANJI_FILES));
	assert.deepEqual(
		levels.map((l) => [l.name, l.entries]),
		[
			['N5', ['日']],
			['N4', ['語']],
			['N3', []],
			['N2', []],
			['N1', []]
		]
	);
	assert.deepEqual([...supplementary], [['分', 'N5'], ['誰', 'N5'], ['畑', 'N3'], ['岡', 'N1'], ['闇', 'N1']]);
	const bad = (files, re) => assert.throws(() => parseOpenJlptKanji(openjlptTexts({ ...KANJI_FILES, ...files })), (err) => err instanceof PackError && re.test(err.message));
	bad({ n4: [{ character: '語', level: 'N3' }] }, /n4\.json: 語 has level N3/);
	bad({ n4: [{ character: '日', level: 'N4' }] }, /日 is in N5 and N4/);
	bad({ n4: [{ character: 'あ', level: 'N4' }] }, /not one Han character/);
	assert.throws(() => parseOpenJlptKanji({ ...openjlptTexts(KANJI_FILES), n2: '{' }), (err) => err instanceof PackError && /n2\.json/.test(err.message));
});

test('parseOpenJlptVocab reads word, reading, level and the JMdict id of every level', () => {
	const vocab = parseOpenJlptVocab(openjlptTexts(VOCAB_FILES));
	assert.deepEqual(vocab[0], { word: '自分', reading: 'じぶん', level: 'N5', jmdictId: 1 });
	assert.equal(vocab.length, 4);
	const noId = parseOpenJlptVocab(openjlptTexts({ ...VOCAB_FILES, n2: [{ word: 'おげんきで', reading: 'おげんきで', level: 'N2' }] }));
	assert.equal(noId.find((v) => v.level === 'N2').jmdictId, null);
	assert.throws(
		() => parseOpenJlptVocab(openjlptTexts({ ...VOCAB_FILES, n3: [{ word: '猫', level: 'N3' }] })),
		(err) => err instanceof PackError && /n3\.json: 猫 has no reading/.test(err.message)
	);
});

/** The JMdict entries of the fixture that are usually written in kana: 誰 (id 2). */
const UK = new Set([2]);

test('easiestWordLevel is the easiest level of a Waller word that uses the kanji, skipping words usually written in kana', () => {
	const vocab = parseOpenJlptVocab(openjlptTexts(VOCAB_FILES));
	assert.equal(easiestWordLevel('分', vocab), 'N5'); // 自分 N5 beats 分 N1
	assert.equal(easiestWordLevel('畑', vocab), 'N3');
	assert.equal(easiestWordLevel('岡', vocab), null);
	assert.equal(easiestWordLevel('誰', vocab), 'N5');
	assert.equal(easiestWordLevel('誰', vocab, UK), null); // 誰 is usually written だれ
});

test('parseJMdictUk lists the entries with a sense usually written in kana', () => {
	const xml = '<JMdict>\n<entry>\n<ent_seq>1</ent_seq>\n<r_ele><reb>a</reb></r_ele>\n<sense><pos>&n;</pos><gloss>x</gloss></sense>\n<sense><misc>&uk;</misc><gloss>y</gloss></sense>\n</entry>\n<entry>\n<ent_seq>2</ent_seq>\n<r_ele><reb>b</reb></r_ele>\n<sense><gloss>z</gloss></sense>\n</entry>\n</JMdict>';
	assert.deepEqual([...parseJMdictUk(xml)], [1]);
});

test('approxJlptLevels keeps Waller, places supplementary kanji by their easiest word when that is N3 or harder, and fills the gaps from KANJIDIC2', () => {
	const kd = parseKanjidic2(kanjidic2XML(FIXTURE_KANJI));
	const waller = { ...parseOpenJlptKanji(openjlptTexts(KANJI_FILES)), vocab: parseOpenJlptVocab(openjlptTexts(VOCAB_FILES)), uk: UK };
	const { levels, added } = approxJlptLevels(waller, kd, new Map());
	assert.deepEqual(
		levels.map((l) => [l.name, l.entries]),
		[
			['N5', ['日', '分']], // 分: KANJIDIC2, its word is N5
			['N4', ['語']],
			['N3', ['岡', '的', '畑']], // 畑 by its word; by frequency rank
			['N2', ['坊', '璽']],
			['N1', ['吾', '誰', '闇']] // 誰: its word is usually kana, so the grade rule
		]
	);
	assert.deepEqual(added, { word: 1, old: 5, grade: 3, override: 0 });
});

test('approxJlptLevels applies the recorded kanji overrides last', () => {
	const kd = parseKanjidic2(kanjidic2XML(FIXTURE_KANJI));
	const waller = { ...parseOpenJlptKanji(openjlptTexts(KANJI_FILES)), vocab: parseOpenJlptVocab(openjlptTexts(VOCAB_FILES)), uk: UK };
	const { levels, added } = approxJlptLevels(waller, kd, new Map([['語', 'N2'], ['誰', 'N4']]));
	assert.deepEqual(levels[1].entries, ['誰']);
	assert.deepEqual(levels[3].entries, ['坊', '璽', '語']);
	assert.equal(added.override, 2);
	assert.equal(KANJI_OVERRIDES.get('暑')?.level, 'N4');
	assert.match(KANJI_OVERRIDES.get('暑').reason, /teacher review 2026-11-30/);
});

test('approxJlptLevels orders the added kanji by frequency, then code point', () => {
	const kd = parseKanjidic2(
		kanjidic2XML([
			{ literal: '闇', grade: 8 },
			{ literal: '誰', grade: 8, freq: 1933 },
			{ literal: '俺', grade: 8, freq: 1946 },
			{ literal: '宛', grade: 8 }
		])
	);
	const empty = { levels: ['N5', 'N4', 'N3', 'N2', 'N1'].map((name) => ({ name, entries: [] })), supplementary: new Map(), vocab: [], uk: new Set() };
	const { levels } = approxJlptLevels(empty, kd, new Map());
	assert.deepEqual(levels[4].entries, ['誰', '俺', '宛', '闇']);
});

test('calibrate reports the split, the fitted values beside the constants and per-level scores', () => {
	// The fixture's KANJIDIC2 kanji as a reference list: 日 is held out
	// (U+65E5, a multiple of 5), 語 trains.
	const kd = parseKanjidic2(kanjidic2XML(FIXTURE_KANJI));
	const ref = [['N5', '日分'], ['N4', '語畑'], ['N3', '的岡'], ['N2', '坊'], ['N1', '吾誰']].map(([name, s]) => ({ name, entries: [...s] }));
	const lines = calibrate(ref, kd);
	const text = lines.join('\n');
	assert.match(lines[0], /^reference 9 kanji: train \d+, held out \d+ \(code point % 5 === 0\)$/);
	assert.match(text, new RegExp(`old level 2 cut: \\d+ \\(constant ${OLD2_N3_MAX_FREQ}\\)`));
	assert.match(text, new RegExp(`grade cuts N5\\.\\.N2: [\\d/]+ \\(constant ${GRADE_LEVEL_MAX.map(([, m]) => m).join('/')}\\)`));
	for (const section of ['old 2 train', 'old 2 held', 'old map train', 'old map held', 'jōyō train', 'jōyō held']) {
		assert.match(text, new RegExp(`${section} +\\d+/\\d+ \\(.*N5 \\d+/\\d+, N4 .*N1 \\d+/\\d+\\)`), section);
	}
	assert.doesNotMatch(text, /NaN/);
});

/** jlptFixture writes an OpenJLPT dir and a packs dir with a KANJIDIC2 fixture. */
function jlptFixture(dir, { withKanjidic = true, withVocab = true } = {}) {
	const openjlpt = join(dir, 'openjlpt');
	for (const [sub, files] of [['kanji', KANJI_FILES], ['vocab', VOCAB_FILES]]) {
		if (sub === 'vocab' && !withVocab) continue;
		mkdirSync(join(openjlpt, 'data', 'json', sub), { recursive: true });
		for (const [n, list] of Object.entries(files)) writeFileSync(join(openjlpt, 'data', 'json', sub, `${n}.json`), JSON.stringify(list, null, 2));
	}
	writeFileSync(join(openjlpt, 'LICENSE'), 'CC BY-SA 4.0 legal code\n');
	const packs = join(dir, 'packs');
	mkdirSync(packs);
	if (withKanjidic) {
		mkdirSync(join(packs, 'kanjidic2'));
		writeFileSync(join(packs, 'kanjidic2', 'kanjidic2.xml.gz'), gzipSync(Buffer.from(kanjidic2XML(FIXTURE_KANJI))));
		writeFileSync(join(packs, 'kanjidic2', 'LICENSE'), 'CC BY-SA 4.0 licence text\n');
	}
	mkdirSync(join(packs, 'jmdict'));
	writeFileSync(join(packs, 'jmdict', 'jmdict.xml.gz'), gzipSync(Buffer.from('<JMdict>\n<entry>\n<ent_seq>2</ent_seq>\n<k_ele><keb>誰</keb></k_ele>\n<r_ele><reb>だれ</reb></r_ele>\n<sense><misc>&uk;</misc><gloss>who</gloss></sense>\n</entry>\n</JMdict>\n')));
	return { openjlpt, packs };
}

test('JLPT mode fails clearly when the bundled KANJIDIC2 is missing', () => {
	const dir = mkdtempSync(join(tmpdir(), 'jlpt-kanji-missing-'));
	try {
		const { openjlpt, packs } = jlptFixture(dir, { withKanjidic: false });
		const r = spawnSync(process.execPath, [script, openjlpt, packs], { encoding: 'utf8' });
		assert.equal(r.status, 1);
		assert.match(r.stderr, /kanjidic2\.xml\.gz/);
		assert.match(r.stderr, /KANJIDIC2/);
		assert.equal(existsSync(join(packs, 'jlpt-kanji')), false);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('JLPT mode fails clearly when an OpenJLPT file is missing', () => {
	const dir = mkdtempSync(join(tmpdir(), 'jlpt-kanji-noopenjlpt-'));
	try {
		const { openjlpt, packs } = jlptFixture(dir, { withVocab: false });
		const r = spawnSync(process.execPath, [script, openjlpt, packs], { encoding: 'utf8' });
		assert.equal(r.status, 1);
		assert.match(r.stderr, /data\/json\/vocab\/n5\.json/);
		assert.match(r.stderr, /OpenJLPT/);
		assert.equal(existsSync(join(packs, 'jlpt-kanji')), false);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('JLPT mode writes the approximate pack deterministically', () => {
	const dir = mkdtempSync(join(tmpdir(), 'jlpt-kanji-'));
	try {
		const { openjlpt, packs } = jlptFixture(dir);
		const files = ['manifest.json', 'levels.json', 'LICENSE', 'LICENSE-KANJIDIC2', 'ATTRIBUTION.md'];
		const run = () => {
			const r = spawnSync(process.execPath, [script, openjlpt, packs], { encoding: 'utf8' });
			assert.equal(r.status, 0, r.stderr);
			return files.map((f) => readFileSync(join(packs, 'jlpt-kanji', f), 'utf8'));
		};
		const a = run();
		const b = run();
		assert.deepEqual(a, b);
		assert.deepEqual(readdirSync(join(packs, 'jlpt-kanji')).sort(), [...files].sort()); // no kanjiapi.dev notice left
		const manifest = JSON.parse(a[0]);
		assert.equal(manifest.id, 'jlpt-kanji');
		assert.equal(manifest.name, 'JLPT kanji (approximate)');
		assert.equal(manifest.license, 'CC BY-SA 4.0');
		assert.match(manifest.version, /^openjlpt@0d1d341\+kanjidic2@2026-11-11$/);
		assert.match(manifest.attribution, /Jonathan Waller's JLPT Resources \(tanos\.co\.uk\), CC BY, https:\/\/web\.archive\.org\/web\/20251114165345\/https:\/\/www\.tanos\.co\.uk\/jlpt\/sharing\//);
		assert.match(manifest.attribution, /OpenJLPT \(CC BY-SA 4\.0\), https:\/\/github\.com\/evanclan\/OpenJLPT/);
		assert.match(manifest.attribution, /KANJIDIC2/);
		assert.doesNotMatch(manifest.attribution, /kanjiapi/);
		assert.match(manifest.attribution, /approximat/i);
		assert.equal(manifest.notice, JLPT_KANJI_NOTICE);
		assert.deepEqual(Object.keys(manifest), ['id', 'name', 'version', 'type', 'language', 'license', 'attribution', 'notice', 'format']);
		assert.equal(JSON.parse(a[1]).levels.reduce((n, l) => n + l.entries.length, 0), 11);
		assert.equal(a[2], 'CC BY-SA 4.0 legal code\n'); // OpenJLPT's LICENSE
		assert.equal(a[3], 'CC BY-SA 4.0 licence text\n');
		assert.match(a[4], /approximation/);
		assert.match(a[4], /EDRDG/);
		assert.match(a[4], /2010/);
		assert.match(a[4], /https:\/\/web\.archive\.org\/web\/20251114165345\/https:\/\/www\.tanos\.co\.uk\/jlpt\/sharing\//);
		assert.match(a[4], /https:\/\/github\.com\/evanclan\/OpenJLPT/);
		assert.doesNotMatch(a[4], /kanjiapi/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('hskWordLevels keeps a repeated word at its lowest level only', () => {
	const csv = [
		'ID,Simplified,Level,Variants',
		'L1-0001,好,1,',
		'L1-0002,你好,1,',
		'L2-0001,好,2,',
		'L4-0001,好,4,',
		'L4-0002,好看,4,',
		'L7-0001,你好,7-9,'
	].join('\n');
	const { levels, repeats } = hskWordLevels(csv);
	assert.deepEqual(
		levels.filter((l) => l.entries.length > 0).map((l) => [l.name, l.entries]),
		[
			['HSK 1', ['好', '你好']],
			['HSK 4', ['好看']]
		]
	);
	assert.equal(repeats, 3);
});

test('records fails with the file name on an empty or malformed CSV', () => {
	assert.throws(() => records('', 'n5.csv', ['expression']), (err) => err instanceof PackError && /n5\.csv: empty/.test(err.message));
	assert.throws(() => records('a,b\n"x,1\n', 'n4.csv', ['a']), (err) => err instanceof PackError && /n4\.csv: unterminated/.test(err.message));
	assert.throws(() => records('a,b\n1,2\n', 'n3.csv', ['expression']), (err) => err instanceof PackError && /missing column expression/.test(err.message));
	assert.deepEqual(records('﻿expression,reading\n風,かぜ\n', 'n2.csv', ['expression']), [{ expression: '風', reading: 'かぜ' }]);
});

test('--hsk fails clearly when the upstream files are missing', () => {
	const dir = mkdtempSync(join(tmpdir(), 'hsk-missing-'));
	try {
		const r = spawnSync(process.execPath, [script, '--hsk', dir, join(dir, 'out')], { encoding: 'utf8' });
		assert.equal(r.status, 1);
		assert.match(r.stderr, /hsk30\.csv is missing/);
		assert.match(r.stderr, /not bundled/);
		assert.equal(existsSync(join(dir, 'out')), false);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('--hsk writes the local-only packs deterministically', () => {
	const dir = mkdtempSync(join(tmpdir(), 'hsk-local-'));
	try {
		writeFileSync(join(dir, 'hsk30.csv'), 'ID,Simplified,Level,Variants\nL1-0001,你好,1,\nL7-0001,爱情,7-9,\n');
		writeFileSync(join(dir, 'hsk30-chars.csv'), 'Hanzi,Level\n你,1\n爱,7-9\n');
		writeFileSync(join(dir, 'hsk30-LICENSE'), 'MIT licence text\n');
		const run = (out) => {
			const r = spawnSync(process.execPath, [script, '--hsk', dir, out], { encoding: 'utf8' });
			assert.equal(r.status, 0, r.stderr);
			return ['hsk30-chars', 'hsk30-words'].flatMap((id) =>
				['manifest.json', 'levels.json', 'LICENSE', 'ATTRIBUTION.md'].map((f) => readFileSync(join(out, id, f), 'utf8'))
			);
		};
		const a = run(join(dir, 'a'));
		const b = run(join(dir, 'b'));
		assert.deepEqual(a, b);
		assert.match(a[3], /not bundled/i);
		assert.match(a[3], /版权所有：中华人民共和国教育部/);
		assert.match(a[0], /"HSK 3\.0 \(characters\)"/);
		assert.equal(JSON.parse(a[0]).notice, HSK30_NOTICE);
		assert.equal(JSON.parse(a[4]).notice, HSK30_NOTICE);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('the pack notices carry the Sources page caveats in the notice mini-markup', () => {
	for (const notice of [JLPT_KANJI_NOTICE, HSK30_NOTICE]) assertValidNotice(notice);
	assert.match(JLPT_KANJI_NOTICE, /^The JLPT kanji levels are approximate: the JLPT has published no official kanji lists since 2010\./);
	assert.match(JLPT_KANJI_NOTICE, /\[Jonathan Waller's JLPT Resources\]\(https:\/\/web\.archive\.org\/web\/20251114165345\/https:\/\/www\.tanos\.co\.uk\/jlpt\/sharing\/\) \(CC BY\)/);
	assert.match(JLPT_KANJI_NOTICE, /\[OpenJLPT\]\(https:\/\/github\.com\/evanclan\/OpenJLPT\) \(CC BY-SA 4\.0\)/);
	assert.doesNotMatch(JLPT_KANJI_NOTICE, /kanjiapi/);
	assert.match(JLPT_KANJI_NOTICE, /\[KANJIDIC2\]\(https:\/\/www\.edrdg\.org\/wiki\/index\.php\/KANJIDIC_Project\)/);
	assert.match(JLPT_KANJI_NOTICE, /頃 and 謎/);
	assert.match(JLPT_KANJI_NOTICE, /暑/);
	assert.match(HSK30_NOTICE, /superseded by the bundled official word and character lists/);
	assert.match(HSK30_NOTICE, /\[ivankra\/hsk30\]\(https:\/\/github\.com\/ivankra\/hsk30\)/);
	assert.match(HSK30_NOTICE, /版权所有：中华人民共和国教育部/);
	assert.throws(() => assertValidNotice('[x](http://example.com)'));
	assert.throws(() => assertValidNotice('[x](javascript:alert(1))'));
});
