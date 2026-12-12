// Default profiles (#314, docs/contracts/defaults/): what a new account or a new group member starts with. Pure: the
// checks the server makes when a profile is saved (profile.json), so the editor can say what is wrong before it
// sends, and the precedence (precedence.json) the server applies. The server is the authority.

export const PROFILE_VERSION = 1;
const MAX_PROFILE = 64 << 10;
const MAX_DOCUMENT = 8 << 10;
const MAX_WORKSPACES = 20;
const MAX_DECKS = 50;

/** The workspace settings keys a profile may set (the study settings; server defaults.SettingsKeys). */
export const SETTINGS_KEYS = [
	'audioAutoplay',
	'audioDeviceVoice',
	'conjugation',
	'dictation',
	'gradeHaptics',
	'hints',
	'romanisation',
	'starter',
	'tones',
	'visualAids'
] as const;

/** The core features (server features.IDs). */
export const FEATURE_IDS = [
	'flashcards',
	'reader',
	'journal',
	'grammar',
	'scripts',
	'practice',
	'courses',
	'stats'
] as const;

/** What an apply may write, in the contract's order. */
export const FIELDS = [
	'interfaceLanguage',
	'appearance',
	'features',
	'workspaces',
	'settings',
	'studySetup',
	'goal',
	'decks'
] as const;
export type Field = (typeof FIELDS)[number];

export type Deck = { type: 'starter' } | { type: 'level'; packId: string; level: string };

export interface Goal {
	metric: string;
	target: number;
}

export interface ProfileWorkspace {
	language: string;
	name: string;
	settings?: Record<string, unknown>;
	studySetup?: Record<string, unknown>;
	goal?: Goal;
	decks?: Deck[];
}

export interface Profile {
	version: 1;
	interfaceLanguage?: string;
	appearance?: Record<string, unknown>;
	features?: Record<string, boolean>;
	workspaces?: ProfileWorkspace[];
}

export type ProfileProblem =
	| 'profile'
	| 'version'
	| 'unknownMember'
	| 'interfaceLanguage'
	| 'appearance'
	| 'ownTheme'
	| 'features'
	| 'workspaces'
	| 'workspaceDuplicate'
	| 'settingsKey'
	| 'settingsValue'
	| 'studySetup'
	| 'goal'
	| 'decks'
	| 'tooLarge';

export type ParseResult = { ok: true; profile: Profile } | { ok: false; error: ProfileProblem };

class Problem extends Error {
	constructor(readonly code: ProfileProblem) {
		super(code);
	}
}

const LANGUAGE_TAG = /^[a-z]{2,3}(-[A-Z][a-z]{3})?(-([A-Z]{2}|[0-9]{3}))?$/;
const LANGUAGE_CODE = /^[a-z]{2,3}(-[a-z0-9]{2,8}){0,2}$/;
const PACK_ID = /^[a-z0-9][a-z0-9-]{0,63}$/;
const ACTIVITY = /^activity:.{1,64}$/su;
const OWN_THEME = /^own-[a-z0-9]+(-[a-z0-9]+)*$/;
const CONTROL = /[\p{Cc}\p{Cf}]/u;

const isRecord = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const bytes = (v: unknown) => new TextEncoder().encode(JSON.stringify(v)).length;

/** A workspace name as the server's rule takes it: trimmed, at most 40 code points, no control or format characters
 * other than ZWNJ, ZWJ and the emoji tag characters. Null when refused. */
export function workspaceName(raw: string): string | null {
	const name = raw.trim();
	if ([...name].length > 40) return null;
	for (const ch of name) {
		const cp = ch.codePointAt(0) ?? 0;
		if (cp === 0x200c || cp === 0x200d || (cp >= 0xe0020 && cp <= 0xe007f)) continue;
		if (CONTROL.test(ch)) return null;
	}
	return name;
}

/** The deck's key in a workspace (the server's Deck.Key). */
export function deckKey(d: Deck): string {
	return d.type === 'starter' ? 'starter' : `level:${d.packId}:${d.level}`;
}

function versioned(v: unknown): Record<string, unknown> | null {
	if (!isRecord(v) || bytes(v) > MAX_DOCUMENT) return null;
	return Number.isInteger(v.version) && (v.version as number) >= 1 ? v : null;
}

function only(obj: Record<string, unknown>, allowed: readonly string[]): void {
	for (const k of Object.keys(obj)) if (!allowed.includes(k)) throw new Problem('unknownMember');
}

function parseWorkspace(raw: unknown): ProfileWorkspace {
	if (!isRecord(raw)) throw new Problem('workspaces');
	only(raw, ['language', 'name', 'settings', 'studySetup', 'goal', 'decks']);
	if (typeof raw.language !== 'string') throw new Problem('workspaces');
	const language = raw.language.trim().toLowerCase().replaceAll('_', '-');
	if (!LANGUAGE_CODE.test(language)) throw new Problem('workspaces');
	let name = '';
	if ('name' in raw) {
		if (typeof raw.name !== 'string') throw new Problem('workspaces');
		const clean = workspaceName(raw.name);
		if (clean === null) throw new Problem('workspaces');
		name = clean;
	}
	const ws: ProfileWorkspace = { language, name };
	if ('settings' in raw) {
		if (!isRecord(raw.settings)) throw new Problem('settingsValue');
		const out: Record<string, unknown> = {};
		for (const [k, v] of Object.entries(raw.settings)) {
			if (!(SETTINGS_KEYS as readonly string[]).includes(k)) throw new Problem('settingsKey');
			if (v === null || bytes(v) > MAX_DOCUMENT) throw new Problem('settingsValue');
			out[k] = v;
		}
		if (Object.keys(out).length > 0) ws.settings = out;
	}
	if ('studySetup' in raw) {
		const doc = versioned(raw.studySetup);
		if (doc === null) throw new Problem('studySetup');
		ws.studySetup = doc;
	}
	if ('goal' in raw) ws.goal = parseGoal(raw.goal);
	if ('decks' in raw) {
		const decks = parseDecks(raw.decks);
		if (decks.length > 0) ws.decks = decks;
	}
	return ws;
}

