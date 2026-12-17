// Reading a dictionary query as Hanyu Pinyin (#361, design §12): `guxiang` is a pinyin word (words only), `gu` or
// `gu3` a single syllable (grouped by tone, with a character strip). The toneless syllables are built from the
// initials, the finals each initial group takes and the zero-initial spellings (y, w), not listed by hand; a test
// checks them against the readings of the bundled Chinese test dictionary.

import type { Tone } from '#lib/exercises/tones.ts';
import { pinyinPlain } from '#lib/offline/searchPlain.ts';

export interface QuerySyllable {
	/** The syllable without its tone, lower case, ü kept. */
	plain: string;
	/** The tone the query gives (a mark or a digit), null when it gives none. */
	tone: Tone | null;
}

// Finals per initial group (ü is written u after j, q, x). Small slips here only make a split less likely.
const GROUPS: [string, string][] = [
	['b p m', 'a ai an ang ao ei en eng i ian iao ie in ing o u'],
	['m', 'e iu ou'],
	['p', 'ou'],
	['f', 'a an ang ei en eng o ou u'],
	['d t', 'a ai an ang ao e ei eng i ian iao ie ing ong ou u uan ui un uo'],
	['d', 'en ia iu'],
	['n l', 'a ai an ang ao e ei eng i ian iang iao ie in ing iu ong ou u uan un uo ü üe'],
	['n', 'en'],
	['l', 'ia o'],
	['g k h', 'a ai an ang ao e ei en eng ong ou u ua uai uan uang ui un uo'],
	['j q x', 'i ia ian iang iao ie in ing iong iu u uan ue un'],
	['zh ch sh', 'a ai an ang ao e en eng i ou u ua uai uan uang ui un uo'],
	['zh ch', 'ong'],
	['zh sh', 'ei'],
	['r', 'an ang ao e en eng i ong ou u ua uan ui un uo'],
	['z c s', 'a ai an ang ao e en eng i ong ou u uan ui un uo'],
	['z', 'ei']
];
const BARE = 'a ai an ang ao e ei en eng er o ou';
const Y = 'a an ang ao e i in ing o ong ou u uan ue un';
const W = 'a ai an ang ei en eng o u';

function buildSyllables(): Set<string> {
	const out = new Set<string>();
	for (const [initials, finals] of GROUPS) {
		for (const i of initials.split(' ')) for (const f of finals.split(' ')) out.add(i + f);
	}
	for (const f of BARE.split(' ')) out.add(f);
	for (const f of Y.split(' ')) out.add('y' + f);
	for (const f of W.split(' ')) out.add('w' + f);
	return out;
}

const SYLLABLE_SET = buildSyllables();
/** Every toneless syllable, sorted (for the data test). */
export const SYLLABLES: readonly string[] = [...SYLLABLE_SET].sort();
const LONGEST = 6;

/** isSyllable: a toneless Mandarin syllable (ü as ü; `lv` is read as `lü` before this). */
export function isSyllable(plain: string): boolean {
	return SYLLABLE_SET.has(plain);
}

/** The syllable count of the set (for the data test). */
export const SYLLABLE_COUNT = SYLLABLE_SET.size;

