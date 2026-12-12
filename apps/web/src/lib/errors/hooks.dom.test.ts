// The client hook reports an uncaught error (#490, lib/errors/report.ts): once per error, with the route id and
// never the address; nothing for a 404, a failed start the boot retry reloads, or while signed out.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { SESSION_KEY } from '#lib/api/client.ts';
import { handleError } from '../../hooks.client';

type Input = Parameters<typeof handleError>[0];

function input(
	error: unknown,
	kind: 'unknown' | 'framework' = 'unknown',
	route: string | null = '/grammar/[...rest]'
): Input {
	const event = {
		url: new URL('http://x/grammar/ja-grammar/n5-desu/practice?ws=3'),
		params: { rest: 'ja-grammar/n5-desu/practice' },
		route: { id: route }
	};
	return { kind, error, event } as unknown as Input;
}

let fetchMock: ReturnType<typeof vi.fn>;

beforeEach(() => {
	fetchMock = vi.fn(() => Promise.resolve(new Response(null, { status: 204 })));
	vi.stubGlobal('fetch', fetchMock);
	localStorage.setItem(SESSION_KEY, 'key-1');
});

afterEach(() => {
	vi.unstubAllGlobals();
	localStorage.clear();
});

function reports(): Record<string, unknown>[] {
	return fetchMock.mock.calls
		.filter(([path]) => path === '/api/client-errors')
		.map(([, init]) => JSON.parse((init as RequestInit).body as string));
}

describe('handleError reports', () => {
	it('an uncaught error once: the route id, the name, the scrubbed message, the version and the client', async () => {
		await handleError(input(new TypeError("Cannot read properties of undefined (reading 'best') #490-a")));
		await handleError(input(new TypeError("Cannot read properties of undefined (reading 'best') #490-a")));
		expect(fetchMock).toHaveBeenCalledTimes(1);
		const [path, init] = fetchMock.mock.calls[0] as [string, RequestInit];
		expect(path).toBe('/api/client-errors');
		expect(init.method).toBe('POST');
		expect(reports()).toEqual([
			{
				route: '/grammar/[...rest]',
				name: 'TypeError',
				message: "Cannot read properties of undefined (reading 'best') ##-a",
				version: expect.any(String),
				client: 'web'
			}
		]);
		expect(String(init.body)).not.toContain('n5-desu');
	});

	it("nothing for SvelteKit's own errors, such as a 404", async () => {
		await handleError(input({ status: 404, message: 'Not Found' }, 'framework', null));
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it('nothing while signed out', async () => {
		localStorage.clear();
		await handleError(input(new TypeError('boom #490-c')));
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it('nothing for a failed start the boot retry reloads', async () => {
		(window as unknown as { qqBootRetry?: unknown }).qqBootRetry = vi.fn(() => true);
		try {
			await handleError(input(new TypeError('Failed to fetch dynamically imported module: #490-d')));
			expect(fetchMock).not.toHaveBeenCalled();
		} finally {
			delete (window as unknown as { qqBootRetry?: unknown }).qqBootRetry;
		}
	});
});
