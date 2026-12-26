// The data of the Romance-language grammar drills, European Portuguese (#746, Portuguese plan P9), the Spanish of
// Spain (#207, Spanish plan S6), standard Italian (Italian plan I6) and the French of France (docs/contracts/drills/
// README.md, "Grammar drills"): the definite articles of each gender (the gender drill's choices, o and a or el and
// la, and the plural drill's os and as or los and las; Italian picks them by the noun's first sound,
// italianArticles.ts, French elides them before a vowel, frenchArticles.ts), the tenses
// the verb drill asks and one cue per tense and person (`___` the gap), and the words the drills leave out (in all of
// them or in one). One parser reads every file; a language's spec says which persons its verb drill teaches (Portuguese
// leaves out vós, Spain's Spanish teaches vosotros, Italian voi, French vous). Written for the project (CC BY-SA 4.0)
// and reviewed by agents acting as native teachers (REVIEW-pt.md, REVIEW-es.md, REVIEW-it.md, REVIEW-fr.md). A file
// with a problem is never used: the drills then have no items. The words, genders, plurals and tables come from the
// installed pt-words, es-words, it-words or fr-words at run time.

import { primaryLanguage } from '#lib/languages/primary.ts';
import type { EntryBaseRow } from '#lib/api/types.ts';
import type { Tense } from '#lib/entry/inflection.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import { GAP } from './drillData';
import { italianArticleUnsure, italianDefinite, italianGenderArticles } from './italianArticles';
import {
	frenchArticleUnsure,
	frenchDrillArticle,
	frenchGenderArticles,
	frenchHAspire,
	frenchStartsWithVowel
} from './frenchArticles';

/** The drills a skip list names. */
export type RomanceDrill = 'genders' | 'plurals' | 'verb-forms';
const DRILLS: readonly RomanceDrill[] = ['genders', 'plurals', 'verb-forms'];

/** The two genders, in the order the gender drill offers them. */
export const ROMANCE_GENDERS = ['m', 'f'] as const;
export type RomanceGender = (typeof ROMANCE_GENDERS)[number];

/** The persons of a conjugation table a verb drill may teach. */
export type RomancePerson = '1s' | '2s' | '3s' | '1p' | '2p' | '3p';

/** The tenses a verb drill file may name (teacher review: the A1–B1 tenses). */
const VERB_TENSES = ['present', 'preterite', 'imperfect', 'future'] as const;
export type RomanceTense = (typeof VERB_TENSES)[number] & Tense;

/** What a language's file must hold. */
export interface RomanceSpec {
	/** The primary subtag the file is written for (its `language`). */
	language: string;
	/** The persons the verb drill teaches, in table order: one frame each per tense. */
	persons: readonly RomancePerson[];
	/**
	 * Whether a feminine noun that begins with a stressed a takes the masculine singular article (Spanish el agua, el
	 * hacha): such a noun is not asked by its article or plural, since the gender drill's la would be wrong.
	 */
	stressedAArticle: boolean;
	/**
	 * Whether a masculine noun whose feminine forms name the word itself (el cliente, feminine cliente or clienta) takes
	 * both articles for a person, so the gender drill does not ask it (Spanish teachers' round 1, REVIEW-es.md).
	 */
	sameFormFeminine: boolean;
	/**
	 * The article of a noun when the language picks it by the noun's first sound (Italian il, lo, l'; italianArticles.ts);
	 * without one, the file's article of the gender.
	 */
	articleOf?: (word: string, gender: RomanceGender, plural: boolean) => string;
	/** The two articles the gender drill offers for a noun, when they depend on the noun (Italian il or la, un or un'). */
	genderArticlesOf?: (word: string) => Record<RomanceGender, string>;
	/** Whether a noun's article is not settled by the rule (Italian loanwords, ps-, pn-, gn-): the drills leave it out. */
	articleUnsure?: (word: string) => boolean;
	/**
	 * The text before the gap of a verb cue for one form, when it changes with the form (French je ___ is j'___ before a
	 * vowel or a mute h: j'aime, j'habite, but je hais); without one, the file's.
	 */
	cueBefore?: (before: string, form: string, infinitive: string) => string;
}

