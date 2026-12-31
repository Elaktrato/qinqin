// Tests of the grammar pack builder (zh-grammar, ja-grammar, de-grammar-hr, the Russian and the Portuguese packs), on
// a two-row fixture level (not the real seven levels): node --test scripts/build-grammar-pack.test.mjs
import assert from 'node:assert/strict';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import {
	DE_LEVELS,
	EN_DE_LEVELS,
	EN_HR_LEVELS,
	FR_DE_LEVELS,
	FR_LEVELS,
	IT_DE_LEVELS,
	IT_LEVELS,
	JA_LEVELS,
	LEVELS,
	LT_LEVELS,
	MS_LEVELS,
	PACKS,
	PackError,
	PT_DE_LEVELS,
	PT_LEVELS,
	KO_DE_LEVELS,
	KO_LEVELS,
	RU_DE_LEVELS,
	RU_LEVELS,
	buildGrammarPack,
	checkEnIpa,
	checkFrIpa,
	checkIpa,
	checkItIpa,
	checkPron,
	checkMsIpa,
	checkStress,
	wholeWords
} from './build-grammar-pack.mjs';

const FIXTURE_LEVELS = [{ id: 'x', name: 'X', schemeLevel: 'HSK 1', rows: 2 }];

// example is one valid example; the contrast example tests a similar point.
const example = (id, contrast = false) => ({
	id,
	text: contrast ? '我去过了。' : '我是学生。',
	reading: contrast ? 'wǒ qùguo le.' : 'wǒ shì xuéshēng.',
	translation: 'translation',
	focus: contrast ? '过' : '是',
	distractors: contrast ? ['了', '在'] : ['很', '在'],
	contrast,
	kinds: contrast ? ['similar', 'clearly-wrong'] : ['clearly-wrong']
});

// lesson is a valid four-example lesson with one contrast example.
const lesson = (id) => ({
	id,
	level: 'x',
	title: 'title',
	summary: 'summary',
	pattern: ['A + B'],
	body: ['explanation'],
	examples: [example(`${id}-1`), example(`${id}-2`), example(`${id}-3`), example(`${id}-4`, true)]
});

// fragment is a valid two-row fragment.
const fragment = () => ({
	level: { id: 'x', name: 'X', schemeLevels: [{ scheme: 'hsk-words', level: 'HSK 1' }] },
	rows: [
		{ row: 1, label: 'label one', lesson: lesson('l1') },
		{ row: 2, label: 'label two', lesson: lesson('l2') }
	]
});

// errorOf writes a fragment to a temp authored dir and returns the build's
// error message ('' when it passes).
async function errorOf(frag) {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		writeFileSync(join(dir, 'x.json'), JSON.stringify(frag, null, 2));
		try {
			await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS });
			return '';
		} catch (err) {
			return err.message;
		}
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
}

