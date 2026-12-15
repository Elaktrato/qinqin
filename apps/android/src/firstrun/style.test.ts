import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { tokensCss } from './generate';

// The first-run screen is in the house theme (#405): its colours are the tokens build-first-run.mjs generates from
// the web app's compiled-in qinqin Day and Night (generate.test.ts), never declared here. This fails when style.css
// names a colour of its own or uses a token the generated file does not define.
const css = readFileSync(new URL('./style.css', import.meta.url), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '');
const html = readFileSync(new URL('./index.html', import.meta.url), 'utf8');

describe('first-run screen theme', () => {
	it('names no colour: no hex, rgb(), hsl() or named colour outside forced colours', () => {
		const outside = css.replace(/@media \(forced-colors: active\) \{[\s\S]*?\n\}/, '');
		expect(outside.match(/#[0-9a-f]{3,8}\b/gi)).toBeNull();
		expect(outside.match(/\b(rgba?|hsla?|color-mix)\(/gi)).toBeNull();
		expect(outside.match(/:\s*(white|black|red|green|blue|gray|grey)\b/gi)).toBeNull();
	});

	it('every token it uses is generated', () => {
		const defined = new Set([...tokensCss().matchAll(/(--[\w-]+):/g)].map((m) => m[1]));
		const used = [...new Set([...css.matchAll(/var\((--[\w-]+)/g)].map((m) => m[1]))].filter(
			(name) => name !== '--i'
		);
		expect(used.filter((name) => !defined.has(name))).toEqual([]);
		expect(used).toEqual(
			expect.arrayContaining(['--panel', '--text', '--accent', '--on-accent', '--line', '--hair'])
		);
	});

	it('the page loads the generated tokens before its own styles', () => {
		expect(html.indexOf('tokens.css')).toBeGreaterThan(-1);
		expect(html.indexOf('tokens.css')).toBeLessThan(html.indexOf('style.css'));
	});
});
