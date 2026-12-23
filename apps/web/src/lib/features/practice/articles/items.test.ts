import { describe, expect, it } from 'vitest';
import type { EntryBaseRow } from '#lib/api/types.ts';
import { articleItems, isRight } from './items';

function base(id: number, written: string, article?: string, glosses: string[] = []): EntryBaseRow {
	return {
		id,
		language: 'de',
		kind: 'word',
		written,
		readings:
			article === undefined ? [] : [{ type: 'article', value: article, plain: article.toLowerCase(), ord: 0 }],
		attrs: {},
		radicalId: null,
		glosses
	};
}

describe('articleItems', () => {
	const bases = new Map([
		[1, base(1, 'Haus', 'das Haus, die Häuser', ['kuća'])],
		[2, base(2, 'gehen')],
		[3, base(3, 'See', 'der/die See, die Seen')]
	]);

	it('keeps the nouns with an article line, in the order given', () => {
		const items = articleItems([3, 2, 1, 9], bases);
		expect(items.map((i) => i.key)).toEqual(['3', '1']);
		expect(items[1].data).toEqual({
			written: 'Haus',
			articles: ['das'],
			line: 'das Haus, die Häuser',
			gloss: 'kuća'
		});
		expect(items[0].data?.articles).toEqual(['der', 'die']);
	});

	it('takes either article of a noun with two genders', () => {
		const [see] = articleItems([3], bases);
		expect([isRight(see.data!, 'der'), isRight(see.data!, 'die'), isRight(see.data!, 'das')]).toEqual([
			true,
			true,
			false
		]);
	});
});
