import { describe, expect, it } from 'vitest';
import { parseMalayDrills } from '../grammarData/malay';
import ms from '../grammarData/ms.json';
import { msBase } from '../grammarData/testing/msBase';
import { affixItems, isRight } from './items';

const data = parseMalayDrills(ms)!;

describe('affixItems', () => {
	const bases = new Map([
		[1, msBase(1, 'baca')],
		[2, msBase(2, 'membaca')],
		[3, msBase(3, 'kucing')],
		[4, msBase(4, 'Tulis')]
	]);

	it('asks each sentence of a listed root once, found by the root or a prefixed form', () => {
		const items = affixItems([2, 1, 3, 4], bases, data);
		const baca = data.roots.get('baca')!;
		const tulis = data.roots.get('tulis')!;
		expect(items.map((i) => i.key)).toEqual([
			...baca.frames.map((_, i) => `2:${i}`),
			...tulis.frames.map((_, i) => `4:${i}`)
		]);
	});

	it('offers the answer and its three wrong forms in an order fixed by the item, the frame cut at its gap', () => {
		const [item] = affixItems([1], bases, data);
		const f = data.roots.get('baca')!.frames[0];
		expect([...item.data!.choices].sort()).toEqual([f.answer, ...f.wrong].sort());
		expect(affixItems([1], bases, data)[0].data!.choices).toEqual(item.data!.choices);
		expect(item.data!.frame.before + '___' + item.data!.frame.after).toBe(f.sentence);
		expect(isRight(item.data!, f.answer)).toBe(true);
		expect(isRight(item.data!, f.wrong[0])).toBe(false);
	});
});
