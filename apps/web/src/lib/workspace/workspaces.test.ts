import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));

vi.mock('$app/navigation', () => ({ goto }));

import type { Workspace } from '#lib/api/types.ts';
import { api } from '#lib/api/client.ts';
import { workspacesState } from '#lib/testing/context.ts';
import { Workspaces } from './workspaces.svelte';
import type { SavedCopies } from '#lib/pwa/savedCopies.ts';

let workspaces: Workspaces;

function fakeStorage(): Storage {
	const data = new Map<string, string>();
	return {
		getItem: (key: string) => data.get(key) ?? null,
		setItem: (key: string, value: string) => void data.set(key, value),
		removeItem: (key: string) => void data.delete(key),
		clear: () => data.clear(),
		key: (index: number) => [...data.keys()][index] ?? null,
		get length() {
			return data.size;
		}
	} as Storage;
}

function jsonResponse(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'content-type': 'application/json' }
	});
}

function workspace(id: number, language: string, name = ''): Workspace {
	return {
		id,
		language,
		name,
		settings: {},
		updatedAt: '2026-01-01T00:00:00Z'
	};
}

describe('workspace store', () => {
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
		vi.stubGlobal('fetch', vi.fn());
		workspaces = new Workspaces({ api, local: () => localStorage, session: () => null, alive: () => true });
	});

	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('loads the list and keeps the persisted selection when it still exists', async () => {
		localStorage.setItem('qinqin.workspace', '2');
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		vi.mocked(fetch).mockResolvedValue(jsonResponse([zh, ja]));

		await workspaces.load();

		expect(workspacesState(workspaces)).toEqual({ list: [zh, ja], current: ja });
		expect(workspaces.language).toBe('ja');
		expect(localStorage.getItem('qinqin.workspace')).toBe('2');
		expect(vi.mocked(fetch).mock.calls.map(([url]) => String(url))).toEqual(['/api/workspaces']);
	});

	it('falls back to the first workspace when the persisted id is gone', async () => {
		localStorage.setItem('qinqin.workspace', '99');
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		vi.mocked(fetch).mockResolvedValue(jsonResponse([zh, ja]));

		await workspaces.load();

		expect(workspacesState(workspaces).current).toEqual(zh);
		expect(localStorage.getItem('qinqin.workspace')).toBe('1');
	});

	it('selects no workspace for an empty list', async () => {
		localStorage.setItem('qinqin.workspace', '1');
		vi.mocked(fetch).mockResolvedValue(jsonResponse([]));

		await workspaces.load();

		expect(workspacesState(workspaces)).toEqual({ list: [], current: null });
		expect(workspaces.language).toBeNull();
		expect(localStorage.getItem('qinqin.workspace')).toBeNull();
	});

	it('creates a workspace, reloads, and selects the new one', async () => {
		const zh = workspace(1, 'zh');
		const es = workspace(3, 'es');
		localStorage.setItem('qinqin.workspace', '1');
		vi.mocked(fetch).mockImplementation(async (_input, init) => {
			if (init?.method === 'POST') return jsonResponse(es, 201);
			return jsonResponse([zh, es]);
		});

		const created = await workspaces.create('es');

		expect(created).toEqual(es);
		const calls = vi.mocked(fetch).mock.calls;
		expect(calls.map(([url]) => String(url))).toEqual(['/api/workspaces', '/api/workspaces']);
		expect(calls[0][1]?.method).toBe('POST');
		expect(JSON.parse(String(calls[0][1]?.body))).toEqual({ language: 'es' });
		expect(workspacesState(workspaces).current).toEqual(es);
		expect(localStorage.getItem('qinqin.workspace')).toBe('3');
	});

	it('signing out forgets the persisted workspace (a later user must not inherit it)', () => {
		localStorage.setItem('qinqin.workspace', '2');
		workspaces.dispose('signOut');
		expect(localStorage.getItem('qinqin.workspace')).toBeNull();
	});

	it('a load that started earlier and finishes later does not overwrite a newer one', async () => {
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		let releaseFirst!: (r: Response) => void;
		vi.mocked(fetch)
			.mockImplementationOnce(() => new Promise<Response>((res) => (releaseFirst = res)))
			.mockResolvedValueOnce(jsonResponse([zh, ja]));

		const first = workspaces.load();
		await workspaces.load();
		workspaces.select(2);
		releaseFirst(jsonResponse([zh]));
		await first;

		expect(workspacesState(workspaces).current?.id).toBe(2);
		expect(workspacesState(workspaces).list).toHaveLength(2);
		expect(localStorage.getItem('qinqin.workspace')).toBe('2');
	});

	it('persists an explicit selection', () => {
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		workspaces.set({ list: [zh, ja], current: zh });

		workspaces.select(2);

		expect(workspacesState(workspaces).current).toEqual(ja);
		expect(workspaces.language).toBe('ja');
		expect(localStorage.getItem('qinqin.workspace')).toBe('2');
	});
	it('creates a named workspace and sends the trimmed name', async () => {
		const zh = workspace(1, 'zh');
		const novels = workspace(4, 'zh', 'Novels');
		vi.mocked(fetch).mockImplementation(async (_input, init) => {
			if (init?.method === 'POST') return jsonResponse(novels, 201);
			return jsonResponse([zh, novels]);
		});

		await workspaces.create('zh', '  Novels ');

		const calls = vi.mocked(fetch).mock.calls;
		expect(JSON.parse(String(calls[0][1]?.body))).toEqual({ language: 'zh', name: 'Novels' });
		expect(workspacesState(workspaces).current).toEqual(novels);
	});

	it('omits a blank name when creating', async () => {
		const es = workspace(3, 'es');
		vi.mocked(fetch).mockImplementation(async (_input, init) => {
			if (init?.method === 'POST') return jsonResponse(es, 201);
			return jsonResponse([es]);
		});

		await workspaces.create('es', '   ');

		expect(JSON.parse(String(vi.mocked(fetch).mock.calls[0][1]?.body))).toEqual({ language: 'es' });
	});

	it('renames a workspace and updates the list and the current one in place', async () => {
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		workspaces.set({ list: [zh, ja], current: ja });
		const renamed = { ...ja, name: 'Manga' };
		vi.mocked(fetch).mockResolvedValue(jsonResponse(renamed));

		const result = await workspaces.rename(2, ' Manga ');

		expect(result).toEqual(renamed);
		const [url, init] = vi.mocked(fetch).mock.calls[0];
		expect(String(url)).toBe('/api/workspaces/2');
		expect(init?.method).toBe('PUT');
		expect(JSON.parse(String(init?.body))).toEqual({ name: 'Manga' });
		expect(workspacesState(workspaces)).toEqual({ list: [zh, renamed], current: renamed });
	});

	it('renaming another workspace keeps the current one', async () => {
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		workspaces.set({ list: [zh, ja], current: zh });
		vi.mocked(fetch).mockResolvedValue(jsonResponse({ ...ja, name: '' }));

		await workspaces.rename(2, '');

		expect(JSON.parse(String(vi.mocked(fetch).mock.calls[0][1]?.body))).toEqual({ name: '' });
		expect(workspacesState(workspaces).current).toEqual(zh);
	});

	it('keeps the persisted selection among repeated languages', async () => {
		localStorage.setItem('qinqin.workspace', '5');
		const first = workspace(1, 'zh');
		const second = workspace(5, 'zh', 'HSK');
		vi.mocked(fetch).mockResolvedValue(jsonResponse([first, second]));

		await workspaces.load();

		expect(workspacesState(workspaces).current).toEqual(second);

		workspaces.select(1);
		expect(localStorage.getItem('qinqin.workspace')).toBe('1');
		expect(workspacesState(workspaces).current).toEqual(first);
	});

	it('deletes the current workspace, falls back to the first left, and forgets its keys', async () => {
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		const es = workspace(3, 'es');
		workspaces.set({ list: [zh, ja, es], current: ja });
		localStorage.setItem('qinqin.workspace', '2');
		localStorage.setItem('qinqin.session.2.2026-11-14', '1');
		localStorage.setItem('qinqin.session.1.2026-11-14', '1');
		vi.mocked(fetch).mockResolvedValue(new Response(null, { status: 204 }));

		await workspaces.delete(2);

		const calls = vi.mocked(fetch).mock.calls;
		expect(calls.map(([url]) => String(url))).toEqual(['/api/workspaces/2']);
		expect(calls[0][1]?.method).toBe('DELETE');
		expect(workspacesState(workspaces)).toEqual({ list: [zh, es], current: zh });
		expect(localStorage.getItem('qinqin.workspace')).toBe('1');
		expect(localStorage.getItem('qinqin.session.2.2026-11-14')).toBeNull();
		expect(localStorage.getItem('qinqin.session.1.2026-11-14')).toBe('1');
	});

	it('deleting another workspace keeps the current one', async () => {
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		workspaces.set({ list: [zh, ja], current: zh });
		localStorage.setItem('qinqin.workspace', '1');
		vi.mocked(fetch).mockResolvedValue(new Response(null, { status: 204 }));

		await workspaces.delete(2);

		expect(workspacesState(workspaces)).toEqual({ list: [zh], current: zh });
		expect(localStorage.getItem('qinqin.workspace')).toBe('1');
	});

	it('treats a workspace already gone (404) as deleted and reloads the list', async () => {
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		workspaces.set({ list: [zh, ja], current: ja });
		vi.mocked(fetch).mockImplementation(async (_input, init) => {
			if (init?.method === 'DELETE')
				return new Response('{"error":"workspace_not_found","message":"No such workspace."}', { status: 404 });
			return jsonResponse([zh]);
		});

		await workspaces.delete(2);

		expect(workspacesState(workspaces)).toEqual({ list: [zh], current: zh });
	});

	it('keeps everything when the server refuses (last workspace)', async () => {
		const zh = workspace(1, 'zh');
		workspaces.set({ list: [zh], current: zh });
		localStorage.setItem('qinqin.session.1.2026-11-14', '1');
		vi.mocked(fetch).mockResolvedValue(new Response('keep at least one workspace', { status: 409 }));

		await expect(workspaces.delete(1)).rejects.toMatchObject({ status: 409 });

		expect(workspacesState(workspaces)).toEqual({ list: [zh], current: zh });
		expect(localStorage.getItem('qinqin.session.1.2026-11-14')).toBe('1');
	});

	it('merges a settings patch through PUT and replaces the workspace in the store', async () => {
		const zh = workspace(1, 'zh');
		const ja = workspace(2, 'ja');
		workspaces.set({ list: [zh, ja], current: ja });
		vi.mocked(fetch).mockResolvedValue(jsonResponse({ ...ja, settings: { audioAutoplay: true } }));

		const updated = await workspaces.setSettings(2, { audioAutoplay: true });

		const [url, init] = vi.mocked(fetch).mock.calls[0] as [string, RequestInit];
		expect(url).toBe('/api/workspaces/2');
		expect(init.method).toBe('PUT');
		expect(JSON.parse(String(init.body))).toEqual({ settings: { audioAutoplay: true } });
		expect(updated.settings).toEqual({ audioAutoplay: true });
		expect(workspacesState(workspaces).current?.settings).toEqual({ audioAutoplay: true });
		expect(workspacesState(workspaces).list[1].settings).toEqual({ audioAutoplay: true });
		expect(workspacesState(workspaces).list[0]).toBe(zh);
	});
});

