// node --test scripts/speech-third-party.test.mjs
import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { licenceFiles, renderThirdParty } from './speech-third-party.mjs';

const ROOT_ID = 'path+file:///src/speech-engine#qinqin-speech@0.1.0';

function meta(pkgs) {
	return {
		version: 1,
		workspace_members: [ROOT_ID],
		packages: [
			{ id: ROOT_ID, name: 'qinqin-speech', version: '0.1.0', license: 'MIT', manifest_path: '/src/speech-engine/Cargo.toml' },
			...pkgs
		]
	};
}

const pkg = (name, version, license, repository = `https://example.org/${name}`) => ({
	id: `registry+https://github.com/rust-lang/crates.io-index#${name}@${version}`,
	name,
	version,
	license,
	repository,
	manifest_path: `/registry/${name}-${version}/Cargo.toml`
});

test('renderThirdParty lists every crate but the root, sorted, and prints each distinct text once', () => {
	const apache = 'Apache License\nVersion 2.0, January 2004\n';
	const files = {
		'zed@1.0.0': [{ name: 'LICENSE-APACHE', text: apache }, { name: 'LICENSE-MIT', text: 'Copyright (c) Zed\r\n\r\n' }],
		'alpha@0.2.0': [{ name: 'LICENSE-APACHE', text: apache }],
		'bare@3.0.0': []
	};
	const md = renderThirdParty(
		meta([pkg('zed', '1.0.0', 'MIT OR Apache-2.0'), pkg('alpha', '0.2.0', 'Apache-2.0'), pkg('bare', '3.0.0', 'BSD-3-Clause', null)]),
		(p) => files[`${p.name}@${p.version}`]
	);
	assert.doesNotMatch(md, /qinqin-speech \|/);
	const rows = md.split('\n').filter((l) => /^\| `/.test(l));
	assert.deepEqual(rows, [
		'| `alpha` | 0.2.0 | Apache-2.0 | https://example.org/alpha |',
		'| `bare` | 3.0.0 | BSD-3-Clause | (none stated) |',
		'| `zed` | 1.0.0 | MIT OR Apache-2.0 | https://example.org/zed |'
	]);
	// The shared Apache text appears once, credited to both crates; CRLF and trailing blank lines are normalised.
	assert.equal(md.split('Version 2.0, January 2004').length - 1, 1);
	assert.match(md, /### `alpha` 0\.2\.0 \(LICENSE-APACHE\), `zed` 1\.0\.0 \(LICENSE-APACHE\)\n/);
	assert.match(md, /```text\nCopyright \(c\) Zed\n```/);
	// A crate without a licence file in its package is named, with its repository.
	assert.match(md, /## Crates without a licence file in their package\n\n- `bare` 3\.0\.0 \(BSD-3-Clause\): no repository stated\n/);
	// No local path leaks into the document (it must be the same on every machine).
	assert.doesNotMatch(md, /\/registry\/|manifest_path/);
});

test('renderThirdParty fences a text that itself contains backticks with a longer fence', () => {
	const md = renderThirdParty(meta([pkg('fancy', '1.0.0', 'MIT')]), () => [{ name: 'LICENSE', text: 'see ```this```' }]);
	assert.match(md, /````text\nsee ```this```\n````/);
});

test('licenceFiles reads LICENSE*, COPYING*, NOTICE* and UNLICENSE at the top of the crate, and license-file', () => {
	const dir = mkdtempSync(join(tmpdir(), 'qq-third-party-'));
	try {
		for (const f of ['LICENSE-MIT', 'LICENSE-APACHE', 'COPYING', 'NOTICE.txt', 'UNLICENSE', 'README.md', 'licenses.rs'])
			writeFileSync(join(dir, f), f);
		mkdirSync(join(dir, 'LICENSES'));
		mkdirSync(join(dir, 'legal'));
		writeFileSync(join(dir, 'legal', 'TERMS'), 'terms');
		const got = licenceFiles({ manifest_path: join(dir, 'Cargo.toml'), license_file: 'legal/TERMS' });
		assert.deepEqual(
			got.map((f) => f.name),
			['COPYING', 'LICENSE-APACHE', 'LICENSE-MIT', 'NOTICE.txt', 'UNLICENSE', 'legal/TERMS']
		);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});
