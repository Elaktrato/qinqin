// The lemmatizer engine (docs/contracts/lemma/README.md), ported from server/internal/lemma for the Reader popup's
// offline match (#455): it decodes a rule table exactly as strictly as the server (one JSON object, no duplicate
// and no unknown key, every limit) and deinflects a surface by chained suffix rewrites gated by word class, with the
// same candidate bound and work budget, counted unit for unit. The contract's deinflect.json, budget.json and
// parse.json check it (lemma.test.ts). A jamo table (format 3, Korean) runs on Hangul taken apart into jamo (jamo.ts).

import { compose, decompose } from './jamo';

export const FORMAT = 3;
export const MAX_CANDIDATES = 64;
export const MAX_WORK = 4096;
export const MAX_GROWTH = 64;

const LIMITS = {
	rules: 1024,
	classes: 64,
	classTags: 256,
	compounds: 64,
	in: 64,
	keepWhole: 2048,
	posHints: 64,
	nameRunes: 32,
	affixRunes: 32,
	reasonRunes: 64,
	predDepth: 4,
	notSuffix: 256,
	minRunes: 64,
	predChildren: 16,
	tableNotSuffix: 4096,
	tablePredNodes: 4096
};

export interface Pred {
	minRunes?: number;
	notOnly?: string;
	/** Format 3: the stem's last code point is in this script. */
	lastIn?: string;
	notSuffix?: string[];
	allOf?: Pred[];
	anyOf?: Pred[];
}

export interface LemmaClass {
	tags?: string[];
	prefixes?: string[];
	any?: boolean;
}

export interface Compound {
	suffix: string;
	class: string;
	stem?: Pred;
}

export interface Hints {
	expressionPos?: string[];
	particlePos?: string[];
	readingScript?: string;
	readingType?: string;
	keepWhole?: string[];
}

export interface Rule {
	from: string;
	to: string;
	reason: string;
	in?: string[];
	out: string;
	match?: string;
	stem?: Pred;
	chainOnly?: boolean;
}

export interface Candidate {
	form: string;
	/** The inflection chain in application order: the rule applied to the surface first. */
	reasons: string[];
	/** The word class the form must have (classMatches). */
	class: string;
}

const runes = (s: string): number => {
	let n = 0;
	for (const _ of s) n++;
	return n;
};

const SCRIPTS: Record<string, (ch: string) => boolean> = {
	kana: (ch) => ch === 'ー' || /\p{Script=Hiragana}|\p{Script=Katakana}/u.test(ch),
	hiragana: (ch) => /\p{Script=Hiragana}/u.test(ch),
	katakana: (ch) => ch === 'ー' || /\p{Script=Katakana}/u.test(ch),
	han: (ch) => /\p{Script=Han}/u.test(ch),
	latin: (ch) => /\p{Script=Latin}/u.test(ch),
	// Format 3: the conjoining vowels and final consonants of a jamo table's decomposed text.
	'jamo-vowel': (ch) => ch >= '\u1161' && ch <= '\u1175',
	'jamo-final': (ch) => ch >= '\u11a8' && ch <= '\u11c2'
};

const FORMAT3_SCRIPTS = new Set(['jamo-vowel', 'jamo-final']);

/** newer: p or a predicate in it uses what format 3 added. */
const newer = (p: Pred | undefined): boolean =>
	p !== undefined &&
	(p.lastIn !== undefined ||
		FORMAT3_SCRIPTS.has(p.notOnly ?? '') ||
		(p.allOf ?? []).some(newer) ||
		(p.anyOf ?? []).some(newer));

/** decomposedPred: p with its notSuffix entries taken apart into jamo (a jamo table's rule predicates). */
function decomposedPred(p: Pred): Pred {
	const q: Pred = { ...p };
	if (p.notSuffix) q.notSuffix = p.notSuffix.map(decompose);
	if (p.allOf) q.allOf = p.allOf.map(decomposedPred);
	if (p.anyOf) q.anyOf = p.anyOf.map(decomposedPred);
	return q;
}