describe("workspace store: the person's order (#398)", () => {
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
		vi.stubGlobal('fetch', vi.fn());
	});

	afterEach(() => {
		vi.unstubAllGlobals();
	});

	function withOrder(stored: number[], save = vi.fn(async (order: readonly number[]) => [...order])) {
		const load = vi.fn(async () => stored);
		const store = new Workspaces({
			api,
			local: () => localStorage,
			session: () => null,
			alive: () => true,
			order: { load, save }
		});
		return { store, load, save };
	}

	it('lists the workspaces in the stored order (a new one last) and selects the first of it', async () => {
		vi.mocked(fetch).mockResolvedValue(jsonResponse([workspace(1, 'zh'), workspace(2, 'ja'), workspace(3, 'ko')]));
		const { store } = withOrder([3, 1]);
		await store.load();
		expect(store.list.map((w) => w.id)).toEqual([3, 1, 2]);
		expect(store.current?.id).toBe(3);
	});

	it('a failed read of the order keeps the server order', async () => {
		vi.mocked(fetch).mockResolvedValue(jsonResponse([workspace(1, 'zh'), workspace(2, 'ja')]));
		const store = new Workspaces({
			api,
			local: () => localStorage,
			session: () => null,
			alive: () => true,
			order: { load: () => Promise.reject(new Error('offline')), save: async (o) => [...o] }
		});
		await store.load();
		expect(store.list.map((w) => w.id)).toEqual([1, 2]);
	});

	it('move changes the list at once and saves the whole order', async () => {
		vi.mocked(fetch).mockResolvedValue(jsonResponse([workspace(1, 'zh'), workspace(2, 'ja'), workspace(3, 'ko')]));
		const { store, save } = withOrder([]);
		await store.load();
		const moving = store.move(3, -1);
		expect(store.list.map((w) => w.id)).toEqual([1, 3, 2]);
		await moving;
		expect(save).toHaveBeenCalledWith([1, 3, 2]);
		await store.moveTo(2, 0);
		expect(store.list.map((w) => w.id)).toEqual([2, 1, 3]);
		await store.move(3, 1);
		expect(store.list.map((w) => w.id)).toEqual([2, 1, 3]);
	});

	it('a failed save puts the order back and rejects', async () => {
		vi.mocked(fetch).mockResolvedValue(jsonResponse([workspace(1, 'zh'), workspace(2, 'ja')]));
		const { store } = withOrder(
			[],
			vi.fn(() => Promise.reject(new Error('offline')))
		);
		await store.load();
		await expect(store.move(2, -1)).rejects.toThrow('offline');
		expect(store.list.map((w) => w.id)).toEqual([1, 2]);
	});
});