function parseGoal(raw: unknown): Goal {
	if (!isRecord(raw) || Object.keys(raw).length !== 2) throw new Problem('goal');
	const { metric, target } = raw;
	if (
		typeof metric !== 'string' ||
		!(metric === 'flashcards:new' || metric === 'flashcards:studyTime' || ACTIVITY.test(metric))
	) {
		throw new Problem('goal');
	}
	if (!Number.isInteger(target) || (target as number) < 1 || (target as number) > 9999) throw new Problem('goal');
	return { metric, target: target as number };
}

function parseDecks(raw: unknown): Deck[] {
	if (!Array.isArray(raw) || raw.length > MAX_DECKS) throw new Problem('decks');
	const out: Deck[] = [];
	const seen = new Set<string>();
	for (const item of raw) {
		if (!isRecord(item)) throw new Problem('decks');
		let deck: Deck;
		if (item.type === 'starter' && Object.keys(item).length === 1) deck = { type: 'starter' };
		else if (
			item.type === 'level' &&
			Object.keys(item).length === 3 &&
			typeof item.packId === 'string' &&
			PACK_ID.test(item.packId) &&
			typeof item.level === 'string' &&
			validLevel(item.level)
		)
			deck = { type: 'level', packId: item.packId, level: item.level };
		else throw new Problem('decks');
		if (seen.has(deckKey(deck))) throw new Problem('decks');
		seen.add(deckKey(deck));
		out.push(deck);
	}
	return out;
}

function validLevel(s: string): boolean {
	return s !== '' && new TextEncoder().encode(s).length <= 100 && s.trim() === s && !CONTROL.test(s);
}

/** parseProfile: the server's checks (profile.json); the profile in normal form, or the first problem. */
export function parseProfile(raw: unknown): ParseResult {
	try {
		if (bytes(raw) > MAX_PROFILE) throw new Problem('tooLarge');
		if (!isRecord(raw)) throw new Problem('profile');
		if (raw.version !== PROFILE_VERSION) throw new Problem('version');
		only(raw, ['version', 'interfaceLanguage', 'appearance', 'features', 'workspaces']);
		const p: Profile = { version: 1 };
		if ('interfaceLanguage' in raw) {
			const tag = raw.interfaceLanguage;
			if (typeof tag !== 'string' || !LANGUAGE_TAG.test(tag)) throw new Problem('interfaceLanguage');
			p.interfaceLanguage = tag;
		}
		if ('appearance' in raw) {
			const doc = versioned(raw.appearance);
			if (doc === null) throw new Problem('appearance');
			for (const slot of ['light', 'dark']) {
				const s = doc[slot];
				if (isRecord(s) && typeof s.theme === 'string' && OWN_THEME.test(s.theme))
					throw new Problem('ownTheme');
			}
			p.appearance = doc;
		}
		if ('features' in raw) {
			if (!isRecord(raw.features)) throw new Problem('features');
			const out: Record<string, boolean> = {};
			for (const [id, on] of Object.entries(raw.features)) {
				if (!(FEATURE_IDS as readonly string[]).includes(id) || typeof on !== 'boolean')
					throw new Problem('features');
				out[id] = on;
			}
			if (Object.keys(out).length > 0) p.features = out;
		}
		if ('workspaces' in raw) {
			if (!Array.isArray(raw.workspaces) || raw.workspaces.length > MAX_WORKSPACES)
				throw new Problem('workspaces');
			const seen = new Set<string>();
			const list: ProfileWorkspace[] = [];
			for (const item of raw.workspaces) {
				const ws = parseWorkspace(item);
				const id = `${ws.language}\u0000${ws.name}`;
				if (seen.has(id)) throw new Problem('workspaceDuplicate');
				seen.add(id);
				list.push(ws);
			}
			if (list.length > 0) p.workspaces = list;
		}
		return { ok: true, profile: p };
	} catch (err) {
		if (err instanceof Problem) return { ok: false, error: err.code };
		throw err;
	}
}

/** mergeProfiles: the effective default of profiles in precedence order (the groups as joined, then the server). */
export function mergeProfiles(profiles: readonly Profile[]): Profile {
	const out: Profile = { version: 1 };
	for (const p of profiles) {
		if (out.interfaceLanguage === undefined && p.interfaceLanguage !== undefined)
			out.interfaceLanguage = p.interfaceLanguage;
		if (out.appearance === undefined && p.appearance !== undefined) out.appearance = p.appearance;
		for (const [id, on] of Object.entries(p.features ?? {})) {
			out.features ??= {};
			if (!(id in out.features)) out.features[id] = on;
		}
		for (const w of p.workspaces ?? []) {
			out.workspaces ??= [];
			let into = out.workspaces.find((o) => o.language === w.language && o.name === w.name);
			if (into === undefined) {
				into = { language: w.language, name: w.name };
				out.workspaces.push(into);
			}
			for (const [k, v] of Object.entries(w.settings ?? {})) {
				into.settings ??= {};
				if (!(k in into.settings)) into.settings[k] = v;
			}
			if (into.studySetup === undefined && w.studySetup !== undefined) into.studySetup = w.studySetup;
			if (into.goal === undefined && w.goal !== undefined) into.goal = w.goal;
			for (const d of w.decks ?? []) {
				into.decks ??= [];
				if (!into.decks.some((o) => deckKey(o) === deckKey(d))) into.decks.push(d);
			}
		}
	}
	return out;
}
