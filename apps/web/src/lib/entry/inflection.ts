// The inflection tables of an entry (docs/contracts/inflection/tables.json): a German or Russian noun's declension, a
// Russian adjective's (gender columns, short forms), a verb's conjugation (a Portuguese verb's ten tenses, its
// affirmative and negative imperative and its gerund, #736) and an adjective's comparison, each a JSON object in an entry
// attr (`declension`, `conjugation`, `comparison`) that server/tools/germanpacks, server/tools/russianpacks and
// server/tools/portuguesepacks write. Whatever does not parse is no table; unknown members, cases, slots and non-string
// forms are skipped, so a newer pack never breaks an older app.

import { primaryLanguage } from '#lib/languages/primary.ts';
import { stripStress } from '#lib/languages/stress.ts';

/**
 * The declension rows: the German four cases, the Russian six, the Lithuanian seven (its locative and vocative, #206),
 * and a Russian adjective's short form.
 */
export const CASES = [
	'nominative',
	'genitive',
	'dative',
	'accusative',
	'instrumental',
	'prepositional',
	'locative',
	'vocative',
	'short'
] as const;
export type Case = (typeof CASES)[number];
/**
 * The declension columns: a noun's numbers; a Russian adjective's genders and the plural; a Lithuanian adjective's
 * genders in the singular and the plural (#206).
 */
export const NUMBERS = [
	'singular',
	'masculine',
	'feminine',
	'neuter',
	'plural',
	'masculine-plural',
	'feminine-plural'
] as const;
export type GrammaticalNumber = (typeof NUMBERS)[number];
/**
 * The tenses in table order: German's and Russian's, Portuguese's (indicative, conditional, subjunctive, personal
 * infinitive) and Lithuanian's past frequentative (#206).
 */
export const TENSES = [
	'present',
	'preterite',
	'imperfect',
	'pluperfect',
	'future',
	'conditional',
	'past',
	'past-frequentative',
	'perfect',
	'subjunctive-ii',
	'present-subjunctive',
	'imperfect-subjunctive',
	'future-subjunctive',
	'personal-infinitive'
] as const;
export type Tense = (typeof TENSES)[number];
export const PERSONS = ['1s', '2s', '3s', '1p', '2p', '3p'] as const;
/** A tense's rows: the persons; the Russian past by gender and the plural. */
export const SLOTS = [...PERSONS, 'masculine', 'feminine', 'neuter', 'plural'] as const;
export type Person = (typeof SLOTS)[number];
/** The imperative's persons: German's du and ihr; Portuguese's tu, você, nós, vós, vocês. */
const IMPERATIVE_PERSONS = ['2s', '3s', '1p', '2p', '3p'] as const;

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
	/** The negative imperative (Portuguese: não fales), each form as the source writes it. */
	negativeImperative: PersonForms[];
	gerund: string[];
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

/** parseDeclension: a `declension` attr as its table (cases by number), or null when it is missing or malformed. */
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

/** parseConjugation: a `conjugation` attr as its tenses and other forms, or null when it is missing or malformed. */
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
	const negativeImperative =
		o['negative-imperative'] === undefined ? [] : personRows(o['negative-imperative'], IMPERATIVE_PERSONS);
	const gerund = o.gerund === undefined ? [] : formList(o.gerund);
	const participle = o.participle === undefined ? [] : formList(o.participle);
	const auxiliary = o.auxiliary === undefined ? [] : formList(o.auxiliary);
	if (
		imperative === null ||
		negativeImperative === null ||
		gerund === null ||
		participle === null ||
		auxiliary === null
	)
		return null;
	const lists = [imperative, negativeImperative, gerund, participle, auxiliary];
	if (tenses.length + lists.reduce((n, l) => n + l.length, 0) === 0) return null;
	return { tenses, imperative, negativeImperative, gerund, participle, auxiliary };
}

