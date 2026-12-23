// The person's appearance: the user-global keyed row
// `appearance` (docs/contracts/themes/README.md, "The appearance row";
// fixtures in docs/contracts/themes/appearance.json). Pure: parse a stored
// value, resolve which theme and accent are painted, write a change while
// keeping every member this client does not know.

import { fallbackTheme } from './fallback';

export const APPEARANCE_KEY = 'appearance';
const VERSION = 1;

export const MODES = ['system', 'light', 'dark'] as const;
export type Mode = (typeof MODES)[number];
export const SLOTS = ['light', 'dark'] as const;
export type Slot = (typeof SLOTS)[number];
export const CORNERS = ['sharp', 'soft', 'round'] as const;
export type Corners = (typeof CORNERS)[number];
export const SPACINGS = ['compact', 'comfortable'] as const;
export type Spacing = (typeof SPACINGS)[number];
export const HANZI_FONTS = ['sans', 'serif', 'kai'] as const;
export type HanziFont = (typeof HANZI_FONTS)[number];

// The reading settings (#234).
export const LATIN_FONTS = ['default', 'legible', 'dyslexic'] as const;
export type LatinFont = (typeof LATIN_FONTS)[number];
/** Interface text size in percent of the browser's own size. */
export const UI_SIZES = [100, 115, 130, 150] as const;
/** Study text size in percent, on the reading surfaces. */
export const STUDY_SIZES = [100, 125, 150, 175, 200] as const;
export const LINE_SPACINGS = ['normal', 'relaxed', 'loose'] as const;
export type LineSpacing = (typeof LINE_SPACINGS)[number];
export const TEXT_SPACINGS = ['normal', 'wide', 'wider'] as const;
export type TextSpacing = (typeof TEXT_SPACINGS)[number];
export const CONTRASTS = ['system', 'standard', 'high'] as const;
export type Contrast = (typeof CONTRASTS)[number];
/** The high-contrast theme of each slot's scheme (server themes.HighContrastLight/Dark). */
export const HIGH_CONTRAST_THEMES = { light: 'qinqin-contrast-light', dark: 'qinqin-contrast-dark' } as const;

export interface SlotChoice {
	theme: string;
	/** An accent key, or null: the theme's own choice (its default accent). */
	accent: string | null;
}

export interface Appearance {
	mode: Mode;
	light: SlotChoice;
	dark: SlotChoice;
	corners: Corners;
	spacing: Spacing;
	hanziFont: HanziFont;
	latinFont: LatinFont;
	uiSize: number;
	studySize: number;
	lineSpacing: LineSpacing;
	letterSpacing: TextSpacing;
	wordSpacing: TextSpacing;
	contrast: Contrast;
	readingRuler: boolean;
	/** The water (#357): koi in the background of Study and the course. */
	koi: boolean;
	/** The water (#357): ripples and koi move (still also under reduced motion). */
	waterMotion: boolean;
}

/** The members a change can set besides the two slots. */
export const PLAIN_MEMBERS = [
	'mode',
	'corners',
	'spacing',
	'hanziFont',
	'latinFont',
	'uiSize',
	'studySize',
	'lineSpacing',
	'letterSpacing',
	'wordSpacing',
	'contrast',
	'readingRuler',
	'koi',
	'waterMotion'
] as const;

export interface AppearanceChange {
	mode?: Mode;
	light?: Partial<SlotChoice>;
	dark?: Partial<SlotChoice>;
	corners?: Corners;
	spacing?: Spacing;
	hanziFont?: HanziFont;
	latinFont?: LatinFont;
	uiSize?: number;
	studySize?: number;
	lineSpacing?: LineSpacing;
	letterSpacing?: TextSpacing;
	wordSpacing?: TextSpacing;
	contrast?: Contrast;
	readingRuler?: boolean;
	koi?: boolean;
	waterMotion?: boolean;
}

/** What resolve needs of an installed theme (accentChoices from derive.ts). */
export interface ResolvableTheme {
	id: string;
	scheme?: string;
	defaultAccent: string;
	accentChoices: readonly string[];
}

