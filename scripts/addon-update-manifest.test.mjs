// The Firefox add-on's update manifest (#754): what .github/workflows/addon-sign.yml publishes as the release's
// updates.json after Mozilla signed the add-on, and the check of the signed file before it is published.
// node --test scripts/addon-update-manifest.test.mjs
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { checkSignedXpi, main, readZip, updateManifest, xpiName } from './addon-update-manifest.mjs';
import { manifestFor, repoRoot, zipFiles } from './build-extension.mjs';

const template = JSON.parse(readFileSync(join(repoRoot, 'apps', 'extension', 'manifest.json'), 'utf8'));
const ID = template.firefox.browser_specific_settings.gecko.id;
const HASH = 'a'.repeat(64);

/** A zip as AMO hands back a signed add-on: the manifest and Mozilla's signature files. */
function signedXpi({ version = '0.15.0', id = ID, signature = ['META-INF/mozilla.rsa', 'META-INF/cose.sig'], manifest } = {}) {
	const m = manifest ?? { ...manifestFor(template, 'firefox', version) };
	if (id !== ID) m.browser_specific_settings = { gecko: { ...m.browser_specific_settings.gecko, id } };
	const files = [
		{ name: 'manifest.json', data: Buffer.from(JSON.stringify(m)) },
		{ name: 'background.js', data: Buffer.from('void 0;') },
		...signature.map((name) => ({ name, data: Buffer.from('signature') }))
	];
	return zipFiles(files);
}

test('updateManifest: one entry for the newest version, its release asset over https, and its SHA-256', () => {
	assert.deepEqual(updateManifest({ id: ID, version: '0.15.0', sha256: HASH, minVersion: '128.0' }), {
		addons: {
			'lookup-addon@qinqin': {
				updates: [
					{
						version: '0.15.0',
						update_link:
							'https://github.com/Elaktrato/qinqin/releases/download/v0.15.0/qinqin-addon-firefox-0.15.0.xpi',
						update_hash: `sha256:${HASH}`,
						applications: { gecko: { strict_min_version: '128.0' } }
					}
				]
			}
		}
	});
	assert.equal(xpiName('0.15.0'), 'qinqin-addon-firefox-0.15.0.xpi');
});

test('updateManifest refuses what Firefox could not use or should not get', () => {
	const ok = { id: ID, version: '0.15.0', sha256: HASH, minVersion: '128.0' };
	assert.throws(() => updateManifest({ ...ok, version: '0.15.0-rc.1' }), /pre-release/);
	assert.throws(() => updateManifest({ ...ok, version: '0.15' }), /version/);
	assert.throws(() => updateManifest({ ...ok, sha256: 'abc' }), /SHA-256/);
	assert.throws(() => updateManifest({ ...ok, sha256: HASH.toUpperCase() }), /SHA-256/);
	assert.throws(() => updateManifest({ ...ok, id: '' }), /id/);
	assert.throws(() => updateManifest({ ...ok, minVersion: '' }), /minimum/);
});

test('readZip reads the entries back', () => {
	const entries = readZip(signedXpi());
	assert.deepEqual(entries.map((e) => e.name).sort(), ['META-INF/cose.sig', 'META-INF/mozilla.rsa', 'background.js', 'manifest.json']);
	assert.equal(JSON.parse(entries.find((e) => e.name === 'manifest.json').data).version, '0.15.0');
	assert.throws(() => readZip(Buffer.from('not a zip')), /zip/);
});

test('checkSignedXpi: the add-on’s id, the release’s version and Mozilla’s signature, or it is refused', () => {
	assert.deepEqual(checkSignedXpi(signedXpi(), { id: ID, version: '0.15.0' }), []);
	assert.deepEqual(checkSignedXpi(signedXpi({ signature: ['META-INF/cose.sig'] }), { id: ID, version: '0.15.0' }), []);
	assert.deepEqual(checkSignedXpi(signedXpi({ signature: [] }), { id: ID, version: '0.15.0' }), [
		'no Mozilla signature (META-INF/mozilla.rsa or META-INF/cose.sig)'
	]);
	assert.deepEqual(checkSignedXpi(signedXpi({ version: '0.14.0' }), { id: ID, version: '0.15.0' }), [
		'manifest version 0.14.0, not 0.15.0'
	]);
	assert.deepEqual(checkSignedXpi(signedXpi({ id: 'other@example' }), { id: ID, version: '0.15.0' }), [
		`gecko id other@example, not ${ID}`
	]);
	assert.deepEqual(checkSignedXpi(Buffer.from('junk'), { id: ID, version: '0.15.0' }), ['not a zip: no end of central directory']);
});

test('main writes updates.json and the .xpi’s line of SHA256SUMS from a checked file', () => {
	const dir = mkdtempSync(join(tmpdir(), 'qinqin-xpi-'));
	try {
		const xpi = signedXpi();
		const path = join(dir, 'signed.xpi');
		writeFileSync(path, xpi);
		const sums = join(dir, 'SHA256SUMS');
		writeFileSync(sums, `${'b'.repeat(64)}  qinqin-addon-firefox-0.15.0.zip\n`);
		const out = join(dir, 'updates.json');
		main(['--version', '0.15.0', '--xpi', path, '--out', out, '--sums', sums]);
		const sha = createHash('sha256').update(xpi).digest('hex');
		const written = JSON.parse(readFileSync(out, 'utf8'));
		assert.equal(written.addons[ID].updates[0].update_hash, `sha256:${sha}`);
		assert.equal(written.addons[ID].updates[0].applications.gecko.strict_min_version, '128.0', 'the manifest’s minimum');
		assert.equal(
			readFileSync(sums, 'utf8'),
			`${'b'.repeat(64)}  qinqin-addon-firefox-0.15.0.zip\n${sha}  qinqin-addon-firefox-0.15.0.xpi\n`
		);
		// Run again (a rerun of the job): the line is replaced, not added twice.
		main(['--version', '0.15.0', '--xpi', path, '--out', out, '--sums', sums]);
		assert.equal(readFileSync(sums, 'utf8').split('\n').filter((l) => l.endsWith('.xpi')).length, 1);
		writeFileSync(path, signedXpi({ signature: [] }));
		assert.throws(() => main(['--version', '0.15.0', '--xpi', path, '--out', out, '--sums', sums]), /no Mozilla signature/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});
