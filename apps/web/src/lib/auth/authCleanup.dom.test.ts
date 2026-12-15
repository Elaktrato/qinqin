import 'fake-indexeddb/auto';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { FakeCacheStorage } from '#lib/testing/fakeCaches.ts';
import { notifyUnauthorized } from '#lib/api/client.ts';
import { createAppContext, type AppContext } from '#lib/context/app.svelte.ts';
import { fakeDeps } from '#lib/testing/context.ts';
import { OfflineDB, type DictionaryRecord } from '#lib/offline/db.ts';

let fake: FakeCacheStorage;
let app: AppContext;
let stop: () => void;
async function seed(): Promise<void> {
	await fake.open('qinqin-api-v1-abc');
	await fake.open('qinqin-shell-x');
	localStorage.setItem('qinqin.pwa.prepared.1.7', '{}');
}
const empty = async () => (await fake.keys()).filter((n) => n.startsWith('qinqin-api-v'));

beforeEach(() => {
	fake = new FakeCacheStorage();
	vi.stubGlobal('caches', fake);
	vi.stubGlobal(
		'fetch',
		vi.fn(async () => new Response('', { status: 204 }))
	);
	localStorage.clear();
	app = createAppContext(fakeDeps(undefined, { local: () => localStorage, window: null }));
	stop = app.start();
});
afterEach(() => {
	vi.unstubAllGlobals();
	stop();
	app.dispose();
});

describe('saved API copies follow the session', () => {
	it('booting without a token deletes them and the receipts', async () => {
		await seed();
		await app.auth.loadMe();
		await vi.waitFor(async () => expect(await empty()).toEqual([]));
		expect(localStorage.getItem('qinqin.pwa.prepared.1.7')).toBeNull();
		expect(await fake.keys()).toEqual(['qinqin-shell-x']);
	});

	it('a 401 anywhere deletes them and the receipts', async () => {
		await seed();
		localStorage.setItem('qinqin.token', 'tok');
		notifyUnauthorized();
		await vi.waitFor(async () => expect(await empty()).toEqual([]));
		expect(localStorage.getItem('qinqin.pwa.prepared.1.7')).toBeNull();
	});

	it('logout deletes them and the receipts', async () => {
		await seed();
		localStorage.setItem('qinqin.token', 'tok');
		app.auth.logout();
		await vi.waitFor(async () => expect(await empty()).toEqual([]));
		expect(localStorage.getItem('qinqin.pwa.prepared.1.7')).toBeNull();
	});
});

describe('the lookup history recorder follows the session (#72)', () => {
	it('logout and a 401 drop its buffered lookups and copies', async () => {
		localStorage.setItem('qinqin.token', 'tok');
		app.auth.set({ token: 'tok', user: { id: 1, username: 'alice' } as never });
		const r = app.session!.lookups.recorder;
		r.note(3, { entryId: 7, source: 'reader' });
		expect(r.countOf(3, 7)).toBe(1);
		app.auth.logout();
		expect(r.countOf(3, 7)).toBe(0);
		localStorage.setItem('qinqin.token', 'tok');
		app.auth.set({ token: 'tok', user: { id: 1, username: 'alice' } as never });
		const next = app.session!.lookups.recorder;
		expect(next).not.toBe(r);
		next.note(3, { entryId: 8, source: 'reader' });
		notifyUnauthorized();
		expect(next.countOf(3, 8)).toBe(0);
		await next.flush();
		expect(vi.mocked(fetch).mock.calls.some(([u]) => String(u).includes('lookups'))).toBe(false);
	});
});

describe('the lookup recorder follows the signed-in user (#72 review)', () => {
	it('another user signing in (another tab, a token swap) drops the previous buffer', () => {
		app.auth.set({ token: 'a', user: { id: 1, username: 'alice' } as never });
		const r = app.session!.lookups.recorder;
		r.note(3, { entryId: 7, source: 'reader' });
		app.auth.set({ token: 'a', user: { id: 1, username: 'alice' } as never }); // same user: kept
		expect(r.countOf(3, 7)).toBe(1);
		app.auth.set({ token: 'b', user: { id: 2, username: 'bob' } as never });
		expect(r.countOf(3, 7)).toBe(0);
	});
});

describe('the offline dictionaries follow sign-out (#455, owner ruling 1)', () => {
	const rec = (id: number, scope: DictionaryRecord['scope'], userId: number | null): DictionaryRecord => ({
		id,
		packId: `p${id}`,
		name: `D${id}`,
		version: '1',
		language: 'zh',
		scope,
		groupId: null,
		groupName: null,
		userId,
		license: 'CC0',
		attribution: '',
		notice: '',
		active: null,
		installing: null,
		updateAvailable: null,
		error: null,
		addedAt: ''
	});

	it('logout deletes the group and personal dictionaries and the overlay and keeps the server ones', async () => {
		const db = new OfflineDB(indexedDB);
		await db.ensureInstance('inst');
		await db.putDictionary(rec(1, 'server', null));
		await db.putDictionary(rec(2, 'personal', 1));
		await db.putDictionary(rec(3, 'group', 1));
		await db.putCorrections({ language: 'zh', userId: 1, body: '[]', items: [], fetchedAt: '' });
		localStorage.setItem('qinqin.token', 'tok');
		app.auth.logout();
		await vi.waitFor(async () => expect((await db.dictionaries()).map((d) => d.id)).toEqual([1]));
		expect(await db.corrections('zh')).toBeUndefined();
		expect((await db.meta())?.instanceId).toBe('inst');
		await db.close();
	});
});