/** A saved-copies reader answering every read with `read()` (#485). */
function savedFrom(read: () => Promise<unknown>): Pick<SavedCopies, 'read'> {
	return { read: <T>() => read() as Promise<T | undefined> };
}

describe('workspace store: the saved list first (#485)', () => {
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
		vi.stubGlobal('fetch', vi.fn());
	});
	afterEach(() => vi.unstubAllGlobals());

	it('the first load shows the saved list with the remembered workspace at once; the answer replaces it', async () => {
		localStorage.setItem('qinqin.workspace', '2');
		let answer: (r: Response) => void = () => undefined;
		vi.mocked(fetch).mockImplementation(() => new Promise((resolve) => (answer = resolve)));
		const saved = savedFrom(async () => [workspace(1, 'zh'), workspace(2, 'ja', 'old name')]);
		const w = new Workspaces({ api, local: () => localStorage, session: () => null, alive: () => true, saved });
		const load = w.load();
		await vi.waitFor(() => expect(w.loaded).toBe(true));
		expect(w.current?.name).toBe('old name');
		answer(jsonResponse([workspace(1, 'zh'), workspace(2, 'ja', 'new name')]));
		await load;
		expect(w.current?.name).toBe('new name');
	});

	it('takes no saved list without a remembered workspace in it, or after the answer', async () => {
		vi.mocked(fetch).mockImplementation(() => new Promise(() => undefined));
		const saved = savedFrom(async () => [workspace(1, 'zh')]);
		const none = new Workspaces({ api, local: () => localStorage, session: () => null, alive: () => true, saved });
		void none.load();
		localStorage.setItem('qinqin.workspace', '9');
		const gone = new Workspaces({ api, local: () => localStorage, session: () => null, alive: () => true, saved });
		void gone.load();
		await new Promise((resolve) => setTimeout(resolve, 0));
		expect(none.loaded).toBe(false);
		expect(gone.loaded).toBe(false);

		localStorage.setItem('qinqin.workspace', '1');
		vi.mocked(fetch).mockResolvedValue(jsonResponse([workspace(1, 'zh', 'fresh')]));
		let give: (v: unknown) => void = () => undefined;
		const late = new Workspaces({
			api,
			local: () => localStorage,
			session: () => null,
			alive: () => true,
			saved: savedFrom(() => new Promise((resolve) => (give = resolve)))
		});
		await late.load();
		give([workspace(1, 'zh', 'stale')]);
		await new Promise((resolve) => setTimeout(resolve, 0));
		expect(late.current?.name).toBe('fresh');
	});
});
