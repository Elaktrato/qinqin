// Checking a sentence dictation (docs/contracts/dictation/check.json): the sentence is cut into words (the server's
// segmentation, `POST /api/segment` with readings; without it, characters or space-separated words), the typed answer
// is aligned against them, and every word is heard (typed exactly, in its characters or, in Japanese, its kana) or
// missed. Punctuation, symbols, spaces, width and letter case never count. Pure.

import { spelledOut } from '#lib/languages/typedSpelling.ts';
import { folds } from '#lib/languages/profiles.ts';
import { foldYo } from '#lib/languages/stress.ts';
import { stripAccents } from '#lib/languages/accents.ts';
import type { SegmentMatch } from '#lib/api/types.ts';
import type { ReviewGrade } from '#lib/studycore/types.ts';

/** One word of the sentence as the check sees it. */
export interface DictationToken {
	/** The word as written in the sentence. */
	surface: string;
	/** The entry the segmenter matched it to (its first candidate), or null. */
	entryId: number | null;
	/** Its kana reading (Japanese), or null. */
	reading: string | null;
	/** A function word (a particle, the copula): never brings a card forward. */
	function: boolean;
}

/** One piece of the sentence as shown after the check: a word (scored) or the text between words. */
export interface DictationPiece {
	text: string;
	/** null: punctuation or spaces, not scored. */
	heard: boolean | null;
}

export interface DictationCheck {
	/** The sentence in pieces, in order (they join to the sentence). */
	pieces: DictationPiece[];
	/** The typed characters that matched no word, in order (normalised). */
	extra: string;
	/** The same characters as typed (case, accents, script kept), runs of them joined by a space: for display. */
	extraTyped: string;
	/** Code points of the words heard, and of all words (normalised). */
	heard: number;
	total: number;
	/** The drill grade: 3 every word heard and nothing extra, 2 at least 80 % heard, else 1. */
	grade: ReviewGrade;
	/** The entries of the missed words (not function words), once each, in sentence order. */
	missedEntries: number[];
}

/** The share of the words (by characters) that still grades Hard. */
export const HARD_SHARE = 0.8;

const KATAKANA = /[ァ-ヶ]/g;
const NOT_SCORED = /[^\p{L}\p{N}\p{M}]|\p{Variation_Selector}/gu;
// Combining marks, and the halfwidth voiced marks ﾞ ﾟ that NFKC turns into them.
const MARK = /[\p{M}\uFF9E\uFF9F]/u;
const INVISIBLE = /[\p{M}\p{Cf}]/u;
const WORD_CHAR = /[\p{L}\p{N}\p{M}]/u;
// The scripts written without spaces: one character is one word where the segmenter found none.
const UNSPACED = /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}ーｰ々〆]/u;

/** hiragana: katakana as hiragana (ヶ becomes ゖ). */
function hiragana(text: string): string {
	return text.replace(KATAKANA, (c) => String.fromCharCode(c.charCodeAt(0) - 0x60));
}

/** normaliseDictationText: NFKC, lower case, katakana as hiragana, and only letters, digits and marks (no variation selectors). */
export function normaliseDictationText(text: string): string {
	return hiragana(text.normalize('NFKC').toLowerCase()).replace(NOT_SCORED, '');
}

/**
 * typedKey: a normalised typed answer as the language's folding reads it (#719): in Russian without stress marks
 * (U+0301, U+0300: never typed, ruling 8.10) and with ё as е; any other language unchanged. Per character as well as
 * whole, so the extra characters can be shown as typed.
 */
function typedKey(text: string, language: string): string {
	let out = text;
	if (folds(language, 'stress'))
		out = out
			.normalize('NFD')
			.replace(/[\u0300\u0301]/gu, '')
			.normalize('NFC');
	if (folds(language, 'accents')) out = stripAccents(out);
	if (folds(language, 'yo')) out = foldYo(out);
	return out;
}

interface Span {
	start: number;
	end: number;
	token: DictationToken | null;
}

const KANA = /[\p{Script=Hiragana}\p{Script=Katakana}ー]/u;

