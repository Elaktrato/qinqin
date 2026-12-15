// The Characters view's contrast (#363): a cell is a stage mark — the glyph in --text on the page, its stage in a
// bar under it — so the glyph's pair is the theme contract's own text/panel check. Not studied is a muted glyph
// (--readable-muted); the tip and the bar swatches use --muted, which is at least 3:1 on --panel.
import { describe, expect, it } from 'vitest';
import { ratio } from '#lib/theme/contrast.ts';
import { BUILTIN_THEMES } from '#lib/theme/testing/builtinThemes.ts';
import grid from './CharGrid.svelte?raw';
import bar from './MapStageBar.svelte?raw';
import tip from './CellTip.svelte?raw';

const styleOf = (source: string): string => source.slice(source.indexOf('<style>'));
const mapSources: [string, string][] = [
	['CharGrid', grid],
	['MapStageBar', bar],
	['CellTip', tip]
];

describe('mastery text contrast (the plan’s m0-m4 ≥ 4.5:1 check)', () => {
	it('writes the glyph in --text on the page, its stage in the bar under it', () => {
		const css = styleOf(grid);
		expect(grid).toMatch(
			/<span class="glyph">\{cell\.char\.c\}<\/span><span class="bar" aria-hidden="true"><\/span>/
		);
		expect(css).toMatch(/\.cell\s*\{[^}]*color:\s*var\(--text\)/);
		expect(css).not.toMatch(/\.glyph\s*\{[^}]*background/);
	});

	it('every built-in theme’s text on panel is at least 4.5:1 (the glyph’s effective pair)', () => {
		for (const theme of BUILTIN_THEMES) {
			expect(
				ratio(theme.colors.text, theme.colors.panel),
				`${theme.id}: --text on --panel`
			).toBeGreaterThanOrEqual(4.5);
		}
	});

	it('stage 0 is a muted glyph with no bar', () => {
		expect(styleOf(grid)).toMatch(/\.st-none\s*\{[^}]*color:\s*var\(--readable-muted\)/);
		expect(styleOf(grid)).not.toMatch(/\.st-none \.bar/);
	});

	it('the stage-0 outlines use --muted, at least 3:1 on every built-in panel', () => {
		for (const theme of BUILTIN_THEMES) {
			expect(
				ratio(theme.colors.muted, theme.colors.panel),
				`${theme.id}: --muted on --panel`
			).toBeGreaterThanOrEqual(3);
		}
		for (const [name, source] of mapSources) {
			expect(source, `${name} names --muted for stage 0`).toMatch(/--muted/);
		}
	});

	it('gives each 34 px cell a --hit target on coarse pointers', () => {
		const css = styleOf(grid);
		expect(css).toMatch(/@media \(pointer: coarse\)/);
		expect(css).toMatch(/--hit/);
		expect(css).toMatch(/\.cell::before\s*\{[^}]*inset:/);
	});
});
