import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/glyph-forms/answer.json';
import { decodeGlyphForms, GLYPH_SCRIPTS, SCRIPT_KEYS } from './glyphForms';

describe('glyph-forms/answer (docs/contracts/glyph-forms/answer.json)', () => {
	for (const c of fixture.cases) {
		it(c.name, () => {
			expect(decodeGlyphForms(c.answer)).toEqual(c.forms);
		});
	}

	it('labels every script', () => {
		expect(Object.keys(SCRIPT_KEYS)).toEqual([...GLYPH_SCRIPTS]);
	});
});