/** The trailing kana of a word (its okurigana or inflection), and the part before it. */
function splitTail(word: string): { head: string; tail: string } {
	const points = Array.from(word);
	let i = points.length;
	while (i > 0 && KANA.test(points[i - 1])) i--;
	return { head: points.slice(0, i).join(''), tail: points.slice(i).join('') };
}

/**
 * The stems whose kana change with the ending, by the last kanji before the trailing kana (alone or ending a
 * compound, where the reading ends with the listed kana; 出来る できる is an ordinary verb): 来る (く before る and
 * れば, こ before な, よ, さ, ら, い, ず and any other れ, else き: 来ます きます, 来ない こない, 来い こい, 来れば くれば,
 * 来れない これない) and 良い (always よ: 良かった
 * よかった; いい has no conjugated forms).
 */
const IRREGULAR_STEMS: Readonly<
	Record<string, { tail: string; readings: readonly string[]; stem: (ending: string) => string }>
> = {
	来: {
		tail: 'る',
		readings: ['くる'],
		stem: (ending) => (/^(る|れば)/u.test(ending) ? 'く' : /^[なよさらいずれ]/u.test(ending) ? 'こ' : 'き')
	},
	良: { tail: 'い', readings: ['いい', 'よい'], stem: () => 'よ' }
};

/**
 * surfaceReading: the kana reading of a match's surface. The segmenter's reading is its lemma's (食べる たべる for
 * 食べました): the lemma's trailing kana is taken off the reading and the surface's put on (たべました), where the
 * surface and the lemma share the part before their trailing kana. A match through a compound's stem (勉強 for
 * 勉強しています, `stem`) carries the stem's reading: the surface's kana after the stem is put on (べんきょうしています).
 * Otherwise (a different stem) null.
 */
export function surfaceReading(surface: string, lemma: string, reading: string, stem = ''): string | null {
	if (reading === '') return null;
	if (stem !== '' && stem !== surface && surface.startsWith(stem)) {
		const rest = surface.slice(stem.length);
		return Array.from(rest).every((c) => KANA.test(c)) ? hiraganaOf(reading) + hiraganaOf(rest) : null;
	}
	if (lemma === '' || surface === lemma) return reading;
	const s = splitTail(surface);
	const l = splitTail(lemma);
	if (s.head === '' || s.head !== l.head) return null;
	const kana = hiraganaOf(reading);
	// 来る and 良い, alone or at the end of a compound (帰って来る, 格好良い), conjugate on their own stem.
	const last = Array.from(l.head).at(-1) ?? '';
	const irregular = IRREGULAR_STEMS[last];
	if (irregular !== undefined && l.tail === irregular.tail && irregular.readings.some((r) => kana.endsWith(r))) {
		const ending = hiraganaOf(s.tail);
		return kana.slice(0, kana.length - 2) + irregular.stem(ending) + ending;
	}
	const tail = hiraganaOf(l.tail);
	if (kana.endsWith(tail) && kana.length > tail.length)
		return kana.slice(0, kana.length - tail.length) + hiraganaOf(s.tail);
	// A reading that is already the surface's.
	return kana.endsWith(hiraganaOf(s.tail)) ? kana : null;
}

function hiraganaOf(text: string): string {
	return hiragana(text.normalize('NFKC'));
}

/**
 * dictationTokens cuts a sentence into spans: the segmenter's matches (code-point offsets) are words; between them a
 * run of letters is one word in a spaced script and one word per character in Han or kana; the rest (punctuation,
 * spaces, symbols) is not a word. Matches that overlap or leave the text are ignored.
 */
