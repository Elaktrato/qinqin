import { describe, expect, it } from 'vitest';
import {
	mixNewWords,
	pickListenItems,
	sessionPlaylist,
	type ListenCard,
	type ListenItem,
	type NewWord
} from './playlist';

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

	it("makes an entry's cards one word, at its soonest due, with the reading its vocab card is pinned to", () => {
		const cards: ListenCard[] = [
			{ entryId: 7, written: '行', reading: ' háng ', due: '2026-12-26T00:00:00Z' },
			{ entryId: 7, written: '行', due: '2026-12-22T00:00:00Z' },
			{ entryId: 8, written: '人', due: '2026-12-23T00:00:00Z' }
		];
		expect(pickListenItems(cards, NOW)).toEqual([
			{ entryId: 7, written: '行', reading: 'háng', due: true },
			{ entryId: 8, written: '人', due: true }
		]);
	});

	it('orders equal due instants by entry id and keeps at most max', () => {
		const due = '2026-12-20T00:00:00Z';
		const cards: ListenCard[] = [9, 3, 5].map((entryId) => ({ entryId, due }));
		expect(pickListenItems(cards, NOW, 2).map((i) => i.entryId)).toEqual([3, 5]);
		expect(pickListenItems(cards, NOW, 0)).toEqual([]);
	});
});

describe('mixNewWords', () => {
	const rev = (id: number): ListenItem => ({ entryId: id, due: true });
	const nw = (id: number): NewWord => ({
		entryId: id,
		written: `n${id}`,
		deck: { id: 'd', name: 'D', source: 'course' }
	});
	const shape = (items: readonly ListenItem[]) =>
		items.map((i) => (i.fresh ? `${i.fresh.step === 'intro' ? '+' : '='}${i.entryId}` : String(i.entryId)));

	it('introduces every other place and hears each new word again three places later', () => {
		expect(shape(mixNewWords([1, 2, 3, 4, 5, 6].map(rev), [nw(10), nw(11)]))).toEqual([
			'+10',
			'1',
			'+11',
			'2',
			'=10',
			'3',
			'=11',
			'4',
			'5',
			'6'
		]);
	});

	it('plays new words alone when nothing is reviewed yet', () => {
		expect(shape(mixNewWords([], [nw(10), nw(11), nw(12)]))).toEqual(['+10', '+11', '+12', '=10', '=11', '=12']);
	});

	it('hears a new word again as soon as possible when the session ends early', () => {
		expect(shape(mixNewWords([rev(1)], [nw(10)]))).toEqual(['+10', '1', '=10']);
	});

	it('passes the pin on as the reading', () => {
		const [intro] = mixNewWords([], [{ ...nw(10), pin: 'x' }]);
		expect(intro.reading).toBe('x');
		expect(intro.due).toBe(false);
	});
});

describe('sessionPlaylist', () => {
	const rev = (id: number): ListenItem => ({ entryId: id, due: true });
	const nw = (id: number): NewWord => ({
		entryId: id,
		written: `n${id}`,
		deck: { id: 'd', name: 'D', source: 'course' }
	});

	it('gives the new words their places and fills the rest with reviewed words', () => {
		const list = sessionPlaylist({ reviewed: [1, 2, 3, 4, 5].map(rev), fresh: [nw(10), nw(11), nw(12)] }, 4, 3);
		const words = new Set(list.map((i) => i.entryId));
		expect(words).toEqual(new Set([10, 11, 12, 1]));
		expect(list).toHaveLength(7);
	});

	it('introduces no new word when the learner chose none', () => {
		const list = sessionPlaylist({ reviewed: [1, 2].map(rev), fresh: [nw(10)] }, 10, 0);
		expect(list.map((i) => i.entryId)).toEqual([1, 2]);
	});
});