/** inScript: s is non-empty and every code point is in the script (an engine script name; unknown: false). */
export function inScript(script: string, s: string): boolean {
	const test = SCRIPTS[script];
	if (test === undefined || s === '') return false;
	for (const ch of s) if (!test(ch)) return false;
	return true;
}

const scanCost = (n: number): number => Math.floor((n + 7) / 8);

/** A work budget (one Deinflect call, or a lookup window's compound checks). */
export class Work {
	used = 0;
	out = false;
	constructor(readonly max: number) {}
	spend(n: number): boolean {
		if (this.used + n > this.max) {
			this.out = true;
			return false;
		}
		this.used += n;
		return true;
	}
}

function holds(p: Pred, stem: string, b: Work): boolean {
	if ((p.minRunes ?? 0) > 0) {
		const min = p.minRunes!;
		let n = 0;
		for (const _ of stem) {
			if (n === min) break;
			n++;
		}
		if (!b.spend(1 + scanCost(n)) || n < min) return false;
	}
	if (p.notOnly) {
		const test = SCRIPTS[p.notOnly];
		let n = 0;
		let outside = false;
		for (const ch of stem) {
			n++;
			if (!test(ch)) {
				outside = true;
				break;
			}
		}
		if (!b.spend(1 + scanCost(n)) || !outside) return false;
	}
	if (p.lastIn) {
		const last = [...stem].at(-1);
		if (!b.spend(1 + scanCost(last === undefined ? 0 : 1)) || last === undefined || !SCRIPTS[p.lastIn](last))
			return false;
	}
	for (const s of p.notSuffix ?? []) {
		if (!b.spend(1 + scanCost(runes(s))) || stem.endsWith(s)) return false;
	}
	for (const q of p.allOf ?? []) if (!holds(q, stem, b)) return false;
	if ((p.anyOf ?? []).length === 0) return true;
	for (const q of p.anyOf!) {
		if (holds(q, stem, b)) return true;
		if (b.out) return false;
	}
	return false;
}

class LemmaError extends Error {}

function refuse(why: string): never {
	throw new LemmaError(`lemma: ${why}`);
}

// --- strict decoding ---

/** noDuplicateKeys: refuses a key named twice in one object of the JSON text (JSON.parse keeps the last). */
function noDuplicateKeys(text: string): void {
	const stack: { object: boolean; keys: Set<string>; expectKey: boolean }[] = [];
	let i = 0;
	while (i < text.length) {
		const c = text[i];
		if (c === '"') {
			let j = i + 1;
			while (j < text.length && text[j] !== '"') j += text[j] === '\\' ? 2 : 1;
			const top = stack.at(-1);
			if (top?.object && top.expectKey) {
				const key = JSON.parse(text.slice(i, j + 1)) as string;
				if (top.keys.has(key)) refuse(`duplicate key ${JSON.stringify(key)}`);
				top.keys.add(key);
				top.expectKey = false;
			}
			i = j + 1;
			continue;
		}
		if (c === '{' || c === '[') stack.push({ object: c === '{', keys: new Set(), expectKey: c === '{' });
		else if (c === '}' || c === ']') stack.pop();
		else if (c === ',') {
			const top = stack.at(-1);
			if (top?.object) top.expectKey = true;
		}
		i++;
	}
}

const isObj = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const isStrList = (v: unknown): v is string[] => Array.isArray(v) && v.every((x) => typeof x === 'string');

function keysOnly(v: Record<string, unknown>, allowed: readonly string[], where: string): void {
	for (const k of Object.keys(v)) if (!allowed.includes(k)) refuse(`${where}: unknown field ${JSON.stringify(k)}`);
}

function str(v: unknown, where: string): string {
	if (v === undefined || v === null) return '';
	if (typeof v !== 'string') refuse(`${where}: not a string`);
	return v;
}

function strList(v: unknown, where: string): string[] | undefined {
	if (v === undefined || v === null) return undefined;
	if (!isStrList(v)) refuse(`${where}: not a list of strings`);
	return v;
}

