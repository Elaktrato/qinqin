// The water's logic (#357, design §7): the pond drawn from a seed, the ripple delays, the ring strengths and the
// course stream.
import { describe, expect, it } from 'vitest';
import {
	KOI_MAX,
	RIPPLE_MAX_DELAY_MS,
	pond,
	prefersReducedMotion,
	rippleDelays,
	rippleRings,
	seeded,
	streamPath
} from './water';

describe('pond', () => {
	it('the same seed draws the same pond', () => {
		expect(pond(7, 6, 390, 400)).toEqual(pond(7, 6, 390, 400));
		expect(pond(11, 9, 390, 560)).toEqual(pond(11, 9, 390, 560));
	});

	it('another seed draws another pond', () => {
		expect(pond(7, 6, 390, 400)).not.toEqual(pond(8, 6, 390, 400));
	});

	it('draws the board KoiField for seed 7 (the same random sequence as the canvas)', () => {
		// The canvas board's mulberry32: the first koi of seed 7, 390 × 400.
		const rnd = seeded(7);
		const kind = Math.floor(rnd() * 3);
		const x = Math.round(30 + rnd() * (390 - 60));
		const y = Math.round(40 + rnd() * (400 - 80));
		const first = pond(7, 6, 390, 400).koi[0];
		expect([first.kind, first.x, first.y]).toEqual([kind, x, y]);
	});

	it('keeps the count (0 to 24) and every koi inside the field', () => {
		expect(pond(3, 0, 390, 220).koi).toEqual([]);
		expect(pond(3, 4, 390, 220).koi).toHaveLength(4);
		expect(pond(3, 99, 390, 220).koi).toHaveLength(KOI_MAX);
		expect(pond(3, -2, 390, 220).koi).toHaveLength(0);
		for (const k of pond(5, 24, 390, 560).koi) {
			expect(k.x).toBeGreaterThanOrEqual(30);
			expect(k.x).toBeLessThanOrEqual(360);
			expect(k.y).toBeGreaterThanOrEqual(40);
			expect(k.y).toBeLessThanOrEqual(520);
			expect(k.rotate).toBeGreaterThanOrEqual(0);
			expect(k.rotate).toBeLessThanOrEqual(360);
			expect(k.scale).toBeGreaterThanOrEqual(0.55);
			expect(k.scale).toBeLessThanOrEqual(1.15);
			expect(k.opacity).toBeGreaterThan(0);
			expect(k.opacity).toBeLessThan(0.35);
			expect([0, 1, 2]).toContain(k.kind);
			expect(k.swim.duration).toBeGreaterThanOrEqual(14);
			expect(k.swim.duration).toBeLessThanOrEqual(22);
			expect(k.swim.delay).toBeLessThanOrEqual(0);
		}
	});

	it('has half as many ring sets as koi (at least one), three rings each, fading outwards', () => {
		const p = pond(7, 6, 390, 400);
		expect(p.rings).toHaveLength(9);
		expect(pond(7, 1, 390, 400).rings).toHaveLength(3);
		expect(pond(7, 0, 390, 400).rings).toHaveLength(3);
		const [a, b, c] = p.rings;
		expect([a.d, b.d, c.d]).toEqual([44, 80, 120]);
		expect(a.opacity).toBeGreaterThan(b.opacity);
		expect(b.opacity).toBeGreaterThan(c.opacity);
	});

	it('any seed number works (non-integers and negatives are folded to an unsigned integer)', () => {
		expect(pond(-1, 2, 100, 100)).toEqual(pond(-1, 2, 100, 100));
		expect(pond(2.7, 2, 100, 100)).toEqual(pond(2, 2, 100, 100));
	});
});

describe('rippleDelays', () => {
	it('gives every day a start between 0 and 3.2 s', () => {
		expect(RIPPLE_MAX_DELAY_MS).toBe(3200);
		const random = seeded(42);
		for (let round = 0; round < 50; round++) {
			for (const d of rippleDelays(28, random)) {
				expect(Number.isInteger(d)).toBe(true);
				expect(d).toBeGreaterThanOrEqual(0);
				expect(d).toBeLessThanOrEqual(RIPPLE_MAX_DELAY_MS);
			}
		}
	});

	it('stays within 3.2 s at the ends of the random range', () => {
		expect(rippleDelays(2, () => 0)).toEqual([0, 0]);
		expect(rippleDelays(1, () => 0.9999999)).toEqual([3200]);
		expect(rippleDelays(1, () => 1)).toEqual([3200]);
		expect(rippleDelays(0, Math.random)).toEqual([]);
	});

	it('does not run top to bottom (random, not in order)', () => {
		const d = rippleDelays(7, seeded(3));
		expect([...d].sort((a, b) => a - b)).not.toEqual(d);
	});
});

describe('rippleRings', () => {
	it('a full day has three rings, fading outwards', () => {
		const r = rippleRings(1, false);
		expect(r.rings.map((o) => o > 0)).toEqual([true, true, true]);
		expect(r.rings[0]).toBeGreaterThan(r.rings[1]);
		expect(r.rings[1]).toBeGreaterThan(r.rings[2]);
		expect(r.dashed).toBe(false);
	});

	it('a light day one ring, a middle day two', () => {
		expect(rippleRings(0.25, false).rings.map((o) => o > 0)).toEqual([true, false, false]);
		expect(rippleRings(0.5, false).rings.map((o) => o > 0)).toEqual([true, true, false]);
	});

	it('no study: a faint drop and no ring; a vacation day: a dashed first ring and no drop', () => {
		expect(rippleRings(0, false)).toEqual({ dot: { r: 2.2, opacity: 0.18 }, rings: [0, 0, 0], dashed: false });
		const vac = rippleRings(0, true);
		expect(vac.dot.opacity).toBe(0);
		expect(vac.dashed).toBe(true);
		expect(vac.rings[0]).toBeGreaterThan(0);
	});

	it('a stronger day has a bigger, darker drop; the strength is clamped to 0–1', () => {
		expect(rippleRings(1, false).dot.r).toBeGreaterThan(rippleRings(0.25, false).dot.r);
		expect(rippleRings(1, false).dot.opacity).toBeGreaterThan(rippleRings(0.25, false).dot.opacity);
		expect(rippleRings(7, false)).toEqual(rippleRings(1, false));
		expect(rippleRings(-1, false)).toEqual(rippleRings(0, false));
	});
});

describe('streamPath', () => {
	it('runs from above the first point through every point and on past the last', () => {
		const path = streamPath([
			{ x: 91, y: 39 },
			{ x: 195, y: 115 }
		]);
		expect(path).toBe('M91 -1 C91 19 91 19 91 39 C91 77 195 77 195 115 C195 155 195 175 195 205');
	});

	it('is empty without points', () => {
		expect(streamPath([])).toBe('');
	});
});

describe('prefersReducedMotion', () => {
	it('reads the device setting, and is false where it cannot be read', () => {
		const win = (matches: boolean) => ({
			matchMedia: (q: string) => ({ matches: q === '(prefers-reduced-motion: reduce)' && matches })
		});
		expect(prefersReducedMotion(win(true) as never)).toBe(true);
		expect(prefersReducedMotion(win(false) as never)).toBe(false);
		expect(prefersReducedMotion({} as never)).toBe(false);
		expect(prefersReducedMotion(null)).toBe(false);
	});
});
