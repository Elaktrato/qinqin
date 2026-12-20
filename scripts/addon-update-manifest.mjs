#!/usr/bin/env node
// The Firefox add-on's update manifest (#754). After Mozilla signed the release's Firefox add-on (unlisted, in
// .github/workflows/addon-sign.yml), this checks the signed file and writes the `updates.json` Firefox reads from the
// manifest's `update_url` (https://github.com/Elaktrato/qinqin/releases/latest/download/updates.json, ruling 1 of
// docs/superpowers/plans/2026-12-20-754-addon-updates.md), and the .xpi's line of the release's SHA256SUMS.
//
// The form is Firefox's (toolkit/mozapps/extensions/internal/AddonUpdateChecker.sys.mjs, parseJSONManifest):
// {addons: {<gecko id>: {updates: [{version, update_link, update_hash: "sha256:<hex>", applications: {gecko:
// {strict_min_version}}}]}}}. One entry, the newest version; the link is that release's own asset, over https.
//
// Usage: node scripts/addon-update-manifest.mjs --version X.Y.Z --xpi FILE --out updates.json [--sums SHA256SUMS]

import { createHash } from 'node:crypto';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { inflateRawSync } from 'node:zlib';

const here = fileURLToPath(new URL('.', import.meta.url));
const repoRoot = resolve(here, '..');
const RELEASES = 'https://github.com/Elaktrato/qinqin/releases/download';
/** The signed add-on is at most this big (the unsigned zip is well under 2 MB). */
const MAX_XPI = 32 * 1024 * 1024;

/** xpiName: the signed add-on's file name on the release. */
export function xpiName(version) {
	return `qinqin-addon-firefox-${version}.xpi`;
}

/** updateManifest: Firefox's update manifest for one signed version. Throws on what Firefox could not use. */
export function updateManifest({ id, version, sha256, minVersion }) {
	if (typeof id !== 'string' || id === '') throw new Error('the add-on id is missing');
	if (/^\d+\.\d+\.\d+-/.test(version)) throw new Error(`a pre-release (${version}) is never signed or offered`);
	if (!/^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/.test(version)) throw new Error(`not a release version: ${version}`);
	if (!/^[0-9a-f]{64}$/.test(sha256)) throw new Error('the SHA-256 must be 64 lower-case hex digits');
	if (typeof minVersion !== 'string' || minVersion === '') throw new Error('the minimum Firefox version is missing');
	return {
		addons: {
			[id]: {
				updates: [
					{
						version,
						update_link: `${RELEASES}/v${version}/${xpiName(version)}`,
						update_hash: `sha256:${sha256}`,
						applications: { gecko: { strict_min_version: minVersion } }
					}
				]
			}
		}
	};
}

/** readZip: the entries of a zip ({name, data}) from its central directory. Throws on what is not one. */
export function readZip(zip) {
	const end = zip.lastIndexOf(Buffer.from([0x50, 0x4b, 0x05, 0x06]));
	if (end < 0 || end + 22 > zip.length) throw new Error('not a zip: no end of central directory');
	const count = zip.readUInt16LE(end + 10);
	let at = zip.readUInt32LE(end + 16);
	const out = [];
	for (let i = 0; i < count; i++) {
		if (at + 46 > zip.length || zip.readUInt32LE(at) !== 0x02014b50) throw new Error('not a zip: a broken central directory');
		const method = zip.readUInt16LE(at + 10);
		const packed = zip.readUInt32LE(at + 20);
		const size = zip.readUInt32LE(at + 24);
		const nameLength = zip.readUInt16LE(at + 28);
		const extra = zip.readUInt16LE(at + 30);
		const comment = zip.readUInt16LE(at + 32);
		const local = zip.readUInt32LE(at + 42);
		const name = zip.subarray(at + 46, at + 46 + nameLength).toString('utf8');
		if (local + 30 > zip.length || zip.readUInt32LE(local) !== 0x04034b50) throw new Error(`not a zip: ${name} has no local header`);
		const start = local + 30 + zip.readUInt16LE(local + 26) + zip.readUInt16LE(local + 28);
		out.push({
			name,
			/** The entry's bytes, inflated when it is read (only the manifest is). */
			get data() {
				const raw = zip.subarray(start, start + packed);
				if (method === 0) return Buffer.from(raw);
				if (method === 8) return inflateRawSync(raw, { maxOutputLength: Math.max(size, 1) });
				throw new Error(`${name}: compression method ${method}`);
			}
		});
		at += 46 + nameLength + extra + comment;
	}
	return out;
}

