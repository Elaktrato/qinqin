import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/themes/appearance.json';
import {
	ADJUSTMENTS,
	APPEARANCE_KEY,
	DEFAULT_APPEARANCE,
	parseAppearance,
	resolveAppearance,
	writeAppearance,
	type AppearanceChange
} from './appearance';
import { accentChoices } from './derive';
import { BUILTIN_THEMES } from './testing/builtinThemes';

describe('docs/contracts/themes/appearance.json', () => {
	it('names the row', () => {
		expect(APPEARANCE_KEY).toBe(fixture.key);
	});

	it('has the defaults and adjustments', () => {
		const { version, ...rest } = fixture.defaults;
		expect(version).toBe(1);
		expect(DEFAULT_APPEARANCE).toEqual(rest);
		expect(ADJUSTMENTS).toEqual(fixture.adjustments);
	});

	it('parses the example row', () => {
		const { version: _v, ...rest } = fixture.row;
		expect(parseAppearance(fixture.row)).toEqual(rest);
	});

	it.each(fixture.parse)('parse: $name', ({ value, expect: want }) => {
		expect(parseAppearance(value)).toEqual(want);
	});

	it.each(fixture.resolve)('resolve: $name', (c) => {
		const prefersMore = 'prefersMore' in c ? c.prefersMore === true : false;
		expect(resolveAppearance(parseAppearance(c.value), fixture.themes, c.prefersDark, prefersMore)).toEqual(
			c.expect
		);
	});

	it.each(fixture.write)('write: $name', ({ stored, change, expect: want }) => {
		expect(writeAppearance(stored, change as AppearanceChange)).toEqual(want);
	});

	it('never changes the stored value it is given', () => {
		const stored = structuredClone(fixture.row);
		writeAppearance(stored, { dark: { theme: 'catppuccin-mocha' } });
		expect(stored).toEqual(fixture.row);
	});

	it('falls back to the first theme of the scheme when even the default theme is missing', () => {
		const themes = [{ id: 'nord', scheme: 'dark', defaultAccent: 'frost', accentChoices: ['frost'] }];
		expect(resolveAppearance(parseAppearance(null), themes, true)).toEqual({
			slot: 'dark',
			theme: 'nord',
			accent: 'frost'
		});
	});

	// Solarized Light and Dark left the built-in themes (their face initial stays below 4.5:1, 2026-12-06): a person
	// who had chosen one keeps the stored row (never rewritten) and is painted the slot's house default, with no error.
	it.each([
		{
			slot: 'light',
			id: 'solarized-light',
			accent: 'magenta',
			want: { slot: 'light', theme: 'qinqin-day', accent: 'azure' }
		},
		{
			slot: 'dark',
			id: 'solarized-dark',
			accent: 'blue',
			want: { slot: 'dark', theme: 'qinqin-night', accent: 'cyan' }
		},
		{
			slot: 'dark',
			id: 'solarized-dark',
			accent: null,
			want: { slot: 'dark', theme: 'qinqin-night', accent: 'cyan' }
		}
	] as const)('a stored $id ($accent) paints the house default of the $slot slot', ({ slot, id, accent, want }) => {
		const installed = BUILTIN_THEMES.map((t) => ({ ...t, accentChoices: accentChoices(t) }));
		const row = { version: 1, mode: slot, [slot]: { theme: id, accent } };
		const a = parseAppearance(row);
		expect(a[slot].theme).toBe(id);
		expect(resolveAppearance(a, installed, slot === 'dark')).toEqual(want);
	});
});
