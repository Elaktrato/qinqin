import { strict as assert } from 'node:assert';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { batches, decide, flagged, itemLine, mergeSkip, parseSample, readVerdicts, skipLine } from './ru-sentence-review-lib.mjs';

// The review sample the Tatoeba tool writes from its fixture (server/tools/tatoeba, TestRussianMatchesGolden).
const SAMPLE = readFileSync(new URL('../server/tools/tatoeba/testdata/russian/golden/reports/review-ru.tsv', import.meta.url), 'utf8');

test('parseSample reads the tool review sample with one translation column a pack', () => {
	const { packs, items } = parseSample(SAMPLE);
	assert.deepEqual(packs, ['en', 'de']);
	assert.ok(items.length > 10);
	assert.deepEqual(items[0], { n: 1, rank: 1, key: 'я|other', word: 'я', id: 9000024, text: 'Я пью.', en: "I'm drinking.", de: 'Ich trinke.' });
	const moscow = items.find((i) => i.id === 9000003);
	assert.equal(moscow.de, '', 'a sentence one pack does not show has an empty translation there');
	assert.throws(() => parseSample('rank\tkey\n'), /header/);
	assert.throws(() => parseSample('rank\tkey\tword\tid\ttext\ten\n1\tя|other\tя\tx\tЯ.\tI.\n'), /id/);
});

test('itemLine names the word, its part of speech and both translations', () => {
	const it = { n: 3, key: 'том|noun', word: 'том', text: 'Я читаю том.', en: "I'm reading a volume.", de: '' };
	assert.equal(itemLine(it, ['en', 'de']), "3 | word: том (noun) | Я читаю том. | en: I'm reading a volume. | de: (not in this pack)");
});

test('batches numbers groups from 1', () => {
	assert.deepEqual(
		batches([1, 2, 3, 4, 5], 2).map((b) => [b.n, b.items]),
		[
			[1, [1, 2]],
			[2, [3, 4]],
			[3, [5]]
		]
	);
});

test('readVerdicts keeps well-formed answers and drops the rest', () => {
	const got = readVerdicts(
		[
			'Here are my answers:',
			'```json',
			'{"n": 1, "v": "keep"}',
			'{"n": 2, "v": "skip", "s": "ru", "r": "  unnatural   word order "}',
			'{"n": 3, "v": "skip", "s": "fr", "r": "x"}',
			'{"n": 4, "v": "skip", "s": "en"}',
			'{"n": 5, "v": "maybe"}',
			'{not json',
			'```'
		].join('\n')
	);
	assert.deepEqual([...got], [
		[1, { v: 'keep' }],
		[2, { v: 'skip', s: 'ru', r: 'unnatural word order' }]
	]);
});

test('decide: two keeps keep, a skip goes to the adjudicator', () => {
	const keep = { v: 'keep' };
	const skip = { v: 'skip', s: 'en', r: 'wrong tense' };
	assert.deepEqual(decide(keep, keep, undefined), { v: 'keep', by: 'both' });
	assert.deepEqual(decide(keep, skip, undefined), { v: 'undecided' });
	assert.deepEqual(decide(skip, skip, keep), { v: 'keep', by: 'adjudicator' });
	assert.deepEqual(decide(keep, skip, skip), { ...skip, by: 'adjudicator' });
	assert.deepEqual(decide(undefined, keep, undefined), { v: 'undecided' });
	const items = [{ n: 1 }, { n: 2 }];
	assert.deepEqual(flagged(items, new Map([[1, keep]]), new Map([[2, skip]])), [{ n: 2 }]);
});

test('skipLine writes the scope as key and pack', () => {
	const it = { id: 9000005, key: 'том|noun', word: 'том' };
	assert.equal(skipLine(it, { v: 'skip', s: 'ru', r: 'odd' }), '9000005\t*\t*\tthe Russian sentence: odd');
	assert.equal(skipLine(it, { v: 'skip', s: 'de', r: 'wrong' }), '9000005\t*\tde\tthe German translation: wrong');
	assert.equal(skipLine(it, { v: 'skip', s: 'word', r: 'the\tname' }), '9000005\tтом|noun\t*\tas an example of том: the name');
});

test('mergeSkip adds new lines once and keeps the header', () => {
	const head = '# header\n9000001\t*\t*\told\n';
	const got = mergeSkip(head, ['9000001\t*\t*\tagain', '9000002\t*\ten\tnew', '9000002\t*\ten\tnew twice']);
	assert.equal(got.added, 1);
	assert.equal(got.text, head + '9000002\t*\ten\tnew\n');
	assert.equal(mergeSkip('# no newline', ['1\t*\t*\tx']).text, '# no newline\n1\t*\t*\tx\n');
});
