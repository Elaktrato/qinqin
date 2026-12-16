import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { fakeApi } from '#lib/testing/context.ts';
import { dataRow } from '#lib/testing/keyed.ts';
import { CARD_FILTERS_KEY, type SavedFilter } from './savedFilters';
import { SavedFiltersStore } from './savedFiltersStore.svelte';

const verbs: SavedFilter = { id: 'f1', name: 'Verbs', query: 'tag=verbs' };

const listed = (ws: number, filters: SavedFilter[]) => [
	dataRow({ key: CARD_FILTERS_KEY, workspaceId: ws, data: { filters } })
];

/** Lets the pending answers land. */
const settle = () => new Promise<void>((res) => setTimeout(res, 0));

describe('SavedFiltersStore.load', () => {
	it("reads the workspace's saved filters", async () => {
		const api = fakeApi({ 'GET /api/rows': listed(7, [verbs]) });
		const store = new SavedFiltersStore(api, () => 7);
		store.load(7);
		await settle();
		expect(store.list).toEqual([verbs]);
	});

	it('starts empty, and stays empty without a workspace', async () => {
		const api = fakeApi({ 'GET /api/rows': listed(7, [verbs]) });
		const store = new SavedFiltersStore(api, () => null);
		store.list = [verbs];
		store.load(null);
		expect(store.list).toEqual([]);
		await settle();
		expect(api).not.toHaveBeenCalled();
	});

	it('drops an answer for a workspace no longer shown', async () => {
		let current = 7;
		const api = fakeApi({ 'GET /api/rows': listed(7, [verbs]) });
		const store = new SavedFiltersStore(api, () => current);
		store.load(7);
		current = 8;
		await settle();
		expect(store.list).toEqual([]);
	});

	it('a failed read leaves the list empty', async () => {
		const api = fakeApi({
			'GET /api/rows': () => {
				throw new ApiError(500, '{}');
			}
		});
		const store = new SavedFiltersStore(api, () => 7);
		store.load(7);
		await settle();
		expect(store.list).toEqual([]);
	});
});

describe('SavedFiltersStore.store', () => {
	it('writes the whole list and follows it once stored', async () => {
		const api = fakeApi({ [`PUT /api/rows/${CARD_FILTERS_KEY}`]: null });
		const store = new SavedFiltersStore(api, () => 7);
		expect(await store.store(7, [verbs])).toBe('stored');
		expect(store.list).toEqual([verbs]);
		const [path, options] = api.mock.calls[0];
		expect(path).toBe(`/api/rows/${CARD_FILTERS_KEY}?workspace=7`);
		expect(options).toMatchObject({ method: 'PUT', body: { filters: [verbs] } });
	});

	it('keeps the list of the workspace shown when a write for another one lands', async () => {
		let current = 7;
		const api = fakeApi({ [`PUT /api/rows/${CARD_FILTERS_KEY}`]: () => void (current = 8) });
		const store = new SavedFiltersStore(api, () => current);
		expect(await store.store(7, [verbs])).toBe('stored');
		expect(store.list).toEqual([]);
	});

	it('a slow read that lands after a write does not replace the stored list', async () => {
		let answer!: (rows: unknown) => void;
		const nouns: SavedFilter = { id: 'f2', name: 'Nouns', query: 'tag=nouns' };
		const api = fakeApi({
			'GET /api/rows': () => new Promise((res) => (answer = res)),
			[`PUT /api/rows/${CARD_FILTERS_KEY}`]: null
		});
		const store = new SavedFiltersStore(api, () => 7);
		store.load(7);
		expect(await store.store(7, [verbs, nouns])).toBe('stored');
		answer(listed(7, [verbs]));
		await settle();
		expect(store.list).toEqual([verbs, nouns]);
	});

	it('stores nothing without a workspace', async () => {
		const api = fakeApi();
		const store = new SavedFiltersStore(api, () => null);
		expect(await store.store(null, [verbs])).toBe('no-workspace');
		expect(api).not.toHaveBeenCalled();
	});

	it('answers the error of a failed write and keeps the list', async () => {
		const api = fakeApi();
		const store = new SavedFiltersStore(api, () => 7);
		const result = await store.store(7, [verbs]);
		expect(result).toEqual({ error: expect.any(String) });
		expect(result).not.toEqual({ error: '' });
		expect(store.list).toEqual([]);
	});
});
