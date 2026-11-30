// docs/contracts/readnext/suggest.json "cases": the suggestion rule (a client rule).
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/readnext/suggest.json';
import { rankCandidates, shownCandidates } from './suggest';

describe('read next suggestion rule (contract)', () => {
	it('is the fixture rule', () => expect(fixture.rule).toBe('readnext/suggest'));
	for (const c of fixture.cases) {
		it(c.name, () => {
			const ranked = rankCandidates(c.candidates, c.target);
			expect(ranked.map((r) => ({ key: r.candidate.key, band: r.band }))).toEqual(c.expect.order);
			const shown = shownCandidates(ranked, c.limit);
			expect(shown.items.map((r) => r.candidate.key)).toEqual(c.expect.shown);
			expect(shown.fallback).toBe(c.expect.fallback);
		});
	}
});
