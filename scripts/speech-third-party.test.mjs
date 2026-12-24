// node --test scripts/speech-third-party.test.mjs
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { ALPINE_TEXTS, COMMITTED_TEXTS, crateLicenceFiles, licenceFiles, missingTexts, renderThirdParty } from './speech-third-party.mjs';

const repo = join(dirname(fileURLToPath(import.meta.url)), '..');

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
	assert.match(
		md,
		/## Crates without a licence file in their package\n\n- `bare` 3\.0\.0 \(BSD-3-Clause\): no repository stated; \*\*no licence text\*\*/
	);
	assert.deepEqual(missingTexts(meta([pkg('bare', '3.0.0', 'BSD-3-Clause', null)]), () => []), ['bare 3.0.0']);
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

test('a crate without a licence file in its package gets its committed text, credited as committed', () => {
	const empty = () => [];
	const jp = pkg('jpreprocess-core', '0.17.0', 'BSD-3-Clause');
	const got = crateLicenceFiles(jp, empty, (file) => `text of ${file}`);
	assert.deepEqual(got, [{ name: COMMITTED_TEXTS['jpreprocess-core'].file, text: `text of ${COMMITTED_TEXTS['jpreprocess-core'].file}`, committed: true }]);
	// A file in the package wins over the committed text.
	const own = [{ name: 'LICENSE', text: 'own' }];
	assert.deepEqual(crateLicenceFiles(jp, () => own, () => 'committed'), own);
	// The committed text stands in only for the licence it was committed for.
	assert.throws(() => crateLicenceFiles(pkg('jlabel', '0.2.0', 'MIT'), empty, () => 'x'), /declares MIT/);
	// A text not committed yet leaves the crate pending: no file, named in the document, counted as missing.
	const lindera = pkg('lindera-segmenter', '7.0.0', 'MIT');
	const read = (p) => crateLicenceFiles(p, empty, () => null);
	assert.deepEqual(read(lindera), []);
	const md = renderThirdParty(meta([jp, lindera]), (p) => crateLicenceFiles(p, empty, (f) => (f.includes('JPREPROCESS') ? 'BSD text' : null)));
	assert.match(md, /- `jpreprocess-core` 0\.17\.0 \(BSD-3-Clause\): [^\n]*; text committed as `server\/internal\/fetchpack\/licences\/JPREPROCESS-LICENSE\.txt`/);
	assert.match(md, /- `lindera-segmenter` 7\.0\.0 \(MIT\): [^\n]*; \*\*pending\*\*: commit the text as `speech-engine\/licences\/LINDERA-LICENSE\.txt`/);
	assert.match(
		md,
		/### `jpreprocess-core` 0\.17\.0 \(committed text\)\n\nCommitted as `server\/internal\/fetchpack\/licences\/JPREPROCESS-LICENSE\.txt`\.\n\n```text\nBSD text\n```/
	);
	assert.deepEqual(missingTexts(meta([jp, lindera]), read), ['jpreprocess-core 0.17.0', 'lindera-segmenter 7.0.0']);
});

// The licence texts still to be committed (like fetchpack's pendingLicences): --check fails while any is missing, and
// this list must change in the same commit that adds the text. Empty since 2026-12-09: lindera's LICENSE and those of
// onnxruntime 1.30.0, protobuf 31.1 and re2 2025-11-05 are committed (owner-approved download).
const pendingTexts = [];

test('every committed licence text exists, except the pending ones', () => {
	const files = [...new Set([...Object.values(COMMITTED_TEXTS).map((e) => e.file), ...ALPINE_TEXTS])].sort();
	const missing = files.filter((f) => !existsSync(join(repo, f)));
	assert.deepEqual(missing, pendingTexts);
	const jp = readFileSync(join(repo, COMMITTED_TEXTS.jpreprocess.file), 'utf8');
	assert.match(jp, /^BSD 3-Clause License\n\nCopyright \(c\) 2022 by JPreprocess Team\./);
});

