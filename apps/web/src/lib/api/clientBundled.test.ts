import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { api, sessionHeaders, setSessionKey, setToken } from './client';
import { setApiOrigin } from './origin';
import { uploadWithProgress } from './upload';

// The web app bundled in the Android app (#456): cross-origin requests with a bearer session, never the cookie's
// session key (docs/contracts/app-origin/).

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

const SERVER = 'http://192.168.1.20:8080';

describe('api client of the bundled web app', () => {
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
		vi.stubGlobal(
			'fetch',
			vi.fn(async () => new Response('{"ok":true}', { status: 200 }))
		);
		setApiOrigin(SERVER);
	});

	afterEach(() => {
		setApiOrigin(null);
		vi.unstubAllGlobals();
	});

	it('sends a request to the server with the bearer and no session-key header', async () => {
		setToken('tok');
		await api('/api/workspaces');
		const [url, init] = vi.mocked(fetch).mock.calls[0];
		expect(url).toBe(`${SERVER}/api/workspaces`);
		// No interface-language header either: CORS allows none of ours (the server reads the account's setting).
		expect(init?.headers).toEqual({ accept: 'application/json', authorization: 'Bearer tok' });
	});

	it('signed out, sends no session header at all (CORS allows none of ours)', () => {
		expect(sessionHeaders('/api/auth/login')).toEqual({});
		setToken('tok');
		expect(sessionHeaders('/api/auth/login', false)).toEqual({});
	});

	it('never sends a cookie session key from earlier storage', () => {
		setSessionKey('k'.repeat(22));
		expect(sessionHeaders('/api/workspaces')).toEqual({});
	});

	it('never sends the bearer to another address', () => {
		setToken('tok');
		expect(sessionHeaders('https://example.org/api/x')).toEqual({});
		expect(sessionHeaders('//example.org/api/x')).toEqual({});
	});

	it('uploads to the server', async () => {
		setToken('tok');
		const opened: string[] = [];
		const headers: Record<string, string> = {};
		const xhr = {
			upload: {} as { onprogress?: unknown },
			open: (_m: string, url: string) => void opened.push(url),
			setRequestHeader: (name: string, value: string) => void (headers[name] = value),
			send(this: { onload?: () => void }) {
				queueMicrotask(() => this.onload?.());
			},
			status: 200,
			responseText: '{}',
			onload: undefined as (() => void) | undefined
		};
		await uploadWithProgress('/api/account/restore', new Blob(['x']), {
			xhr: () => xhr as unknown as XMLHttpRequest
		});
		expect(opened).toEqual([`${SERVER}/api/account/restore`]);
		expect(headers.authorization).toBe('Bearer tok');
	});
});
