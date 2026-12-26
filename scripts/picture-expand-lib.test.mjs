// Tests of the picture candidates for words without a picture: which pictures a word may get, how two teachers and an
// adjudicator pick one, and the manual.tsv rows the picks become.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { candidateIndex, candidatesFor, decidePick, MAX_CANDIDATES, pickRows, readPicks } from './picture-expand-lib.mjs';

const concepts = [
	{ pack: 'openmoji', id: '1F408', label: 'cat', tags: ['pet'], pos: 'noun', native: { de: { name: 'Katze', keywords: ['Haustier', 'Katze'] } } },
	{ pack: 'openmoji', id: '1F987', label: 'bat', tags: ['vampire'], pos: 'noun', native: { de: { name: 'Fledermaus', keywords: [] } } },
	{ pack: 'mulberry', id: 'cat', label: 'cat', tags: [], pos: 'noun', native: {} },
	{ pack: 'mulberry', id: 'eat_to', label: 'eat', tags: [], pos: 'verb', native: {} },
	{ pack: 'openmoji', id: '1F436', label: 'dog face', tags: ['pet'], pos: 'noun', native: {} }
];

test('candidatesFor ranks the native name, then the first gloss, OpenMoji before Mulberry, tags last', () => {
	const ix = candidateIndex(concepts, 'de');
	const got = candidatesFor({ forms: ['Katze'], senses: [['cat'], ['pet']] }, ix, 'de');
	assert.deepEqual(
		got.map((c) => [c.key, c.score, c.basis]),
		[
			['openmoji|1F408', 100, 'name'],
			['mulberry|cat', 90, 'gloss'],
			['openmoji|1F436', 40, 'tag']
		]
	);
});

test('candidatesFor folds case, keeps verbs to verb pictures and caps the list', () => {
	const ix = candidateIndex(concepts, 'de');
	assert.deepEqual(candidatesFor({ forms: ['katze'], senses: [] }, ix, 'de').map((c) => c.key), ['openmoji|1F408']);
	assert.deepEqual(candidatesFor({ forms: ['essen'], senses: [['to eat']] }, ix, 'de').map((c) => c.key), ['mulberry|eat_to']);
	assert.deepEqual(candidatesFor({ forms: ['Essen'], senses: [['eat']] }, ix, 'de'), []);
	const many = Array.from({ length: 10 }, (_, k) => ({ pack: 'openmoji', id: `X${k}`, label: 'thing', tags: [], pos: 'noun', native: {} }));
	assert.equal(candidatesFor({ forms: [], senses: [['thing']] }, candidateIndex(many, 'de'), 'de').length, MAX_CANDIDATES);
});

test('readPicks keeps picks of a listed candidate and nones, drops the rest', () => {
	const got = readPicks(
		[
			{ i: 1, v: 'pick', c: 2 },
			{ i: 2, v: 'none', r: 'abstract' },
			{ i: 3, v: 'pick', c: 9 },
			{ i: 4, v: 'pick' },
			{ i: 'x', v: 'none' },
			{ i: 5, v: 'maybe' }
		],
		new Map([
			[1, 2],
			[3, 2]
		])
	);
	assert.deepEqual([...got.keys()], [1, 2]);
	assert.deepEqual(got.get(2), { v: 'none', r: 'abstract' });
});

test('decidePick: agreement stands; a disagreement is the adjudicator’s; none is undecided', () => {
	assert.deepEqual(decidePick({ v: 'pick', c: 1 }, { v: 'pick', c: 1 }), { v: 'pick', c: 1, by: 'both' });
	assert.deepEqual(decidePick({ v: 'none' }, { v: 'none' }), { v: 'none', by: 'both' });
	assert.deepEqual(decidePick({ v: 'pick', c: 1 }, { v: 'pick', c: 2 }), { v: 'disputed' });
	assert.deepEqual(decidePick({ v: 'pick', c: 1 }, { v: 'none' }, { v: 'none' }), { v: 'none', by: 'adjudicator' });
	assert.deepEqual(decidePick({ v: 'pick', c: 1 }, { v: 'none' }, { v: 'pick', c: 3 }), { v: 'pick', c: 3, by: 'adjudicator' });
	assert.deepEqual(decidePick(undefined, { v: 'none' }), { v: 'undecided' });
});

test('pickRows turns picks into whole-word manual rows of the picked pack', () => {
	const item = (decision) => ({
		language: 'de',
		target: 'Katze',
		word: 'Katze',
		candidates: [
			{ key: 'openmoji|1F408', name: 'cat' },
			{ key: 'mulberry|cat', name: 'cat' }
		],
		decision
	});
	assert.deepEqual(pickRows([item({ v: 'pick', c: 2 }), item({ v: 'none' }), item({ v: 'pick', c: 5 })]), [
		{ pack: 'mulberry', language: 'de', target: 'Katze', sense: '0', concept: 'cat', note: 'pictures review: Katze = cat' }
	]);
	const ko = { ...item({ v: 'pick', c: 1 }), language: 'ko', target: 'krdict:1', word: '고양이' };
	assert.equal(pickRows([ko])[0].note, 'pictures review: cat');
});
