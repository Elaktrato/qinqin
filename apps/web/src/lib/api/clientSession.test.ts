import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// The session cookie (#377, docs/contracts/auth/session-cookie.json): the page keeps only the session's key and
// sends it as X-Qinqin-Csrf; the token itself is an HttpOnly cookie the page never sees.

import {
	CSRF_HEADER,
	INTERFACE_LANGUAGE_HEADER,
	SESSION_KEY,
	TOKEN_KEY,
	api,
	clearToken,
	getToken,
	partitionCredential,
	setApiObserver,
	setSessionKey,
	setToken
} from './client';
import { getLanguage } from '#lib/i18n/index.ts';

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

const K1 = 'a'.repeat(32);
const K2 = 'b'.repeat(32);

function sent(): Headers {
	const [, init] = vi.mocked(fetch).mock.calls.at(-1)!;
	return new Headers(init?.headers);
}

describe('session key transport', () => {
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
		vi.stubGlobal(
			'fetch',
			vi.fn(async () => new Response('{}', { status: 200 }))
		);
		clearToken();
	});
	afterEach(() => {
		vi.unstubAllGlobals();
		setApiObserver(null);
	});

	it('names its storage keys and header as the contract does', () => {
		expect(SESSION_KEY).toBe('qinqin.sessionKey');
		expect(TOKEN_KEY).toBe('qinqin.token');
		expect(CSRF_HEADER).toBe('x-qinqin-csrf');
	});

	it('sends the session key and no bearer when signed in by cookie', async () => {
		setSessionKey(K1);
		await api('/api/auth/me');
		expect(sent().get('x-qinqin-csrf')).toBe(K1);
		expect(sent().get('authorization')).toBeNull();
		expect(getToken()).toBe(K1);
	});

	it('names the resolved interface language on its own API, never to another address', async () => {
		expect(INTERFACE_LANGUAGE_HEADER).toBe('x-qinqin-interface-language');
		await api('/api/entries/7');
		expect(sent().get(INTERFACE_LANGUAGE_HEADER)).toBe(getLanguage());
		expect(getLanguage()).not.toBe('');
		await api('https://example.org/api/x').catch(() => undefined);
		expect(sent().get(INTERFACE_LANGUAGE_HEADER)).toBeNull();
	});

	it('asks for cookie mode while signed out', async () => {
		await api('/api/auth/login', { method: 'POST', body: {} });
		expect(sent().get('x-qinqin-csrf')).toBe('-');
		expect(sent().get('authorization')).toBeNull();
	});

	it('sends no session header with auth off', async () => {
		setSessionKey(K1);
		await api('/api/version', { auth: false });
		expect(sent().get('x-qinqin-csrf')).toBe('-');
	});

	it('keeps a legacy token on the bearer until it moves', async () => {
		localStorage.setItem('qinqin.token', 'legacy');
		await api('/api/auth/me');
		expect(sent().get('authorization')).toBe('Bearer legacy');
		expect(sent().get('x-qinqin-csrf')).toBe('-');
		expect(getToken()).toBe('legacy');
	});

	it('storing a session key forgets the legacy token', () => {
		localStorage.setItem('qinqin.token', 'legacy');
		setSessionKey(K1);
		expect(localStorage.getItem('qinqin.token')).toBeNull();
		expect(localStorage.getItem('qinqin.sessionKey')).toBe(K1);
		expect(getToken()).toBe(K1);
	});

	it('never sends the key to another origin', async () => {
		setSessionKey(K1);
		await api('https://elsewhere.example/api/x');
		expect(sent().get('x-qinqin-csrf')).toBeNull();
	});

	it('a 401 clears the key it was sent with and signs out', async () => {
		setSessionKey(K1);
		const unauthorized = vi.fn();
		setApiObserver({ unauthorized });
		vi.mocked(fetch).mockResolvedValueOnce(new Response('{"error":"unauthorized","message":"x"}', { status: 401 }));
		await expect(api('/api/auth/me')).rejects.toThrow();
		expect(getToken()).toBeNull();
		expect(unauthorized).toHaveBeenCalledOnce();
	});

	it('a 401 for a key another tab has since replaced leaves the new session alone', async () => {
		setSessionKey(K1);
		const unauthorized = vi.fn();
		setApiObserver({ unauthorized });
		vi.mocked(fetch).mockImplementationOnce(async () => {
			// Another tab signed in meanwhile.
			localStorage.setItem('qinqin.sessionKey', K2);
			return new Response('{"error":"unauthorized","message":"x"}', { status: 401 });
		});
		await expect(api('/api/auth/me')).rejects.toThrow();
		expect(localStorage.getItem('qinqin.sessionKey')).toBe(K2);
		expect(unauthorized).not.toHaveBeenCalled();
	});

	it('keeps the key in memory when storage refuses it', async () => {
		vi.stubGlobal('localStorage', {
			getItem: () => null,
			setItem: () => {
				throw new Error('denied');
			},
			removeItem: () => undefined
		});
		setSessionKey(K1);
		expect(getToken()).toBe(K1);
		await api('/api/auth/me');
		expect(sent().get('x-qinqin-csrf')).toBe(K1);
	});

	it('names the credential the service worker partitions by', () => {
		setToken('legacy');
		expect(partitionCredential('legacy')).toBe('Bearer legacy');
		setSessionKey(K1);
		expect(partitionCredential(K1)).toBe(`Session ${K1}`);
	});
});
