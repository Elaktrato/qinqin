// The 2-set (두벌식) Korean input of the on-screen keyboard (Korean plan K11, docs/contracts/languages/hangul-input.json):
// each key is one jamo, and the keyboard joins them into syllable blocks as a Korean input method does. Only the
// block being written (the last one, while the keys follow each other at the caret) changes: a consonant after a
// vowel becomes its final (하 + ㄴ = 한), a vowel after a final takes it over into a new block (한 + ㅏ = 하나), two
// finals that make a cluster join (갈 + ㄱ = 갉, and the cluster splits before a vowel: 갉 + ㅏ = 갈가), and so do two
// vowels that make a compound one (고 + ㅏ = 과). Backspace takes the last jamo off the block being written (한 → 하 →
// ㅎ); once it is empty, the writing has ended. Pure: the caller keeps which block is being written.

import { composeSyllable, decomposeSyllable } from './hangul';

const CONSONANTS = new Set([...'ㄱㄲㄴㄷㄸㄹㅁㅂㅃㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ']);
const VOWELS = new Set([...'ㅏㅐㅑㅒㅓㅔㅕㅖㅗㅘㅙㅚㅛㅜㅝㅞㅟㅠㅡㅢㅣ']);
/** The consonants that cannot close a syllable. */
const NO_FINAL = new Set([...'ㄸㅃㅉ']);

/** Two vowels typed one after the other that make a compound vowel. */
const VOWEL_PAIRS: Readonly<Record<string, string>> = {
	ㅗㅏ: 'ㅘ',
	ㅗㅐ: 'ㅙ',
	ㅗㅣ: 'ㅚ',
	ㅜㅓ: 'ㅝ',
	ㅜㅔ: 'ㅞ',
	ㅜㅣ: 'ㅟ',
	ㅡㅣ: 'ㅢ'
};
/** Two consonants typed one after the other that make a final cluster. */
const FINAL_PAIRS: Readonly<Record<string, string>> = {
	ㄱㅅ: 'ㄳ',
	ㄴㅈ: 'ㄵ',
	ㄴㅎ: 'ㄶ',
	ㄹㄱ: 'ㄺ',
	ㄹㅁ: 'ㄻ',
	ㄹㅂ: 'ㄼ',
	ㄹㅅ: 'ㄽ',
	ㄹㅌ: 'ㄾ',
	ㄹㅍ: 'ㄿ',
	ㄹㅎ: 'ㅀ',
	ㅂㅅ: 'ㅄ'
};
const split = (pairs: Readonly<Record<string, string>>): Record<string, [string, string]> =>
	Object.fromEntries(Object.entries(pairs).map(([parts, joined]) => [joined, [...parts] as [string, string]]));
const VOWEL_PARTS = split(VOWEL_PAIRS);
const FINAL_PARTS = split(FINAL_PAIRS);

/**
 * clusterKeys: the two consonants a final cluster is typed with (ㄳ → ㄱㅅ), or null for any other text. Typed apart
 * they stay apart (lone consonants are an initial-consonant search), so an answer that is a lone cluster accepts them.
 */
export function clusterKeys(text: string): string | null {
	return FINAL_PARTS[text]?.join('') ?? null;
}

/**
 * jamoKeys: text in compatibility jamo with every compound vowel and final cluster as the two keys that type it (ㅘ →
 * ㅗㅏ, ㄵ → ㄴㅈ), so letters typed one by one compare with a word's jamo (hangul.ts hangulJamo).
 */
export function jamoKeys(text: string): string {
	let out = '';
	for (const ch of text) out += (VOWEL_PARTS[ch] ?? FINAL_PARTS[ch])?.join('') ?? ch;
	return out;
}

/** isJamoKey: the key is a jamo the 2-set keyboard joins into blocks. */
export function isJamoKey(key: string): boolean {
	return CONSONANTS.has(key) || VOWELS.has(key);
}

/**
 * addJamo: the text that replaces the block being written (`last`, null when nothing is being written) once `key` is
 * pressed. Its last character is the block being written afterwards; any character before it is finished.
 */
export function addJamo(last: string | null, key: string): string {
	if (last === null || last === '') return key;
	const isVowel = VOWELS.has(key);
	const p = decomposeSyllable(last);
	if (p === null) {
		// A lone jamo: a consonant takes a vowel (ㅎ + ㅏ = 하) and two vowels may join. Two lone consonants stay apart,
		// also when they could make a final cluster: a cluster is only ever a final, and lone consonants are an
		// initial-consonant search (ㅂㅅ finds 버스, ㄱㅅ 가수; ㅄ would find nothing).
		if (CONSONANTS.has(last) && isVowel) return composeSyllable(last, key) ?? last + key;
		if (VOWELS.has(last) && isVowel) return VOWEL_PAIRS[last + key] ?? last + key;
		if (FINAL_PARTS[last] !== undefined && isVowel) {
			const [first, second] = FINAL_PARTS[last];
			return first + (composeSyllable(second, key) ?? second + key);
		}
		return last + key;
	}
	if (p.final === '') {
		if (isVowel) {
			const joined = VOWEL_PAIRS[p.medial + key];
			return joined === undefined ? last + key : (composeSyllable(p.initial, joined) ?? last + key);
		}
		if (NO_FINAL.has(key)) return last + key;
		return composeSyllable(p.initial, p.medial, key) ?? last + key;
	}
	if (isVowel) {
		// The final moves on to start the next block; of a cluster, only its second consonant moves.
		const parts = FINAL_PARTS[p.final];
		const stays = parts === undefined ? '' : parts[0];
		const moves = parts === undefined ? p.final : parts[1];
		const kept = composeSyllable(p.initial, p.medial, stays) ?? last;
		return kept + (composeSyllable(moves, key) ?? moves + key);
	}
	const cluster = FINAL_PAIRS[p.final + key];
	if (cluster !== undefined) return composeSyllable(p.initial, p.medial, cluster) ?? last + key;
	return last + key;
}

/** backJamo: the block being written with its last jamo taken off; '' when nothing is left of it. */
export function backJamo(last: string): string {
	const p = decomposeSyllable(last);
	if (p === null) {
		const parts = VOWEL_PARTS[last] ?? FINAL_PARTS[last];
		return parts === undefined ? '' : parts[0];
	}
	if (p.final !== '') {
		const parts = FINAL_PARTS[p.final];
		return composeSyllable(p.initial, p.medial, parts === undefined ? '' : parts[0]) ?? '';
	}
	const parts = VOWEL_PARTS[p.medial];
	return parts === undefined ? p.initial : (composeSyllable(p.initial, parts[0]) ?? p.initial);
}

/**
 * typeJamo runs a whole key sequence (a jamo, ' ' or '⌫' for Backspace) from an empty field, as the keyboard does when
 * the keys follow each other at the caret: the contract fixture's cases.
 */
export function typeJamo(keys: readonly string[]): string {
	let done = '';
	let writing: string | null = null;
	for (const key of keys) {
		if (key === '⌫') {
			if (writing !== null) {
				const left = backJamo(writing);
				writing = left === '' ? null : left;
			} else done = [...done].slice(0, -1).join('');
		} else if (isJamoKey(key)) {
			const out: string = addJamo(writing, key);
			const chars = [...out];
			done += chars.slice(0, -1).join('');
			writing = chars.at(-1) ?? null;
		} else {
			done += (writing ?? '') + key;
			writing = null;
		}
	}
	return done + (writing ?? '');
}
