// Tag contrast (#286): a softly filled pill on the card background (`panel`; design review 2026-12-29: a label has
// a fill, outlines are for buttons). Its text must read at 4.5:1 on its own fill, in every built-in theme (house and
// extras) and every accent it offers. The tones are read from Tag.svelte's <style>, so a change of token is measured
// here.
import { describe, expect, it } from 'vitest';
import source from './Tag.svelte?raw';
import { MIN_TEXT, ratio } from '#lib/theme/contrast.ts';
import { accentChoices, cssVariables, derive, type TokenName } from '#lib/theme/derive.ts';
import { BUILTIN_THEMES, over } from '#lib/theme/testing/builtinThemes.ts';

const css = source.slice(source.indexOf('<style>'), source.indexOf('@media'));

/** The declarations of the rule whose selector is exactly `selector`. */
function decls(selector: string): Record<string, string> {
	const i = css.indexOf(`\n\t${selector} {`);
	expect(i, selector).toBeGreaterThan(-1);
	const body = css.slice(css.indexOf('{', i) + 1, css.indexOf('}', i));
	const out: Record<string, string> = {};
	for (const d of body.split(';')) {
		const m = /^\s*([a-z-]+):\s*([\s\S]+?)\s*$/.exec(d);
		if (m) out[m[1]] = m[2];
	}
	return out;
}

/** The text colour and the fill of a tone, after the cascade. */
function paint(tone: 'neutral' | 'accent'): { text: string; background: string } {
	const base = decls('.tag');
	const extra = tone === 'accent' ? decls('.accent') : {};
	return { text: extra.color ?? base.color, background: extra.background ?? base.background };
}

/** The fill `color-mix(in srgb, var(--x) N%, transparent)` over the panel, as a colour. */
function fill(value: string, vars: Record<TokenName, string>, panel: string): string {
	const m = /^color-mix\(in srgb, var\((--[a-z0-9-]+)\) (\d+)%, transparent\)$/.exec(value);
	expect(m, `a soft fill, not ${value}`).not.toBeNull();
	const v = over(vars[m![1] as TokenName], panel);
	const alpha = Math.round((Number(m![2]) / 100) * 255)
		.toString(16)
		.padStart(2, '0');
	return over(`${v.slice(0, 7)}${alpha}`, panel);
}

function colour(value: string, vars: Record<TokenName, string>, panel: string): string {
	const m = /^var\((--[a-z0-9-]+)\)$/.exec(value);
	expect(m, `a token, not ${value}`).not.toBeNull();
	const v = vars[m![1] as TokenName];
	expect(v, m![1]).toBeTruthy();
	return over(v, panel);
}

describe('Tag paint (pinned to the source)', () => {
	it('a soft fill and no visible outline, rounded ends, 13px (design review 2026-12-29)', () => {
		const base = decls('.tag');
		expect(base.border).toBe('var(--outline-width) solid transparent');
		expect(base.background).toMatch(/^color-mix\(in srgb, var\(--readable-muted\) \d+%, transparent\)$/);
		expect(base['border-radius']).toBe('999px');
		expect(base['font-size']).toBe('0.8125rem');
	});

	it('forced colours draw the outline and text in system colours', () => {
		const forced = source.slice(source.indexOf('@media (forced-colors: active)'));
		expect(forced).toMatch(/border-color:\s*CanvasText/);
		expect(forced).toMatch(/color:\s*CanvasText/);
	});
});

const cases = BUILTIN_THEMES.flatMap((theme) =>
	accentChoices(theme).map((accent) => ({ id: `${theme.id}/${accent}`, theme, accent }))
);

describe.each(cases)('$id', ({ theme, accent }) => {
	const vars = cssVariables(theme, derive(theme, accent));
	const panel = theme.colors.panel;

	it.each(['neutral', 'accent'] as const)('%s: text 4.5:1 on its fill on the card', (tone) => {
		const p = paint(tone);
		const behind = fill(p.background, vars, panel);
		expect(ratio(colour(p.text, vars, panel), behind)).toBeGreaterThanOrEqual(MIN_TEXT);
	});
});
