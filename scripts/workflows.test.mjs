// The supply-chain rules of the CI (#327), kept true on every branch:
//   - every action is pinned to a full commit SHA, with the version it stands for in a comment;
//   - every workflow declares top-level `permissions:`, and every job its own `permissions:` and `timeout-minutes:`;
//   - no `pull_request_target` or `workflow_run` (they run with secrets on code a pull request controls);
//   - no `${{ }}` expression inside a `run:` script (values go through `env:`, never into the script text);
//   - every `actions/checkout` sets `persist-credentials: false`;
//   - a workflow a pull request can start references no secret but GITHUB_TOKEN, and that only in push-only jobs;
//   - `npm ci`, never `npm install`, in workflows and the Dockerfile;
//   - every Dockerfile base image (and the `# syntax=` frontend) and every image a workflow runs is pinned by digest;
//   - Dependabot covers every lockfile directory, the Gradle build, the Dockerfile and the actions.
// node --test scripts/workflows.test.mjs
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { readdirSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const wfDir = join(root, '.github', 'workflows');

const indentOf = (line) => line.length - line.trimStart().length;
const isBlankOrComment = (line) => line.trim() === '' || line.trim().startsWith('#');

/** unpinnedUses lists every `uses:` that is not a local action or pinned to a 40-hex commit with a `# v…` comment. */
export function unpinnedUses(text) {
	const bad = [];
	for (const line of text.split('\n')) {
		const m = /^\s*(?:-\s+)?uses:\s*(['"]?)([^\s'"#]+)\1\s*(#.*)?$/.exec(line);
		if (!m) continue;
		const ref = m[2];
		if (ref.startsWith('./')) continue;
		if (ref.startsWith('docker://')) {
			if (!/@sha256:[0-9a-f]{64}$/.test(ref)) bad.push(ref);
			continue;
		}
		if (!/^[\w.-]+\/[\w./-]+@[0-9a-f]{40}$/.test(ref) || !/^#\s*v\d/.test(m[3] ?? '')) bad.push(ref);
	}
	return bad;
}

/** jobs splits the `jobs:` mapping into { name, lines } blocks (the lines below the job key). */
export function jobs(text) {
	const lines = text.split('\n');
	const start = lines.findIndex((l) => /^jobs:\s*$/.test(l));
	if (start < 0) return [];
	const out = [];
	for (let i = start + 1; i < lines.length; i++) {
		const l = lines[i];
		if (isBlankOrComment(l)) continue;
		if (indentOf(l) === 0) break;
		const m = /^ {2}([\w-]+):\s*$/.exec(l);
		if (m) out.push({ name: m[1], lines: [] });
		else if (out.length) out[out.length - 1].lines.push(l);
	}
	return out;
}

/** jobProblems lists the jobs without their own `permissions:` or `timeout-minutes:`. */
export function jobProblems(text) {
	const bad = [];
	for (const j of jobs(text)) {
		if (!j.lines.some((l) => /^ {4}permissions:/.test(l))) bad.push(`${j.name}: no permissions`);
		if (!j.lines.some((l) => /^ {4}timeout-minutes:\s*\d+/.test(l))) bad.push(`${j.name}: no timeout-minutes`);
	}
	return bad;
}

/** runExpressions lists the `${{ }}` expressions inside `run:` scripts. */
export function runExpressions(text) {
	const lines = text.split('\n');
	const bad = [];
	for (let i = 0; i < lines.length; i++) {
		const m = /^(\s*)(?:-\s+)?run:\s*(.*)$/.exec(lines[i]);
		if (!m) continue;
		const keyIndent = indentOf(lines[i]) + (lines[i].trimStart().startsWith('-') ? 2 : 0);
		const script = [m[2]];
		if (/^[|>][-+]?\s*$/.test(m[2])) {
			for (let k = i + 1; k < lines.length; k++) {
				if (lines[k].trim() !== '' && indentOf(lines[k]) <= keyIndent) break;
				script.push(lines[k]);
			}
		}
		for (const s of script) for (const e of s.match(/\$\{\{[^}]*\}\}/g) ?? []) bad.push(`line ${i + 1}: ${e}`);
	}
	return bad;
}

/** steps returns each step's lines (the `- ` line and the lines below it). */
export function steps(text) {
	const lines = text.split('\n');
	const out = [];
	let cur = null;
	let dash = -1;
	for (const l of lines) {
		const m = /^(\s*)-\s+\S/.exec(l);
		if (m && (cur === null || indentOf(l) <= dash)) {
			cur = [l];
			dash = indentOf(l);
			out.push(cur);
			continue;
		}
		if (cur && l.trim() !== '' && indentOf(l) <= dash) {
			cur = null;
			dash = -1;
			continue;
		}
		if (cur) cur.push(l);
	}
	return out;
}

/** checkoutsKeepingCredentials counts the checkout steps without `persist-credentials: false`. */
export function checkoutsKeepingCredentials(text) {
	return steps(text).filter(
		(s) => /uses:\s*actions\/checkout@/.test(s.join('\n')) && !/persist-credentials:\s*false/.test(s.join('\n'))
	).length;
}

/** triggeredByPullRequests: the workflow has a pull_request (or pull_request_target) trigger. */
export function triggeredByPullRequests(text) {
	const on = /^on:\s*(.*)$/m.exec(text);
	if (!on) return false;
	if (/pull_request/.test(on[1])) return true;
	const block = text.slice(on.index).split('\n').slice(1);
	for (const l of block) {
		if (isBlankOrComment(l)) continue;
		if (indentOf(l) === 0) break;
		if (/^\s{2}-?\s*pull_request(_target)?\b/.test(l)) return true;
	}
	return false;
}

/** secretProblems: in a pull-request workflow, no secret but GITHUB_TOKEN, and that one only in push-only jobs. */
export function secretProblems(text) {
	if (!triggeredByPullRequests(text)) return [];
	const bad = [];
	for (const s of text.match(/secrets\.[A-Za-z_]+/g) ?? []) if (s !== 'secrets.GITHUB_TOKEN') bad.push(s);
	for (const j of jobs(text)) {
		const body = j.lines.join('\n');
		if (!/secrets\.GITHUB_TOKEN|github\.token/.test(body)) continue;
		const cond = j.lines.find((l) => /^ {4}if:/.test(l)) ?? '';
		if (!/github\.event_name == 'push'/.test(cond)) bad.push(`${j.name}: GITHUB_TOKEN in a job a pull request runs`);
	}
	return bad;
}

/** npmInstalls lists `npm install` / `npm i` / `npm add` commands (lockfile drift); `npm ci` is the rule. */
export function npmInstalls(text) {
	return text
		.split('\n')
		.filter((l) => !l.trim().startsWith('#'))
		.filter((l) => /\bnpm\s+(install|i|add)\b/.test(l))
		.map((l) => l.trim());
}

/** unpinnedImages lists the Dockerfile's base images (and its syntax frontend) not pinned by digest. */
export function unpinnedImages(dockerfile) {
	const bad = [];
	const stages = new Set();
	for (const raw of dockerfile.split('\n')) {
		const syntax = /^#\s*syntax=(\S+)/.exec(raw);
		if (syntax && !/@sha256:[0-9a-f]{64}$/.test(syntax[1])) bad.push(syntax[1]);
		const m = /^FROM\s+(?:--platform=\S+\s+)?(\S+)(?:\s+AS\s+(\S+))?/i.exec(raw.trim());
		if (!m) continue;
		if (!stages.has(m[1]) && !/@sha256:[0-9a-f]{64}$/.test(m[1])) bad.push(m[1]);
		if (m[2]) stages.add(m[2]);
	}
	return bad;
}

/** unpinnedRunImages lists the images a workflow's `docker run` starts without a digest. */
export function unpinnedRunImages(text) {
	const bad = [];
	for (const l of text.split('\n')) {
		if (!/docker run\b/.test(l)) continue;
		for (const t of l.split(/\s+/)) {
			if (/^[a-z0-9][\w./-]*:[\w.-]+(@sha256:[0-9a-f]{64})?$/.test(t) && !t.includes('@sha256:'))
				bad.push(t);
		}
	}
	return bad;
}

/** dependabotUpdates reads `package-ecosystem` and `directory`/`directories` pairs from dependabot.yml. */
export function dependabotUpdates(text) {
	const out = [];
	let cur = null;
	let inDirs = false;
	for (const l of text.split('\n')) {
		const eco = /^\s*-\s*package-ecosystem:\s*["']?([\w-]+)["']?/.exec(l);
		if (eco) {
			cur = { ecosystem: eco[1], directories: [] };
			out.push(cur);
			inDirs = false;
			continue;
		}
		if (!cur) continue;
		const dir = /^\s+directory:\s*["']?([^"'\s]+)["']?/.exec(l);
		if (dir) cur.directories.push(dir[1]);
		if (/^\s+directories:\s*$/.test(l)) {
			inDirs = true;
			continue;
		}
		const item = /^\s+-\s*["']?(\/[^"'\s]*)["']?\s*$/.exec(l);
		if (inDirs && item) cur.directories.push(item[1]);
		else if (inDirs && l.trim() !== '' && !item) inDirs = false;
	}
	return out;
}

// --- unit tests of the readers ---

test('unpinnedUses accepts a SHA with a version comment and local actions, nothing else', () => {
	const wf = [
		'      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1',
		'      - uses: actions/setup-go@v7',
		'      - uses: actions/cache@55cc8345863c7cc4c66a329aec7e433d2d1c52a9',
		'      - uses: ./.github/actions/local',
		'        uses: gradle/actions/wrapper-validation@8da46b539cd8fe6ab27ca75128919a18d757604c # v6.4.1',
		'      - uses: docker://alpine:3.22'
	].join('\n');
	assert.deepEqual(unpinnedUses(wf), [
		'actions/setup-go@v7',
		'actions/cache@55cc8345863c7cc4c66a329aec7e433d2d1c52a9',
		'docker://alpine:3.22'
	]);
});

test('jobProblems finds jobs without permissions or a timeout', () => {
	const wf = [
		'permissions:',
		'  contents: read',
		'jobs:',
		'  a:',
		'    runs-on: ubuntu-latest',
		'    permissions:',
		'      contents: read',
		'    timeout-minutes: 5',
		'  b:',
		'    runs-on: ubuntu-latest',
		'    steps:',
		'      - run: echo'
	].join('\n');
	assert.deepEqual(jobProblems(wf), ['b: no permissions', 'b: no timeout-minutes']);
});

test('runExpressions finds ${{ }} inside run scripts only', () => {
	const wf = [
		'      - name: x',
		'        env:',
		'          A: ${{ inputs.a }}',
		'        run: |',
		'          echo "$A"',
		'          echo "${{ matrix.name }}"',
		'      - run: echo ${{ github.event.issue.title }}',
		'      - uses: x/y@0000000000000000000000000000000000000000 # v1',
		'        with:',
		'          k: ${{ runner.temp }}'
	].join('\n');
	assert.deepEqual(runExpressions(wf), ['line 4: ${{ matrix.name }}', 'line 7: ${{ github.event.issue.title }}']);
});

test('checkoutsKeepingCredentials counts checkouts without persist-credentials: false', () => {
	const wf = [
		'    steps:',
		'      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1',
		'        with:',
		'          persist-credentials: false',
		'      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1',
		'      - run: echo'
	].join('\n');
	assert.equal(checkoutsKeepingCredentials(wf), 1);
});

test('secretProblems: pull-request workflows keep secrets out, GITHUB_TOKEN only in push-only jobs', () => {
	const head = 'on:\n  pull_request:\n  push:\njobs:\n';
	const ok = head + "  img:\n    if: github.event_name == 'push' && true\n    steps:\n      - x: ${{ secrets.GITHUB_TOKEN }}\n";
	assert.deepEqual(secretProblems(ok), []);
	const bad = head + '  t:\n    steps:\n      - x: ${{ secrets.GITHUB_TOKEN }}\n      - y: ${{ secrets.NPM }}\n';
	assert.deepEqual(secretProblems(bad), ['secrets.NPM', 't: GITHUB_TOKEN in a job a pull request runs']);
	assert.deepEqual(secretProblems('on:\n  push:\njobs:\n  t:\n    steps:\n      - x: ${{ secrets.WIKI }}\n'), []);
});

test('unpinnedImages wants digests on every base image and the syntax line, not on stage names', () => {
	const df = [
		'# syntax=docker/dockerfile:1',
		'FROM node:26-alpine AS web',
		'FROM golang:1.26-alpine@sha256:' + 'a'.repeat(64) + ' AS build',
		'FROM web',
		'FROM --platform=linux/amd64 alpine:3.22'
	].join('\n');
	assert.deepEqual(unpinnedImages(df), ['docker/dockerfile:1', 'node:26-alpine', 'alpine:3.22']);
});

test('dependabotUpdates reads ecosystems with directory and directories', () => {
	const yml = [
		'version: 2',
		'updates:',
		'  - package-ecosystem: "npm"',
		'    directories:',
		'      - "/apps/web"',
		'      - "/apps/android"',
		'    schedule:',
		'      interval: weekly',
		'  - package-ecosystem: gomod',
		'    directory: /server'
	].join('\n');
	assert.deepEqual(dependabotUpdates(yml), [
		{ ecosystem: 'npm', directories: ['/apps/web', '/apps/android'] },
		{ ecosystem: 'gomod', directories: ['/server'] }
	]);
});

// --- the rules on the real tree ---

const workflows = readdirSync(wfDir)
	.filter((f) => /\.ya?ml$/.test(f))
	.map((f) => ({ name: f, text: readFileSync(join(wfDir, f), 'utf8') }));

test('there are workflows to check', () => assert.ok(workflows.length >= 7));

for (const { name, text } of workflows) {
	test(`${name}: actions pinned to commit SHAs`, () => assert.deepEqual(unpinnedUses(text), []));
	test(`${name}: top-level permissions`, () => assert.match(text, /^permissions:/m));
	test(`${name}: every job has permissions and a timeout`, () => assert.deepEqual(jobProblems(text), []));
	test(`${name}: no pull_request_target or workflow_run`, () => {
		const code = text
			.split('\n')
			.filter((l) => !l.trim().startsWith('#'))
			.join('\n');
		assert.doesNotMatch(code, /pull_request_target|workflow_run/);
	});
	test(`${name}: no expressions inside run scripts`, () => assert.deepEqual(runExpressions(text), []));
	test(`${name}: checkouts do not keep the token`, () => assert.equal(checkoutsKeepingCredentials(text), 0));
	test(`${name}: no secrets on pull requests`, () => assert.deepEqual(secretProblems(text), []));
	test(`${name}: npm ci, never npm install`, () => assert.deepEqual(npmInstalls(text), []));
	test(`${name}: images run by digest`, () => assert.deepEqual(unpinnedRunImages(text), []));
}

test('Dockerfile: base images and the syntax frontend pinned by digest, npm ci only', () => {
	const df = readFileSync(join(root, 'Dockerfile'), 'utf8');
	assert.deepEqual(unpinnedImages(df), []);
	assert.deepEqual(npmInstalls(df), []);
});

test('Dependabot covers every lockfile, the Gradle build, the Dockerfile and the actions', () => {
	const updates = dependabotUpdates(readFileSync(join(root, '.github', 'dependabot.yml'), 'utf8'));
	const has = (eco, dir) => updates.some((u) => u.ecosystem === eco && u.directories.includes(dir));
	const files = execFileSync('git', ['ls-files'], { cwd: root, encoding: 'utf8' }).split('\n');
	const want = [];
	for (const f of files) {
		if (f.endsWith('package-lock.json') && !f.includes('node_modules/') && !f.includes('testdata/'))
			want.push(['npm', '/' + dirname(f)]);
		if (/(^|\/)go\.mod$/.test(f) && !f.includes('testdata/')) want.push(['gomod', '/' + dirname(f)]);
	}
	want.push(['gradle', '/apps/android/android'], ['docker', '/'], ['github-actions', '/']);
	const missing = want.filter(([e, d]) => !has(e, d)).map(([e, d]) => `${e} ${d}`);
	assert.deepEqual(missing, []);
});

/** outputDirProblems lists every trivy-action `output:` whose folder no earlier step of the same job creates
 *  (Trivy does not create it: the v0.10.0 tag build failed on dist/sbom/). */
export function outputDirProblems(text) {
	const bad = [];
	const jobs = text.split(/\n(?= {2}[A-Za-z0-9_-]+:\s*$)/m);
	for (const job of jobs) {
		const lines = job.split('\n');
		let inTrivy = false;
		for (let i = 0; i < lines.length; i++) {
			const line = lines[i];
			if (/^\s*-\s/.test(line)) inTrivy = false;
			if (/uses:\s*aquasecurity\/trivy-action@/.test(line)) inTrivy = true;
			const m = /^\s*output:\s*['"]?([^\s'"#]+)/.exec(line);
			if (!inTrivy || !m || !m[1].includes('/')) continue;
			const dir = m[1].slice(0, m[1].lastIndexOf('/'));
			const before = lines.slice(0, i).join('\n');
			if (!new RegExp(`mkdir -p [^\\n]*\\b${dir.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&')}\\b`).test(before))
				bad.push(`${m[1]} (no earlier mkdir -p ${dir})`);
		}
	}
	return bad;
}

test('outputDirProblems finds a Trivy output whose folder is never made', () => {
	const job = (steps) => `jobs:\n  image:\n    steps:\n${steps}`;
	const trivy = '      - uses: aquasecurity/trivy-action@abc # v1\n        with:\n          output: dist/sbom/x.json\n';
	assert.deepEqual(outputDirProblems(job(trivy)), ['dist/sbom/x.json (no earlier mkdir -p dist/sbom)']);
	assert.deepEqual(outputDirProblems(job('      - run: mkdir -p dist/sbom\n' + trivy)), []);
	assert.deepEqual(outputDirProblems(job('      - uses: actions/upload-artifact@abc # v1\n        with:\n          output: dist/a/b\n')), []);
});

test('every Trivy output folder is created before Trivy writes to it', () => {
	for (const f of readdirSync(wfDir).filter((n) => n.endsWith('.yml'))) {
		assert.deepEqual(outputDirProblems(readFileSync(join(wfDir, f), 'utf8')), [], f);
	}
});
