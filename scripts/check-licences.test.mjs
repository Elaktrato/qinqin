// node --test scripts/check-licences.test.mjs
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { checkGoReport, checkLockfile, spdxAllowed } from './check-licences.mjs';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');

test('spdxAllowed reads AND, OR and parentheses', () => {
	const ok = (id) => ['MIT', 'Apache-2.0', 'Zlib'].includes(id);
	assert.equal(spdxAllowed('MIT', ok), true);
	assert.equal(spdxAllowed('(MIT AND Zlib)', ok), true);
	assert.equal(spdxAllowed('MIT AND GPL-3.0-only', ok), false);
	assert.equal(spdxAllowed('GPL-3.0-only OR Apache-2.0', ok), true);
	assert.equal(spdxAllowed('(GPL-2.0 OR LGPL-2.1) AND MIT', ok), false);
	assert.equal(spdxAllowed('MIT AND (GPL-2.0 OR Apache-2.0)', ok), true);
	assert.equal(spdxAllowed('', ok), false);
	assert.equal(spdxAllowed('SEE LICENSE IN LICENSE.txt', ok), false);
});

test('checkLockfile: unknown, copyleft and missing licences fail; dev-only licences only in dev packages', () => {
	const lock = {
		lockfileVersion: 3,
		packages: {
			'': { name: 'app', license: 'MIT' },
			'node_modules/a': { license: 'MIT' },
			'node_modules/b': { license: 'GPL-3.0-only' },
			'node_modules/c': {},
			'node_modules/d': { license: 'MPL-2.0', dev: true },
			'node_modules/e': { license: 'MPL-2.0' },
			'node_modules/x/node_modules/f': { license: { type: 'ISC' } },
			'node_modules/hanzi-writer-data': { license: 'SEE LICENSE IN ARPHICPL.TXT', dev: true },
			'node_modules/linked': { link: true, resolved: 'packages/linked' }
		}
	};
	assert.deepEqual(checkLockfile(lock), [
		'b: GPL-3.0-only is not allowed',
		'c: no licence declared',
		'e: MPL-2.0 is allowed only in development dependencies'
	]);
});

test('checkGoReport: the project itself is skipped, anything outside the allow list fails', () => {
	const csv = [
		'filippo.io/age,https://github.com/FiloSottile/age/blob/v1.3.2/LICENSE,BSD-3-Clause',
		'qinqin/internal/api,Unknown,Unknown',
		'github.com/x/y,https://github.com/x/y/blob/v1/LICENSE,AGPL-3.0',
		'github.com/z/w,Unknown,Unknown',
		''
	].join('\n');
	assert.deepEqual(checkGoReport(csv, 'qinqin'), [
		'github.com/x/y: AGPL-3.0 is not allowed',
		'github.com/z/w: Unknown is not allowed'
	]);
});

test('an empty report or lockfile fails instead of passing quietly', () => {
	assert.deepEqual(checkGoReport('qinqin/internal/api,Unknown,Unknown\n', 'qinqin'), ['the report lists no dependencies']);
	assert.deepEqual(checkLockfile({ lockfileVersion: 1, dependencies: {} }), [
		'the lockfile lists no packages (lockfile v2 or v3 needed)'
	]);
});

test('the committed npm lockfiles pass', () => {
	for (const f of ['apps/web/package-lock.json', 'apps/android/package-lock.json', 'scripts/fonts/package-lock.json']) {
		assert.deepEqual(checkLockfile(JSON.parse(readFileSync(join(root, f), 'utf8'))), [], f);
	}
});