/** checkSignedXpi: what is wrong with a signed add-on for this release ([] when nothing is). */
export function checkSignedXpi(xpi, { id, version }) {
	let entries;
	try {
		entries = readZip(xpi);
	} catch (e) {
		return [e.message];
	}
	const out = [];
	const manifestEntry = entries.find((e) => e.name === 'manifest.json');
	let manifest = null;
	try {
		manifest = manifestEntry ? JSON.parse(manifestEntry.data.toString('utf8')) : null;
	} catch {
		manifest = null;
	}
	if (manifest === null || typeof manifest !== 'object') return ['no readable manifest.json'];
	if (manifest.version !== version) out.push(`manifest version ${manifest.version}, not ${version}`);
	const gecko = manifest.browser_specific_settings?.gecko?.id;
	if (gecko !== id) out.push(`gecko id ${gecko}, not ${id}`);
	if (!entries.some((e) => e.name === 'META-INF/mozilla.rsa' || e.name === 'META-INF/cose.sig'))
		out.push('no Mozilla signature (META-INF/mozilla.rsa or META-INF/cose.sig)');
	return out;
}

/** The add-on's gecko id and minimum Firefox, from the manifest template. */
function firefoxSettings() {
	const template = JSON.parse(readFileSync(join(repoRoot, 'apps', 'extension', 'manifest.json'), 'utf8'));
	const gecko = template.firefox.browser_specific_settings.gecko;
	return { id: gecko.id, minVersion: gecko.strict_min_version };
}

function args(argv) {
	const opts = {};
	for (let i = 0; i < argv.length; i++) {
		const key = argv[i].replace(/^--/, '');
		if (!['version', 'xpi', 'out', 'sums'].includes(key) || i + 1 >= argv.length) throw new Error(`unknown argument ${argv[i]}`);
		opts[key] = argv[++i];
	}
	for (const k of ['version', 'xpi', 'out']) if (!opts[k]) throw new Error(`--${k} is required`);
	return opts;
}

/** main checks the signed file, writes the update manifest and (with --sums) sets the .xpi's line in SHA256SUMS. */
export function main(argv) {
	const opts = args(argv);
	const { id, minVersion } = firefoxSettings();
	const xpi = readFileSync(opts.xpi);
	if (xpi.length > MAX_XPI) throw new Error(`${opts.xpi} is larger than ${MAX_XPI} bytes`);
	const problems = checkSignedXpi(xpi, { id, version: opts.version });
	if (problems.length) throw new Error(`the signed add-on is refused: ${problems.join('; ')}`);
	const sha256 = createHash('sha256').update(xpi).digest('hex');
	writeFileSync(opts.out, `${JSON.stringify(updateManifest({ id, version: opts.version, sha256, minVersion }), null, '\t')}\n`);
	if (opts.sums) {
		const name = xpiName(opts.version);
		const kept = existsSync(opts.sums)
			? readFileSync(opts.sums, 'utf8')
					.split('\n')
					.filter((l) => l !== '' && !l.endsWith(`  ${name}`))
			: [];
		writeFileSync(opts.sums, `${[...kept, `${sha256}  ${name}`].join('\n')}\n`);
	}
	return { sha256, name: xpiName(opts.version) };
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
	try {
		const done = main(process.argv.slice(2));
		console.log(`${done.name}: sha256 ${done.sha256}`);
	} catch (e) {
		console.error(`::error::${e.message}`);
		process.exit(1);
	}
}
