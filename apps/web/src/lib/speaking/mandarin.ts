// Stage 2 of #213 for Mandarin: per syllable, did the pitch stay level, rise, dip or fall, and is that the tone the
// syllable is spoken with? The take is cut into syllables from its voice alone (no speech recognition), each piece
// is described by its shape, and the shape is compared with the expected spoken tone (after tone sandhi, contract
// tones). Feedback is only given as surely as the signal allows: unsure pieces and the neutral tone get no verdict.

import { parsePinyin, tonePadLabels, type Tone } from '#lib/exercises/tones.ts';
import { spokenTones } from '#lib/exercises/toneSandhi.ts';
import type { Contour } from './contour';
import type { StrictThresholds } from './strictness';

export interface ExpectedSyllable {
	/** The syllable as written, with its tone mark. */
	text: string;
	/** Its dictionary (citation) tone. */
	citation: Tone;
	/** The tone it is spoken with (tone sandhi). */
	spoken: Tone;
	/** Whether it is the last syllable (a 3rd tone dips fully only there). */
	final: boolean;
}

/** expectedTones: the syllables of `pinyin`, with their spoken tones; `hanzi` lets the 不 and 一 rules apply. */
export function expectedTones(pinyin: string, hanzi?: string, words?: readonly number[]): ExpectedSyllable[] {
	const syllables = parsePinyin(pinyin);
	const chars = hanzi ? tonePadLabels(hanzi, syllables.length) : null;
	const spoken = spokenTones(
		syllables.map((s, i) => ({ char: chars?.[i] ?? null, plain: s.plain, tone: s.tone })),
		words
	);
	return syllables.map((s, i) => ({
		text: s.text,
		citation: s.tone,
		spoken: spoken[i],
		final: i === syllables.length - 1
	}));
}

/** The shape a piece of pitch line has. */
export type ToneShape = 'level' | 'rising' | 'dipping' | 'falling';

export interface ToneReading {
	shape: ToneShape;
	/** Whether the piece sits low in the take's range; null when the range is not known (a single syllable). */
	low: boolean | null;
	/** Whether the shape is clear: far enough from every threshold and long enough. */
	sure: boolean;
	/** End minus start, in semitones. */
	change: number;
	/** How far the deciding measure clears its threshold, in semitones (How strict reads it). */
	margin: number;
}

export interface ClassifyOptions {
	/** The take's pitch range in semitones [low, high] (10th and 90th percentile), for telling high from low. */
	range?: readonly [number, number];
}

/** Thresholds, in semitones. */
const RISE = 2;
const FALL = 2;
const DIP_DEPTH = 1;
const DIP_RISE = 2;
/** A shape is sure when its deciding measure clears the threshold by this much (#213's tuned value: How strict's Strict). */
const MARGIN = 0.5;
export const TUNED_TONE_MARGIN = MARGIN;
/** A piece needs this many voiced frames (80 ms) to be judged. */
const MIN_FRAMES = 8;
/** A piece in the lowest third of the range is low. */
const LOW_SHARE = 0.35;
/** Below this range (semitones) heights say nothing. */
const MIN_RANGE = 3;

const mean = (xs: readonly number[]) => xs.reduce((s, x) => s + x, 0) / Math.max(1, xs.length);

/**
 * classifyTone: the shape of one syllable's pitch line (semitones, voiced frames only). The first and last tenth are
 * left out (consonant onsets and the trailing off bend the pitch), then the start and end (a sixth each) and the
 * lowest point of the middle decide: a dip that falls and rises again, a rise, a fall, else level.
 */
