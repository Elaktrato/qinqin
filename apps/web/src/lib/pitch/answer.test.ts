import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/pitch/answer.json';
import { decodePitchAnswer } from './answer';

// Contract 128 (docs/contracts/pitch/answer.json): GET /api/entries/{id}/pitch.
describe('pitch/answer', () => {
	for (const c of fixture.decode) {
		it(`decodes: ${c.name}`, () => {
			expect(decodePitchAnswer(c.answer)).toEqual(c.pitch);
		});
	}
	it('decodes every answer of the lookups unchanged', () => {
		for (const c of fixture.lookups) {
			expect(decodePitchAnswer({ pitch: c.pitch }), c.name).toEqual(c.pitch);
		}
	});
});
