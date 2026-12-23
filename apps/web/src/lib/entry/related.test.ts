import { describe, expect, it } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import { relatedWords, wordsStartingWith } from './related';

const entry = {
	id: 1,
	language: 'ja',
	kind: 'word',
	written: '為る',
	readings: [],
	attrs: {},
	radicalId: null,
	badges: [],
	variants: [],
	sentences: [],
	senses: [],
	senseGroups: [
		{
			dictionaryId: 1,
			dictionaryName: 'J',
			packId: 'j',
			license: 'x',
			attribution: 'x',
			pos: [],
			tags: [],
			glosses: [],
			xrefs: ['為さる', 'する・為る']
		},
		{
			dictionaryId: 2,
			dictionaryName: 'K',
			packId: 'k',
			license: 'x',
			attribution: 'x',
			pos: [],
			tags: [],
			glosses: [],
			xrefs: ['為さる', '']
		}
	]
} as unknown as Entry;

describe('relatedWords (#104)', () => {
	it('parses xrefs, keeps the order, drops duplicates and the word itself', () => {
		expect(relatedWords(entry)).toEqual(['為さる', 'する']);
	});
	it('is empty without xrefs', () => {
		expect(relatedWords({ ...entry, senseGroups: [] } as Entry)).toEqual([]);
	});
});

describe('wordsStartingWith', () => {
	const hit = (written: string) => ({ written });

	it('keeps the words that start with the character, never the character itself, in order', () => {
		expect(wordsStartingWith([hit('故'), hit('故乡'), hit('事故'), hit('故事')], '故', 6)).toEqual([
			hit('故乡'),
			hit('故事')
		]);
	});

	it('stops at the maximum', () => {
		expect(wordsStartingWith([hit('故乡'), hit('故事'), hit('故意')], '故', 2).map((h) => h.written)).toEqual([
			'故乡',
			'故事'
		]);
	});
});
