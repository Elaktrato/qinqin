// The grammar of a Russian dictionary entry (docs/contracts/inflection/grammar.json): the entry attr `grammar`, a JSON
// object server/tools/russianpacks writes (part of speech, gender, animacy, indeclinable, singular or plural only,
// aspect and partners). Whatever does not parse is no grammar; an unknown value reads null, so a newer pack never breaks
// an older app.

export const POS = ['noun', 'verb', 'adjective', 'other'] as const;
export type WordPos = (typeof POS)[number];
export const GENDERS = ['m', 'f', 'n', 'common'] as const;
export type WordGender = (typeof GENDERS)[number];
export const NUMBER_ONLY = ['singular-only', 'plural-only'] as const;
export type NumberOnly = (typeof NUMBER_ONLY)[number];
export const ASPECTS = ['imperfective', 'perfective', 'biaspectual'] as const;
export type Aspect = (typeof ASPECTS)[number];

export interface WordGrammar {
	pos: WordPos | null;
	gender: WordGender | null;
	animate: boolean | null;
	indeclinable: boolean;
	number: NumberOnly | null;
	aspect: Aspect | null;
	/** A verb's aspect partners, stressed. */
	aspectPartners: string[];
	/** A noun's partner of the other gender (учитель, учительница), stressed. */
	genderPartners: string[];
}

function oneOf<T extends string>(v: unknown, allowed: readonly T[]): T | null {
	return typeof v === 'string' && (allowed as readonly string[]).includes(v) ? (v as T) : null;
}

function strings(v: unknown): string[] {
	return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string' && x.trim() !== '') : [];
}

/** wordGrammarOf: the grammar an entry's attrs hold; null without one. */
export function wordGrammarOf(attrs: Readonly<Record<string, string>> | undefined): WordGrammar | null {
	const raw = attrs?.grammar;
	if (!raw) return null;
	let o: unknown;
	try {
		o = JSON.parse(raw);
	} catch {
		return null;
	}
	if (typeof o !== 'object' || o === null || Array.isArray(o)) return null;
	const g = o as Record<string, unknown>;
	return {
		pos: oneOf(g.pos, POS),
		gender: oneOf(g.gender, GENDERS),
		animate: typeof g.animate === 'boolean' ? g.animate : null,
		indeclinable: g.indeclinable === true,
		number: oneOf(g.number, NUMBER_ONLY),
		aspect: oneOf(g.aspect, ASPECTS),
		aspectPartners: strings(g.aspectPartners),
		genderPartners: strings(g.genderPartners)
	};
}
