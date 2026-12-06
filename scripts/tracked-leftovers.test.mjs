// No test or install leftovers are tracked (#409): a `node_modules/` or `test-results/` directory anywhere in the
// tree is local output (Vite's vitest cache, Playwright's last-run file), never source. They are in .gitignore; this
// fails on every branch if one is added with `git add -f` or before the ignore rule existed:
// node --test scripts/tracked-leftovers.test.mjs
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');

/** leftovers returns the paths that lie inside a node_modules/ or test-results/ directory. */
export function leftovers(paths) {
	return paths.filter((p) => p.split('/').slice(0, -1).some((dir) => dir === 'node_modules' || dir === 'test-results'));
}

test('leftovers finds the directories at any depth, not look-alike names', () => {
	assert.deepEqual(
		leftovers([
			'node_modules/.vite/vitest/abc/results.json',
			'apps/web/test-results/.last-run.json',
			'scripts/fonts/node_modules/x/index.js',
			'docs/node_modules.md',
			'apps/web/e2e/test-results.ts',
			'apps/web/src/lib/my_node_modules/a.ts'
		]),
		['node_modules/.vite/vitest/abc/results.json', 'apps/web/test-results/.last-run.json', 'scripts/fonts/node_modules/x/index.js']
	);
});

test('no tracked file is a node_modules or test-results leftover', () => {
	const files = execFileSync('git', ['ls-files', '-z'], { cwd: root, encoding: 'utf8' }).split('\0').filter(Boolean);
	assert.deepEqual(leftovers(files), [], 'untrack them with `git rm --cached` (they are in .gitignore)');
});

test('.gitignore covers both directories everywhere in the tree', () => {
	for (const probe of ['node_modules/.vite/vitest/x/results.json', 'apps/web/test-results/.last-run.json', 'some/nested/dir/node_modules/a']) {
		// check-ignore exits 0 when the path is ignored and 1 when it is not (execFileSync throws on 1).
		assert.doesNotThrow(() => execFileSync('git', ['check-ignore', '--no-index', '-q', probe], { cwd: root }), `${probe} is not ignored`);
	}
});
