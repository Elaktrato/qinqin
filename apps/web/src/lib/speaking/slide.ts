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

/** The take's offset in seconds, clamped to the range and rounded. */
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

/** The part of the take that stays on the drawn time line at either end of the slider: a quarter of the line. */
const VISIBLE_SHARE = 0.25;

/**
 * visibleRange: the slider's range on a fixed `axis`, so the take never leaves the drawing (a value text naming an
 * offset with nothing to see would mislead): at either end at least a quarter of the line (or the whole take, if
 * shorter) is still drawn. Within offsetRange; it always holds 0, and the suggested offset the axis was made for.
 */
export function visibleRange(modelSeconds: number, takeSeconds: number, axis: Axis): OffsetRange {
	const full = offsetRange(modelSeconds, takeSeconds);
	const take = Math.max(0, takeSeconds);
	const visible = Math.min(take, (axis.to - axis.from) * VISIBLE_SHARE);
	return {
		min: roundOffset(Math.min(0, Math.max(full.min, axis.from - take + visible))),
		max: roundOffset(Math.max(0, Math.min(full.max, axis.to - visible)))
	};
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
	/**
	 * How many seconds of it play: up to the end of what is drawn (the analysis keeps at most MAX_TAKE_SECONDS, so a
	 * longer clip stops where its drawing does and sound, drawing and play head agree).
	 */
	length: number;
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
	const model: PlayPart = { track: 'model', delay: 0, from: 0, length: modelSeconds };
	if (which === 'model') return { parts: [model], axisStart: 0, seconds: modelSeconds };
	if (which === 'take')
		return {
			parts: [{ track: 'take', delay: 0, from: 0, length: takeSeconds }],
			axisStart: offset,
			seconds: takeSeconds
		};
	const from = offset >= 0 ? 0 : roundOffset(-offset);
	const parts: PlayPart[] = [model];
	if (from < takeSeconds)
		parts.push({ track: 'take', delay: Math.max(0, offset), from, length: roundOffset(takeSeconds - from) });
	return { parts, axisStart: 0, seconds: Math.max(modelSeconds, offset + takeSeconds) };
}

/** How the waves are laid out: the take alone (no model clip), one row each, or both on one row. */
export type WaveLayout = 'single' | 'stacked' | 'overlay';

/** waveLayout: Overlay puts both on one row; without a model clip there is only the take, whatever the switch says. */
export function waveLayout(hasModel: boolean, overlay: boolean): WaveLayout {
	if (!hasModel) return 'single';
	return overlay ? 'overlay' : 'stacked';
}

/** playbacks: what can be played: the model, the take and both together; the take alone without a model clip. */
export function playbacks(hasModel: boolean): Playback[] {
	return hasModel ? ['model', 'take', 'both'] : ['take'];
}
