// Read aloud (#232; docs/contracts/reader/read-aloud.json): what is spoken and in which pieces, where reading starts
// and ends, the shadowing turn after a sentence, and the workspace setting `readAloud`. Pure rules; the player
// (readAloudPlayer.svelte.ts) speaks them, the reader draws the highlight. Offsets are code points of a paragraph's
// displayed text, as rangeForSpan draws them.
import { sentenceEnds } from './sentence';

/** The longest utterance, in code points: longer sentences are cut (browsers' voices stop on long text). */
export const MAX_UTTERANCE = 300;
/** Where a long sentence may be cut (besides white space). */
const PAUSE_MARKS = new Set(['、', '，', ',', '；', ';', '：', ':']);
const SPACE = /\s/u;
const SPEAKABLE = /[\p{L}\p{N}]/u;

/** The learner's turn after a sentence is SHADOW_FACTOR × the time it took to speak (owner, 2026-11-27). */
export const SHADOW_FACTOR = 1.5;
export const SHADOW_MIN_MS = 1000;
export const SHADOW_MAX_MS = 60000;

export const READ_ALOUD_KEY = 'readAloud';
/** The speed steps, slowest first. */
export const RATES: readonly number[] = [0.6, 0.75, 0.9, 1, 1.25];
/** The app's learner rate (native/speech.ts SPEECH_RATE). */
export const DEFAULT_RATE = 0.9;

/** A piece of a paragraph to speak: code points [start, end) and its text. */
export interface Utterance {
	start: number;
	end: number;
	text: string;
}

/** An utterance of a chapter: its paragraph too. */
export interface PlannedUtterance extends Utterance {
	p: number;
}

/** A place in a chapter: paragraph and code-point offset. */
export interface Place {
	p: number;
	offset: number;
}

/** piece trims [start, end) of cps and returns it when something in it can be spoken. */
function piece(cps: string[], start: number, end: number): Utterance | null {
	let s = start;
	let e = end;
	while (s < e && SPACE.test(cps[s])) s++;
	while (e > s && SPACE.test(cps[e - 1])) e--;
	if (e <= s) return null;
	const text = cps.slice(s, e).join('');
	return SPEAKABLE.test(text) ? { start: s, end: e, text } : null;
}

/** cutLong cuts the trimmed sentence [start, end) into pieces of at most MAX_UTTERANCE code points. */
function cutLong(cps: string[], start: number, end: number, out: Utterance[]): void {
	let s = start;
	while (end - s > MAX_UTTERANCE) {
		let cut = s + MAX_UTTERANCE;
		for (let i = s + MAX_UTTERANCE - 1; i >= s; i--) {
			if (PAUSE_MARKS.has(cps[i]) || SPACE.test(cps[i])) {
				cut = i + 1;
				break;
			}
		}
		const u = piece(cps, s, cut);
		if (u) out.push(u);
		s = cut;
		while (s < end && SPACE.test(cps[s])) s++;
	}
	const u = piece(cps, s, end);
	if (u) out.push(u);
}

/** splitUtterances: the pieces a paragraph is spoken in (contract `split`). */
export function splitUtterances(text: string): Utterance[] {
	const cps = Array.from(text);
	const out: Utterance[] = [];
	let from = 0;
	for (const to of sentenceEnds(cps)) {
		const trimmed = piece(cps, from, to);
		if (trimmed) cutLong(cps, trimmed.start, trimmed.end, out);
		from = to;
	}
	return out;
}

/**
 * planRange: every utterance from `from` to `to` (null: the chapter's end), clipped to the range, trimmed again and
 * dropped when nothing speakable is left (contract `range`).
 */
export function planRange(paragraphs: readonly string[], from: Place, to: Place | null): PlannedUtterance[] {
	if (to && (to.p < from.p || (to.p === from.p && to.offset <= from.offset))) return [];
	const last = to ? Math.min(to.p, paragraphs.length - 1) : paragraphs.length - 1;
	const out: PlannedUtterance[] = [];
	for (let p = Math.max(0, from.p); p <= last; p++) {
		const text = paragraphs[p] ?? '';
		const cps = Array.from(text);
		const lo = p === from.p ? from.offset : 0;
		const hi = to && p === to.p ? to.offset : cps.length;
		for (const u of splitUtterances(text)) {
			const s = Math.max(u.start, lo);
			const e = Math.min(u.end, hi);
			if (e <= s) continue;
			const clipped = s === u.start && e === u.end ? u : piece(cps, s, e);
			if (clipped) out.push({ p, ...clipped });
		}
	}
	return out;
}

/** shadowPauseMs: the learner's turn after a sentence that took `spokenMs` to speak (contract `shadow`). */
export function shadowPauseMs(spokenMs: number): number {
	const ms = Number.isFinite(spokenMs) ? Math.round(SHADOW_FACTOR * spokenMs) : SHADOW_MIN_MS;
	return Math.min(SHADOW_MAX_MS, Math.max(SHADOW_MIN_MS, ms));
}

export interface ReadAloudSettings {
	rate: number;
	shadowing: boolean;
}

/** snapRate: the nearest speed step (a tie to the slower). */
export function snapRate(rate: number): number {
	let best = RATES[0];
	for (const r of RATES) if (Math.abs(r - rate) < Math.abs(best - rate) - 1e-9) best = r;
	return best;
}

/** readAloudSettings reads the workspace settings' `readAloud` member by member (contract `settings.parse`). */
export function readAloudSettings(settings: Record<string, unknown> | null | undefined): ReadAloudSettings {
	const raw = settings?.[READ_ALOUD_KEY];
	const obj = raw !== null && typeof raw === 'object' && !Array.isArray(raw) ? (raw as Record<string, unknown>) : {};
	const rate = typeof obj.rate === 'number' && Number.isFinite(obj.rate) ? snapRate(obj.rate) : DEFAULT_RATE;
	return { rate, shadowing: typeof obj.shadowing === 'boolean' ? obj.shadowing : false };
}

/** readAloudPatch: the merge patch that stores one changed member. */
export function readAloudPatch(change: Partial<ReadAloudSettings>): Record<string, Partial<ReadAloudSettings>> {
	return { [READ_ALOUD_KEY]: { ...change } };
}
