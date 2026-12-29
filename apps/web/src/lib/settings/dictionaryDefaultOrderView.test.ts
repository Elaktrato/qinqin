import { describe, expect, it } from 'vitest';
import type { Dictionary } from '#lib/api/types.ts';
import { defaultOrderGroups, movedOrder } from './dictionaryDefaultOrderView';

const d = (id: number, language: string, extra: Partial<Dictionary> = {}) =>
	({
		id,
		name: `d${id}`,
		version: '1',
		license: '',
		attribution: '',
		packId: `p${id}`,
		language,
		...extra
	}) as Dictionary;

describe('defaultOrderGroups', () => {
	it('lists the languages with two or more server dictionaries, placed ones first', () => {
		const groups = defaultOrderGroups([
			d(1, 'zh'),
			d(2, 'zh', { defaultRank: 1 }),
			d(3, 'ja'),
			d(4, 'zh', { scope: 'personal' }),
			d(5, 'ja', { scope: 'group' })
		]);
		expect(groups).toHaveLength(1);
		expect(groups[0].language).toBe('zh');
		expect(groups[0].placed).toBe(true);
		expect(groups[0].dictionaries.map((x) => x.id)).toEqual([2, 1]);
	});

	it('says when no order is set', () => {
		expect(defaultOrderGroups([d(1, 'zh'), d(2, 'zh')])[0].placed).toBe(false);
	});
});

describe('movedOrder', () => {
	it('moves one dictionary, the index clamped', () => {
		const list = [d(1, 'zh'), d(2, 'zh'), d(3, 'zh')];
		expect(movedOrder(list, 3, 0)).toEqual([3, 1, 2]);
		expect(movedOrder(list, 1, 9)).toEqual([2, 3, 1]);
		expect(movedOrder(list, 7, 0)).toEqual([1, 2, 3]);
	});
});
