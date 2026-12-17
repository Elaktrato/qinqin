// Setup's look (step 5): light, dark or the device's choice, and a look: a theme family, painting its first light
// theme in the light slot and its first dark one in the dark slot (a family with only one scheme leaves the other
// slot as it is). The high-contrast themes are left out (Settings → Easier reading has them, `contrast`), and so are
// the learner's own themes (a new account has none). Each choice is previewed live; Continue saves it.
// Pure: the looks of a theme list, the change a choice writes.

import { HIGH_CONTRAST_THEMES, type AppearanceChange, type Appearance, type Mode } from '#lib/theme/appearance.ts';
import type { Theme } from '#lib/theme/types.ts';

export interface SetupTheme extends Theme {
	family?: string;
	own?: boolean;
}

export interface Look<T extends SetupTheme = SetupTheme> {
	/** The family's name (its key too). */
	family: string;
	light: T | null;
	dark: T | null;
}

const HIGH_CONTRAST: readonly string[] = Object.values(HIGH_CONTRAST_THEMES);

/** setupLooks: one look per theme family, in the list's order; themes without a family are their own look. */
export function setupLooks<T extends SetupTheme>(themes: readonly T[]): Look<T>[] {
	const out: Look<T>[] = [];
	for (const theme of themes) {
		if (theme.own === true || HIGH_CONTRAST.includes(theme.id)) continue;
		const family = theme.family || theme.name;
		let look = out.find((l) => l.family === family);
		if (look === undefined) {
			look = { family, light: null, dark: null };
			out.push(look);
		}
		if (look[theme.scheme] === null) look[theme.scheme] = theme;
	}
	return out;
}

/** lookOf: the look whose themes are the appearance's (both slots it has), else null. */
export function lookOf<T extends SetupTheme>(
	looks: readonly Look<T>[],
	a: Pick<Appearance, 'light' | 'dark'>
): string | null {
	const match = looks.find(
		(l) =>
			(l.light === null || l.light.id === a.light.theme) &&
			(l.dark === null || l.dark.id === a.dark.theme) &&
			(l.light !== null || l.dark !== null)
	);
	return match?.family ?? null;
}

/**
 * lookChange: what a mode and a look write (each slot of the look with the theme's own accent); null for either
 * writes nothing for it, so an untouched step keeps the saved mode, themes and accents.
 */
export function lookChange(mode: Mode | null, look: Look | null): AppearanceChange {
	const change: AppearanceChange = {};
	if (mode !== null) change.mode = mode;
	if (look?.light) change.light = { theme: look.light.id, accent: null };
	if (look?.dark) change.dark = { theme: look.dark.id, accent: null };
	return change;
}

/** applyChange: an appearance with a change applied, for the live preview. */
export function applyChange(a: Appearance, change: AppearanceChange): Appearance {
	return {
		...a,
		mode: change.mode ?? a.mode,
		light: { ...a.light, ...change.light },
		dark: { ...a.dark, ...change.dark }
	};
}

/**
 * looksFor: the looks a mode can paint: those with a theme of its scheme (every look for the device's choice), and
 * the chosen one whatever it has, so the choice never leaves the list.
 */
export function looksFor<T extends SetupTheme>(
	looks: readonly Look<T>[],
	mode: Mode,
	chosen: string | null = null
): Look<T>[] {
	return mode === 'system' ? [...looks] : looks.filter((l) => l[mode] !== null || l.family === chosen);
}