export function dictationSpans(
	text: string,
	matches: readonly SegmentMatch[],
	saved: readonly number[] = []
): { points: string[]; spans: Span[] } {
	const points = Array.from(text);
	const spans: Span[] = [];
	let at = 0;
	const gap = (from: number, to: number) => {
		let i = from;
		while (i < to) {
			const c = points[i];
			if (!WORD_CHAR.test(c)) {
				let j = i + 1;
				while (j < to && !WORD_CHAR.test(points[j])) j++;
				spans.push({ start: i, end: j, token: null });
				i = j;
				continue;
			}
			let j = i + 1;
			if (!UNSPACED.test(c)) while (j < to && WORD_CHAR.test(points[j]) && !UNSPACED.test(points[j])) j++;
			// A combining mark (a decomposed dakuten, a variation selector) belongs to the character before it.
			else while (j < to && MARK.test(points[j])) j++;
			const surface = points.slice(i, j).join('');
			spans.push({ start: i, end: j, token: { surface, entryId: null, reading: null, function: false } });
			i = j;
		}
	};
	const sorted = [...matches].sort((a, b) => a.start - b.start || b.end - a.end);
	for (const m of sorted) {
		if (!Number.isInteger(m.start) || !Number.isInteger(m.end) || m.start < at || m.end <= m.start) continue;
		if (m.end > points.length) continue;
		gap(at, m.start);
		const surface = points.slice(m.start, m.end).join('');
		const reading =
			m.reading?.type === 'kana' ? surfaceReading(surface, m.lemma, m.reading.value, m.stem ?? '') : null;
		spans.push({
			start: m.start,
			end: m.end,
			token: { surface, entryId: entryOf(m, saved), reading, function: m.function === true }
		});
		at = m.end;
	}
	gap(at, points.length);
	return { points, spans: withMarks(points, spans) };
}

/**
 * withMarks: a word span of combining marks only (a decomposed dakuten after a segmenter match) joins the word before
 * it when they touch; with no word before it, it is not a word.
 */
function withMarks(points: readonly string[], spans: Span[]): Span[] {
	const out: Span[] = [];
	for (const span of spans) {
		const marks = span.token !== null && points.slice(span.start, span.end).every((c) => MARK.test(c));
		if (!marks) {
			out.push(span);
			continue;
		}
		const last = out.at(-1);
		if (last?.token && last.end === span.start) {
			const surface = points.slice(last.start, span.end).join('');
			// Marks that are read (a dakuten) change the word, so its reading no longer fits.
			const read = normaliseDictationText(points.slice(span.start, span.end).join('')) !== '';
			const reading = read ? null : last.token.reading;
			out[out.length - 1] = { ...last, end: span.end, token: { ...last.token, surface, reading } };
		} else out.push({ ...span, token: null });
	}
	return out;
}

/** entryOf: the match's first candidate the sentence was saved for, else its first candidate. */
function entryOf(m: SegmentMatch, saved: readonly number[]): number | null {
	return (m.entries.find((e) => saved.includes(e.id)) ?? m.entries[0])?.id ?? null;
}

/**
 * checkDictation aligns the typed answer with the sentence's words: the alignment that hears the most characters,
 * where a word is heard only when the answer holds it whole (its written form, its kana reading, or in German its
 * spelling with ae oe ue ss for ä ö ü ß) at that place, in sentence order; in Russian the typed stress marks are
 * ignored and е is ё (typedKey, #719). Typed characters outside any heard word are extra.
 */
