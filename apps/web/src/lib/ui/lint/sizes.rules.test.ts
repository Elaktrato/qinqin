// The size rules (#404): literal font sizes, radii and spacing bypass the tokens (#354), so a theme pack and the
// person's corner and spacing settings cannot reach them.
import { describe, expect, it } from 'vitest';
import { lowerBaseline, sizeFindings } from './sizes';

const css = (body: string): string => `<style>${body}</style>`;
const rules = (src: string, kind: 'svelte' | 'css' = 'svelte') => sizeFindings(src, kind).map((f) => f.rule);

describe('font-size', () => {
	it('flags a literal length and an absolute keyword', () => {
		expect(rules(css('.a{font-size:0.9375rem}'))).toEqual(['font-size']);
		expect(rules(css('.a{font-size:13px}'))).toEqual(['font-size']);
		expect(rules(css('.a{font-size:0.8em}'))).toEqual(['font-size']);
		expect(rules(css('.a{font-size:clamp(1rem, 4vw, 2rem)}'))).toEqual(['font-size']);
		expect(rules(css('.a{font-size:small}'))).toEqual(['font-size']);
		expect(rules(css('.a{font:600 14px/1.2 sans-serif}'))).toEqual(['font-size']);
	});

	it('allows the tokens, the parent size and relative keywords', () => {
		expect(rules(css('.a{font-size:var(--font-size-s)}'))).toEqual([]);
		expect(rules(css('.a{font-size:calc(var(--font-size-m) * 1.2)}'))).toEqual([]);
		for (const v of ['1em', '100%', 'inherit', 'smaller', 'larger', 'unset']) {
			expect(rules(css(`.a{font-size:${v}}`)), v).toEqual([]);
		}
		expect(rules(css('.a{font:inherit}'))).toEqual([]);
	});
});

describe('radius', () => {
	it('flags a literal corner, the shorthand and the longhands', () => {
		expect(rules(css('.a{border-radius:4px}'))).toEqual(['radius']);
		expect(rules(css('.a{border-radius:0 0 12px 12px}'))).toEqual(['radius']);
		expect(rules(css('.a{border-top-left-radius:6px}'))).toEqual(['radius']);
		expect(rules(css('.a{border-start-end-radius:0.5rem}'))).toEqual(['radius']);
	});

	it('allows the tokens, zero, a circle and a pill', () => {
		expect(rules(css('.a{border-radius:var(--radius-large)}'))).toEqual([]);
		expect(rules(css('.a{border-radius:var(--radius-sheet) var(--radius-sheet) 0 0}'))).toEqual([]);
		for (const v of ['0', '50%', '100%', '999px', '9999px', 'inherit']) {
			expect(rules(css(`.a{border-radius:${v}}`)), v).toEqual([]);
		}
	});
});

describe('spacing', () => {
	it('flags literal padding, margin and gaps', () => {
		expect(rules(css('.a{padding:0.625rem 0 0.875rem}'))).toEqual(['spacing']);
		expect(rules(css('.a{margin-top:2px}'))).toEqual(['spacing']);
		expect(rules(css('.a{padding-inline:1rem}'))).toEqual(['spacing']);
		expect(rules(css('.a{margin-block-end:-1px}'))).toEqual(['spacing']);
		expect(rules(css('.a{gap:6px}'))).toEqual(['spacing']);
		expect(rules(css('.a{row-gap:1em}'))).toEqual(['spacing']);
		expect(rules(css('.a{column-gap:4px}'))).toEqual(['spacing']);
	});

	it('allows the tokens, zero and auto, and token-based sums', () => {
		for (const v of [
			'0',
			'0 auto',
			'var(--space-2)',
			'0 var(--space-3)',
			'calc(var(--space-2) + 1px)',
			'inherit',
			'0px'
		]) {
			expect(rules(css(`.a{padding:${v}}`)), v).toEqual([]);
		}
		expect(rules(css('.a{margin:0 auto}'))).toEqual([]);
		expect(rules(css('.a{gap:var(--space-1)}'))).toEqual([]);
	});

	it('ignores properties that are not spacing and custom properties', () => {
		expect(rules(css('.a{width:12px;height:1rem;inset:4px;line-height:1.4;--gap:6px}'))).toEqual([]);
		expect(rules(':root { --font-size-xs: 0.75rem; --space-1: calc(0.25rem * var(--space)); }', 'css')).toEqual([]);
	});
});

describe('the scan', () => {
	it('reads only the style blocks of a Svelte file, and a CSS file whole, at the real line', () => {
		const src =
			'<script>\nconst padding = "4px";\n</script>\n<p style="x">a</p>\n<style>\n\t.a {\n\t\tgap: 6px;\n\t\tfont-size: 12px;\n\t}\n</style>\n';
		expect(sizeFindings(src, 'svelte')).toEqual([
			{ rule: 'spacing', line: 7, text: 'gap: 6px' },
			{ rule: 'font-size', line: 8, text: 'font-size: 12px' }
		]);
		expect(sizeFindings('.a {\n  border-radius: 3px;\n}\n', 'css')).toEqual([
			{ rule: 'radius', line: 2, text: 'border-radius: 3px' }
		]);
	});

	it('skips comments, and reads rules inside media queries', () => {
		const src = '/* padding: 4px; */\n@media (min-width: 40rem) {\n\t.a { padding: 4px !important; }\n}\n';
		expect(sizeFindings(src, 'css')).toEqual([{ rule: 'spacing', line: 3, text: 'padding: 4px !important' }]);
	});
});

describe('lowerBaseline', () => {
	it('lowers a count, drops a clean file, and never raises or adds one', () => {
		expect(
			lowerBaseline(
				{ 'a.svelte': 3, 'b.svelte': 2, 'c.svelte': 1 },
				{ 'a.svelte': 1, 'b.svelte': 5, 'd.svelte': 4 }
			)
		).toEqual({
			'a.svelte': 1,
			'b.svelte': 2
		});
	});
});