test('a valid fragment builds lessons.json and COVERAGE.md', async () => {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		writeFileSync(join(dir, 'x.json'), JSON.stringify(fragment(), null, 2));
		const result = await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS });
		assert.deepEqual(result, { rows: 2, lessons: 2 });

		const lessons = JSON.parse(readFileSync(join(dir, 'lessons.json'), 'utf8'));
		assert.equal(lessons.levels.length, 1);
		assert.deepEqual(lessons.levels[0], {
			id: 'x',
			name: 'X',
			schemeLevels: [{ scheme: 'hsk-words', level: 'HSK 1' }]
		});
		assert.deepEqual(lessons.lessons.map((l) => l.id), ['l1', 'l2']);
		for (const l of lessons.lessons) {
			assert.equal(l.examples.length, 4);
			for (const ex of l.examples) {
				assert.equal('contrast' in ex, false);
				assert.equal('kinds' in ex, false);
			}
		}

		const coverage = readFileSync(join(dir, 'COVERAGE.md'), 'utf8');
		assert.match(coverage, /\| 1 \| label one \| l1 \|/);
		assert.match(coverage, /\| 2 \| label two \| l2 \|/);
		assert.doesNotMatch(coverage, /not authored yet/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('passes noOrder through and still strips contrast and kinds', async () => {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		const frag = fragment();
		frag.rows[0].lesson.examples[0].noOrder = true;
		writeFileSync(join(dir, 'x.json'), JSON.stringify(frag, null, 2));
		await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS });
		const lessons = JSON.parse(readFileSync(join(dir, 'lessons.json'), 'utf8'));
		const flagged = lessons.lessons[0].examples[0];
		assert.equal(flagged.noOrder, true);
		assert.equal('contrast' in flagged, false);
		assert.equal('kinds' in flagged, false);
		// An example without the flag omits it entirely.
		assert.equal('noOrder' in lessons.lessons[0].examples[1], false);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('a subset of rows is accepted and marked not authored yet', async () => {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		const frag = fragment();
		frag.rows.pop();
		writeFileSync(join(dir, 'x.json'), JSON.stringify(frag, null, 2));
		const result = await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS });
		assert.deepEqual(result, { rows: 2, lessons: 1 });
		const coverage = readFileSync(join(dir, 'COVERAGE.md'), 'utf8');
		assert.match(coverage, /\| 1 \| label one \| l1 \|/);
		assert.match(coverage, /\| 2 \|  \| not authored yet \|/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('a split row lists both lessons under one syllabus row', async () => {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		const frag = fragment();
		frag.rows[1] = { row: 1, label: 'label one b', lesson: lesson('l2') };
		writeFileSync(join(dir, 'x.json'), JSON.stringify(frag, null, 2));
		const result = await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS });
		assert.deepEqual(result, { rows: 2, lessons: 2 });
		const coverage = readFileSync(join(dir, 'COVERAGE.md'), 'utf8');
		assert.match(coverage, /\| 1 \| label one \/ label one b \| l1, l2 \|/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('a row above the level floor is valid and appears in COVERAGE.md', async () => {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		const frag = fragment();
		frag.rows.push({ row: 3, label: 'label three', lesson: lesson('l3') });
		writeFileSync(join(dir, 'x.json'), JSON.stringify(frag, null, 2));
		const result = await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS });
		assert.deepEqual(result, { rows: 2, lessons: 3 });
		const lessons = JSON.parse(readFileSync(join(dir, 'lessons.json'), 'utf8'));
		assert.deepEqual(lessons.lessons.map((l) => l.id), ['l1', 'l2', 'l3']);
		const coverage = readFileSync(join(dir, 'COVERAGE.md'), 'utf8');
		assert.match(coverage, /\| 3 \| label three \| l3 \|/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('--complete requires every row up to the floor but allows rows above it', async () => {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		// Rows 1 and 3, with row 2 missing: the floor (rows 1..2) is not met.
		const frag = fragment();
		frag.rows = [frag.rows[0], { row: 3, label: 'label three', lesson: lesson('l3') }];
		writeFileSync(join(dir, 'x.json'), JSON.stringify(frag, null, 2));
		await assert.rejects(
			buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS, complete: true }),
			(err) => err instanceof PackError && err.message.includes('x: row 2 is not authored')
		);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

const rejections = [
	['three examples', (f) => (f.rows[0].lesson.examples = f.rows[0].lesson.examples.slice(0, 3)), 'rows[0].lesson.examples: 3 examples'],
	['a focus that occurs twice', (f) => (f.rows[0].lesson.examples[0].text = '我是学生，是。'), 'rows[0].lesson.examples[0].focus'],
	['a distractor equal to the focus', (f) => (f.rows[0].lesson.examples[0].distractors[0] = '是'), 'rows[0].lesson.examples[0].distractors[0]'],
	['two identical distractors', (f) => (f.rows[0].lesson.examples[0].distractors[1] = '很'), 'rows[0].lesson.examples[0].distractors[1]'],
	['no contrast example', (f) => f.rows[0].lesson.examples.forEach((e) => (e.contrast = false)), 'rows[0].lesson: 0 contrast examples'],
	['three contrast examples', (f) => f.rows[0].lesson.examples.forEach((e, i) => (e.contrast = i < 3)), 'rows[0].lesson: 3 contrast examples'],
	['a missing row number', (f) => delete f.rows[0].row, 'rows[0]: row must be a positive integer'],
	['a duplicate row number with the same label', (f) => ((f.rows[1].row = 1), (f.rows[1].label = 'label one')), 'rows[1]: row 1 appears twice'],
	['a duplicate lesson id', (f) => (f.rows[1].lesson.id = 'l1'), 'rows[1].lesson.id'],
	['a non-boolean noOrder', (f) => (f.rows[0].lesson.examples[0].noOrder = 'yes'), 'rows[0].lesson.examples[0].noOrder'],
	['a body containing <b>', (f) => (f.rows[0].lesson.body[0] = 'text <b>bold</b>'), 'rows[0].lesson.body[0]']
];

for (const [name, mutate, path] of rejections) {
	test(`rejects ${name}`, async () => {
		const frag = fragment();
		mutate(frag);
		const message = await errorOf(frag);
		assert.ok(message.includes(path), `message ${JSON.stringify(message)} does not name ${JSON.stringify(path)}`);
	});
}

test('LEVELS is the seven binding levels', () => {
	assert.deepEqual(
		LEVELS.map((l) => [l.id, l.rows]),
		[
			['hsk-1', 48],
			['hsk-2', 61],
			['hsk-3', 57],
			['hsk-4', 46],
			['hsk-5', 39],
			['hsk-6', 31],
			['hsk-7-9', 40]
		]
	);
	assert.equal(LEVELS[6].schemeLevel, 'HSK 7–9');
	assert.equal(LEVELS.reduce((n, l) => n + l.rows, 0), 322);
});

test('--check validates without writing, and PackError is the failure type', async () => {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		writeFileSync(join(dir, 'x.json'), JSON.stringify(fragment(), null, 2));
		const result = await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS, check: true });
		assert.deepEqual(result, { rows: 2, lessons: 2 });
		assert.throws(() => readFileSync(join(dir, 'lessons.json')), /ENOENT/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
	const frag = fragment();
	frag.rows[0].lesson.examples = frag.rows[0].lesson.examples.slice(0, 3);
	const message = await errorOf(frag);
	assert.ok(message.includes('rows[0].lesson.examples'), message);
});

test('JA_LEVELS is the five Japanese levels with the jlpt-kanji badges', () => {
	assert.deepEqual(
		JA_LEVELS.map((l) => [l.id, l.schemeLevel, l.rows]),
		[
			['n5', 'N5', 40],
			['n4', 'N4', 46],
			['n3', 'N3', 57],
			['n2', 'N2', 55],
			['n1', 'N1', 60]
		]
	);
	assert.equal(PACKS.ja.levels, JA_LEVELS);
	assert.equal(PACKS.zh.levels, LEVELS);
});

test('the ja pack renders its own scheme, heading and coverage column', async () => {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		writeFileSync(join(dir, 'x.json'), JSON.stringify(fragment(), null, 2));
		await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS, pack: PACKS.ja });
		const lessons = JSON.parse(readFileSync(join(dir, 'lessons.json'), 'utf8'));
		assert.deepEqual(lessons.levels[0].schemeLevels, [{ scheme: 'jlpt-kanji', level: 'HSK 1' }]);
		const coverage = readFileSync(join(dir, 'COVERAGE.md'), 'utf8');
		assert.ok(coverage.startsWith('# Japanese grammar — coverage\n'));
		assert.ok(coverage.includes('Grammar point (qinqin\u2019s selection)'));
		assert.ok(coverage.includes('The JLPT publishes no grammar list.'));
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

// diagramsErrorOf builds the fixture fragment with an authored diagrams.json (#276) and returns the error ('' when
// it passes) and the built lessons.
async function buildWithDiagrams(diagrams) {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		writeFileSync(join(dir, 'x.json'), JSON.stringify(fragment(), null, 2));
		writeFileSync(join(dir, 'diagrams.json'), JSON.stringify({ version: 1, diagrams }, null, 2));
		try {
			await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS });
			return { error: '', lessons: JSON.parse(readFileSync(join(dir, 'lessons.json'), 'utf8')) };
		} catch (err) {
			return { error: err.message, lessons: null };
		}
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
}

test('merges authored diagrams into their examples (#276)', async () => {
	const { error, lessons } = await buildWithDiagrams({
		'l1-1': [
			['我', 'subject'],
			['是', 'predicate'],
			['学生', 'object']
		]
	});
	assert.equal(error, '');
	assert.deepEqual(lessons.lessons[0].examples[0].diagram, [
		{ text: '我', role: 'subject' },
		{ text: '是', role: 'predicate' },
		{ text: '学生', role: 'object' }
	]);
	assert.equal('diagram' in lessons.lessons[0].examples[1], false);
});

for (const [name, diagrams, want] of [
	['an unknown example', { 'zz-1': [['我是学生', 'other']] }, /zz-1.*not an example/],
	['parts that do not cover the text', { 'l1-1': [['我', 'subject'], ['是', 'predicate']] }, /l1-1.*cover/],
	['an unknown role', { 'l1-1': [['我', 'subject'], ['是', 'verb'], ['学生', 'object']] }, /l1-1.*role/],
	['a malformed part', { 'l1-1': [['我', 'subject', 'x'], ['是学生', 'predicate']] }, /l1-1.*\[text, role\]/]
]) {
	test(`rejects a diagram with ${name}`, async () => {
		const { error } = await buildWithDiagrams(diagrams);
		assert.match(error, want);
	});
}

// deFragment is a valid German fragment: no readings, whole-word gaps.
const deExample = (id, contrast = false) => ({
	id,
	text: contrast ? 'Ich habe keinen Hund.' : 'Ich bin müde.',
	translation: 'prijevod',
	focus: contrast ? 'keinen' : 'bin',
	distractors: contrast ? ['kein', 'keine'] : ['bist', 'ist'],
	contrast,
	kinds: ['similar', 'clearly-wrong']
});
const deFragment = (mutate = (e) => e) => ({
	level: { id: 'x' },
	rows: [
		{
			row: 1,
			label: 'label one',
			lesson: {
				...lesson('l1'),
				examples: [deExample('l1-1'), deExample('l1-2'), deExample('l1-3'), deExample('l1-4', true)].map(mutate)
			}
		}
	]
});

async function deErrorOf(frag) {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		writeFileSync(join(dir, 'x.json'), JSON.stringify(frag, null, 2));
		try {
			await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS, pack: PACKS.de });
			return { error: '', lessons: JSON.parse(readFileSync(join(dir, 'lessons.json'), 'utf8')) };
		} catch (err) {
			return { error: err.message, lessons: null };
		}
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
}

