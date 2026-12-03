import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/handwriting/shapes.json';
import { decodeShape, encodeShape, SHAPE_ALPHABET, SHAPE_POINTS } from './shapes';

// Contract 69 (docs/contracts/handwriting/shapes.json): the shape string of a character.
describe('handwriting/shapes', () => {
	it('uses the contract points and alphabet', () => {
		expect(SHAPE_POINTS).toBe(fixture.points);
		expect(SHAPE_ALPHABET).toBe(fixture.alphabet);
	});

	for (const c of fixture.cases) {
		it(`encodes ${c.name}`, () => {
			expect(encodeShape(c.medians as [number, number][][])).toBe(c.shape);
		});
	}

	it('decodes a shape string to strokes of six unit points (q / 63)', () => {
		for (const c of fixture.cases) {
			const strokes = decodeShape(c.shape);
			expect(strokes).not.toBeNull();
			expect(strokes!.length).toBe(c.medians.length);
			for (const s of strokes!) {
				expect(s.length).toBe(SHAPE_POINTS);
				for (const p of s) {
					expect(p.x).toBeGreaterThanOrEqual(0);
					expect(p.x).toBeLessThanOrEqual(1);
					expect(Math.round(p.y * 63) / 63).toBeCloseTo(p.y, 12);
				}
			}
		}
		expect(decodeShape('A_AAAAAAAAAA')![0][0]).toEqual({ x: 0, y: 1 });
	});

	it('refuses a string that is empty, not 12 characters per stroke, or outside the alphabet', () => {
		expect(decodeShape('')).toBeNull();
		expect(decodeShape('AAAAAAAAAAA')).toBeNull();
		expect(decodeShape('AAAAAAAAAAA=')).toBeNull();
		expect(decodeShape('AAAAAAAAAAA好')).toBeNull();
	});
});
