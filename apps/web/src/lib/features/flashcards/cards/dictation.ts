// Dictation cards (#229, docs/contracts/cards/dictation.json): the front plays the word, the learner types it.
// How a typed answer is checked and marked, how replays count, the workspace setting and the playback rates.
// The sound itself (clip or device voice, and the no-sound state) is the listening card's (./listening.ts).

import { spelledOut, typedSlip, type Slip } from '#lib/languages/typedSpelling.ts';
import { parsePinyin } from '#lib/exercises/tones.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import { SPEECH_RATE } from '#lib/native/speech.ts';
import type { ReviewGrade, ReviewMeta } from '#lib/studycore/types.ts';
import { lowerForHints, type HintEntry } from '../face/hints';

/** Slow playback is 0.75 of the normal rate (owner, 2026-11-27). */
export const DICTATION_SLOW = 0.75;

/** The workspace-settings key (docs/contracts/settings/workspace-settings.json). */
export const DICTATION_SETTINGS_KEY = 'dictation';

export interface DictationSettings {
	/** Play the word at 0.75× by default. */
	slow: boolean;
	/** Replays before the answer that do not count as a hint (0–10). */
	freeReplays: number;
}

export const DICTATION_DEFAULTS: Readonly<DictationSettings> = { slow: false, freeReplays: 3 };
export const MAX_FREE_REPLAYS = 10;

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/** readDictationSettings reads `settings.dictation` member by member; anything invalid is that member's default. */
export function readDictationSettings(settings: Record<string, unknown> | null | undefined): DictationSettings {
	const stored = settings?.[DICTATION_SETTINGS_KEY];
	const root = isObject(stored) ? stored : {};
	const out = { ...DICTATION_DEFAULTS };
	if (typeof root.slow === 'boolean') out.slow = root.slow;
	const n = root.freeReplays;
	if (typeof n === 'number' && Number.isFinite(n))
		out.freeReplays = Math.min(MAX_FREE_REPLAYS, Math.max(0, Math.floor(n + 0.5)));
	return out;
}

/** dictationPatch: the merge patch that changes one member (`PUT /api/workspaces/{id}` `{settings: patch}`). */
export function dictationPatch<K extends keyof DictationSettings>(
	member: K,
	value: DictationSettings[K]
): Record<string, unknown> {
	return { [DICTATION_SETTINGS_KEY]: { [member]: value } };
}

/** The rate the shell's voice (QinqinSpeech) speaks at: the learner rate, times 0.75 when slow. */
export function nativeDictationRate(slow: boolean): number {
	return slow ? SPEECH_RATE * DICTATION_SLOW : SPEECH_RATE;
}

const EDGES = /^[\p{P}\p{S}]+|[\p{P}\p{S}]+$/gu;

/** normaliseDictation: NFKC, lower case, no white space, no punctuation or symbols at either end. */
export function normaliseDictation(text: string): string {
	return text.normalize('NFKC').toLowerCase().replace(/\s+/gu, '').replace(EDGES, '');
}

const KATAKANA = /[ァ-ヶ]/g;
const hiragana = (text: string): string => text.replace(KATAKANA, (c) => String.fromCharCode(c.charCodeAt(0) - 0x60));

