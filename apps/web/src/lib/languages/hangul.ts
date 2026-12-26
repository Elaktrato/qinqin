// Hangul (Korean plan K1, docs/contracts/languages/hangul.json): syllable blocks taken apart into their letters (jamo)
// and put together again, the final consonant (batchim) of a word, the initial consonants (초성) a Korean dictionary is
// searched by, and the Revised Romanization of Korean (Ministry of Culture and Tourism notice 2000-8) of a Hangul
// spelling, which search reads (saram finds 사람) and nothing shows outside the Scripts trainer (owner answer Q3 b).
// The Go side is server/internal/lang/hangul.go; both read the fixture.

const BASE = 0xac00; // 가
const LAST = 0xd7a3; // 힣
const MEDIALS = 21;
const FINALS = 28;
/** The syllables that share one initial consonant: consecutive, so an initial is a range of code points. */
const PER_INITIAL = MEDIALS * FINALS;

/** The compatibility jamo of the initials, medials and finals, in the order of the syllable formula. */
const INITIALS = [...'ㄱㄲㄴㄷㄸㄹㅁㅂㅃㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ'];
const MEDIAL_JAMO = [...'ㅏㅐㅑㅒㅓㅔㅕㅖㅗㅘㅙㅚㅛㅜㅝㅞㅟㅠㅡㅢㅣ'];
/** FINAL_JAMO[0] is no final. */
const FINAL_JAMO = ['', ...'ㄱㄲㄳㄴㄵㄶㄷㄹㄺㄻㄼㄽㄾㄿㅀㅁㅂㅄㅅㅆㅇㅈㅊㅋㅌㅍㅎ'];

/** isHangulSyllable: the character is a precomposed syllable block (가–힣). */
export function isHangulSyllable(ch: string): boolean {
	const c = ch.codePointAt(0) ?? 0;
	return ch.length === 1 && c >= BASE && c <= LAST;
}

/** A syllable block's letters as compatibility jamo (final '' when it has none). */
export interface SyllableParts {
	initial: string;
	medial: string;
	final: string;
}

/** decomposeSyllable: the initial, medial and final of a syllable block; null for any other character. */
export function decomposeSyllable(ch: string): SyllableParts | null {
	if (!isHangulSyllable(ch)) return null;
	const i = ch.codePointAt(0)! - BASE;
	return {
		initial: INITIALS[Math.floor(i / PER_INITIAL)],
		medial: MEDIAL_JAMO[Math.floor((i % PER_INITIAL) / FINALS)],
		final: FINAL_JAMO[i % FINALS]
	};
}

/** composeSyllable: the syllable block of an initial, a medial and a final ('' for none); null when one cannot stand there. */
export function composeSyllable(initial: string, medial: string, final = ''): string | null {
	const l = INITIALS.indexOf(initial);
	const v = MEDIAL_JAMO.indexOf(medial);
	const t = FINAL_JAMO.indexOf(final);
	if (l < 0 || v < 0 || t < 0) return null;
	return String.fromCodePoint(BASE + (l * MEDIALS + v) * FINALS + t);
}

/** normalizeHangul: NFC, so Hangul typed or copied as conjoining jamo becomes the syllable blocks dictionaries store. */
export function normalizeHangul(s: string): string {
	return s.normalize('NFC');
}

/** hangulJamo: every syllable block written as its compatibility jamo (한국 is ㅎㅏㄴㄱㅜㄱ); other characters stay. */
export function hangulJamo(s: string): string {
	let out = '';
	for (const ch of normalizeHangul(s)) {
		const p = decomposeSyllable(ch);
		out += p === null ? ch : p.initial + p.medial + p.final;
	}
	return out;
}

/** hasBatchim: the last syllable block of the word ends in a final consonant (책, not 나무): 이/가, 을/를, 은/는. */
export function hasBatchim(word: string): boolean {
	const last = [...normalizeHangul(word).trim()].at(-1) ?? '';
	const p = decomposeSyllable(last);
	return p !== null && p.final !== '';
}

