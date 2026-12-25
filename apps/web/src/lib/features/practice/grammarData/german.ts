// The data of the German drills (docs/contracts/drills/README.md, "Grammar drills"; grammarData/de.json): the case
// drill's sentence frames (one gap `___` for the article and the noun) and the nouns it leaves out, the nouns never
// asked in the plural (mass nouns, months) and the plural-only nouns; the adjective-ending drill's frames per case and
// its phrases (an adjective, its stem before an ending where it differs, a noun with its gender and plural, or a mass
// noun); the separable and inseparable verbs with the parts of their sentences; and the word-order sentences, each in
// blocks with its English and Croatian translation. Written for the project (CC BY-SA 4.0), REVIEW-de.md. A file with
// a problem is never used: the drills then have no items.

import { primaryLanguage } from '#lib/languages/primary.ts';

export const GAP = '___';

/** The cases the case drill asks: the singular accusative, dative and genitive, and the dative plural. */
export const CASE_SLOTS = ['accusative', 'dative', 'genitive', 'dative-plural'] as const;
export type CaseSlot = (typeof CASE_SLOTS)[number];

/** The cases of the adjective-ending drill. */
export const ADJECTIVE_CASES = ['nominative', 'accusative', 'dative'] as const;
export type AdjectiveCase = (typeof ADJECTIVE_CASES)[number];

export const GERMAN_GENDERS = ['m', 'f', 'n'] as const;
export type GermanGender = (typeof GERMAN_GENDERS)[number];

/** The word-order topics, each with its rule shown after the answer. */
export const WORD_ORDER_RULES = [
	'verb-second',
	'question',
	'yes-no',
	'modal',
	'separable',
	'perfect',
	'connectors',
	'subordinate',
	'clause-first',
	'zu-infinitive',
	'relative'
] as const;
export type WordOrderRule = (typeof WORD_ORDER_RULES)[number];

export const LEVELS = ['A1', 'A2', 'B1'] as const;
export type Level = (typeof LEVELS)[number];

/** A comma between blocks: shown with the sentence, never a block to place. */
export const COMMA = ',';

export interface CaseFrame {
	case: CaseSlot;
	before: string;
	after: string;
}

export interface AdjectivePhrase {
	adjective: string;
	/** The stem the endings join (teur for teuer, dunkl for dunkel). */
	stem: string;
	noun: string;
	gender: GermanGender;
	/** The noun's plural, or '' for a mass noun. */
	plural: string;
	mass: boolean;
	/** Whether the phrase may follow meine in the plural (not meine großen Städte, meine teuren Hotels). */
	possessive: boolean;
}

export interface AdjectiveFrame {
	singular: string;
	plural: string;
	/** The frame for a mass noun, where it differs (Ich möchte ___ for Ich sehe ___). */
	mass: string;
}

export interface GermanVerb {
	verb: string;
	prefix: string;
	separable: boolean;
	/** The subject as written inside a sentence (ich, der Zug, Sie). */
	subject: string;
	/** The present form of the verb for the subject, without a separable prefix (rufe; verstehe whole). */
	finite: string;
	/** What follows the verb in the present sentence (dich morgen). */
	middle: string;
	/** The perfect's auxiliary (habe, ist) and what follows it (dich gestern). */
	aux: string;
	pastMiddle: string;
	participle: string;
	/** The main clause before dass in the subordinate sentence (Ich hoffe, dass). */
	lead: string;
	en: string;
	hr: string;
}

export interface WordOrderSentence {
	id: string;
	level: Level;
	rule: WordOrderRule;
	/** The blocks in order, written as inside a sentence (ich, not Ich), with `,` where a comma goes. */
	parts: string[];
	/** Other orders of the same blocks that are right too. */
	accept: string[][];
	/** The number of leading blocks shown in place (0 or 1). */
	fixed: number;
	/** The sentence's last mark: . ? ! */
	end: string;
	en: string;
	hr: string;
}

