// node --test scripts/vuln-gate.test.mjs
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import {
	exceptionProblems,
	gate,
	goFindings,
	lockfileProblems,
	npmFindings,
	parseJSONStream,
	trivyIgnore
} from './vuln-gate.mjs';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');

// govulncheck -format json prints indented objects one after another, not one per line.
const goStream = `{
  "config": { "scanner_name": "govulncheck", "go_version": "go1.26.0" }
}
{ "osv": { "id": "GO-2026-4870", "summary": "TLS KeyUpdate DoS", "database_specific": { "url": "https://pkg.go.dev/vuln/GO-2026-4870" } } }
{ "osv": { "id": "GO-2026-6975", "summary": "baggage {braces} \\"quoted\\"" } }
{ "osv": { "id": "GO-2026-5932", "summary": "openpgp unmaintained" } }
{ "finding": { "osv": "GO-2026-5932", "fixed_version": "v0.58.1", "trace": [ { "module": "golang.org/x/crypto", "version": "v0.58.0" } ] } }
{ "finding": { "osv": "GO-2026-6975", "trace": [ { "module": "go.opentelemetry.io/otel", "version": "v1.33.0", "package": "go.opentelemetry.io/otel/baggage" } ] } }
{ "finding": { "osv": "GO-2026-4870", "fixed_version": "v1.26.2", "trace": [ { "module": "stdlib", "version": "v1.26.0", "package": "crypto/tls", "function": "Handshake", "receiver": "*Conn" }, { "module": "qinqin", "package": "qinqin/internal/update", "function": "Probe" } ] } }
{ "finding": { "osv": "GO-2026-4870", "fixed_version": "v1.26.2", "trace": [ { "module": "stdlib", "version": "v1.26.0", "package": "crypto/tls", "function": "Read", "receiver": "*Conn" } ] } }
`;

test('parseJSONStream reads concatenated, indented JSON objects (braces and quotes inside strings too)', () => {
	const objs = parseJSONStream(goStream);
	assert.equal(objs.length, 8);
	assert.equal(objs[2].osv.summary, 'baggage {braces} "quoted"');
	assert.throws(() => parseJSONStream('{ "a": 1 } { "b": '), /unterminated/);
});

test('goFindings separates reachable (symbol) findings from imported and required ones', () => {
	const f = goFindings(parseJSONStream(goStream));
	assert.deepEqual(
		f.reachable.map((x) => [x.id, x.module, x.where]),
		[['GO-2026-4870', 'stdlib', 'crypto/tls.(*Conn).Handshake']]
	);
	assert.equal(f.reachable[0].summary, 'TLS KeyUpdate DoS');
	assert.equal(f.reachable[0].fixed, 'v1.26.2');
	assert.deepEqual(f.imported.map((x) => x.id), ['GO-2026-6975']);
	assert.deepEqual(f.required.map((x) => x.id), ['GO-2026-5932']);
});

const audit = {
	auditReportVersion: 2,
	vulnerabilities: {
		'@sveltejs/kit': {
			name: '@sveltejs/kit',
			severity: 'high',
			via: [
				{ source: 1, name: '@sveltejs/kit', title: 'form DoS', url: 'https://github.com/advisories/GHSA-3r8g-jcqq-3p5j', severity: 'high', range: '>=2.42.0 <=3.1.0' },
				{ source: 2, name: '@sveltejs/kit', title: 'batch', url: 'https://github.com/advisories/GHSA-6cf5-gc4q-fm3x', severity: 'moderate', range: '<=3.1.0' },
				'cookie'
			]
		},
		'@sveltejs/adapter-static': { name: '@sveltejs/adapter-static', severity: 'low', via: ['@sveltejs/kit'] },
		'cross-spawn': {
			name: 'cross-spawn',
			severity: 'critical',
			via: [{ source: 3, name: 'cross-spawn', title: 'Windows injection', url: 'https://github.com/advisories/GHSA-ghv9-86vm-4v8m', severity: 'critical', range: '>=7.0.0 <7.1.0' }]
		}
	}
};

test('npmFindings lists each advisory once, with its id from the advisory URL', () => {
	assert.deepEqual(
		npmFindings(audit).map((x) => [x.id, x.package, x.severity]),
		[
			['GHSA-3r8g-jcqq-3p5j', '@sveltejs/kit', 'high'],
			['GHSA-6cf5-gc4q-fm3x', '@sveltejs/kit', 'moderate'],
			['GHSA-ghv9-86vm-4v8m', 'cross-spawn', 'critical']
		]
	);
});

test('npmFindings refuses a failed audit instead of reading it as clean', () => {
	assert.throws(() => npmFindings({ error: { code: 'ENOTFOUND', summary: 'request failed' } }), /did not produce a report/);
	assert.throws(() => npmFindings({}), /did not produce a report/);
});

