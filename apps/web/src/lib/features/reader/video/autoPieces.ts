// Automatic subtitles, the cutting (docs/contracts/hearing/README.md "Automatic subtitles"): the sound of an audio or
// video file on this device, decoded to 16 kHz mono, is cut at pauses into pieces of at most half a minute, each sent
// on its own to be written down. Each piece keeps its stretches of speech (the spans between pauses), so its text can
// be split into subtitle lines at the pauses (autoLines.ts). Nothing here touches the DOM or the network.

/** The sample rate the pieces are cut and sent at (hearing.json limits.sampleRate). */
export const PIECE_RATE = 16000;
/** The longest piece the server takes (hearing.json subtitles.pieceMaxMillis), and the shortest (limits.minMillis). */
export const PIECE_MAX_MS = 30_000;
export const PIECE_MIN_MS = 300;

/** One level frame: 20 ms. */
const FRAME = PIECE_RATE / 50;
const FRAME_MS = 20;
/** A piece ends at a pause between these lengths when it can (whole frames). */
const CUT_FROM = 15_000 / FRAME_MS;
const CUT_UNTIL = 28_000 / FRAME_MS;
/** A gap in speech shorter than this is no pause (a breath between words). */
const MIN_PAUSE = 250 / FRAME_MS;
/** Speech shorter than this is a click, not a word. */
const MIN_SPEECH = 100 / FRAME_MS;
/** The sound kept before and after a piece's speech, so its first and last sounds are whole. */
const MARGIN = 200 / FRAME_MS;
/** Speech is this far above the quiet floor (dB), at most BELOW_MEDIAN under the median, never under SPEECH_FLOOR. */
const ABOVE_FLOOR_DB = 12;
const SPEECH_FLOOR_DB = -55;
const BELOW_MEDIAN_DB = 6;

/** A stretch of speech, in milliseconds of the file. */
export interface Span {
	start: number;
	end: number;
}

/** A piece to send: its samples (16 kHz mono), where they start in the file and the speech in it (file times). */
export interface Piece {
	startMs: number;
	samples: Float32Array;
	spans: Span[];
}

/** frameLevels: the loudness of each 20 ms frame in dBFS (-120 for digital silence). */
export function frameLevels(samples: Float32Array): Float32Array {
	const n = Math.floor(samples.length / FRAME);
	const out = new Float32Array(n);
	for (let f = 0; f < n; f++) {
		let sum = 0;
		for (let i = f * FRAME; i < (f + 1) * FRAME; i++) sum += samples[i] * samples[i];
		const rms = Math.sqrt(sum / FRAME);
		out[f] = rms > 1e-6 ? Math.max(-120, 20 * Math.log10(rms)) : -120;
	}
	return out;
}

/**
 * speechThreshold: the level above which a frame is speech: the quiet floor (the 5th percentile) plus 12 dB, but no
 * higher than 6 dB under the median (speech that hardly pauses still has its pauses found), and never below -55 dBFS.
 */
export function speechThreshold(levels: Float32Array): number {
	if (levels.length === 0) return SPEECH_FLOOR_DB;
	const sorted = Float32Array.from(levels).sort();
	const floor = sorted[Math.floor(sorted.length * 0.05)];
	const median = sorted[Math.floor(sorted.length / 2)];
	return Math.max(SPEECH_FLOOR_DB, Math.min(floor + ABOVE_FLOOR_DB, median - BELOW_MEDIAN_DB));
}

/** speechFrames: the stretches of speech as [start, end) frame ranges, gaps under MIN_PAUSE closed, clicks dropped. */
export function speechFrames(levels: Float32Array, threshold: number): [number, number][] {
	const raw: [number, number][] = [];
	let from = -1;
	for (let f = 0; f <= levels.length; f++) {
		const loud = f < levels.length && levels[f] >= threshold;
		if (loud && from < 0) from = f;
		else if (!loud && from >= 0) {
			raw.push([from, f]);
			from = -1;
		}
	}
	const merged: [number, number][] = [];
	for (const s of raw) {
		const last = merged.at(-1);
		if (last && s[0] - last[1] < MIN_PAUSE) last[1] = s[1];
		else merged.push([s[0], s[1]]);
	}
	return merged.filter(([a, b]) => b - a >= MIN_SPEECH);
}

/**
 * cutFrame: where a piece that starts at frame 0 of `levels` ends: in the middle of the longest silence between 15 and
 * 28 s (the part of it in that stretch), else at the quietest 200 ms there; everything when it is no longer than 28 s and
 * `final` (no more sound follows). null: wait for more sound.
 */
