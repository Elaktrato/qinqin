// Setup (#368; the Setup and Setup2–4 boards): first open to first study in five steps — languages and the app
// language, where you start, a daily goal and a reminder, the study modes (study goals, modes.ts), the look (theme,
// looks.ts) — writing what the starter flow and Settings write, one step at a time. Pure: the address (the step and the workspaces Setup made survive the reload an app language
// needs), what a step writes and where the end leads. The writes themselves are setupRun.ts.
//
// Step 2 also asks, per language, which language the meanings should be in when that language's dictionaries offer
// more than one (`glossChoices`, a Japanese–Spanish dictionary beside JMdict) and the workspace has no dictionary
// order of its own yet (`asksMeaning`): a choice other than the default order is written as the workspace's dictionary
// order (`meaningWrite`), the dictionaries in that language first, then English ones, the others after them as a
// fallback, merged into what is stored.

import type { AppearanceChange } from '#lib/theme/appearance.ts';
import type { OptInKind } from '#lib/studycore/types.ts';
import { defaultDictionaryOrder, glossLanguageOf, glossOrder, sameLanguage } from '#lib/workspace/dictionaryPrefs.ts';

export type StartChoice = 'new' | 'some' | 'check';

export interface SetupState {
	/** 1–5. */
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

/** Three screens (design review 2026-12-29): languages, where you start, your day (goal, study modes, light or
 * dark). The writes keep their step numbers 3-5; the third screen runs all three. */
export const LAST_STEP = 3;

function ids(raw: string | null): number[] {
	if (!raw) return [];
	return [...new Set(raw.split(',').map(Number))].filter((n) => Number.isInteger(n) && n > 0);
}

/** parseSetupUrl reads /setup?step=&ws=&check=; anything odd falls back to the start. */
export function parseSetupUrl(params: Pick<URLSearchParams, 'get'>): SetupState {
	const workspaces = ids(params.get('ws'));
	const n = Number(params.get('step'));
	// An old address of the fourth or fifth step (Setup had five) opens the last one.
	const step = Number.isInteger(n) && n >= 1 && (n === 1 || workspaces.length > 0) ? Math.min(n, LAST_STEP) : 1;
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
	/** Step 2 answered where this workspace starts: Home's start offer no longer asks it again (startOffer.ts). */
	| { kind: 'startAsked'; workspace: number }
	| { kind: 'goal'; workspace: number; minutes: number }
	| { kind: 'reminder' }
	| { kind: 'feature'; id: string; enabled: boolean }
	| { kind: 'dictionaryOrder'; workspace: number; order: number[] }
	| { kind: 'cardTypes'; workspace: number; kinds: OptInKind[] }
	| { kind: 'drills'; workspace: number; shown: Record<string, boolean> }
	| { kind: 'appearance'; change: AppearanceChange };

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
	| {
			step: 4;
			/** Each area the step lists → on (modes.ts modeChoice). */
			areas: Readonly<Record<string, boolean>>;
			/** The account's switch of each area now: only a change is written. */
			current: Readonly<Record<string, boolean>>;
			/** Each workspace Setup made: its General deck's card types and its drills shown or hidden. */
			workspaces: readonly { workspace: number; drills: Readonly<Record<string, boolean>> }[];
			cardTypes: readonly OptInKind[];
	  }
	| { step: 5; change: AppearanceChange | null };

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
			// Noted where the answer was acted on, so Home does not ask again: "new", "some" with a level declared, and
			// the first "Find my level first" (its placement test opens at the end of Setup). The other checks and an
			// empty "some" stay offered.
			const firstCheck = input.starts.find((s) => s.choice === 'check')?.workspace;
			for (const s of input.starts)
				if (s.choice === 'new' || (s.choice === 'some' && s.upTo > 0) || s.workspace === firstCheck)
					out.push({ kind: 'startAsked', workspace: s.workspace });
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
		case 4: {
			const out: SetupWrite[] = Object.entries(input.areas)
				.filter(([id, on]) => (input.current[id] ?? true) !== on)
				.map(([id, enabled]) => ({ kind: 'feature', id, enabled }));
			for (const w of input.workspaces) {
				out.push({ kind: 'cardTypes', workspace: w.workspace, kinds: [...input.cardTypes] });
				if (Object.keys(w.drills).length > 0)
					out.push({ kind: 'drills', workspace: w.workspace, shown: { ...w.drills } });
			}
			return out;
		}
		case 5:
			return input.change === null || Object.keys(input.change).length === 0
				? []
				: [{ kind: 'appearance', change: input.change }];
	}
}

