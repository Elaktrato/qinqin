// The file-size budget (#477): a non-test source file stays at or under 800 lines, so an agent can read it whole and
// two branches rarely edit the same one. The files over the budget when the guard came in are allow-listed in
// fileSize.allow.json with their line count as a ceiling: an allow-listed file may not grow, a new file may not go
// over 800, and a file that shrank lowers its ceiling in the same change (a stale ceiling fails), so the list only
// shrinks. Source files are the tracked `*.go` (not `_test.go`) and the `*.ts` and `*.svelte` under apps/ (not
// `.test.`/`.spec.`, not the test-only folders); generated files are left out.
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import allowList from './fileSize.allow.json';

const BUDGET = 800;

const root = resolve(__dirname, '../../../..');

/** Test-only code under apps/: the component gallery and test helpers, the e2e suite and these guards. */
const TEST_ONLY = [/\.(test|spec)\.[a-z]+$/, /\/testing\//, /^apps\/web\/e2e\//, /^apps\/web\/tests\//];

/** Whether a tracked path is source the budget covers. */
function isBudgeted(path: string): boolean {
	if (path.endsWith('.go')) return !path.endsWith('_test.go');
	if (!path.startsWith('apps/') || !/\.(ts|svelte)$/.test(path) || path.endsWith('.d.ts')) return false;
	return !TEST_ONLY.some((re) => re.test(path));
}

/** Whether a file says in its first lines that a tool wrote it (Go's `Code generated ... DO NOT EDIT.`, `@generated`). */
function isGenerated(text: string): boolean {
	const head = text.split('\n', 5).join('\n');
	return /^\/\/ Code generated .* DO NOT EDIT\.$/m.test(head) || /@generated\b/.test(head);
}

/** The line count as `wc -l` gives it for a file ending in a newline. */
function lineCount(text: string): number {
	if (text === '') return 0;
	const n = text.split('\n').length;
	return text.endsWith('\n') ? n - 1 : n;
}

/** The findings for the given line counts against the allow-list (path → ceiling). */
function budgetFindings(counts: Map<string, number>, allow: Record<string, number>): string[] {
	const out: string[] = [];
	for (const [path, lines] of counts) {
		const ceiling = allow[path];
		if (ceiling === undefined) {
			if (lines > BUDGET) out.push(`${path}: ${lines} lines, over the budget of ${BUDGET}; split it`);
		} else if (lines > ceiling) {
			out.push(`${path}: ${lines} lines, over its ceiling of ${ceiling}; split it rather than raise the ceiling`);
		} else if (lines <= BUDGET) {
			out.push(`${path}: ${lines} lines, within the budget now; remove it from fileSize.allow.json`);
		} else if (lines < ceiling) {
			out.push(`${path}: ${lines} lines, under its ceiling of ${ceiling}; lower the ceiling to ${lines}`);
		}
	}
	for (const path of Object.keys(allow)) {
		if (!counts.has(path)) out.push(`${path}: allow-listed but not a budgeted source file; remove it`);
	}
	return out;
}

function realCounts(): Map<string, number> {
	const files = execFileSync('git', ['ls-files', '-z'], { cwd: root, encoding: 'utf8' }).split('\0').filter(Boolean);
	const counts = new Map<string, number>();
	for (const path of files.filter(isBudgeted)) {
		const text = readFileSync(resolve(root, path), 'utf8');
		if (!isGenerated(text)) counts.set(path, lineCount(text));
	}
	return counts;
}

describe('the file-size budget', () => {
	it('holds on the tracked tree', () => {
		const counts = realCounts();
		expect(counts.size).toBeGreaterThan(500);
		expect(budgetFindings(counts, allowList)).toEqual([]);
	});

	it('keeps the allow-list sorted by path, every ceiling over the budget', () => {
		const paths = Object.keys(allowList);
		expect(paths).toEqual([...paths].sort());
		for (const [path, ceiling] of Object.entries(allowList)) expect(ceiling, path).toBeGreaterThan(BUDGET);
	});
});

describe('the budget fails on a planted violation', () => {
	const counts = (entries: Record<string, number>) => new Map(Object.entries(entries));

	it('a new file over the budget', () => {
		expect(budgetFindings(counts({ 'apps/web/src/a.ts': 801, 'apps/web/src/b.ts': 800 }), {})).toEqual([
			'apps/web/src/a.ts: 801 lines, over the budget of 800; split it'
		]);
	});

	it('an allow-listed file that grew', () => {
		expect(budgetFindings(counts({ 'server/x.go': 901 }), { 'server/x.go': 900 })).toHaveLength(1);
	});

	it('a stale ceiling, a file back within the budget, a listed file that is gone', () => {
		const found = budgetFindings(counts({ 'server/x.go': 850, 'server/y.go': 700 }), {
			'server/x.go': 900,
			'server/y.go': 900,
			'server/z.go': 900
		});
		expect(found).toEqual([
			'server/x.go: 850 lines, under its ceiling of 900; lower the ceiling to 850',
			'server/y.go: 700 lines, within the budget now; remove it from fileSize.allow.json',
			'server/z.go: allow-listed but not a budgeted source file; remove it'
		]);
	});

	it('covers the right files', () => {
		const yes = [
			'server/internal/api/oidc.go',
			'apps/web/src/routes/+page.svelte',
			'apps/web/src/lib/x.svelte.ts',
			'apps/extension/src/a.ts'
		];
		const no = [
			'server/internal/api/oidc_test.go',
			'apps/web/src/lib/x.test.ts',
			'apps/web/src/lib/x.dom.test.ts',
			'apps/web/e2e/study.spec.ts',
			'apps/web/e2e/helpers.ts',
			'apps/web/src/lib/ui/testing/Gallery.svelte',
			'apps/web/src/lib/testing/context.ts',
			'apps/web/src/app.d.ts',
			'scripts/prepare-cedict.mjs',
			'scripts/a.ts'
		];
		for (const p of yes) expect(isBudgeted(p), p).toBe(true);
		for (const p of no) expect(isBudgeted(p), p).toBe(false);
	});

	it('leaves generated files out and counts lines as wc -l does', () => {
		expect(isGenerated('// Code generated by tool; DO NOT EDIT.\n\npackage x\n')).toBe(true);
		expect(isGenerated('/** @generated from the schema */\nexport {}\n')).toBe(true);
		expect(isGenerated('// The generated pages are checked elsewhere.\npackage x\n')).toBe(false);
		expect(lineCount('a\nb\n')).toBe(2);
		expect(lineCount('a\nb')).toBe(2);
		expect(lineCount('')).toBe(0);
	});
});