const MARKS: Record<string, Tone> = { '̄': 1, '́': 2, '̌': 3, '̀': 4 };
const SEPARATOR = /[\s'’ʼ`]/;

interface Letter {
	ch: string;
	/** A tone mark on this letter. */
	mark: Tone | null;
	/** A tone digit right after this letter. */
	digit: Tone | null;
	/** A separator right after this letter (a forced syllable end). */
	cut: boolean;
}

/** letters: the query's base letters with their marks, digits and separators; null when it holds anything else. */
function letters(query: string): Letter[] | null {
	const out: Letter[] = [];
	for (const ch of query.trim().toLowerCase().normalize('NFD')) {
		const last = out[out.length - 1];
		if (ch in MARKS) {
			if (!last || last.mark !== null) return null;
			last.mark = MARKS[ch];
		} else if (ch === '̈') {
			if (!last || last.ch !== 'u') return null;
			last.ch = 'ü';
		} else if (/[0-5]/.test(ch)) {
			// 0 is the neutral tone, as 5 (`wo3men0`).
			if (!last || last.digit !== null || last.cut) return null;
			last.digit = (ch === '0' ? 5 : Number(ch)) as Tone;
		} else if (SEPARATOR.test(ch)) {
			if (last) last.cut = true;
		} else if (/[a-zü]/.test(ch)) {
			if (last && last.digit !== null) last.cut = true;
			out.push({ ch: ch === 'v' ? 'ü' : ch, mark: null, digit: null, cut: false });
		} else {
			return null;
		}
	}
	return out.length === 0 ? null : out;
}

/**
 * segment: the query's letters cut into syllables, the fewest syllables first (`xian` is one syllable, `xi'an`
 * two); a digit or separator always ends one. null when no cut works.
 */
function segment(ls: Letter[]): QuerySyllable[] | null {
	const n = ls.length;
	// best[i]: the fewest syllables covering ls[i..], with the cut after the first one.
	const best: (number | null)[] = new Array(n + 1).fill(null);
	const next: number[] = new Array(n + 1).fill(-1);
	best[n] = 0;
	for (let i = n - 1; i >= 0; i--) {
		for (let j = i + 1; j <= Math.min(n, i + LONGEST); j++) {
			// A forced end inside the piece is not allowed.
			if (ls.slice(i, j - 1).some((l) => l.cut || l.digit !== null)) break;
			const rest = best[j];
			if (rest === null) continue;
			if (
				!isSyllable(
					ls
						.slice(i, j)
						.map((l) => l.ch)
						.join('')
				)
			)
				continue;
			if (best[i] === null || rest + 1 < (best[i] as number)) {
				best[i] = rest + 1;
				next[i] = j;
			}
		}
	}
	if (best[0] === null) return null;
	const out: QuerySyllable[] = [];
	for (let i = 0; i < n; i = next[i]) {
		const piece = ls.slice(i, next[i]);
		const mark = piece.find((l) => l.mark !== null)?.mark ?? null;
		const digit = piece[piece.length - 1].digit;
		out.push({ plain: piece.map((l) => l.ch).join(''), tone: digit ?? mark });
	}
	return out;
}

/** readPinyinQuery: the query as pinyin syllables (marks, digits, spaces or run together), or null when it is not. */
export function readPinyinQuery(query: string): QuerySyllable[] | null {
	const ls = letters(query);
	return ls === null ? null : segment(ls);
}

/**
 * readingSyllables: a dictionary's pinyin reading (`gù xiāng`, `Zhōng guó`, `gùshi`) as syllables; a syllable
 * without a mark is the neutral tone (5). Empty when it is not pinyin.
 */
export function readingSyllables(reading: string): QuerySyllable[] {
	const read = readPinyinQuery(reading);
	if (read === null) return [];
	return read.map((s) => ({ plain: s.plain, tone: s.tone ?? 5 }));
}

// --- Tones a search query gives (the server's pinyin.ReadQueryTones, ReadingTones and MatchTones) ---

/** A query read for its tones, letter by letter: the letters of its plain form and the tones on or after them. */
export interface ToneQuery {
	letters: number;
	/** Letter index: the tone of the mark on it. */
	mark: Map<number, number>;
	/** Letter index: the tone of the digit after it. */
	digit: Map<number, number>;
	/** Letter index: a space or apostrophe after it. */
	cut: Set<number>;
}

const COMBINING_TONES: Record<string, number> = { '\u0304': 1, '\u0301': 2, '\u030c': 3, '\u0300': 4 };

/**
 * readQueryTones: a search query as pinyin letters with the tones it gives (marks, or digits after a syllable: 1-4,
 * 5 and 0 the neutral tone); null when it holds anything else or gives no tone. Nothing is split into syllables, so
 * the server and the device cannot read a query differently.
 */
export function readQueryTones(query: string): ToneQuery | null {
	const q: ToneQuery = { letters: 0, mark: new Map(), digit: new Map(), cut: new Set() };
	let toned = false;
	let prev = '';
	for (const ch of query.trim().toLowerCase().normalize('NFD')) {
		const last = q.letters - 1;
		if (/[a-z]/.test(ch)) q.letters++;
		else if (ch in COMBINING_TONES) {
			if (q.letters === 0 || q.mark.has(last)) return null;
			q.mark.set(last, COMBINING_TONES[ch]);
			toned = true;
		} else if (ch === '\u0308' || ch === ':') {
			if (prev !== 'u') return null;
		} else if (ch === '\u0302') {
			if (prev !== 'e') return null;
		} else if (/[0-5]/.test(ch)) {
			if (q.letters === 0 || q.digit.has(last)) return null;
			q.digit.set(last, ch === '0' ? 5 : Number(ch));
			toned = true;
		} else if (/[ \t'’]/.test(ch)) {
			if (q.letters > 0) q.cut.add(last);
		} else return null;
		prev = ch;
	}
	// A letter the server does not know (ẃ, ý) is no pinyin there: its letters must be the plain form's.
	return toned && q.letters > 0 && q.letters === pinyinPlain(query).length ? q : null;
}

/** One syllable of a reading: the letters of its plain form it spans, and its tone (5 the neutral one). */
export interface ReadingTone {
	letters: number;
	tone: number;
}

const SPECIALS = new Set(['m', 'n', 'ng', 'hm', 'hng', 'e']);

/** toneOf: the tone a single written syllable gives (a final digit or a mark), 5 when none. */
function toneOf(piece: string): number {
	const d = /([1-5])$/.exec(piece);
	if (d) return Number(d[1]);
	for (const ch of piece.normalize('NFD')) if (ch in COMBINING_TONES) return COMBINING_TONES[ch];
	return 5;
}

/** readingSyllable: one written syllable (marks precomposed or combining, or a digit) as the server reads it; null when it is none. */
function readingSyllable(piece: string): ReadingTone | null {
	const base = piece
		.toLowerCase()
		.normalize('NFD')
		.replaceAll('u:', 'u')
		.replace(/[^a-z]/g, '');
	const read = readPinyinQuery(piece.replaceAll('u:', 'ü'));
	const one =
		(read !== null && read.length === 1 && read[0].plain !== 'rua') || // ruá: a syllable the server does not take
		(SPECIALS.has(base) && piece === piece.toLowerCase()) || // an upper-case M or NG is an abbreviation
		/^[iuv]$/.test(base); // a letter read as a syllable (U盘 u pán)
	return one && base.length > 0 ? { letters: base.length, tone: toneOf(piece) } : null;
}

/**
 * readingTones: a dictionary's pinyin reading as syllables, as the server's pinyin.ReadingTones reads it: each piece
 * between spaces and apostrophes is one syllable, optionally with an erhua r (`nǎr`, `diǎnr`); CC-CEDICT's lone `r5`
 * is a neutral syllable of one letter. A reading whose syllables are written together (`kěnéng`) is not read (null),
 * on both sides, so it ranks in the plain tiers; null too when the reading is not pinyin.
 */
export function readingTones(reading: string): ReadingTone[] | null {
	const out: ReadingTone[] = [];
	for (const piece of reading.split(/[\s'’]+/).filter((p) => p !== '')) {
		if (pinyinPlain(piece) === '') continue; // punctuation or a number (`3 yue4 1 0 ri4`): no syllable, as on the server
		if (piece.includes('0')) return null; // a 0 is a query's neutral tone only: no syllable to the server either
		if (/^r5?$/i.test(piece)) {
			out.push({ letters: 1, tone: 5 });
			continue;
		}
		const syl = readingSyllable(piece);
		if (syl !== null) {
			out.push(syl);
			continue;
		}
		const erhua = /^(.+?)r5?$/i.exec(piece);
		const stem = erhua === null ? null : readingSyllable(erhua[1]);
		if (stem === null) return null;
		out.push(stem, { letters: 1, tone: 5 });
	}
	return out.length > 0 ? out : null;
}

/**
 * matchTones: a reading has the tones a query gives, the query's letters being the reading's plain form (prefix: its
 * start). Each syllable the query covers takes the tone of a mark on its letters or a digit after its last letter,
 * or any tone when the query gives none; a digit, space or apostrophe inside a syllable, or a tone on a syllable the
 * query only starts (`ma3` against mǎi), is no match. Search ranks these readings first, on the server and the device
 * (offline/search.ts).
 */
export function matchTones(q: ToneQuery, reading: readonly ReadingTone[], prefix: boolean): boolean {
	const total = reading.reduce((n, s) => n + s.letters, 0);
	if (total < q.letters || (!prefix && total !== q.letters)) return false;
	let start = 0;
	for (const s of reading) {
		if (start >= q.letters) break;
		const end = start + s.letters;
		let given = 0;
		for (let i = start; i < Math.min(end, q.letters); i++) {
			const mark = q.mark.get(i);
			const digit = q.digit.get(i);
			if (digit !== undefined && i !== end - 1) return false;
			for (const t of [mark, digit]) {
				if (t === undefined) continue;
				if (given !== 0 && given !== t) return false;
				given = t;
			}
			if (q.cut.has(i) && i !== end - 1 && i !== q.letters - 1) return false;
		}
		if (given !== 0 && (end > q.letters || given !== s.tone)) return false;
		start = end;
	}
	return true;
}
