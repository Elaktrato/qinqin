import { describe, expect, it, vi } from 'vitest';
import { CHECK_EVERY_MS, MAX_ANSWER_BYTES, RELEASES_LATEST } from './update';
import { UPDATE_STATUS, UpdateChecker, readBounded, type UpdateCheckDeps } from './updateCheck';
import type { StorageArea } from './workerProtocol';

// The one request of the add-on's update notice (#754, plan rulings 7-9): GitHub's latest release, at most once a
// day, only when the switch is on, the browser is online and the build does not update itself; nothing but the
// request itself is sent.

const NOW = Date.UTC(2026, 11, 20, 12);
const answer = (tag = 'v0.15.0', status = 200) =>
	new Response(JSON.stringify({ tag_name: tag, draft: false, prerelease: false }), {
		status,
		headers: { 'content-type': 'application/json' }
	});

function memoryStore(seed: Record<string, unknown> = {}) {
	const data: Record<string, unknown> = { ...seed };
	const store: StorageArea = {
		get: async (key) => (key === null ? { ...data } : key in data ? { [key]: data[key] } : {}),
		set: async (items) => void Object.assign(data, items),
		remove: async (keys) => {
			for (const k of Array.isArray(keys) ? keys : [keys]) delete data[k];
		}
	};
	return { data, store };
}

function setup(over: Partial<UpdateCheckDeps> = {}, seed: Record<string, unknown> = {}) {
	const { data, store } = memoryStore(seed);
	const fetchFn = vi.fn(async (_url: string, _init?: RequestInit) => answer());
	const checker = new UpdateChecker({
		store,
		fetchFn: fetchFn as unknown as typeof fetch,
		now: () => NOW,
		online: () => true,
		manifest: () => ({ version: '0.14.0' }),
		...over
	});
	return { data, fetchFn, checker };
}

