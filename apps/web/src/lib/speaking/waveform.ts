// The sound wave of a take or a model clip (#492): its loudness envelope as min and max per short bucket, small
// enough to keep and to draw at any width. Built in the pitch worker beside the contour (analyse.ts); pure.

/** Buckets per second: 5 ms each, finer than a phone's pixel at a 20 s take. */
export const WAVEFORM_RATE = 200;

export interface Waveform {
	/** Buckets per second. */
	rate: number;
	/** The lowest and the highest sample in each bucket (−1 to 1). */
	min: Float32Array;
	max: Float32Array;
	/** The largest absolute sample (0 for silence), so a quiet take can be drawn as tall as a loud one. */
	peak: number;
	/** The length in seconds. */
	seconds: number;
}

/** waveform: the envelope of mono `samples` at `sampleRate`, `perSecond` buckets a second. */
export function waveform(samples: Float32Array, sampleRate: number, perSecond = WAVEFORM_RATE): Waveform {
	const seconds = sampleRate > 0 ? samples.length / sampleRate : 0;
	const n = sampleRate > 0 ? Math.ceil((samples.length * perSecond) / sampleRate) : 0;
	const min = new Float32Array(n);
	const max = new Float32Array(n);
	let peak = 0;
	const per = sampleRate / perSecond;
	for (let k = 0; k < n; k++) {
		const from = Math.floor(k * per);
		const to = Math.min(samples.length, Math.max(from + 1, Math.floor((k + 1) * per)));
		let lo = Infinity;
		let hi = -Infinity;
		for (let i = from; i < to; i++) {
			const x = samples[i];
			if (x < lo) lo = x;
			if (x > hi) hi = x;
		}
		if (lo === Infinity) lo = hi = 0;
		min[k] = lo;
		max[k] = hi;
		peak = Math.max(peak, Math.abs(lo), Math.abs(hi));
	}
	return { rate: perSecond, min, max, peak, seconds };
}

export interface Columns {
	min: Float32Array;
	max: Float32Array;
}

/**
 * columns: the envelope drawn into `pixels` columns covering `from`–`to` seconds of the wave's own time line. A
 * column takes every bucket it overlaps; one narrower than a bucket takes the bucket under its middle. Columns before
 * the start or after the end are silent (0).
 */
export function columns(w: Waveform, from: number, to: number, pixels: number): Columns {
	const count = Math.max(0, Math.floor(pixels));
	const min = new Float32Array(count);
	const max = new Float32Array(count);
	const n = w.min.length;
	if (count === 0 || n === 0 || !(to > from)) return { min, max };
	const dt = (to - from) / count;
	for (let p = 0; p < count; p++) {
		const t0 = from + p * dt;
		const t1 = t0 + dt;
		if (t1 <= 0 || t0 >= w.seconds) continue;
		let a = Math.floor(t0 * w.rate);
		let b = Math.ceil(t1 * w.rate);
		if (b - a <= 1) a = b = Math.floor(((t0 + t1) / 2) * w.rate);
		a = Math.max(0, a);
		b = Math.min(n - 1, Math.max(a, b - 1));
		let lo = Infinity;
		let hi = -Infinity;
		for (let k = a; k <= b; k++) {
			if (w.min[k] < lo) lo = w.min[k];
			if (w.max[k] > hi) hi = w.max[k];
		}
		if (lo !== Infinity) {
			min[p] = lo;
			max[p] = hi;
		}
	}
	return { min, max };
}

/** The bars of the voice-message drawing (#492, the owner's reference): 3 px wide with 2 px between, at any width. */
export const BAR_WIDTH = 3;
export const BAR_GAP = 2;

export interface BarLayout {
	/** How many bars fit across the track. */
	count: number;
	/** Seconds each bar stands for on the drawn time line. */
	step: number;
}

/** barLayout: as many bars as fit `width` CSS pixels showing `span` seconds (at least one). */
export function barLayout(width: number, span: number): BarLayout {
	const count = Math.max(1, Math.floor((Math.max(0, width) + BAR_GAP) / (BAR_WIDTH + BAR_GAP)));
	return { count, step: span > 0 ? span / count : 0 };
}

/**
 * bars: the wave as voice-message bars, one per `step` seconds from the clip's own start to its end: the loudest
 * sample under each bar (the larger of its lowest and highest) over the clip's peak, so each voice fills its own
 * height (a quiet take is drawn as tall as a loud model). 0 to 1; all 0 for silence.
 */
export function bars(w: Waveform, step: number): Float32Array {
	if (!(step > 0) || !(w.seconds > 0)) return new Float32Array(0);
	const count = Math.max(1, Math.ceil(w.seconds / step - 1e-9));
	const c = columns(w, 0, count * step, count);
	const out = new Float32Array(count);
	if (!(w.peak > 0)) return out;
	for (let k = 0; k < count; k++) out[k] = Math.min(1, Math.max(Math.abs(c.min[k]), Math.abs(c.max[k])) / w.peak);
	return out;
}
