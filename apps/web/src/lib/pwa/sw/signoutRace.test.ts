// A signed-in API read the worker is still answering when the page signs out (#424): it must neither re-create the
// deleted partition nor store the answer in it.
import { describe, expect, it, vi } from 'vitest';
import { FakeCacheStorage } from '../../testing/fakeCaches';
import { cleanupPartitions, forgetSession } from '../partitions';
import { API_CACHE_FAMILY, REVOKED_CACHE, partitionName } from './partition';
import { handleFetch, type Deps } from './strategies';

const ORIGIN = 'https://qinqin.example';

function setup(digestGate: Promise<void>, answered: Promise<void> = Promise.resolve()) {
	const caches = new FakeCacheStorage();
	const fetchMock = vi.fn(async () => {
		await answered;
		return new Response(JSON.stringify({ secret: 'my journal' }), { status: 200 });
	});
	const deps: Deps = {
		caches,
		fetch: fetchMock as unknown as Deps['fetch'],
		digest: async (c) => {
			await digestGate;
			return partitionName(c);
		},
		now: () => 0,
		shellCache: 'qinqin-shell-v1',
		origin: ORIGIN,
		timeouts: { navigate: 4000, api: 8000 }
	};
	const req = new Request(ORIGIN + '/api/rows', { headers: { authorization: 'Bearer user-a' } });
	const api = async () => (await caches.keys()).filter((n) => n.startsWith(API_CACHE_FAMILY));
	return { caches, deps, req, api };
}

describe('sign-out while a read is in flight (#424)', () => {
	it('a read whose partition was not open yet at sign-out does not re-create it', async () => {
		let release!: () => void;
		const { caches, deps, req, api } = setup(new Promise<void>((r) => (release = r)));
		const inflight = handleFetch('api', req, deps);
		await forgetSession(caches, partitionName('Bearer user-a'));
		release();
		const res = await inflight;
		expect(res.status).toBe(200); // the live answer still reaches the page
		expect(await api()).toEqual([]);
	});

	it('a read answered after sign-out does not keep its copy', async () => {
		let answer!: () => void;
		const { caches, deps, req, api } = setup(Promise.resolve(), new Promise<void>((r) => (answer = r)));
		const inflight = handleFetch('api', req, deps);
		await new Promise((r) => setTimeout(r, 0));
		await forgetSession(caches, partitionName('Bearer user-a'));
		answer();
		await inflight;
		expect(await api()).toEqual([]);
	});

	it('a later sign-in clears the marks, and its own reads are saved again', async () => {
		const { caches, deps, api } = setup(Promise.resolve());
		await forgetSession(caches, partitionName('Bearer user-a'));
		const own = await partitionName('Bearer user-b');
		await cleanupPartitions(caches, own);
		expect(await caches.keys()).not.toContain(REVOKED_CACHE);
		const next = new Request(ORIGIN + '/api/rows', { headers: { authorization: 'Bearer user-b' } });
		await handleFetch('api', next, deps);
		expect(await api()).toEqual([own]);
	});
});