test('DE_LEVELS is the four CEFR levels, and the de pack has no level badge', async () => {
	assert.deepEqual(
		DE_LEVELS.map((l) => l.id),
		['a1', 'a2', 'b1', 'b2']
	);
	assert.equal(PACKS.de.levels, DE_LEVELS);
	const { error, lessons } = await deErrorOf(deFragment());
	assert.equal(error, '');
	assert.deepEqual(lessons.levels[0].schemeLevels, []);
	assert.equal('reading' in lessons.lessons[0].examples[0], false);
});

test('the de pack refuses a reading and a focus cut out of a word', async () => {
	const withReading = await deErrorOf(deFragment((e) => ({ ...e, reading: 'x' })));
	assert.match(withReading.error, /reading: this pack has no readings/);
	const partWord = await deErrorOf(deFragment((e) => (e.contrast ? { ...e, focus: 'Hun', distractors: ['Kat', 'Mau'] } : e)));
	assert.match(partWord.error, /is part of a word in text, want whole words/);
});

test('wholeWords: letters next to the focus or at its edges fail', () => {
	assert.equal(wholeWords('Ich habe keinen Hund.', 'keinen'), true);
	assert.equal(wholeWords('Ich habe keinen Hund.', 'ein'), false);
	assert.equal(wholeWords('Weil ich müde bin, schlafe ich.', 'Weil'), true);
	assert.equal(wholeWords('Ich bin müde.', 'müde.'), false);
	assert.equal(wholeWords('Ich lerne heute, und du?', 'lerne heute'), true);
	assert.equal(wholeWords('Straße', 'Straße'), true);
});

// ruFragment is a valid Russian fragment: plain text, the stressed sentence as the reading (U+0301 after the
// stressed vowel), whole-word gaps and no word-order exercise (Russian word order is free).
const ruExample = (id, contrast = false) => ({
	id,
	text: contrast ? 'Я живу в Москве.' : 'Это моя книга.',
	reading: contrast ? 'Я живу́ в Москве́.' : 'Э́то моя́ кни́га.',
	translation: 'translation',
	focus: contrast ? 'в Москве' : 'книга',
	distractors: contrast ? ['в Москва', 'в Москву'] : ['книгу', 'книги'],
	noOrder: true,
	contrast,
	kinds: ['similar', 'clearly-wrong']
});
const ruFragment = (mutate = (e) => e, lessonMutate = (l) => l) => ({
	level: { id: 'x' },
	rows: [
		{
			row: 1,
			label: 'label one',
			lesson: lessonMutate({
				...lesson('l1'),
				examples: [ruExample('l1-1'), ruExample('l1-2'), ruExample('l1-3'), ruExample('l1-4', true)].map(mutate)
			})
		}
	]
});

async function ruBuild(frag, pack = PACKS.ru, extra = {}) {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		writeFileSync(join(dir, 'x.json'), JSON.stringify(frag, null, 2));
		try {
			await buildGrammarPack({ authoredDir: dir, outDir: dir, levels: FIXTURE_LEVELS, pack, ...extra });
			return { error: '', lessons: JSON.parse(readFileSync(join(dir, 'lessons.json'), 'utf8')) };
		} catch (err) {
			return { error: err.message, lessons: null };
		}
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
}

test('RU_LEVELS and RU_DE_LEVELS share their ids, and the Russian packs have no level badge', async () => {
	assert.deepEqual(
		RU_LEVELS.map((l) => l.id),
		RU_DE_LEVELS.map((l) => l.id)
	);
	assert.equal(RU_LEVELS[0].id, 'a1');
	assert.equal(PACKS.ru.dir, 'ru-grammar');
	assert.equal(PACKS['ru-de'].dir, 'ru-grammar-de');
	const { error, lessons } = await ruBuild(ruFragment());
	assert.equal(error, '');
	assert.deepEqual(lessons.levels[0].schemeLevels, []);
	assert.equal(lessons.lessons[0].examples[0].reading, 'Э́то моя́ кни́га.');
	assert.equal('sameAs' in lessons.lessons[0], false);
});

for (const [name, mutate, message] of [
	['a reading that is not the text with stress marks', (e) => ({ ...e, reading: 'Это моя книга!' }), /reading: without its stress marks it is not the text/],
	['a word of two vowels without a stress mark', (e) => ({ ...e, reading: 'Это моя́ кни́га.' }), /"Это" has no stress mark/],
	['a stress mark on a word with ё', (e) => ({ ...e, text: 'Это её книга.', reading: 'Э́то её́ кни́га.' }), /"её́" has ё and a stress mark/],
	['a stress mark on a one-vowel word', (e) => ({ ...e, text: 'Это мой дом.', reading: 'Э́то мо́й дом.', focus: 'мой', distractors: ['моя', 'моё'] }), /"мо́й" has one vowel and a stress mark/],
	['a stress mark after a consonant', (e) => ({ ...e, reading: 'Э́то моя́ кн́ига.' }), /"кн́ига" has a stress mark that is not on a vowel/],
	['three stress marks in one word', (e) => ({ ...e, text: 'Это молоко.', reading: 'Э́то мо́ло́ко́.', focus: 'молоко', distractors: ['молока', 'молоку'] }), /"мо́ло́ко́" has 3 stress marks/],
	['an example without noOrder', ({ noOrder, ...e }) => e, /noOrder: the word order of this language is free, want true/],
	['a stress mark in a distractor', (e) => ({ ...e, distractors: ['кни́гу', 'книги'] }), /distractors\[0\]: no stress marks/]
]) {
	test(`the ru pack rejects ${name}`, async () => {
		const { error } = await ruBuild(ruFragment(mutate));
		assert.match(error, message);
	});
}

test('the ru pack accepts an unstressed из-за, a hyphenated word with one mark and a stress mark in a key word is refused', async () => {
	const ok = await ruBuild(
		ruFragment((e) =>
			e.contrast ? e : { ...e, text: 'Из-за дождя мы дома.', reading: 'Из-за дождя́ мы до́ма.', focus: 'дома', distractors: ['домой', 'дом'] }
		)
	);
	assert.equal(ok.error, '');
	const hyphen = await ruBuild(
		ruFragment((e) => (e.contrast ? e : { ...e, text: 'Кто-нибудь знает?', reading: 'Кто́-нибудь зна́ет?', focus: 'знает', distractors: ['знаю', 'знаешь'] }))
	);
	assert.equal(hyphen.error, '');
	const words = await ruBuild(ruFragment(undefined, (l) => ({ ...l, words: ['кни́га'] })));
	assert.match(words.error, /words\[0\]: no stress marks/);
});

