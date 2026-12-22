// The theme editor's pure rules (#311, docs/contracts/themes/README.md "Your themes"): one personal theme checked as
// the server checks it, the contrast gate (every failing text check blocks a save, 3:1 checks warn), ids, the hex a
// person types, and the preview's style. Security: a theme value reaches CSS only as a lower-case #rrggbb (or the
// derived #rrggbbaa); previewStyle refuses a theme with anything else, so url(), expression(), var() and declaration
// breaks never reach a style attribute.

import { isAccentKey, isThemeId } from './appearance';
import type { Check } from './contrast';
import { MIN_TEXT } from './contrast';
import { cssVariables, derive } from './derive';
import { COLOR_KEYS, type ColorKey, type Theme } from './types';

export const OWN_PREFIX = 'own-';
export const MAX_OWN_THEMES = 32;
export const MAX_OWN_BYTES = 16 * 1024;
export const ACCENT_LIMIT = 16;
const MAX_ID_BYTES = 64;
const CUSTOM_SUFFIX = '-custom';

/** The colour tokens as the theme file groups them (README, "Theme file"). */
export const TOKEN_GROUPS: ReadonlyArray<{ id: 'surfaces' | 'text' | 'states' | 'grades'; keys: readonly ColorKey[] }> =
	[
		{ id: 'surfaces', keys: ['chrome', 'panel', 'raised', 'line'] },
		{ id: 'text', keys: ['text', 'muted'] },
		{ id: 'states', keys: ['good', 'warn', 'bad'] },
		{ id: 'grades', keys: ['gradeAgain', 'gradeHard', 'gradeGood', 'gradeEasy'] }
	];

const COLOR = /^#[0-9a-f]{6}$/;
const PAINTED = /^#[0-9a-f]{6}([0-9a-f]{2})?$/;
const PROPERTY = /^--[a-z0-9-]+$/;
const MEMBERS = new Set(['id', 'name', 'family', 'scheme', 'colors', 'accents', 'defaultAccent']);

function isObject(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

/** Whether a value is a lower-case #rrggbb colour, the only form a theme value may take. */
export function isColor(v: unknown): v is string {
	return typeof v === 'string' && COLOR.test(v);
}

/** isOwnId: a theme id with the personal prefix. */
export function isOwnId(v: unknown): v is string {
	return isThemeId(v) && v.startsWith(OWN_PREFIX) && v.length > OWN_PREFIX.length;
}

/** validName: 1–64 code points, no control character, no surrounding white space (the theme file's rule). */
export function validName(v: unknown): v is string {
	if (typeof v !== 'string' || v.trim() !== v) return false;
	const n = [...v].length;
	return n >= 1 && n <= 64 && !/[\u0000-\u001f\u007f-\u009f]/.test(v);
}

/**
 * parseOwnTheme: one personal theme as PUT /api/themes/own/{id} takes it (strict: no other member, colours lower-case
 * #rrggbb, the own- id); null when the server would refuse it. Accents keep their order.
 */
export function parseOwnTheme(raw: unknown): Theme | null {
	if (!isObject(raw)) return null;
	if (!Object.keys(raw).every((k) => MEMBERS.has(k))) return null;
	const { id, name, family, scheme, colors, accents, defaultAccent } = raw;
	if (!isOwnId(id) || !validName(name)) return null;
	if (family !== undefined && !validName(family)) return null;
	if (scheme !== 'light' && scheme !== 'dark') return null;
	if (!isObject(colors)) return null;
	const colorKeys = Object.keys(colors);
	if (colorKeys.length !== COLOR_KEYS.length || !COLOR_KEYS.every((k) => isColor(colors[k]))) return null;
	if (!isObject(accents)) return null;
	const entries = Object.entries(accents);
	if (entries.length === 0 || entries.length > ACCENT_LIMIT) return null;
	if (!entries.every(([k, v]) => isAccentKey(k) && isColor(v))) return null;
	if (typeof defaultAccent !== 'string' || !Object.hasOwn(accents, defaultAccent)) return null;
	const theme: Theme = {
		id,
		name,
		scheme,
		colors: Object.fromEntries(COLOR_KEYS.map((k) => [k, colors[k] as string])) as Theme['colors'],
		accents: Object.fromEntries(entries) as Record<string, string>,
		defaultAccent
	};
	if (family !== undefined) theme.family = family as string;
	return theme;
}

/** blockingChecks: the failing text checks (4.5:1): a theme with any is not saved. */
export function blockingChecks(checks: readonly Check[]): Check[] {
	return checks.filter((c) => !c.pass && c.min >= MIN_TEXT);
}

/** warningChecks: the failing 3:1 checks (grades, accents): saved with a warning. */
export function warningChecks(checks: readonly Check[]): Check[] {
	return checks.filter((c) => !c.pass && c.min < MIN_TEXT);
}

/**
 * normalizeHex: what a person typed into a hex field as a lower-case #rrggbb (#rgb and a missing # are read), or
 * null for anything else.
 */
export function normalizeHex(input: string): string | null {
	const s = input.trim().toLowerCase();
	const m = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/.exec(s);
	if (m === null) return null;
	const hex = m[1].length === 3 ? [...m[1]].map((c) => c + c).join('') : m[1];
	return `#${hex}`;
}

function cutId(id: string, max: number): string {
	return id.slice(0, max).replace(/-+$/, '');
}

/** importId: the personal id of a theme read from a theme file (the server's ImportID). */
export function importId(id: string): string {
	return cutId(id.startsWith(OWN_PREFIX) ? id : OWN_PREFIX + id, MAX_ID_BYTES);
}

/** exportId: the id of a personal theme in an exported file or pack (the server's ExportID). */
export function exportId(id: string, builtinIds: readonly string[]): string {
	const plain = id.startsWith(OWN_PREFIX) ? id.slice(OWN_PREFIX.length) : id;
	return builtinIds.includes(plain) ? cutId(plain, MAX_ID_BYTES - CUSTOM_SUFFIX.length) + CUSTOM_SUFFIX : plain;
}

/** slug: the name as id letters (accents dropped, anything else a hyphen); "" when nothing is left. */
function slug(name: string): string {
	return name
		.normalize('NFKD')
		.replace(/[̀-ͯ]/g, '')
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '-')
		.replace(/^-+|-+$/g, '');
}

