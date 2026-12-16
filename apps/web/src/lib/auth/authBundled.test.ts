import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// The web app bundled in the Android app (#456, docs/contracts/app-origin/): it reaches a plain-http server
// cross-origin, so it signs in with a bearer token, keeps it, and never moves it to the cookie.

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));
const { reloadPage } = vi.hoisted(() => ({ reloadPage: vi.fn() }));
vi.mock('#lib/i18n/reloadPage.ts', () => ({ reloadPage }));

import { clearToken } from '#lib/api/client.ts';
import { setApiOrigin } from '#lib/api/origin.ts';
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

const SERVER = 'http://192.168.1.20:8080';
const T = 't'.repeat(64);

function calls(path: string): Headers[] {
	return vi
		.mocked(fetch)
		.mock.calls.filter(([input]) => String(input) === SERVER + path)
		.map(([, init]) => new Headers(init?.headers));
}

describe('auth of the bundled web app', () => {
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
		clearToken();
		setApiOrigin(SERVER);
		routes = {
			'/api/auth/me': () => json(user),
			'/api/auth/login': () => json({ status: 'ok', token: T, user }),
			'/api/auth/logout': () => new Response(null, { status: 204 }),
			'/api/auth/session/cookie': () => json({ session: K })
		};
		vi.stubGlobal(
			'fetch',
			vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
				const url = String(input);
				const route = url.startsWith(SERVER) ? routes[url.slice(SERVER.length)] : undefined;
				return route ? route(init) : new Response('not found', { status: 404 });
			})
		);
		app = createAppContext(fakeDeps(undefined, { local: () => localStorage, window: null }));
		stop = app.start();
	});

	afterEach(() => {
		stop();
		app.dispose();
		setApiOrigin(null);
		vi.unstubAllGlobals();
	});

	it('signs in at the server and keeps the bearer token', async () => {
		const result = await app.auth.signIn('ada', 'pw');
		expect(result.kind).toBe('session');
		expect(localStorage.getItem('qinqin.token')).toBe(T);
		expect(localStorage.getItem('qinqin.sessionKey')).toBeNull();
		expect(app.auth.state).toEqual({ token: T, user });
		expect(calls('/api/auth/login')[0].get('x-qinqin-csrf')).toBeNull();
		expect(calls('/api/auth/me')[0].get('authorization')).toBe(`Bearer ${T}`);
		expect(calls('/api/auth/me')[0].get('x-qinqin-csrf')).toBeNull();
	});

	it('refuses a cookie answer: no cookie reaches the server cross-origin', async () => {
		routes['/api/auth/login'] = () => json({ status: 'ok', session: K, user });
		await expect(app.auth.signIn('ada', 'pw')).rejects.toThrow();
		expect(localStorage.getItem('qinqin.token')).toBeNull();
		expect(localStorage.getItem('qinqin.sessionKey')).toBeNull();
	});

	it('keeps a stored bearer at start: it never moves to the cookie', async () => {
		localStorage.setItem('qinqin.token', T);
		await app.auth.loadMe();
		expect(calls('/api/auth/session/cookie')).toHaveLength(0);
		expect(localStorage.getItem('qinqin.token')).toBe(T);
		expect(app.auth.state).toEqual({ token: T, user });
	});

	it('signing out ends the session on the server and forgets the token', async () => {
		localStorage.setItem('qinqin.token', T);
		await app.auth.loadMe();
		app.auth.logout();
		expect(calls('/api/auth/logout')[0].get('authorization')).toBe(`Bearer ${T}`);
		expect(localStorage.getItem('qinqin.token')).toBeNull();
	});
});
