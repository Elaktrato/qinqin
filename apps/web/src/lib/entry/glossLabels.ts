// The labels of a gloss (#789, docs/contracts/senses "Marks"; the server's lexicon/labels.go): the parenthesised notes
// at its start or at its end ("(vulgar, slang) to come", "to fuck (vulgar)", "(Brasilien, abwertend) Prostituierte"),
// read in English and German, the languages of the packs' meanings. A note in the middle ("Hintern, (derb) Arsch")
// describes the word after it, not the headword, and is no label. The word lists are the fixture's labelWords.

/** A rude mark, strongest first: a slur, vulgar, derogatory. */
export type RudeMark = 'slur' | 'vulg' | 'derog';

/** Label words: a word of a note that starts with one, ignoring case, names the label ("(ethnic slur)"; not "(inoffensive)"). */
export const SLUR_LABEL_WORDS = [
	'slur',
	'ethnophaulism',
	'homophob',
	'racist',
	'diskriminierend',
	'rassistisch'
] as const;
export const VULGAR_LABEL_WORDS = ['vulgar', 'expletive', 'obscen', 'vulgär', 'obszön', 'ordinär'] as const;
export const DEROGATORY_LABEL_WORDS = [
	'derog',
	'pejorativ',
	'offensive',
	'disparag',
	'contemptu',
	'insult',
	'abwertend',
	'beleidigend',
	'abschätzig',
	'verächtlich',
	'schimpfwort'
] as const;
/** Words that start like a label word and are none: the Latin of a species name ("chard (Beta vulgaris)"). */
export const NOT_LABEL_WORDS = ['vulgaris', 'vulgare'] as const;
/** Before a vulgar or derogatory label word in its item of a note: no rude label ("(sometimes derog.)"); a slur stays. */
export const QUALIFIER_WORDS = [
	'sometimes',
	'often',
	'can',
	'originally',
	'formerly',
	'occasionally',
	'manchmal',
	'oft',
	'teilweise',
	'ursprünglich',
	'mitunter'
] as const;
/** Before any label word in its item: no label ("(not derogatory)", "(non-offensive)", "(nicht abwertend)"). */
export const NEGATION_WORDS = ['not', 'non', 'nicht', 'kein', 'keine'] as const;
/** In a note, or starting the gloss's text ("diminutive of дом"): its derogatory labels are none (домишко, livreco). */
export const DIMINUTIVE_WORDS = [
	'diminutive',
	'augmentative',
	'diminutiv',
	'augmentativ',
	'verkleinerungsform',
	'vergrößerungsform'
] as const;
/** In a note: the explicit words stay off ("(euphemistic)"). */
export const EUPHEMISM_WORDS = ['euphemis', 'verhüllend'] as const;

const RANK: Record<RudeMark, number> = { slur: 3, vulg: 2, derog: 1 };

/** strongerRude: the stronger of two rude marks, null for none. */
export function strongerRude(a: RudeMark | null, b: RudeMark | null): RudeMark | null {
	if (b === null) return a;
	if (a === null) return b;
	return RANK[b] > RANK[a] ? b : a;
}

const NOTE = /\(([^()]*)\)/g;

/** wordsOf: the words of a text (runs of letters and marks), lower case. */
function wordsOf(text: string): string[] {
	return text
		.toLowerCase()
		.split(/[^\p{L}\p{M}]+/u)
		.filter((w) => w !== '');
}

function startsWithAny(word: string, stems: readonly string[]): boolean {
	return stems.some((s) => word.startsWith(s));
}

function anyWord(words: readonly string[], list: readonly string[]): boolean {
	return words.some((w) => list.includes(w));
}

/** labelNotes: the notes of a gloss at its start and at its end (white space only before, or only after, each run). */
function labelNotes(gloss: string): string[] {
	const found = [...gloss.matchAll(NOTE)].map((m) => ({ start: m.index, end: m.index + m[0].length, text: m[1] }));
	const label = found.map(() => false);
	let at = 0;
	for (let i = 0; i < found.length; i++) {
		if (gloss.slice(at, found[i].start).trim() !== '') break;
		label[i] = true;
		at = found[i].end;
	}
	at = gloss.length;
	for (let i = found.length - 1; i >= 0; i--) {
		if (gloss.slice(found[i].end, at).trim() !== '') break;
		label[i] = true;
		at = found[i].start;
	}
	return found.filter((_, i) => label[i]).map((f) => f.text);
}

/** What the label notes of a gloss say: the strongest rude label, whether a label word was named, a euphemism. */
export interface GlossLabels {
	mark: RudeMark | null;
	named: boolean;
	euphemism: boolean;
}

/** noteLabels: the labels of a gloss's label notes (the server's noteLabels). */
export function noteLabels(gloss: string): GlossLabels {
	const out: GlossLabels = { mark: null, named: false, euphemism: false };
	const first = wordsOf(gloss.replace(NOTE, '').trim())[0];
	const formOf = first !== undefined && startsWithAny(first, DIMINUTIVE_WORDS);
	for (const note of labelNotes(gloss)) {
		const all = wordsOf(note);
		const diminutive = formOf || all.some((w) => startsWithAny(w, DIMINUTIVE_WORDS));
		if (all.some((w) => startsWithAny(w, EUPHEMISM_WORDS))) out.euphemism = true;
		for (const item of note.split(/[,;]/u)) {
			const words = wordsOf(item);
			words.forEach((w, i) => {
				if ((NOT_LABEL_WORDS as readonly string[]).includes(w)) return;
				const mark: RudeMark | null = startsWithAny(w, SLUR_LABEL_WORDS)
					? 'slur'
					: startsWithAny(w, VULGAR_LABEL_WORDS)
						? 'vulg'
						: startsWithAny(w, DEROGATORY_LABEL_WORDS)
							? 'derog'
							: null;
				if (mark === null) return;
				out.named = true;
				const before = words.slice(0, i);
				if (anyWord(before, NEGATION_WORDS)) return;
				if (mark !== 'slur' && anyWord(before, QUALIFIER_WORDS)) return;
				if (mark === 'derog' && diminutive) return;
				out.mark = strongerRude(out.mark, mark);
			});
		}
	}
	return out;
}
