import { describe, expect, it } from 'vitest';
import { MIN_TEXT, ratio } from '#lib/theme/contrast.ts';
import { caseColors } from './cases';

describe('caseColors', () => {
	it('reads on the panel of a light and a dark theme, six different colours (the Russian six cases, #721)', () => {
		for (const colors of [
			{ panel: '#ffffff', text: '#1a1a1a' },
			{ panel: '#1e1e1e', text: '#f0f0f0' }
		]) {
			const c = Object.values(caseColors(colors));
			for (const value of c) expect(ratio(value, colors.panel)).toBeGreaterThanOrEqual(MIN_TEXT);
			expect(new Set(c).size).toBe(6);
		}
	});

	it('colours no short-form row', () => {
		expect(Object.keys(caseColors({ panel: '#ffffff', text: '#1a1a1a' }))).not.toContain('short');
	});
});