const exceptions = [
	{ id: 'GHSA-3r8g-jcqq-3p5j', scope: 'npm:apps/web', package: '@sveltejs/kit', severity: 'high', reason: 'no SvelteKit server at run time', added: '2026-12-01', review_by: '2027-03-01' },
	{ id: 'CVE-2026-0001', scope: 'image', package: 'busybox', severity: 'high', reason: 'applet not used', added: '2026-12-01', review_by: '2027-01-15' },
	{ id: 'GO-2026-0002', scope: 'go', package: 'x', severity: 'high', reason: 'old', added: '2026-01-01', review_by: '2026-06-01' }
];

test('exceptionProblems: every field present, dates valid, past review dates fail', () => {
	assert.deepEqual(exceptionProblems(exceptions.slice(0, 2), '2026-12-01'), []);
	assert.deepEqual(exceptionProblems(exceptions, '2026-12-01'), [
		'GO-2026-0002 (go): the review date 2026-06-01 has passed; look at it again and renew or remove the exception'
	]);
	assert.deepEqual(exceptionProblems([{ id: 'X', scope: 'npm:apps/web', review_by: '2027-13-01' }], '2026-12-01'), [
		'X (npm:apps/web): missing package, severity, reason, added',
		'X (npm:apps/web): review_by is not a date (YYYY-MM-DD)'
	]);
	assert.deepEqual(exceptionProblems([{ ...exceptions[0], scope: 'pip' }], '2026-12-01'), [
		'GHSA-3r8g-jcqq-3p5j (pip): unknown scope (go, image, gradle, npm:<directory>)'
	]);
});

test('gate: npm fails on high and critical unless excepted in the same scope; moderate passes', () => {
	const r = gate(npmFindings(audit), exceptions, 'npm:apps/web', (f) => ['high', 'critical'].includes(f.severity));
	assert.deepEqual(r.failures.map((f) => f.id), ['GHSA-ghv9-86vm-4v8m']);
	assert.deepEqual(r.accepted.map((f) => f.id), ['GHSA-3r8g-jcqq-3p5j']);
	const other = gate(npmFindings(audit), exceptions, 'npm:apps/android', (f) => ['high', 'critical'].includes(f.severity));
	assert.deepEqual(other.failures.map((f) => f.id), ['GHSA-3r8g-jcqq-3p5j', 'GHSA-ghv9-86vm-4v8m']);
});

test('gate: exceptions no finding needs are reported as unused', () => {
	const r = gate([], exceptions, 'npm:apps/web', () => true);
	assert.deepEqual(r.unused.map((e) => e.id), ['GHSA-3r8g-jcqq-3p5j']);
});

test('trivyIgnore writes the image exceptions as .trivyignore.yaml with their review date', () => {
	assert.equal(
		trivyIgnore(exceptions, 'image'),
		'# Generated by scripts/vuln-gate.mjs from .github/vulnerability-exceptions.json; do not edit.\n' +
			'vulnerabilities:\n' +
			'  - id: "CVE-2026-0001"\n' +
			'    statement: "applet not used"\n' +
			'    expired_at: 2027-01-15\n'
	);
	assert.equal(trivyIgnore([], 'image').split('\n')[1], 'vulnerabilities: []');
});

test('the committed exceptions file is valid and none is past its review date', () => {
	const file = JSON.parse(readFileSync(join(root, '.github', 'vulnerability-exceptions.json'), 'utf8'));
	assert.ok(Array.isArray(file.exceptions));
	assert.deepEqual(exceptionProblems(file.exceptions, new Date().toISOString().slice(0, 10)), []);
});

test('lockfileProblems: the Gradle lock state holds only what ships, and is not empty', () => {
	const head = '# This is a Gradle generated file for dependency locking.\n# Manual edits can break the build and are not advised.\n# This file is expected to be part of source control.\n';
	const good = head + 'androidx.core:core:1.15.0=releaseRuntimeClasspath\nandroidx.webkit:webkit:1.12.1=releaseRuntimeClasspath\nempty=\n';
	assert.deepEqual(lockfileProblems(good, ['releaseRuntimeClasspath']), []);
	// The build classpath (lint, the unified test platform) must not be scanned as if it shipped.
	const wide = head + 'io.netty:netty-handler:4.1.110.Final=_internal-unified-test-platform-android-device-provider-ddmlib,lintClassChecks\nandroidx.core:core:1.15.0=debugRuntimeClasspath,releaseRuntimeClasspath\nempty=\n';
	assert.deepEqual(lockfileProblems(wide, ['releaseRuntimeClasspath']), [
		'io.netty:netty-handler:4.1.110.Final is locked for configurations that do not ship: _internal-unified-test-platform-android-device-provider-ddmlib, lintClassChecks',
		'androidx.core:core:1.15.0 is locked for configurations that do not ship: debugRuntimeClasspath'
	]);
	// An empty lock state would scan clean: refused, like an empty licence report.
	assert.deepEqual(lockfileProblems(head + 'empty=releaseRuntimeClasspath\n', ['releaseRuntimeClasspath']), [
		'no dependency is locked: the scan would see nothing'
	]);
	assert.deepEqual(lockfileProblems(head + 'not a lock line\n', ['releaseRuntimeClasspath']), [
		'unreadable line: not a lock line',
		'no dependency is locked: the scan would see nothing'
	]);
});
