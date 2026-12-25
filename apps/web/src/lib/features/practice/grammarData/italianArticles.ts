// The Italian articles of a noun (Italian plan I6; docs/contracts/drills/README.md, "Grammar drills"): Italian picks
// the article by the sound the noun begins with, so the gender and plural drills ask il or la, lo or la, and for a noun
// that begins with a vowel (l'amico, l'amica) the indefinite un or un', where the definite article is the same for both
// genders. Written for the project (CC BY-SA 4.0).

import type { RomanceGender } from './romance';

/**
 * A masculine noun takes lo, gli and uno before s and a consonant (lo studente), z (lo zio), gn (lo gnomo), ps and pn
 * (lo psicologo, lo pneumatico), x and y (lo xilofono, lo yogurt) and i before a vowel (lo iato).
 */
const LO = /^(?:s[^aeiouàèéìíòóùú]|z|gn|ps|pn|x|y|i[aeiouàèéìíòóùú])/u;
/** A noun that begins with a vowel or a silent h before one (l'amico, l'hotel) elides lo and la. */
const VOWEL = /^h?[aeiouàèéìíòóùú]/u;

function onset(word: string): 'vowel' | 'lo' | 'other' {
	const w = word.normalize('NFC').toLowerCase();
	if (VOWEL.test(w) && !/^i[aeiouàèéìíòóùú]/u.test(w)) return 'vowel';
	return LO.test(w) ? 'lo' : 'other';
}

/**
 * italianArticleUnsure: a noun whose article the first-sound rule does not settle (teachers' round 1): loanwords
 * that begin with h, w, y, k, j or x (l'hotel or lo hotel, il or lo whisky) and nouns that begin with ps, pn or gn,
 * which speech often gives il (il pneumatico); and a word with a character other than letters, spaces and hyphens,
 * or with two capitals, an abbreviation or initialism read by its letter names or in full (l'SMS, not lo SMS). The
 * drills leave them out.
 */
export function italianArticleUnsure(word: string): boolean {
	const w = word.normalize('NFC');
	if (/[^\p{L}\s-]/u.test(w) || /\p{Lu}.*\p{Lu}/u.test(w)) return true;
	// A phrase that begins with an article (la notte dei tempi, una tantum) would get a second one.
	if (/^(?:il|lo|la|i|gli|le|un|uno|una)[\s-]/iu.test(w)) return true;
	return /^(?:[hwykjx]|ps|pn|gn)/u.test(w.toLowerCase());
}

/** italianDefinite: the definite article of a noun of this gender (il, lo, l', la; i, gli, le). */
export function italianDefinite(word: string, gender: RomanceGender, plural = false): string {
	const sound = onset(word);
	if (gender === 'f') return plural ? 'le' : sound === 'vowel' ? "l'" : 'la';
	if (plural) return sound === 'other' ? 'i' : 'gli';
	return sound === 'vowel' ? "l'" : sound === 'lo' ? 'lo' : 'il';
}

/** italianIndefinite: the indefinite article of a noun of this gender (un, uno; una, un'). */
export function italianIndefinite(word: string, gender: RomanceGender): string {
	const sound = onset(word);
	if (gender === 'f') return sound === 'vowel' ? "un'" : 'una';
	return sound === 'lo' ? 'uno' : 'un';
}

/**
 * italianGenderArticles: the two articles the gender drill offers for a noun, one per gender, that tell the genders
 * apart: the definite ones (il, la; lo, la), or the indefinite ones where both definite ones are l' (un, un').
 */
export function italianGenderArticles(word: string): Record<RomanceGender, string> {
	const m = italianDefinite(word, 'm');
	const f = italianDefinite(word, 'f');
	if (m !== f) return { m, f };
	return { m: italianIndefinite(word, 'm'), f: italianIndefinite(word, 'f') };
}

/** withArticle: an article before a word, joined without a space after an elided one (l'amico, un'amica, o cão). */
export function withArticle(article: string, word: string): string {
	if (article === '') return word;
	return /['’]$/u.test(article) ? `${article}${word}` : `${article} ${word}`;
}
