// Mono mix-down and resampling for the pitch analysis (#213). Speech pitch lives well below 8 kHz, so every take is
// analysed at 16 kHz: a third of the work of 48 kHz, with nothing the tracker needs lost.

/** The sample rate the analysis runs at. */
export const ANALYSIS_RATE = 16000;

/** toMono: the average of the channels (a single channel is returned as it is). */
export function toMono(channels: readonly Float32Array[]): Float32Array {
	if (channels.length === 0) return new Float32Array(0);
	if (channels.length === 1) return channels[0];
	const n = Math.min(...channels.map((c) => c.length));
	const out = new Float32Array(n);
	for (const c of channels) for (let i = 0; i < n; i++) out[i] += c[i];
	for (let i = 0; i < n; i++) out[i] /= channels.length;
	return out;
}

const TAPS = 63;

/** A Hann-windowed sinc low-pass with its cut-off at `cutoff` (a fraction of the sample rate, below 0.5). */
function lowPassKernel(cutoff: number): Float32Array {
	const k = new Float32Array(TAPS);
	const mid = (TAPS - 1) / 2;
	let sum = 0;
	for (let i = 0; i < TAPS; i++) {
		const x = i - mid;
		const sinc = x === 0 ? 2 * cutoff : Math.sin(2 * Math.PI * cutoff * x) / (Math.PI * x);
		const hann = 0.5 - 0.5 * Math.cos((2 * Math.PI * i) / (TAPS - 1));
		k[i] = sinc * hann;
		sum += k[i];
	}
	for (let i = 0; i < TAPS; i++) k[i] /= sum;
	return k;
}

/** The low-passed value at sample `i` (edges are treated as silence). */
function filteredAt(x: Float32Array, kernel: Float32Array, i: number): number {
	const mid = (TAPS - 1) / 2;
	let v = 0;
	for (let j = 0; j < TAPS; j++) {
		const at = i + j - mid;
		if (at >= 0 && at < x.length) v += x[at] * kernel[j];
	}
	return v;
}

/**
 * resample: `samples` at `from` Hz as `to` Hz. Downsampling low-passes first (cut-off at 0.45 of the new rate), so
 * nothing above the new Nyquist folds back into the speech band; then interpolates linearly. The same rate is
 * returned untouched.
 */
export function resample(samples: Float32Array, from: number, to: number): Float32Array {
	if (from === to) return samples;
	const ratio = from / to;
	const n = Math.floor(samples.length / ratio);
	const out = new Float32Array(n);
	const kernel = to < from ? lowPassKernel((0.45 * to) / from) : null;
	const at = (i: number) => (i >= samples.length ? 0 : kernel ? filteredAt(samples, kernel, i) : samples[i]);
	for (let i = 0; i < n; i++) {
		const pos = i * ratio;
		const left = Math.floor(pos);
		const frac = pos - left;
		out[i] = frac === 0 ? at(left) : at(left) * (1 - frac) + at(left + 1) * frac;
	}
	return out;
}
