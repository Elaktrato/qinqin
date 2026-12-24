// The data of the Korean drills (Korean plan K19; docs/contracts/drills/README.md, "Grammar drills"): the particle
// drill's short frames (`{n}` the noun with its blank: 누가 왔어요? — {n} 왔어요.), each with the function its blank asks
// (subject 이/가, topic 은/는, object 을/를), the functions never offered as wrong there because the frame allows them
// too (오늘은 시간은 없어요, a contrast), and the nouns it is asked with; the verbs and adjectives of the polite-form
// drill with their class and their polite present and past (checked against the class's rule, politeForms/conjugate.ts),
// and the other common verbs whose real forms are never offered as wrong (나다: 나요, 났어요 are no mistake for 낫다);
// the counters of the number drill with the system they take (native 한 개, Sino-Korean 삼 층) and the numbers asked.
// Written for the project (CC BY-SA 4.0), REVIEW-ko.md. A file with a problem is never used: the drills then have no items.

import { primaryLanguage } from '#lib/languages/primary.ts';
import { hasBatchim, isHangulSyllable } from '#lib/languages/hangul.ts';
import { politeForm, VERB_CLASSES, type VerbClass } from '../politeForms/conjugate';

/** The noun slot of a particle frame. */
export const NOUN_SLOT = '{n}';

export const PARTICLE_ROLES = ['subject', 'topic', 'object'] as const;
export type ParticleRole = (typeof PARTICLE_ROLES)[number];

/** Each function's particle after a final consonant and after a vowel. */
export const PARTICLES: Readonly<Record<ParticleRole, { batchim: string; vowel: string }>> = Object.freeze({
	subject: { batchim: '이', vowel: '가' },
	topic: { batchim: '은', vowel: '는' },
	object: { batchim: '을', vowel: '를' }
});

/** particleFor: the particle of a function after a noun (책이, 사과가; 물을, by the noun's final consonant). */
export const particleFor = (role: ParticleRole, noun: string): string =>
	hasBatchim(noun) ? PARTICLES[role].batchim : PARTICLES[role].vowel;

export interface ParticleFrame {
	id: string;
	role: ParticleRole;
	/** The text before and after the noun with its blank. */
	before: string;
	after: string;
	/** The other functions not offered as wrong choices, because the frame allows them too. */
	notOffered: ParticleRole[];
	nouns: string[];
}

export interface KoreanVerb {
	verb: string;
	class: VerbClass;
	kind: 'verb' | 'adjective';
	present: string;
	past: string;
}

export type NumberSystem = 'native' | 'sino';

export interface KoreanCounter {
	counter: string;
	system: NumberSystem;
	/** A word shown before the number for its context (사과 3개, 지하철로 5분), or ''. */
	context: string;
	numbers: number[];
}

export interface KoreanDrillData {
	language: 'ko';
	particles: ParticleFrame[];
	verbs: KoreanVerb[];
	/** The polite present and past of the other verbs (regular ones): real Korean, so never a wrong choice. */
	otherVerbForms: string[];
	counters: KoreanCounter[];
}

const MAX_TEXT = 200;
const isText = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '' && v.length <= MAX_TEXT;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
/** A word of Hangul syllables only (the item keys hold it, so no space). */
const isHangulWord = (v: unknown): v is string =>
	typeof v === 'string' && v !== '' && v.length <= 20 && [...v].every(isHangulSyllable);
const ID = /^[a-z][a-z0-9]*(-[a-z0-9]+)*$/u;

function parseFrame(v: unknown): ParticleFrame | null {
	if (!isObject(v) || typeof v.id !== 'string' || !ID.test(v.id) || !isText(v.text)) return null;
	if (!PARTICLE_ROLES.includes(v.role as ParticleRole)) return null;
	const at = v.text.indexOf(NOUN_SLOT);
	if (at < 0 || v.text.indexOf(NOUN_SLOT, at + 1) >= 0) return null;
	if (!Array.isArray(v.nouns) || v.nouns.length === 0 || !v.nouns.every(isHangulWord)) return null;
	if (new Set(v.nouns).size !== v.nouns.length) return null;
	const notOffered = v.notOffered === undefined ? [] : v.notOffered;
	if (!Array.isArray(notOffered) || new Set(notOffered).size !== notOffered.length) return null;
	// Only another function, and one at most: the blank keeps its two forms and at least one other function's.
	if (notOffered.length > 1 || !notOffered.every((r) => PARTICLE_ROLES.includes(r) && r !== v.role)) return null;
	return {
		id: v.id,
		role: v.role as ParticleRole,
		before: v.text.slice(0, at),
		after: v.text.slice(at + NOUN_SLOT.length),
		notOffered: [...(notOffered as ParticleRole[])],
		nouns: [...(v.nouns as string[])]
	};
}

