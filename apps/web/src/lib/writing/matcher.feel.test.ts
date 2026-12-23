import haoRaw from '../../../node_modules/hanzi-writer-data/好.json?raw';
import xingRaw from '../../../node_modules/hanzi-writer-data/兴.json?raw';
import zheRaw from '../../../node_modules/hanzi-writer-data/着.json?raw';
import { describe, expect, it } from 'vitest';
import * as model from '../../../scripts/writing-ink-model.mjs';
import { matchStroke } from './matcher';
import { parseStrokeData, type Pt } from './strokes';

// The owner signed off the feel of 好 ("the writer is perfect now"): hardening must never make
// it stricter. Every hand-model variant of each of its six strokes, many seeds.
const hao = parseStrokeData('好', JSON.parse(haoRaw))!.medians;
const variants = (m: Pt[], seed: number): [string, Pt[]][] => model.correctVariants(m, model.mulberry32(seed), 4);

describe('好 feel (owner-approved, must not get stricter)', () => {
	hao.forEach((m, i) => {
		it(`stroke ${i + 1}: at least 97 % of hand-drawn variants match`, () => {
			let ok = 0;
			let total = 0;
			for (let seed = 1; seed <= 20; seed++) {
				for (const [, ink] of variants(m, 1000 * i + seed)) {
					const r = matchStroke(ink, hao, i);
					total++;
					if (r.kind === 'match' && r.strokes.length === 1 && r.strokes[0] === i) ok++;
				}
			}
			expect(ok / total).toBeGreaterThanOrEqual(0.97);
		});
	});

	it('stroke 2 as a vague straight line, strokes 4 and 5 with their corner and hook in any form', () => {
		const cases: [number, Pt[] | null][] = [
			[1, model.straight(hao[1])],
			[3, model.cornerRounded(hao[3])],
			[4, model.hookOmitted(hao[4])],
			[4, model.hookExaggerated(hao[4])],
			[4, model.hookExaggerated(hao[4], 3)]
		];
		for (const [i, ink] of cases) {
			expect(ink).not.toBeNull();
			expect(matchStroke(ink!, hao, i)).toMatchObject({ kind: 'match', strokes: [i] });
		}
	});
});

// The owner, on a phone (2026-12-23): 着's short second stroke was hard to get accepted. A finger draws a short
// stroke with as much wobble as a long one, so a short stroke's farthest excursion (maxDev) is judged against at least
// MATCH.shapeFloor; ink with a leg added (two strokes in one motion) keeps the stricter MATCH.addedLegFloor.
const zhe = parseStrokeData('着', JSON.parse(zheRaw))!.medians;

describe('着 stroke 2 drawn with a finger', () => {
	it('at least 90 % of finger-drawn variants match (more wobble and turn, up to 0.1 off)', () => {
		const rnd = model.mulberry32(23);
		let ok = 0;
		const total = 400;
		for (let k = 0; k < total; k++) {
			const a = rnd() * 2 * Math.PI;
			const d = 0.1 * Math.sqrt(rnd());
			const ink = model.shift(
				model.hand(zhe[1], rnd, { amp: 0.04, rotDeg: 15, endFrac: 0.2 }),
				d * Math.cos(a),
				d * Math.sin(a)
			);
			const r = matchStroke(ink, zhe, 1);
			if (r.kind === 'match' && r.strokes.length === 1 && r.strokes[0] === 1) ok++;
		}
		expect(ok / total).toBeGreaterThanOrEqual(0.9);
	});

	it('still misses drawn backwards, or as the dot before it', () => {
		expect(matchStroke([...zhe[1]].reverse(), zhe, 1).kind).toBe('miss');
		expect(matchStroke(zhe[0], zhe, 1)).toMatchObject({ kind: 'miss', reason: 'order' });
	});
});

describe('兴: two of its top dots drawn in one motion', () => {
	const xing = parseStrokeData('兴', JSON.parse(xingRaw))!.medians;
	it('are almost never credited as one dot (at most 2 %)', () => {
		const rnd = model.mulberry32(29);
		let one = 0;
		let total = 0;
		for (let i = 0; i < 2; i++) {
			for (let k = 0; k < 300; k++) {
				const ink = model.hand([...xing[i], ...xing[i + 1]], rnd, { amp: 0.04, rotDeg: 15 });
				const r = matchStroke(ink, xing, i);
				total++;
				if (r.kind === 'match' && r.strokes.length === 1) one++;
			}
		}
		expect(one / total).toBeLessThanOrEqual(0.02);
	});
});
