// The YIN pitch tracker (#213), written here from the published algorithm: A. de Cheveigné and H. Kawahara, "YIN, a
// fundamental frequency estimator for speech and music", JASA 111 (4), 2002. Steps 2–5 of the paper: the difference
// function, its cumulative mean normalised form, the absolute threshold and parabolic interpolation. Pure; runs in a
// worker (pitch.worker.ts).

export interface PitchOptions {
	/** Lowest pitch looked for (default 60 Hz: low male voices and a creaky 3rd tone). */
	minHz?: number;
	/** Highest pitch looked for (default 500 Hz: children's voices). */
	maxHz?: number;
	/** Integration window in seconds (default 0.025). */
	window?: number;
	/** Hop between frames in seconds (default 0.010). */
	hop?: number;
	/** YIN's absolute threshold on the normalised difference (default 0.15). */
	threshold?: number;
}

export interface PitchFrame {
	/** The centre of the frame's window, in seconds from the start. */
	time: number;
	/** The best period's frequency, or null where there is no signal at all. Voicing decides later whether it counts. */
	hz: number | null;
	/** The normalised difference at the chosen period: near 0 periodic, near 1 noise or silence. */
	aperiodicity: number;
	/** RMS of the window. */
	energy: number;
}

export const PITCH_DEFAULTS = { minHz: 60, maxHz: 500, window: 0.025, hop: 0.01, threshold: 0.15 } as const;

/** Below this RMS a window counts as digital silence. */
const SILENT = 1e-6;

/**
 * trackPitch: one frame every `hop` seconds over `samples` (mono, at `sampleRate`). Each frame looks at `window`
 * seconds plus the longest period; past the end of the signal counts as silence. A signal shorter than one window
 * gives no frames.
 */
export function trackPitch(samples: Float32Array, sampleRate: number, options: PitchOptions = {}): PitchFrame[] {
	const o = { ...PITCH_DEFAULTS, ...options };
	const w = Math.round(o.window * sampleRate);
	const hop = Math.max(1, Math.round(o.hop * sampleRate));
	const tauMin = Math.max(2, Math.floor(sampleRate / o.maxHz));
	const tauMax = Math.ceil(sampleRate / o.minHz);
	const d = new Float64Array(tauMax + 2);
	const cmnd = new Float64Array(tauMax + 2);
	const frames: PitchFrame[] = [];
	const at = (i: number) => (i < samples.length ? samples[i] : 0);

	for (let start = 0; start + w <= samples.length; start += hop) {
		let power = 0;
		for (let j = 0; j < w; j++) power += samples[start + j] * samples[start + j];
		const energy = Math.sqrt(power / w);
		const time = (start + w / 2) / sampleRate;
		if (energy < SILENT) {
			frames.push({ time, hz: null, aperiodicity: 1, energy: 0 });
			continue;
		}

		// Step 2: the difference function d(τ) = Σ (x_j − x_{j+τ})².
		for (let tau = 1; tau <= tauMax + 1; tau++) {
			let sum = 0;
			for (let j = 0; j < w; j++) {
				const diff = samples[start + j] - at(start + j + tau);
				sum += diff * diff;
			}
			d[tau] = sum;
		}
		// Step 3: cumulative mean normalised difference d'(τ) = d(τ) · τ / Σ_{k≤τ} d(k), d'(0) = 1.
		cmnd[0] = 1;
		let running = 0;
		for (let tau = 1; tau <= tauMax + 1; tau++) {
			running += d[tau];
			cmnd[tau] = running > 0 ? (d[tau] * tau) / running : 1;
		}
		// Step 4: the first dip under the threshold, followed to its bottom; else the deepest dip overall.
		let best = -1;
		for (let tau = tauMin; tau <= tauMax; tau++) {
			if (cmnd[tau] < o.threshold) {
				while (tau + 1 <= tauMax && cmnd[tau + 1] < cmnd[tau]) tau++;
				best = tau;
				break;
			}
		}
		if (best < 0) {
			best = tauMin;
			for (let tau = tauMin + 1; tau <= tauMax; tau++) if (cmnd[tau] < cmnd[best]) best = tau;
		}
		// Step 5: parabolic interpolation around the chosen period.
		let period = best;
		if (best > 1 && best < tauMax + 1) {
			const a = cmnd[best - 1];
			const b = cmnd[best];
			const c = cmnd[best + 1];
			const denom = a - 2 * b + c;
			if (denom > 0) period = best + (0.5 * (a - c)) / denom;
		}
		frames.push({ time, hz: sampleRate / period, aperiodicity: Math.min(1, cmnd[best]), energy });
	}
	return frames;
}
