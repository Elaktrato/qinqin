import { describe, expect, it } from 'vitest';
import {
	PIECE_MAX_MS,
	PIECE_RATE,
	PieceCutter,
	cutFrame,
	frameLevels,
	speechFrames,
	speechThreshold,
	wavOfPiece
} from './autoPieces';

/** Sound in stretches: [ms, loud] pairs; loud is a 200 Hz tone, quiet a faint hiss. */
function sound(parts: [number, boolean][]): Float32Array {
	const total = parts.reduce((n, [ms]) => n + (ms * PIECE_RATE) / 1000, 0);
	const out = new Float32Array(total);
	let i = 0;
	let seed = 1;
	for (const [ms, loud] of parts) {
		for (let k = 0; k < (ms * PIECE_RATE) / 1000; k++, i++) {
			seed = (seed * 16807) % 2147483647;
			const hiss = ((seed / 2147483647) * 2 - 1) * 0.001;
			out[i] = loud ? 0.3 * Math.sin((2 * Math.PI * 200 * i) / PIECE_RATE) : hiss;
		}
	}
	return out;
}

describe('the speech in a stretch of sound', () => {
	it('finds the loud stretches above the quiet floor, closing short gaps and dropping clicks', () => {
		const s = sound([
			[500, false],
			[1000, true],
			[100, false], // a breath: not a pause
			[1000, true],
			[600, false],
			[60, true], // a click
			[600, false],
			[800, true],
			[400, false]
		]);
		const levels = frameLevels(s);
		const spans = speechFrames(levels, speechThreshold(levels));
		expect(spans.map(([a, b]) => [a * 20, b * 20])).toEqual([
			[500, 2600],
			[3860, 4660]
		]);
	});

	it('reads digital silence as nothing loud', () => {
		const levels = frameLevels(new Float32Array(PIECE_RATE));
		expect(speechFrames(levels, speechThreshold(levels))).toEqual([]);
	});
});

describe('where a piece ends', () => {
	it('waits for more sound until there is enough, and takes the rest at the end', () => {
		const levels = frameLevels(sound([[10_000, true]]));
		expect(cutFrame(levels, [[0, 500]], false)).toBeNull();
		expect(cutFrame(levels, [[0, 500]], true)).toBe(500);
	});

	it('ends in the middle of the longest pause between 15 and 28 s', () => {
		const s = sound([
			[14_000, true],
			[400, false],
			[3_000, true],
			[900, false], // the longest, its middle at 17.85 s
			[5_000, true],
			[500, false],
			[10_000, true]
		]);
		const levels = frameLevels(s);
		const cut = cutFrame(levels, speechFrames(levels, speechThreshold(levels)), false)!;
		expect(cut * 20).toBeGreaterThan(17_400);
		expect(cut * 20).toBeLessThan(18_300);
	});

	it('ends at the quietest moment when nobody pauses', () => {
		const s = sound([[40_000, true]]);
		for (let i = 20 * PIECE_RATE; i < 20.2 * PIECE_RATE; i++) s[i] *= 0.5;
		const levels = frameLevels(s);
		const cut = cutFrame(levels, speechFrames(levels, speechThreshold(levels)), false)!;
		expect(cut * 20).toBeGreaterThanOrEqual(20_000);
		expect(cut * 20).toBeLessThanOrEqual(20_200);
	});
});

describe('PieceCutter', () => {
	it('cuts a long recording into pieces of at most 30 s, trimmed to their speech, in file time', () => {
		const parts: [number, boolean][] = [[2_000, false]];
		for (let k = 0; k < 20; k++) parts.push([4_000, true], [700, false]);
		const all = sound(parts);
		const cutter = new PieceCutter();
		// Fed in uneven parts, as a decoder hands them out.
		const pieces = [];
		for (let i = 0; i < all.length; i += 7 * PIECE_RATE + 123) {
			cutter.push(all.subarray(i, Math.min(all.length, i + 7 * PIECE_RATE + 123)), i);
			pieces.push(...cutter.take());
		}
		pieces.push(...cutter.take(true));
		expect(pieces.length).toBeGreaterThanOrEqual(4);
		const spans = pieces.flatMap((p) => p.spans);
		expect(spans).toHaveLength(20);
		expect(spans[0].start).toBeCloseTo(2_000, -2);
		for (const [k, s] of spans.entries()) {
			expect(s.start).toBeCloseTo(2_000 + k * 4_700, -2);
			expect(s.end - s.start).toBeCloseTo(4_000, -2);
		}
		for (const p of pieces) {
			expect((p.samples.length * 1000) / PIECE_RATE).toBeLessThanOrEqual(PIECE_MAX_MS);
			expect(p.startMs).toBeLessThanOrEqual(p.spans[0].start);
			expect(p.spans[0].start - p.startMs).toBeLessThanOrEqual(200);
		}
	});

	it('skips a piece without speech and fills a gap between parts with silence', () => {
		const cutter = new PieceCutter();
		cutter.push(sound([[1_000, true]]), 0);
		cutter.push(sound([[1_000, true]]), 3 * PIECE_RATE); // two seconds missing
		const pieces = [...cutter.take(true)];
		expect(pieces.flatMap((p) => p.spans.map((s) => [Math.round(s.start / 100), Math.round(s.end / 100)]))).toEqual(
			[
				[0, 10],
				[30, 40]
			]
		);
		const silent = new PieceCutter();
		silent.push(new Float32Array(40 * PIECE_RATE), 0);
		expect([...silent.take(true)]).toEqual([]);
	});
});

describe('wavOfPiece', () => {
	it('writes a 16 kHz mono 16-bit WAV', () => {
		const wav = wavOfPiece(new Float32Array([0, 1, -1, 2]));
		const v = new DataView(wav.buffer);
		expect(new TextDecoder().decode(wav.subarray(0, 4))).toBe('RIFF');
		expect(v.getUint32(24, true)).toBe(16000);
		expect(v.getUint16(22, true)).toBe(1);
		expect(v.getUint32(40, true)).toBe(8);
		expect([v.getInt16(44, true), v.getInt16(46, true), v.getInt16(48, true), v.getInt16(50, true)]).toEqual([
			0, 32767, -32768, 32767
		]);
	});
});
