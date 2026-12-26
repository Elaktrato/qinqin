// The data of the Malay grammar drills (docs/contracts/drills/README.md, "Grammar drills", Malay): the sentences of the
// `affixes` drill (per verb root, sentences with one gap `___`, the prefixed form that fills it and three forms that do
// not) and the counting words of the `classifiers` drill (penjodoh bilangan, with what each counts) with the nouns they
// count, every counting word a teacher accepts for a noun listed, its usual one first. Written for the project
// (CC BY-SA 4.0) and reviewed by agents acting as teachers of Malaysian Malay (REVIEW-ms.md). A file with a problem is
// never used: the drills then have no items.

import { primaryLanguage } from '#lib/languages/primary.ts';
import { GAP } from './drillData';

/** One sentence of a verb root: the gap's form and three wrong ones. */
export interface AffixFrame {
	sentence: string;
	answer: string;
	wrong: string[];
	/** The sentence in English, shown after the answer. */
	english: string;
}

export interface AffixRoot {
	root: string;
	gloss: string;
	frames: AffixFrame[];
}

export interface Classifier {
	word: string;
	/** What it counts, in English (people, animals, thin flat things). */
	counts: string;
}

export interface CountedNoun {
	noun: string;
	gloss: string;
	/** Every counting word accepted for the noun, its usual one first. */
	classifiers: string[];
}

export interface MalayDrillData {
	/** The roots by their letters lowercased; a root's forms (the answers of its sentences) find it too. */
	roots: Map<string, AffixRoot>;
	classifiers: Classifier[];
	/** The nouns by their letters lowercased. */
	counted: Map<string, CountedNoun>;
}

const MAX_TEXT = 200;
const isText = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '' && v.length <= MAX_TEXT;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const key = (s: string): string => s.trim().toLowerCase();

function parseFrame(raw: unknown): AffixFrame | null {
	if (!isObject(raw) || !isText(raw.sentence) || !isText(raw.answer) || !isText(raw.english)) return null;
	if (raw.sentence.split(GAP).length !== 2 || !Array.isArray(raw.wrong) || raw.wrong.length !== 3) return null;
	if (!raw.wrong.every(isText)) return null;
	const wrong = raw.wrong as string[];
	if (new Set([raw.answer, ...wrong].map(key)).size !== 4) return null;
	return { sentence: raw.sentence, answer: raw.answer, wrong: [...wrong], english: raw.english };
}

function parseRoots(raw: unknown): Map<string, AffixRoot> | null {
	if (!Array.isArray(raw)) return null;
	const out = new Map<string, AffixRoot>();
	const roots: AffixRoot[] = [];
	for (const r of raw) {
		if (!isObject(r) || !isText(r.root) || !isText(r.gloss) || !Array.isArray(r.frames) || r.frames.length === 0)
			return null;
		const frames: AffixFrame[] = [];
		for (const f of r.frames) {
			const frame = parseFrame(f);
			if (frame === null) return null;
			frames.push(frame);
		}
		if (out.has(key(r.root))) return null;
		const root = { root: r.root, gloss: r.gloss, frames };
		out.set(key(r.root), root);
		roots.push(root);
	}
	// A prefixed form finds its root unless it is a root of its own or the form of two roots.
	const forms = new Map<string, AffixRoot | null>();
	for (const root of roots) {
		for (const f of root.frames) {
			const k = key(f.answer);
			if (out.has(k)) continue;
			const seen = forms.get(k);
			forms.set(k, seen === undefined || seen === root ? root : null);
		}
	}
	for (const [k, root] of forms) if (root !== null) out.set(k, root);
	return out;
}

function parseClassifiers(rawList: unknown, rawNouns: unknown): Pick<MalayDrillData, 'classifiers' | 'counted'> | null {
	if (!Array.isArray(rawList) || !Array.isArray(rawNouns)) return null;
	const classifiers: Classifier[] = [];
	const words = new Set<string>();
	const spelled = new Set<string>();
	for (const c of rawList) {
		if (!isObject(c) || !isText(c.word) || !isText(c.counts) || words.has(key(c.word))) return null;
		words.add(key(c.word));
		spelled.add(c.word);
		classifiers.push({ word: c.word, counts: c.counts });
	}
	// A question needs three wrong counting words besides the noun's.
	if (classifiers.length < 4) return null;
	const counted = new Map<string, CountedNoun>();
	for (const n of rawNouns) {
		if (!isObject(n) || !isText(n.noun) || !isText(n.gloss) || !Array.isArray(n.classifiers)) return null;
		const list = n.classifiers;
		// Spelled as the list spells them: the builder and the check compare them as written.
		if (list.length === 0 || !list.every((w) => isText(w) && spelled.has(w))) return null;
		if (new Set(list.map((w) => key(w as string))).size !== list.length || counted.has(key(n.noun))) return null;
		counted.set(key(n.noun), { noun: n.noun, gloss: n.gloss, classifiers: list as string[] });
	}
	return { classifiers, counted };
}

/** parseMalayDrills: the Malay drill data file, or null when anything in it is wrong. */
export function parseMalayDrills(raw: unknown): MalayDrillData | null {
	if (!isObject(raw) || raw.version !== 1 || raw.humanReviewed !== false || raw.language !== 'ms') return null;
	if (!isText(raw.license) || typeof raw.attribution !== 'string' || raw.attribution === '') return null;
	const roots = parseRoots(raw.affixes);
	const counting = parseClassifiers(raw.classifiers, raw.counted);
	if (roots === null || counting === null) return null;
	return { roots, ...counting };
}

/** loadMalayDrills: the Malay drill data for a workspace language, or null for another language. */
export async function loadMalayDrills(language: string): Promise<MalayDrillData | null> {
	if (primaryLanguage(language) !== 'ms') return null;
	return parseMalayDrills((await import('./ms.json')).default);
}
