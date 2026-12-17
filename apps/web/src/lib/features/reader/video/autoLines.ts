// Automatic subtitles, the lines (docs/contracts/hearing/README.md "Automatic subtitles"): the text the server wrote
// down for one piece is split into subtitle lines (at the end of each sentence, and a long sentence again at a comma or
// a space), and each line gets its time from the piece's stretches of speech: the text is spread over the speech in
// proportion to its letters, and a line's edge moves to a nearby pause, where lines most often change. The times are
// an estimate; the wiki says so.
import type { Span } from './autoPieces';

/** One subtitle line, in milliseconds of the file. */
export interface Cue {
	start: number;
	end: number;
	text: string;
}

/** Scripts written without spaces between words: their lines are shorter in characters. */
const UNSPACED = /^(zh|ja|ko|th|lo|km|my)\b/i;
/** The most letters a line has before it is split again (unspaced scripts, others). */
const MAX_LETTERS_UNSPACED = 28;
const MAX_LETTERS_SPACED = 80;
/** A line's edge moves to a pause at most this far away (ms of speech), or a quarter of the line, if more. */
const SNAP_MS = 1000;

/** The end of a sentence (with closing quotes and brackets after it), or a line break. */
const SENTENCE_END = /([。！？!?…；;]+[」』”’)）\]"']*|\.(?=\s)[」』”’)）\]"']*|\n)/u;
/** A comma-like mark a long sentence may be split after. */
const COMMA = /[，、,：:]/u;

function letters(s: string): number {
	return (s.match(/[\p{L}\p{N}]/gu) ?? []).length;
}

/** sentencesOf: the text split after each sentence end, trimmed, empty parts dropped. */
export function sentencesOf(text: string): string[] {
	const out: string[] = [];
	let rest = text;
	for (;;) {
		const m = SENTENCE_END.exec(rest);
		if (!m) break;
		const cut = m.index + m[0].length;
		out.push(rest.slice(0, cut));
		rest = rest.slice(cut);
	}
	out.push(rest);
	return out.map((s) => s.trim()).filter((s) => letters(s) > 0);
}

/** splitLong: a sentence with more than `most` letters, split in two near its middle (a comma, else a space, else a letter), again until each fits. */
export function splitLong(sentence: string, most: number): string[] {
	if (letters(sentence) <= most) return [sentence];
	const chars = Array.from(sentence);
	const mid = chars.length / 2;
	let best = -1;
	for (const pick of [(c: string) => COMMA.test(c), (c: string) => /\s/u.test(c)]) {
		for (let i = 1; i < chars.length - 1; i++) {
			if (pick(chars[i]) && (best < 0 || Math.abs(i + 1 - mid) < Math.abs(best - mid))) best = i + 1;
		}
		if (best > 0) break;
	}
	if (best <= 0 || best >= chars.length) best = Math.round(mid);
	const head = chars.slice(0, best).join('').trim();
	const tail = chars.slice(best).join('').trim();
	if (!head || !tail) return [sentence];
	return [...splitLong(head, most), ...splitLong(tail, most)];
}

/** linesOfText: the text's subtitle lines, before their times. */
export function linesOfText(text: string, language: string): string[] {
	const most = UNSPACED.test(language) ? MAX_LETTERS_UNSPACED : MAX_LETTERS_SPACED;
	return sentencesOf(text).flatMap((s) => splitLong(s, most));
}

/** The time `ms` into the speech (pauses skipped) as a time of the file. */
function fileTime(spans: readonly Span[], ms: number): number {
	let left = ms;
	for (const s of spans) {
		const length = s.end - s.start;
		if (left <= length) return s.start + left;
		left -= length;
	}
	return spans.at(-1)!.end;
}

/** The speech time (pauses skipped) at the end of span i. */
function speechAt(spans: readonly Span[], i: number): number {
	let sum = 0;
	for (let k = 0; k <= i; k++) sum += spans[k].end - spans[k].start;
	return sum;
}

/**
 * cuesOf: the piece's text as timed lines. `spans` are the piece's stretches of speech in file time, in order (none:
 * the whole piece, `fallback`). Each line takes the share of the speech still left that its letters have; a line's
 * edge that falls within SNAP_MS (or a quarter of the line) of a pause moves to that pause: the line before ends where
 * the speech stops, the next starts where it starts again. Lines keep their order and never overlap.
 */
export function cuesOf(text: string, language: string, spans: readonly Span[], fallback: Span): Cue[] {
	const lines = linesOfText(text, language);
	if (lines.length === 0) return [];
	const speech = spans.length > 0 ? spans : [fallback];
	const total = speechAt(speech, speech.length - 1);
	const weights = lines.map((l) => Math.max(1, letters(l)));
	const cues: Cue[] = lines.map((l) => ({ start: 0, end: 0, text: l }));
	cues[0].start = speech[0].start;
	cues.at(-1)!.end = speech.at(-1)!.end;
	// Each edge between two lines, in speech time: the line takes its letters' share of the speech still left, and
	// the edge moves to a pause near it that leaves the lines after it at least half their share.
	let rest = weights.reduce((a, b) => a + b, 0);
	let lastEdge = 0;
	for (let j = 0; j + 1 < lines.length; j++) {
		const left = total - lastEdge;
		const share = (left * weights[j]) / rest;
		rest -= weights[j];
		const at = lastEdge + share;
		const latest = total - (left * rest) / (rest + weights[j]) / 2;
		const reach = Math.max(SNAP_MS, share / 4);
		let snapped = -1;
		let distance = Infinity;
		for (let i = 0; i + 1 < speech.length; i++) {
			const edge = speechAt(speech, i);
			const d = Math.abs(edge - at);
			if (edge > lastEdge && edge <= latest && d <= reach && d < distance) {
				snapped = i;
				distance = d;
			}
		}
		if (snapped >= 0) {
			cues[j].end = speech[snapped].end;
			cues[j + 1].start = speech[snapped + 1].start;
			lastEdge = speechAt(speech, snapped);
		} else {
			const t = fileTime(speech, at);
			cues[j].end = t;
			cues[j + 1].start = t;
			lastEdge = at;
		}
	}
	return cues.map((c) => ({ ...c, start: Math.round(c.start), end: Math.round(Math.max(c.start, c.end)) }));
}