export function classifyTone(st: readonly number[], options: ClassifyOptions = {}): ToneReading {
	const n = st.length;
	const cut = Math.floor(n * 0.1);
	const core = st.slice(cut, n - cut);
	const edge = Math.max(1, Math.round(core.length / 6));
	const start = mean(core.slice(0, edge));
	const end = mean(core.slice(-edge));
	const change = end - start;
	let minAt = -1;
	for (let i = Math.floor(core.length * 0.3); i < Math.ceil(core.length * 0.85); i++) {
		if (minAt < 0 || core[i] < core[minAt]) minAt = i;
	}
	const bottom = minAt >= 0 ? core[minAt] : Math.min(start, end);
	const depth = Math.min(start, end) - bottom;
	const riseAfter = end - bottom;

	let shape: ToneShape;
	let margin: number;
	if (depth >= DIP_DEPTH && riseAfter >= DIP_RISE) {
		shape = 'dipping';
		margin = Math.min(depth - DIP_DEPTH, riseAfter - DIP_RISE) + MARGIN; // a clear dip is a strong cue
	} else if (change >= RISE) {
		shape = 'rising';
		margin = change - RISE;
	} else if (change <= -FALL) {
		shape = 'falling';
		margin = -FALL - change;
	} else {
		shape = 'level';
		margin = Math.min(RISE - change, change + FALL);
	}

	let low: boolean | null = null;
	const range = options.range;
	if (range && range[1] - range[0] >= MIN_RANGE) low = (mean(core) - range[0]) / (range[1] - range[0]) <= LOW_SHARE;
	return { shape, low, change, margin, sure: n >= MIN_FRAMES && margin >= MARGIN };
}

/** The tone a reading sounds like: a low level or low fall is a (half) 3rd tone. */
function heardTone(r: ToneReading): Tone {
	switch (r.shape) {
		case 'dipping':
			return 3;
		case 'rising':
			return 2;
		case 'falling':
			return r.low ? 3 : 4;
		case 'level':
			return r.low ? 3 : 1;
	}
}

export interface Segmentation {
	/** Inclusive point-index ranges into the contour, one per syllable found. */
	spans: [number, number][];
	/** False when a boundary had to be guessed (equal parts) or the count could not be reached. */
	sure: boolean;
}

/** Runs shorter than this (frames) are dropped when there are too many pieces. */
const TINY_RUN = 5;
/** A loudness dip must be this many dB below the peaks on both sides to mark a boundary. */
const DIP_DB = 4;

/**
 * segmentSyllables: `count` pieces of the voiced contour. Voiced stretches are the first guess (unvoiced consonants
 * break the voice); too many: tiny ones are dropped and the closest neighbours merged; too few: the longest piece is
 * split at its deepest loudness dip, or in half (then the result is unsure).
 */
export function segmentSyllables(contour: Contour, count: number): Segmentation {
	const p = contour.points;
	const runs: [number, number][] = [];
	for (let i = 0; i < p.length;) {
		if (p[i].st === null) {
			i++;
			continue;
		}
		let j = i;
		while (j + 1 < p.length && p[j + 1].st !== null) j++;
		runs.push([i, j]);
		i = j + 1;
	}
	if (runs.length === 0 || count <= 0) return { spans: [], sure: false };
	let sure = true;

	while (runs.length > count) {
		const tiny = runs.findIndex(([a, b]) => b - a + 1 < TINY_RUN);
		if (tiny >= 0) {
			runs.splice(tiny, 1);
			continue;
		}
		let k = 0;
		for (let i = 1; i < runs.length - 1; i++) if (runs[i + 1][0] - runs[i][1] < runs[k + 1][0] - runs[k][1]) k = i;
		runs.splice(k, 2, [runs[k][0], runs[k + 1][1]]);
	}

	while (runs.length < count) {
		let k = 0;
		for (let i = 1; i < runs.length; i++) if (runs[i][1] - runs[i][0] > runs[k][1] - runs[k][0]) k = i;
		const [a, b] = runs[k];
		if (b - a + 1 < 2 * TINY_RUN) {
			sure = false;
			break;
		}
		let cut = dipIn(
			p.map((x) => x.level),
			a,
			b
		);
		if (cut < 0) {
			sure = false;
			cut = Math.floor((a + b + 1) / 2);
		}
		runs.splice(k, 1, [a, cut - 1], [cut, b]);
	}
	return { spans: runs, sure: sure && runs.length === count };
}

