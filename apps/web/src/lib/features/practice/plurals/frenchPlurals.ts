// The French plural candidates of the plural drill (docs/contracts/drills/README.md, "Grammar drills"): the nouns whose
// plural is not just the word and -s, or whose ending makes a learner doubt it: -eau, -au and -eu (bateaux, tuyaux,
// cheveux; pneus, landaus), -ou (bijoux; trous), -al (chevaux; festivals), -ail (travaux; détails), the nouns that end in
// -s, -x or -z and do not change (le bras, les bras; la voix, les voix; le nez, les nez) and the irregular plurals (œil,
// yeux; ciel, cieux; monsieur, messieurs). Written for the project (CC BY-SA 4.0).

/** The plurals a learner may make, wrong ones first, then fillers that are offered only to reach three choices. */
export interface FrenchCandidates {
	errors: string[];
	fillers: string[];
}

/**
 * frPluralCandidates: the plurals a learner may make of a French noun, the right one among them where the rule of its
 * ending names it (the drill never offers the noun's own plurals as wrong ones); null for a noun whose plural is the
 * word and -s and whose ending invites no -x (chat, maison) and for a word that is not letters only.
 */
export function frPluralCandidates(word: string, plural: string): FrenchCandidates | null {
	const w = word.normalize('NFC');
	const l = w.toLowerCase();
	if (l.length < 2 || !/^\p{L}+$/u.test(l)) return null;
	const p = plural.normalize('NFC').toLowerCase();
	const cut = (n: number) => w.slice(0, -n);
	// A noun that ends in -s, -x or -z is its own plural; one whose listed plural differs is not asked.
	if (/[sxz]$/u.test(l)) {
		if (p !== l) return null;
		if (l.endsWith('s')) return { errors: [`${w}es`, `${cut(1)}x`], fillers: [] };
		return { errors: [`${w}s`, `${w}es`], fillers: [] };
	}
	if (/(?:eau|au|eu)$/u.test(l)) return { errors: [`${w}x`, `${w}s`], fillers: [w] };
	if (l.endsWith('ou')) return { errors: [`${w}s`, `${w}x`], fillers: [w] };
	// The -aus spelling fills in when the noun lists both plurals (travail: travaux, travails; idéal: idéaux, idéals).
	if (l.endsWith('ail')) return { errors: [`${cut(3)}aux`, `${w}s`], fillers: [w, `${cut(3)}aus`] };
	if (l.endsWith('al')) return { errors: [`${cut(2)}aux`, `${w}s`], fillers: [w, `${cut(2)}aus`] };
	// Any other noun whose plural is not the word and -s (œil, yeux; ciel, cieux; monsieur, messieurs).
	if (p === `${l}s`) return null;
	return { errors: [`${w}s`, `${w}x`], fillers: [w] };
}

/**
 * frInvariable: a French noun listed without a plural that ends in -s, -x or -z (le bras, la voix, le nez), its own
 * plural. A plural form listed as a noun (lunettes, ciseaux) is left out by the skip list.
 */
export function frInvariable(word: string): boolean {
	const l = word.normalize('NFC').toLowerCase();
	return l.length > 2 && /^\p{L}+$/u.test(l) && /[sxz]$/u.test(l);
}
