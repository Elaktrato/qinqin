// The last errors of a tab (lib/errors/recent.ts): kept oldest first, the newest ten, in the client error report's
// form; a broken list or an entry out of its form is left out, and remembering never throws.
import { beforeEach, describe, expect, it } from 'vitest';
import { MAX_RECENT_ERRORS, RECENT_ERRORS_KEY, recentErrors, rememberError } from './recent';
import { buildReport } from './report';

beforeEach(() => sessionStorage.clear());

describe('recent errors', () => {
	it('keeps the newest ten, oldest first, with their time in UTC', () => {
		for (let i = 0; i < 12; i++) {
			rememberError(
				buildReport(new TypeError(`broke ${i}`), '/study', 'v1', 'web'),
				new Date(Date.UTC(2026, 11, 17, 9, i))
			);
		}
		const list = recentErrors();
		expect(list).toHaveLength(MAX_RECENT_ERRORS);
		expect(list[0]).toEqual({ at: '2026-12-17T09:02:00Z', route: '/study', name: 'TypeError', message: 'broke #' });
		expect(list.at(-1)?.at).toBe('2026-12-17T09:11:00Z');
	});

	it('leaves out what is not in its form', () => {
		sessionStorage.setItem(
			RECENT_ERRORS_KEY,
			JSON.stringify([
				{ at: '2026-12-17T09:00:00Z', route: '/entry/42?x=1', name: 'Error', message: '' },
				{ at: 'yesterday', route: '/', name: 'Error', message: '' },
				{ at: '2026-12-17T09:00:00Z', route: '/', name: 'Error', message: 'ok' }
			])
		);
		expect(recentErrors()).toEqual([{ at: '2026-12-17T09:00:00Z', route: '/', name: 'Error', message: 'ok' }]);
		sessionStorage.setItem(RECENT_ERRORS_KEY, '{');
		expect(recentErrors()).toEqual([]);
	});

	it('does without storage', () => {
		expect(() => rememberError(buildReport(new Error('x'), '/', 'v1', 'web'), new Date(), null)).not.toThrow();
		expect(recentErrors(null)).toEqual([]);
	});
});
