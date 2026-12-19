// The inflection tables of an entry (docs/contracts/inflection/tables.json): a German noun's declension, a verb's
// conjugation and an adjective's comparison, each a JSON object in an entry attr (`declension`, `conjugation`,
// `comparison`) that server/tools/germanpacks writes. Whatever does not parse is no table; unknown members, cases,
// persons and non-string forms are skipped, so a newer pack never breaks an older app.

export const CASES = ['nominative', 'genitive', 'dative', 'accusative'] as const;
export type Case = (typeof CASES)[number];
export const NUMBERS = ['singular', 'plural'] as const;
export type GrammaticalNumber = (typeof NUMBERS)[number];
export const TENSES = ['present', 'past', 'perfect', 'subjunctive-ii'] as const;
export type Tense = (typeof TENSES)[number];
export const PERSONS = ['1s', '2s', '3s', '1p', '2p', '3p'] as const;
export type Person = (typeof PERSONS)[number];
const IMPERATIVE_PERSONS = ['2s', '2p'] as const;

export interface Declension {
	/** The numbers with a column, in table order. */
	numbers: GrammaticalNumber[];
	/** One row per case that has a form, in table order; `cells` follow `numbers` ([] where the column lacks it). */
	rows: { case: Case; cells: string[][] }[];
}

export interface PersonForms {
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
		const rows = personRows(o[tense], PERSONS);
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

/** The German pronoun of each person of a conjugation table (data in the studied language, not interface text). */
export const PRONOUNS: Readonly<Record<Person, string>> = {
	'1s': 'ich',
	'2s': 'du',
	'3s': 'er/sie/es',
	'1p': 'wir',
	'2p': 'ihr',
	'3p': 'sie/Sie'
};
