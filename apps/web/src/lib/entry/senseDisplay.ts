// The sense display rule: the order an entry's senses are shown in, and
// which are folded behind "more". Contract: docs/contracts/senses/display.json;
// the server's lexicon.DisplaySenses implements the same rule (the one gloss
// of starter sets, frequency lists and search hits). Stored senses are never
// reordered: picture mappings and cross-references count them as stored.

import { noteLabels, strongerRude, type RudeMark } from './glossLabels';

export type { RudeMark } from './glossLabels';
export {
	DEROGATORY_LABEL_WORDS,
	DIMINUTIVE_WORDS,
	EUPHEMISM_WORDS,
	NEGATION_WORDS,
	NOT_LABEL_WORDS,
	QUALIFIER_WORDS,
	SLUR_LABEL_WORDS,
	VULGAR_LABEL_WORDS
} from './glossLabels';

export type SenseClass = 'short' | 'everyday' | 'minor' | 'sensitive';
export type SenseMark = RudeMark | 'sl';

/**
 * One sense as a dictionary gives it; tags and glosses, the dictionary it comes from (absent: one dictionary) and the
 * language of its glosses (absent: English).
 */
export interface SenseLike {
	dictionaryId?: number;
	glossLanguage?: string;
	tags?: readonly string[];
	glosses: readonly string[];
}

/** One display unit: glosses of the stored sense `sense` (an index into the input) that share a class. */
export interface SenseUnit {
	sense: number;
	class: SenseClass;
	/** A sensitive unit's rude mark (slur, vulg, derog); `sl` on a slang sense's unit, which keeps its place (#789); else null. */
	mark: SenseMark | null;
	folded: boolean;
	glosses: string[];
}

/**
 * Whole words (any case) that mark a gloss vulgar where the dictionary left it unmarked, by the gloss language (a
 * sense's glossLanguage; absent reads as English; another language has none, #799: German "dick" is "thick"): `always`
 * for every dictionary, `topic` (words naming a topic, not a register) only for a dictionary that does not label its
 * rude senses itself (no `labelled` tag: pénis, prostituta are neutral in the Wiktionary packs).
 */
export const EXPLICIT_WORDS: Readonly<Record<string, { always: readonly string[]; topic: readonly string[] }>> = {
	en: {
		always: ['fuck', 'fucking', 'fucked', 'fucker', 'cunt', 'dick', 'whore', 'whores', 'slut', 'sluts'],
		topic: [
			'penis',
			'vagina',
			'testicles',
			'prostitute',
			'prostitutes',
			'prostitution',
			'porn',
			'porno',
			'pornographic',
			'pornography',
			'lewd',
			'masturbate',
			'masturbation'
		]
	},
	de: {
		always: [
			'ficken',
			'fickt',
			'fickte',
			'gefickt',
			'Fotze',
			'Fotzen',
			'Möse',
			'Wichser',
			'Nutte',
			'Nutten',
			'Schlampe',
			'Schlampen',
			'Hurensohn',
			'Schwuchtel'
		],
		topic: [
			'Prostituierte',
			'Prostituierter',
			'Hure',
			'Huren',
			'Porno',
			'Pornos',
			'pornografisch',
			'pornographisch',
			'Pornografie',
			'Pornographie'
		]
	}
};

/** Characters that mark a gloss vulgar wherever they appear (草 cào "variant of 肏"). */
export const VULGAR_CHARACTERS = ['肏', '屄', '屌'] as const;

/** First-gloss prefixes (any case) of a CC-CEDICT line that is not an everyday meaning (书 "abbr. for 書經"). */
export const MINOR_PREFIXES = [
	'surname ',
	'japanese surname',
	'abbr. for',
	'abbr. of',
	'short for',
	'short name for',
	'variant of',
	'old variant of',
	'(old) variant of',
	'archaic variant of',
	'(archaic) variant of',
	'(old) contracted variant of',
	'euphemistic variant of',
	'erhua variant of',
	'see ',
	'also written',
	'used in',
	'(archaic)',
	'(old)',
	'(classical)',
	'old name for'
] as const;