export interface GermanDrillData {
	caseFrames: CaseFrame[];
	/** Nouns the case drill leaves out (odd in every frame: months, Hunger), by their written form. */
	caseSkip: Set<string>;
	/** Nouns never asked in the plural: their plural is rare or odd (Reis, März). */
	noPlural: Set<string>;
	/** Plural-only nouns (die Leute): asked only in the dative plural. */
	pluralOnly: Set<string>;
	pluralSkip: Set<string>;
	adjectiveFrames: Record<AdjectiveCase, AdjectiveFrame>;
	phrases: AdjectivePhrase[];
	verbs: GermanVerb[];
	wordOrder: WordOrderSentence[];
}

const MAX_TEXT = 200;
const isText = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '' && v.length <= MAX_TEXT;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const isOneOf = <T extends string>(list: readonly T[], v: unknown): v is T => list.includes(v as T);
const oneGap = (s: unknown): s is string => isText(s) && s.split(GAP).length === 2;

function wordSet(v: unknown): Set<string> | null {
	if (!Array.isArray(v) || !v.every(isText)) return null;
	return new Set(v);
}

function parseCaseFrames(raw: unknown): CaseFrame[] | null {
	if (!isObject(raw) || !Array.isArray(raw.frames)) return null;
	const out: CaseFrame[] = [];
	for (const f of raw.frames) {
		if (!isObject(f) || !isOneOf(CASE_SLOTS, f.case) || !oneGap(f.text)) return null;
		const [before, after] = f.text.split(GAP);
		out.push({ case: f.case, before, after });
	}
	// Every case has a frame.
	return CASE_SLOTS.every((c) => out.some((f) => f.case === c)) ? out : null;
}

function parseAdjectives(
	raw: unknown
): { frames: Record<AdjectiveCase, AdjectiveFrame>; phrases: AdjectivePhrase[] } | null {
	if (!isObject(raw) || !isObject(raw.frames) || !Array.isArray(raw.phrases)) return null;
	const frames = {} as Record<AdjectiveCase, AdjectiveFrame>;
	for (const c of ADJECTIVE_CASES) {
		const f = raw.frames[c];
		if (!isObject(f) || !oneGap(f.singular) || !oneGap(f.plural)) return null;
		if (f.mass !== undefined && !oneGap(f.mass)) return null;
		frames[c] = { singular: f.singular, plural: f.plural, mass: (f.mass as string | undefined) ?? f.singular };
	}
	const phrases: AdjectivePhrase[] = [];
	for (const p of raw.phrases) {
		if (!isObject(p) || !isText(p.adjective) || !isText(p.noun) || !isOneOf(GERMAN_GENDERS, p.gender)) return null;
		const mass = p.mass === true;
		if (p.mass !== undefined && typeof p.mass !== 'boolean') return null;
		// A count noun has its plural, a mass noun none.
		if (mass ? p.plural !== undefined : !isText(p.plural)) return null;
		if (p.stem !== undefined && !isText(p.stem)) return null;
		if (p.possessive !== undefined && p.possessive !== false) return null;
		phrases.push({
			adjective: p.adjective,
			stem: (p.stem as string | undefined) ?? p.adjective,
			noun: p.noun,
			gender: p.gender,
			plural: mass ? '' : (p.plural as string),
			mass,
			possessive: p.possessive !== false
		});
	}
	// Every gender has a count noun (the plural and article slots) and a mass noun (the singular without article).
	for (const g of GERMAN_GENDERS) {
		if (!phrases.some((p) => p.gender === g && !p.mass) || !phrases.some((p) => p.gender === g && p.mass))
			return null;
	}
	return { frames, phrases };
}

const VERB_TEXT = ['verb', 'prefix', 'subject', 'finite', 'middle', 'aux', 'pastMiddle', 'participle', 'en', 'hr'];

function parseVerb(v: unknown): GermanVerb | null {
	if (!isObject(v) || !VERB_TEXT.every((k) => isText(v[k])) || typeof v.separable !== 'boolean') return null;
	if (!isText(v.lead) || /[.?!]$/u.test(v.lead)) return null;
	const verb = v as unknown as GermanVerb;
	if (!verb.verb.startsWith(verb.prefix) || !verb.participle.startsWith(verb.prefix)) return null;
	// A separable verb's present form is without its prefix; an inseparable one's begins with it.
	if (verb.separable === verb.finite.startsWith(verb.prefix)) return null;
	return { ...verb };
}

