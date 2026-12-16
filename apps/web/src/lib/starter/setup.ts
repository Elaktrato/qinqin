// Setup (#368; the Setup and Setup2–4 boards): first open to first study in four steps — languages and the app
// language, where you start, a daily goal and a reminder, the features — writing what the starter flow writes, one
// step at a time. Pure: the address (the step and the workspaces Setup made survive the reload an app language
// needs), what a step writes and where the end leads. The writes themselves are setupRun.ts.
//
// Step 2 also asks, per language, which language the meanings should be in when that language's dictionaries offer
// more than one (`glossChoices`, a Japanese–Spanish dictionary beside JMdict) and the workspace has no dictionary
// order of its own yet (`asksMeaning`): a choice other than the default order is written as the workspace's dictionary
// order (`meaningWrite`), the dictionaries in that language first and the others after them as a fallback, merged
// into what is stored.

import { defaultDictionaryOrder, glossLanguageOf, sameLanguage } from '#lib/workspace/dictionaryPrefs.ts';

export type StartChoice = 'new' | 'some' | 'check';

export interface SetupState {
	/** 1–4. */
	step: number;
	/** The workspaces step 1 made (steps 2 and 3 apply to these only). */
	workspaces: number[];
	/** The workspaces whose "Find my level" waits for the end. */
	check: number[];
}

/** The daily goal's three paces (Setup3): minutes of study a day, written as the "study time" goal. */
export const PACES: readonly { id: 'light' | 'steady' | 'serious'; minutes: number; default?: boolean }[] = [
	{ id: 'light', minutes: 10 },
	{ id: 'steady', minutes: 20, default: true },
	{ id: 'serious', minutes: 40 }
];

export const LAST_STEP = 4;

function ids(raw: string | null): number[] {
	if (!raw) return [];
	return [...new Set(raw.split(',').map(Number))].filter((n) => Number.isInteger(n) && n > 0);
}

/** parseSetupUrl reads /setup?step=&ws=&check=; anything odd falls back to the start. */
export function parseSetupUrl(params: Pick<URLSearchParams, 'get'>): SetupState {
	const workspaces = ids(params.get('ws'));
	const n = Number(params.get('step'));
	const step = Number.isInteger(n) && n >= 1 && n <= LAST_STEP && (n === 1 || workspaces.length > 0) ? n : 1;
	const check = ids(params.get('check')).filter((id) => workspaces.includes(id));
	return { step, workspaces, check };
}

/** setupHref writes the address of a step. */
export function setupHref(s: SetupState): string {
	const q = [`step=${s.step}`];
	if (s.workspaces.length > 0) q.push(`ws=${s.workspaces.join(',')}`);
	if (s.check.length > 0) q.push(`check=${s.check.join(',')}`);
	return `/setup?${q.join('&')}`;
}

export type SetupWrite =
	| { kind: 'workspace'; language: string }
	| { kind: 'appLanguage'; language: string }
	| { kind: 'known'; workspace: number; upTo: number }
	| { kind: 'goal'; workspace: number; minutes: number }
	| { kind: 'reminder' }
	| { kind: 'feature'; id: string; enabled: boolean }
	| { kind: 'dictionaryOrder'; workspace: number; order: number[] };

export type StepInput =
	| {
			step: 1;
			languages: readonly string[];
			existing: readonly string[];
			appLanguage: string;
			currentAppLanguage: string;
	  }
	| {
			step: 2;
			starts: readonly { workspace: number; choice: StartChoice; upTo: number }[];
			/**
			 * The dictionary order of each workspace whose meaning language was asked (`meaningStep`). An empty order
			 * is written only with `reset` (back to no order of its own, after going back); otherwise it is nothing.
			 */
			meanings?: readonly { workspace: number; order: number[]; reset?: boolean }[];
	  }
	| { step: 3; workspaces: readonly number[]; minutes: number; remind: boolean }
	| { step: 4; off: readonly string[] };

/** stepWrites: what Continue on a step writes, in order. */
export function stepWrites(input: StepInput): SetupWrite[] {
	switch (input.step) {
		case 1: {
			const have = new Set(input.existing.map((l) => l.toLowerCase()));
			const out: SetupWrite[] = input.languages
				.filter((l) => !have.has(l.toLowerCase()))
				.map((language) => ({ kind: 'workspace', language }));
			// '' keeps following the device; only a change is written (it reloads the app in the new language).
			if (input.appLanguage !== '' && input.appLanguage !== input.currentAppLanguage) {
				out.push({ kind: 'appLanguage', language: input.appLanguage });
			}
			return out;
		}
		case 2: {
			const out: SetupWrite[] = input.starts
				.filter((s) => s.choice === 'some' && s.upTo > 0)
				.map((s) => ({ kind: 'known', workspace: s.workspace, upTo: s.upTo }));
			for (const m of input.meanings ?? [])
				if (m.order.length > 0 || m.reset === true)
					out.push({ kind: 'dictionaryOrder', workspace: m.workspace, order: [...m.order] });
			return out;
		}
		case 3: {
			const out: SetupWrite[] = input.workspaces.map((workspace) => ({
				kind: 'goal',
				workspace,
				minutes: input.minutes
			}));
			if (input.remind) out.push({ kind: 'reminder' });
			return out;
		}
		case 4:
			return input.off.map((id) => ({ kind: 'feature', id, enabled: false }));
	}
}

