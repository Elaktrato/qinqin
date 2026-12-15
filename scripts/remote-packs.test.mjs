// The remote packs (#421) stay out of git: every pack plugins/data/remote-packs.tsv pins is gitignored and kept out
// of the Docker build context (the image downloads it), none of its files is tracked, and no tracked file under
// plugins/data is large enough that it should have been a remote pack instead.
// node --test scripts/remote-packs.test.mjs
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { readFileSync, statSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');

/** The largest file git may track under plugins/data (the biggest written lessons are about 1.5 MB). */
export const MAX_TRACKED_BYTES = 2 * 1024 * 1024;

/** pinnedIds reads the pack ids of a remote-packs.tsv text. */
export function pinnedIds(text) {
	return text
		.split('\n')
		.filter((l) => l.trim() !== '' && !l.startsWith('#'))
		.map((l) => l.split('\t')[0]);
}

const ids = pinnedIds(readFileSync(join(root, 'plugins/data/remote-packs.tsv'), 'utf8'));
const lines = (file) =>
	readFileSync(join(root, file), 'utf8')
		.split('\n')
		.map((l) => l.trim());
const tracked = execFileSync('git', ['ls-files', '-z', 'plugins/data'], { cwd: root, encoding: 'utf8' })
	.split('\0')
	.filter(Boolean);

test('pinnedIds reads the ids and skips comments', () => {
	assert.deepEqual(pinnedIds('# id\tversion\ncedict\t1\t2\tx\ty\n\njmdict\t1\t2\tx\ty\n'), ['cedict', 'jmdict']);
});

test('the list pins packs', () => {
	assert.ok(ids.length > 0);
});

test('every pinned pack is gitignored, and every ignored pack folder is pinned', () => {
	const ignored = lines('.gitignore')
		.map((l) => /^\/plugins\/data\/([a-z0-9][a-z0-9-]*)\/$/.exec(l)?.[1])
		.filter(Boolean);
	assert.deepEqual([...ignored].sort(), [...ids].sort());
});

test('every pinned pack is kept out of the Docker build context', () => {
	const ignored = new Set(lines('.dockerignore'));
	for (const id of ids) assert.ok(ignored.has(`plugins/data/${id}`), `.dockerignore lists plugins/data/${id}`);
});

test('no file of a pinned pack is tracked', () => {
	const bad = tracked.filter((f) => ids.some((id) => f.startsWith(`plugins/data/${id}/`)));
	assert.deepEqual(bad, []);
});

test('no tracked file under plugins/data is over the size a remote pack would take', () => {
	const big = tracked.filter((f) => statSync(join(root, f), { throwIfNoEntry: false })?.size > MAX_TRACKED_BYTES);
	assert.deepEqual(big, [], 'publish large upstream data as a remote pack (docs/wiki/Data-and-licences.md)');
});
