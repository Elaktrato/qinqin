// Settings → Appearance, the pure part: which themes a slot offers and which
// slots the mode shows, which accents a theme offers (3:1 on panel), the draft's
// change, and what the live preview paints.

import type { ListedTheme } from '#lib/api/themes.ts';
import { PLAIN_MEMBERS, type Appearance, type AppearanceChange, type Mode, type Slot } from '#lib/theme/appearance.ts';
import { accentChoices } from '#lib/theme/derive.ts';
import type { Theme } from '#lib/theme/types.ts';

/**
 * slotThemes: the themes a slot offers, in the server's order (the house themes first) with your own themes (#311) last, and the
 * chosen one even if it is of the other scheme, so it never vanishes from the picker.
 */
export function slotThemes(themes: readonly ListedTheme[], slot: Slot, chosen: string): ListedTheme[] {
	const offered = themes.filter((theme) => theme.scheme === slot || theme.id === chosen);
	return [...offered.filter((theme) => theme.own !== true), ...offered.filter((theme) => theme.own === true)];
}

/** visibleSlotsFor: the theme slots the mode uses, so the picker shows only those (System: both, light first). */
export function visibleSlotsFor(mode: Mode): Slot[] {
	return mode === 'system' ? ['light', 'dark'] : [mode];
}

export interface AccentOption {
	key: string;
	color: string;
}

/** accentOptions: the accents the picker offers (at least 3:1 on panel), in file order. */
export function accentOptions(theme: Theme): AccentOption[] {
	return accentChoices(theme).map((key) => ({ key, color: theme.accents[key] }));
}

/**
 * changeFrom: the change that writes every member of the draft; with
 * `saved`, only the members that differ from it (a slot whole, theme and
 * accent, when either changed), so a save leaves members changed elsewhere
 * since the page loaded alone.
 */
export function changeFrom(a: Appearance, saved?: Appearance): AppearanceChange {
	if (saved !== undefined) {
		const all = changeFrom(a);
		const before = changeFrom(saved);
		const out: Record<string, unknown> = {};
		for (const key of Object.keys(all) as (keyof AppearanceChange)[]) {
			if (JSON.stringify(all[key]) !== JSON.stringify(before[key])) out[key] = all[key];
		}
		return out as AppearanceChange;
	}
	const out: Record<string, unknown> = {
		light: { theme: a.light.theme, accent: a.light.accent },
		dark: { theme: a.dark.theme, accent: a.dark.accent }
	};
	for (const key of PLAIN_MEMBERS) out[key] = a[key];
	return out as AppearanceChange;
}

/** Whether the appearance draft differs from what is saved. */
export function isDirty(draft: Appearance, saved: Appearance): boolean {
	return JSON.stringify(changeFrom(draft)) !== JSON.stringify(changeFrom(saved));
}

/** previewOf: the draft as painted — the slot being edited, so a dark theme picked on a light device is seen. */
export function previewOf(draft: Appearance, editing: Slot | null): Appearance {
	return editing === null ? draft : { ...draft, mode: editing };
}