/** parseComparison: a `comparison` attr as comparatives and superlatives, or null when it is missing, empty or malformed. */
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
 * German, Russian (its past by gender: он, она́, оно́, они́), European Portuguese (#736), Lithuanian (#206), Spanish (#207), Italian and French; a language without a list
 * shows none.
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
	},
	pt: { '1s': 'eu', '2s': 'tu', '3s': 'ele/ela/você', '1p': 'nós', '2p': 'vós', '3p': 'eles/elas/vocês' },
	lt: { '1s': 'aš', '2s': 'tu', '3s': 'jis/ji', '1p': 'mes', '2p': 'jūs', '3p': 'jie/jos' },
	// The Spanish of Spain (#207): vosotros is taught, ustedes is the formal plural.
	es: {
		'1s': 'yo',
		'2s': 'tú',
		'3s': 'él/ella/usted',
		'1p': 'nosotros/nosotras',
		'2p': 'vosotros/vosotras',
		'3p': 'ellos/ellas/ustedes'
	},
	// Standard Italian (Italian plan I6): Lei is the formal you, Loro its plural.
	it: { '1s': 'io', '2s': 'tu', '3s': 'lui/lei/Lei', '1p': 'noi', '2p': 'voi', '3p': 'loro' },
	// The French of France: je is j' before a vowel or a mute h (j'aime), on shares il's form, vous is also the formal you.
	fr: { '1s': "je/j'", '2s': 'tu', '3s': 'il/elle/on', '1p': 'nous', '2p': 'vous', '3p': 'ils/elles' }
};

/** pronounsOf: the pronoun list of a study language (its primary subtag); empty for a language without one. */
export function pronounsOf(language: string): Readonly<Partial<Record<Person, string>>> {
	return PRONOUN_LISTS[primaryLanguage(language)] ?? {};
}

/**
 * The imperative's addressees where they differ from the conjugation's pronouns: a Portuguese imperative's third
 * persons are said to você and vocês (#736), a Spanish one's to usted and ustedes (#207).
 */
const IMPERATIVE_PRONOUNS: Readonly<Record<string, Readonly<Partial<Record<Person, string>>>>> = {
	pt: { '3s': 'você', '3p': 'vocês' },
	es: { '3s': 'usted', '3p': 'ustedes' },
	it: { '3s': 'Lei', '3p': 'Loro' }
};

/**
 * The word a study language's negative imperative puts before the forms its tables list without it: Italian non
 * (non parlare, non parliamo), which English Wiktionary's tables leave out (Italian plan I6).
 */
const NEGATIONS: Readonly<Record<string, string>> = { it: 'non' };

/** negationOf: the word before a study language's negative imperative forms, or '' where they hold it. */
export function negationOf(language: string): string {
	return NEGATIONS[primaryLanguage(language)] ?? '';
}

/** imperativePronounsOf: the pronoun shown beside each imperative form of a study language. */
export function imperativePronounsOf(language: string): Readonly<Partial<Record<Person, string>>> {
	const primary = primaryLanguage(language);
	return { ...pronounsOf(language), ...IMPERATIVE_PRONOUNS[primary] };
}

/**
 * The persons a conjugation folds until asked for (#745, Portuguese plan P8): European Portuguese vós, archaic or
 * regional (the teaching uses vocês); data of the studied language, as the pronouns.
 */
const FOLDED_PERSONS: Readonly<Record<string, readonly Person[]>> = { pt: ['2p'] };

/** foldedPersonsOf: the persons a study language's tables fold; empty for a language without. */
export function foldedPersonsOf(language: string): readonly Person[] {
	return FOLDED_PERSONS[primaryLanguage(language)] ?? [];
}

/**
 * The notes under a Russian verb's tables (#721; R2's teacher review, round 3, and this item's, R8.4): the examples
 * are the word's own forms from its tables, never built by rule. Data in the studied language, as the pronouns.
 */
