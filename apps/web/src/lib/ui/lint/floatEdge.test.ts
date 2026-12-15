// Floating layers outline with the floating layer's edge (--float-edge, the contract's `floatEdge`: the hairline on
// a light theme, at least 3:1 on panel, raised and chrome on a dark one), never with --hair: a rule that draws the
// float shadow (a menu, popup, sheet, dialog, drawer or toast) must not draw a border in --hair, which is about
// 1.3:1 on a dark page and leaves the layer the same colour as what is behind it.
import { readdirSync, readFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

const src = resolve(__dirname, '../../..');

function walk(dir: string): string[] {
	return readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
		e.isDirectory() ? walk(join(dir, e.name)) : e.name.endsWith('.svelte') ? [join(dir, e.name)] : []
	);
}

/** offenders: the selectors of rules that draw the float shadow and a --hair border. */
function offenders(text: string): string[] {
	const at = text.indexOf('<style');
	if (at < 0) return [];
	return [...text.slice(text.indexOf('>', at) + 1).matchAll(/([^{}]*)\{([^{}]*)\}/g)]
		.filter(
			(m) =>
				/box-shadow\s*:[^;]*var\(--shadow-float\)/.test(m[2]) &&
				/border(-[a-z-]+)?\s*:[^;]*var\(--hair\)/.test(m[2])
		)
		.map((m) => m[1].trim());
}

describe('floating layer edges', () => {
	it('finds a float-shadow rule with a --hair border', () => {
		expect(
			offenders('<style>.menu { border: 1px solid var(--hair); box-shadow: var(--shadow-float); }</style>')
		).toEqual(['.menu']);
		expect(
			offenders(
				'<style>.d { border-inline-end: 1px solid var(--hair); box-shadow: var(--shadow-float); }</style>'
			)
		).toEqual(['.d']);
		expect(
			offenders('<style>.menu { border: 1px solid var(--float-edge); box-shadow: var(--shadow-float); }</style>')
		).toEqual([]);
		expect(offenders('<style>.row { border-bottom: 1px solid var(--hair); }</style>')).toEqual([]);
	});

	it('no floating layer outlines in --hair', () => {
		const bad = walk(src)
			.map((p) => p.slice(src.length + 1))
			.filter((rel) => !/(^|\/)testing\//.test(rel))
			.flatMap((rel) => offenders(readFileSync(join(src, rel), 'utf8')).map((s) => `${rel}: ${s}`));
		expect(bad).toEqual([]);
	});

	it('the shared floating layers use --float-edge', () => {
		for (const rel of [
			'lib/ui/Menu.svelte',
			'lib/ui/Dialog.svelte',
			'lib/ui/Sheet.svelte',
			'lib/ui/Drawer.svelte'
		]) {
			expect(readFileSync(join(src, rel), 'utf8'), rel).toMatch(
				/border(-inline-end)?: 1px solid var\(--float-edge\)/
			);
		}
	});
});