export function checkDictation(
	text: string,
	matches: readonly SegmentMatch[],
	answer: string,
	saved: readonly number[] = [],
	language = ''
): DictationCheck {
	const { points, spans } = dictationSpans(text, matches, saved);
	const words = spans.flatMap((span, index) => {
		if (span.token === null) return [];
		const written = normaliseDictationText(span.token.surface);
		if (written === '') return [];
		const forms = [written];
		const reading = span.token.reading === null ? '' : normaliseDictationText(span.token.reading);
		if (reading !== '' && reading !== written) forms.push(reading);
		// German typed without ä ö ü ß: ae oe ue ss (typedSpelling.ts). A word is one spelling or the other, not a mix
		// (fußgaenger is not heard), since the typed text is aligned character by character as typed.
		const spelled = spelledOut(written, language);
		if (spelled !== written) forms.push(spelled);
		return [{ index, weight: Array.from(written).length, forms: forms.map((f) => Array.from(f)) }];
	});
	const typed = Array.from(typedKey(normaliseDictationText(answer), language));
	const n = words.length;
	const m = typed.length;
	// best[i][j]: the most characters heard with the first i words and the first j typed characters.
	const best: number[][] = Array.from({ length: n + 1 }, () => new Array<number>(m + 1).fill(0));
	const fits = (form: readonly string[], j: number) =>
		form.length <= j && form.every((c, k) => typed[j - form.length + k] === c);
	for (let i = 1; i <= n; i++) {
		for (let j = 0; j <= m; j++) {
			let value = Math.max(best[i - 1][j], j > 0 ? best[i][j - 1] : 0);
			for (const form of words[i - 1].forms) {
				if (fits(form, j)) value = Math.max(value, best[i - 1][j - form.length] + words[i - 1].weight);
			}
			best[i][j] = value;
		}
	}
	// Walk back: a word heard where it fits and keeps the best, else the word missed, else the character extra.
	const heardWords = new Set<number>();
	const used = new Array<boolean>(m).fill(false);
	let i = n;
	let j = m;
	while (i > 0) {
		const word = words[i - 1];
		const form = word.forms.find((f) => fits(f, j) && best[i - 1][j - f.length] + word.weight === best[i][j]);
		if (form !== undefined) {
			heardWords.add(word.index);
			for (let k = j - form.length; k < j; k++) used[k] = true;
			j -= form.length;
			i--;
		} else if (best[i - 1][j] === best[i][j]) {
			i--;
		} else {
			j--;
		}
	}
	const total = words.reduce((sum, w) => sum + w.weight, 0);
	const heard = best[n][m];
	const extra = typed.filter((_, k) => !used[k]).join('');
	const missedEntries: number[] = [];
	const pieces: DictationPiece[] = spans.map((span, index) => {
		const piece = points.slice(span.start, span.end).join('');
		const scored = span.token !== null && normaliseDictationText(span.token.surface) !== '';
		if (!scored) return { text: piece, heard: null };
		const ok = heardWords.has(index);
		const entry = span.token?.entryId ?? null;
		if (!ok && entry !== null && span.token?.function !== true && !missedEntries.includes(entry))
			missedEntries.push(entry);
		return { text: piece, heard: ok };
	});
	const extraTyped = typedRuns(answer, typed, used, language) ?? extra;
	return { pieces, extra, extraTyped, heard, total, grade: gradeOf(heard, total, extra), missedEntries };
}

/**
 * typedRuns: the answer's own characters with at least one unused normalised character, as runs of neighbouring
 * characters (a mark or format character that normalises to nothing stays in a run; anything else between them, a space included,
 * ends a run) joined by a space. Null when the answer does
 * not normalise character by character the way it does as a whole (a composed sequence): the caller shows `extra`.
 */
function typedRuns(
	answer: string,
	typed: readonly string[],
	used: readonly boolean[],
	language: string
): string | null {
	const points = Array.from(answer.normalize('NFC'));
	const runs: string[] = [];
	let run = '';
	let k = 0;
	let whole = '';
	for (const c of points) {
		const piece = typedKey(normaliseDictationText(c), language);
		whole += piece;
		const n = Array.from(piece).length;
		const extra = n > 0 && used.slice(k, k + n).some((u) => !u);
		k += n;
		// A mark or format character that normalises to nothing (a variation selector, a joiner) stays in a run.
		if (extra || (n === 0 && run !== '' && INVISIBLE.test(c))) run += c;
		else if (run !== '') {
			runs.push(run);
			run = '';
		}
	}
	if (run !== '') runs.push(run);
	return whole === typed.join('') ? runs.join(' ') : null;
}

/** gradeOf: 3 all heard and nothing extra; 2 at least HARD_SHARE heard; else 1. An empty sentence grades 3. */
function gradeOf(heard: number, total: number, extra: string): ReviewGrade {
	if (heard === total) return extra === '' ? 3 : 2;
	return heard >= total * HARD_SHARE ? 2 : 1;
}
