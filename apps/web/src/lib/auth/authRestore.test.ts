// #485: the start takes the saved `me` of the session at once; `me` from the server replaces it behind.

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Auth, type AuthState } from './auth.svelte';
import { TOKEN_KEY, clearToken, setSessionKey } from '#lib/api/client.ts';
import { memoryStorage } from '#lib/testing/context.ts';
import type { SavedCopies } from '#lib/pwa/savedCopies.ts';

const KEY = '0123456789abcdef0123456789abcdef';
const user = {
	id: 4,
	username: 'ada',
	admin: false,
	email: null,
	emailVerified: false,
	mustChangePassword: false,
	createdAt: '2026-01-01T00:00:00Z'
};

function savedWith(copies: Record<string, unknown>): SavedCopies {
	return {
		read: async <T>(path: string) => copies[path] as T | undefined,
		get: async (path: string) => copies[path]
	};
}

function auth(saved: SavedCopies | null, api = vi.fn(async () => ({ ...user, username: 'ada (fresh)' }))) {
	const states: AuthState[] = [];
	const local = memoryStorage();
	const a = new Auth({ api: api as never, local: () => local, session: () => null, window: null, saved }, (state) =>
		states.push(state)
	);
	return { a, states, api };
}

beforeEach(() => {
	vi.stubGlobal('localStorage', memoryStorage());
	setSessionKey(KEY);
});
afterEach(() => {
	clearToken();
	vi.unstubAllGlobals();
});

describe('Auth.restore (#485)', () => {
	it("takes the session's saved me at once, before any request, and loadMe replaces it", async () => {
		const { a, api } = auth(savedWith({ '/api/auth/me': user }));
		expect(await a.restore()).toBe(true);
		expect(a.user?.username).toBe('ada');
		expect(a.token).toBe(KEY);
		expect(api).not.toHaveBeenCalled();
		expect(a.restored).toBe(true);
		await a.loadMe();
		expect(a.user?.username).toBe('ada (fresh)');
		expect(a.restored).toBe(false);
	});

	it('takes nothing without a copy, a session, or with a copy that is not a user', async () => {
		expect(await auth(savedWith({})).a.restore()).toBe(false);
		expect(await auth(null).a.restore()).toBe(false);
		expect(await auth(savedWith({ '/api/auth/me': { error: 'x' } })).a.restore()).toBe(false);
		clearToken();
		const signedOut = auth(savedWith({ '/api/auth/me': user }));
		expect(await signedOut.a.restore()).toBe(false);
		expect(signedOut.states).toEqual([]);
	});

	it('a legacy bearer token moves to the cookie first: no saved copy is taken for it', async () => {
		clearToken();
		localStorage.setItem(TOKEN_KEY, 'legacy-token');
		expect(await auth(savedWith({ '/api/auth/me': user })).a.restore()).toBe(false);
	});
});
