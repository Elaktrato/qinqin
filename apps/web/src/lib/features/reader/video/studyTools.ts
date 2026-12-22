// The player's study tools (#554, stage 2), as pure rules over the lines of a video text: previous and next line,
// where "pause after each line" stops, the A–B loop (by lines), the speeds, and which lines of a second subtitle go
// with a line. Nothing here touches the video or the DOM; VideoPlayer.svelte follows them.
import { MAX_VIDEO_MS, lineAt, replayEnd, type VideoLine } from './video';

/** The playback speeds, normal first; a press of the speed key moves to the next. */
export const SPEEDS = [1, 0.75, 0.5] as const;
export type Speed = (typeof SPEEDS)[number];

/** Whether a value is one of the offered playback speeds. */
export function isSpeed(v: unknown): v is Speed {
	return SPEEDS.includes(v as Speed);
}

/** nextSpeed: the speed after `rate` (normal → slower → slowest → normal); normal for a rate not in the list. */
export function nextSpeed(rate: number): Speed {
	const i = SPEEDS.indexOf(rate as Speed);
	return i < 0 ? SPEEDS[0] : SPEEDS[(i + 1) % SPEEDS.length];
}

/**
 * stepLine: the line before (dir -1) or after (dir 1) the line on screen (`current`, -1 before the first); null
 * past either end.
 */
export function stepLine(lines: readonly VideoLine[], current: number, dir: -1 | 1): number | null {
	const to = current + dir;
	return current >= 0 || dir === 1 ? (to >= 0 && to < lines.length ? to : null) : null;
}

/**
 * nextStop: where "pause after each line" pauses next when the video plays on from `ms`: the end of the line on
 * screen while it runs (replayEnd: a line without an end of its own runs to the next start), else the end of the
 * line after it; null after the last line.
 */
export function nextStop(lines: readonly VideoLine[], ms: number): number | null {
	const i = lineAt(lines, ms);
	if (i >= 0 && replayEnd(lines, i) > ms) return replayEnd(lines, i);
	return i + 1 < lines.length ? replayEnd(lines, i + 1) : null;
}

/** An A–B loop by lines: A (`from`) is set first, B (`to`) second; null `to` while only A is set. */
export interface Loop {
	from: number;
	to: number | null;
}

/**
 * stepLoop: what the loop key (or the loop button) does on line `current`: none → A here; A → B here (the loop runs
 * between the two, whichever comes first); a loop → none.
 */
export function stepLoop(loop: Loop | null, current: number): Loop | null {
	const here = Math.max(0, current);
	if (loop === null) return { from: here, to: null };
	if (loop.to === null) return { from: Math.min(loop.from, here), to: Math.max(loop.from, here) };
	return null;
}

/** loopSpan: the times a full loop plays (from its first line's start to its last line's end), else null. */
export function loopSpan(lines: readonly VideoLine[], loop: Loop | null): { start: number; end: number } | null {
	if (!loop || loop.to === null || loop.from < 0 || loop.to < loop.from || loop.to >= lines.length) return null;
	return { start: lines[loop.from].start, end: replayEnd(lines, loop.to) };
}

/** One line of a second subtitle (the server's lines=1 answer, import.json subtitleLines). */
export interface SecondLine {
	start: number;
	end: number;
	text: string;
}

/**
 * secondFor: the second subtitle's text for a line: its lines that overlap the line by at least half their own
 * length or are on at the line's middle (subtitles of one video are rarely timed to the millisecond alike), joined
 * by line breaks; '' when none. A line or a second line without a length counts where it starts.
 */
export function secondFor(second: readonly SecondLine[], line: Pick<VideoLine, 'start' | 'end'>): string {
	const end = Math.max(line.end, line.start + 1);
	const middle = (line.start + end) / 2;
	const out: string[] = [];
	for (const s of second) {
		if (s.start >= end) break;
		const sEnd = Math.max(s.end, s.start + 1);
		const overlap = Math.min(end, sEnd) - Math.max(line.start, s.start);
		if (overlap <= 0) continue;
		if (overlap * 2 >= sEnd - s.start || (s.start <= middle && middle < sEnd)) out.push(s.text);
	}
	return out.join('\n');
}

function isTime(n: unknown): n is number {
	return typeof n === 'number' && Number.isInteger(n) && n >= 0 && n <= MAX_VIDEO_MS;
}

/**
 * parseSecond: the lines of a second subtitle from the server's answer (or the copy kept on this device), in time
 * order; null unless every line has whole-millisecond times under 100 hours, its end at or after its start, and text.
 */
export function parseSecond(raw: unknown): SecondLine[] | null {
	if (typeof raw !== 'object' || raw === null) return null;
	const lines = (raw as { lines?: unknown }).lines;
	if (!Array.isArray(lines) || lines.length === 0) return null;
	const out: SecondLine[] = [];
	for (const l of lines) {
		if (typeof l !== 'object' || l === null) return null;
		const { start, end, text } = l as Record<string, unknown>;
		if (!isTime(start) || !isTime(end) || end < start || typeof text !== 'string') return null;
		out.push({ start, end, text });
	}
	return out.sort((a, b) => a.start - b.start);
}
