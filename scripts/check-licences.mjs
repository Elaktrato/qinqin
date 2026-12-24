#!/usr/bin/env node
// The licences of qinqin's dependencies against the project's licence rule (#327, LICENSING.md "Dependencies").
// qinqin's code is AGPL-3.0-or-later. The rule keeps what it is built from permissive (or, for tools that never
// ship, weak copyleft at file level), which fits the AGPL and keeps the code free to relicense. A new dependency with another licence, or none, fails the security workflow.
//
//   node scripts/check-licences.mjs npm <package-lock.json>...   the `license` fields of an npm lockfile (v2/v3)
//   node scripts/check-licences.mjs go <go-licenses.csv> [<own module>]   go-licenses v2 `report` output
//   node scripts/check-licences.mjs cargo <metadata.json|->   `cargo metadata --format-version 1` (the speech sidecar)
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

/** Allowed everywhere: permissive licences that ask for no more than a notice. */
export const ALLOWED = new Set([
	'MIT',
	'MIT-0',
	'ISC',
	'0BSD',
	'BSD-2-Clause',
	'BSD-3-Clause',
	'Apache-2.0',
	'BlueOak-1.0.0',
	'CC0-1.0',
	'Unlicense',
	'Zlib',
	'CC-BY-4.0',
	// The Unicode License v3 (data files and software; a notice only). 18 ICU4X crates of the speech sidecar carry it
	// on its own, through lindera → url → idna (LICENSING.md "Dependencies"). ISC above covers its `libloading`.
	'Unicode-3.0'
]);

/** Allowed only in development dependencies (build and test tools that are never shipped). */
export const DEV_ONLY = new Set(['MPL-2.0', 'Python-2.0']);

/** Packages with a licence outside the lists, each accepted for a documented reason. */
export const PACKAGE_EXCEPTIONS = new Map([
	[
		'hanzi-writer-data',
		'Arphic Public License: the stroke data is built into its own data pack (hanzi-writer-strokes), shipped with ' +
			'the licence text and credited on the Sources page; never compiled into the app (docs/sources.md, "Stroke-order data").'
	]
]);

/** spdxAllowed evaluates an SPDX expression: OR needs one allowed side, AND needs both. */
export function spdxAllowed(expr, ok) {
	const tokens = (expr ?? '').match(/\(|\)|[^\s()]+/g) ?? [];
	if (!tokens.length) return false;
	let i = 0;
	const atom = () => {
		const t = tokens[i++];
		if (t === '(') {
			const v = or();
			i++; // ')'
			return v;
		}
		if (t === undefined || t === 'AND' || t === 'OR' || t === ')') return false;
		return ok(t.replace(/\+$/, ''));
	};
	const and = () => {
		let v = atom();
		while (tokens[i] === 'AND') {
			i++;
			v = atom() && v;
		}
		return v;
	};
	const or = () => {
		let v = and();
		while (tokens[i] === 'OR') {
			i++;
			v = and() || v;
		}
		return v;
	};
	const v = or();
	return i === tokens.length && v;
}

const licenceOf = (p) => (typeof p.license === 'string' ? p.license : (p.license?.type ?? ''));
const nameOf = (path) => path.replace(/^.*node_modules\//, '');

/** checkLockfile returns one problem per package whose licence the rule does not allow. */
export function checkLockfile(lock) {
	const out = [];
	if (!lock.packages || Object.keys(lock.packages).length < 2) return ['the lockfile lists no packages (lockfile v2 or v3 needed)'];
	for (const [path, p] of Object.entries(lock.packages)) {
		if (path === '' || p.link) continue;
		const name = nameOf(path);
		if (PACKAGE_EXCEPTIONS.has(name)) continue;
		const lic = licenceOf(p);
		if (!lic) {
			out.push(`${name}: no licence declared`);
			continue;
		}
		if (spdxAllowed(lic, (id) => ALLOWED.has(id))) continue;
		if (spdxAllowed(lic, (id) => ALLOWED.has(id) || DEV_ONLY.has(id)))
			out.push(...(p.dev ? [] : [`${name}: ${lic} is allowed only in development dependencies`]));
		else out.push(`${name}: ${lic} is not allowed`);
	}
	return out;
}

/** checkGoReport checks go-licenses' CSV (package,url,licence); the project's own packages are skipped. */
export function checkGoReport(csv, ownModule) {
	const out = [];
	let deps = 0;
	for (const line of csv.split('\n')) {
		if (!line.trim()) continue;
		const cells = line.split(',');
		const pkg = cells[0];
		const lic = cells[cells.length - 1].trim();
		if (pkg === ownModule || pkg.startsWith(`${ownModule}/`)) continue;
		deps++;
		if (!spdxAllowed(lic, (id) => ALLOWED.has(id))) out.push(`${pkg}: ${lic} is not allowed`);
	}
	// An empty report means go-licenses failed quietly (it exits 0), not that there is nothing to check.
	if (deps === 0) out.push('the report lists no dependencies');
	return out;
}

/** checkCargoMetadata checks the SPDX `license` of every crate in `cargo metadata` output except the workspace's own.
 *  Every platform's crates are listed (cargo metadata without --filter-platform), so the check is the strictest.
 *  The legacy `/` separator (`MIT/Apache-2.0`) means OR. A crate with only `license-file` has no SPDX expression to
 *  check and fails until someone looks at it. */
export function checkCargoMetadata(meta, allowed = ALLOWED) {
	if (!Array.isArray(meta?.packages) || !Array.isArray(meta?.workspace_members))
		return ['the metadata lists no packages (cargo metadata --format-version 1 needed)'];
	const own = new Set(meta.workspace_members);
	const out = [];
	let deps = 0;
	for (const p of meta.packages) {
		if (own.has(p.id)) continue;
		deps++;
		const name = `${p.name}@${p.version}`;
		const lic = typeof p.license === 'string' ? p.license.trim() : '';
		if (!lic) {
			out.push(`${name}: no SPDX licence declared`);
			continue;
		}
		if (!spdxAllowed(lic.replace(/\s*\/\s*/g, ' OR '), (id) => allowed.has(id))) out.push(`${name}: ${lic} is not allowed`);
	}
	if (deps === 0) out.push('the metadata lists no dependencies');
	return out;
}

function main([kind, ...files]) {
	let problems = [];
	if (kind === 'npm') {
		for (const f of files) problems.push(...checkLockfile(JSON.parse(readFileSync(f, 'utf8'))).map((p) => `${f}: ${p}`));
	} else if (kind === 'go') {
		problems = checkGoReport(readFileSync(files[0], 'utf8'), files[1] ?? 'qinqin');
	} else if (kind === 'cargo' && files.length === 1) {
		// `-` reads standard input: `cargo metadata --locked --format-version 1 | node scripts/check-licences.mjs cargo -`
		problems = checkCargoMetadata(JSON.parse(readFileSync(files[0] === '-' ? 0 : files[0], 'utf8')));
	} else {
		console.error(
			'usage: check-licences.mjs npm <package-lock.json>... | go <go-licenses.csv> [<own module>] | cargo <metadata.json|->'
		);
		return 2;
	}
	for (const p of problems) console.log(`::error title=dependency licence::${p}`);
	console.log(problems.length ? `${problems.length} licence problem(s)` : 'All dependency licences are allowed.');
	return problems.length ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) process.exit(main(process.argv.slice(2)));