/** Portuguese: eu, tu, ele, nós, eles (vós is not taught, #745). */
export const PT_SPEC: RomanceSpec = {
	language: 'pt',
	persons: ['1s', '2s', '3s', '1p', '3p'],
	stressedAArticle: false,
	sameFormFeminine: false
};
/** The Spanish of Spain: yo, tú, él, nosotros, vosotros, ellos (#207: vosotros is taught). */
export const ES_SPEC: RomanceSpec = {
	language: 'es',
	persons: ['1s', '2s', '3s', '1p', '2p', '3p'],
	stressedAArticle: true,
	sameFormFeminine: true
};

/** Standard Italian: io, tu, lui, noi, voi, loro; the article by the noun's first sound (Italian plan I6). */
export const IT_SPEC: RomanceSpec = {
	language: 'it',
	persons: ['1s', '2s', '3s', '1p', '2p', '3p'],
	stressedAArticle: false,
	sameFormFeminine: true,
	articleOf: italianDefinite,
	genderArticlesOf: italianGenderArticles,
	articleUnsure: italianArticleUnsure
};

/** French je before a verb form: j' before a vowel or a mute h (j'aime, j'irai, j'habite), je before haïr (je hais). */
export function frenchCueBefore(before: string, form: string, infinitive: string): string {
	if (!/(?:^|\s)je $/u.test(before)) return before;
	const f = form.normalize('NFC').toLowerCase();
	const elides = f.startsWith('h') ? !frenchHAspire(infinitive) : frenchStartsWithVowel(f);
	return elides ? `${before.slice(0, -3)}j'` : before;
}

/**
 * The French of France: je, tu, il/elle, nous, vous, ils/elles; le, la, l' and un, une by the noun's first sound
 * (frenchArticles.ts); a person noun whose feminine is the word itself (un or une élève) is not asked.
 */
export const FR_SPEC: RomanceSpec = {
	language: 'fr',
	persons: ['1s', '2s', '3s', '1p', '2p', '3p'],
	stressedAArticle: false,
	sameFormFeminine: true,
	articleOf: frenchDrillArticle,
	genderArticlesOf: frenchGenderArticles,
	articleUnsure: frenchArticleUnsure,
	cueBefore: frenchCueBefore
};

export interface RomanceDrillData {
	language: string;
	/** The persons the verb drill asks (the spec's). */
	persons: readonly RomancePerson[];
	/** Whether a feminine noun with a stressed initial a is left out (the spec's). */
	stressedAArticle: boolean;
	/** Whether a masculine noun whose feminine is the word itself is left out (the spec's). */
	sameFormFeminine: boolean;
	/**
	 * The words left out, by their letters (lowercased, accents kept): `all`, or per drill. In the gender and plural drills
	 * an entry `word:detail` leaves out only the entries of the word with that gender (`cor:m`) or that plural (`cão:cãos`):
	 * a homograph entry with a wrong article or plural, beside the right one (entry ids differ between servers).
	 */
	skip: { all: Set<string> } & Record<RomanceDrill, Set<string>>;
	/** Each gender's definite article, singular and plural (o, os; a, as / el, los; la, las). */
	articles: Record<RomanceGender, { singular: string; plural: string }>;
	/** The spec's article of a noun by its first sound (Italian), if any. */
	articleOf?: RomanceSpec['articleOf'];
	/** The spec's gender-drill articles of a noun (Italian), if any. */
	genderArticlesOf?: RomanceSpec['genderArticlesOf'];
	/** The spec's nouns whose article the rule does not settle (Italian), if any. */
	articleUnsure?: RomanceSpec['articleUnsure'];
	/** The spec's cue before a form (French j'), if any. */
	cueBefore?: RomanceSpec['cueBefore'];
	/** The tenses the verb drill asks, in the order of the file. */
	verbTenses: RomanceTense[];
	/** Per tense and person (the spec's persons), one cue with one gap. */
	verbFrames: Record<RomanceTense, Partial<Record<RomancePerson, string>>>;
}

const MAX_TEXT = 200;
const isText = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '' && v.length <= MAX_TEXT;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/** romanceKey: a word's key in the lists, lowercased with its accents kept (pôr is not por, sí is not si). */
export const romanceKey = (s: string): string => s.normalize('NFC').toLowerCase();

function wordSet(v: unknown, details: boolean): Set<string> | null {
	if (!Array.isArray(v) || !v.every(isText)) return null;
	if (v.some((w) => w.split(':').length > (details ? 2 : 1) || w.split(':').some((part) => part.trim() === '')))
		return null;
	return new Set(v.map(romanceKey));
}