interface VerbNotes {
	/** The first person singular and plural pronouns the past note puts before the forms. */
	me: string;
	we: string;
	/** The compound future's auxiliary through its persons (бу́ду, бу́дешь, бу́дет …), and its я form. */
	aux: string;
	auxMe: string;
	/** Verbs said of no я (impersonal, third person or a plural subject only): neither note (teacher review, list A). */
	noPerson: ReadonlySet<string>;
	/** Verbs whose meaning fixes the speaker's sex (жени́ться, роди́ть): no past note (list B). */
	oneSex: ReadonlySet<string>;
	/** Imperfective verbs whose future is not бу́ду + infinitive in use (быть, мочь, one-direction motion): no future note. */
	noCompoundFuture: ReadonlySet<string>;
}

const VERB_NOTES: Readonly<Record<string, VerbNotes>> = {
	ru: {
		me: 'я',
		we: 'мы',
		aux: 'бу́ду, бу́дешь, бу́дет …',
		auxMe: 'бу́ду',
		noPerson: new Set(
			(
				'хотеться захотеться случиться случаться произойти происходить светать рассветать рассвести ' +
				'смеркаться смеркнуться нездоровиться тошнить начинаться начаться кончаться кончиться ' +
				'заканчиваться закончиться продолжаться продолжиться удаться удаваться холодать похолодать пожениться'
			).split(' ')
		),
		oneSex: new Set(['жениться', 'родить', 'рожать', 'забеременеть']),
		noCompoundFuture: new Set(
			(
				'быть мочь хотеть идти ехать бежать лететь плыть нести везти вести ползти брести гнать тащить катить ' +
				'лезть'
			).split(' ')
		)
	}
};

function notesOf(language: string): VerbNotes | undefined {
	return VERB_NOTES[primaryLanguage(language)];
}

/** The written form of a headword for the lists: no stress marks, lower case. */
function listed(word: string): string {
	return stripStress(word).toLowerCase().trim();
}

/**
 * pastAgreementOf: the examples of the past's agreement (я сказа́л, я сказа́ла, мы сказа́ли), or null: no past by gender,
 * a language without notes, or a verb said of no я or of one sex only.
 */
export function pastAgreementOf(
	tables: Inflection,
	language: string,
	word = ''
): { masculine: string; feminine: string; plural: string } | null {
	const notes = notesOf(language);
	const rows = tables.conjugation?.tenses.find((x) => x.tense === 'past')?.rows ?? [];
	const m = rows.find((r) => r.person === 'masculine')?.forms[0];
	const f = rows.find((r) => r.person === 'feminine')?.forms[0];
	const pl = rows.find((r) => r.person === 'plural')?.forms[0];
	if (notes === undefined || m === undefined || f === undefined || pl === undefined) return null;
	const w = listed(word);
	if (notes.noPerson.has(w) || notes.oneSex.has(w)) return null;
	return { masculine: `${notes.me} ${m}`, feminine: `${notes.me} ${f}`, plural: `${notes.we} ${pl}` };
}

/**
 * compoundFutureOf: the auxiliary through its persons and an example (я бу́ду говори́ть) for an imperfective verb whose
 * tables give a present, or null: another aspect, no present, no headword, a language without notes, or a verb whose
 * future is not made so in use (я бу́ду идти́ for пойду́) or that is said of no я. The tables hold only simple forms
 * (R4.8), so the page says how such a verb's future is made.
 */
export function compoundFutureOf(
	tables: Inflection,
	grammar: { aspect: string | null } | null,
	language: string,
	word: string
): { aux: string; example: string } | null {
	const notes = notesOf(language);
	const hasPresent = tables.conjugation?.tenses.some((x) => x.tense === 'present') ?? false;
	const w = listed(word);
	if (notes === undefined || grammar?.aspect !== 'imperfective' || !hasPresent || w === '') return null;
	if (notes.noCompoundFuture.has(w) || notes.noPerson.has(w)) return null;
	return { aux: notes.aux, example: `${notes.me} ${notes.auxMe} ${word.trim()}` };
}