export interface Resolved {
	slot: Slot;
	theme: string;
	accent: string;
}

export const DEFAULT_APPEARANCE: Readonly<Appearance> = Object.freeze({
	mode: 'system',
	light: Object.freeze({ theme: 'qinqin-day', accent: 'azure' }),
	dark: Object.freeze({ theme: 'qinqin-night', accent: 'cyan' }),
	corners: 'soft',
	spacing: 'comfortable',
	hanziFont: 'sans',
	latinFont: 'default',
	uiSize: 100,
	studySize: 100,
	lineSpacing: 'normal',
	letterSpacing: 'normal',
	wordSpacing: 'normal',
	contrast: 'system',
	readingRuler: false,
	koi: true,
	waterMotion: true
}) as Readonly<Appearance>;

/** The person's adjustments: corner radius in px, the spacing factor, the font choices, the reading settings. */
export const ADJUSTMENTS = {
	corners: { sharp: 4, soft: 10, round: 16 },
	spacing: { compact: 0.75, comfortable: 1 },
	hanziFont: [...HANZI_FONTS],
	latinFont: { default: null, legible: 'legible', dyslexic: 'dyslexic' },
	uiSize: [...UI_SIZES],
	studySize: [...STUDY_SIZES],
	lineSpacing: { normal: 1, relaxed: 1.2, loose: 1.4 },
	letterSpacing: { normal: '0em', wide: '0.06em', wider: '0.12em' },
	wordSpacing: { normal: '0em', wide: '0.08em', wider: '0.16em' },
	contrast: { ...HIGH_CONTRAST_THEMES }
} as const;

/**
 * snapSize: a finite number to the nearest of `sizes` (ascending; a tie goes
 * to the smaller, beyond the ends the end), anything else `fallback`.
 */
export function snapSize(v: unknown, sizes: readonly number[], fallback: number): number {
	if (typeof v !== 'number' || !Number.isFinite(v)) return fallback;
	let best = sizes[0];
	for (const s of sizes) if (Math.abs(s - v) < Math.abs(best - v)) best = s;
	return best;
}

const THEME_ID = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const ACCENT_KEY = /^[a-z][a-z0-9-]{0,31}$/;

