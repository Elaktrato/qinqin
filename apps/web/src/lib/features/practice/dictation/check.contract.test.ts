import { describe, expect, it } from 'vitest';
import fx from '../../../../../../../docs/contracts/dictation/check.json';
import type { SegmentMatch } from '#lib/api/types.ts';
import { checkDictation, HARD_SHARE } from './check';

describe('docs/contracts/dictation/check.json', () => {
	it('has its header', () => {
		expect(fx.version).toBe(1);
		expect(fx.rule).toBe('dictation/check');
		expect(fx.hardShare).toBe(HARD_SHARE);
	});
	for (const c of fx.cases) {
		it(c.name, () => {
			expect(
				checkDictation(c.text, c.matches as SegmentMatch[], c.answer, c.saved ?? [], c.language ?? '')
			).toEqual(c.expect);
		});
	}
});
