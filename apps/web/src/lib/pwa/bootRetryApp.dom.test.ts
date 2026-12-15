// The app's side of the boot retry (lib/pwa/bootRetry.ts, #444); the script itself: bootRetry.dom.test.ts.
import { describe, expect, it, vi } from 'vitest';
import { markAppStarted, retryFailedStart } from './bootRetry';
import { handleError } from '../../hooks.client';

const failedImport = new TypeError(
	'Failed to fetch dynamically imported module: http://x/_app/immutable/chunks/ja.A1.js'
);

describe('the boot retry, app side', () => {
	it('hands a caught error to the script and reports whether the page reloads', () => {
		const qqBootRetry = vi.fn(() => true);
		expect(retryFailedStart(failedImport, { qqBootRetry })).toBe(true);
		expect(qqBootRetry).toHaveBeenCalledWith(failedImport);
	});

	it('without the script, or when it throws, nothing reloads', () => {
		expect(retryFailedStart(failedImport, {})).toBe(false);
		expect(retryFailedStart(failedImport, undefined)).toBe(false);
		expect(
			retryFailedStart(failedImport, {
				qqBootRetry: () => {
					throw new Error('x');
				}
			})
		).toBe(false);
	});

	it('marks the app started, then ends the count', () => {
		const order: string[] = [];
		markAppStarted(
			{ qqBootStarted: () => void order.push('count cleared') },
			{ setAttribute: (name) => void order.push(name) }
		);
		expect(order).toEqual(['data-app-started', 'count cleared']);
	});

	it('marks the app started without the script', () => {
		const setAttribute = vi.fn();
		markAppStarted({}, { setAttribute });
		expect(setAttribute).toHaveBeenCalledWith('data-app-started', '');
	});
});

describe('the client hook handleError (src/hooks.client.ts)', () => {
	it('hands an error SvelteKit caught (a load, a page module) to the boot retry and keeps the default error', async () => {
		const qqBootRetry = vi.fn(() => true);
		(window as unknown as { qqBootRetry?: unknown }).qqBootRetry = qqBootRetry;
		try {
			const event = { url: new URL('http://x/sources'), params: {}, route: { id: '/sources' } };
			const out = await handleError({ kind: 'unknown', error: failedImport, event } as Parameters<
				typeof handleError
			>[0]);
			expect(qqBootRetry).toHaveBeenCalledWith(failedImport);
			expect(out).toBeUndefined();
		} finally {
			delete (window as unknown as { qqBootRetry?: unknown }).qqBootRetry;
		}
	});
});
