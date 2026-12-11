// node --test scripts/check-licences.test.mjs
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { ALLOWED, checkCargoMetadata, checkGoReport, checkLockfile, spdxAllowed } from './check-licences.mjs';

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

/** A `cargo metadata --format-version 1` document with the root crate and the given dependencies. */
function cargoMeta(deps) {
	const root = { id: 'path+file:///src/speech-engine#qinqin-speech@0.1.0', name: 'qinqin-speech', version: '0.1.0', license: 'MIT' };
	const packages = [root, ...deps.map(([name, license], i) => ({
		id: `registry+https://github.com/rust-lang/crates.io-index#${name}@1.0.${i}`,
		name,
		version: `1.0.${i}`,
		license
	}))];
	return { packages, workspace_members: [root.id], version: 1 };
}

test('checkCargoMetadata: MIT OR Apache-2.0 passes, a missing licence or GPL fails, the root crate is skipped', () => {
	const meta = cargoMeta([
		['serde', 'MIT OR Apache-2.0'],
		['old-style', 'MIT/Apache-2.0'],
		['nolicence', null],
		['gpl', 'GPL-3.0-only'],
		['half', 'MIT AND LGPL-2.1']
	]);
	meta.packages[0].license = null; // the root is ours and is not checked
	assert.deepEqual(checkCargoMetadata(meta), [
		'nolicence@1.0.2: no SPDX licence declared',
		'gpl@1.0.3: GPL-3.0-only is not allowed',
		'half@1.0.4: MIT AND LGPL-2.1 is not allowed'
	]);
});

test('checkCargoMetadata: Unicode-3.0 alone fails without it in the allow list, passes with it', () => {
	const meta = cargoMeta([['icu_collections', 'Unicode-3.0'], ['libloading', 'ISC']]);
	const without = new Set([...ALLOWED].filter((id) => id !== 'Unicode-3.0'));
	assert.deepEqual(checkCargoMetadata(meta, without), ['icu_collections@1.0.0: Unicode-3.0 is not allowed']);
	assert.deepEqual(checkCargoMetadata(meta), []);
	// The sidecar's tree needs exactly these two on their own (S1); each is documented in LICENSING.md.
	assert.ok(ALLOWED.has('Unicode-3.0') && ALLOWED.has('ISC'));
	const licensing = readFileSync(join(root, 'LICENSING.md'), 'utf8');
	assert.match(licensing, /Unicode-3\.0/);
	assert.match(licensing, /`libloading`[^\n]*ISC|ISC[^\n]*`libloading`/);
});

test('checkCargoMetadata: a document that is not cargo metadata, or lists no dependencies, fails', () => {
	assert.deepEqual(checkCargoMetadata({}), ['the metadata lists no packages (cargo metadata --format-version 1 needed)']);
	assert.deepEqual(checkCargoMetadata(cargoMeta([])), ['the metadata lists no dependencies']);
});