/** The drills whose skip entries may name a detail (a gender, a plural). */
const DETAILED: ReadonlySet<RomanceDrill> = new Set(['genders', 'plurals']);

function parseSkip(raw: unknown): RomanceDrillData['skip'] | null {
	if (!isObject(raw) || !Object.keys(raw).every((k) => k === 'all' || DRILLS.includes(k as RomanceDrill)))
		return null;
	const all = wordSet(raw.all ?? [], false);
	if (all === null) return null;
	const out = { all } as RomanceDrillData['skip'];
	for (const d of DRILLS) {
		const set = wordSet(raw[d] ?? [], DETAILED.has(d));
		if (set === null) return null;
		out[d] = set;
	}
	return out;
}

function parseArticles(raw: unknown): RomanceDrillData['articles'] | null {
	if (!isObject(raw) || Object.keys(raw).length !== ROMANCE_GENDERS.length) return null;
	const out = {} as RomanceDrillData['articles'];
	for (const g of ROMANCE_GENDERS) {
		const pair = raw[g];
		if (!Array.isArray(pair) || pair.length !== 2 || !pair.every(isText)) return null;
		out[g] = { singular: pair[0], plural: pair[1] };
	}
	return out;
}

function parseFrames(
	rawTenses: unknown,
	rawFrames: unknown,
	persons: readonly RomancePerson[]
): Pick<RomanceDrillData, 'verbTenses' | 'verbFrames'> | null {
	if (!Array.isArray(rawTenses) || rawTenses.length === 0 || !isObject(rawFrames)) return null;
	if (new Set(rawTenses).size !== rawTenses.length) return null;
	if (!rawTenses.every((t) => VERB_TENSES.includes(t))) return null;
	const tenses = rawTenses as RomanceTense[];
	if (Object.keys(rawFrames).length !== tenses.length) return null;
	const frames = {} as RomanceDrillData['verbFrames'];
	for (const tense of tenses) {
		const rows = rawFrames[tense];
		if (!isObject(rows) || Object.keys(rows).length !== persons.length) return null;
		const out: Partial<Record<RomancePerson, string>> = {};
		for (const p of persons) {
			const f = rows[p];
			if (!isText(f) || f.split(GAP).length !== 2) return null;
			out[p] = f;
		}
		frames[tense] = out;
	}
	return { verbTenses: tenses, verbFrames: frames };
}

/** parseRomanceDrillData: a language's drill data file, or null when anything in it is wrong. */
export function parseRomanceDrillData(raw: unknown, spec: RomanceSpec): RomanceDrillData | null {
	if (!isObject(raw) || raw.version !== 1 || raw.humanReviewed !== false) return null;
	if (!isText(raw.language) || !isText(raw.license) || typeof raw.attribution !== 'string' || raw.attribution === '')
		return null;
	if (raw.language !== spec.language) return null;
	const skip = parseSkip(raw.skip);
	const articles = parseArticles(raw.articles);
	const verbs = parseFrames(raw.verbTenses, raw.verbFrames, spec.persons);
	if (skip === null || articles === null || verbs === null) return null;
	return {
		language: raw.language,
		persons: spec.persons,
		stressedAArticle: spec.stressedAArticle,
		sameFormFeminine: spec.sameFormFeminine,
		skip,
		articles,
		...(spec.articleOf ? { articleOf: spec.articleOf } : {}),
		...(spec.genderArticlesOf ? { genderArticlesOf: spec.genderArticlesOf } : {}),
		...(spec.articleUnsure ? { articleUnsure: spec.articleUnsure } : {}),
		...(spec.cueBefore ? { cueBefore: spec.cueBefore } : {}),
		...verbs
	};
}

/** romanceArticle: a noun's definite article, singular or plural: the spec's by its first sound, else the file's. */
export function romanceArticle(
	data: Pick<RomanceDrillData, 'articles' | 'articleOf'>,
	word: string,
	gender: RomanceGender,
	plural: boolean
): string {
	if (data.articleOf) return data.articleOf(word, gender, plural);
	return plural ? data.articles[gender].plural : data.articles[gender].singular;
}

/**
 * romanceSkipped: whether a drill leaves out a word (its dictionary form, by its letters), or the entry of the word
 * with this `detail` (its gender in the gender drill, its plural in the plural drill).
 */
