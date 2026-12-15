// Voicing and the pitch contour (#213): which frames carry a voice, their pitch with octave slips repaired and
// smoothed, as semitones relative to the speaker's own median, so a low and a high voice compare by shape.

import type { PitchFrame } from './yin';

export interface VoicingOptions {
	/** Highest aperiodicity a voiced frame may have (default 0.25). */
	maxAperiodicity?: number;
	/** Frames this many dB below the loudest frame are not voiced (default −35). */
	floorDb?: number;
	/** Voiced runs shorter than this many frames are dropped (default 3). */
	minRun?: number;
}

export interface ContourPoint {
	/** Seconds from the start of the take. */
	time: number;
	/** Semitones relative to the speaker's median pitch; null where the frame is not voiced. */
	st: number | null;
	/** Level in dB below the loudest frame (0 at the loudest, −60 at most). */
	level: number;
}

export interface Contour {
	/** One point per frame from the first voiced frame to the last; empty when nothing was voiced. */
	points: ContourPoint[];
	/** The speaker's median pitch over the voiced frames, or null. */
	medianHz: number | null;
	/** Time of the first and last voiced frame (0 when there is none). */
	start: number;
	end: number;
}

const DEFAULTS = { maxAperiodicity: 0.25, floorDb: -35, minRun: 3 } as const;
const MIN_LEVEL = -60;

/** semitones: the interval from `reference` to `f` (12 per octave). */
export function semitones(f: number, reference: number): number {
	return 12 * Math.log2(f / reference);
}

function median(xs: number[]): number {
	const s = [...xs].sort((a, b) => a - b);
	const mid = s.length >> 1;
	return s.length % 2 ? s[mid] : (s[mid - 1] + s[mid]) / 2;
}

/** voicing: per frame, whether it carries a voice. */
export function voicing(frames: readonly PitchFrame[], options: VoicingOptions = {}): boolean[] {
	const o = { ...DEFAULTS, ...options };
	const loudest = Math.max(0, ...frames.map((f) => f.energy));
	const gate = loudest * 10 ** (o.floorDb / 20);
	const v = frames.map(
		(f) => f.hz !== null && f.energy > 0 && f.energy >= gate && f.aperiodicity <= o.maxAperiodicity
	);
	// Drop voiced islands too short to be a syllable's voice (clicks, a noise frame that happened to look periodic).
	for (let i = 0; i < v.length;) {
		if (!v[i]) {
			i++;
			continue;
		}
		let j = i;
		while (j < v.length && v[j]) j++;
		if (j - i < o.minRun) for (let k = i; k < j; k++) v[k] = false;
		i = j;
	}
	return v;
}

/** The voiced pitches within `radius` frames of `i` (not `i` itself). */
function neighbours(pitch: (number | null)[], i: number, radius: number): number[] {
	const out: number[] = [];
	for (let k = Math.max(0, i - radius); k <= Math.min(pitch.length - 1, i + radius); k++) {
		const p = pitch[k];
		if (k !== i && p !== null) out.push(p);
	}
	return out;
}

/** toContour: the voiced pitch as semitones relative to the speaker's median, trimmed to the voice. */
export function toContour(frames: readonly PitchFrame[], options: VoicingOptions = {}): Contour {
	const v = voicing(frames, options);
	let pitch: (number | null)[] = frames.map((f, i) => (v[i] ? f.hz : null));

	// Octave slips: a frame an octave off its neighbours' median is folded back.
	pitch = pitch.map((p, i) => {
		if (p === null) return p;
		const around = neighbours(pitch, i, 4);
		if (around.length < 2) return p;
		const octaves = Math.log2(p / median(around));
		if (Math.abs(octaves - 1) < 0.2) return p / 2;
		if (Math.abs(octaves + 1) < 0.2) return p * 2;
		return p;
	});
	// A 5-frame median over the voiced neighbours smooths jitter without blurring a turn.
	pitch = pitch.map((p, i) => (p === null ? p : median([p, ...neighbours(pitch, i, 2)])));

	const voiced = pitch.filter((p): p is number => p !== null);
	if (voiced.length === 0) return { points: [], medianHz: null, start: 0, end: 0 };
	const medianHz = median(voiced);
	const first = pitch.findIndex((p) => p !== null);
	const last = pitch.length - 1 - [...pitch].reverse().findIndex((p) => p !== null);
	const loudest = Math.max(...frames.map((f) => f.energy));
	const points: ContourPoint[] = [];
	for (let i = first; i <= last; i++) {
		const p = pitch[i];
		const e = frames[i].energy;
		points.push({
			time: frames[i].time,
			st: p === null ? null : semitones(p, medianHz),
			level: e > 0 ? Math.max(MIN_LEVEL, 20 * Math.log10(e / loudest)) : MIN_LEVEL
		});
	}
	return { points, medianHz, start: frames[first].time, end: frames[last].time };
}