/** The deepest loudness dip inside (a, b) that is DIP_DB below the loudest point on each side, or −1. */
function dipIn(level: readonly number[], a: number, b: number): number {
	let best = -1;
	let bestDepth = DIP_DB;
	for (let i = a + TINY_RUN; i <= b - TINY_RUN; i++) {
		let left = -Infinity;
		let right = -Infinity;
		for (let k = a; k < i; k++) left = Math.max(left, level[k]);
		for (let k = i + 1; k <= b; k++) right = Math.max(right, level[k]);
		const depth = Math.min(left, right) - level[i];
		if (depth > bestDepth) {
			best = i;
			bestDepth = depth;
		}
	}
	return best;
}

export interface SyllableVerdict {
	text: string;
	/** The tone expected: the spoken tone. */
	expected: Tone;
	citation: Tone;
	/** The tone the pitch sounds like, or null when the syllable could not be found. */
	heard: Tone | null;
	shape: ToneShape | null;
	low: boolean | null;
	/** Right or wrong; null when not judged (neutral tone, unsure, not found). */
	match: boolean | null;
	sure: boolean;
	/** Where in the take, in seconds. */
	span: { start: number; end: number };
	/** The syllable's pitch line in semitones (voiced frames), for drawing. */
	line: number[];
}

export interface ToneFeedback {
	syllables: SyllableVerdict[];
	/** Whether the take could be cut into the syllables and every judged syllable is clear. */
	sure: boolean;
}

function percentile(xs: readonly number[], q: number): number {
	const s = [...xs].sort((a, b) => a - b);
	return s[Math.min(s.length - 1, Math.max(0, Math.round(q * (s.length - 1))))];
}

/**
 * judgeTones: a verdict for each expected syllable from the learner's contour. A right tone needs #213's certainty;
 * a wrong one is named only when its shape clears the threshold by the level's `toneWrongMargin` (How strict),
 * otherwise it is not judged and the syllable is unsure. Without thresholds: #213's (Strict).
 */
export function judgeTones(
	contour: Contour,
	expected: readonly ExpectedSyllable[],
	thresholds: Pick<StrictThresholds, 'toneWrongMargin'> = { toneWrongMargin: MARGIN }
): ToneFeedback {
	const seg = segmentSyllables(contour, expected.length);
	const blank = (e: ExpectedSyllable): SyllableVerdict => ({
		text: e.text,
		expected: e.spoken,
		citation: e.citation,
		heard: null,
		shape: null,
		low: null,
		match: null,
		sure: false,
		span: { start: 0, end: 0 },
		line: []
	});
	if (seg.spans.length !== expected.length) return { syllables: expected.map(blank), sure: false };

	const voiced = contour.points.flatMap((x) => (x.st === null ? [] : [x.st]));
	const range: [number, number] | undefined =
		expected.length >= 2 ? [percentile(voiced, 0.1), percentile(voiced, 0.9)] : undefined;
	const syllables = expected.map((e, i): SyllableVerdict => {
		const [a, b] = seg.spans[i];
		const pts = contour.points.slice(a, b + 1);
		const line = pts.flatMap((x) => (x.st === null ? [] : [x.st]));
		const r = classifyTone(line, { range });
		const heard = heardTone(r);
		const named = heard === e.spoken || r.margin >= thresholds.toneWrongMargin;
		const sure = r.sure && named;
		return {
			text: e.text,
			expected: e.spoken,
			citation: e.citation,
			heard,
			shape: r.shape,
			low: r.low,
			match: e.spoken === 5 || !sure ? null : heard === e.spoken,
			sure,
			span: { start: pts[0].time, end: pts[pts.length - 1].time },
			line
		};
	});
	return { syllables, sure: seg.sure && syllables.every((s) => s.expected === 5 || s.sure) };
}
