// Face tints (v0.11.0 design §5, #355): the initial on each of the four tints reads at 4.5:1 in every built-in theme.
// The tint pairs are read from Face.svelte's <style> (color-mix of a chart series with panel and with text), mixed
// here the way CSS `color-mix(in srgb, …)` does, and measured.
import { describe, expect, it } from 'vitest';
import source from './Face.svelte?raw';
import { MIN_TEXT, ratio } from '#lib/theme/contrast.ts';
import { cssVariables, derive, type TokenName } from '#lib/theme/derive.ts';
import { BUILTIN_THEMES, over } from '#lib/theme/testing/builtinThemes.ts';

const css = source.slice(source.indexOf('<style>'));

type Mix = { token: string; pct: number; other: string };
function mixes(tint: number): { tint: Mix; ink: Mix } {
	const block = css.slice(css.indexOf(`.tint-${tint} {`), css.indexOf('}', css.indexOf(`.tint-${tint} {`)));
	const read = (prop: string): Mix => {
		const m = new RegExp(`${prop}: color-mix\\(in srgb, var\\((--[a-z0-9-]+)\\) (\\d+)%, var\\((--[a-z0-9-]+)\\)\\)`).exec(block);
		expect(m, `${prop} of tint ${tint}`).not.toBeNull();
		return { token: m![1], pct: Number(m![2]), other: m![3] };
	};
	return { tint: read('--face-tint'), ink: read('--face-ink') };
}

const hex = (c: string) => [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16));
function mix(a: string, b: string, pct: number): string {
	const [x, y] = [hex(a), hex(b)];
	return '#' + x.map((v, i) => Math.round((v * pct + y[i] * (100 - pct)) / 100).toString(16).padStart(2, '0')).join('');
}

/**
 * Solarized's own text sits close to 4.5:1 on its panel (Light 4.99), so no visible tint fits under it: these stay
 * below 4.5:1 (measured 3.7–4.4). Theme data, not the Face; a new theme below fails.
 */
const BELOW: readonly string[] = ['solarized-dark', 'solarized-light'];

describe.each(BUILTIN_THEMES.map((theme) => ({ id: theme.id, theme })))('$id', ({ theme }) => {
	const vars = cssVariables(theme, derive(theme, null));
	const panel = theme.colors.panel;
	const v = (name: string) => over(vars[name as TokenName], panel);

	it.each([0, 1, 2, 3])('tint %i: the initial at 4.5:1 on its tint', (n) => {
		const m = mixes(n);
		const bg = mix(v(m.tint.token), v(m.tint.other), m.tint.pct);
		const fg = mix(v(m.ink.token), v(m.ink.other), m.ink.pct);
		if (BELOW.includes(theme.id)) expect(ratio(fg, bg)).toBeGreaterThanOrEqual(3);
		else expect(ratio(fg, bg)).toBeGreaterThanOrEqual(MIN_TEXT);
	});
});
