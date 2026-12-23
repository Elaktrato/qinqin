// The on-screen keyboard for typed answers (#712, Russian plan R11): the keys of a writing system that has a layout
// (Cyrillic: ЙЦУКЕН, with ё and ъ, or the phonetic order ЯВЕРТЫ; Hangul: the 2-set layout with Shift), and whether a workspace shows it. The layout follows
// the language profile's writing systems (profiles.ts), not a language code. The setting is kept per workspace on this
// device (localStorage, `qinqin.screenKeyboard.<id>`): whether a person needs it depends on the device's own
// keyboard, so it does not sync. Off and in the standard order until the person turns it on (plan ruling R11.1).

import { profileOf } from './profiles';

/** The order of the letter keys: the standard layout of the language, or the phonetic one. */
export type KeyOrder = 'standard' | 'phonetic';
export const KEY_ORDERS: readonly KeyOrder[] = ['standard', 'phonetic'];

/** A layout's letter keys, as rows of key texts, in each order. */
export interface KeyboardLayout {
	readonly standard: readonly (readonly string[])[];
	/** The phonetic order, where the language has one (Cyrillic). */
	readonly phonetic?: readonly (readonly string[])[];
	/** The keys with Shift held (Hangul's tense consonants and ㅒ ㅖ), where the layout has a Shift key. */
	readonly shifted?: readonly (readonly string[])[];
	/** The keys are jamo the keyboard joins into syllable blocks (Hangul 2-set, lib/languages/hangulInput.ts). */
	readonly compose?: 'hangul';
}

const rows = (...lines: string[]): string[][] => lines.map((line) => [...line]);

/** The layouts by writing-system id (the scripts trainer's ids, profiles.ts `writingSystems`). */
const LAYOUTS: Readonly<Record<string, KeyboardLayout>> = {
	// ЙЦУКЕН as on a Russian keyboard; ё (left of 1 there) closes the third row. The phonetic order puts a letter on
	// the Latin key that sounds alike (Q я, W в, E е, R р, T т, Y ы …), as the "Russian – Phonetic" (ЯВЕРТЫ) layouts
	// do; the letters those layouts place differently (ь, э, ю, ё, ъ) close the rows.
	cyrillic: {
		standard: rows('йцукенгшщзхъ', 'фывапролджэ', 'ячсмитьбюё'),
		phonetic: rows('явертыуиопшщ', 'асдфгчйкльэ', 'зхцжбнмюёъ')
	},
	// The Korean 2-set (두벌식) layout as on every Korean keyboard: consonants on the left hand, vowels on the right;
	// Shift gives the tense consonants ㅃ ㅉ ㄸ ㄲ ㅆ and the vowels ㅒ ㅖ (Korean plan K11). The keys are jamo that the
	// keyboard joins into syllable blocks.
	hangul: {
		standard: rows('ㅂㅈㄷㄱㅅㅛㅕㅑㅐㅔ', 'ㅁㄴㅇㄹㅎㅗㅓㅏㅣ', 'ㅋㅌㅊㅍㅠㅜㅡ'),
		shifted: rows('ㅃㅉㄸㄲㅆㅛㅕㅑㅒㅖ', 'ㅁㄴㅇㄹㅎㅗㅓㅏㅣ', 'ㅋㅌㅊㅍㅠㅜㅡ'),
		compose: 'hangul'
	}
};

/** keyboardLayoutOf: the on-screen layout of a language (its first writing system that has one), or null. */
export function keyboardLayoutOf(language: string | null | undefined): KeyboardLayout | null {
	if (!language) return null;
	for (const system of profileOf(language).writingSystems) {
		const layout = LAYOUTS[system];
		if (layout !== undefined) return layout;
	}
	return null;
}

/** A workspace's keyboard setting on this device. */
export interface ScreenKeyboardPrefs {
	on: boolean;
	order: KeyOrder;
}

export const SCREEN_KEYBOARD_DEFAULTS: Readonly<ScreenKeyboardPrefs> = Object.freeze({ on: false, order: 'standard' });

const storageKey = (workspaceId: number) => `qinqin.screenKeyboard.${workspaceId}`;

/** readScreenKeyboard: the workspace's setting; the default for anything missing or not written by this module. */
export function readScreenKeyboard(storage: Storage | null, workspaceId: number): ScreenKeyboardPrefs {
	let raw: unknown;
	try {
		const text = storage?.getItem(storageKey(workspaceId));
		raw = text ? JSON.parse(text) : null;
	} catch {
		raw = null;
	}
	const stored = typeof raw === 'object' && raw !== null ? (raw as Record<string, unknown>) : {};
	return {
		on: typeof stored.on === 'boolean' ? stored.on : SCREEN_KEYBOARD_DEFAULTS.on,
		order: KEY_ORDERS.find((o) => o === stored.order) ?? SCREEN_KEYBOARD_DEFAULTS.order
	};
}

/** writeScreenKeyboard keeps the setting; the default is stored as nothing. No storage: it lasts for this page. */
export function writeScreenKeyboard(storage: Storage | null, workspaceId: number, prefs: ScreenKeyboardPrefs): void {
	try {
		if (prefs.on === SCREEN_KEYBOARD_DEFAULTS.on && prefs.order === SCREEN_KEYBOARD_DEFAULTS.order)
			storage?.removeItem(storageKey(workspaceId));
		else storage?.setItem(storageKey(workspaceId), JSON.stringify({ on: prefs.on, order: prefs.order }));
	} catch {
		// No storage (a private window): the choice lasts for this page only.
	}
}

/** forgetScreenKeyboard drops a deleted workspace's setting. */
export function forgetScreenKeyboard(storage: Storage | null, workspaceId: number): void {
	writeScreenKeyboard(storage, workspaceId, SCREEN_KEYBOARD_DEFAULTS);
}
