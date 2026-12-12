// The analysis of one take (#213): samples in, the pitch contour (and the sound wave, #492) out. What the worker runs; pure.

import { toContour, type Contour } from './contour';
import { ANALYSIS_RATE, resample } from './resample';
import { trackPitch } from './yin';
import { waveform, type Waveform } from './waveform';

/** The longest take analysed, in seconds; the rest is cut (bounded CPU and memory on phones). */
export const MAX_TAKE_SECONDS = 20;

export interface Analysis {
	contour: Contour;
	/** The length analysed, in seconds. */
	seconds: number;
	/** Whether the take was longer than MAX_TAKE_SECONDS and was cut. */
	truncated: boolean;
	/** The sound wave of what was analysed, for the side-by-side view (#492). */
	waveform: Waveform;
}

/** analyse: the contour of a mono take at `sampleRate`. */
export function analyse(samples: Float32Array, sampleRate: number): Analysis {
	const max = Math.floor(MAX_TAKE_SECONDS * sampleRate);
	const truncated = samples.length > max;
	const kept = truncated ? samples.subarray(0, max) : samples;
	const wave = waveform(kept, sampleRate);
	const x = resample(kept, sampleRate, ANALYSIS_RATE);
	return {
		contour: toContour(trackPitch(x, ANALYSIS_RATE)),
		seconds: kept.length / sampleRate,
		truncated,
		waveform: wave
	};
}