const PINYIN_SEPARATORS = /[\s'’ʼ`\-·]+/gu;

/** The two keys a pinyin text matches by: tone marks run together, and tone numbers (neutral without one). */
function pinyinKeys(value: string): string[] {
	const marked = value.normalize('NFC').toLowerCase().replace(PINYIN_SEPARATORS, '').replace(/v/g, 'ü');
	const numbered = parsePinyin(value)
		.map((s) => s.plain + (s.tone === 5 ? '' : String(s.tone)))
		.join('');
	return [marked, numbered];
}

/** The key of typed pinyin: tone numbers stay (neutral 5 or 0 dropped), tone marks run together. */
function typedPinyinKey(typed: string): string {
	const text = typed
		.normalize('NFKC')
		.normalize('NFC')
		.toLowerCase()
		.replace(PINYIN_SEPARATORS, '')
		.replace(/u:/g, 'ü')
		.replace(/v/g, 'ü');
	return /\d/.test(text) ? text.replace(/[05]/g, '') : text;
}

export type DictationVerdict = 'right' | 'reading' | 'wrong' | 'empty';
export type Mark = 'ok' | 'extra' | 'missing';

export interface MarkedChar {
	char: string;
	mark: Mark;
}

export interface DictationCheck {
	verdict: DictationVerdict;
	/** Good, Hard, Again, or null (nothing typed: self-graded). */
	grade: ReviewGrade | null;
	/** The written form the marks compare against (the closest one). */
	answer: string;
	typedMarks: MarkedChar[];
	answerMarks: MarkedChar[];
	/** A right answer that was a slip (#745): what it had wrong (its marks, an older spelling, its hyphens). */
	slip?: Slip;
}

export interface DictationEntry {
	written: string;
	forms?: readonly { text: string }[];
	variants?: readonly { written: string }[];
	readings: readonly { type: string; value: string }[];
}

/** The written forms a dictation accepts, in order (written, forms, variants), each once. */
export function writtenForms(entry: DictationEntry): string[] {
	const out: string[] = [];
	for (const text of [
		entry.written,
		...(entry.forms ?? []).map((f) => f.text),
		...(entry.variants ?? []).map((v) => v.written)
	]) {
		if (text.trim() !== '' && !out.includes(text)) out.push(text);
	}
	return out;
}

/** The readings of the language's sound type the card says (a pinned one only, when it is one of them). */
function soundReadings(language: string, entry: DictationEntry, pinned?: string): { type: string; value: string }[] {
	const types = profileOf(language).readings;
	const all = entry.readings.filter((r) => types.includes(r.type) && r.value.trim() !== '');
	const pin = all.filter((r) => r.value === pinned);
	return pin.length > 0 ? pin : all;
}

function isReading(typed: string, readings: readonly { type: string; value: string }[]): boolean {
	for (const r of readings) {
		if (r.type === 'pinyin') {
			const key = typedPinyinKey(typed);
			if (key !== '' && pinyinKeys(r.value).includes(key)) return true;
		} else if (hiragana(normaliseDictation(r.value)) === hiragana(normaliseDictation(typed))) {
			return true;
		}
	}
	return false;
}

/**
 * markChars aligns the typed text with an answer by a longest common subsequence over code points: a match when the
 * characters are equal and it keeps the longest subsequence, else the typed character is extra when dropping it keeps
 * it, else the answer character is missing.
 */
export function markChars(typed: string, answer: string): { typedMarks: MarkedChar[]; answerMarks: MarkedChar[] } {
	const a = [...typed];
	const b = [...answer];
	const dp: number[][] = Array.from({ length: a.length + 1 }, () => new Array<number>(b.length + 1).fill(0));
	for (let i = a.length - 1; i >= 0; i--) {
		for (let j = b.length - 1; j >= 0; j--) {
			dp[i][j] = a[i] === b[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1]);
		}
	}
	const typedMarks: MarkedChar[] = [];
	const answerMarks: MarkedChar[] = [];
	let i = 0;
	let j = 0;
	while (i < a.length || j < b.length) {
		if (i < a.length && j < b.length && a[i] === b[j] && dp[i][j] === dp[i + 1][j + 1] + 1) {
			typedMarks.push({ char: a[i++], mark: 'ok' });
			answerMarks.push({ char: b[j++], mark: 'ok' });
		} else if (i < a.length && (j >= b.length || dp[i + 1][j] >= dp[i][j + 1])) {
			typedMarks.push({ char: a[i++], mark: 'extra' });
		} else {
			answerMarks.push({ char: b[j++], mark: 'missing' });
		}
	}
	return { typedMarks, answerMarks };
}