test('checkStress names each problem of a reading', () => {
	assert.equal(checkStress('Это моя книга.', 'Э́то моя́ кни́га.'), '');
	assert.equal(checkStress('Где ты?', 'Где ты?'), '');
	assert.match(checkStress('Это творог.', 'Э́то творо́́г.'), /not on a vowel/);
	assert.equal(checkStress('Он идёт домой.', 'Он идёт домо́й.'), '');
	// обо and передо lean on the next word and carry no mark.
	assert.equal(checkStress('Он думает обо мне, а она стоит передо мной.', 'Он ду́мает обо мне, а она́ стои́т передо мной.'), '');
	// Two marks are a variant stress (тво́ро́г), allowed.
	assert.equal(checkStress('Это творог.', 'Э́то тво́ро́г.'), '');
});

test('the ru-de pack teaches only lessons of ru-grammar, without naming them as sameAs', async () => {
	const { error, lessons } = await ruBuild(ruFragment(), PACKS['ru-de'], { twinLessons: new Set(['l1']) });
	assert.equal(error, '');
	assert.equal('sameAs' in lessons.lessons[0], false);
	const missing = await ruBuild(ruFragment(), PACKS['ru-de'], { twinLessons: new Set(['other']) });
	assert.match(missing.error, /l1: ru-grammar has no lesson "l1"/);
	const unchecked = await ruBuild(ruFragment(), PACKS['ru-de']);
	assert.match(unchecked.error, /ru-grammar-de: the lessons of ru-grammar are needed/);
});

// The European Portuguese packs (#740): pt-grammar (English) and pt-grammar-de (German).
const ptExample = (id, contrast = false) => ({
	id,
	text: contrast ? 'Não me chamo Ana.' : 'Chamo-me Ana.',
	translation: contrast ? 'My name is not Ana.' : 'My name is Ana.',
	focus: contrast ? 'me chamo' : 'Chamo-me',
	distractors: contrast ? ['chamo-me', 'chamo me'] : ['Me chamo', 'Chamo'],
	noOrder: false,
	contrast,
	kinds: ['similar', 'clearly-wrong']
});
const ptFragment = (mutate = (e) => e) => ({
	level: { id: 'x' },
	rows: [
		{
			row: 1,
			label: 'label one',
			lesson: {
				...lesson('l1'),
				examples: [ptExample('l1-1'), ptExample('l1-2'), ptExample('l1-3'), ptExample('l1-4', true)].map(mutate)
			}
		}
	]
});

test('PT_LEVELS and PT_DE_LEVELS share their ids, the Portuguese packs have no level badge, and a reading is optional', async () => {
	assert.deepEqual(
		PT_LEVELS.map((l) => l.id),
		PT_DE_LEVELS.map((l) => l.id)
	);
	assert.equal(PT_LEVELS[0].id, 'sounds');
	assert.deepEqual(
		PT_LEVELS.map((l) => l.id),
		['sounds', 'a1', 'a2', 'b1']
	);
	assert.equal(PACKS.pt.dir, 'pt-grammar');
	assert.equal(PACKS['pt-de'].dir, 'pt-grammar-de');
	const { error, lessons } = await ruBuild(
		ptFragment((e) => (e.id === 'l1-1' ? { ...e, reading: '/ˈʃɐmu mɨ ˈɐnɐ/' } : e)),
		PACKS.pt
	);
	assert.equal(error, '');
	assert.deepEqual(lessons.levels[0].schemeLevels, []);
	assert.equal(lessons.lessons[0].examples[0].reading, '/ˈʃɐmu mɨ ˈɐnɐ/');
	assert.equal('reading' in lessons.lessons[0].examples[1], false);
	assert.equal(lessons.lessons[0].examples[0].noOrder, false);
	assert.equal('sameAs' in lessons.lessons[0], false);
});

for (const [name, mutate, message] of [
	['an IPA reading without slashes', (e) => ({ ...e, reading: 'ˈʃɐmu mɨ ˈɐnɐ' }), /reading: .*between slashes/],
	['a reading in spelling, not IPA', (e) => ({ ...e, reading: '/chamo-me Ana/' }), /reading: "c" is not a symbol of the Portuguese IPA/],
	['a capital letter in an IPA reading', (e) => ({ ...e, reading: '/ˈʃɐmu mɨ ˈAnɐ/' }), /reading: "A" is not a symbol/],
	['an example that does not say whether another word order is correct', ({ noOrder, ...e }) => e, /noOrder: say whether/],
	['a one-letter gap inside other words', (e) => (e.contrast ? e : { ...e, text: 'O Pedro e a Ana.', focus: 'e', distractors: ['é', 'a'] }), /focus: "e" occurs/]
]) {
	test(`the pt pack rejects ${name}`, async () => {
		const { error } = await ruBuild(ptFragment(mutate), PACKS.pt);
		assert.match(error, message);
	});
}

test('checkIpa accepts nasal vowels, glides, linking and secondary stress', () => {
	assert.equal(checkIpa('/ɐ̃ ˈmɐ̃w̃/'), '');
	assert.equal(checkIpa('/uz‿ɐˈmiɡuʃ/'), '');
	assert.equal(checkIpa('/ˌɐ̃tiˈɡu/'), '');
	assert.equal(checkIpa('/ˈpɐ̃j̃ʃ/'), '');
	assert.equal(checkIpa('/ˈpõj̃ʃ/'), '');
	assert.match(checkIpa('/ˈpão/'), /"ã" is not a symbol/);
});

test('the pt-de pack teaches only lessons of pt-grammar, without naming them as sameAs', async () => {
	const { error, lessons } = await ruBuild(ptFragment(), PACKS['pt-de'], { twinLessons: new Set(['l1']) });
	assert.equal(error, '');
	assert.equal('sameAs' in lessons.lessons[0], false);
	const missing = await ruBuild(ptFragment(), PACKS['pt-de'], { twinLessons: new Set(['other']) });
	assert.match(missing.error, /l1: pt-grammar has no lesson "l1"/);
});

// The Korean packs (#209, K14): ko-grammar (English) and ko-grammar-de (German).
const koExample = (id, contrast = false) => ({
	id,
	text: contrast ? '저는 학생이 아니에요.' : '저는 학생이에요.',
	translation: contrast ? 'I am not a student.' : 'I am a student.',
	focus: contrast ? '아니에요' : '학생이에요',
	distractors: contrast ? ['아니예요', '이에요'] : ['학생예요', '학생이요'],
	noOrder: true,
	contrast,
	kinds: ['similar', 'clearly-wrong']
});
const koFragment = (mutate = (e) => e) => ({
	level: { id: 'x' },
	rows: [
		{
			row: 1,
			label: 'label one',
			lesson: {
				...lesson('l1'),
				examples: [koExample('l1-1'), koExample('l1-2'), koExample('l1-3'), koExample('l1-4', true)].map(mutate)
			}
		}
	]
});

