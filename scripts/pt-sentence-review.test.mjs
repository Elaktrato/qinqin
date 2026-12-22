import { strict as assert } from 'node:assert';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { itemLine, parseSample, readVerdicts, skipLine } from './sentence-review-lib.mjs';
import { TASK } from './pt-sentence-review.mjs';

// The review sample the Tatoeba tool writes from its Portuguese fixture (server/tools/tatoeba, TestPortugueseMatchesGolden).
const SAMPLE = readFileSync(new URL('../server/tools/tatoeba/testdata/portuguese/golden/reports/review-pt.tsv', import.meta.url), 'utf8');

test('parseSample reads the Portuguese review sample with one translation column a pack', () => {
	const { packs, items } = parseSample(SAMPLE);
	assert.deepEqual(packs, ['en', 'de']);
	assert.ok(items.length > 10);
	const lisbon = items.find((i) => i.id === 9500032);
	assert.equal(lisbon?.de, '', 'a sentence one pack does not show has an empty translation there');
	assert.ok(!items.some((i) => i.id === 9500041), 'a sentence the variety filter drops is not in the sample');
	const held = items.find((i) => i.key === 'fato|noun');
	assert.equal(held?.rank, 0, 'a held word (heldWords) is in the sample under rank 0');
});

test('itemLine tells the teachers the sentence has a held word, also under its other words', () => {
	const held = ', held: a word of this sentence has a meaning only Brazil uses; check that it is used in its European meaning';
	assert.equal(
		itemLine({ n: 1, rank: 0, key: 'fato|noun', word: 'fato', text: 'O fato é novo.', en: 'x', de: 'y' }, ['en', 'de']),
		`1 | word: fato (noun)${held} | O fato é novo. | en: x | de: y`
	);
	// Rules round 3: a sentence with a held word is in the sample under every word, never in a pack.
	const { items } = parseSample(SAMPLE);
	assert.deepEqual(
		items.filter((i) => i.id === 9500019).map((i) => `${i.rank} ${i.key}`),
		['0 fato|noun', '0 novo|adjective', '0 ser|verb']
	);
	assert.equal(
		itemLine({ n: 2, rank: 0, key: 'novo|adjective', word: 'novo', text: 'O fato é novo.', en: 'x', de: 'y' }, ['en', 'de']),
		`2 | word: novo (adjective)${held} | O fato é novo. | en: x | de: y`
	);
});

test('readVerdicts takes pt as the sentence scope of the Portuguese review, not ru', () => {
	const text = ['{"n": 1, "v": "skip", "s": "pt", "r": "Brazilian clitic placement"}', '{"n": 2, "v": "skip", "s": "ru", "r": "x"}'].join('\n');
	assert.deepEqual([...readVerdicts(text, 'pt')], [[1, { v: 'skip', s: 'pt', r: 'Brazilian clitic placement' }]]);
	assert.deepEqual([...readVerdicts(text)].map(([n]) => n), [2], 'the default stays Russian');
});

test('skipLine names the Portuguese sentence', () => {
	const it = { id: 9500036, key: 'como|adverb', word: 'como' };
	assert.equal(skipLine(it, { v: 'skip', s: 'pt', r: 'Brazilian' }, 'pt'), '9500036\t*\t*\tthe Portuguese sentence: Brazilian');
	assert.equal(skipLine(it, { v: 'skip', s: 'word', r: 'the verb' }, 'pt'), '9500036\tcomo|adverb\t*\tas an example of como: the verb');
	assert.equal(itemLine({ n: 1, key: 'como|adverb', word: 'como', text: 'Como te chamas?', en: 'x', de: 'y' }, ['en', 'de']), '1 | word: como (adverb) | Como te chamas? | en: x | de: y');
});

test('the task asks for European Portuguese and names the scopes the reader accepts', () => {
	for (const s of ['"pt"', '"en"', '"de"', '"word"', 'European Portuguese', 'before 1990', 'held']) assert.ok(TASK.includes(s), s);
});