function int(v: unknown, where: string): number {
	if (v === undefined || v === null) return 0;
	if (typeof v !== 'number' || !Number.isInteger(v)) refuse(`${where}: not an integer`);
	return v;
}

function decodePred(v: unknown, where: string): Pred {
	if (!isObj(v)) refuse(`${where}: not an object`);
	keysOnly(v, ['minRunes', 'notOnly', 'lastIn', 'notSuffix', 'allOf', 'anyOf'], where);
	const p: Pred = {};
	const min = int(v.minRunes, where);
	if (min !== 0) p.minRunes = min;
	const notOnly = str(v.notOnly, where);
	if (notOnly !== '') p.notOnly = notOnly;
	const lastIn = str(v.lastIn, where);
	if (lastIn !== '') p.lastIn = lastIn;
	const notSuffix = strList(v.notSuffix, where);
	if (notSuffix?.length) p.notSuffix = notSuffix;
	for (const k of ['allOf', 'anyOf'] as const) {
		const list = v[k];
		if (list === undefined || list === null) continue;
		if (!Array.isArray(list)) refuse(`${where}: ${k} not a list`);
		if (list.length > 0) p[k] = list.map((x) => decodePred(x, where));
	}
	return p;
}

function validatePred(p: Pred, depth: number): void {
	if (depth > LIMITS.predDepth) refuse(`stem predicate nested deeper than ${LIMITS.predDepth}`);
	if ((p.minRunes ?? 0) < 0 || (p.minRunes ?? 0) > LIMITS.minRunes) refuse('stem predicate minRunes out of range');
	if ((p.allOf ?? []).length > LIMITS.predChildren || (p.anyOf ?? []).length > LIMITS.predChildren)
		refuse('too many predicate children');
	if ((p.notSuffix ?? []).length > LIMITS.notSuffix) refuse('too many notSuffix entries');
	for (const s of p.notSuffix ?? []) if (runes(s) > LIMITS.affixRunes) refuse('notSuffix entry too long');
	if (!p.minRunes && !p.notOnly && !p.lastIn && !p.notSuffix?.length && !p.allOf?.length && !p.anyOf?.length)
		refuse('empty stem predicate');
	if (p.notOnly && SCRIPTS[p.notOnly] === undefined) refuse(`unknown script ${JSON.stringify(p.notOnly)}`);
	if (p.lastIn && SCRIPTS[p.lastIn] === undefined) refuse(`unknown script ${JSON.stringify(p.lastIn)}`);
	for (const q of [...(p.allOf ?? []), ...(p.anyOf ?? [])]) validatePred(q, depth + 1);
}

const LANGUAGE = /^[a-z]{2,3}(-[a-z0-9]{2,8}){0,2}$/;

/** A rule table, decoded and validated. */
export class LemmaTable {
	readonly format: number;
	readonly language: string;
	readonly version: string;
	readonly maxDepth: number;
	readonly classes: Map<string, LemmaClass>;
	readonly compounds: Compound[];
	readonly hints: Hints;
	readonly rules: Rule[];
	/** Format 3: the rules run on Hangul taken apart into conjoining jamo (Korean). */
	readonly jamo: boolean;
	/** The rules as the engine runs them: a jamo table's From, To and notSuffix entries decomposed. */
	readonly #run: Rule[];
	readonly #byLast = new Map<string, number[]>();
	readonly #in: Set<string>[];
	readonly #fromRunes: number[];
	readonly #toRunes: number[];

