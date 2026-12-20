// The inflection tables of an entry (docs/contracts/inflection/tables.json): a German or Russian noun's declension, a
// Russian adjective's (gender columns, short forms), a verb's conjugation and an adjective's comparison, each a JSON
// object in an entry attr (`declension`, `conjugation`, `comparison`) that server/tools/germanpacks and
// server/tools/russianpacks write. Whatever does not parse is no table; unknown members, cases, slots and non-string
// forms are skipped, so a newer pack never breaks an older app.

/** The declension rows: the German four cases, the Russian six, and a Russian adjective's short form. */
export const CASES = [
	'nominative',
	'genitive',
	'dative',
	'accusative',
	'instrumental',
	'prepositional',
	'short'
] as const;
export type Case = (typeof CASES)[number];
/** The declension columns: a noun's numbers; a Russian adjective's genders and the plural. */
export const NUMBERS = ['singular', 'masculine', 'feminine', 'neuter', 'plural'] as const;
export type GrammaticalNumber = (typeof NUMBERS)[number];
export const TENSES = ['present', 'future', 'past', 'perfect', 'subjunctive-ii'] as const;
export type Tense = (typeof TENSES)[number];
export const PERSONS = ['1s', '2s', '3s', '1p', '2p', '3p'] as const;
/** A tense's rows: the persons; the Russian past by gender and the plural. */
export const SLOTS = [...PERSONS, 'masculine', 'feminine', 'neuter', 'plural'] as const;
export type Person = (typeof SLOTS)[number];
const IMPERATIVE_PERSONS = ['2s', '2p'] as const;

export interface Declension {
	/** The columns with forms, in table order (named numbers for the German tables, which have only those). */
	numbers: GrammaticalNumber[];
	/** One row per case that has a form, in table order; `cells` follow `numbers` ([] where the column lacks it). */
	rows: { case: Case; cells: string[][] }[];
}

export interface PersonForms {
	/** The row's person, or for the Russian past its gender or the plural. */
	person: Person;
	forms: string[];
}

export interface Conjugation {
	tenses: { tense: Tense; rows: PersonForms[] }[];
	imperative: PersonForms[];
	participle: string[];
	auxiliary: string[];
}

export interface Comparison {
	comparative: string[];
	superlative: string[];
}

export interface Inflection {
	declension: Declension | null;
	conjugation: Conjugation | null;
	comparison: Comparison | null;
}

type Obj = Record<string, unknown>;

function isObj(v: unknown): v is Obj {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function parseObj(raw: string | undefined): Obj | null {
	if (!raw) return null;
	try {
		const v: unknown = JSON.parse(raw);
		return isObj(v) ? v : null;
	} catch {
		return null;
	}
}

/** The strings of a form list; null when it is not a list. */
function formList(v: unknown): string[] | null {
	if (!Array.isArray(v)) return null;
	return v.filter((x): x is string => typeof x === 'string' && x.trim() !== '');
}

/** The person rows of one tense (or the imperative), in table order; null when a present member is not a list. */
function personRows(v: unknown, persons: readonly Person[]): PersonForms[] | null {
	if (!isObj(v)) return null;
	const rows: PersonForms[] = [];
	for (const person of persons) {
		if (!(person in v)) continue;
		const forms = formList(v[person]);
		if (forms === null) return null;
		if (forms.length > 0) rows.push({ person, forms });
	}
	return rows;
}

export function parseDeclension(raw: string | undefined): Declension | null {
	const o = parseObj(raw);
	if (o === null) return null;
	const cols: { number: GrammaticalNumber; col: Obj }[] = [];
	for (const number of NUMBERS) {
		const col = o[number];
		if (col === undefined) continue;
		if (!isObj(col)) return null;
		cols.push({ number, col });
	}
	const rows: Declension['rows'] = [];
	for (const c of CASES) {
		const cells: string[][] = [];
		for (const { col } of cols) {
			const forms = c in col ? formList(col[c]) : [];
			if (forms === null) return null;
			cells.push(forms);
		}
		if (cells.some((f) => f.length > 0)) rows.push({ case: c, cells });
	}
	if (rows.length === 0) return null;
	return { numbers: cols.map((x) => x.number), rows };
}

export function parseConjugation(raw: string | undefined): Conjugation | null {
	const o = parseObj(raw);
	if (o === null) return null;
	const tenses: Conjugation['tenses'] = [];
	for (const tense of TENSES) {
		if (o[tense] === undefined) continue;
		const rows = personRows(o[tense], SLOTS);
		if (rows === null) return null;
		if (rows.length > 0) tenses.push({ tense, rows });
	}
	const imperative = o.imperative === undefined ? [] : personRows(o.imperative, IMPERATIVE_PERSONS);
	const participle = o.participle === undefined ? [] : formList(o.participle);
	const auxiliary = o.auxiliary === undefined ? [] : formList(o.auxiliary);
	if (imperative === null || participle === null || auxiliary === null) return null;
	if (tenses.length + imperative.length + participle.length + auxiliary.length === 0) return null;
	return { tenses, imperative, participle, auxiliary };
}

export function parseComparison(raw: string | undefined): Comparison | null {
	const o = parseObj(raw);
	if (o === null) return null;
	const comparative = o.comparative === undefined ? [] : formList(o.comparative);
	const superlative = o.superlative === undefined ? [] : formList(o.superlative);
	if (comparative === null || superlative === null) return null;
	if (comparative.length + superlative.length === 0) return null;
	return { comparative, superlative };
}

/** inflectionOf: the tables an entry's attrs hold. */
export function inflectionOf(attrs: Readonly<Record<string, string>> | undefined): Inflection {
	return {
		declension: parseDeclension(attrs?.declension),
		conjugation: parseConjugation(attrs?.conjugation),
		comparison: parseComparison(attrs?.comparison)
	};
}

/** hasInflection: the attrs hold at least one table. */
export function hasInflection(i: Inflection): boolean {
	return i.declension !== null || i.conjugation !== null || i.comparison !== null;
}

/**
 * The pronoun of each row of a conjugation table in the studied language (data in that language, not interface text):
 * German, and Russian (its past by gender: он, она́, оно́, они́); a language without a list shows none.
 */
const PRONOUN_LISTS: Readonly<Record<string, Readonly<Partial<Record<Person, string>>>>> = {
	de: { '1s': 'ich', '2s': 'du', '3s': 'er/sie/es', '1p': 'wir', '2p': 'ihr', '3p': 'sie/Sie' },
	ru: {
		'1s': 'я',
		'2s': 'ты',
		'3s': 'он/она́/оно́',
		'1p': 'мы',
		'2p': 'вы',
		'3p': 'они́',
		masculine: 'он',
		feminine: 'она́',
		neuter: 'оно́',
		plural: 'они́'
	}
};

/** pronounsOf: the pronoun list of a study language (its primary subtag); empty for a language without one. */
export function pronounsOf(language: string): Readonly<Partial<Record<Person, string>>> {
	return PRONOUN_LISTS[language.toLowerCase().split('-')[0] ?? ''] ?? {};
}
