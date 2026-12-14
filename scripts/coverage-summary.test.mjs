// node --test scripts/coverage-summary.test.mjs
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { areaOf, goRows, markdown, vitestRows } from './coverage-summary.mjs';

test('areaOf groups web files by lib folder, the routes and the add-on', () => {
	assert.equal(areaOf('apps/web/src/lib/features/reader/addon/worker.ts'), 'lib/features/reader');
	assert.equal(areaOf('apps/web/src/lib/i18n/index.ts'), 'lib/i18n');
	assert.equal(areaOf('apps/web/src/lib/util.ts'), 'lib');
	assert.equal(areaOf('apps/web/src/routes/+layout.svelte'), 'routes');
	assert.equal(areaOf('apps/web/src/hooks.client.ts'), 'src');
	assert.equal(areaOf('apps/extension/src/background.ts'), 'apps/extension');
});

test('vitestRows sums lines per area and sorts the lowest first', () => {
	const m = (covered, total) => ({ lines: { covered, total } });
	const all = (p) => ({ pct: p });
	const summary = {
		total: { lines: all(80), statements: all(79), functions: all(78), branches: all(70) },
		'/r/apps/web/src/lib/i18n/a.ts': m(9, 10),
		'/r/apps/web/src/lib/i18n/b.ts': m(1, 10),
		'/r/apps/extension/src/browser.ts': m(3, 4)
	};
	const { total, rows } = vitestRows(summary, '/r');
	assert.deepEqual(total, { lines: 80, statements: 79, functions: 78, branches: 70 });
	assert.deepEqual(rows, [
		{ name: 'lib/i18n', files: 2, pct: 50 },
		{ name: 'apps/extension', files: 1, pct: 75 }
	]);
});

test('goRows counts statements per package, a repeated block once, covered when any run covered it', () => {
	const profile = [
		'mode: set',
		'qinqin/internal/a/a.go:1.1,2.2 3 1',
		'qinqin/internal/a/a.go:3.1,4.2 1 0',
		'qinqin/internal/a/a.go:3.1,4.2 1 1',
		'qinqin/internal/b/b.go:1.1,2.2 4 0',
		''
	].join('\n');
	const { total, rows } = goRows(profile);
	assert.equal(total.statements, 50);
	assert.deepEqual(rows, [
		{ name: 'qinqin/internal/b', pct: 0 },
		{ name: 'qinqin/internal/a', pct: 100 }
	]);
});

test('goRows of an empty profile is fully covered, not NaN', () => {
	assert.deepEqual(goRows('mode: set\n'), { total: { statements: 100 }, rows: [] });
});

test('markdown writes the totals and a collapsed table', () => {
	const md = markdown('T', { total: { lines: 86.84 }, rows: [{ name: 'lib/x', pct: 12.345 }] }, 'area');
	assert.match(md, /^### T\n\n\*\*lines\*\* 86\.8 %\n/);
	assert.match(md, /\| `lib\/x` \| 12\.3 % \|/);
	assert.match(md, /<details>[\s\S]*<\/details>/);
});
