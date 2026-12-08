// Sliding the learner's take over the model (#492): the offset is the seconds added to the take's own time to place
// it on the model's time line (positive: the take is moved later, to the right). Pure: the arithmetic of dragging,
// arrow keys, Align (from #213's banded DTW path) and playing both lined up.

import type { Contour } from './contour';

/** An arrow key moves the take by 10 ms; Page Up / Page Down by 100 ms. */
export const STEP = 0.01;
export const BIG_STEP = 0.1;

export interface OffsetRange {
	min: number;
	max: number;
}

/** offsetRange: from the take ending where the model starts to the take starting where the model ends. */
export function offsetRange(modelSeconds: number, takeSeconds: number): OffsetRange {
	return { min: -Math.max(0, takeSeconds), max: Math.max(0, modelSeconds) };
}

/** roundOffset: to the millisecond, so steps do not gather float dust (and −0 is 0). */
export function roundOffset(offset: number): number {
	return Math.round(offset * 1000) / 1000 || 0;
}

export function clampOffset(offset: number, range: OffsetRange): number {
	return roundOffset(Math.min(range.max, Math.max(range.min, offset)));
}

/**
 * keyOffset: the offset after a key on the slider (the APG slider's keys), or null for a key it does not use. The
 * time line runs left to right in every script, so Right and Up are later.
 */
export function keyOffset(key: string, offset: number, range: OffsetRange): number | null {
	switch (key) {
		case 'ArrowRight':
		case 'ArrowUp':
			return clampOffset(offset + STEP, range);
		case 'ArrowLeft':
		case 'ArrowDown':
			return clampOffset(offset - STEP, range);
		case 'PageUp':
			return clampOffset(offset + BIG_STEP, range);
		case 'PageDown':
			return clampOffset(offset - BIG_STEP, range);
		case 'Home':
			return range.min;
		case 'End':
			return range.max;
		default:
			return null;
	}
}

export interface Axis {
	/** Seconds on the model's time line at the left and the right edge. */
	from: number;
	to: number;
}

/**
 * axisFor: the time line drawn, fixed while the take is dragged (a scale that moved under the finger would lose
 * the place): both clips, unmoved and at the suggested offset, with a little room at either end.
 */
export function axisFor(modelSeconds: number, takeSeconds: number, offset: number): Axis {
	const from = Math.min(0, offset);
	const to = Math.max(modelSeconds, takeSeconds, offset + takeSeconds, from + 0.1);
	const pad = (to - from) * 0.02;
	return { from: from - pad, to: to + pad };
}

/** dragOffset: the offset after dragging `dx` pixels on a track `width` pixels wide showing `axis`. */
export function dragOffset(start: number, dx: number, width: number, axis: Axis, range: OffsetRange): number {
	if (!(width > 0)) return clampOffset(start, range);
	return clampOffset(start + (dx / width) * (axis.to - axis.from), range);
}

/** timeToX: where a time on the model's line is drawn, in pixels across `width`. */
export function timeToX(time: number, width: number, axis: Axis): number {
	return ((time - axis.from) / (axis.to - axis.from)) * width;
}

function median(xs: number[]): number {
	const s = [...xs].sort((a, b) => a - b);
	const mid = s.length >> 1;
	return s.length % 2 ? s[mid] : (s[mid - 1] + s[mid]) / 2;
}

/**
 * pathOffset: the one shift that best follows a DTW path between the model's and the take's contour points (the
 * median of model time − take time over the pairs voiced on both sides); with no such pair, the voices' starts.
 * A start for adjusting by hand, as #492 asks, not a verdict.
 */
export function pathOffset(model: Contour, take: Contour, path: readonly (readonly [number, number])[]): number {
	const shifts: number[] = [];
	for (const [i, j] of path) {
		const a = model.points[i];
		const b = take.points[j];
		if (a && b && a.st !== null && b.st !== null) shifts.push(a.time - b.time);
	}
	return roundOffset(shifts.length > 0 ? median(shifts) : model.start - take.start);
}

export interface OffsetWords {
	direction: 'later' | 'earlier' | 'even';
	/** The size in seconds, to two places (what is said aloud). */
	seconds: number;
}

/** describeOffset: what the announcement says, rounded to hundredths (under 5 ms is "even"). */
export function describeOffset(offset: number): OffsetWords {
	const seconds = Math.round(Math.abs(offset) * 100) / 100;
	if (seconds === 0) return { direction: 'even', seconds: 0 };
	return { direction: offset > 0 ? 'later' : 'earlier', seconds };
}

export type Playback = 'model' | 'take' | 'both';

export interface PlayPart {
	track: 'model' | 'take';
	/** Seconds after the start before this clip starts. */
	delay: number;
	/** Seconds into the clip where it starts. */
	from: number;
}

export interface PlayPlan {
	parts: PlayPart[];
	/** The model-time-line second at the start (where a play head starts). */
	axisStart: number;
	/** How long it plays, in seconds. */
	seconds: number;
}

/**
 * playPlan: what plays when. One clip plays whole; both play from the model's start with the take shifted by the
 * offset, so they sound lined up as drawn (a take moved earlier than the model's start begins part-way in).
 */
export function playPlan(which: Playback, offset: number, modelSeconds: number, takeSeconds: number): PlayPlan {
	if (which === 'model') return { parts: [{ track: 'model', delay: 0, from: 0 }], axisStart: 0, seconds: modelSeconds };
	if (which === 'take') return { parts: [{ track: 'take', delay: 0, from: 0 }], axisStart: offset, seconds: takeSeconds };
	const take: PlayPart = offset >= 0 ? { track: 'take', delay: offset, from: 0 } : { track: 'take', delay: 0, from: -offset };
	const parts: PlayPart[] = [{ track: 'model', delay: 0, from: 0 }];
	if (take.from < takeSeconds) parts.push(take);
	return { parts, axisStart: 0, seconds: Math.max(modelSeconds, offset + takeSeconds) };
}
