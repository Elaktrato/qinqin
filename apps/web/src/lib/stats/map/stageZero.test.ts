// Mastery stage 0 ("not studied") against stage 1: the ramp's first two
// steps (--stage-none = hair, --stage-new = accent at 14%) are about 1.0-1.05:1
// apart in every theme, so colour cannot tell them apart. Stage 0 is drawn
// as the contract says -- no fill, an outline -- and the outline carries a
// shape cue. Its colour is --muted, at least 3:1 on the panel in every
// built-in theme; --line is a 1.33-2.79:1 hairline in 14 of 15 (Dracula 3.03).
// The map cell is a stage mark (#363: a muted glyph, no bar); the legend/bar
// swatches are dashed.
import { describe, expect, it } from 'vitest';
import { ratio } from '#lib/theme/contrast.ts';
import { BUILTIN_THEMES } from '#lib/theme/testing/builtinThemes.ts';
import grid from './CharGrid.svelte?raw';
import bar from './MapStageBar.svelte?raw';
import summary from '#lib/widgets/CharacterMapSummary.svelte?raw';
import tip from './CellTip.svelte?raw';

/** The declarations of the rules whose selector ends in `.st-none`. */
function unknown(src: string): string {
	const css = src.slice(src.indexOf('<style>'));
	return [...css.matchAll(/[^{}]*\.st-none\s*\{([^}]*)\}/g)].map((m) => m[1]).join(';');
}

describe.each([
	['MapStageBar', bar],
	['CellTip', tip]
])('%s', (_name, src) => {
	it('draws stage 0 without the ramp fill', () => {
		const d = unknown(src);
		expect(d).not.toMatch(/--stage-none|--st-none-bar/);
		expect(d).toMatch(/transparent/);
	});

	it('draws stage 0 as a shape cue', () => {
		const d = unknown(src);
		expect(d).toMatch(/box-shadow|outline|dashed|dotted/);
	});
});

describe('the map cell and its legend cues', () => {
	it('the map cell (a stage mark, #363) is a muted glyph with no bar', () => {
		expect(unknown(grid)).toMatch(/color:\s*var\(--readable-muted\)/);
		expect(grid).not.toMatch(/\.st-none \.bar/);
	});

	it.each([
		['MapStageBar', bar],
		['CellTip', tip]
	])('%s’s stage-0 outline names --muted', (_name, src) => {
		expect(unknown(src)).toMatch(/--muted/);
	});

	it('CharacterMapSummary’s stage-0 edge is --muted', () => {
		expect(summary).toMatch(/--st-none-edge:\s*var\(--muted\)/);
	});

	it('--muted is at least 3:1 on every built-in panel', () => {
		for (const theme of BUILTIN_THEMES) {
			expect(
				ratio(theme.colors.muted, theme.colors.panel),
				`${theme.id}: --muted on --panel`
			).toBeGreaterThanOrEqual(3);
		}
	});

	it.each([
		['MapStageBar', bar],
		['CharacterMapSummary', summary]
	])('%s keeps a dashed stage-0 swatch', (_name, src) => {
		expect(unknown(src)).toMatch(/dashed/);
	});
});
