import assert from 'node:assert/strict';
import { cpSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { buildExam, checkItem, checkPaper, checkPinyin, grammarIndex, PackError, TYPES } from './build-exam-pack.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const pack = join(root, 'plugins/data/ja-exam-n1');

// docs/contracts/exam-packs/items.json: the Node build and the Go importer agree on every case.
test('items contract', () => {
	const { cases } = JSON.parse(readFileSync(join(root, 'docs/contracts/exam-packs/items.json'), 'utf8'));
	assert.ok(cases.length > 0);
	for (const c of cases) {
		let err = null;
		try {
			checkItem(structuredClone(c.item), c.level, null, c.choices ?? 4);
			checkPinyin(c.item, c.pinyin === true);
		} catch (e) {
			if (!(e instanceof PackError)) throw e;
			err = e;
		}
		assert.equal(err === null, c.valid, `${c.name}: ${err ? err.message : 'accepted'}`);
	}
});

test('the type list matches the Go one', () => {
	const go = readFileSync(join(root, 'server/internal/exampacks/format.go'), 'utf8');
	const goTypes = [...go.matchAll(/\{ID: "([a-z-]+)", Section: Section(\w+)/g)].map((m) => [
		m[1],
		m[2].toLowerCase()
	]);
	assert.deepEqual(
		TYPES.map((t) => [t.id, t.section]),
		goTypes
	);
});

for (const dir of [
	pack,
	join(root, 'plugins/data/ja-exam-n2'),
	join(root, 'plugins/data/ja-exam-n3'),
	join(root, 'plugins/data/ja-exam-n4'),
	join(root, 'plugins/data/ja-exam-n5'),
	...['hsk1', 'hsk2', 'hsk3', 'hsk4', 'hsk5', 'hsk6'].map((l) => join(root, `plugins/data/zh-exam-${l}`)),
	...['a1', 'a2', 'b1', 'b2'].map((l) => join(root, `plugins/data/de-exam-${l}`)),
	...['es', 'fr', 'it', 'en', 'ru'].flatMap((lang) =>
		['a1', 'a2', 'b1', 'b2'].map((l) => join(root, `plugins/data/${lang}-exam-${l}`))
	),
	join(root, 'plugins/data/ko-exam-topik1'),
	join(root, 'plugins/data/ko-exam-topik2')
]) {
	test(`the committed exam.json of ${dir.split('/').at(-1)} is what the build writes`, () => {
		const { text, warnings } = buildExam(dir, grammarIndex(root));
		assert.equal(readFileSync(join(dir, 'exam.json'), 'utf8'), text);
		assert.deepEqual(warnings, []);
	});
}

test('a CEFR paper takes vocabulary, grammar and reading, not writing', () => {
	const type = (t) => ({ type: t, items: 1, short: 0, instruction: { de: 'Wähle.' } });
	const paper = {
		level: 'a1',
		scoring: 'cefr',
		choices: 3,
		minutes: 40,
		shortMinutes: 15,
		types: [type('context'), type('grammar-form'), type('match-texts')]
	};
	checkPaper(structuredClone(paper), 'de');
	assert.throws(() => checkPaper({ ...paper, types: [...paper.types, type('write-character')] }, 'de'), /no writing/);
	assert.throws(() => checkPaper({ ...paper, scoring: 'goethe' }, 'de'), /scoring is jlpt, hsk, cefr or topik/);
	assert.throws(() => checkPaper({ ...paper, pinyin: true }, 'de'), /pinyin belongs to an hsk paper/);
});

test('a grammar lesson that does not exist is refused', () => {
	const lessons = grammarIndex(root);
	const item = {
		id: 'n1-grammar-form-0001',
		section: 'grammar',
		type: 'grammar-form',
		stem: '雨（　　）、行く。',
		choices: ['あ', 'い', 'う', 'え'],
		answer: 0,
		explanation: { en: 'Why.' },
		tests: { grammar: 'ja-grammar:n1-toareba' }
	};
	checkItem(structuredClone(item), 'n1', lessons);
	item.tests.grammar = 'ja-grammar:no-such-lesson';
	assert.throws(() => checkItem(item, 'n1', lessons), PackError);
});

test('an item in the wrong file, a repeated id and a repeated stem', () => {
	const dir = mkdtempSync(join(tmpdir(), 'exam-'));
	cpSync(pack, dir, { recursive: true });
	const file = join(dir, 'authored/context.json');
	const items = JSON.parse(readFileSync(file, 'utf8'));
	writeFileSync(file, JSON.stringify([...items, { ...items[0], id: 'n1-context-9999' }]));
	assert.match(buildExam(dir).warnings.join('\n'), /n1-context-9999: the same stem as n1-context-0001/);
	writeFileSync(file, JSON.stringify([...items, items[0]]));
	assert.throws(() => buildExam(dir), /id n1-context-0001 twice/);
	writeFileSync(
		file,
		JSON.stringify([{ ...items[0], id: 'n1-usage-0001', type: 'usage', section: 'vocab', stem: '手際' }])
	);
	assert.throws(() => buildExam(dir), /a usage item in context.json/);
});

test('a topik paper takes reading types only', () => {
	const paper = (type) => ({
		level: 'topik1',
		scoring: 'topik',
		minutes: 60,
		shortMinutes: 15,
		types: [{ type, items: 1, short: 1, instruction: { ko: '고르십시오.' } }]
	});
	assert.doesNotThrow(() => checkPaper(paper('blank'), 'ko'));
	assert.throws(() => checkPaper(paper('context'), 'ko'), PackError);
	assert.throws(() => checkPaper(paper('write-character'), 'ko'), PackError);
	assert.throws(() => checkPaper({ ...paper('blank'), scoring: 'TOPIK' }, 'ko'), PackError);
});
