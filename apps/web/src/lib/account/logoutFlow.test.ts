import { afterEach, describe, expect, it, vi } from 'vitest';
import { NO_QUEUED } from '#lib/studycore/outbox.ts';
import { decideLogout, logoutTitle, unsentText } from './logoutFlow';

describe('decideLogout', () => {
	it('signs out at once when nothing is waiting (no flush needed)', async () => {
		const flush = vi.fn(async () => {});
		expect(await decideLogout({ pending: () => 0, flush })).toEqual({
			decision: 'signout',
			count: 0,
			kinds: NO_QUEUED
		});
		expect(flush).not.toHaveBeenCalled();
	});

	it('flushes once and signs out when that empties the queue', async () => {
		let n = 3;
		const flush = vi.fn(async () => {
			n = 0;
		});
		expect(await decideLogout({ pending: () => n, flush })).toEqual({
			decision: 'signout',
			count: 0,
			kinds: NO_QUEUED
		});
		expect(flush).toHaveBeenCalledTimes(1);
	});

	it('asks when reviews are still unsent after the flush', async () => {
		const flush = vi.fn(async () => {});
		expect(await decideLogout({ pending: () => 2, flush })).toEqual({
			decision: 'ask',
			count: 2,
			kinds: { ...NO_QUEUED, reviews: 2 }
		});
		expect(flush).toHaveBeenCalledTimes(1);
	});

	it('a failing flush still asks instead of signing out silently', async () => {
		const flush = vi.fn(async () => {
			throw new Error('x');
		});
		expect((await decideLogout({ pending: () => 1, flush })).decision).toBe('ask');
	});
});

describe('decideLogout with a hanging flush', () => {
	afterEach(() => vi.useRealTimers());

	it('gives up after the timeout and asks (a dead network must not freeze sign-out)', async () => {
		vi.useFakeTimers();
		const flush = vi.fn(() => new Promise<void>(() => {}));
		const decided = decideLogout({ pending: () => 2, flush, timeoutMs: 8000 });
		await vi.advanceTimersByTimeAsync(8001);
		expect(await decided).toEqual({ decision: 'ask', count: 2, kinds: { ...NO_QUEUED, reviews: 2 } });
	});

	it('a flush that finishes in time wins', async () => {
		vi.useFakeTimers();
		let n = 1;
		const decided = decideLogout({ pending: () => n, flush: async () => void (n = 0), timeoutMs: 8000 });
		await vi.advanceTimersByTimeAsync(10);
		expect(await decided).toEqual({ decision: 'signout', count: 0, kinds: NO_QUEUED });
	});
});

describe('unsentText', () => {
	it('words the consequence in singular and plural', () => {
		expect(unsentText(1)).toBe(
			'1 review has not been sent yet. If you sign out now it is deleted from this device.'
		);
		expect(unsentText(3)).toBe(
			'3 reviews have not been sent yet. If you sign out now they are deleted from this device.'
		);
	});
});

describe('card changes waiting too (#455)', () => {
	it('asks with the counts by kind, the total as the count', async () => {
		const kinds = { reviews: 3, newCards: 2, changes: 0 };
		expect(await decideLogout({ pending: () => 5, kinds: () => kinds, flush: async () => {} })).toEqual({
			decision: 'ask',
			count: 5,
			kinds
		});
	});

	it('names what waits once cards are among it; reviews alone keep the wording of before', () => {
		expect(logoutTitle({ reviews: 2, newCards: 0, changes: 0 })).toBe('Sign out with unsent reviews?');
		expect(unsentText(2, { reviews: 2, newCards: 0, changes: 0 })).toBe(unsentText(2));
		expect(logoutTitle({ reviews: 3, newCards: 2, changes: 0 })).toBe('Sign out with unsent changes?');
		expect(unsentText(5, { reviews: 3, newCards: 2, changes: 0 })).toBe(
			'Not sent yet: 3 reviews and 2 new cards. If you sign out now, they are deleted from this device.'
		);
		expect(unsentText(1, { reviews: 0, newCards: 0, changes: 1 })).toBe(
			'Not sent yet: 1 card change. If you sign out now, they are deleted from this device.'
		);
		expect(logoutTitle(null)).toBe('Sign out with unsent reviews?');
	});
});