/** freeOwnId: a personal id for a theme of this name that none of `taken` uses. */
export function freeOwnId(name: string, taken: readonly string[]): string {
	const base = cutId(OWN_PREFIX + (slug(name) || 'theme'), MAX_ID_BYTES);
	if (!taken.includes(base)) return base;
	for (let n = 2; ; n++) {
		const suffix = `-${n}`;
		const id = cutId(base, MAX_ID_BYTES - suffix.length) + suffix;
		if (!taken.includes(id)) return id;
	}
}

/** nextAccentKey: a key for a new accent that none of `keys` uses. */
export function nextAccentKey(keys: readonly string[]): string {
	for (let n = keys.length + 1; ; n++) {
		const key = `accent-${n}`;
		if (!keys.includes(key)) return key;
	}
}

/** themeOK: every member the preview paints is a colour (the whole theme need not be savable). */
function themeOK(theme: Theme): boolean {
	if (!isObject(theme) || !isObject(theme.colors) || !isObject(theme.accents)) return false;
	if (theme.scheme !== 'light' && theme.scheme !== 'dark') return false;
	const accents = Object.entries(theme.accents);
	return (
		COLOR_KEYS.every((k) => isColor(theme.colors[k])) &&
		accents.length > 0 &&
		accents.every(([k, v]) => isAccentKey(k) && isColor(v)) &&
		typeof theme.defaultAccent === 'string' &&
		Object.hasOwn(theme.accents, theme.defaultAccent)
	);
}

/**
 * previewStyle: the theme's painted properties (README "Derived tokens") as a style attribute for the preview box,
 * or null when a value is not a colour. Every declaration is `--name: #hex`; nothing else is ever written.
 */
export function previewStyle(theme: Theme, accent: string | null): string | null {
	if (!themeOK(theme)) return null;
	const vars = cssVariables(theme, derive(theme, accent));
	const out: string[] = [];
	for (const [name, value] of Object.entries(vars)) {
		if (!PROPERTY.test(name) || !PAINTED.test(value)) return null;
		out.push(`${name}: ${value}`);
	}
	return out.join('; ');
}

/** The id a new draft carries until it is saved (then freeOwnId names it). */
export const NEW_DRAFT_ID = 'own-new';

/**
 * startFrom: a draft from any theme. One of your themes is edited in place (`editingId` is its id); any other
 * theme becomes a new draft named by `copyName(name)` (cut to 64 code points).
 */
export function startFrom(
	theme: Theme & { own?: boolean },
	copyName: (name: string) => string
): { draft: Theme; editingId: string | null } {
	const own = theme.own === true && isOwnId(theme.id);
	const name = own ? theme.name : [...copyName(theme.name)].slice(0, 64).join('').trim() || theme.name;
	const draft: Theme = {
		id: own ? theme.id : NEW_DRAFT_ID,
		name,
		scheme: theme.scheme,
		colors: { ...theme.colors },
		accents: { ...theme.accents },
		defaultAccent: theme.defaultAccent
	};
	if (theme.family) draft.family = theme.family;
	return { draft, editingId: own ? theme.id : null };
}

/** The draft theme with one colour changed. */
export function withColor(draft: Theme, key: ColorKey, hex: string): Theme {
	return { ...draft, colors: { ...draft.colors, [key]: hex } };
}

/** The draft theme with one accent's colour changed. */
export function withAccent(draft: Theme, key: string, hex: string): Theme {
	return {
		...draft,
		accents: Object.fromEntries(Object.entries(draft.accents).map(([k, v]) => [k, k === key ? hex : v]))
	};
}

/** addAccent: a new accent (a copy of the default one's colour) at the end, up to ACCENT_LIMIT. */
export function addAccent(draft: Theme): Theme {
	const keys = Object.keys(draft.accents);
	if (keys.length >= ACCENT_LIMIT) return draft;
	return { ...draft, accents: { ...draft.accents, [nextAccentKey(keys)]: draft.accents[draft.defaultAccent] } };
}

/** removeAccent: drops an accent unless it is the last; the default moves to the first one left. */
export function removeAccent(draft: Theme, key: string): Theme {
	const left = Object.entries(draft.accents).filter(([k]) => k !== key);
	if (left.length === 0 || left.length === Object.keys(draft.accents).length) return draft;
	const accents = Object.fromEntries(left);
	return {
		...draft,
		accents,
		defaultAccent: Object.hasOwn(accents, draft.defaultAccent) ? draft.defaultAccent : left[0][0]
	};
}
