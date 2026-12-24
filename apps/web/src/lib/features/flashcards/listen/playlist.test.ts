import { describe, expect, it } from 'vitest';
import { pickListenItems, type ListenCard } from './playlist';

const NOW = Date.parse('2026-12-24T12:00:00Z');

describe('pickListenItems', () => {
	it('plays due words first, soonest due first, then the ones due next', () => {
		const cards: ListenCard[] = [
			{ entryId: 1, due: '2026-12-25T00:00:00Z' },
			{ entryId: 2, due: '2026-12-20T00:00:00Z' },
			{ entryId: 3, due: '2026-12-24T11:00:00Z' }
		];
		expect(pickListenItems(cards, NOW)).toEqual([
			{ entryId: 2, due: true },
			{ entryId: 3, due: true },
			{ entryId: 1, due: false }
		]);
	});

	it('leaves out never reviewed, suspended and buried cards', () => {
		const cards: ListenCard[] = [
			{ entryId: 1, due: null },
			{ entryId: 2, due: '2026-12-20T00:00:00Z', suspended: true },
			{ entryId: 3, due: '2026-12-20T00:00:00Z', buried: true },
			{ entryId: 4, due: 'not a date' },
			{ entryId: 5, due: '2026-12-20T00:00:00Z' }
		];
		expect(pickListenItems(cards, NOW).map((i) => i.entryId)).toEqual([5]);
	});

	it('makes the cards of one entry and reading one word, at its soonest due', () => {
		const cards: ListenCard[] = [
			{ entryId: 7, written: '行', reading: 'xíng', due: '2026-12-26T00:00:00Z' },
			{ entryId: 7, written: '行', reading: ' xíng ', due: '2026-12-23T00:00:00Z' },
			{ entryId: 7, written: '行', reading: 'háng', due: '2026-12-22T00:00:00Z' }
		];
		expect(pickListenItems(cards, NOW)).toEqual([
			{ entryId: 7, written: '行', reading: 'háng', due: true },
			{ entryId: 7, written: '行', reading: 'xíng', due: true }
		]);
	});

	it('orders equal due instants by entry id and keeps at most max', () => {
		const due = '2026-12-20T00:00:00Z';
		const cards: ListenCard[] = [9, 3, 5].map((entryId) => ({ entryId, due }));
		expect(pickListenItems(cards, NOW, 2).map((i) => i.entryId)).toEqual([3, 5]);
		expect(pickListenItems(cards, NOW, 0)).toEqual([]);
	});
});
