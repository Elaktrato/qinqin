import { describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/search.ts', () => ({ search: vi.fn() }));
vi.mock('#lib/api/entries.ts', () => ({ getEntry: vi.fn() }));

import { ApiError } from '#lib/api/client.ts';
import { getEntry } from '#lib/api/entries.ts';
import { search } from '#lib/api/search.ts';
import type { Entry, OfflineMarked, SearchHit } from '#lib/api/types.ts';
import { getEntryOrOffline, isOfflineCopy, isUnreachable, searchOrOffline, withOffline } from './fallback';

const hit = { id: 1, written: '好', source: 'written' } as unknown as SearchHit;

describe('isUnreachable', () => {
	it('is a failed fetch or a gateway answer, never an abort or another error answer', () => {
		expect(isUnreachable(new TypeError('Failed to fetch'))).toBe(true);
		for (const s of [502, 503, 504]) expect(isUnreachable(new ApiError(s, 'x'))).toBe(true);
		for (const s of [400, 401, 403, 404, 429, 500]) expect(isUnreachable(new ApiError(s, 'x'))).toBe(false);
		expect(isUnreachable(new DOMException('aborted', 'AbortError'))).toBe(false);
		expect(isUnreachable(new Error('boom'))).toBe(false);
		expect(isUnreachable('nope')).toBe(false);
	});
});

describe('withOffline', () => {
	it('keeps the server\'s answer and never asks the device then', async () => {
		const offline = vi.fn(async () => 2);
		expect(await withOffline(async () => 1, offline)).toEqual({ value: 1, offline: false });
		expect(offline).not.toHaveBeenCalled();
	});

	it('asks the device when the server cannot be reached', async () => {
		expect(await withOffline(() => Promise.reject(new TypeError('offline')), async () => 2)).toEqual({ value: 2, offline: true });
	});

	it('keeps the server\'s error for any other failure, a device that cannot answer or fails, or no device', async () => {
		const notFound = new ApiError(404, '{"error":"not_found","message":"x"}');
		await expect(withOffline(() => Promise.reject(notFound), async () => 2)).rejects.toBe(notFound);
		const down = new TypeError('offline');
		await expect(withOffline(() => Promise.reject(down), async () => null)).rejects.toBe(down);
		await expect(withOffline(() => Promise.reject(down), () => Promise.reject(new Error('idb')))).rejects.toBe(down);
		await expect(withOffline(() => Promise.reject(down), undefined)).rejects.toBe(down);
	});
});

describe('searchOrOffline and getEntryOrOffline', () => {
	it('pass the query to the device and say who answered', async () => {
		vi.mocked(search).mockRejectedValueOnce(new ApiError(503, 'x'));
		const offline = vi.fn(async () => [hit]);
		expect(await searchOrOffline('zh', 'hao', { kind: 'word' }, offline)).toEqual({ hits: [hit], offline: true });
		expect(offline).toHaveBeenCalledWith('zh', 'hao', { kind: 'word' });
		vi.mocked(search).mockResolvedValueOnce([hit]);
		expect(await searchOrOffline('zh', 'hao', {}, offline)).toEqual({ hits: [hit], offline: false });
	});

	it('answer the entry from the device, marked as an offline copy', async () => {
		const copy = { id: 5, offline: true } as unknown as OfflineMarked<Entry>;
		vi.mocked(getEntry).mockRejectedValueOnce(new TypeError('offline'));
		const got = await getEntryOrOffline(5, async (id) => (id === 5 ? copy : null));
		expect(got).toBe(copy);
		expect(isOfflineCopy(got)).toBe(true);
		vi.mocked(getEntry).mockResolvedValueOnce({ id: 5 } as Entry);
		expect(isOfflineCopy(await getEntryOrOffline(5, async () => copy))).toBe(false);
	});
});
