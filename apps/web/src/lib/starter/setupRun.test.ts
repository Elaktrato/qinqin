import { describe, expect, it, vi } from 'vitest';
import type { Scheme } from '#lib/api/types.ts';
import { firstSchemeLevels } from './setupRun';

const scheme = (id: number, unit: string, packId: string): Scheme => ({
	id,
	name: packId,
	unit,
	language: 'ko',
	packId,
	levels: [{ id: id * 10, ord: 1, name: '1' }]
});

describe('firstSchemeLevels', () => {
	it('offers the word scheme even when a character scheme was installed first', async () => {
		const load = vi.fn(async () => ({ levels: [], entries: new Map() }));
		const found = await firstSchemeLevels('ko', load, async () => [
			scheme(1, 'character', 'ko-hanja'),
			scheme(2, 'word', 'ko-levels')
		]);
		expect(found?.scheme.packId).toBe('ko-levels');
		expect(load).toHaveBeenCalledWith(expect.objectContaining({ packId: 'ko-levels' }));
	});

	it('falls back to a character scheme when the language has no word scheme', async () => {
		const found = await firstSchemeLevels(
			'ko',
			async () => ({ levels: [], entries: new Map() }),
			async () => [scheme(1, 'character', 'ko-hanja')]
		);
		expect(found?.scheme.packId).toBe('ko-hanja');
	});

	it('is null without a declarable scheme', async () => {
		expect(await firstSchemeLevels('ko', vi.fn(), async () => [])).toBeNull();
	});
});
