import { describe, expect, it } from 'vitest';
import { collocationItems, parseDrillWords } from './items';

const answer = {
	words: [
		{
			id: 7,
			word: 'Entscheidung',
			language: 'de',
			collocations: [
				{
					phrase: 'eine Entscheidung treffen',
					partner: 'treffen',
					reading: '',
					meaning: '',
					choices: ['stellen', 'treffen', 'trinken', 'kochen']
				},
				{ phrase: 'eine falsche Entscheidung', partner: 'falsche', choices: ['falsche', 'offene', 'treuer'] },
				{ phrase: 'eine gute Entscheidung', partner: 'gute', choices: ['gute', 'gute', 'offene', 'treuer'] },
				{ phrase: 'Entscheidung fällen', partner: 'fällen', choices: ['a', 'b', 'c', 'd'] }
			]
		},
		{ id: 8, word: 'Haus', collocations: [] },
		{ id: -1, word: 'x', collocations: [] },
		{
			id: 9,
			word: '电话',
			language: 'zh',
			collocations: [
				{
					phrase: '打电话',
					partner: '打',
					reading: 'dǎ diànhuà',
					meaning: 'to call',
					choices: ['做', '打', '开', '看']
				}
			]
		}
	]
};

describe('parseDrillWords', () => {
	it('keeps phrases with four distinct choices holding the partner, and words with a phrase left', () => {
		const words = parseDrillWords(answer);
		expect(words.map((w) => [w.id, w.phrases.map((p) => p.phrase)])).toEqual([
			[7, ['eine Entscheidung treffen']],
			[9, ['打电话']]
		]);
	});

	it('reads a malformed answer as no words', () => {
		expect(parseDrillWords(null)).toEqual([]);
		expect(parseDrillWords({ words: 'x' })).toEqual([]);
	});
});

describe('collocationItems', () => {
	it('one item per phrase, keyed by the entry and the phrase (white space as _), the frame around the partner', () => {
		const items = collocationItems([...parseDrillWords(answer), ...parseDrillWords(answer)]);
		expect(items.map((i) => [i.key, i.data?.frame, i.data?.choices])).toEqual([
			['7:eine_Entscheidung_treffen', ['eine Entscheidung ', ''], ['stellen', 'treffen', 'trinken', 'kochen']],
			['9:打电话', ['', '电话'], ['做', '打', '开', '看']]
		]);
	});
});