/** A workspace as unpickedDefaults reads it. */
export interface SetupWorkspace {
	id: number;
	language: string;
	name: string;
	settings?: Record<string, unknown>;
}

/**
 * unpickedDefaults: the workspaces step 1 may take away once the languages are picked. The server gives a new account
 * an unnamed workspace for every installed language; the ones of languages not picked, never renamed and with no
 * settings of their own are offered for removal.
 * A workspace of a picked language (the picked one or another), a named one or one with settings stays. The server
 * deletes only one that holds nothing (DELETE ?ifEmpty=1).
 */
export function unpickedDefaults<W extends SetupWorkspace>(list: readonly W[], picked: readonly number[]): W[] {
	const keep = new Set(picked);
	if (keep.size === 0) return [];
	const languages = new Set(list.filter((w) => keep.has(w.id)).map((w) => w.language.toLowerCase()));
	return list.filter(
		(w) =>
			!keep.has(w.id) &&
			!languages.has(w.language.toLowerCase()) &&
			w.name === '' &&
			Object.keys(w.settings ?? {}).length === 0
	);
}

/** endTarget: where "Start studying" leads: the placement test of the first workspace to check, else Home. */
export function endTarget(s: SetupState): { href: string; workspace: number | null } {
	const first = s.check[0];
	return first === undefined
		? { href: '/', workspace: null }
		: { href: '/settings?tab=known&from=setup#known', workspace: first };
}

/** A dictionary as the meaning choice reads it: its id, the language it covers and the language of its meanings. */
export interface SetupDictionary {
	id: number;
	language: string;
	glossLanguage?: string;
	/** Its place in the administrator's default order (1 first); absent: not placed. */
	defaultRank?: number;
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
 * defaultMeaning: the meaning choice Setup starts on for a study language: the meaning language of the first
 * dictionary of the default order (`defaultDictionaryOrder`: the administrator's order when there is one), else
 * defaultGlossChoice. So keeping it keeps the order the workspace shows anyway.
 */
export function defaultMeaning(
	dictionaries: readonly SetupDictionary[],
	language: string,
	interfaceLanguage: string
): string {
	const own = ofLanguage(dictionaries, language);
	const choices = glossChoices(dictionaries, language);
	if (!own.some((d) => (d.defaultRank ?? 0) > 0)) return defaultGlossChoice(choices, interfaceLanguage);
	const first = own.find((d) => d.id === defaultDictionaryOrder(own, interfaceLanguage)[0]);
	return first === undefined ? defaultGlossChoice(choices, interfaceLanguage) : glossLanguageOf(first);
}

/**
 * meaningOrder: the dictionary order a meaning choice writes: the study language's dictionaries glossed in `gloss`
 * first, then those in English, then the rest (still shown, after them), each part in the server's order (the
 * administrator's default order first) (`glossOrder`). Keeping the default choice (defaultMeaning) writes nothing.
 */
export function meaningOrder(dictionaries: readonly SetupDictionary[], language: string, gloss: string): number[] {
	return glossOrder(ofLanguage(dictionaries, language), gloss);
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
 * meaningWrite: the dictionary order to store for a meaning choice, or null when there is nothing to write: nothing
 * stored and the choice is the default one (`defaultMeaning`, even when neither the interface language nor English
 * is offered and its order differs from the one shown), or the choice gives the order the workspace shows anyway
 * (`defaultDictionaryOrder` of its dictionaries for the interface language), so keeping the default leaves the order
 * following the interface language. Otherwise the chosen order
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
	if (ws.storedOrder.length === 0) {
		const keptDefault = gloss === defaultMeaning(dictionaries, ws.language, interfaceLanguage);
		return keptDefault || chosen.join() === shown.join() ? null : chosen;
	}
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
 * pickedFirst: the workspace order with the languages picked in step 1 first (in the order picked), then the rest as
 * they were; null when it already starts with them. A server makes a workspace for every installed language, and a
 * device without a remembered workspace opens the first of the order: without this, a learner who picked Chinese
 * opens Japanese on their phone.
 */
export function pickedFirst(listIds: readonly number[], picked: readonly number[]): number[] | null {
	if (picked.every((id, i) => listIds[i] === id)) return null;
	return [...picked, ...listIds.filter((id) => !picked.includes(id))];
}