/** hangulInitials: the initial consonant of every syllable block (사랑 is ㅅㄹ), other characters left out. */
export function hangulInitials(s: string): string {
	let out = '';
	for (const ch of normalizeHangul(s)) out += decomposeSyllable(ch)?.initial ?? '';
	return out;
}

const RR_INITIALS = [
	'g',
	'kk',
	'n',
	'd',
	'tt',
	'r',
	'm',
	'b',
	'pp',
	's',
	'ss',
	'',
	'j',
	'jj',
	'ch',
	'k',
	't',
	'p',
	'h'
];
const RR_MEDIALS = [
	'a',
	'ae',
	'ya',
	'yae',
	'eo',
	'e',
	'yeo',
	'ye',
	'o',
	'wa',
	'wae',
	'oe',
	'yo',
	'u',
	'wo',
	'we',
	'wi',
	'yu',
	'eu',
	'ui',
	'i'
];

// The seven sounds a final is read as (and none), and each final's sound (index into FINAL_JAMO).
const [F_NONE, F_K, F_N, F_T, F_L, F_M, F_P, F_NG] = [0, 1, 2, 3, 4, 5, 6, 7];
const FINAL_SOUND_RR = ['', 'k', 'n', 't', 'l', 'm', 'p', 'ng'];
const FINAL_SOUND = [
	F_NONE,
	F_K,
	F_K,
	F_K,
	F_N,
	F_N,
	F_N,
	F_T,
	F_L,
	F_K,
	F_M,
	F_L,
	F_L,
	F_L,
	F_P,
	F_L,
	F_M,
	F_P,
	F_P,
	F_T,
	F_T,
	F_NG,
	F_T,
	F_T,
	F_K,
	F_T,
	F_P,
	F_T
];

// Initial and final indexes the rules name.
const [I_G, I_N, I_D, I_R, I_M, I_S, I_O, I_J, I_H] = [0, 2, 3, 5, 6, 9, 11, 12, 18];
const [T_NH, T_D, T_LT, T_LH, T_J, T_T, T_H] = [6, 7, 13, 15, 22, 25, 27];
const I_VOWEL = 20; // ㅣ

/**
 * What a final becomes before a syllable that begins with the silent ㅇ: the consonant moves over (음악 eumak; a double
 * final leaves its first letter and moves the second: 앉아 anja; ㅎ falls silent: 좋아 joa). [remainder, moved initial].
 */
const LIAISON: readonly (readonly [string, string])[] = [
	['', ''],
	['', 'g'],
	['', 'kk'],
	['k', 's'],
	['', 'n'],
	['n', 'j'],
	['', 'n'],
	['', 'd'],
	['', 'r'],
	['l', 'g'],
	['l', 'm'],
	['l', 'b'],
	['l', 's'],
	['l', 't'],
	['l', 'p'],
	['', 'r'],
	['', 'm'],
	['', 'b'],
	['p', 's'],
	['', 's'],
	['', 'ss'],
	['ng', ''],
	['', 'j'],
	['', 'ch'],
	['', 'k'],
	['', 't'],
	['', 'p'],
	['', '']
];

interface Syl {
	l: number;
	v: number;
	t: number;
}