function isObject(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function oneOf<T extends string>(list: readonly T[], v: unknown, fallback: T): T {
	return typeof v === 'string' && (list as readonly string[]).includes(v) ? (v as T) : fallback;
}

/** isThemeId: the theme id grammar of theme-file.json (≤ 64 bytes). */
export function isThemeId(v: unknown): v is string {
	return typeof v === 'string' && v.length <= 64 && THEME_ID.test(v);
}

/** Whether a value is a well-formed accent key. */
export function isAccentKey(v: unknown): v is string {
	return typeof v === 'string' && ACCENT_KEY.test(v);
}

function parseSlot(v: unknown, fallback: SlotChoice): SlotChoice {
	if (!isObject(v)) return { ...fallback };
	return {
		theme: isThemeId(v.theme) ? v.theme : fallback.theme,
		accent: isAccentKey(v.accent) ? v.accent : null
	};
}

function isRow(v: unknown): v is Record<string, unknown> {
	return isObject(v) && typeof v.version === 'number' && Number.isInteger(v.version) && v.version >= VERSION;
}

function defaults(): Appearance {
	return {
		...DEFAULT_APPEARANCE,
		light: { ...DEFAULT_APPEARANCE.light },
		dark: { ...DEFAULT_APPEARANCE.dark }
	};
}

/**
 * parseAppearance reads a stored value (null = no row). Not an object, or no
 * integer version ≥ 1: the defaults. Each member falls back on its own; a
 * newer version is read leniently.
 */
export function parseAppearance(value: unknown): Appearance {
	if (!isRow(value)) return defaults();
	const d = DEFAULT_APPEARANCE;
	return {
		mode: oneOf(MODES, value.mode, d.mode),
		light: parseSlot(value.light, d.light),
		dark: parseSlot(value.dark, d.dark),
		corners: oneOf(CORNERS, value.corners, d.corners),
		spacing: oneOf(SPACINGS, value.spacing, d.spacing),
		hanziFont: oneOf(HANZI_FONTS, value.hanziFont, d.hanziFont),
		latinFont: oneOf(LATIN_FONTS, value.latinFont, d.latinFont),
		uiSize: snapSize(value.uiSize, UI_SIZES, d.uiSize),
		studySize: snapSize(value.studySize, STUDY_SIZES, d.studySize),
		lineSpacing: oneOf(LINE_SPACINGS, value.lineSpacing, d.lineSpacing),
		letterSpacing: oneOf(TEXT_SPACINGS, value.letterSpacing, d.letterSpacing),
		wordSpacing: oneOf(TEXT_SPACINGS, value.wordSpacing, d.wordSpacing),
		contrast: oneOf(CONTRASTS, value.contrast, d.contrast),
		readingRuler: typeof value.readingRuler === 'boolean' ? value.readingRuler : d.readingRuler,
		koi: typeof value.koi === 'boolean' ? value.koi : d.koi,
		waterMotion: typeof value.waterMotion === 'boolean' ? value.waterMotion : d.waterMotion
	};
}

/** slotFor: the slot a mode paints (system follows the device). */
export function slotFor(mode: Mode, prefersDark: boolean): Slot {
	if (mode === 'system') return prefersDark ? 'dark' : 'light';
	return mode;
}

/** highContrast: whether the high-contrast theme of the slot's scheme is painted (#234). */
export function highContrast(a: Pick<Appearance, 'contrast'>, prefersMore: boolean): boolean {
	return a.contrast === 'high' || (a.contrast === 'system' && prefersMore);
}

/**
 * resolveAppearance: the slot, theme and accent painted. A theme that is not
 * installed (a removed pack) falls back to the slot's default theme (or, if
 * even that is missing, the first installed theme of the slot's scheme); the
 * stored accent is tried on whichever theme is painted, else its default.
 * With high contrast (`contrast: high`, or `system` on a device that prefers
 * more contrast) the slot paints the high-contrast theme of its scheme, when
 * it is installed.
 */
export function resolveAppearance(
	a: Appearance,
	themes: readonly ResolvableTheme[],
	prefersDark: boolean,
	prefersMore = false
): Resolved {
	const slot = slotFor(a.mode, prefersDark);
	const choice = a[slot];
	const fallbackId = DEFAULT_APPEARANCE[slot].theme;
	const contrastTheme = highContrast(a, prefersMore)
		? themes.find((th) => th.id === HIGH_CONTRAST_THEMES[slot])
		: undefined;
	const theme =
		contrastTheme ??
		themes.find((th) => th.id === choice.theme) ??
		themes.find((th) => th.id === fallbackId) ??
		themes.find((th) => th.scheme === slot);
	if (!theme) {
		return { slot, theme: fallbackId, accent: choice.accent ?? fallbackTheme(slot).defaultAccent };
	}
	const accent =
		choice.accent !== null && theme.accentChoices.includes(choice.accent) ? choice.accent : theme.defaultAccent;
	return { slot, theme: theme.id, accent };
}

/**
 * writeAppearance: the value to PUT for a change. Starts from the stored
 * row when it is one (unknown top-level and slot members kept), else the
 * defaults; sets the changed members and `version: 1`. Never mutates
 * `stored`.
 */
export function writeAppearance(stored: unknown, change: AppearanceChange): Record<string, unknown> {
	// A JSON copy: the stored value is JSON (and may be a reactive proxy).
	const base = JSON.parse(JSON.stringify(isRow(stored) ? stored : defaults())) as Record<string, unknown>;
	base.version = VERSION;
	for (const key of PLAIN_MEMBERS) {
		if (change[key] !== undefined) base[key] = change[key];
	}
	for (const slot of SLOTS) {
		const c = change[slot];
		if (c === undefined) continue;
		const prev = isObject(base[slot]) ? (base[slot] as Record<string, unknown>) : { ...DEFAULT_APPEARANCE[slot] };
		base[slot] = { ...prev, ...c };
	}
	return base;
}