const okCount = (marks: readonly MarkedChar[]): number => marks.filter((m) => m.mark === 'ok').length;

/**
 * checkDictation: the verdict of a typed answer (right: a written form; reading: the sound without the characters;
 * wrong; empty), its grade, and the character marks against the closest written form.
 */
export function checkDictation(args: {
	language: string;
	entry: DictationEntry;
	typed: string;
	pinned?: string;
	/** The dictionary's other words a Portuguese slip could hit (answer keys; slips.ts). */
	others?: ReadonlySet<string>;
}): DictationCheck {
	const typed = normaliseDictation(args.typed);
	const forms = writtenForms(args.entry);
	const keyed = forms.map((form) => ({ form, key: normaliseDictation(form) }));
	if (typed === '') return { verdict: 'empty', grade: null, answer: forms[0] ?? '', typedMarks: [], answerMarks: [] };

	let best: { answer: string; typedMarks: MarkedChar[]; answerMarks: MarkedChar[] } | null = null;
	for (const { form, key } of keyed) {
		const marks = markChars(typed, key);
		if (best === null || okCount(marks.answerMarks) > okCount(best.answerMarks)) best = { answer: form, ...marks };
	}
	const right = keyed.find(({ key }) => key === typed);
	if (right !== undefined) {
		const marks = markChars(typed, right.key);
		return { verdict: 'right', grade: 3, answer: right.form, ...marks };
	}
	// German typed without ä ö ü ß (ae oe ue ss, typedSpelling.ts) is the written form: every character is right.
	const spelled = spelledOut(typed, args.language);
	const spelledRight = keyed.find(({ key }) => spelledOut(key, args.language) === spelled);
	if (spelledRight !== undefined) {
		const ok = (text: string): MarkedChar[] => [...text].map((char) => ({ char, mark: 'ok' }));
		return {
			verdict: 'right',
			grade: 3,
			answer: spelledRight.form,
			typedMarks: ok(typed),
			answerMarks: ok(spelledRight.key)
		};
	}
	// Portuguese (#735): a slip of the marks or a spelling from before 1990 is right, the differences marked so the
	// learner sees the correction (typedSlip), unless it hits another word.
	for (const { form, key } of keyed) {
		const slip = typedSlip(typed, key, args.language, args.others);
		if (slip !== null) return { verdict: 'right', grade: 3, answer: form, ...markChars(typed, key), slip };
	}
	const marks = best ?? { answer: '', ...markChars(typed, '') };
	if (isReading(typed, soundReadings(args.language, args.entry, args.pinned))) {
		return { verdict: 'reading', grade: 2, ...marks };
	}
	return { verdict: 'wrong', grade: 1, ...marks };
}

/** replayHints: plays before the answer beyond the first one and the free replays, each a hint. */
export function replayHints(plays: number, freeReplays: number): number {
	return Math.max(0, plays - 1 - freeReplays);
}

/** freeReplaysLeft: how many replays are still free (0 once each replay counts as a hint). */
export function freeReplaysLeft(plays: number, freeReplays: number): number {
	return Math.max(0, freeReplays - Math.max(0, plays - 1));
}

/** dictationResult: the check's grade with the replay hints applied by the hint rule (hints.json). */
export function dictationResult(
	grade: ReviewGrade | null,
	hints: number
): { suggested: ReviewGrade | null; meta: ReviewMeta } {
	const meta: ReviewMeta = {};
	if (grade === 1) meta.mistakes = 1;
	if (hints > 0) meta.hints = hints;
	return { suggested: lowerForHints(grade, hints), meta };
}

/** dictationHintEntry: a word whose written form is one of its readings (a kana word) offers no reading hint here. */
export function dictationHintEntry(entry: HintEntry): HintEntry {
	if (entry.hasWritten === true) return entry;
	return { ...entry, hasReading: false, hasRomanisation: false };
}
