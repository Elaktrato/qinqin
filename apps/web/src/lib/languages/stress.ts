// Russian stress marks (#709, docs/contracts/languages/stress.json; plan ruling 8.4): the stressed form is Russian's
// reading, written in the word with a combining acute (U+0301) after the stressed vowel. Search and typed answers
// ignore the marks and take е for ё (foldStressYo). The Go side is server/internal/lang/stress.go; both read the
// fixture.

import { ACUTE, GRAVE, TILDE, accentMark, isLatin, softDotted, stripAccents } from './accents';

const DOT_ABOVE = '\u0307';
const VOWELS = 'аеёиоуыэюяАЕЁИОУЫЭЮЯ';
const COMBINING = /^\p{Mn}$/u;
const LETTER = /^\p{L}$/u;
const CYRILLIC = /^\p{Script=Cyrillic}$/u;

const isMark = (c: string) => COMBINING.test(c);
const inWord = (c: string) => LETTER.test(c) || isMark(c) || c === "'" || c === '-';

/** markWord: one word of markStress. */
function markWord(word: readonly string[]): string {
	const out: string[] = [];
	const marked = new Set<number>();
	let vowels = 0;
	let last = -1;
	for (const c of word) {
		if ((c === "'" || c === ACUTE) && last >= 0) marked.add(last);
		else if (isMark(c)) out.push(c);
		else {
			last = -1;
			if (VOWELS.includes(c)) {
				vowels++;
				last = out.length;
			}
			out.push(c);
		}
	}
	return out.map((c, i) => (marked.has(i) && vowels > 1 && c !== 'ё' && c !== 'Ё' ? c + ACUTE : c)).join('');
}

/**
 * markStress: a source's stress notation as marks: an apostrophe after the stressed vowel (OpenRussian's молоко')
 * becomes U+0301 after it, and a mark already given counts the same. Per word, a word of one vowel and ё get no mark,
 * two marks stay (variant stress), and a vowel marked twice gets one. An apostrophe after anything but a vowel stays
 * (д'Артаньян). The result is NFC.
 */
export function markStress(s: string): string {
	const chars = [...s.normalize('NFC')];
	let out = '';
	for (let i = 0; i < chars.length;) {
		if (!inWord(chars[i])) {
			out += chars[i++];
			continue;
		}
		let j = i;
		while (j < chars.length && inWord(chars[j])) j++;
		out += markWord(chars.slice(i, j));
		i = j;
	}
	return out;
}

/**
 * stripStress: the stress marks removed: U+0301 and U+0300 on a Cyrillic letter, also inside a composed letter (ѐ is
 * е). ё and й stay; marks on another script stay (café). The result is NFC.
 */
export function stripStress(s: string): string {
	let out = '';
	let base = '';
	for (const c of s.normalize('NFD')) {
		if (c === ACUTE || c === GRAVE) {
			if (base !== '' && CYRILLIC.test(base)) continue;
		} else if (!isMark(c)) base = c;
		out += c;
	}
	return out.normalize('NFC');
}

/** foldYo: ё written е, Ё written Е. */
export function foldYo(s: string): string {
	return s.replace(/ё/gu, 'е').replace(/Ё/gu, 'Е');
}

/** foldStressYo: what Russian search and typed answers compare: no stress marks, ё as е. Case is unchanged. */
export function foldStressYo(s: string): string {
	return foldYo(stripStress(s));
}

/**
 * stripInWord: every mark a reading written in the word may carry removed: Russian stress (stripStress) and Lithuanian
 * accents (accents.ts stripAccents). Only a reading's own spelling is ever stripped this way.
 */
export function stripInWord(s: string): string {
	return stripAccents(stripStress(s));
}

/** strippedInWord: stripInWord drops `m`, a mark of `base`. */
function strippedInWord(base: string, m: string): boolean {
	if (CYRILLIC.test(base)) return m === ACUTE || m === GRAVE;
	if (isLatin(base)) return accentMark(m) || (m === DOT_ABOVE && softDotted(base));
	return false;
}

/** writtenInWord: stressMarks writes `m`, a mark of `base` (a grave on a Cyrillic letter is secondary stress). */
function writtenInWord(base: string, m: string): boolean {
	if (CYRILLIC.test(base)) return m === ACUTE;
	if (isLatin(base)) return accentMark(m);
	return false;
}

/** One mark a stressed spelling writes into a text: the code-point index of its letter in the text, and the mark. */
export interface StressMark {
	index: number;
	mark: string;
}

/**
 * stressMarks: the marks `stressed` writes into `text` (NFC), when `stressed` spells `text` once its marks are stripped
 * (stripInWord; letter by letter, case aside; ё and е differ) and `text` has no such marks of its own; else null
 * (docs/contracts/languages/stress.json and accents.json, apply). Russian: U+0301 on a Cyrillic letter (a grave, or a
 * composed ѐ, is secondary stress and gives none). Lithuanian: an acute, grave or tilde on a Latin letter.
 */
