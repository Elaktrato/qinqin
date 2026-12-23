// The reading settings (#234, docs/contracts/themes/README.md, "Reading
// settings") as custom properties on :root: app.css scales the root font size
// by --ui-scale and the line heights by --line-scale, the reading surfaces
// their study text by --study-scale, hanzi.css spaces Latin text by
// --reading-letter-spacing / --reading-word-spacing (never Chinese or Japanese
// study text), and --font-ui puts the Latin reading face first. The values of
// the last paint are kept on this device (`qinqin.reading.last.v1`) and
// static/boot/reading.js applies them before the app loads (it mirrors
// applyReading; a test runs both and compares).

import { ADJUSTMENTS, type Appearance, type LatinFont } from './appearance';
import type { InstalledFaces } from '#lib/fonts/hanzi.ts';

/** Per device, like the last theme tokens: the frame paints before the user is known. */
export const LAST_READING_KEY = 'qinqin.reading.last.v1';

/** app.css --font-ui: the interface stack the Latin faces fall back to. */
export const UI_FONT_STACK = "'Figtree', system-ui, -apple-system, 'Segoe UI', sans-serif";

export interface ReadingVars {
	'--ui-scale': string;
	'--study-scale': string;
	'--line-scale': string;
	'--reading-letter-spacing': string;
	'--reading-word-spacing': string;
	/** The line height of all other text (app.css body): null keeps the browser's normal; relaxed 1.5, loose 1.8. */
	'--body-line': string | null;
	/** The interface stack with the Latin face first; null: app.css's own. */
	'--font-ui': string | null;
}

/** The device's own copy of each face, then a fallback of the same intent. */
const LATIN_SYSTEM: Record<Exclude<LatinFont, 'default'>, string> = {
	legible: '"Atkinson Hyperlegible", Verdana',
	dyslexic: 'OpenDyslexic, "Comic Sans MS"'
};

/** latinStack: the interface font with a Latin reading face first (an installed pack's face, `qq-<face>-Latn`, first). */
export function latinStack(face: Exclude<LatinFont, 'default'>, installed: InstalledFaces): string {
	const pack = installed.has(`${face}-Latn`) ? `"qq-${face}-Latn", ` : '';
	return `${pack}${LATIN_SYSTEM[face]}, ${UI_FONT_STACK}`;
}

/** Text without a line height of its own is at the browser's `normal` (≈ 1.2); relaxed and loose set one. */
const BODY_LINE: Record<Appearance['lineSpacing'], string | null> = { normal: null, relaxed: '1.5', loose: '1.8' };

/** The reading settings' custom properties for an appearance; null removes a property. */
export function readingVars(a: Appearance, installed: InstalledFaces): ReadingVars {
	return {
		'--ui-scale': String(a.uiSize / 100),
		'--study-scale': String(a.studySize / 100),
		'--line-scale': String(ADJUSTMENTS.lineSpacing[a.lineSpacing]),
		'--reading-letter-spacing': ADJUSTMENTS.letterSpacing[a.letterSpacing],
		'--reading-word-spacing': ADJUSTMENTS.wordSpacing[a.wordSpacing],
		'--body-line': BODY_LINE[a.lineSpacing],
		'--font-ui': a.latinFont === 'default' ? null : latinStack(a.latinFont, installed)
	};
}

/** Sets the reading custom properties on the root element, removing the null ones. */
export function applyReading(v: ReadingVars, root: HTMLElement): void {
	for (const [name, value] of Object.entries(v)) {
		if (value === null) root.style.removeProperty(name);
		else root.style.setProperty(name, value);
	}
}

// What loadLastReading accepts (and static/boot/reading.js): exactly the values readingVars makes.
const PATTERNS: Record<keyof ReadingVars, RegExp> = {
	'--ui-scale': /^(1|1\.15|1\.3|1\.5)$/,
	'--study-scale': /^(1|1\.25|1\.5|1\.75|2)$/,
	'--line-scale': /^(1|1\.2|1\.4)$/,
	'--reading-letter-spacing': /^(0|0\.06|0\.12)em$/,
	'--reading-word-spacing': /^(0|0\.08|0\.16)em$/,
	'--body-line': /^(1\.5|1\.8)$/,
	'--font-ui': /^[A-Za-z0-9 ,"'-]{1,300}$/
};

function deviceStorage(): Storage | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null;
	}
}

/** Keeps the reading properties on the device for the next start; a storage failure is ignored. */
export function saveLastReading(v: ReadingVars, storage: Storage | null = deviceStorage()): void {
	try {
		storage?.setItem(LAST_READING_KEY, JSON.stringify(v));
	} catch {
		// Private mode, quota, blocked site data: the next start paints at the defaults.
	}
}

/** loadLastReading: the stored values, or null when there are none or they are not exactly what saveLastReading writes. */
export function loadLastReading(storage: Storage | null = deviceStorage()): ReadingVars | null {
	let v: unknown;
	try {
		const raw = storage?.getItem(LAST_READING_KEY) ?? null;
		if (raw === null) return null;
		v = JSON.parse(raw);
	} catch {
		return null;
	}
	if (typeof v !== 'object' || v === null || Array.isArray(v)) return null;
	const o = v as Record<string, unknown>;
	const keys = Object.keys(PATTERNS) as (keyof ReadingVars)[];
	if (Object.keys(o).length !== keys.length) return null;
	for (const k of keys) {
		const value = o[k];
		if ((k === '--font-ui' || k === '--body-line') && value === null) continue;
		if (typeof value !== 'string' || !PATTERNS[k].test(value)) return null;
	}
	return o as unknown as ReadingVars;
}
