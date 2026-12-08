import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/handwriting/match.json';
import { HANDWRITING } from './params';
import { buildCandidates, recognise } from './recognise';
import type { Pt } from '#lib/writing/strokes.ts';

// Contract 69 (docs/contracts/handwriting/match.json): the order-free matcher of the handwriting lookup.
type Expect = { first?: string; within?: number; char?: string; strokes?: [number, number]; empty?: boolean };
const unflat = (a: readonly number[]): Pt[] => {
	const out: Pt[] = [];
	for (let i = 0; i + 1 < a.length; i += 2) out.push({ x: a[i] / fixture.scale, y: a[i + 1] / fixture.scale });
	return out;
};
const candidates = buildCandidates(fixture.candidates as Record<string, string>);
const strokeCount = (ch: string): number => (fixture.candidates as Record<string, string>)[ch].length / 12;

describe('handwriting/match', () => {
	it('uses the contract constants', () => {
		expect(HANDWRITING).toEqual(fixture.params);
	});

	it('builds every fixture candidate', () => {
		expect(candidates.chars.length).toBe(Object.keys(fixture.candidates).length);
	});

	for (const c of fixture.cases as { name: string; ink: number[][]; expect: Expect }[]) {
		it(c.name, () => {
			const hits = recognise(c.ink.map(unflat), candidates);
			expect(hits.length).toBeLessThanOrEqual(fixture.params.results);
			for (let i = 1; i < hits.length; i++) expect(hits[i].cost).toBeGreaterThanOrEqual(hits[i - 1].cost);
			const e = c.expect;
			if (e.empty) expect(hits).toEqual([]);
			if (e.first) expect(hits[0]?.char).toBe(e.first);
			if (e.within && e.char) expect(hits.slice(0, e.within).map((h) => h.char)).toContain(e.char);
			if (e.strokes) {
				expect(hits.length).toBeGreaterThan(0);
				for (const h of hits) {
					expect(h.strokes).toBe(strokeCount(h.char));
					expect(h.strokes).toBeGreaterThanOrEqual(e.strokes[0]);
					expect(h.strokes).toBeLessThanOrEqual(e.strokes[1]);
				}
			}
		});
	}

	it('ranks by stroke count when shapes tie: the same strokes, one candidate with an extra stroke', () => {
		const one = fixture.candidates['一'];
		const set = buildCandidates({ 一: one, 二: one + one.slice(0, 12) });
		const hits = recognise([unflat([1000, 4000, 9000, 4000])], set);
		expect(hits.map((h) => h.char)).toEqual(['一', '二']);
	});

	it('skips a candidate whose shape does not decode', () => {
		const set = buildCandidates({ 一: fixture.candidates['一'], 二: 'not a shape' });
		expect(set.chars).toEqual(['一']);
	});

	it('breaks cost ties by code point', () => {
		const one = fixture.candidates['一'];
		const hits = recognise([unflat([1000, 4000, 9000, 4000])], buildCandidates({ 丁: one, 一: one }));
		expect(hits.map((h) => h.char)).toEqual(['一', '丁']);
	});
});