describe('UpdateChecker.run', () => {
	it('asks GitHub once, with nothing but the request, and keeps the newest version and the time', async () => {
		const { data, fetchFn, checker } = setup();
		expect(await checker.run()).toBe('checked');
		expect(fetchFn).toHaveBeenCalledTimes(1);
		const [url, init] = fetchFn.mock.calls[0];
		expect(url).toBe(RELEASES_LATEST);
		expect(RELEASES_LATEST).toBe('https://api.github.com/repos/Elaktrato/qinqin/releases/latest');
		expect(init).toMatchObject({ credentials: 'omit', referrerPolicy: 'no-referrer', cache: 'no-store' });
		expect(init?.headers).toEqual({ accept: 'application/vnd.github+json' });
		expect(data[UPDATE_STATUS]).toEqual({ checkedAt: NOW, latest: '0.15.0' });
	});

	it('the switch off sends nothing', async () => {
		const { data, fetchFn, checker } = setup({}, { updateCheck: false });
		expect(await checker.run()).toBe('off');
		expect(fetchFn).not.toHaveBeenCalled();
		expect(data[UPDATE_STATUS]).toBeUndefined();
	});

	it('offline sends nothing', async () => {
		const { fetchFn, checker } = setup({ online: () => false });
		expect(await checker.run()).toBe('offline');
		expect(fetchFn).not.toHaveBeenCalled();
	});

	it('a build that updates itself (Firefox) sends nothing', async () => {
		const { fetchFn, checker } = setup({
			manifest: () => ({
				version: '0.14.0',
				browser_specific_settings: { gecko: { update_url: 'https://x.example/u.json' } }
			})
		});
		expect(await checker.run()).toBe('selfUpdating');
		expect(fetchFn).not.toHaveBeenCalled();
	});

	it('waits a day after the last request, answered or not', async () => {
		const last = { checkedAt: NOW - CHECK_EVERY_MS + 60_000, latest: '0.15.0' };
		const { fetchFn, checker } = setup({}, { [UPDATE_STATUS]: last });
		expect(await checker.run()).toBe('notDue');
		expect(fetchFn).not.toHaveBeenCalled();

		const failing = setup({
			fetchFn: vi.fn(async () => Promise.reject(new TypeError('offline'))) as unknown as typeof fetch
		});
		expect(await failing.checker.run()).toBe('failed');
		expect(failing.data[UPDATE_STATUS]).toEqual({ checkedAt: NOW, latest: null });
		expect(await failing.checker.run()).toBe('notDue');
	});

	it('a failed or refused answer keeps the version it knew', async () => {
		const known = { checkedAt: NOW - 2 * CHECK_EVERY_MS, latest: '0.15.0' };
		for (const response of [
			answer('v0.16.0', 403),
			answer('v0.16.0-rc.1'),
			new Response('<html>', { status: 200 })
		]) {
			const { data, checker } = setup(
				{ fetchFn: (async () => response) as unknown as typeof fetch },
				{ [UPDATE_STATUS]: known }
			);
			expect(await checker.run()).toBe('failed');
			expect(data[UPDATE_STATUS]).toEqual({ checkedAt: NOW, latest: '0.15.0' });
		}
	});

	it('an answer never overwrites a status written while it was under way', async () => {
		let release: (r: Response) => void = () => undefined;
		const fetchFn = vi.fn(() => new Promise<Response>((r) => (release = r)));
		const { data, checker } = setup({ fetchFn: fetchFn as unknown as typeof fetch });
		const run = checker.run();
		await vi.waitFor(() => expect(fetchFn).toHaveBeenCalled());
		data[UPDATE_STATUS] = { checkedAt: NOW + 5, latest: '0.16.0' };
		release(answer('v0.15.0'));
		expect(await run).toBe('checked');
		expect(data[UPDATE_STATUS]).toEqual({ checkedAt: NOW + 5, latest: '0.16.0' });
	});

	it('a request without an answer writes nothing after it (#785)', async () => {
		// The time is stored before the request, and a failure has nothing to add. A second write was a read and then
		// a write, and a status stored between the two (by a test page, in e2e) was lost.
		const { data, store } = memoryStore();
		const writes: unknown[] = [];
		const { checker } = setup({
			store: {
				...store,
				set: async (items) => {
					writes.push(items);
					await store.set(items);
				}
			},
			fetchFn: vi.fn(async () => Promise.reject(new TypeError('no such host'))) as unknown as typeof fetch
		});
		expect(await checker.run()).toBe('failed');
		expect(writes).toEqual([{ [UPDATE_STATUS]: { checkedAt: NOW, latest: null } }]);
		expect(data[UPDATE_STATUS]).toEqual({ checkedAt: NOW, latest: null });
	});

	it('one request at a time', async () => {
		let release: (r: Response) => void = () => undefined;
		const fetchFn = vi.fn(() => new Promise<Response>((r) => (release = r)));
		const { checker } = setup({ fetchFn: fetchFn as unknown as typeof fetch });
		const a = checker.run();
		const b = checker.run();
		await vi.waitFor(() => expect(fetchFn).toHaveBeenCalled());
		release(answer());
		expect(await a).toBe('checked');
		expect(await b).toBe('checked');
		expect(fetchFn).toHaveBeenCalledTimes(1);
	});
});

describe('readBounded', () => {
	it('reads a body up to the limit and refuses a longer one', async () => {
		expect(await readBounded(new Response('abc'), 3)).toBe('abc');
		expect(await readBounded(new Response('abcd'), 3)).toBeNull();
		expect(await readBounded(new Response('x'.repeat(MAX_ANSWER_BYTES + 1)), MAX_ANSWER_BYTES)).toBeNull();
	});
	it('refuses a declared length over the limit without reading it', async () => {
		const res = new Response('abc', { headers: { 'content-length': String(MAX_ANSWER_BYTES + 1) } });
		expect(await readBounded(res, MAX_ANSWER_BYTES)).toBeNull();
	});
});
