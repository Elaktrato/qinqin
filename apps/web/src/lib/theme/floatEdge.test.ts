// The floating layer's edge (docs/contracts/themes/README.md, `floatEdge`) over every built-in theme: on a dark
// theme a 1px outline at least 3:1 on every surface a menu, popup, sheet or dialog sits on or holds (panel,
// raised, chrome; WCAG 1.4.11), since the float shadow does not show on a dark page; on a light theme the hairline
// it always had. The dark values are pinned, so a theme or rule change that moves one shows up here.
import { describe, expect, it } from 'vitest';
import { MIN_GRAPH, ratio } from './contrast';
import { cssVariables, derive } from './derive';
import { BUILTIN_THEMES } from './testing/builtinThemes';

/** id -> the edge and its ratios on [chrome, panel, raised]. */
const DARK: Record<string, { edge: string; ratios: [number, number, number] }> = {
	'catppuccin-frappe': { edge: '#8a92af', ratios: [4.87, 3.99, 3.07] },
	'catppuccin-macchiato': { edge: '#7f86a1', ratios: [4.83, 4.09, 3.11] },
	'catppuccin-mocha': { edge: '#7e839b', ratios: [5.01, 4.38, 3.36] },
	dracula: { edge: '#9a9b9d', ratios: [5.68, 5.12, 3.29] },
	'everforest-dark': { edge: '#918c7e', ratios: [4.34, 3.72, 3.22] },
	gruvbox: { edge: '#8a826d', ratios: [4.29, 3.86, 3.03] },
	'kanagawa-wave': { edge: '#7e7b71', ratios: [4.25, 3.86, 3.34] },
	nord: { edge: '#8d929a', ratios: [4.66, 3.99, 3.22] },
	'qinqin-night': { edge: '#797385', ratios: [3.78, 3.78, 3.24] },
	'qinqin-deep': { edge: '#8490a9', ratios: [5.38, 3.75, 3.06] },
	'qinqin-contrast-dark': { edge: '#ffffff', ratios: [19.8, 21, 16.48] },
	'qinqin-neon-dark': { edge: '#76767a', ratios: [4.35, 4.03, 3.5] },
	'qinqin-pigment-dark': { edge: '#747787', ratios: [4.2, 3.81, 3.19] },
	'qinqin-pop-dark': { edge: '#857782', ratios: [4.41, 4.01, 3.4] },
	'rose-pine': { edge: '#767487', ratios: [3.88, 3.63, 3.34] },
	'rose-pine-moon': { edge: '#85839a', ratios: [4.25, 3.91, 3.16] },
	'tokyo-night': { edge: '#6d738e', ratios: [3.85, 3.66, 3.34] }
};

describe.each(BUILTIN_THEMES.map((theme) => ({ id: theme.id, theme })))('$id', ({ theme }) => {
	const d = derive(theme, null);
	const c = theme.colors;

	it('paints --float-edge', () => {
		expect(cssVariables(theme, d)['--float-edge']).toBe(d.floatEdge);
	});

	if (theme.scheme === 'light') {
		it('keeps the hairline on a light theme', () => {
			expect(d.floatEdge).toBe(d.hair);
		});
		return;
	}

	it('is at least 3:1 on chrome, panel and raised', () => {
		for (const s of ['chrome', 'panel', 'raised'] as const) {
			expect(ratio(d.floatEdge, c[s]), s).toBeGreaterThanOrEqual(MIN_GRAPH);
		}
	});

	it('has the pinned value and ratios', () => {
		expect(DARK[theme.id], 'a new dark theme: pin its edge here').toBeDefined();
		expect(d.floatEdge).toBe(DARK[theme.id].edge);
		expect([ratio(d.floatEdge, c.chrome), ratio(d.floatEdge, c.panel), ratio(d.floatEdge, c.raised)]).toEqual(
			DARK[theme.id].ratios
		);
	});
});

describe('the pinned table', () => {
	it('lists exactly the built-in dark themes', () => {
		const dark = BUILTIN_THEMES.filter((t) => t.scheme === 'dark').map((t) => t.id);
		expect(Object.keys(DARK).sort()).toEqual([...dark].sort());
	});
});