test('KO_LEVELS and KO_DE_LEVELS share their ids, the Korean packs have no level badge, and a Hangul pronunciation is optional', async () => {
	assert.deepEqual(
		KO_LEVELS.map((l) => l.id),
		KO_DE_LEVELS.map((l) => l.id)
	);
	assert.deepEqual(
		KO_LEVELS.map((l) => l.id),
		['level-1', 'level-2', 'level-3', 'level-4']
	);
	assert.equal(PACKS.ko.dir, 'ko-grammar');
	assert.equal(PACKS['ko-de'].dir, 'ko-grammar-de');
	const { error, lessons } = await ruBuild(
		koFragment((e) => (e.id === 'l1-1' ? { ...e, reading: '저는 학쌩이에요.' } : e)),
		PACKS.ko
	);
	assert.equal(error, '');
	assert.deepEqual(lessons.levels[0].schemeLevels, []);
	assert.equal(lessons.lessons[0].examples[0].reading, '저는 학쌩이에요.');
	assert.equal('reading' in lessons.lessons[0].examples[1], false);
});

for (const [name, mutate, message] of [
	['a pronunciation equal to the text', (e) => ({ ...e, reading: e.text }), /reading: is the text itself/],
	['a pronunciation in Latin letters', (e) => ({ ...e, reading: 'jeoneun hakssaeng-ieyo.' }), /reading: "j" is not a Hangul syllable/],
	['a pronunciation without the sentence punctuation', (e) => ({ ...e, reading: '저는 학쌩이에요' }), /reading: its punctuation/],
	['an example with a fixed word order', (e) => ({ ...e, noOrder: false }), /noOrder: .*free/]
]) {
	test(`the ko pack rejects ${name}`, async () => {
		const { error } = await ruBuild(koFragment(mutate), PACKS.ko);
		assert.match(error, message);
	});
}

test('checkPron accepts Hangul with the text punctuation and refuses jamo', () => {
	assert.equal(checkPron('못 해요.', '모태요.'), '');
	assert.match(checkPron('좋아요?', '조아요.'), /punctuation/);
	assert.match(checkPron('학교', '학ㄲ요'), /"ㄲ" is not a Hangul syllable/);
});

test('the ko-de pack teaches only lessons of ko-grammar', async () => {
	const { error } = await ruBuild(koFragment(), PACKS['ko-de'], { twinLessons: new Set(['l1']) });
	assert.equal(error, '');
	const missing = await ruBuild(koFragment(), PACKS['ko-de'], { twinLessons: new Set(['other']) });
	assert.match(missing.error, /l1: ko-grammar has no lesson "l1"/);
});

