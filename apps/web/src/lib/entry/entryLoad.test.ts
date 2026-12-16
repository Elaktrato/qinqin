// The entry page's load (EntryLoad): the entry of an id with its load state, a late answer for an older id dropped,
// a 404 as not found, any other failure as an error, and the optional sections after the entry.
import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import type { Entry } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';
import { EntryLoad, type EntryLoadDeps, type EntryLoadState } from './entryLoad.svelte.ts';
import type { EntryExtras } from './extras';

const entry = (id: number, written = `w${id}`): Entry => ({ id, written }) as Entry;

/** A promise the test settles. */
function deferred<T>(): { promise: Promise<T>; resolve: (v: T) => void; reject: (e: unknown) => void } {
	let resolve!: (v: T) => void;
	let reject!: (e: unknown) => void;
	const promise = new Promise<T>((res, rej) => {
		resolve = res;
		reject = rej;
	});
	return { promise, resolve, reject };
}

function setup(over: Partial<EntryLoadDeps> = {}) {
	const states: EntryLoadState[] = [];
	const titles: string[] = [];
	const deps: EntryLoadDeps = {
		fetch: async (id) => entry(id),
		extras: async () => ({ chars: [], radicalWritten: '' }),
		ontitle: (w) => titles.push(w),
		onstate: (s) => states.push(s),
		...over
	};
	return { view: new EntryLoad(deps), states, titles };
}

describe('EntryLoad', () => {
	it('loads the entry, names it and says ready; the extras follow', async () => {
		const extras = deferred<EntryExtras>();
		const { view, states, titles } = setup({ extras: () => extras.promise });
		await view.load(5);
		expect(view.entry?.id).toBe(5);
		expect(view.loading).toBe(false);
		expect(states).toEqual(['loading', 'ready']);
		expect(titles).toEqual(['w5']);
		expect(view.radicalWritten).toBe('');
		extras.resolve({ chars: [{ id: 9 } as never], radicalWritten: '口' });
		await vi.waitFor(() => expect(view.radicalWritten).toBe('口'));
		expect(view.chars.map((c) => c.id)).toEqual([9]);
	});

	it('a load clears the previous entry, its sections and the picked character', async () => {
		const { view } = setup({ extras: async () => ({ chars: [{ id: 9 } as never], radicalWritten: '口' }) });
		await view.load(5);
		await vi.waitFor(() => expect(view.radicalWritten).toBe('口'));
		view.chosenChar = '故';
		const next = view.load(6);
		expect(view.entry).toBeNull();
		expect(view.chars).toEqual([]);
		expect(view.radicalWritten).toBe('');
		expect(view.chosenChar).toBeNull();
		expect(view.loading).toBe(true);
		await next;
	});

	it('a slow earlier answer never overwrites a newer entry', async () => {
		const slow = deferred<Entry>();
		const { view, titles } = setup({ fetch: (id) => (id === 1 ? slow.promise : Promise.resolve(entry(id))) });
		const first = view.load(1);
		await view.load(2);
		slow.resolve(entry(1));
		await first;
		expect(view.entry?.id).toBe(2);
		expect(view.loading).toBe(false);
		expect(titles).toEqual(['w2']);
	});

	it('the extras of an older entry are dropped', async () => {
		const extras = deferred<EntryExtras>();
		const { view } = setup({
			extras: (e) => (e.id === 1 ? extras.promise : Promise.resolve({ chars: [], radicalWritten: '' }))
		});
		await view.load(1);
		await view.load(2);
		extras.resolve({ chars: [], radicalWritten: '口' });
		await extras.promise;
		await Promise.resolve();
		expect(view.radicalWritten).toBe('');
	});

	it('a 404 is not found', async () => {
		const { view, states } = setup({ fetch: () => Promise.reject(new ApiError(404, 'gone')) });
		await view.load(5);
		expect(view.notFound).toBe(true);
		expect(view.error).toBe('');
		expect(view.loading).toBe(false);
		expect(states).toEqual(['loading', 'notfound']);
	});

	it('any other failure is an error the page shows', async () => {
		const { view, states } = setup({ fetch: () => Promise.reject(new Error('boom')) });
		await view.load(5);
		expect(view.error).toBe(t('entry.page.loadFailed'));
		expect(view.notFound).toBe(false);
		expect(states).toEqual(['loading', 'error']);
	});

	it('no id: not found, and a load in flight is dropped', async () => {
		const slow = deferred<Entry>();
		const { view, states } = setup({ fetch: () => slow.promise });
		const pending = view.load(5);
		view.none();
		slow.resolve(entry(5));
		await pending;
		expect(view.entry).toBeNull();
		expect(view.notFound).toBe(true);
		expect(view.loading).toBe(false);
		expect(states).toEqual(['loading', 'notfound']);
	});

	it('a saved edit replaces the entry and renames the page', async () => {
		const { view, titles } = setup();
		await view.load(5);
		view.saved(entry(5, 'edited'));
		expect(view.entry?.written).toBe('edited');
		expect(titles).toEqual(['w5', 'edited']);
	});
});
