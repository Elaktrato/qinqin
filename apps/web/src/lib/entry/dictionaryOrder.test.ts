import { describe, expect, it } from 'vitest';
import { DICTIONARY_ORDER_KEY, dictionaryOrder, orderByDictionary } from './dictionaryOrder';
import type { Workspace } from '#lib/api/types.ts';

const ws = (settings: Record<string, unknown>) => ({ id: 1, settings }) as unknown as Workspace;

describe('dictionaryOrder', () => {
	it('reads the person’s order of dictionary ids from the workspace (#397 writes it)', () => {
		expect(dictionaryOrder(ws({ [DICTIONARY_ORDER_KEY]: [7, 3, 7, -1, 2.5, 'x', 4] }))).toEqual([7, 3, 4]);
		expect(dictionaryOrder(ws({}))).toEqual([]);
		expect(dictionaryOrder(ws({ [DICTIONARY_ORDER_KEY]: 'nope' }))).toEqual([]);
		expect(dictionaryOrder(null)).toEqual([]);
	});
});

describe('orderByDictionary', () => {
	const groups = [{ dictionaryId: 1 }, { dictionaryId: 2 }, { dictionaryId: 3 }, { dictionaryId: 4 }];
	it('meanings follow the dictionary order setting; dictionaries it does not name keep the server order after', () => {
		expect(orderByDictionary(groups, [3, 1]).map((g) => g.dictionaryId)).toEqual([3, 1, 2, 4]);
	});
	it('without a setting the server order stays', () => {
		expect(orderByDictionary(groups, [])).toEqual(groups);
	});
});
