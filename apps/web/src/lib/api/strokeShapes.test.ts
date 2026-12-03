import { describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/handwriting/route.json';
import { decodeStrokeShapes, fetchStrokeShapes, type StrokeShapesBody } from './strokeShapes';
import { StrokeShapesCache } from '../context/caches';

const { api } = vi.hoisted(() => ({ api: vi.fn() }));
vi.mock('./client', () => ({ api }));

// Contract 69 (docs/contracts/handwriting/route.json): GET /api/stroke-shapes bodies.
describe('decodeStrokeShapes', () => {
	for (const c of fixture.cases) {
		it(`decodes the ${c.language} body`, () => {
			const decoded = decodeStrokeShapes(c.body as StrokeShapesBody);
			expect(decoded.language).toBe(c.language);
			expect(decoded.candidates.chars).toEqual(Object.keys(c.body.chars));
		});
	}

	it('is tolerant: a missing or malformed body is no candidates', () => {
		expect(decodeStrokeShapes(null).candidates.chars).toEqual([]);
		expect(decodeStrokeShapes({ chars: [] } as never).candidates.chars).toEqual([]);
		expect(decodeStrokeShapes({ format: 2, chars: { 一: 'AAAAAAAAAAAA' } } as never).candidates.chars).toEqual([]);
	});
});

describe('fetchStrokeShapes', () => {
	it('asks for the primary language without credentials, once per session', async () => {
		api.mockReset();
		api.mockResolvedValue(fixture.cases[0].body);
		const cache = new StrokeShapesCache();
		const [a, b] = await Promise.all([fetchStrokeShapes(cache, 'zh-TW'), fetchStrokeShapes(cache, 'zh')]);
		expect(a).toBe(b);
		expect(await fetchStrokeShapes(cache, 'ZH')).toBe(a);
		expect(api).toHaveBeenCalledTimes(1);
		expect(api).toHaveBeenCalledWith('/api/stroke-shapes?language=zh', { auth: false });
	});

	it('does not keep a failure', async () => {
		api.mockReset();
		api.mockRejectedValueOnce(new Error('offline'));
		api.mockResolvedValueOnce(fixture.cases[1].body);
		const cache = new StrokeShapesCache();
		await expect(fetchStrokeShapes(cache, 'ja')).rejects.toThrow('offline');
		expect((await fetchStrokeShapes(cache, 'ja')).candidates.chars.length).toBe(4);
	});
});