/** JMdict sense tags of a minor sense (abbr is not one: 電話's "telephone (device)"). */
export const MINOR_TAGS = ['arch', 'obs', 'rare', 'dated', 'surname'] as const;

/** The sense tag prefix naming a reading a sense belongs to ("reading:hē"); untagged senses fit every reading. */
export const TAG_READING = 'reading:';

/** The sense tag of a short sense (#373, a glosses-json dictionary's line): the one gloss of a list, in its place in the dictionary order (#503); never a chip. */
export const TAG_SHORT = 'short';

/** The sense tag of a dictionary that labels its rude senses itself (a manifest's rudeLabels, #799): only the `always` explicit words read it; never a chip. */
export const TAG_LABELLED = 'labelled';

/** The sense tag prefix naming an opposite of the sense ("ant:暑い", a JMdict <ant>; #276): shown in the word map, never as a chip. */
export const TAG_ANTONYM = 'ant:';

/** minorGloss: the gloss starts with a minor prefix, ignoring case. */
export function minorGloss(gloss: string): boolean {
	const lower = gloss.toLowerCase();
	return MINOR_PREFIXES.some((p) => lower.startsWith(p));
}

function minorSense(sense: SenseLike): boolean {
	if ((sense.tags ?? []).some((t) => (MINOR_TAGS as readonly string[]).includes(t))) return true;
	const first = sense.glosses[0];
	return first !== undefined && minorGloss(first);
}