	private constructor(raw: Record<string, unknown>) {
		keysOnly(
			raw,
			['format', 'language', 'version', 'maxDepth', 'classes', 'compounds', 'hints', 'rules', 'jamo'],
			'table'
		);
		if (raw.jamo !== undefined && raw.jamo !== null && typeof raw.jamo !== 'boolean') refuse('jamo');
		this.jamo = raw.jamo === true;
		this.format = int(raw.format, 'format');
		this.language = str(raw.language, 'language');
		this.version = str(raw.version, 'version');
		this.maxDepth = int(raw.maxDepth, 'maxDepth');
		this.classes = new Map();
		if (raw.classes !== undefined && raw.classes !== null) {
			if (!isObj(raw.classes)) refuse('classes: not an object');
			for (const [name, c] of Object.entries(raw.classes)) {
				if (!isObj(c)) refuse(`class ${name}: not an object`);
				keysOnly(c, ['tags', 'prefixes', 'any'], `class ${name}`);
				if (c.any !== undefined && c.any !== null && typeof c.any !== 'boolean') refuse(`class ${name}: any`);
				this.classes.set(name, {
					tags: strList(c.tags, name),
					prefixes: strList(c.prefixes, name),
					any: c.any === true
				});
			}
		}
		const compounds = raw.compounds ?? [];
		if (compounds !== null && !Array.isArray(compounds)) refuse('compounds: not a list');
		this.compounds = ((compounds ?? []) as unknown[]).map((c) => {
			if (!isObj(c)) refuse('compound: not an object');
			keysOnly(c, ['suffix', 'class', 'stem'], 'compound');
			const out: Compound = { suffix: str(c.suffix, 'compound'), class: str(c.class, 'compound') };
			if (c.stem !== undefined && c.stem !== null) out.stem = decodePred(c.stem, 'compound stem');
			return out;
		});
		const hints = raw.hints ?? {};
		if (!isObj(hints)) refuse('hints: not an object');
		keysOnly(hints, ['expressionPos', 'particlePos', 'readingScript', 'readingType', 'keepWhole'], 'hints');
		this.hints = {
			expressionPos: strList(hints.expressionPos, 'hints') ?? [],
			particlePos: strList(hints.particlePos, 'hints') ?? [],
			readingScript: str(hints.readingScript, 'hints'),
			readingType: str(hints.readingType, 'hints'),
			keepWhole: strList(hints.keepWhole, 'hints') ?? []
		};
		const rules = raw.rules ?? [];
		if (!Array.isArray(rules)) refuse('rules: not a list');
		this.rules = (rules as unknown[]).map((r, i) => {
			if (!isObj(r)) refuse(`rule ${i}: not an object`);
			keysOnly(r, ['from', 'to', 'reason', 'in', 'out', 'match', 'stem', 'chainOnly'], `rule ${i}`);
			if (r.chainOnly !== undefined && r.chainOnly !== null && typeof r.chainOnly !== 'boolean')
				refuse(`rule ${i}: chainOnly`);
			const out: Rule = {
				from: str(r.from, `rule ${i}`),
				to: str(r.to, `rule ${i}`),
				reason: str(r.reason, `rule ${i}`),
				out: str(r.out, `rule ${i}`)
			};
			const inList = strList(r.in, `rule ${i}`);
			if (inList?.length) out.in = inList;
			const match = str(r.match, `rule ${i}`);
			if (match !== '') out.match = match;
			if (r.stem !== undefined && r.stem !== null) out.stem = decodePred(r.stem, `rule ${i} stem`);
			if (r.chainOnly === true) out.chainOnly = true;
			return out;
		});
		this.#validate();
		this.#run = this.jamo
			? this.rules.map((r) => ({
					...r,
					from: decompose(r.from),
					to: decompose(r.to),
					...(r.stem ? { stem: decomposedPred(r.stem) } : {})
				}))
			: this.rules;
		this.#in = this.#run.map((r) => new Set(r.in ?? []));
		this.#fromRunes = this.#run.map((r) => runes(r.from));
		this.#toRunes = this.#run.map((r) => runes(r.to));
		this.#run.forEach((r, i) => {
			const last = [...r.from].at(-1);
			if (last === undefined) return;
			const list = this.#byLast.get(last);
			if (list) list.push(i);
			else this.#byLast.set(last, [i]);
		});
	}

	/** parse decodes a table file: exactly one JSON object, no duplicate key, no unknown key, every limit. */
	static parse(text: string): LemmaTable {
		let raw: unknown;
		try {
			raw = JSON.parse(text);
		} catch {
			// A second value or garbage after the object, or no JSON at all.
			refuse(text.trim().startsWith('{') ? 'trailing data after the table' : 'not JSON');
		}
		if (!isObj(raw)) refuse('not an object');
		noDuplicateKeys(text);
		return new LemmaTable(raw);
	}

	#validate(): void {
		const h = this.hints;
		if (this.format < 1 || this.format > FORMAT) refuse(`format ${this.format}, want 1..${FORMAT}`);
		if (h.keepWhole!.includes('')) refuse('hints: empty keepWhole entry');
		if (this.format < 2 && (h.keepWhole!.length > 0 || this.rules.some((r) => r.chainOnly)))
			refuse('keepWhole and chainOnly need format 2');
		if (
			this.format < 3 &&
			(this.jamo || this.rules.some((r) => newer(r.stem)) || this.compounds.some((c) => newer(c.stem)))
		)
			refuse('jamo, lastIn and the jamo scripts need format 3');
		if (this.language === '') refuse('no language');
		if (!LANGUAGE.test(this.language)) refuse(`language ${JSON.stringify(this.language)}`);
		if (this.maxDepth < 1 || this.maxDepth > 8) refuse(`maxDepth ${this.maxDepth} outside 1..8`);
		const longer = (s: string | undefined, n: number) => runes(s ?? '') > n;
		if (longer(this.version, LIMITS.reasonRunes)) refuse('version too long');
		if (this.rules.length > LIMITS.rules) refuse('too many rules');
		if (this.classes.size > LIMITS.classes) refuse('too many classes');
		if (this.compounds.length > LIMITS.compounds) refuse('too many compounds');
		if (h.keepWhole!.length > LIMITS.keepWhole) refuse('too many keepWhole entries');
		if (h.expressionPos!.length > LIMITS.posHints || h.particlePos!.length > LIMITS.posHints)
			refuse('too many part-of-speech hints');
		if (longer(h.readingType, LIMITS.nameRunes)) refuse('readingType too long');
		for (const s of h.keepWhole!) if (longer(s, LIMITS.affixRunes)) refuse('keepWhole entry too long');
		for (const s of [...h.expressionPos!, ...h.particlePos!])
			if (longer(s, LIMITS.nameRunes)) refuse('part-of-speech hint too long');
		for (const [name, c] of this.classes) {
			if (longer(name, LIMITS.nameRunes)) refuse('class name too long');
			const tags = [...(c.tags ?? []), ...(c.prefixes ?? [])];
			if (tags.length > LIMITS.classTags) refuse(`class ${name}: too many tags`);
			for (const t of tags) if (longer(t, LIMITS.nameRunes)) refuse(`class ${name}: tag too long`);
		}
		for (const c of this.compounds) if (longer(c.suffix, LIMITS.affixRunes)) refuse('compound suffix too long');
		let nodes = 0;
		let notSuffix = 0;
		const size = (p: Pred | undefined) => {
			if (p === undefined) return;
			nodes++;
			notSuffix += (p.notSuffix ?? []).length;
			for (const q of [...(p.allOf ?? []), ...(p.anyOf ?? [])]) size(q);
		};
		for (const r of this.rules) size(r.stem);
		for (const c of this.compounds) size(c.stem);
		if (nodes > LIMITS.tablePredNodes || notSuffix > LIMITS.tableNotSuffix) refuse('too many predicates');
		this.rules.forEach((r, i) => {
			if (
				longer(r.from, LIMITS.affixRunes) ||
				longer(r.to, LIMITS.affixRunes) ||
				longer(r.reason, LIMITS.reasonRunes)
			)
				refuse(`rule ${i}: too long`);
			if ((r.in ?? []).length > LIMITS.in) refuse(`rule ${i}: too many in classes`);
		});
		if (h.readingScript && (SCRIPTS[h.readingScript] === undefined || !h.readingType))
			refuse('hints: reading script');
		for (const [name, c] of this.classes)
			if (c.any && ((c.tags ?? []).length > 0 || (c.prefixes ?? []).length > 0))
				refuse(`class ${name}: any with tags`);
		for (const c of this.compounds) {
			if (c.suffix === '') refuse('compound without a suffix');
			if (!this.classes.has(c.class)) refuse(`compound ${c.suffix}: unknown class`);
			if (c.stem) validatePred(c.stem, 1);
		}
		this.rules.forEach((r, i) => {
			if (r.from === '' || r.reason === '') refuse(`rule ${i}: empty from or reason`);
			if (!this.classes.has(r.out)) refuse(`rule ${i}: unknown out class`);
			for (const c of r.in ?? []) if (!this.classes.has(c)) refuse(`rule ${i}: unknown in class`);
			if (r.match !== undefined && !['suffix', 'suffix-or-whole', 'whole'].includes(r.match))
				refuse(`rule ${i}: unknown match`);
			if (r.stem) validatePred(r.stem, 1);
		});
	}

	/** deinflect: the possible dictionary forms of surface, breadth-first, within MAX_CANDIDATES and MAX_WORK. */
	deinflect(surface: string): Candidate[] {
		return this.deinflectBudget(surface, MAX_WORK).candidates;
	}

	/** deinflectBudget: deinflect with a budget of `max` units; also the units spent (budget.json). */
	deinflectBudget(surface: string, max: number): { candidates: Candidate[]; work: number } {
		const b = new Work(max);
		if (!this.jamo) return { candidates: this.#deinflect(surface, b), work: b.used };
		const candidates = this.#deinflect(decompose(surface), b).map((c) => ({ ...c, form: compose(c.form) }));
		return { candidates, work: b.used };
	}

	#deinflect(surface: string, b: Work): Candidate[] {
		const seen = new Set<string>();
		const out: Candidate[] = [];
		const surfaceRunes = runes(surface);
		let level: { form: string; class: string; reasons: string[]; runes: number }[] = [
			{ form: surface, class: '', reasons: [], runes: surfaceRunes }
		];
		for (let depth = 0; depth < this.maxDepth && level.length > 0; depth++) {
			const next: typeof level = [];
			for (const n of level) {
				const last = [...n.form].at(-1);
				if (last === undefined) continue;
				for (const i of this.#byLast.get(last) ?? []) {
					const r = this.#run[i];
					if (!b.spend(1)) return out;
					if ((depth > 0 && !this.#in[i].has(n.class)) || (depth === 0 && r.chainOnly)) continue;
					if (!b.spend(scanCost(this.#fromRunes[i]))) return out;
					if (!n.form.endsWith(r.from)) continue;
					const whole = n.form.length === r.from.length;
					if (r.match === 'whole' ? !whole : r.match === 'suffix-or-whole' ? false : whole) continue;
					const stem = n.form.slice(0, n.form.length - r.from.length);
					if (r.stem && !holds(r.stem, stem, b)) {
						if (b.out) return out;
						continue;
					}
					const size = n.runes - this.#fromRunes[i] + this.#toRunes[i];
					if (size > surfaceRunes + MAX_GROWTH) continue;
					const form = stem + r.to;
					const key = `${form}\u0000${r.out}`;
					if (form === surface || seen.has(key)) continue;
					seen.add(key);
					const reasons = [...n.reasons, r.reason];
					next.push({ form, class: r.out, reasons, runes: size });
					out.push({ form, reasons, class: r.out });
					if (out.length === MAX_CANDIDATES) return out;
				}
			}
			level = next;
		}
		return out;
	}

	/** classMatches: some part-of-speech tag of one sense belongs to the class (unknown and intermediate: never). */
	classMatches(cls: string, pos: readonly string[]): boolean {
		const c = this.classes.get(cls);
		if (c === undefined) return false;
		if (c.any) return true;
		return pos.some((p) => (c.tags ?? []).includes(p) || (c.prefixes ?? []).some((pre) => p.startsWith(pre)));
	}

	/** stemOK: a compound's stem may be looked up (non-empty, accepted by its predicate within the shared budget). */
	stemOK(c: Compound, stem: string, w: Work): boolean {
		if (stem === '') return false;
		if (c.stem === undefined) return true;
		return holds(c.stem, stem, w) && !w.out;
	}
}