// The committed texts are their projects' LICENSE files at the packaged versions, byte for byte (like fetchpack's
// TestLicenceTextsAreVerbatim). A changed byte changes the SHA-256; another version's text needs a new pin.
const VERBATIM = {
	// https://raw.githubusercontent.com/lindera/lindera/v7.0.0/LICENSE (MIT)
	'speech-engine/licences/LINDERA-LICENSE.txt': 'd37249886de3136db31717f15f6ade215a36fbed1c782381e38b2bf6047e8ec4',
	// https://raw.githubusercontent.com/microsoft/onnxruntime/v1.30.0/LICENSE (MIT)
	'speech-engine/licences/alpine/onnxruntime-LICENSE.txt': '2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c',
	// https://raw.githubusercontent.com/protocolbuffers/protobuf/v31.1/LICENSE (BSD-3-Clause)
	'speech-engine/licences/alpine/protobuf-LICENSE.txt': '6e5e117324afd944dcf67f36cf329843bc1a92229a8cd9bb573d7a83130fea7d',
	// https://raw.githubusercontent.com/google/re2/2025-11-05/LICENSE (BSD-3-Clause)
	'speech-engine/licences/alpine/re2-LICENSE.txt': '6040cda75d90b1738292a631d89934c411ef7ffd543c4d6a1b7edfc8edf29449',
	// https://raw.githubusercontent.com/protocolbuffers/protobuf/v31.1/third_party/utf8_range/LICENSE (MIT; the
	// utf8_range code compiled into libprotobuf 31.1)
	'speech-engine/licences/alpine/utf8_range-LICENSE.txt': '02de69b64fc36d9e938f418e52723e42f0b2b226d58a9cb3c8dcbdf7059f5074',
	// https://raw.githubusercontent.com/espeak-ng/espeak-ng/1.52.0/COPYING (GPL-3.0-or-later), COPYING.APACHE,
	// COPYING.UCD and COPYING.BSD2 (the parts its README and ucd-tools name)
	'speech-engine/licences/alpine/espeak-ng-COPYING.txt': '8ceb4b9ee5adedde47b31e975c1d90c73ad27b6b165a1dcd80c7c545eb65b903',
	'speech-engine/licences/alpine/espeak-ng-COPYING.APACHE.txt': 'cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30',
	'speech-engine/licences/alpine/espeak-ng-COPYING.UCD.txt': 'be029c50df83105a810e391778b6edcb522d6cb4b4e142332aca54437a499bf7',
	'speech-engine/licences/alpine/espeak-ng-COPYING.BSD2.txt': 'a8b0c1c7d7af6c0415c068be8cf373799d1a42b0707b79dc4ccfcaf593cd902d',
	// https://raw.githubusercontent.com/espeak-ng/pcaudiolib/1.3/COPYING (GPL-3.0-or-later; the same text)
	'speech-engine/licences/alpine/pcaudiolib-COPYING.txt': '8ceb4b9ee5adedde47b31e975c1d90c73ad27b6b165a1dcd80c7c545eb65b903',
	// https://raw.githubusercontent.com/alsa-project/alsa-lib/v1.2.16.1/COPYING (LGPL-2.1-or-later)
	'speech-engine/licences/alpine/alsa-lib-COPYING.txt': '32434afcc8666ba060e111d715bfdb6c2d5dd8a35fa4d3ab8ad67d8f850d2f2b'
};

test('the committed lindera and Alpine licence texts are the upstream LICENSE files, verbatim', () => {
	assert.deepEqual(Object.keys(VERBATIM).sort(), [COMMITTED_TEXTS['lindera-segmenter'].file, ...ALPINE_TEXTS].sort());
	for (const [file, want] of Object.entries(VERBATIM)) {
		const got = createHash('sha256').update(readFileSync(join(repo, file))).digest('hex');
		assert.equal(got, want, `${file} SHA-256`);
	}
});
