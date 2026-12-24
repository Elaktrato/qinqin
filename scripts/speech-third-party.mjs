#!/usr/bin/env node
// speech-engine/THIRD-PARTY.md: the crates compiled into (or used to build) the speech sidecar, their SPDX licences
// and the licence texts their published packages carry. Generated from `cargo metadata` (so from Cargo.lock) and the
// LICENSE*/COPYING*/NOTICE*/UNLICENSE files in the local cargo registry; never edited by hand. A crate whose published
// package carries no licence file gets a committed text from COMMITTED_TEXTS; the image ships the generated file in
// /usr/share/licenses/qinqin-speech/ (Dockerfile, stage `speech`).
//
//   node scripts/speech-third-party.mjs            write speech-engine/THIRD-PARTY.md
//   node scripts/speech-third-party.mjs --check    exit 1 when the committed file is not what the lockfile gives,
//                                                   when a crate has no licence text (none in its package and
//                                                   none committed), or when an ALPINE_TEXTS file is missing
//   ... [--metadata <file|->]                       read `cargo metadata --format-version 1` output instead of
//                                                   running `cargo metadata --locked` (cargo on PATH, crates fetched)
//
// The licences themselves are checked by `node scripts/check-licences.mjs cargo` (LICENSING.md "Dependencies").
import { execFileSync } from 'node:child_process';
import { existsSync, readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const crateDir = join(root, 'speech-engine');
const outFile = join(crateDir, 'THIRD-PARTY.md');

// Crates whose published package has no licence file (B2): the licence they must declare and the committed text that
// stands in for it, by path from the repository root. jpreprocess's LICENSE (fetchpack commits it verbatim for the
// Japanese speech pack) covers its workspace crates and jlabel, which the same JPreprocess team publishes from
// github.com/jpreprocess. lindera's LICENSE at v7.0.0 (the lindera workspace's) covers lindera-dictionary and
// lindera-segmenter. A text that is not committed yet is pending: --check fails until it is.
const JPREPROCESS = 'server/internal/fetchpack/licences/JPREPROCESS-LICENSE.txt';
const LINDERA = 'speech-engine/licences/LINDERA-LICENSE.txt';
export const COMMITTED_TEXTS = {
	jlabel: { license: 'BSD-3-Clause', file: JPREPROCESS },
	jpreprocess: { license: 'BSD-3-Clause', file: JPREPROCESS },
	'jpreprocess-core': { license: 'BSD-3-Clause', file: JPREPROCESS },
	'jpreprocess-jpcommon': { license: 'BSD-3-Clause', file: JPREPROCESS },
	'jpreprocess-njd': { license: 'BSD-3-Clause', file: JPREPROCESS },
	'jpreprocess-window': { license: 'BSD-3-Clause', file: JPREPROCESS },
	'lindera-dictionary': { license: 'MIT', file: LINDERA },
	'lindera-segmenter': { license: 'MIT', file: LINDERA }
};

// The licence texts of Alpine's onnxruntime and the libraries it pulls in, which the image ships next to this file
// (speech-engine/licences/alpine/README.md; abseil-cpp's Apache-2.0 text is copied at build time). Alpine's packages
// install none, so they are committed; --check fails while one is missing.
export const ALPINE_TEXTS = [
	'speech-engine/licences/alpine/alsa-lib-COPYING.txt',
	'speech-engine/licences/alpine/espeak-ng-COPYING.APACHE.txt',
	'speech-engine/licences/alpine/espeak-ng-COPYING.BSD2.txt',
	'speech-engine/licences/alpine/espeak-ng-COPYING.UCD.txt',
	'speech-engine/licences/alpine/espeak-ng-COPYING.txt',
	'speech-engine/licences/alpine/onnxruntime-LICENSE.txt',
	'speech-engine/licences/alpine/protobuf-LICENSE.txt',
	'speech-engine/licences/alpine/pcaudiolib-COPYING.txt',
	'speech-engine/licences/alpine/re2-LICENSE.txt',
	'speech-engine/licences/alpine/utf8_range-LICENSE.txt'
];

const readRepoFile = (file) => (existsSync(join(root, file)) ? readFileSync(join(root, file), 'utf8') : null);

/**
 * crateLicenceFiles gives a crate's licence files: those in its package, else the committed text of COMMITTED_TEXTS
 * (marked `committed`). A committed text stands in only for the licence it was committed for; a crate that now
 * declares another one fails. A text not committed yet gives no file (the crate is then pending).
 */
export function crateLicenceFiles(pkg, readPackage = licenceFiles, readCommitted = readRepoFile) {
	const files = readPackage(pkg);
	if (files.length) return files;
	const entry = COMMITTED_TEXTS[pkg.name];
	if (!entry) return [];
	if (entry.license !== pkg.license)
		throw new Error(`${pkg.name} ${pkg.version} declares ${pkg.license}, but its committed text ${entry.file} is ${entry.license}`);
	const text = readCommitted(entry.file);
	return text == null ? [] : [{ name: entry.file, text, committed: true }];
}

/** missingTexts names the crates (but the root) with no licence text at all, as `name version`. */
export function missingTexts(meta, readFiles = crateLicenceFiles) {
	const own = new Set(meta.workspace_members);
	return meta.packages.filter((p) => !own.has(p.id) && !readFiles(p).length).map((p) => `${p.name} ${p.version}`);
}

const LICENCE_FILE = /^(licen[cs]e|copying|notice|unlicense|copyright)([-._].*)?$/i;

/** licenceFiles reads the licence files at the top of a crate's package, plus its `license-file`, sorted by name. */
export function licenceFiles(pkg) {
	const dir = dirname(pkg.manifest_path);
	const names = new Set(
		readdirSync(dir).filter((n) => LICENCE_FILE.test(n) && statSync(join(dir, n)).isFile())
	);
	if (pkg.license_file) names.add(pkg.license_file.replaceAll('\\', '/'));
	return [...names].sort().map((name) => ({ name, text: readFileSync(join(dir, name), 'utf8') }));
}

const normalise = (text) => text.replace(/\r\n?/g, '\n').replace(/[ \t]+$/gm, '').replace(/\n+$/, '');
const crate = (p) => `\`${p.name}\` ${p.version}`;

function fence(text) {
	const longest = Math.max(2, ...(text.match(/`+/g) ?? []).map((r) => r.length));
	return '`'.repeat(longest + 1);
}

/** renderThirdParty turns `cargo metadata` output into the THIRD-PARTY.md text; readFiles(pkg) gives its licence files. */
export function renderThirdParty(meta, readFiles = crateLicenceFiles) {
	const own = new Set(meta.workspace_members);
	const pkgs = meta.packages
		.filter((p) => !own.has(p.id))
		.sort((a, b) => (a.name === b.name ? a.version.localeCompare(b.version) : a.name < b.name ? -1 : 1));

	const texts = new Map(); // normalised text -> [{ pkg, name }]
	const bare = [];
	for (const p of pkgs) {
		const files = readFiles(p);
		if (!files.length || files.every((f) => f.committed)) bare.push({ pkg: p, files });
		for (const f of files) {
			const t = normalise(f.text);
			if (!texts.has(t)) texts.set(t, []);
			texts.get(t).push({ pkg: p, name: f.name, committed: f.committed === true });
		}
	}

	const out = [
		'# Third-party crates in qinqin-speech',
		'',
		'Generated by `node scripts/speech-third-party.mjs` from `cargo metadata` (the crates `Cargo.lock` resolves) and the',
		'licence files in each crate\'s published package. Do not edit it by hand: the `speech-engine` workflow runs',
		'`--check` and fails when it is stale.',
		'',
		'qinqin-speech itself is AGPL-3.0-or-later (`LICENSE`). Every crate the lockfile resolves is listed, for every platform, including',
		'the ones used only at build time (proc macros, build scripts). Their licences are checked against',
		'`LICENSING.md` ("Dependencies") by `node scripts/check-licences.mjs cargo`. ONNX Runtime is not a crate: it is',
		'Alpine\'s `onnxruntime` package, loaded at run time (see `LICENSING.md`).',
		'',
		`## Crates (${pkgs.length})`,
		'',
		'| Crate | Version | Licence | Source |',
		'| --- | --- | --- | --- |',
		...pkgs.map(
			(p) => `| \`${p.name}\` | ${p.version} | ${p.license ?? '(none declared)'} | ${p.repository ?? '(none stated)'} |`
		),
		''
	];
	if (bare.length) {
		out.push(
			'## Crates without a licence file in their package',
			'',
			...bare.map(({ pkg: p, files }) => {
				const where = p.repository ? `licence text in ${p.repository}` : 'no repository stated';
				const entry = COMMITTED_TEXTS[p.name];
				const status = files.length
					? `text committed as \`${files[0].name}\``
					: entry
						? `**pending**: commit the text as \`${entry.file}\``
						: '**no licence text**: commit one and list it in `COMMITTED_TEXTS`';
				return `- ${crate(p)} (${p.license ?? 'no licence declared'}): ${where}; ${status}`;
			}),
			''
		);
	}
	out.push('## Licence texts', '', 'Each distinct text is printed once, under the crates and files that carry it.', '');
	for (const [text, users] of texts) {
		const f = fence(text);
		const committed = [...new Set(users.filter((u) => u.committed).map((u) => u.name))];
		out.push(`### ${users.map((u) => `${crate(u.pkg)} (${u.committed ? 'committed text' : u.name})`).join(', ')}`, '');
		if (committed.length) out.push(`Committed as ${committed.map((n) => `\`${n}\``).join(', ')}.`, '');
		out.push(`${f}text`, text, f, '');
	}
	return out.join('\n');
}

function metadata(from) {
	if (from) return JSON.parse(readFileSync(from === '-' ? 0 : from, 'utf8'));
	const json = execFileSync('cargo', ['metadata', '--locked', '--format-version', '1'], {
		cwd: crateDir,
		encoding: 'utf8',
		maxBuffer: 64 << 20
	});
	return JSON.parse(json);
}

function main(args) {
	const check = args.includes('--check');
	const i = args.indexOf('--metadata');
	const meta = metadata(i >= 0 ? args[i + 1] : undefined);
	const text = renderThirdParty(meta);
	const missing = missingTexts(meta);
	for (const m of missing) {
		const file = COMMITTED_TEXTS[m.split(' ')[0]]?.file;
		const what = file ? `commit it as ${file}` : 'commit one and list it in COMMITTED_TEXTS (scripts/speech-third-party.mjs)';
		console.log(`::error title=THIRD-PARTY.md::${m} has no licence text in its package: ${what}`);
	}
	for (const file of ALPINE_TEXTS.filter((f) => !existsSync(join(root, f))))
		console.log(`::error title=THIRD-PARTY.md::the image's onnxruntime licence text ${file} is not committed yet`);
	if (!check) {
		writeFileSync(outFile, text);
		console.log(`wrote ${outFile}`);
		return 0;
	}
	let committed = '';
	try {
		committed = readFileSync(outFile, 'utf8');
	} catch {}
	if (committed !== text) {
		console.log('::error title=THIRD-PARTY.md::speech-engine/THIRD-PARTY.md is stale: run node scripts/speech-third-party.mjs');
		return 1;
	}
	console.log('speech-engine/THIRD-PARTY.md is up to date.');
	return missing.length || ALPINE_TEXTS.some((f) => !existsSync(join(root, f))) ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) process.exit(main(process.argv.slice(2)));
