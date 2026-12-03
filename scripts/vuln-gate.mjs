#!/usr/bin/env node
// The vulnerability gate of the security workflow (#327). It reads a scanner's JSON, fails on what the policy
// says must not ship, and lets through what `.github/vulnerability-exceptions.json` accepts, each exception with a
// reason and a date to look again (past that date the gate fails until someone renews or removes it).
//
//   node scripts/vuln-gate.mjs go <govulncheck.json>            fail on reachable (symbol-level) Go findings
//   node scripts/vuln-gate.mjs npm <dir> <npm-audit.json>       fail on high and critical npm advisories
//   node scripts/vuln-gate.mjs trivyignore <scope> <out.yaml>   write a scope's exceptions as Trivy's ignore file
//   node scripts/vuln-gate.mjs lockfile <gradle.lockfile> <configuration>...
//                                                               check Gradle lock state before Trivy scans it
//   node scripts/vuln-gate.mjs check                            only validate the exceptions file
// Options: --exceptions <file> (default .github/vulnerability-exceptions.json), --today YYYY-MM-DD.
//
// Policy (docs/superpowers/plans/2026-12-01-327-supply-chain.md): Go fails on any reachable finding (the Go
// database has no severities; govulncheck's call graph says what is reachable); npm has no reachability, so every
// high and critical advisory fails, dev dependencies included (they run in CI); the image scan (Trivy) fails on
// HIGH and CRITICAL with a fix available, and reads its exceptions from the file this writes. The Android scan
// covers only what ships in the APK (releaseRuntimeClasspath), not Gradle's build tooling (lint, the unified test
// platform, AAPT2), which never reaches a phone; `lockfile` makes sure the lock state Trivy reads is exactly that.
import { appendFileSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');

/** parseJSONStream reads JSON values written one after another (govulncheck's -format json). */
export function parseJSONStream(text) {
	const out = [];
	let depth = 0;
	let start = -1;
	let inString = false;
	let escaped = false;
	for (let i = 0; i < text.length; i++) {
		const c = text[i];
		if (inString) {
			if (escaped) escaped = false;
			else if (c === '\\') escaped = true;
			else if (c === '"') inString = false;
			continue;
		}
		if (c === '"') inString = true;
		else if (c === '{' || c === '[') {
			if (depth === 0) start = i;
			depth++;
		} else if (c === '}' || c === ']') {
			depth--;
			if (depth === 0) out.push(JSON.parse(text.slice(start, i + 1)));
		}
	}
	if (depth !== 0 || inString) throw new Error('unterminated JSON value at the end of the stream');
	return out;
}

const symbolOf = (t) => `${t.package}.${t.receiver ? `(${t.receiver}).` : ''}${t.function}`;

/**
 * goFindings sorts govulncheck's findings by level: reachable (a call path to the vulnerable symbol), imported (the
 * vulnerable package is imported, the symbol is not called) and required (only the module is required). A finding
 * is listed once, at its highest level.
 */
export function goFindings(objects) {
	const osv = new Map();
	for (const o of objects) if (o.osv) osv.set(o.osv.id, o.osv);
	const level = new Map();
	for (const o of objects) {
		if (!o.finding) continue;
		const f = o.finding;
		const t = f.trace?.[0] ?? {};
		const rank = t.function ? 3 : t.package ? 2 : 1;
		const prev = level.get(f.osv);
		if (prev && prev.rank >= rank) continue;
		level.set(f.osv, {
			rank,
			id: f.osv,
			module: t.module ?? '',
			version: t.version ?? '',
			where: t.function ? symbolOf(t) : (t.package ?? t.module ?? ''),
			fixed: f.fixed_version ?? '',
			summary: osv.get(f.osv)?.summary ?? '',
			severity: 'reachable'
		});
	}
	const all = [...level.values()].sort((a, b) => a.id.localeCompare(b.id));
	const pick = (rank) => all.filter((f) => f.rank === rank).map(({ rank: _r, ...f }) => f);
	return { reachable: pick(3), imported: pick(2), required: pick(1) };
}

/** npmFindings lists npm audit's (v2 report) advisories once each: id from the advisory URL, package, severity. */
export function npmFindings(report) {
	// npm audit exits non-zero both on findings and on failures; a failed audit must not read as a clean one.
	if (report.error || report.auditReportVersion !== 2) throw new Error(`npm audit did not produce a report: ${JSON.stringify(report.error ?? report).slice(0, 300)}`);
	const seen = new Map();
	for (const v of Object.values(report.vulnerabilities ?? {})) {
		for (const via of v.via ?? []) {
			if (typeof via !== 'object') continue;
			const id = /\/(GHSA-[\w-]+)$/.exec(via.url ?? '')?.[1] ?? `npm-${via.source}`;
			if (seen.has(id)) continue;
			seen.set(id, { id, package: via.name, severity: via.severity, summary: via.title ?? '', range: via.range ?? '', url: via.url ?? '' });
		}
	}
	return [...seen.values()].sort((a, b) => a.package.localeCompare(b.package) || a.id.localeCompare(b.id));
}

const isDate = (s) => typeof s === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(s) && !Number.isNaN(Date.parse(`${s}T00:00:00Z`)) && new Date(`${s}T00:00:00Z`).toISOString().startsWith(s);
const validScope = (s) => s === 'go' || s === 'image' || s === 'gradle' || /^npm:[\w./-]+$/.test(s ?? '');

/** exceptionProblems checks each exception's fields and that its review date has not passed. */
export function exceptionProblems(list, today) {
	const out = [];
	for (const e of list) {
		const name = `${e.id} (${e.scope})`;
		const missing = ['id', 'scope', 'package', 'severity', 'reason', 'added', 'review_by'].filter((k) => !e[k]);
		if (missing.length) out.push(`${name}: missing ${missing.join(', ')}`);
		if (e.scope && !validScope(e.scope)) out.push(`${name}: unknown scope (go, image, gradle, npm:<directory>)`);
		if (e.review_by && !isDate(e.review_by)) out.push(`${name}: review_by is not a date (YYYY-MM-DD)`);
		else if (e.review_by && e.review_by < today)
			out.push(`${name}: the review date ${e.review_by} has passed; look at it again and renew or remove the exception`);
	}
	return out;
}

/** gate applies the policy: what `fails` selects fails unless an exception of the same scope accepts its id. */
export function gate(findings, exceptions, scope, fails) {
	const mine = exceptions.filter((e) => e.scope === scope);
	const ids = new Set(mine.map((e) => e.id));
	const failures = [];
	const accepted = [];
	const reported = [];
	for (const f of findings) {
		if (ids.has(f.id)) accepted.push(f);
		else if (fails(f)) failures.push(f);
		else reported.push(f);
	}
	const used = new Set(findings.map((f) => f.id));
	return { failures, accepted, reported, unused: mine.filter((e) => !used.has(e.id)) };
}

const yamlString = (s) => JSON.stringify(String(s));

/** trivyIgnore renders a scope's exceptions as Trivy's .trivyignore.yaml (expired_at makes Trivy drop them too). */
export function trivyIgnore(exceptions, scope) {
	const head = '# Generated by scripts/vuln-gate.mjs from .github/vulnerability-exceptions.json; do not edit.\n';
	const mine = exceptions.filter((e) => e.scope === scope);
	if (!mine.length) return head + 'vulnerabilities: []\n';
	return (
		head +
		'vulnerabilities:\n' +
		mine.map((e) => `  - id: ${yamlString(e.id)}\n    statement: ${yamlString(e.reason)}\n    expired_at: ${e.review_by}\n`).join('')
	);
}

/**
 * lockfileProblems checks Gradle lock state (gradle.lockfile) before Trivy scans it: every locked module must
 * belong only to the configurations that ship, and at least one must be locked (an empty file scans clean).
 */
export function lockfileProblems(text, shipped) {
	const problems = [];
	let locked = 0;
	for (const raw of text.split('\n')) {
		const line = raw.trim();
		if (!line || line.startsWith('#') || line.startsWith('empty=')) continue;
		const m = /^([^=\s]+:[^=\s]+:[^=\s]+)=(.*)$/.exec(line);
		if (!m) {
			problems.push(`unreadable line: ${line}`);
			continue;
		}
		locked++;
		const extra = m[2].split(',').map((c) => c.trim()).filter((c) => c && !shipped.includes(c));
		if (extra.length) problems.push(`${m[1]} is locked for configurations that do not ship: ${extra.join(', ')}`);
	}
	if (!locked) problems.push('no dependency is locked: the scan would see nothing');
	return problems;
}

function report(title, r) {
	const lines = [`### ${title}`, ''];
	const row = (f, what) => `- **${what}** ${f.id} ${f.package ?? f.module} ${f.severity}${f.where ? ` at ${f.where}` : ''}${f.fixed ? `, fixed in ${f.fixed}` : ''}: ${f.summary}`;
	for (const f of r.failures) lines.push(row(f, 'FAIL'));
	for (const f of r.accepted) lines.push(row(f, 'accepted'));
	for (const f of r.reported) lines.push(row(f, 'below the threshold'));
	for (const e of r.unused) lines.push(`- unused exception ${e.id} (${e.scope}): nothing needs it any more; remove it`);
	if (lines.length === 2) lines.push('No findings.');
	const text = lines.join('\n') + '\n';
	process.stdout.write(text);
	if (process.env.GITHUB_STEP_SUMMARY) appendFileSync(process.env.GITHUB_STEP_SUMMARY, text + '\n');
	for (const f of r.failures) console.log(`::error title=${f.id}::${f.package ?? f.module}: ${f.summary}`);
	for (const e of r.unused) console.log(`::warning title=${e.id}::exception no longer needed`);
}

function main(argv) {
	const args = [...argv];
	const opt = (name, def) => {
		const i = args.indexOf(name);
		if (i < 0) return def;
		const v = args[i + 1];
		args.splice(i, 2);
		return v;
	};
	const exceptionsFile = opt('--exceptions', join(root, '.github', 'vulnerability-exceptions.json'));
	const today = opt('--today', new Date().toISOString().slice(0, 10));
	const exceptions = JSON.parse(readFileSync(exceptionsFile, 'utf8')).exceptions ?? [];
	const problems = exceptionProblems(exceptions, today);
	for (const p of problems) console.log(`::error title=vulnerability exceptions::${p}`);
	const [cmd, ...rest] = args;
	let failed = problems.length > 0;
	if (cmd === 'go') {
		const f = goFindings(parseJSONStream(readFileSync(rest[0], 'utf8')));
		const r = gate(f.reachable, exceptions, 'go', () => true);
		report('Go: reachable vulnerabilities (govulncheck)', r);
		const info = [...f.imported, ...f.required];
		if (info.length)
			console.log(`Not reachable (reported only): ${info.map((x) => `${x.id} ${x.module}${x.fixed ? ` (fixed in ${x.fixed})` : ''}`).join(', ')}`);
		failed ||= r.failures.length > 0;
	} else if (cmd === 'npm') {
		const [dir, file] = rest;
		const r = gate(npmFindings(JSON.parse(readFileSync(file, 'utf8'))), exceptions, `npm:${dir}`, (x) =>
			['high', 'critical'].includes(x.severity)
		);
		report(`npm: ${dir} (npm audit)`, r);
		failed ||= r.failures.length > 0;
	} else if (cmd === 'trivyignore') {
		writeFileSync(rest[1], trivyIgnore(exceptions, rest[0]));
	} else if (cmd === 'lockfile') {
		const [file, ...shipped] = rest;
		const p = lockfileProblems(readFileSync(file, 'utf8'), shipped);
		for (const x of p) console.log(`::error title=Gradle lock state::${x}`);
		if (!p.length) console.log(`${file}: only ${shipped.join(', ')}; ready to scan`);
		failed ||= p.length > 0;
	} else if (cmd !== 'check') {
		console.error('usage: vuln-gate.mjs go <file> | npm <dir> <file> | trivyignore <scope> <out> | lockfile <file> <conf>... | check');
		return 2;
	}
	return failed ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) process.exit(main(process.argv.slice(2)));
