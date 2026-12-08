// Synthetic signals for the speaking tests (#213): voice-like tones whose pitch follows a known contour, chirps,
// noise and silence. Test-only; nothing in the app imports it.

/** A pitch in Hz, fixed or as a function of the time in seconds since the start of the tone. */
export type PitchPath = number | ((t: number) => number);

export interface ToneOptions {
	sampleRate: number;
	seconds: number;
	/** The fundamental frequency over time. */
	f0: PitchPath;
	/** Amplitudes of the harmonics 1, 2, 3, … (default a falling voice-like spectrum). */
	harmonics?: readonly number[];
	/** Peak amplitude (default 0.5). */
	amplitude?: number;
	/** Fade in and out over this many seconds (default 0.01), so the edges do not click. */
	fade?: number;
}

const VOICE_HARMONICS = [1, 0.6, 0.4, 0.25, 0.15, 0.1];

/** tone: a harmonic tone whose fundamental follows `f0`; the phase is accumulated, so glides are continuous. */
export function tone(o: ToneOptions): Float32Array {
	const n = Math.round(o.seconds * o.sampleRate);
	const out = new Float32Array(n);
	const harmonics = o.harmonics ?? VOICE_HARMONICS;
	const total = harmonics.reduce((s, a) => s + Math.abs(a), 0) || 1;
	const amp = (o.amplitude ?? 0.5) / total;
	const fade = Math.max(1, Math.round((o.fade ?? 0.01) * o.sampleRate));
	const f = typeof o.f0 === 'number' ? () => o.f0 as number : o.f0;
	let phase = 0;
	for (let i = 0; i < n; i++) {
		const t = i / o.sampleRate;
		phase += (2 * Math.PI * f(t)) / o.sampleRate;
		let v = 0;
		for (let h = 0; h < harmonics.length; h++) v += harmonics[h] * Math.sin((h + 1) * phase);
		const edge = Math.min(1, i / fade, (n - 1 - i) / fade);
		out[i] = v * amp * edge;
	}
	return out;
}

/** chirp: a pure sine gliding linearly from `from` to `to` Hz. */
export function chirp(sampleRate: number, seconds: number, from: number, to: number, amplitude = 0.5): Float32Array {
	return tone({ sampleRate, seconds, f0: (t) => from + ((to - from) * t) / seconds, harmonics: [1], amplitude });
}

/** A small seeded random generator (mulberry32), so noise is the same in every run. */
export function seeded(seed: number): () => number {
	let a = seed >>> 0;
	return () => {
		a = (a + 0x6d2b79f5) >>> 0;
		let t = a;
		t = Math.imul(t ^ (t >>> 15), t | 1);
		t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}

/** noise: white noise in [-amplitude, amplitude]. */
export function noise(sampleRate: number, seconds: number, amplitude = 0.3, seed = 1): Float32Array {
	const rand = seeded(seed);
	const out = new Float32Array(Math.round(seconds * sampleRate));
	for (let i = 0; i < out.length; i++) out[i] = (rand() * 2 - 1) * amplitude;
	return out;
}

/** silence: zeros. */
export function silence(sampleRate: number, seconds: number): Float32Array {
	return new Float32Array(Math.round(seconds * sampleRate));
}

/** concat: the parts one after another. */
export function concat(...parts: Float32Array[]): Float32Array {
	const out = new Float32Array(parts.reduce((s, p) => s + p.length, 0));
	let at = 0;
	for (const p of parts) {
		out.set(p, at);
		at += p.length;
	}
	return out;
}

/** mix: the sum of the parts, as long as the longest. */
export function mix(...parts: Float32Array[]): Float32Array {
	const out = new Float32Array(Math.max(0, ...parts.map((p) => p.length)));
	for (const p of parts) for (let i = 0; i < p.length; i++) out[i] += p[i];
	return out;
}

/** Semitones above `base` Hz → Hz. */
export function hz(base: number, semitones: number): number {
	return base * 2 ** (semitones / 12);
}
