// The French articles of a noun (docs/contracts/drills/README.md, "Grammar drills"): le and la are elided to l' before
// a vowel or a mute h (l'arbre, l'eau, l'hôtel), which hides the gender, so the gender drill asks un or une there; an
// aspirated h keeps le and la (le hibou, la hache). The dictionary does not mark an aspirated h (its IPA has no sign of
// it), so the drills ask every noun that begins with h by un or une, and the Starter front reads the short list below.
// Written for the project (CC BY-SA 4.0).

import type { RomanceGender } from './romance';

/**
 * The common words whose h is aspirated (h aspiré): le hibou, la hache, je hais, without elision or liaison. A word
 * that begins with h and is not here is read as having a mute h (l'homme, l'heure, l'hôtel, j'habite).
 */
const H_ASPIRE: ReadonlySet<string> = new Set([
	// nouns
	'hache',
	'hachis',
	'haie',
	'haillon',
	'haine',
	'hall',
	'halte',
	'hamac',
	'hamburger',
	'hameau',
	'hamster',
	'hanche',
	'handball',
	'handicap',
	'handicapé',
	'hangar',
	'hanneton',
	'haras',
	'harcèlement',
	'hareng',
	'hargne',
	'haricot',
	'harnais',
	'harpe',
	'hasard',
	'hâte',
	'hausse',
	'haut',
	'hauteur',
	'hérisson',
	'hernie',
	'héron',
	'héros',
	'hêtre',
	'hibou',
	'hiérarchie',
	'hobby',
	'hochet',
	'hockey',
	'hold-up',
	'hollandais',
	'homard',
	'hongrois',
	'honte',
	'hoquet',
	'horde',
	'hors',
	'hors-d’œuvre',
	"hors-d'œuvre",
	'hot-dog',
	'hotte',
	'houblon',
	'houle',
	'hourra',
	'housse',
	'houx',
	'hublot',
	'huit',
	'huitième',
	'hurlement',
	'hutte',
	// verbs
	'hacher',
	'haïr',
	'haleter',
	'handicaper',
	'hanter',
	'happer',
	'harceler',
	'hasarder',
	'hâter',
	'hausser',
	'hennir',
	'hérisser',
	'heurter',
	'hisser',
	'hocher',
	'huer',
	'hurler',
	// adjectives
	'hagard',
	'haineux',
	'hardi',
	'hautain',
	'hideux',
	'honteux'
]);

/** Words that begin with a vowel and still take le or la (le onze, le oui, le ouistiti, le yaourt by its y). */
const NO_ELISION: ReadonlySet<string> = new Set(['onze', 'onzième', 'oui', 'ouistiti', 'ouate']);

const VOWEL = /^[aàâäeéèêëiîïoôöuùûüœæ]/u;

/** The first word of a noun (hôtel de ville, grand-mère: hôtel, grand), lowercased. */
function firstWord(word: string): string {
	return word.normalize('NFC').toLowerCase().trim().split(/[\s-]/u)[0] ?? '';
}

/** frenchHAspire: whether a word begins with an aspirated h by the list (le hibou, la hache, je hais). */
export function frenchHAspire(word: string): boolean {
	const w = word.normalize('NFC').toLowerCase().trim();
	return H_ASPIRE.has(w) || H_ASPIRE.has(firstWord(w));
}

/**
 * frenchElides: whether le, la, je, de and que are elided before a word: a vowel (l'arbre, j'aime) or a mute h
 * (l'homme, j'habite), not an aspirated one (le hibou) nor y (le yaourt) nor the few words of NO_ELISION (le onze).
 */
export function frenchElides(word: string): boolean {
	const w = firstWord(word);
	if (w === '' || NO_ELISION.has(w)) return false;
	if (w.startsWith('h')) return !frenchHAspire(word);
	return VOWEL.test(w);
}

/** frenchStartsWithVowel: whether a word's first letter is a vowel (aime, été, œuvre), for the je/j' cue. */
export function frenchStartsWithVowel(word: string): boolean {
	return VOWEL.test(firstWord(word));
}

/**
 * frenchArticleUnsure: a noun whose article the drills do not ask: a word with a character other than letters, spaces,
 * hyphens and apostrophes (a number, an abbreviation with a full stop) or with two capitals (an initialism read by its
 * letters, SMS, or a proper name); and a phrase that begins with an article (la plupart) would get a second one.
 */
export function frenchArticleUnsure(word: string): boolean {
	const w = word.normalize('NFC');
	if (/[^\p{L}\s'’-]/u.test(w) || /\p{Lu}.*\p{Lu}/u.test(w)) return true;
	return /^(?:(?:le|la|les|un|une|des|du)[\s-]|l['’])/iu.test(w);
}

/** frenchDefinite: the definite article of a noun (le, la, l'; les in the plural), the h by the list. */
export function frenchDefinite(word: string, gender: RomanceGender, plural = false): string {
	if (plural) return 'les';
	if (frenchElides(word)) return "l'";
	return gender === 'f' ? 'la' : 'le';
}

/** frenchIndefinite: the indefinite article of a noun (un, une; des in the plural), which is never elided. */
export function frenchIndefinite(gender: RomanceGender, plural = false): string {
	if (plural) return 'des';
	return gender === 'f' ? 'une' : 'un';
}

/**
 * frenchDrillArticle: the article the plural drill shows: the definite one (le chat, les chats; l'arbre, les arbres),
 * or the indefinite one before an h (un hibou, des hiboux; un hôtel, des hôtels), whose aspiration the data does not
 * give.
 */
export function frenchDrillArticle(word: string, gender: RomanceGender, plural: boolean): string {
	if (firstWord(word).startsWith('h')) return frenchIndefinite(gender, plural);
	return frenchDefinite(word, gender, plural);
}

/**
 * frenchGenderArticles: the two articles the gender drill offers for a noun, one per gender, that tell the genders
 * apart: le and la, or un and une where both definite ones would be l' (arbre, eau) or the noun begins with an h.
 */
export function frenchGenderArticles(word: string): Record<RomanceGender, string> {
	if (frenchElides(word) || firstWord(word).startsWith('h')) return { m: 'un', f: 'une' };
	return { m: 'le', f: 'la' };
}
