import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { handChar, mulberry32, unitMedians } from '../../../scripts/handwriting-ink-model.mjs';
import { buildCandidates, recognise } from './recognise';
import { encodeShape } from './shapes';

// The handwriting matcher on the whole Hanzi Writer set (#70): every character with stroke data is a candidate, a
// sample is drawn with the hand model (stroke order shuffled, 10 % of strokes backwards) and ranked. The floors are a
// regression gate a little under the measured rates; HANDWRITING_ACCURACY_N=1000 measures with more characters and
// prints the rates (the numbers in docs/superpowers/plans/2026-12-01-70-handwriting.md).
const dir = join(__dirname, '..', '..', '..', 'node_modules', 'hanzi-writer-data');
const data = readdirSync(dir)
	.filter((f) => f.endsWith('.json') && f !== 'package.json' && [...f.slice(0, -5)].length === 1)
	.map((f) => ({ char: f.slice(0, -5), medians: JSON.parse(readFileSync(join(dir, f), 'utf8')).medians as [number, number][][] }));
const candidates = buildCandidates(Object.fromEntries(data.map((d) => [d.char, encodeShape(d.medians)])));
const N = Number(process.env.HANDWRITING_ACCURACY_N ?? 60);

type Mode = { name: string; options: Parameters<typeof handChar>[2]; top1: number; top5: number; minStrokes?: number };
const MODES: Mode[] = [
	{ name: 'a hand', options: { amp: 1 }, top1: 0.9, top5: 0.95 },
	{ name: 'a sloppy hand', options: { amp: 1.5 }, top1: 0.75, top5: 0.9 },
	{ name: 'two strokes joined', options: { amp: 1, join: true, reverse: 0 }, top1: 0.65, top5: 0.85, minStrokes: 3 },
	{ name: 'one stroke missing', options: { amp: 1, drop: true }, top1: 0.65, top5: 0.85, minStrokes: 4 }
];

describe('handwriting accuracy on the Hanzi Writer data', () => {
	it('has every character as a candidate', () => {
		expect(candidates.chars.length).toBe(data.length);
		expect(data.length).toBeGreaterThan(9000);
	});

	for (const mode of MODES) {
		it(`${mode.name}: the character is first and in the first five often enough`, () => {
			const rnd = mulberry32(7000 + MODES.indexOf(mode));
			const pool = data.filter((d) => d.medians.length >= (mode.minStrokes ?? 1));
			let top1 = 0;
			let top5 = 0;
			let top10 = 0;
			let ms = 0;
			for (let k = 0; k < N; k++) {
				const d = pool[Math.floor(rnd() * pool.length)];
				const ink = handChar(unitMedians(d), rnd, mode.options);
				const t = performance.now();
				const hits = recognise(ink, candidates);
				ms += performance.now() - t;
				const at = hits.findIndex((h) => h.char === d.char);
				if (at === 0) top1++;
				if (at >= 0 && at < 5) top5++;
				if (at >= 0 && at < 10) top10++;
			}
			if (process.env.HANDWRITING_ACCURACY_N) {
				const pc = (v: number) => `${((100 * v) / N).toFixed(1)} %`;
				console.log(`${mode.name} (N=${N}): top-1 ${pc(top1)}, top-5 ${pc(top5)}, top-10 ${pc(top10)}, ${(ms / N).toFixed(1)} ms a lookup`);
			}
			expect(top1 / N).toBeGreaterThanOrEqual(mode.top1);
			expect(top5 / N).toBeGreaterThanOrEqual(mode.top5);
		}, 120_000);
	}
});