function parseVerb(v: unknown): KoreanVerb | null {
	if (!isObject(v) || !isHangulWord(v.verb) || !VERB_CLASSES.includes(v.class as VerbClass)) return null;
	if (v.kind !== 'verb' && v.kind !== 'adjective') return null;
	const cls = v.class as VerbClass;
	// The forms written in the file must be the ones the class's rule makes: a wrong class or a typo is a problem.
	if (v.present !== politeForm(v.verb, cls, 'present') || v.past !== politeForm(v.verb, cls, 'past')) return null;
	return { verb: v.verb, class: cls, kind: v.kind, present: v.present as string, past: v.past as string };
}

/** The polite forms of the other verbs (each a regular verb), or null. */
function parseOtherVerbs(v: unknown): string[] | null {
	if (!Array.isArray(v) || new Set(v).size !== v.length || !v.every(isHangulWord)) return null;
	const out: string[] = [];
	for (const verb of v) {
		const present = politeForm(verb, 'regular', 'present');
		const past = politeForm(verb, 'regular', 'past');
		if (present === null || past === null) return null;
		out.push(present, past);
	}
	return out;
}

/** A number both systems read (native Korean numbers stop at 99). */
const isNumber = (n: unknown): n is number => typeof n === 'number' && Number.isInteger(n) && n >= 1 && n <= 99;

function parseCounter(v: unknown): KoreanCounter | null {
	if (!isObject(v) || !isHangulWord(v.counter) || (v.system !== 'native' && v.system !== 'sino')) return null;
	const system = v.system;
	const context = v.context === undefined ? '' : v.context;
	if (context !== '' && !isHangulWord(context)) return null;
	if (!Array.isArray(v.numbers) || v.numbers.length === 0 || !v.numbers.every(isNumber)) return null;
	if (new Set(v.numbers).size !== v.numbers.length) return null;
	// The months are 1 to 12.
	if (v.counter === '월' && v.numbers.some((n) => (n as number) > 12)) return null;
	return { counter: v.counter, system, context: context as string, numbers: [...(v.numbers as number[])] };
}

function parseAll<T>(v: unknown, parse: (x: unknown) => T | null, key: (x: T) => string): T[] | null {
	if (!Array.isArray(v) || v.length === 0) return null;
	const out: T[] = [];
	const seen = new Set<string>();
	for (const x of v) {
		const parsed = parse(x);
		if (parsed === null || seen.has(key(parsed))) return null;
		seen.add(key(parsed));
		out.push(parsed);
	}
	return out;
}

/** parseKoreanDrillData: the Korean drill data, or null when anything in it is not as described above. */
export function parseKoreanDrillData(raw: unknown): KoreanDrillData | null {
	if (!isObject(raw) || raw.language !== 'ko') return null;
	const particles = parseAll(raw.particles, parseFrame, (f) => f.id);
	const verbs = parseAll(raw.verbs, parseVerb, (v) => v.verb);
	const otherVerbForms = parseOtherVerbs(raw.otherVerbs === undefined ? [] : raw.otherVerbs);
	const counters = parseAll(raw.numbers, parseCounter, (c) => c.counter);
	if (particles === null || verbs === null || otherVerbForms === null || counters === null) return null;
	return { language: 'ko', particles, verbs, otherVerbForms, counters };
}

/** loadKoreanDrillData: the Korean drills' data for a workspace language (its primary subtag ko), or null. */
export async function loadKoreanDrillData(language: string): Promise<KoreanDrillData | null> {
	const primary = primaryLanguage(language);
	if (primary !== 'ko') return null;
	return parseKoreanDrillData((await import('./ko.json')).default);
}