// The sounds-and-spelling lessons (#738): the Portuguese packs' first level, each lesson tagged pronunciation and
// every example with its IPA.
const soundsFragment = (mutateLesson = (l) => l) => ({
	level: { id: 'sounds' },
	rows: [
		{
			row: 1,
			label: 'label one',
			lesson: mutateLesson({
				...lesson('s1'),
				level: 'sounds',
				tags: ['pronunciation'],
				examples: ['s1-1', 's1-2', 's1-3', 's1-4'].map((id, i) => ({
					id,
					text: 'o pão',
					reading: '/u ˈpɐ̃w̃/',
					translation: 'the bread',
					focus: 'pão',
					distractors: ['pao', 'pam'],
					noOrder: true,
					contrast: i === 3,
					kinds: ['similar', 'clearly-wrong']
				}))
			})
		}
	]
});
async function soundsBuild(frag, pack = PACKS.pt) {
	const dir = mkdtempSync(join(tmpdir(), 'grammar-'));
	try {
		writeFileSync(join(dir, 'sounds.json'), JSON.stringify(frag, null, 2));
		const levels = [{ id: 'sounds', name: 'Sounds', schemeLevel: '', rows: 1 }];
		try {
			await buildGrammarPack({ authoredDir: dir, outDir: dir, levels, pack, twinLessons: new Set(['s1']) });
			return { error: '', lessons: JSON.parse(readFileSync(join(dir, 'lessons.json'), 'utf8')) };
		} catch (err) {
			return { error: err.message, lessons: null };
		}
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
}

test('a sounds lesson keeps its pronunciation tag and its IPA in lessons.json', async () => {
	const { error, lessons } = await soundsBuild(soundsFragment());
	assert.equal(error, '');
	assert.deepEqual(lessons.lessons[0].tags, ['pronunciation']);
	assert.equal(lessons.lessons[0].examples[0].reading, '/u ˈpɐ̃w̃/');
	const de = await soundsBuild(soundsFragment(), PACKS['pt-de']);
	assert.equal(de.error, '');
});

for (const [name, mutate, message] of [
	['a sounds lesson without the pronunciation tag', ({ tags, ...l }) => l, /tags: a lesson of level "sounds" is tagged pronunciation/],
	['a sounds example without IPA', (l) => ({ ...l, examples: l.examples.map(({ reading, ...e }, i) => (i === 0 ? e : { ...e, reading })) }), /examples\[0\]\.reading: is required/],
	['a tag that is not a lowercase id', (l) => ({ ...l, tags: ['pronunciation', 'Sounds'] }), /tags\[1\]: "Sounds" is not a tag/],
	['a tag listed twice', (l) => ({ ...l, tags: ['pronunciation', 'pronunciation'] }), /tags\[1\]: "pronunciation" is listed twice/]
]) {
	test(`the pt pack rejects ${name}`, async () => {
		const { error } = await soundsBuild(soundsFragment(mutate));
		assert.match(error, message);
	});
}

test('a pronunciation lesson outside the sounds level is refused', async () => {
	const { error } = await ruBuild(
		{
			...ptFragment(),
			rows: ptFragment().rows.map((r) => ({ ...r, lesson: { ...r.lesson, tags: ['pronunciation'] } }))
		},
		PACKS.pt
	);
	assert.match(error, /tags: a pronunciation lesson belongs to level "sounds"/);
});

// The Malay pack (#210): Malay explained in English, its own IPA symbols.
test('the ms pack is ms-grammar with a sounds level and the Malay IPA', () => {
	assert.equal(PACKS.ms.dir, 'ms-grammar');
	assert.deepEqual(
		MS_LEVELS.map((l) => l.id),
		['sounds', 'a1', 'a2', 'b1']
	);
	assert.equal(PACKS.ms.soundsLevel, 'sounds');
	assert.equal(PACKS.ms.ipaCheck, checkMsIpa);
	assert.equal(checkMsIpa('/ˈsaja ˈmakan ˈnasi/'), '');
	assert.equal(checkMsIpa('/ˈanaʔ ˈt͡ʃantiʔ/'), '');
	assert.equal(checkMsIpa('/bəˈsar/'), '');
	assert.match(checkMsIpa('/ˈcantik/'), /"c" is not a symbol/);
	assert.match(checkMsIpa('saya'), /between slashes/);
	assert.match(checkMsIpa('/ɐ̃/'), /not a symbol/);
});

// The Lithuanian pack (#206): Lithuanian explained in English, plain spelling everywhere, a stated word order.
const ltExample = (id, contrast = false) => ({
	id,
	text: contrast ? 'Aš neturiu brolio.' : 'Aš turiu brolį.',
	translation: 'translation',
	focus: contrast ? 'brolio' : 'brolį',
	distractors: contrast ? ['brolį', 'broliui'] : ['brolis', 'broliui'],
	contrast,
	noOrder: true,
	kinds: ['clearly-wrong']
});

const ltFragment = (mutate = (e) => e) => ({
	level: { id: 'x' },
	rows: [
		{
			row: 1,
			label: 'label one',
			lesson: {
				...lesson('l1'),
				examples: [ltExample('l1-1'), ltExample('l1-2'), ltExample('l1-3'), ltExample('l1-4', true)].map(mutate)
			}
		}
	]
});

test('the lt pack is lt-grammar with a sounds level, three levels and no badge', async () => {
	assert.equal(PACKS.lt.dir, 'lt-grammar');
	assert.equal(PACKS.lt.scheme, null);
	assert.deepEqual(
		LT_LEVELS.map((l) => l.id),
		['sounds', 'a1', 'a2', 'b1']
	);
	const { error } = await ruBuild(ltFragment(), PACKS.lt);
	assert.equal(error, '');
});

for (const [name, mutate, message] of [
	['an accent mark in the text', (e) => ({ ...e, text: e.text.replace('turiu', 'turiù') }), /text: no accent marks \(Lithuanian is written without them\)/],
	['an accent mark in a distractor', (e) => ({ ...e, distractors: ['brólis', 'broliui'] }), /no accent marks \(the gap is filled with plain text\)/],
	['a reading', (e) => ({ ...e, reading: 'Àš turiù brólį.' }), /reading: this pack has no readings/],
	['an example without noOrder', ({ noOrder, ...e }) => e, /noOrder/]
]) {
	test(`the lt pack rejects ${name}`, async () => {
		const { error } = await ruBuild(ltFragment(mutate), PACKS.lt);
		assert.match(error, message);
	});
}

for (const [name, mutate, message] of [
	['an accent mark in a key word', (l) => ({ ...l, words: ['brólis'] }), /lesson\.words\[0\]: no accent marks/],
	['an accent mark in a pattern line', (l) => ({ ...l, pattern: ['turė́ti + accusative'] }), /lesson\.pattern\[0\]: no accent marks/]
]) {
	test(`the lt pack rejects ${name}`, async () => {
		const frag = ltFragment();
		frag.rows[0].lesson = mutate(frag.rows[0].lesson);
		const { error } = await ruBuild(frag, PACKS.lt);
		assert.match(error, message);
	});
}

// The English packs (E5): British English explained in German (en-de) and in Croatian (en-hr, the same lessons), a
// sounds level with the British IPA, whole-word gaps and a stated word order.
const enExample = (id, contrast = false) => ({
	id,
	text: contrast ? "She doesn't work here." : 'She works in London.',
	translation: 'translation',
	focus: contrast ? "doesn't" : 'works',
	distractors: contrast ? ["don't", 'not'] : ['work', 'working'],
	contrast,
	noOrder: false,
	kinds: ['similar', 'clearly-wrong']
});

const enFragment = (mutate = (e) => e) => ({
	level: { id: 'x' },
	rows: [
		{
			row: 1,
			label: 'label one',
			lesson: {
				...lesson('l1'),
				examples: [enExample('l1-1'), enExample('l1-2'), enExample('l1-3'), enExample('l1-4', true)].map(mutate)
			}
		}
	]
});

test('the en packs are en-grammar-de and its Croatian twin, with a sounds level and four levels', async () => {
	assert.equal(PACKS['en-de'].dir, 'en-grammar-de');
	assert.equal(PACKS['en-hr'].dir, 'en-grammar-hr');
	assert.equal(PACKS['en-hr'].twin, 'en-grammar-de');
	for (const levels of [EN_DE_LEVELS, EN_HR_LEVELS]) {
		assert.deepEqual(
			levels.map((l) => l.id),
			['sounds', 'a1', 'a2', 'b1', 'b2']
		);
	}
	assert.deepEqual(
		EN_DE_LEVELS.map((l) => l.rows),
		EN_HR_LEVELS.map((l) => l.rows)
	);
	assert.equal(PACKS['en-de'].ipaCheck, checkEnIpa);
	const { error } = await ruBuild(enFragment(), PACKS['en-de']);
	assert.equal(error, '');
});

for (const [name, mutate, message] of [
	['a gap that is part of a word', (e) => (e.contrast ? e : { ...e, focus: 'work', distractors: ['wor', 'working'] }), /whole word/],
	['an example without noOrder', ({ noOrder, ...e }) => e, /noOrder/]
]) {
	test(`the en-de pack rejects ${name}`, async () => {
		const { error } = await ruBuild(enFragment(mutate), PACKS['en-de']);
		assert.match(error, message);
	});
}

// twinOf is en-grammar-de's lesson l1 as lessons.json keeps it (no contrast, no kinds), after mutate.
const twinOf = (mutate = (e) => e) => {
	const { examples, ...rest } = enFragment().rows[0].lesson;
	return new Map([['l1', { ...rest, examples: examples.map(({ contrast, kinds, ...e }) => mutate(e)) }]]);
};

test('the en-hr pack teaches only lessons of en-grammar-de, with the same English', async () => {
	const { error } = await ruBuild(enFragment(), PACKS['en-hr'], { twinLessons: twinOf() });
	assert.equal(error, '');
	const missing = await ruBuild(enFragment(), PACKS['en-hr'], { twinLessons: new Map([['other', {}]]) });
	assert.match(missing.error, /l1: en-grammar-de has no lesson "l1"/);
	const translation = await ruBuild(enFragment(), PACKS['en-hr'], { twinLessons: twinOf((e) => ({ ...e, translation: 'prijevod' })) });
	assert.equal(translation.error, '');
});

for (const [field, mutate] of [
	['text', (e) => ({ ...e, text: e.text.replace('London', 'Leeds') })],
	['distractors', (e) => ({ ...e, distractors: [...e.distractors].reverse() })],
	['noOrder', (e) => ({ ...e, noOrder: !e.noOrder })]
]) {
	test(`the en-hr pack refuses an example whose ${field} differs from en-grammar-de`, async () => {
		const { error } = await ruBuild(enFragment(), PACKS['en-hr'], { twinLessons: twinOf(mutate) });
		assert.match(error, new RegExp(`l1\\.examples\\[0\\]\\.${field}: differs from en-grammar-de`));
	});
}

test('checkEnIpa takes the British IPA of the English dictionary', () => {
	assert.equal(checkEnIpa('/ðə ˈkæt sæt ɒn ðə mæt/'), '');
	assert.equal(checkEnIpa('/ˈfɑːɹ əˈweɪ/'), '');
	assert.equal(checkEnIpa('/ˈbɒt.l̩/'), '');
	assert.equal(checkEnIpa('/t͡ʃɜːt͡ʃ/'), '');
	assert.match(checkEnIpa('ðə kæt'), /between slashes/);
	assert.match(checkEnIpa('/kɑɚ/'), /"ɚ" is not a symbol/);
	assert.match(checkEnIpa('/cat/'), /"c" is not a symbol/);
});

test('the en-hr pack refuses other key words or another number of examples than en-grammar-de', async () => {
	const words = new Map([...twinOf()].map(([id, l]) => [id, { ...l, words: ['London'] }]));
	assert.match((await ruBuild(enFragment(), PACKS['en-hr'], { twinLessons: words })).error, /l1\.words: differs from en-grammar-de/);
	const fewer = new Map([...twinOf()].map(([id, l]) => [id, { ...l, examples: l.examples.slice(1) }]));
	assert.match((await ruBuild(enFragment(), PACKS['en-hr'], { twinLessons: fewer })).error, /l1: 4 examples, en-grammar-de has 3/);
	const bare = new Map([['l1', { id: 'l1' }]]);
	assert.match((await ruBuild(enFragment(), PACKS['en-hr'], { twinLessons: bare })).error, /are needed with their examples/);
});

// The Italian packs: it-grammar explained in English and its German twin it-grammar-de, the standard Italian IPA.
test('the it packs are it-grammar and its twin it-grammar-de with a sounds level and the Italian IPA', () => {
	assert.equal(PACKS.it.dir, 'it-grammar');
	assert.equal(PACKS['it-de'].dir, 'it-grammar-de');
	assert.equal(PACKS['it-de'].twin, 'it-grammar');
	assert.deepEqual(
		IT_LEVELS.map((l) => l.id),
		['sounds', 'a1', 'a2', 'b1']
	);
	assert.deepEqual(
		IT_DE_LEVELS.map((l) => [l.id, l.rows]),
		IT_LEVELS.map((l) => [l.id, l.rows])
	);
	assert.equal(PACKS.it.soundsLevel, 'sounds');
	assert.equal(PACKS.it.ipaCheck, checkItIpa);
	assert.equal(checkItIpa('/ˈpalla/'), '');
	assert.equal(checkItIpa('/ˈfiʎʎo ˈpitt͡sa ˈkjɛsa/'), '');
	assert.match(checkItIpa('/ˈcasa/'), /"c" is not a symbol/);
	assert.match(checkItIpa('palla'), /between slashes/);
});

const itExample = (id, contrast = false) => ({
	id,
	text: contrast ? 'Non ho un fratello.' : 'Ho un fratello.',
	translation: 'translation',
	focus: contrast ? 'Non' : 'Ho',
	distractors: contrast ? ['No', 'Mai'] : ['Hai', 'Ha'],
	contrast,
	noOrder: false,
	kinds: ['clearly-wrong']
});

const itFragment = (mutate = (e) => e) => ({
	level: { id: 'x' },
	rows: [
		{
			row: 1,
			label: 'label one',
			lesson: {
				...lesson('l1'),
				examples: [itExample('l1-1'), itExample('l1-2'), itExample('l1-3'), itExample('l1-4', true)].map(mutate)
			}
		}
	]
});

test('the it pack builds an example with a standard Italian IPA reading', async () => {
	const { error } = await ruBuild(
		itFragment((e) => ({ ...e, reading: '/ɔ un fraˈtɛllo/' })),
		PACKS.it
	);
	assert.equal(error, '');
});

for (const [name, mutate, message] of [
	['a spelling letter in a reading', (e) => ({ ...e, reading: '/ho un fraˈtɛllo/' }), /"h" is not a symbol of the Italian IPA/],
	['a reading without slashes', (e) => ({ ...e, reading: 'ɔ un fraˈtɛllo' }), /between slashes/],
	['an example without noOrder', ({ noOrder, ...e }) => e, /noOrder/]
]) {
	test(`the it pack rejects ${name}`, async () => {
		const { error } = await ruBuild(itFragment(mutate), PACKS.it);
		assert.match(error, message);
	});
}

// The French packs: fr-grammar explained in English and its German twin fr-grammar-de, the IPA of France.
test('the fr packs are fr-grammar and its twin fr-grammar-de with a sounds level and the French IPA', () => {
	assert.equal(PACKS.fr.dir, 'fr-grammar');
	assert.equal(PACKS['fr-de'].dir, 'fr-grammar-de');
	assert.equal(PACKS['fr-de'].twin, 'fr-grammar');
	assert.deepEqual(
		FR_LEVELS.map((l) => l.id),
		['sounds', 'a1', 'a2', 'b1']
	);
	assert.deepEqual(
		FR_DE_LEVELS.map((l) => [l.id, l.rows]),
		FR_LEVELS.map((l) => [l.id, l.rows])
	);
	assert.equal(PACKS.fr.soundsLevel, 'sounds');
	assert.equal(PACKS.fr.ipaCheck, checkFrIpa);
	assert.equal(checkFrIpa('/ʒə paʁl fʁɑ̃sɛ/'), '');
	assert.equal(checkFrIpa('/lez‿ɑ̃fɑ̃ sɔ̃ ɑ̃ vakɑ̃s/'), '');
	assert.equal(checkFrIpa('/ty ɛ ɥit/'), '');
	assert.match(checkFrIpa('/cat/'), /"c" is not a symbol/);
	assert.match(checkFrIpa('/ˈpaʁl/'), /"ˈ" is not a symbol/);
	assert.match(checkFrIpa('/paʁːl/'), /"ː" is not a symbol/);
	assert.match(checkFrIpa('/paʀl/'), /"ʀ" is not a symbol/);
	assert.match(checkFrIpa('paʁl'), /between slashes/);
	assert.match(checkFrIpa('/ã/'), /not a nasal vowel/);
	assert.match(checkFrIpa('/ɲ̃/'), /not a nasal vowel/);
	assert.match(checkFrIpa('/ /'), /not only spaces/);
	assert.match(checkFrIpa('/ . ‿/'), /not only spaces/);
});

const frExample = (id, contrast = false) => ({
	...itExample(id, contrast),
	text: contrast ? "Je n'ai pas de frère." : "J'ai un frère.",
	focus: contrast ? 'pas de' : "J'ai",
	distractors: contrast ? ['pas un', 'pas du'] : ['Je ai', "J'as"]
});

test('the fr pack builds an example with a French IPA reading', async () => {
	const fragment = itFragment((e) => ({ ...frExample(e.id, e.contrast), reading: '/ʒe ɛ̃ fʁɛʁ/' }));
	const { error } = await ruBuild(fragment, PACKS.fr);
	assert.equal(error, '');
});

test('the fr pack rejects a spelling letter in a reading', async () => {
	const fragment = itFragment((e) => ({ ...frExample(e.id, e.contrast), reading: '/ʒe ɛ̃ fʁɛr/' }));
	assert.match((await ruBuild(fragment, PACKS.fr)).error, /"r" is not a symbol of the French IPA/);
});

// A twin without a PACKS entry (scripts/grammar-twins.mjs): ko-grammar-hr is described by its authored/twin.json and
// keeps ko-grammar's rules, level ids and rows, with Croatian level names.
test('the committed twin ko-grammar-hr resolves to ko-grammar with its own level names', async () => {
	const { twinPack } = await import('./grammar-twins.mjs');
	const dataDir = join(import.meta.dirname, '..', 'plugins', 'data');
	const fail = (msg) => {
		throw new Error(msg);
	};
	const twin = await twinPack(PACKS, dataDir, 'ko-grammar-hr', fail);
	assert.equal(twin.dir, 'ko-grammar-hr');
	assert.equal(twin.twin, 'ko-grammar');
	assert.equal(twin.sameExamples, true);
	assert.equal(twin.pron, PACKS.ko.pron);
	assert.deepEqual(
		twin.levels.map((l) => [l.id, l.rows]),
		KO_LEVELS.map((l) => [l.id, l.rows])
	);
	assert.match(twin.levels[0].name, /^Razina 1/);
	assert.equal(await twinPack(PACKS, dataDir, 'ko-grammar', fail), null);
});

// ko-grammar-ja is the same kind of twin, with Japanese level names.
test('the committed twin ko-grammar-ja resolves to ko-grammar with its own level names', async () => {
	const { twinPack } = await import('./grammar-twins.mjs');
	const dataDir = join(import.meta.dirname, '..', 'plugins', 'data');
	const fail = (msg) => {
		throw new Error(msg);
	};
	const twin = await twinPack(PACKS, dataDir, 'ko-grammar-ja', fail);
	assert.equal(twin.dir, 'ko-grammar-ja');
	assert.equal(twin.twin, 'ko-grammar');
	assert.equal(twin.sameExamples, true);
	assert.deepEqual(
		twin.levels.map((l) => [l.id, l.rows]),
		KO_LEVELS.map((l) => [l.id, l.rows])
	);
	assert.match(twin.levels[0].name, /^レベル1/);
});

// ko-grammar-zh is the same kind of twin, with Chinese level names.
test('the committed twin ko-grammar-zh resolves to ko-grammar with its own level names', async () => {
	const { twinPack } = await import('./grammar-twins.mjs');
	const dataDir = join(import.meta.dirname, '..', 'plugins', 'data');
	const fail = (msg) => {
		throw new Error(msg);
	};
	const twin = await twinPack(PACKS, dataDir, 'ko-grammar-zh', fail);
	assert.equal(twin.dir, 'ko-grammar-zh');
	assert.equal(twin.twin, 'ko-grammar');
	assert.equal(twin.sameExamples, true);
	assert.deepEqual(
		twin.levels.map((l) => [l.id, l.rows]),
		KO_LEVELS.map((l) => [l.id, l.rows])
	);
	assert.match(twin.levels[0].name, /^第1级/);
});

// ko-grammar-es is the same kind of twin, with Spanish level names.
test('the committed twin ko-grammar-es resolves to ko-grammar with its own level names', async () => {
	const { twinPack } = await import('./grammar-twins.mjs');
	const dataDir = join(import.meta.dirname, '..', 'plugins', 'data');
	const fail = (msg) => {
		throw new Error(msg);
	};
	const twin = await twinPack(PACKS, dataDir, 'ko-grammar-es', fail);
	assert.equal(twin.dir, 'ko-grammar-es');
	assert.equal(twin.twin, 'ko-grammar');
	assert.equal(twin.sameExamples, true);
	assert.deepEqual(
		twin.levels.map((l) => [l.id, l.rows]),
		KO_LEVELS.map((l) => [l.id, l.rows])
	);
	assert.match(twin.levels[0].name, /^Nivel 1/);
});

// ko-grammar-ru is the same kind of twin, with Russian level names.
test('the committed twin ko-grammar-ru resolves to ko-grammar with its own level names', async () => {
	const { twinPack } = await import('./grammar-twins.mjs');
	const dataDir = join(import.meta.dirname, '..', 'plugins', 'data');
	const fail = (msg) => {
		throw new Error(msg);
	};
	const twin = await twinPack(PACKS, dataDir, 'ko-grammar-ru', fail);
	assert.equal(twin.dir, 'ko-grammar-ru');
	assert.equal(twin.twin, 'ko-grammar');
	assert.equal(twin.sameExamples, true);
	assert.deepEqual(
		twin.levels.map((l) => [l.id, l.rows]),
		KO_LEVELS.map((l) => [l.id, l.rows])
	);
	assert.match(twin.levels[0].name, /^Уровень 1/);
});

// The Chinese twins zh-grammar-de, zh-grammar-hr, zh-grammar-ja, zh-grammar-ko, zh-grammar-es and zh-grammar-ru keep zh-grammar's readings, level ids and rows, with their own
// level names.
test('the committed Chinese twins resolve to zh-grammar with their own level names', async () => {
	const { twinPack } = await import('./grammar-twins.mjs');
	const dataDir = join(import.meta.dirname, '..', 'plugins', 'data');
	const fail = (msg) => {
		throw new Error(msg);
	};
	for (const [dir, first] of [
		['zh-grammar-de', /^Stufe 1/],
		['zh-grammar-hr', /^Razina 1/],
		['zh-grammar-ja', /^レベル1/],
		['zh-grammar-ko', /^1단계/],
		['zh-grammar-es', /^Nivel 1/],
		['zh-grammar-ru', /^Уровень 1/]
	]) {
		const twin = await twinPack(PACKS, dataDir, dir, fail);
		assert.equal(twin.twin, 'zh-grammar');
		assert.equal(twin.readings, true);
		assert.deepEqual(
			twin.levels.map((l) => [l.id, l.rows]),
			LEVELS.map((l) => [l.id, l.rows])
		);
		assert.match(twin.levels[0].name, first);
	}
});

// The Japanese twin ja-grammar-de keeps ja-grammar's readings, level ids and rows, with its own level names.
test('the committed Japanese twin resolves to ja-grammar with its own level names', async () => {
	const { twinPack } = await import('./grammar-twins.mjs');
	const dataDir = join(import.meta.dirname, '..', 'plugins', 'data');
	const fail = (msg) => {
		throw new Error(msg);
	};
	const twin = await twinPack(PACKS, dataDir, 'ja-grammar-de', fail);
	assert.equal(twin.twin, 'ja-grammar');
	assert.equal(twin.readings, true);
	assert.deepEqual(
		twin.levels.map((l) => [l.id, l.rows]),
		JA_LEVELS.map((l) => [l.id, l.rows])
	);
	assert.match(twin.levels[0].name, /^Stufe N5/);
});

// The Japanese twins ja-grammar-hr, ja-grammar-zh, ja-grammar-ko, ja-grammar-es and ja-grammar-ru keep ja-grammar's readings, level ids and rows, with their own
// level names.
test('the committed Croatian, Chinese, Korean, Spanish and Russian Japanese twins resolve to ja-grammar with their own level names', async () => {
	const { twinPack } = await import('./grammar-twins.mjs');
	const dataDir = join(import.meta.dirname, '..', 'plugins', 'data');
	const fail = (msg) => {
		throw new Error(msg);
	};
	for (const [dir, first] of [
		['ja-grammar-hr', /^Razina N5/],
		['ja-grammar-zh', /^N5 · 入门/],
		['ja-grammar-ko', /^N5 · 첫 문장/],
		['ja-grammar-es', /^Nivel N5/],
		['ja-grammar-ru', /^Уровень N5/]
	]) {
		const twin = await twinPack(PACKS, dataDir, dir, fail);
		assert.equal(twin.twin, 'ja-grammar');
		assert.equal(twin.readings, true);
		assert.deepEqual(
			twin.levels.map((l) => [l.id, l.rows]),
			JA_LEVELS.map((l) => [l.id, l.rows])
		);
		assert.match(twin.levels[0].name, first);
	}
});