export function cutFrame(levels: Float32Array, speech: readonly [number, number][], final: boolean): number | null {
	if (levels.length <= CUT_UNTIL) return final ? levels.length : null;
	// The silences: before the first speech, between two, and after the last; each cut to the 15 to 28 s stretch.
	const edges = [0, ...speech.flat(), levels.length];
	let best = -1;
	let bestLength = 0;
	for (let i = 0; i + 1 < edges.length; i += 2) {
		const from = Math.max(edges[i], CUT_FROM);
		const to = Math.min(edges[i + 1], CUT_UNTIL);
		if (to > from && to - from >= bestLength) {
			best = Math.floor((from + to) / 2);
			bestLength = to - from;
		}
	}
	if (best >= 0) return best;
	const WINDOW = 10;
	let quietest = CUT_UNTIL;
	let quietSum = Infinity;
	for (let f = CUT_FROM; f + WINDOW <= CUT_UNTIL; f++) {
		let sum = 0;
		for (let k = f; k < f + WINDOW; k++) sum += levels[k];
		if (sum <= quietSum) {
			quietSum = sum;
			quietest = f + WINDOW / 2;
		}
	}
	return quietest;
}

/** How much sound one cut looks at: the piece and enough after it for a fair quiet floor (whole frames). */
const WINDOW = (60_000 / FRAME_MS) * FRAME;

/**
 * PieceCutter: takes the decoded sound in order (`push`, with where each part starts in the file) and hands out the
 * pieces to send (`take`). Each cut looks at the next minute only, so a file decoded whole costs no more per piece
 * than a short one; the sound already cut is let go at the next push. A piece with no speech in it is skipped; a
 * piece is trimmed to its speech and 200 ms around it.
 */
export class PieceCutter {
	private held: Float32Array<ArrayBufferLike> = new Float32Array(0);
	/** Where `held` starts in the file, in samples. */
	private heldAt = 0;
	/** How much of `held` is cut already. */
	private used = 0;

	/** push: the next decoded sound, starting at sample `at` of the file (a gap is filled with silence, an overlap dropped). */
	push(samples: Float32Array, at = this.heldAt + this.held.length): void {
		const end = this.heldAt + this.held.length;
		let part = samples;
		if (at < end) part = samples.subarray(Math.min(samples.length, end - at));
		const gap = Math.max(0, at - end);
		const rest = this.held.subarray(this.used);
		if (rest.length === 0 && gap === 0) {
			this.held = part;
		} else {
			const next = new Float32Array(rest.length + gap + part.length);
			next.set(rest, 0);
			next.set(part, rest.length + gap);
			this.held = next;
		}
		this.heldAt = end - rest.length;
		this.used = 0;
	}

	/** take: the pieces that can be cut now, one at a time; with `final`, the rest too (no more sound follows). */
	*take(final = false): Generator<Piece> {
		for (;;) {
			const view = this.held.subarray(this.used, this.used + WINDOW);
			const levels = frameLevels(view);
			if (levels.length === 0) break;
			const atEnd = this.used + view.length === this.held.length;
			const speech = speechFrames(levels, speechThreshold(levels));
			const cut = cutFrame(levels, speech, final && atEnd);
			if (cut === null || cut <= 0) break;
			const inPiece = speech.filter(([a]) => a < cut).map(([a, b]): [number, number] => [a, Math.min(b, cut)]);
			const base = this.heldAt + this.used;
			const used = cut === levels.length && atEnd ? view.length : cut * FRAME;
			this.used += used;
			if (inPiece.length === 0) continue;
			const from = Math.max(0, inPiece[0][0] - MARGIN);
			const to = Math.min(cut, inPiece.at(-1)![1] + MARGIN);
			if ((to - from) * FRAME_MS < PIECE_MIN_MS) continue;
			const ms = (f: number): number => Math.round(((base + f * FRAME) * 1000) / PIECE_RATE);
			yield {
				startMs: ms(from),
				samples: view.slice(from * FRAME, to * FRAME),
				spans: inPiece.map(([a, b]) => ({ start: ms(a), end: ms(b) }))
			};
		}
	}
}

/** wavOfPiece: a piece's samples as the 16 kHz 16-bit mono WAV the server takes. */
export function wavOfPiece(samples: Float32Array): Uint8Array<ArrayBuffer> {
	const out = new Uint8Array(44 + samples.length * 2);
	const v = new DataView(out.buffer);
	const text = (at: number, s: string): void => {
		for (let i = 0; i < s.length; i++) out[at + i] = s.charCodeAt(i);
	};
	text(0, 'RIFF');
	v.setUint32(4, 36 + samples.length * 2, true);
	text(8, 'WAVEfmt ');
	v.setUint32(16, 16, true);
	v.setUint16(20, 1, true);
	v.setUint16(22, 1, true);
	v.setUint32(24, PIECE_RATE, true);
	v.setUint32(28, PIECE_RATE * 2, true);
	v.setUint16(32, 2, true);
	v.setUint16(34, 16, true);
	text(36, 'data');
	v.setUint32(40, samples.length * 2, true);
	for (let i = 0; i < samples.length; i++) {
		const s = Number.isFinite(samples[i]) ? Math.max(-1, Math.min(1, samples[i])) : 0;
		v.setInt16(44 + i * 2, s < 0 ? s * 0x8000 : s * 0x7fff, true);
	}
	return out;
}