function parseSentence(s: unknown, ids: Set<string>): WordOrderSentence | null {
	if (!isObject(s) || !isText(s.id) || ids.has(s.id)) return null;
	if (!isOneOf(LEVELS, s.level) || !isOneOf(WORD_ORDER_RULES, s.rule)) return null;
	if (!isText(s.en) || !isText(s.hr) || !isOneOf(['.', '?', '!'], s.end)) return null;
	if (!Array.isArray(s.parts) || !s.parts.every(isText)) return null;
	const parts = s.parts as string[];
	const blocks = parts.filter((p) => p !== COMMA);
	const fixed = s.fixed ?? 1;
	if (fixed !== 0 && fixed !== 1) return null;
	// At least two blocks to place; no comma first or last.
	if (blocks.length - fixed < 2 || parts[0] === COMMA || parts[parts.length - 1] === COMMA) return null;
	const accept = s.accept ?? [];
	if (!Array.isArray(accept)) return null;
	const sorted = [...blocks].sort().join('\n');
	for (const a of accept) {
		if (!Array.isArray(a) || !a.every(isText)) return null;
		const other = (a as string[]).filter((p) => p !== COMMA);
		// The same blocks, with the same fixed start.
		if ([...other].sort().join('\n') !== sorted) return null;
		if (fixed === 1 && other[0] !== blocks[0]) return null;
	}
	ids.add(s.id);
	return {
		id: s.id,
		level: s.level,
		rule: s.rule,
		parts,
		accept: accept as string[][],
		fixed,
		end: s.end,
		en: s.en,
		hr: s.hr
	};
}

/** parseGermanDrillData: the German drill data, or null when anything in it is wrong. */
export function parseGermanDrillData(raw: unknown): GermanDrillData | null {
	if (!isObject(raw) || raw.version !== 1 || raw.humanReviewed !== false || raw.language !== 'de') return null;
	if (!isText(raw.license) || typeof raw.attribution !== 'string' || raw.attribution === '') return null;
	const caseFrames = parseCaseFrames(raw.cases);
	const noPlural = wordSet(raw.noPlural);
	const pluralOnly = wordSet(raw.pluralOnly);
	const skip = isObject(raw.skip) ? raw.skip : null;
	const caseSkip = wordSet(skip?.cases);
	const pluralSkip = wordSet(skip?.plurals);
	const adjectives = parseAdjectives(raw.adjectiveEndings);
	const sv = isObject(raw.separableVerbs) ? raw.separableVerbs.verbs : null;
	if (caseFrames === null || noPlural === null || pluralOnly === null || caseSkip === null || pluralSkip === null)
		return null;
	if (adjectives === null || !Array.isArray(sv) || !Array.isArray(raw.wordOrder)) return null;
	const verbs: GermanVerb[] = [];
	for (const v of sv) {
		const verb = parseVerb(v);
		if (verb === null || verbs.some((o) => o.verb === verb.verb)) return null;
		verbs.push(verb);
	}
	const ids = new Set<string>();
	const wordOrder: WordOrderSentence[] = [];
	for (const s of raw.wordOrder) {
		const sentence = parseSentence(s, ids);
		if (sentence === null) return null;
		wordOrder.push(sentence);
	}
	return {
		caseFrames,
		caseSkip,
		noPlural,
		pluralOnly,
		pluralSkip,
		adjectiveFrames: adjectives.frames,
		phrases: adjectives.phrases,
		verbs,
		wordOrder
	};
}

/** loadGermanDrillData: the German drill data for a workspace language, or null (another language, a bad file). */
export async function loadGermanDrillData(language: string): Promise<GermanDrillData | null> {
	if (primaryLanguage(language) !== 'de') return null;
	return parseGermanDrillData((await import('./de.json')).default);
}

/** capitalise: a sentence's first letter in upper case. */
export const capitalise = (s: string): string => s.charAt(0).toUpperCase() + s.slice(1);

/** meaningLanguage: the language of a drill's translations for an interface language: Croatian, else English. */
export const meaningLanguage = (interfaceLanguage: string): 'en' | 'hr' =>
	primaryLanguage(interfaceLanguage) === 'hr' ? 'hr' : 'en';
