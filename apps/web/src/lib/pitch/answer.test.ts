import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/pitch/answer.json';
import { accentPatterns, decodePitchAnswer } from './answer';
import { accentKind, patternPitches } from '#lib/speaking/japanese.ts';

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
	it("gives #213's speaking feedback the same pattern, kind and pitches", () => {
		for (const c of fixture.lookups) {
			for (const r of decodePitchAnswer({ pitch: c.pitch }) ?? []) {
				accentPatterns(r).forEach((p, i) => {
					const a = r.accents[i];
					expect(p).toEqual({ morae: r.morae.length, downstep: a.downstep });
					expect(accentKind(p)).toBe(a.kind);
					const pp = patternPitches(p);
					expect(pp.morae.join('') + pp.particle).toBe(a.pattern);
				});
			}
		}
	});
});
