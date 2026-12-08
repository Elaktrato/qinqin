import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// The session cookie (#377): cookie sign-ins keep only the session key; a legacy bearer token moves to the cookie
// once, at start.

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));
const { reloadPage } = vi.hoisted(() => ({ reloadPage: vi.fn() }));
vi.mock('#lib/i18n/reloadPage.ts', () => ({ reloadPage }));

import { clearToken } from '#lib/api/client.ts';
import { createAppContext, type AppContext } from '#lib/context/app.svelte.ts';
import { fakeDeps } from '#lib/testing/context.ts';

const K = 'c'.repeat(32);
const user = {
	id: 1,
	username: 'ada',
	admin: false,
	email: null,
	emailVerified: false,
	mustChangePassword: false,
	createdAt: '2026-01-01T00:00:00Z'
};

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

function json(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });
}

type Route = (init: RequestInit | undefined) => Response | Promise<Response>;

let app: AppContext;
let stop: () => void = () => undefined;
let routes: Record<string, Route>;

function calls(path: string): Headers[] {
	return vi
		.mocked(fetch)
		.mock.calls.filter(([input]) => String(input) === path)
		.map(([, init]) => new Headers(init?.headers));
}

describe('auth with the session cookie', () => {
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
		clearToken();
		routes = {
			'/api/auth/me': () => json(user),
			'/api/auth/login': () => json({ status: 'ok', session: K, user }),
			'/api/auth/logout': () => new Response(null, { status: 204 }),
			'/api/auth/session/cookie': () => json({ session: K })
		};
		vi.stubGlobal(
			'fetch',
			vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
				const route = routes[String(input)];
				return route ? route(init) : new Response('not found', { status: 404 });
			})
		);
		app = createAppContext(fakeDeps(undefined, { local: () => localStorage, window: null }));
		stop = app.start();
	});

	afterEach(() => {
		stop();
		app.dispose();
		vi.unstubAllGlobals();
	});

	it('a cookie sign-in keeps only the session key', async () => {
		const result = await app.auth.signIn('ada', 'pw');
		expect(result.kind).toBe('session');
		expect(localStorage.getItem('qinqin.sessionKey')).toBe(K);
		expect(localStorage.getItem('qinqin.token')).toBeNull();
		expect(app.auth.state).toEqual({ token: K, user });
		expect(calls('/api/auth/login')[0].get('x-qinqin-csrf')).toBe('-');
		expect(calls('/api/auth/me')[0].get('x-qinqin-csrf')).toBe(K);
		expect(calls('/api/auth/me')[0].get('authorization')).toBeNull();
	});

	it('a sign-in answer that carries a bearer token is refused: the app stores no token', async () => {
		routes['/api/auth/login'] = () => json({ status: 'ok', token: 't'.repeat(64), user });
		await expect(app.auth.signIn('ada', 'pw')).rejects.toThrow();
		expect(localStorage.getItem('qinqin.token')).toBeNull();
		expect(localStorage.getItem('qinqin.sessionKey')).toBeNull();
		expect(app.auth.state.token).toBeNull();
	});

	it('two starts at once move the session once (the move takes a browser-wide lock)', async () => {
		let held: Promise<unknown> = Promise.resolve();
		vi.stubGlobal('navigator', {
			...navigator,
			locks: {
				request: (_name: string, run: () => Promise<unknown>) => {
					const next = held.then(run);
					held = next.catch(() => undefined);
					return next;
				}
			}
		});
		localStorage.setItem('qinqin.token', 'legacy-token');
		await Promise.all([app.auth.loadMe(), app.auth.loadMe()]);
		expect(calls('/api/auth/session/cookie')).toHaveLength(1);
		expect(app.auth.state).toEqual({ token: K, user });
	});

	it('a move the server refuses for another reason keeps the bearer and says so', async () => {
		const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined);
		localStorage.setItem('qinqin.token', 'legacy-token');
		routes['/api/auth/session/cookie'] = () => json({ error: 'maintenance', message: 'x' }, 503);
		await app.auth.loadMe();
		expect(localStorage.getItem('qinqin.token')).toBe('legacy-token');
		expect(warn).toHaveBeenCalled();
		warn.mockRestore();
	});

	it('moves a legacy bearer token to the cookie at start', async () => {
		localStorage.setItem('qinqin.token', 'legacy-token');
		await app.auth.loadMe();
		const moved = calls('/api/auth/session/cookie');
		expect(moved).toHaveLength(1);
		expect(moved[0].get('authorization')).toBe('Bearer legacy-token');
		expect(moved[0].get('x-qinqin-csrf')).toBe('-');
		expect(localStorage.getItem('qinqin.token')).toBeNull();
		expect(localStorage.getItem('qinqin.sessionKey')).toBe(K);
		expect(app.auth.state).toEqual({ token: K, user });
		expect(calls('/api/auth/me').at(-1)!.get('authorization')).toBeNull();
		expect(calls('/api/auth/me').at(-1)!.get('x-qinqin-csrf')).toBe(K);
	});

	it('keeps the legacy bearer while the server cannot be reached', async () => {
		localStorage.setItem('qinqin.token', 'legacy-token');
		routes['/api/auth/session/cookie'] = () => {
			throw new TypeError('offline');
		};
		await app.auth.loadMe();
		expect(localStorage.getItem('qinqin.token')).toBe('legacy-token');
		expect(app.auth.state).toEqual({ token: 'legacy-token', user });
		expect(calls('/api/auth/me').at(-1)!.get('authorization')).toBe('Bearer legacy-token');
	});

	it('a move whose answer is lost keeps the bearer, and the next start moves it', async () => {
		// The server committed the move but the answer never arrived (a reload, a dropped connection): the old token
		// stays valid until the new cookie is first used (retire on first use, #377 follow-up), so the app goes on
		// with it and moves again at its next start.
		const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined);
		localStorage.setItem('qinqin.token', 'legacy-token');
		routes['/api/auth/session/cookie'] = () => {
			throw new TypeError('Failed to fetch');
		};
		await app.auth.loadMe();
		expect(app.auth.state).toEqual({ token: 'legacy-token', user });
		expect(localStorage.getItem('qinqin.token')).toBe('legacy-token');
		expect(warn).toHaveBeenCalled();
		routes['/api/auth/session/cookie'] = () => json({ session: K });
		await app.auth.loadMe();
		const moved = calls('/api/auth/session/cookie');
		expect(moved).toHaveLength(2);
		expect(moved[1].get('authorization')).toBe('Bearer legacy-token');
		expect(localStorage.getItem('qinqin.token')).toBeNull();
		expect(localStorage.getItem('qinqin.sessionKey')).toBe(K);
		expect(app.auth.state).toEqual({ token: K, user });
		warn.mockRestore();
	});

	it('a legacy token the server no longer knows signs out', async () => {
		localStorage.setItem('qinqin.token', 'legacy-token');
		routes['/api/auth/session/cookie'] = () => json({ error: 'unauthorized', message: 'x' }, 401);
		await app.auth.loadMe();
		expect(localStorage.getItem('qinqin.token')).toBeNull();
		expect(localStorage.getItem('qinqin.sessionKey')).toBeNull();
		expect(app.auth.state.token).toBeNull();
	});

	it('a second tab whose move lost the race follows the first tab', async () => {
		localStorage.setItem('qinqin.token', 'legacy-token');
		routes['/api/auth/session/cookie'] = () => {
			// The first tab moved the session and stored its key while this request was out.
			localStorage.removeItem('qinqin.token');
			localStorage.setItem('qinqin.sessionKey', K);
			return json({ error: 'unauthorized', message: 'x' }, 401);
		};
		await app.auth.loadMe();
		expect(app.auth.state).toEqual({ token: K, user });
	});

	it('signing out sends the key once and forgets it', async () => {
		await app.auth.signIn('ada', 'pw');
		app.auth.logout();
		await vi.waitFor(() => expect(calls('/api/auth/logout')).toHaveLength(1));
		expect(calls('/api/auth/logout')[0].get('x-qinqin-csrf')).toBe(K);
		expect(localStorage.getItem('qinqin.sessionKey')).toBeNull();
		expect(app.auth.state.token).toBeNull();
	});
});
