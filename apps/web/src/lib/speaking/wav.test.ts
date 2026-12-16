import { describe, expect, it } from 'vitest';
import { wavOf, HEARING_RATE } from './wav';

describe('wavOf', () => {
	it('writes a 16 kHz mono 16-bit WAV', () => {
		const w = wavOf(new Float32Array(16000).fill(0.5), 16000);
		expect(w).not.toBeNull();
		const v = new DataView(w!.buffer);
		expect(String.fromCharCode(...w!.subarray(0, 4))).toBe('RIFF');
		expect(String.fromCharCode(...w!.subarray(8, 12))).toBe('WAVE');
		expect(v.getUint16(22, true)).toBe(1);
		expect(v.getUint32(24, true)).toBe(HEARING_RATE);
		expect(v.getUint16(34, true)).toBe(16);
		expect(v.getUint32(40, true)).toBe(32000);
		expect(v.getInt16(44, true)).toBe(Math.trunc(0.5 * 0x7fff));
	});
	it('resamples, cuts at 15 s and refuses less than 0.3 s', () => {
		expect(wavOf(new Float32Array(48000), 48000)!.length).toBe(44 + 32000);
		expect(wavOf(new Float32Array(16000 * 20), 16000)!.length).toBe(44 + 15 * 32000);
		expect(wavOf(new Float32Array(4000), 16000)).toBeNull();
	});
	it('clips loud samples and writes NaN as silence', () => {
		const w = wavOf(new Float32Array([2, -2, NaN, ...new Float32Array(6000)]), 16000)!;
		const v = new DataView(w.buffer);
		expect([v.getInt16(44, true), v.getInt16(46, true), v.getInt16(48, true)]).toEqual([0x7fff, -0x8000, 0]);
	});
});