/** joinFinal: final t read before the syllable n: what the final is written as and, when changed, n's initial. */
function joinFinal(t: number, n: Syl): [string, string | null] {
	const sound = FINAL_SOUND[t];
	if (n.l === I_O) {
		// Palatalisation: ㄷ or ㅌ before 이 is read ㅈ or ㅊ (해돋이 haedoji, 같이 gachi).
		if (n.v === I_VOWEL) {
			if (t === T_D) return ['', 'j'];
			if (t === T_T) return ['', 'ch'];
			if (t === T_LT) return ['l', 'ch'];
		}
		return [LIAISON[t][0], LIAISON[t][1]];
	}
	if (n.l === I_H) {
		if (t === T_H) return ['', 'h'];
		if (t === T_NH) return ['n', 'h'];
		if (t === T_LH) return ['l', 'h'];
		if (t === T_J) return ['', 'ch']; // 맞히다 machida
		if (t === T_D && n.v === I_VOWEL) return ['', 'ch']; // 굳히다 guchida
	}
	// A final ㅎ (alone, or after ㄴ or ㄹ) aspirates a following ㄱ, ㄷ or ㅈ (좋고 joko, 놓다 nota, 낳지 nachi) and falls
	// silent before ㄴ and ㅅ (놓는 nonneun, 싫네 sille).
	if (t === T_H || t === T_NH || t === T_LH) {
		const rest = t === T_NH ? 'n' : t === T_LH ? 'l' : '';
		if (n.l === I_G) return [rest, 'k'];
		if (n.l === I_D) return [rest, 't'];
		if (n.l === I_J) return [rest, 'ch'];
		if (n.l === I_N) return t === T_LH ? ['l', 'l'] : ['n', null];
		if (n.l === I_S) return [rest, null];
		return [t === T_H ? 't' : rest, null];
	}
	if (n.l === I_N || n.l === I_M) {
		// Nasalisation: k, t, p before ㄴ or ㅁ are read ng, n, m (한국말 hangungmal, 십만 simman).
		if (sound === F_K) return ['ng', null];
		if (sound === F_T) return ['n', null];
		if (sound === F_P) return ['m', null];
		if (sound === F_L && n.l === I_N) return ['l', 'l']; // 설날 seollal, 별내 byeollae
	}
	if (n.l === I_R) {
		if (sound === F_N || sound === F_L) return ['l', 'l']; // 신라 silla, 울릉 ulleung
		if (sound === F_M || sound === F_NG) return [FINAL_SOUND_RR[sound], 'n']; // 종로 jongno
		if (sound === F_K) return ['ng', 'n']; // 백리 baengni
		if (sound === F_P) return ['m', 'n']; // 왕십리 wangsimni
		if (sound === F_T) return ['n', 'n'];
	}
	// ㄱ, ㅂ before ㅎ stay apart in a noun (묵호 mukho, 집현전 jiphyeonjeon).
	return [FINAL_SOUND_RR[sound], null];
}

function romanizeWord(word: readonly number[]): string {
	const syl: Syl[] = word.map((c) => {
		const n = c - BASE;
		return { l: Math.floor(n / PER_INITIAL), v: Math.floor((n % PER_INITIAL) / FINALS), t: n % FINALS };
	});
	const initial = syl.map((s) => RR_INITIALS[s.l]);
	let out = '';
	syl.forEach((s, k) => {
		out += initial[k] + RR_MEDIALS[s.v];
		if (s.t === 0) return;
		if (k + 1 === syl.length) {
			out += FINAL_SOUND_RR[FINAL_SOUND[s.t]];
			return;
		}
		const [fin, next] = joinFinal(s.t, syl[k + 1]);
		out += fin;
		if (next !== null) initial[k + 1] = next;
	});
	return out;
}

/**
 * romanizeHangul: the Revised Romanization of a Hangul spelling, lower case: each word (a run of syllable blocks) as
 * it is pronounced across its syllables, the assimilations written (신라 silla, 종로 jongno, 같이 gachi, 좋고 joko), the
 * tensing not (울산 ulsan); ㄱ, ㄷ, ㅂ before ㅎ stay apart (묵호 mukho), the rule for nouns. What the spelling does not
 * show is not guessed (학여울 Hangnyeoul, 신문로 Sinmunno). Other characters are kept.
 */
