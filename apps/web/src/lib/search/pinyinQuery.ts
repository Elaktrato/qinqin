// Reading a dictionary query as Hanyu Pinyin (#361, design §12): `guxiang` is a pinyin word (words only), `gu` or
// `gu3` a single syllable (grouped by tone, with a character strip). The toneless syllables are built from the
// initials, the finals each initial group takes and the zero-initial spellings (y, w), not listed by hand; a test
// checks them against the readings of the bundled Chinese test dictionary.

import type { Tone } from '#lib/exercises/tones.ts';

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

/**
 * tonesMatch: a reading (readingSyllables) has the query's syllables and the tones it gives; with prefix the reading
 * may go on, and the query's last syllable may be the start of the reading's when the query gives it no tone
 * (`zhong1g`… is cut short, `ma3` is not). The server's pinyin.TonesMatch, which search ranks by (the device's
 * search too, offline/search.ts).
 */
export function tonesMatch(
	query: readonly QuerySyllable[],
	reading: readonly QuerySyllable[],
	prefix: boolean
): boolean {
	if (reading.length < query.length || (!prefix && reading.length !== query.length)) return false;
	return query.every((q, i) => {
		const r = reading[i];
		const partial = prefix && i === query.length - 1 && q.tone === null && r.plain.startsWith(q.plain);
		return (q.plain === r.plain || partial) && (q.tone === null || q.tone === r.tone);
	});
}
