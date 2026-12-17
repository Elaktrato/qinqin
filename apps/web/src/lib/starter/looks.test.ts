import { describe, expect, it } from 'vitest';
import { DEFAULT_APPEARANCE } from '#lib/theme/appearance.ts';
import type { SetupTheme } from './looks';
import { applyChange, lookChange, lookOf, looksFor, setupLooks } from './looks';

const theme = (id: string, family: string, scheme: 'light' | 'dark', own = false): SetupTheme =>
	({ id, name: id, family, scheme, own, colors: {}, accents: {}, defaultAccent: '' }) as unknown as SetupTheme;

const list = [
	theme('qinqin-day', 'qinqin', 'light'),
	theme('qinqin-night', 'qinqin', 'dark'),
	theme('qinqin-deep', 'qinqin', 'dark'),
	theme('qinqin-contrast-light', 'qinqin', 'light'),
	theme('latte', 'Catppuccin', 'light'),
	theme('mocha', 'Catppuccin', 'dark'),
	theme('dracula', 'Dracula', 'dark'),
	theme('mine', 'Mine', 'light', true)
];

describe('looks (Setup step 5)', () => {
	it('one look per family, its first light and first dark theme; no high-contrast or own themes', () => {
		const looks = setupLooks(list);
		expect(looks.map((l) => [l.family, l.light?.id ?? null, l.dark?.id ?? null])).toEqual([
			['qinqin', 'qinqin-day', 'qinqin-night'],
			['Catppuccin', 'latte', 'mocha'],
			['Dracula', null, 'dracula']
		]);
	});

	it('a mode offers the looks it can paint', () => {
		const looks = setupLooks(list);
		expect(looksFor(looks, 'light').map((l) => l.family)).toEqual(['qinqin', 'Catppuccin']);
		expect(looksFor(looks, 'dark').map((l) => l.family)).toEqual(['qinqin', 'Catppuccin', 'Dracula']);
		expect(looksFor(looks, 'system')).toHaveLength(3);
		// The chosen look stays listed.
		expect(looksFor(looks, 'light', 'Dracula').map((l) => l.family)).toEqual(['qinqin', 'Catppuccin', 'Dracula']);
	});

	it('finds the look painted now (the default is qinqin), else none', () => {
		const looks = setupLooks(list);
		expect(lookOf(looks, DEFAULT_APPEARANCE)).toBe('qinqin');
		expect(lookOf(looks, { light: { theme: 'x', accent: null }, dark: { theme: 'y', accent: null } })).toBeNull();
	});

	it('writes the mode and each slot the look has, with the theme’s own accent', () => {
		const looks = setupLooks(list);
		const dracula = looks.find((l) => l.family === 'Dracula')!;
		expect(lookChange('dark', dracula)).toEqual({ mode: 'dark', dark: { theme: 'dracula', accent: null } });
		expect(lookChange('system', null)).toEqual({ mode: 'system' });
		// Untouched: nothing to write.
		expect(lookChange(null, null)).toEqual({});
		const previewed = applyChange(DEFAULT_APPEARANCE, lookChange('dark', dracula));
		expect(previewed.mode).toBe('dark');
		expect(previewed.dark).toEqual({ theme: 'dracula', accent: null });
		expect(previewed.light).toEqual(DEFAULT_APPEARANCE.light);
	});
});