export function romanizeHangul(s: string): string {
	const cps = [...normalizeHangul(s)].map((ch) => ch.codePointAt(0)!);
	let out = '';
	for (let i = 0; i < cps.length;) {
		if (cps[i] < BASE || cps[i] > LAST) {
			out += String.fromCodePoint(cps[i]);
			i++;
			continue;
		}
		let j = i;
		while (j < cps.length && cps[j] >= BASE && cps[j] <= LAST) j++;
		out += romanizeWord(cps.slice(i, j));
		i = j;
	}
	return out;
}

const asciiKey = (s: string) => s.replace(/[^a-z0-9]/gu, '');

/** hangulSearchKey: a Korean form's search key, its romanization with only a-z and 0-9 (사람 saram); '' without Hangul. */
export function hangulSearchKey(text: string): string {
	const t = normalizeHangul(text);
	if (![...t].some(isHangulSyllable)) return '';
	return asciiKey(romanizeHangul(t.toLowerCase()));
}

/**
 * hangulQueryKey: a query typed in Latin letters as a search key (saram, "gongbu hada"): letters and digits in lower
 * case, spaces, hyphens and apostrophes dropped; '' for any other character or fewer than two letters.
 */
export function hangulQueryKey(query: string): string {
	if (!/^[A-Za-z0-9 '’-]*$/u.test(query)) return '';
	const key = asciiKey(query.toLowerCase());
	return key.length < 2 ? '' : key;
}

/** The syllable blocks one character of an initial-consonant query stands for, from and to inclusive (code points). */
export interface InitialRange {
	from: number;
	to: number;
}

/** The longest initial-consonant query (the server reads one condition per character, a cluster two); longer is none. */
export const MAX_INITIAL_QUERY = 32;

/** The final clusters and the two consonants each is written with. */
const CLUSTER_INITIALS: Readonly<Record<string, string>> = {
	ㄳ: 'ㄱㅅ',
	ㄵ: 'ㄴㅈ',
	ㄶ: 'ㄴㅎ',
	ㄺ: 'ㄹㄱ',
	ㄻ: 'ㄹㅁ',
	ㄼ: 'ㄹㅂ',
	ㄽ: 'ㄹㅅ',
	ㄾ: 'ㄹㅌ',
	ㄿ: 'ㄹㅍ',
	ㅀ: 'ㄹㅎ',
	ㅄ: 'ㅂㅅ'
};

/**
 * hangulInitialQuery: a query of initial consonants (ㅅㄹ finds 사랑), also mixed with syllable blocks as an IME leaves a
 * word being typed (사ㄹ); one range per initial. A final cluster stands for its two consonants (ㅄ is ㅂㅅ and finds
 * 버스: a desktop IME joins two lone consonants into one). Null unless every character is a syllable block, one of the
 * 19 initial consonants or a cluster, at least one is a consonant, and there are at most MAX_INITIAL_QUERY ranges.
 */
export function hangulInitialQuery(query: string): InitialRange[] | null {
	const out: InitialRange[] = [];
	let consonant = false;
	const chars = [...normalizeHangul(query.trim())];
	if (chars.length > MAX_INITIAL_QUERY) return null;
	for (const ch of chars) {
		if (isHangulSyllable(ch)) {
			const c = ch.codePointAt(0)!;
			out.push({ from: c, to: c });
			continue;
		}
		for (const part of CLUSTER_INITIALS[ch] ?? ch) {
			const l = INITIALS.indexOf(part);
			if (l < 0) return null;
			const from = BASE + l * PER_INITIAL;
			out.push({ from, to: from + PER_INITIAL - 1 });
		}
		consonant = true;
	}
	return consonant && out.length <= MAX_INITIAL_QUERY ? out : null;
}

/** matchesInitialQuery: the form begins with the syllables q stands for. */
export function matchesInitialQuery(q: readonly InitialRange[], form: string): boolean {
	const cps = [...normalizeHangul(form)].map((ch) => ch.codePointAt(0)!);
	if (q.length === 0 || cps.length < q.length) return false;
	return q.every((r, i) => cps[i] >= r.from && cps[i] <= r.to);
}
