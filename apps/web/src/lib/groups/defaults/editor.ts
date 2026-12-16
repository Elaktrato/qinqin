// The default profile editor's pure steps (#314): each answers a new profile (never edits one in place) that
// parseProfile accepts, so what the editor sends is what the server stores.

import {
	deckKey,
	FIELDS,
	SETTINGS_KEYS,
	workspaceName,
	type Deck,
	type Field,
	type Profile,
	type ProfileWorkspace
} from './profile';

const isRecord = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const OWN_THEME = /^own-/;

function tidy(p: Profile): Profile {
	const out: Profile = { ...p };
	if (out.features && Object.keys(out.features).length === 0) delete out.features;
	if (out.workspaces && out.workspaces.length === 0) delete out.workspaces;
	return out;
}

/** withFeature sets a feature's default (null: no default). */
export function withFeature(p: Profile, id: string, value: boolean | null): Profile {
	const features = { ...(p.features ?? {}) };
	if (value === null) delete features[id];
	else features[id] = value;
	return tidy({ ...p, features });
}

/** withWorkspace adds a workspace (language, trimmed name) unless the profile has it; the same profile then. */
export function withWorkspace(p: Profile, language: string, rawName: string): Profile {
	const name = workspaceName(rawName) ?? rawName.trim();
	if ((p.workspaces ?? []).some((w) => w.language === language && w.name === name)) return p;
	return tidy({ ...p, workspaces: [...(p.workspaces ?? []), { language, name }] });
}

/** The default profile without its workspace at `index`. */
export function withoutWorkspace(p: Profile, index: number): Profile {
	return tidy({ ...p, workspaces: (p.workspaces ?? []).filter((_, i) => i !== index) });
}

/** withWorkspaceChange replaces one workspace with change applied (undefined members are removed). */
export function withWorkspaceChange(p: Profile, index: number, change: Partial<ProfileWorkspace>): Profile {
	const workspaces = (p.workspaces ?? []).map((w, i) => {
		if (i !== index) return w;
		const next: ProfileWorkspace = { ...w, ...change };
		for (const k of Object.keys(next) as (keyof ProfileWorkspace)[]) if (next[k] === undefined) delete next[k];
		return next;
	});
	return tidy({ ...p, workspaces });
}

/** withDeck adds (on) or removes a deck of one workspace. */
export function withDeck(p: Profile, index: number, deck: Deck, on: boolean): Profile {
	const ws = p.workspaces?.[index];
	if (ws === undefined) return p;
	const current = ws.decks ?? [];
	const has = current.some((d) => deckKey(d) === deckKey(deck));
	const decks = on ? (has ? current : [...current, deck]) : current.filter((d) => deckKey(d) !== deckKey(deck));
	return withWorkspaceChange(p, index, { decks: decks.length > 0 ? decks : undefined });
}

/** fieldsSet: the apply fields a profile sets, in the contract's order. */
export function fieldsSet(p: Profile): Field[] {
	const ws = p.workspaces ?? [];
	const has: Record<Field, boolean> = {
		interfaceLanguage: p.interfaceLanguage !== undefined,
		appearance: p.appearance !== undefined,
		features: Object.keys(p.features ?? {}).length > 0,
		workspaces: ws.length > 0,
		settings: ws.some((w) => Object.keys(w.settings ?? {}).length > 0),
		studySetup: ws.some((w) => w.studySetup !== undefined),
		goal: ws.some((w) => w.goal !== undefined),
		decks: ws.some((w) => (w.decks ?? []).length > 0)
	};
	return FIELDS.filter((f) => has[f]);
}

/**
 * captureAppearance: my appearance row as a default, or null when I have none. A slot showing one of my own themes
 * is left out (a personal theme is private; the member then gets the built-in one).
 */
export function captureAppearance(row: unknown): { appearance: Record<string, unknown>; droppedOwn: boolean } | null {
	if (!isRecord(row) || !Number.isInteger(row.version) || (row.version as number) < 1) return null;
	const appearance = { ...row };
	let droppedOwn = false;
	for (const slot of ['light', 'dark']) {
		const s = appearance[slot];
		if (isRecord(s) && typeof s.theme === 'string' && OWN_THEME.test(s.theme)) {
			delete appearance[slot];
			droppedOwn = true;
		}
	}
	return { appearance, droppedOwn };
}

/** The goal in effect today of a goals:workspace row: its last entry, when it names a goal. */
function goalInEffect(row: unknown): ProfileWorkspace['goal'] {
	if (!isRecord(row) || row.version !== 1 || !Array.isArray(row.history)) return undefined;
	const entries = row.history.filter((e): e is Record<string, unknown> => isRecord(e) && typeof e.from === 'string');
	const last = [...entries].sort((a, b) => (a.from as string).localeCompare(b.from as string)).at(-1);
	if (last === undefined || typeof last.metric !== 'string' || !Number.isInteger(last.target)) return undefined;
	const target = last.target as number;
	return target >= 1 && target <= 9999 ? { metric: last.metric, target } : undefined;
}

/**
 * captureStudy: the study settings of one of my workspaces as a default: its study settings keys, its study setup
 * (for every deck: my deck ids mean nothing to anyone else) and the daily goal in effect.
 */
export function captureStudy(
	settings: Record<string, unknown>,
	setup: unknown,
	goals: unknown
): Partial<ProfileWorkspace> {
	const out: Partial<ProfileWorkspace> = {};
	const kept: Record<string, unknown> = {};
	for (const k of SETTINGS_KEYS)
		if (k in settings && settings[k] !== null && settings[k] !== undefined) kept[k] = settings[k];
	if (Object.keys(kept).length > 0) out.settings = kept;
	if (isRecord(setup) && Number.isInteger(setup.version) && (setup.version as number) >= 1)
		out.studySetup = { ...setup, decks: 'all' };
	const goal = goalInEffect(goals);
	if (goal !== undefined) out.goal = goal;
	return out;
}