/** endTarget: where "Start studying" leads: the placement test of the first workspace to check, else Home. */
export function endTarget(s: SetupState): { href: string; workspace: number | null } {
	const first = s.check[0];
	return first === undefined
		? { href: '/', workspace: null }
		: { href: '/settings?tab=known#known', workspace: first };
}

/** The features Setup offers to switch off: every core feature but Flashcards, where a chosen language takes it. */
export function featureChoices<F extends { id: string; appliesTo?: (language: string) => boolean }>(
	features: readonly F[],
	languages: readonly string[]
): F[] {
	return features.filter(
		(f) => f.id !== 'flashcards' && (f.appliesTo === undefined || languages.some((l) => f.appliesTo!(l)))
	);
}

/** A dictionary as the meaning choice reads it: its id, the language it covers and the language of its meanings. */
export interface SetupDictionary {
	id: number;
	language: string;
	glossLanguage?: string;
}

function ofLanguage<D extends SetupDictionary>(dictionaries: readonly D[], language: string): D[] {
	return dictionaries.filter((d) => d.language.toLowerCase() === language.toLowerCase());
}

/**
 * glossChoices: the languages the meanings of a study language's dictionaries are written in, in the server's order
 * of their first dictionary. Fewer than two: nothing to ask.
 */
export function glossChoices(dictionaries: readonly SetupDictionary[], language: string): string[] {
	return [...new Set(ofLanguage(dictionaries, language).map(glossLanguageOf))];
}

/** defaultGlossChoice: the interface language when it is offered, else English, else the first offered. */
export function defaultGlossChoice(choices: readonly string[], interfaceLanguage: string): string {
	return (
		choices.find((c) => sameLanguage(c, interfaceLanguage)) ??
		choices.find((c) => sameLanguage(c, 'en')) ??
		choices[0] ??
		''
	);
}

/**
 * meaningOrder: the dictionary order a meaning choice writes: the study language's dictionaries glossed in `gloss`
 * first, then its other dictionaries (still shown, after them), each part in the server's order.
 */
export function meaningOrder(dictionaries: readonly SetupDictionary[], language: string, gloss: string): number[] {
	const mine = ofLanguage(dictionaries, language);
	const first = mine.filter((d) => sameLanguage(glossLanguageOf(d), gloss));
	return [...first, ...mine.filter((d) => !first.includes(d))].map((d) => d.id);
}

/** A workspace as the meaning choice reads it: its language and its stored dictionary order (ids, may be empty). */
export interface MeaningWorkspace {
	language: string;
	storedOrder: readonly number[];
}

/**
 * asksMeaning: whether step 2 asks a workspace's meaning language: its dictionaries offer more than one and it has no
 * dictionary order of its own (one set in Settings, or by an earlier Setup, is never overwritten).
 */
export function asksMeaning(dictionaries: readonly SetupDictionary[], ws: MeaningWorkspace): boolean {
	return ws.storedOrder.length === 0 && glossChoices(dictionaries, ws.language).length > 1;
}

/**
 * meaningWrite: the dictionary order to store for a meaning choice, or null when there is nothing to write: the
 * choice gives the order the workspace shows anyway (`defaultDictionaryOrder` of its dictionaries for the interface
 * language), so keeping the default leaves the order following the interface language. Otherwise the chosen order
 * (meaningOrder), then the stored ids it does not name (another language's, an uninstalled one) after it; null too
 * when that is the stored order already.
 */
export function meaningWrite(
	dictionaries: readonly SetupDictionary[],
	ws: MeaningWorkspace,
	gloss: string,
	interfaceLanguage: string
): number[] | null {
	const chosen = meaningOrder(dictionaries, ws.language, gloss);
	const shown = defaultDictionaryOrder(ofLanguage(dictionaries, ws.language), interfaceLanguage);
	if (chosen.length === 0) return null;
	if (ws.storedOrder.length === 0) return chosen.join() === shown.join() ? null : chosen;
	const merged = [...chosen, ...ws.storedOrder.filter((id) => !chosen.includes(id))];
	return merged.join() === ws.storedOrder.join() ? null : merged;
}

/**
 * meaningStep: what step 2 stores for a workspace's meaning choice, or null for nothing. `before` is the workspace's
 * stored order before Setup first wrote it in this run (undefined: Setup has not written it), so going back and
 * choosing again starts from the order the workspace had, not from Setup's own: the order meaningWrite gives against
 * it, else that order itself (back to it when the choice now is the default); null when that is what is stored now
 * (`ws.storedOrder`).
 */
export function meaningStep(
	dictionaries: readonly SetupDictionary[],
	ws: MeaningWorkspace,
	before: readonly number[] | undefined,
	gloss: string,
	interfaceLanguage: string
): number[] | null {
	const base = before ?? ws.storedOrder;
	const wanted =
		meaningWrite(dictionaries, { language: ws.language, storedOrder: base }, gloss, interfaceLanguage) ??
		(before === undefined ? null : [...before]);
	if (wanted === null || wanted.join() === ws.storedOrder.join()) return null;
	return wanted;
}

/**
 * storedGlossChoice: the meaning language a stored order chose for a study language: the gloss language of its first
 * dictionary of that language; undefined when the order names none.
 */
export function storedGlossChoice(
	dictionaries: readonly SetupDictionary[],
	language: string,
	order: readonly number[]
): string | undefined {
	const mine = ofLanguage(dictionaries, language);
	for (const id of order) {
		const d = mine.find((x) => x.id === id);
		if (d !== undefined) return glossLanguageOf(d);
	}
	return undefined;
}