/** readingKey: how a pin and a reading tag compare: lower case, no white space or apostrophes. */
function readingKey(reading: string): string {
	return reading.replace(/[\s'’]/gu, '').toLowerCase();
}

function ofReading(sense: SenseLike, key: string): boolean {
	const readings = (sense.tags ?? []).filter((t) => t.startsWith(TAG_READING));
	return readings.length === 0 || readings.some((t) => readingKey(t.slice(TAG_READING.length)) === key);
}

/** fitsReading: the sense belongs to the pinned reading, or to every reading (it names none). */
export function fitsReading(sense: SenseLike, pinned: string): boolean {
	return ofReading(sense, readingKey(pinned));
}

// ASCII word boundaries, as the server's Go regexp: \b in a non-unicode JavaScript RegExp is ASCII too.
const wordsRegExp = (words: readonly string[]) => new RegExp(`\\b(?:${words.join('|')})\\b`, 'i');
const EXPLICIT = new Map(
	Object.entries(EXPLICIT_WORDS).map(([lang, l]) => [
		lang,
		{ always: wordsRegExp(l.always), all: wordsRegExp([...l.always, ...l.topic]) }
	])
);

/** explicit: the gloss has an explicit word of its language's list (topic words only for an unlabelled dictionary). */
function explicit(sense: SenseLike, gloss: string): boolean {
	const res = EXPLICIT.get(sense.glossLanguage || 'en');
	if (res === undefined) return false;
	return ((sense.tags ?? []).includes(TAG_LABELLED) ? res.always : res.all).test(gloss);
}

/** JMdict sense tags that mark every gloss of their sense rude; SLANG_TAGS label a sense slang, in place (#789). */
const TAG_MARKS: Record<string, RudeMark> = { vulg: 'vulg', derog: 'derog' };
const SLANG_TAGS = ['sl', 'net-sl', 'm-sl'];
/** JMdict sense tags of a euphemism: the explicit words stay off. */
const EUPH_TAGS = ['euph'];

/** rudeMark: whether a mark is rude (slur, vulg, derog), a sensitive unit's. */
export function rudeMark(mark: SenseMark | null): mark is RudeMark {
	return mark === 'slur' || mark === 'vulg' || mark === 'derog';
}

/**
 * glossRudeMark: the rude mark of a gloss of `sense` (the server's glossMark): the strongest of its sense's tags' marks
 * and its labels' (glossLabels.ts); only when neither gives one and nothing calls it a euphemism, vulg for an explicit
 * word or a vulgar character (#789: a label decides over the explicit words).
 */
export function glossRudeMark(sense: SenseLike, gloss: string): RudeMark | null {
	const tags = sense.tags ?? [];
	let mark: RudeMark | null = null;
	for (const tag of tags) mark = strongerRude(mark, TAG_MARKS[tag] ?? null);
	const labels = noteLabels(gloss);
	mark = strongerRude(mark, labels.mark);
	if (mark !== null || labels.named || labels.euphemism || tags.some((t) => EUPH_TAGS.includes(t))) return mark;
	return explicit(sense, gloss) || VULGAR_CHARACTERS.some((c) => gloss.includes(c)) ? 'vulg' : null;
}

/**
 * displaySenses: with a pinned reading, only the senses of that reading (and
 * those of every reading) count, unless none of them has a gloss. Each
 * sense's glosses that are not rude are an everyday unit (short for a sense
 * tagged `short`, #373; minor for a minor sense; marked `sl` for a sense
 * tagged slang, in place, #789), then its rude glosses a sensitive unit
 * (their strongest mark). Units go dictionary by dictionary,
 * in the order each dictionary's first sense comes (the caller puts the
 * person's order first, #503): its everyday and short units in sense order,
 * then its minor units; every sensitive unit after all of them, in the same
 * dictionary order. Sensitive units are folded unless they are all there is;
 * nothing else folds.
 */
export function displaySenses(senses: readonly SenseLike[], pinned?: string): SenseUnit[] {
	const key = readingKey(pinned ?? '');
	const pin = key !== '' && senses.some((s) => s.glosses.length > 0 && ofReading(s, key));
	// One bucket per dictionary, in the order of its first sense.
	const buckets = new Map<number | undefined, { plain: SenseUnit[]; minor: SenseUnit[]; sensitive: SenseUnit[] }>();
	senses.forEach((sense, i) => {
		if (pin && !ofReading(sense, key)) return;
		let bucket = buckets.get(sense.dictionaryId);
		if (bucket === undefined) {
			bucket = { plain: [], minor: [], sensitive: [] };
			buckets.set(sense.dictionaryId, bucket);
		}
		const cls: SenseClass = (sense.tags ?? []).includes(TAG_SHORT)
			? 'short'
			: minorSense(sense)
				? 'minor'
				: 'everyday';
		const slang = (sense.tags ?? []).some((t) => SLANG_TAGS.includes(t));
		const plain: SenseUnit = { sense: i, class: cls, mark: slang ? 'sl' : null, folded: false, glosses: [] };
		const rude: string[] = [];
		let rudest: RudeMark | null = null;
		for (const gloss of sense.glosses) {
			const mark = glossRudeMark(sense, gloss);
			if (mark === null) {
				plain.glosses.push(gloss);
			} else {
				rudest = strongerRude(rudest, mark);
				rude.push(gloss);
			}
		}
		if (plain.glosses.length > 0) (plain.class === 'minor' ? bucket.minor : bucket.plain).push(plain);
		if (rude.length > 0)
			bucket.sensitive.push({ sense: i, class: 'sensitive', mark: rudest, folded: false, glosses: rude });
	});
	const out: SenseUnit[] = [];
	const sensitive: SenseUnit[] = [];
	for (const bucket of buckets.values()) {
		out.push(...bucket.plain, ...bucket.minor);
		sensitive.push(...bucket.sensitive);
	}
	if (out.length > 0) for (const unit of sensitive) unit.folded = true;
	return [...out, ...sensitive];
}

/**
 * displayGloss: the one gloss of a list (pinned as in displaySenses): the first gloss of the first short unit (#373),
 * else of the first everyday unit, else of the first minor unit, else of the first unit; '' without one.
 */
export function displayGloss(senses: readonly SenseLike[], pinned?: string): string {
	const units = displaySenses(senses, pinned);
	const unit =
		units.find((u) => u.class === 'short') ??
		units.find((u) => u.class === 'everyday') ??
		units.find((u) => u.class === 'minor') ??
		units[0];
	return unit?.glosses[0] ?? '';
}