export function stressMarks(text: string, stressed: string): StressMark[] | null {
	const t = [...text.normalize('NFC')];
	if (stripInWord(text) !== t.join('')) return null;
	const plain = [...stripInWord(stressed)];
	if (plain.length !== t.length) return null;
	for (let i = 0; i < t.length; i++) if (t[i].toLowerCase() !== plain[i].toLowerCase()) return null;
	const marks: StressMark[] = [];
	const add = (index: number, mark: string) => {
		if (index >= 0 && marks.at(-1)?.index !== index) marks.push({ index, mark });
	};
	let i = -1;
	let base = '';
	for (const c of stressed.normalize('NFC')) {
		if (!isMark(c)) {
			i++;
			const parts = [...c.normalize('NFD')];
			base = parts[0];
			for (const m of parts.slice(1)) if (writtenInWord(base, m)) add(i, m);
			continue;
		}
		if (writtenInWord(base, c)) add(i, c);
		else if (!strippedInWord(base, c)) i++;
	}
	return i === plain.length - 1 ? marks : null;
}

/** stressedVowels: the code-point indices in `text` (NFC) of the letters `stressed` marks (stressMarks), else null. */
export function stressedVowels(text: string, stressed: string): number[] | null {
	return stressMarks(text, stressed)?.map((m) => m.index) ?? null;
}

/** applyStress: `text` with the marks of `stressed` written in (stressMarks), NFC; null when they differ. */
export function applyStress(text: string, stressed: string): string | null {
	const marks = stressMarks(text, stressed);
	if (marks === null) return null;
	const at = new Map(marks.map((m) => [m.index, m.mark]));
	return [...text.normalize('NFC')]
		.map((c, i) => c + (at.get(i) ?? ''))
		.join('')
		.normalize('NFC');
}

/** One piece of a text as StressedText draws it: plain letters, or one letter with a stress mark over it. */
export interface StressPart {
	text: string;
	mark: boolean;
	/** The Lithuanian accent drawn instead of the acute (#206): a grave (rankà) or a tilde (vaĩkas). */
	accent?: 'grave' | 'tilde';
}

/**
 * stressParts: `text` cut for drawing the marks of `stressed` over it (#719): each marked letter a part of its own;
 * one plain part when `stressed` gives no mark that fits (stressedVowels). The parts join to `text` (NFC).
 */
export function stressParts(text: string, stressed: string | null | undefined): StressPart[] {
	const marks = (stressed ? stressMarks(text, stressed) : null) ?? [];
	const kinds = new Map(marks.map((m) => [m.index, m.mark]));
	let at = 0;
	return stressPartsAt(
		text,
		marks.map((m) => m.index)
	).map((part) => {
		const kind = part.mark ? accentKind(kinds.get(at)) : undefined;
		at += [...part.text].length;
		return kind ? { ...part, accent: kind } : part;
	});
}

/** accentKind: the accent a mark draws other than the acute (StressPart.accent), else undefined. */
export function accentKind(mark: string | undefined): 'grave' | 'tilde' | undefined {
	if (mark === GRAVE) return 'grave';
	if (mark === TILDE) return 'tilde';
	return undefined;
}

/**
 * stressPartsAt: `text` cut at the code-point indices `marks` (stressMarksOf, a sentence's marks shifted to a piece of
 * it): each such letter a part of its own; an index outside the text, or not a letter, is left out.
 */
export function stressPartsAt(text: string, marks: readonly number[]): StressPart[] {
	const points = [...text.normalize('NFC')];
	const vowels = [...new Set(marks)]
		.filter((v) => Number.isInteger(v) && v >= 0 && v < points.length && /^\p{L}$/u.test(points[v]))
		.sort((a, b) => a - b);
	if (vowels.length === 0) return [{ text: points.join(''), mark: false }];
	const parts: StressPart[] = [];
	let at = 0;
	for (const v of vowels) {
		if (v > at) parts.push({ text: points.slice(at, v).join(''), mark: false });
		parts.push({ text: points[v], mark: true });
		at = v + 1;
	}
	if (at < points.length) parts.push({ text: points.slice(at).join(''), mark: false });
	return parts;
}

/**
 * stressedSpellings: the distinct spellings of `written` with the marks of its stress readings (type `stress`, those
 * that spell it), in their order. One spelling with a mark is the word's stress; several are variants or homographs
 * (за́мок and замо́к in one entry), each shown, none drawn in the word.
 */
export function stressedSpellings(written: string, readings: readonly { type: string; value?: string }[]): string[] {
	const out: string[] = [];
	for (const r of readings) {
		if (r.type !== 'stress' || !r.value) continue;
		const s = applyStress(written, r.value);
		if (s !== null && s !== stripInWord(s) && !out.includes(s)) out.push(s);
	}
	return out;
}

/** wordStress: the one stressed spelling of `written` its stress readings give (stressedSpellings), else null. */
export function wordStress(written: string, readings: readonly { type: string; value?: string }[]): string | null {
	const all = stressedSpellings(written, readings);
	return all.length === 1 ? all[0] : null;
}
