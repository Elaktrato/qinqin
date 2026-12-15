import { describe, expect, it } from 'vitest';
import { FakeCacheStorage } from '../testing/fakeCaches';
import { NotSaved, savedCopies } from './savedCopies';

const ORIGIN = 'https://qinqin.example';
const partition = async (token: string) => `qinqin-api-v1-${token}`;

function json(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });
}

describe('savedCopies (#485)', () => {
	it("reads the worker's copy from the partition of the tab's own session, by the worker's key", async () => {
		const caches = new FakeCacheStorage();
		await (await caches.open('qinqin-api-v1-mine')).put(`${ORIGIN}/api/sync/pull?a=1&b=2`, json({ mine: true }));
		await (await caches.open('qinqin-api-v1-other')).put(`${ORIGIN}/api/auth/me`, json({ id: 9 }));
		const saved = savedCopies({ caches, origin: ORIGIN, token: () => 'mine', partition });
		// The query is read in the worker's order (sorted keys).
		expect(await saved.read('/api/sync/pull?b=2&a=1')).toEqual({ mine: true });
		// Another session's copy is never reached.
		expect(await saved.read('/api/auth/me')).toBeUndefined();
		await expect(saved.get('/api/auth/me')).rejects.toBeInstanceOf(NotSaved);
	});

	it('reads nothing signed out, without Cache Storage, or for a session the worker saved nothing for (and creates no partition)', async () => {
		const caches = new FakeCacheStorage();
		expect(
			await savedCopies({ caches, origin: ORIGIN, token: () => null, partition }).read('/api/auth/me')
		).toBeUndefined();
		expect(
			await savedCopies({ caches: null, origin: ORIGIN, token: () => 'mine', partition }).read('/api/auth/me')
		).toBeUndefined();
		expect(
			await savedCopies({ caches, origin: ORIGIN, token: () => 'mine', partition }).read('/api/auth/me')
		).toBeUndefined();
		expect(await caches.keys()).toEqual([]);
	});

	it('a copy read while the session changed is not given out', async () => {
		const caches = new FakeCacheStorage();
		await (await caches.open('qinqin-api-v1-a')).put(`${ORIGIN}/api/auth/me`, json({ id: 1 }));
		let token = 'a';
		const saved = savedCopies({
			caches,
			origin: ORIGIN,
			token: () => token,
			partition: async (t) => {
				const name = await partition(t);
				token = 'b';
				return name;
			}
		});
		expect(await saved.read('/api/auth/me')).toBeUndefined();
	});

	it('follows a new session to its own partition', async () => {
		const caches = new FakeCacheStorage();
		await (await caches.open('qinqin-api-v1-a')).put(`${ORIGIN}/api/auth/me`, json({ id: 1 }));
		await (await caches.open('qinqin-api-v1-b')).put(`${ORIGIN}/api/auth/me`, json({ id: 2 }));
		let token = 'a';
		const saved = savedCopies({ caches, origin: ORIGIN, token: () => token, partition });
		expect(await saved.read('/api/auth/me')).toEqual({ id: 1 });
		token = 'b';
		expect(await saved.read('/api/auth/me')).toEqual({ id: 2 });
	});

	it('an unreadable copy is no copy', async () => {
		const caches = new FakeCacheStorage();
		await (await caches.open('qinqin-api-v1-a')).put(`${ORIGIN}/api/features`, new Response('{not json'));
		expect(
			await savedCopies({ caches, origin: ORIGIN, token: () => 'a', partition }).read('/api/features')
		).toBeUndefined();
	});
});
