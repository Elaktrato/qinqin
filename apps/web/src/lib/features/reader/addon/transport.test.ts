import { describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../../../docs/contracts/addon/routes.json';
import { getEntryPitch } from '#lib/api/pitch.ts';
import { ADDON_ROUTES, AddonBlockedError, addonFetch, routeOf } from './transport';

// docs/contracts/addon/routes.json: the add-on's frame reaches exactly these routes of the learner's server.
describe('addon/routes.json', () => {
	it('is the transport allowlist', () => {
		expect([...ADDON_ROUTES].sort()).toEqual(fixture.routes.map((r) => r.pattern).sort());
	});
});

describe('routeOf', () => {
	it.each([
		['GET', '/api/lookup', 'GET /api/lookup'],
		['GET', '/api/entries/12', 'GET /api/entries/{id}'],
		['GET', '/api/entries/12/pitch', 'GET /api/entries/{id}/pitch'],
		['POST', '/api/entries/12/sentences', 'POST /api/entries/{id}/sentences'],
		['PUT', '/api/rows/known:12', 'PUT /api/rows/{key}'],
		['get', '/api/workspaces', 'GET /api/workspaces']
	])('%s %s is %s', (method, path, want) => {
		expect(routeOf(method, path)).toBe(want);
	});
	it.each([
		['POST', '/api/lookup'],
		['GET', '/api/entries'],
		['GET', '/api/entries/12/chars'],
		['GET', '/api/entries/12/origin'],
		['GET', '/api/entries//pitch'],
		['GET', '/api/entries//sentences'],
		['POST', '/api/segment'],
		['POST', '/api/auth/login'],
		['GET', '/api/auth/me'],
		['GET', '/api/account/tokens']
	])('%s %s is not the add-on’s', (method, path) => {
		expect(routeOf(method, path)).toBeNull();
	});
});

describe('addonFetch', () => {
	const ok = () => new Response('{}', { status: 200 });
	const server = 'https://qinqin.example.org';

	it('sends an allowed path to the server with the token', async () => {
		const base = vi.fn(async (_url: string, _init?: RequestInit) => ok());
		const f = addonFetch(base as unknown as typeof fetch, () => ({ server, token: 'qq_pat_x' }));
		await f('/api/lookup?lang=zh&text=%E7%8C%AB&offset=0', { headers: { accept: 'application/json' } });
		expect(base).toHaveBeenCalledTimes(1);
		const [url, init] = base.mock.calls[0];
		expect(url).toBe('https://qinqin.example.org/api/lookup?lang=zh&text=%E7%8C%AB&offset=0');
		const headers = new Headers(init?.headers);
		expect(headers.get('authorization')).toBe('Bearer qq_pat_x');
		expect(headers.get('accept')).toBe('application/json');
		expect(init?.credentials).toBe('omit');
	});

	it('replaces an Authorization header the caller set', async () => {
		const base = vi.fn(async (_url: string, _init?: RequestInit) => ok());
		const f = addonFetch(base as unknown as typeof fetch, () => ({ server, token: 'qq_pat_x' }));
		await f('/api/sync/push', { method: 'POST', headers: { authorization: 'Bearer other' }, body: '{}' });
		expect(new Headers(base.mock.calls[0][1]?.headers).get('authorization')).toBe('Bearer qq_pat_x');
	});

	it("drops the web app's session header: the add-on has no cookie session, and CORS would refuse it (#377)", async () => {
		const base = vi.fn(async (_url: string, _init?: RequestInit) => ok());
		const f = addonFetch(base as unknown as typeof fetch, () => ({ server, token: 'qq_pat_x' }));
		await f('/api/workspaces', { headers: { 'x-qinqin-csrf': '-', 'X-Qinqin-Csrf': 'a'.repeat(64) } });
		const headers = new Headers(base.mock.calls[0][1]?.headers);
		expect(headers.has('x-qinqin-csrf')).toBe(false);
		expect(headers.get('authorization')).toBe('Bearer qq_pat_x');
	});

	it("drops the web app's interface-language header: it goes to the app's own origin only", async () => {
		const base = vi.fn(async (_url: string, _init?: RequestInit) => ok());
		const f = addonFetch(base as unknown as typeof fetch, () => ({ server, token: 'qq_pat_x' }));
		await f('/api/workspaces', { headers: { 'x-qinqin-interface-language': 'es' } });
		expect(new Headers(base.mock.calls[0][1]?.headers).has('x-qinqin-interface-language')).toBe(false);
	});

	it.each([
		['a route not in the list', '/api/segment', 'POST'],
		['a session-only route', '/api/auth/me', 'GET'],
		['an absolute URL', 'https://elsewhere.example/api/lookup', 'GET'],
		['a protocol-relative URL', '//elsewhere.example/api/lookup', 'GET'],
		['a non-API path', '/hanzi/U732B.json', 'GET'],
		['a path that climbs out', '/api/../api/auth/me', 'GET'],
		['a percent-encoded climb (fetch resolves it to /api/sentences)', '/api/entries/%2e%2e/sentences', 'POST'],
		['a mixed-case encoded climb', '/api/rows/%2E%2e', 'DELETE'],
		['an encoded dot segment', '/api/rows/%2e', 'GET']
	])('refuses %s before any request', async (_name, path, method) => {
		const base = vi.fn(async () => ok());
		const f = addonFetch(base as unknown as typeof fetch, () => ({ server, token: 'qq_pat_x' }));
		await expect(f(path, { method })).rejects.toBeInstanceOf(AddonBlockedError);
		expect(base).not.toHaveBeenCalled();
	});

	// #504: the lookup popup's pitch-accent lines (EntryPitch → getEntryPitch) reach the server with the token.
	it("sends the popup's pitch request to the server and hands back its answer", async () => {
		const answer = {
			pitch: [
				{
					reading: 'はし',
					morae: ['は', 'し'],
					accents: [{ downstep: 2, kind: 'odaka', pattern: 'LHL' }],
					source: { packId: 'p', name: 'P', license: 'CC0-1.0' }
				}
			]
		};
		const base = vi.fn(
			async (_url: string, _init?: RequestInit) => new Response(JSON.stringify(answer), { status: 200 })
		);
		vi.stubGlobal(
			'fetch',
			addonFetch(base as unknown as typeof fetch, () => ({ server, token: 'qq_pat_x' }))
		);
		try {
			const pitch = await getEntryPitch(12);
			expect(base).toHaveBeenCalledTimes(1);
			const [url, init] = base.mock.calls[0];
			expect(url).toBe('https://qinqin.example.org/api/entries/12/pitch');
			expect(new Headers(init?.headers).get('authorization')).toBe('Bearer qq_pat_x');
			expect(pitch.map((r) => [r.reading, r.accents[0]?.downstep])).toEqual([['はし', 2]]);
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it('refuses everything while no server or token is set', async () => {
		const base = vi.fn(async () => ok());
		const f = addonFetch(base as unknown as typeof fetch, () => ({ server: '', token: '' }));
		await expect(f('/api/lookup')).rejects.toBeInstanceOf(AddonBlockedError);
		expect(base).not.toHaveBeenCalled();
	});
});
