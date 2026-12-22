// The lines of a video text (#470, docs/contracts/library/README.md "Video texts"): the subtitles were read by the
// server's import into chapters of ten minutes, one paragraph per cue, each chapter with its cues' times. Here they
// become one list of lines in time order, and the player asks which line is on, where a replay ends and which line a
// saved reading position names. Nothing in this file touches the video or the DOM.
import type { Chapter } from '#lib/api/types.ts';
import { IMPORT_MAX_BYTES } from '../textImport';
import { paragraphString, type Run } from '../paragraphText';
import { parsePosition } from '../position';

/** The file picker's accept list: the subtitle formats the import reads (library/import.json `extensions`). */
export const SUBTITLE_ACCEPT = '.srt,.vtt,.ass,.ssa';

/** The longest video a video text names (library.MaxVideoMs): under 100 hours. */
export const MAX_VIDEO_MS = 100 * 60 * 60 * 1000 - 1;

/** A saved length and the chosen file's are the same video when they differ by at most this. */
export const LENGTH_SLACK_MS = 2000;

/** A line without an end of its own and nothing after it is replayed for this long. */
const LAST_LINE_MS = 3000;

/** One subtitle line: its place in the text (chapter, paragraph), its time on the video and its runs. */
export interface VideoLine {
	chapter: number;
	paragraph: number;
	start: number;
	end: number;
	runs: Run[];
	text: string;
}

function isTime(n: unknown): n is number {
	return typeof n === 'number' && Number.isInteger(n) && n >= 0 && n <= MAX_VIDEO_MS;
}

/**
 * linesOf: every paragraph of the chapters as a line with its cue's times, in order. null when a chapter has no
 * times, not one per paragraph, or a time that is not whole milliseconds with the end at or after the start (a
 * plain text, or a server older than the cues): the player then has nothing to follow.
 */
export function linesOf(chapters: readonly Chapter[]): VideoLine[] | null {
	const lines: VideoLine[] = [];
	for (const [c, chapter] of chapters.entries()) {
		const cues = chapter.cues;
		if (!Array.isArray(cues) || cues.length !== chapter.paragraphs.length) return null;
		for (const [p, runs] of chapter.paragraphs.entries()) {
			const { start, end } = cues[p] ?? {};
			if (!isTime(start) || !isTime(end) || end < start) return null;
			lines.push({ chapter: c, paragraph: p, start, end, runs, text: paragraphString(runs) });
		}
	}
	return lines;
}

/** lineAt: the index of the last line that has started at `ms` (the one the subtitle bar shows); -1 before the first. */
export function lineAt(lines: readonly VideoLine[], ms: number): number {
	let lo = 0;
	let hi = lines.length - 1;
	let found = -1;
	while (lo <= hi) {
		const mid = (lo + hi) >> 1;
		if (lines[mid].start <= ms) {
			found = mid;
			lo = mid + 1;
		} else hi = mid - 1;
	}
	return found;
}

/** replayEnd: where replaying line i stops: its end, else (no end of its own) the next line's start, else 3 s on. */
export function replayEnd(lines: readonly VideoLine[], i: number): number {
	const line = lines[i];
	if (line.end > line.start) return line.end;
	const next = lines[i + 1];
	return next ? next.start : line.start + LAST_LINE_MS;
}

/**
 * lineOfPosition: the line a saved reading position ("chapter:paragraph", the Reader's) names, or the last line
 * before it; the first line when nothing (valid) is saved; -1 without lines.
 */
export function lineOfPosition(lines: readonly VideoLine[], position: string): number {
	if (lines.length === 0) return -1;
	const at = parsePosition(position);
	if (!at) return 0;
	let found = 0;
	for (const [i, l] of lines.entries()) {
		if (l.chapter > at.chapter || (l.chapter === at.chapter && l.paragraph > at.paragraph)) break;
		found = i;
	}
	return found;
}

/**
 * openingLine: the line the player opens at once the video can seek. A sentence's link (#554 stage 4) names its line
 * (`at`): that line, even the first (whose start may be after 0), or the last line before it in a text that no longer
 * has it. Without a link, the saved reading position's line, and nowhere (the start of the video) for the first line
 * or nothing saved. Null: stay at the start.
 */
export function openingLine(
	lines: readonly VideoLine[],
	at: { chapter: number; paragraph: number } | null,
	position: string
): number | null {
	if (lines.length === 0) return null;
	if (at !== null) return lineOfPosition(lines, `${at.chapter}:${at.paragraph}`);
	const i = lineOfPosition(lines, position);
	return i <= 0 || position === '' ? null : i;
}

/** formatClock: a time on the video as m:ss, or h:mm:ss from an hour (reader/sentence-sources.json `label`). */
export function formatClock(ms: number): string {
	const total = Math.floor(Math.max(0, ms) / 1000);
	const h = Math.floor(total / 3600);
	const m = Math.floor(total / 60) % 60;
	const s = String(total % 60).padStart(2, '0');
	return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${s}` : `${m}:${s}`;
}

/** durationOf: a media element's duration (seconds) as whole milliseconds; null when it is none a video text keeps. */
export function durationOf(seconds: number): number | null {
	if (!Number.isFinite(seconds) || seconds <= 0) return null;
	const ms = Math.round(seconds * 1000);
	return ms >= 1 && ms <= MAX_VIDEO_MS ? ms : null;
}

/** lengthMatches: the chosen file is as long as the video the text was made for (within LENGTH_SLACK_MS). */
export function lengthMatches(saved: number, chosen: number): boolean {
	return Math.abs(saved - chosen) <= LENGTH_SLACK_MS;
}

/** What stops Start watching: no video, a video the browser cannot play, no subtitles, or subtitles over 20 MB. */
export type VideoProblem = '' | 'needVideo' | 'unplayable' | 'needSubtitles' | 'tooLarge';

/** What stops a video import: no video, an unplayable one, no subtitles, or subtitles too large; '' when it can go. */
export function videoProblem(pick: {
	video: File | null;
	length: number | null;
	subtitles: File | null;
}): VideoProblem {
	if (!pick.video) return 'needVideo';
	if (pick.length === null) return 'unplayable';
	if (!pick.subtitles) return 'needSubtitles';
	if (pick.subtitles.size > IMPORT_MAX_BYTES) return 'tooLarge';
	return '';
}

/** A WebVTT time: hh:mm:ss.ttt. */
function vttTime(ms: number): string {
	const pad = (n: number, w = 2): string => String(n).padStart(w, '0');
	return `${pad(Math.floor(ms / 3600000))}:${pad(Math.floor(ms / 60000) % 60)}:${pad(Math.floor(ms / 1000) % 60)}.${pad(ms % 1000, 3)}`;
}

/**
 * vttOf: the lines as a WebVTT file, for the video's captions track (the browser's own captions, off until chosen)
 * and for the automatic subtitles' import (autoLines.ts cues).
 * The text is escaped (& < >), so a cue can carry no markup and no "-->"; a line break becomes a space.
 */
export function vttOf(lines: readonly Pick<VideoLine, 'start' | 'end' | 'text'>[]): string {
	const escape = (s: string): string =>
		s
			.replace(/&/g, '&amp;')
			.replace(/</g, '&lt;')
			.replace(/>/g, '&gt;')
			.replace(/\s*\n\s*/g, ' ');
	const cues = lines.map((l) => `${vttTime(l.start)} --> ${vttTime(l.end)}\n${escape(l.text)}\n`);
	return ['WEBVTT\n', ...cues].join('\n');
}