export function romanceSkipped(
	data: Pick<RomanceDrillData, 'skip'>,
	drill: RomanceDrill,
	written: string,
	detail?: string
): boolean {
	const key = romanceKey(written);
	if (data.skip.all.has(key) || data.skip[drill].has(key)) return true;
	return detail !== undefined && data.skip[drill].has(`${key}:${romanceKey(detail)}`);
}

/**
 * romanceVerbSkipped: whether the verb-form and conjugation drills leave out a verb: the skip lists, a French verb
 * written with its pronoun (se laver, s'asseoir) or whose infinitive does not end in -er, -ir or -re, and an Italian
 * verb whose infinitive does not end in -re, a pronominal verb (chiamarsi, andarsene, esservi, fargliela), whose table
 * holds the bare forms (chiamo) that the cue io ___ would teach without mi; its plain verb is asked instead
 * (teachers' round 1).
 */
export function romanceVerbSkipped(data: Pick<RomanceDrillData, 'skip' | 'language'>, written: string): boolean {
	if (romanceSkipped(data, 'verb-forms', written)) return true;
	const w = written.normalize('NFC').toLowerCase();
	// A French pronominal verb is written with its pronoun (se laver, s'appeler): its table holds the bare forms.
	if (data.language === 'fr') return /[\s'’-]/u.test(w) || !/(?:er|ir|re|ïr)$/u.test(w);
	return data.language === 'it' && !/re$/u.test(w);
}

/**
 * startsWithStressedA: whether a word begins with a stressed a sound (agua, hacha, águila, aula): its IPA reading
 * begins with ˈa (the h is silent), or, without one, its letters begin with á or há.
 */
export function startsWithStressedA(base: {
	written: string;
	readings: readonly { type: string; value: string }[];
}): boolean {
	const ipa = base.readings.find((r) => r.type.trim().toLowerCase() === 'ipa')?.value;
	if (ipa !== undefined) {
		const sound = ipa.trim().replace(/^[/[]/u, '');
		return sound.startsWith('ˈa') || (sound.startsWith('a') && !sound.includes('ˈ'));
	}
	return /^h?á/u.test(base.written.normalize('NFC').toLowerCase());
}

/**
 * takesMasculineArticle: a feminine noun of a language whose spec says so that begins with a stressed a (el agua): the
 * drills leave it out, never teaching la agua.
 */
export function takesMasculineArticle(
	data: Pick<RomanceDrillData, 'stressedAArticle'>,
	gender: string,
	base: Pick<EntryBaseRow, 'written' | 'readings'>
): boolean {
	return data.stressedAArticle && gender === 'f' && startsWithStressedA(base);
}

/**
 * takesBothArticles: a masculine noun of a language whose spec says so whose feminine forms name the word itself (el or
 * la cliente, líder, asistente, teniente): the gender drill leaves it out, never marking la wrong.
 */
export function takesBothArticles(
	data: Pick<RomanceDrillData, 'sameFormFeminine'>,
	gender: string,
	base: Pick<EntryBaseRow, 'written' | 'attrs'>
): boolean {
	if (!data.sameFormFeminine || gender !== 'm') return false;
	const key = romanceKey(base.written);
	return (wordGrammarOf(base.attrs)?.feminine ?? []).some((f) => romanceKey(f) === key);
}

/**
 * A meaning's leading labels that make it the wrong first meaning for a learner of the Spanish of Spain: archaic,
 * obsolete or dated, or a region outside Spain (Latin America and its countries) unless the label names Spain too
 * ("both Latin America and Spain"). Spanish teachers' round 1 (REVIEW-es.md).
 */
const OLD = /(?<!\p{L})(?:archaic|obsolete|dated|veraltet|archaisch|obsolet)/iu;
// Latin America and its countries, by the stems of the English and German labels the meaning packs write (es-words'
// region labels from the sense tags, "(Mexican)", "(Americas)", "(Latin American Spanish)"; the German pack's
// "(Lateinamerika)", "(Mexiko)"), as the server's tagVariety reads the tags.
const OUTSIDE_SPAIN =
	/(?<!\p{L})(?:americ|amerik|lateinamerik|südamerik|mittelamerik|nordamerik|hispanoamerik|hispanic|caribbean|karibik|mexic|méxic|mexik|guatemal|hondur|salvador|nicaragu|costa ric|panam|cuba|kuba|dominican|dominikan|puerto ric|venezuel|colombia|kolumbi|ecuador|per[uú]|bolivi|chile|argentin|uruguay|paraguay|rioplat|river plate|andes|andean|anden|lunfardo|us(?!\p{L})|united states|usa(?!\p{L}))/iu;
const SPAIN = /(?<!\p{L})(?:spain|spanien|peninsular)/iu;
// A French meaning labelled historical (la voiture "(historical) carriage", la question "(historical) torture") is the
// wrong first meaning for a learner too.
const HISTORICAL = /(?<!\p{L})(?:historical|historisch)/iu;
// The regions outside France, by the stems of the labels fr-words' meaning packs write ("(Quebec)", "(Belgium)",
// "(outside France)"; the German pack's "(Schweiz)", "(außerhalb Frankreichs)").
const OUTSIDE_FRANCE =
	/(?<!\p{L})(?:quebec|québec|canad|kanad|acadi|akadi|louisian|belgi|switzerland|swiss|schweiz|luxemb|africa|afrika|maghreb|antill|haiti|réunion|reunion|new caledonia|neukaledon|north america|nordamerik)/iu;

/**
 * leadingLabels: the words of a meaning's leading labels, `(…)` groups before its text, without what is nested in them:
 * "(reflexive, or (Latin America) transitive)" labels the sense reflexive or transitive, not as Latin America's.
 */
function leadingLabels(gloss: string): string {
	let out = '';
	let depth = 0;
	for (const c of gloss.trimStart()) {
		if (c === '(') depth++;
		else if (c === ')' && depth > 0) {
			depth--;
			if (depth === 0) out += ' ';
		} else if (depth === 1) out += c;
		else if (depth === 0 && c.trim() !== '') break;
	}
	return out;
}

/** notForSpain: whether a meaning's leading labels make it an archaic or non-Spain sense. */
export function notForSpain(gloss: string): boolean {
	const labels = leadingLabels(gloss);
	return OLD.test(labels) || (OUTSIDE_SPAIN.test(labels) && !SPAIN.test(labels));
}

// "(outside France)" always; a label that names France beside other regions ("(chiefly France, Réunion)") is France's.
const NOT_FRANCE = /(?<!\p{L})(?:outside france|außerhalb frankreichs)/iu;
const FRANCE = /(?<!\p{L})(?:france|frankreich)/iu;

/** notForFrance: whether a meaning's leading labels make it an archaic, historical or regional sense (Quebec, Belgium). */
export function notForFrance(gloss: string): boolean {
	const labels = leadingLabels(gloss);
	return (
		OLD.test(labels) ||
		HISTORICAL.test(labels) ||
		NOT_FRANCE.test(labels) ||
		(OUTSIDE_FRANCE.test(labels) && !FRANCE.test(labels))
	);
}

/**
 * drillGloss: the meaning a drill shows under a word: its first one; for Spanish the first one not labelled archaic,
 * obsolete, dated or of a region outside Spain (tomar, curar), for Italian the first one not labelled archaic, obsolete
 * or dated, for French the first one labelled neither so, nor historical, nor of a region outside France (Quebec,
 * Belgium), or the
 * first one when all are; '' without any.
 */
export function drillGloss(language: string, glosses: readonly string[] | undefined): string {
	const all = glosses ?? [];
	const p = primaryLanguage(language);
	const pick =
		p === 'es'
			? all.find((g) => !notForSpain(g))
			: p === 'it'
				? all.find((g) => !OLD.test(leadingLabels(g)))
				: p === 'fr'
					? all.find((g) => !notForFrance(g))
					: undefined;
	return pick ?? all[0] ?? '';
}

/** isRomanceDrillLanguage: whether a workspace language has a file of these drills (Portuguese, Spanish, Italian, French). */
export function isRomanceDrillLanguage(language: string): boolean {
	const p = primaryLanguage(language);
	return p === 'pt' || p === 'es' || p === 'it' || p === 'fr';
}

/** loadRomanceDrillData: the grammar drills' data for a workspace language, or null for another language. */
export async function loadRomanceDrillData(language: string): Promise<RomanceDrillData | null> {
	switch (primaryLanguage(language)) {
		case 'pt':
			return parseRomanceDrillData((await import('./pt.json')).default, PT_SPEC);
		case 'es':
			return parseRomanceDrillData((await import('./es.json')).default, ES_SPEC);
		case 'it':
			return parseRomanceDrillData((await import('./it.json')).default, IT_SPEC);
		case 'fr':
			return parseRomanceDrillData((await import('./fr.json')).default, FR_SPEC);
		default:
			return null;
	}
}
