import { describe, expect, it } from 'vitest';
import { parseMalayDrills } from '../grammarData/malay';
import ms from '../grammarData/ms.json';
import { msBase } from '../grammarData/testing/msBase';
import { classifierItems, isRight, NUMBERS } from './items';

const data = parseMalayDrills(ms)!;

describe('classifierItems', () => {
	const bases = new Map([
		[1, msBase(1, 'kucing')],
		[2, msBase(2, 'baca')],
		[3, msBase(3, 'kucing')],
		[4, msBase(4, 'buku')]
	]);

	it('asks the listed nouns once each, in the order given', () => {
		expect(classifierItems([2, 3, 1, 4], bases, data).map((i) => i.key)).toEqual(['3', '4']);
	});

	it('offers the usual counting word and three the noun does not take, with a number', () => {
		for (const item of classifierItems([1, 4], bases, data)) {
			const d = item.data!;
			const noun = data.counted.get(d.noun)!;
			expect(d.answer).toBe(noun.classifiers[0]);
			expect(d.choices).toHaveLength(4);
			const words = d.choices.map((c) => c.word);
			expect(words.filter((w) => noun.classifiers.includes(w))).toEqual([d.answer]);
			expect(NUMBERS).toContain(d.number);
			expect(isRight(d, d.answer)).toBe(true);
			expect(
				isRight(
					d,
					words.find((w) => w !== d.answer)!
				)
			).toBe(false);
		}
	});

	it('never offers buah as wrong for a thing', () => {
		const things = [...data.counted.values()].filter(
			(n) => !n.classifiers.includes('orang') && !n.classifiers.includes('ekor')
		);
		const ids = things.map((_, i) => i + 10);
		const many = new Map(things.map((n, i) => [i + 10, msBase(i + 10, n.noun)]));
		for (const item of classifierItems(ids, many, data)) {
			if (item.data!.answer !== 'buah') expect(item.data!.choices.map((c) => c.word)).not.toContain('buah');
		}
	});
});
