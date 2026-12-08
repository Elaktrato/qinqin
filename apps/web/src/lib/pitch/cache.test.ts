import { describe, expect, it, vi } from 'vitest';
import { PitchCache, pitchFor } from './cache';
import type { ReadingPitch } from './answer';

const hashi: ReadingPitch = {
	reading: 'はし',
	morae: ['は', 'し'],
	accents: [{ downstep: 2, kind: 'odaka', pattern: 'LHL' }],
	source: { packId: 'unidic-pitch', name: 'UniDic accent types', license: 'BSD-3-Clause' }
};

describe('the session pitch cache (#281)', () => {
	it('asks once per entry; concurrent callers share the request', async () => {
		const cache = new PitchCache();
		const fetcher = vi.fn().mockResolvedValue([hashi]);
		const [a, b] = await Promise.all([pitchFor(cache, 7, fetcher), pitchFor(cache, 7, fetcher)]);
		expect(a).toEqual([hashi]);
		expect(b).toBe(a);
		expect(await pitchFor(cache, 7, fetcher)).toEqual([hashi]);
		expect(fetcher).toHaveBeenCalledTimes(1);
		expect(cache.peek(7)).toEqual([hashi]);
	});

	it('remembers "none"', async () => {
		const cache = new PitchCache();
		const fetcher = vi.fn().mockResolvedValue([]);
		await pitchFor(cache, 3, fetcher);
		await pitchFor(cache, 3, fetcher);
		expect(fetcher).toHaveBeenCalledTimes(1);
		expect(cache.peek(3)).toEqual([]);
	});

	it('answers none on a failure and asks again later', async () => {
		const cache = new PitchCache();
		const fetcher = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValue([hashi]);
		expect(await pitchFor(cache, 5, fetcher)).toEqual([]);
		expect(cache.peek(5)).toBeUndefined();
		expect(await pitchFor(cache, 5, fetcher)).toEqual([hashi]);
		expect(fetcher).toHaveBeenCalledTimes(2);
	});

	it('forgets everything at the session end', async () => {
		const cache = new PitchCache();
		await pitchFor(cache, 1, async () => [hashi]);
		cache.clear();
		expect(cache.peek(1)).toBeUndefined();
	});
});
