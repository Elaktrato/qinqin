// The supply-chain rules of the CI (#327), kept true on every branch:
//   - every action is pinned to a full commit SHA, with the version it stands for in a comment;
//   - every workflow declares top-level `permissions:`, and every job its own `permissions:` and `timeout-minutes:`;
//   - no `pull_request_target` or `workflow_run` (they run with secrets on code a pull request controls);
//   - no `${{ }}` expression inside a `run:` script (values go through `env:`, never into the script text);
//   - every `actions/checkout` sets `persist-credentials: false`;
//   - a workflow a pull request can start references no secret but GITHUB_TOKEN, and that only in push-only jobs;
//   - `npm ci`, never `npm install`, in workflows and the Dockerfile;
//   - every Dockerfile base image (and the `# syntax=` frontend) and every image a workflow runs is pinned by digest
//     (`docker run`, a job's `container:` and its `services:`);
//   - Dependabot covers every lockfile directory, the Gradle build, the Dockerfile and the actions;
//   - a job that pushes an image signs it with cosign (keyless, #450) by the pushed digest, never by tag, and
//     `id-token: write` (the OIDC token the signature is bound to) is granted to that job only.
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

/** unpinnedContainers lists the job `container:` and `services:` images of a workflow not pinned by digest. Both forms
 *  count: `container: img` and `container:` with `image: img` below it. */
export function unpinnedContainers(text) {
	const bad = [];
	const lines = text.split('\n');
	const pinned = (ref) => /@sha256:[0-9a-f]{64}$/.test(ref);
	const unquote = (v) => v.replace(/\s+#.*$/, '').trim().replace(/^(['"])(.*)\1$/, '$2');
	for (let i = 0; i < lines.length; i++) {
		const m = /^(\s*)(container|services):\s*(.*)$/.exec(lines[i]);
		if (!m) continue;
		const indent = m[1].length;
		const inline = unquote(m[3]);
		if (m[2] === 'container' && inline) {
			if (!pinned(inline)) bad.push(inline);
			continue;
		}
		for (let j = i + 1; j < lines.length; j++) {
			if (isBlankOrComment(lines[j])) continue;
			if (indentOf(lines[j]) <= indent) break;
			const img = /^\s*image:\s*(.+)$/.exec(lines[j]);
			if (img && !pinned(unquote(img[1]))) bad.push(unquote(img[1]));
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

/** signingProblems (#450): every job that pushes an image (`push: true`) installs cosign (sigstore/cosign-installer),
 *  has `id-token: write`, and signs what it pushed by digest: each `cosign sign`/`cosign attest` names the image as
 *  `…@$VAR`, where VAR is the step's env from `steps.<push step id>.outputs.digest`. No other job (and not the
 *  workflow's top-level permissions) gets `id-token: write`. */
export function signingProblems(text) {
	const bad = [];
	const topLevel = text.slice(0, Math.max(0, text.search(/^jobs:\s*$/m)));
	if (/^\s+id-token:\s*write/m.test(topLevel)) bad.push('top level: id-token: write');
	for (const j of jobs(text)) {
		const body = j.lines.join('\n');
		const idToken = j.lines.some((l) => /^ {6}id-token:\s*write\b/.test(l));
		const jobSteps = steps(body);
		const pushes = jobSteps.filter((s) => s.some((l) => /^\s+push:\s*true\b/.test(l)));
		const signs = jobSteps.filter((s) => s.some((l) => /\bcosign\s+(sign|attest)\b/.test(l)));
		if (!pushes.length) {
			if (idToken) bad.push(`${j.name}: id-token: write in a job that publishes no image`);
			if (signs.length) bad.push(`${j.name}: cosign in a job that publishes no image`);
			continue;
		}
		if (!idToken) bad.push(`${j.name}: publishes an image without id-token: write`);
		if (!/uses:\s*sigstore\/cosign-installer@/.test(body)) bad.push(`${j.name}: no sigstore/cosign-installer`);
		const ids = new Set();
		for (const s of pushes) {
			const id = s.map((l) => /^\s*(?:-\s+)?id:\s*([\w-]+)/.exec(l)).find(Boolean);
			if (id) ids.add(id[1]);
			else bad.push(`${j.name}: the push step has no id (its digest cannot be signed)`);
		}
		const signed = new Set();
		for (const s of signs) {
			const env = new Map();
			for (const l of s) {
				const m = /^\s+([A-Za-z_]\w*):\s*\$\{\{\s*steps\.([\w-]+)\.outputs\.digest\s*\}\}/.exec(l);
				if (m) env.set(m[1], m[2]);
			}
			for (const l of s) {
				const cmd = /\bcosign\s+(sign|attest)\b(.*)$/.exec(l);
				if (!cmd || l.trim().startsWith('#')) continue;
				const ref = /@"?\$\{?([A-Za-z_]\w*)\}?"?\s*$/.exec(cmd[2]);
				if (!ref) bad.push(`${j.name}: cosign ${cmd[1]} not by digest: ${l.trim()}`);
				else if (!ids.has(env.get(ref[1]))) bad.push(`${j.name}: cosign ${cmd[1]} not by the pushed digest: ${l.trim()}`);
				else if (cmd[1] === 'sign') signed.add(env.get(ref[1]));
			}
		}
		for (const id of ids) if (!signed.has(id)) bad.push(`${j.name}: the image pushed by step ${id} is not signed`);
	}
	return bad;
}

/** The two secrets of Mozilla's signing API (#754), created by the owner on addons.mozilla.org. */
export const AMO_SECRETS = ['AMO_JWT_ISSUER', 'AMO_JWT_SECRET'];

/** triggers: the event names under `on:` (a mapping, a list or one name). */
export function triggers(text) {
	const on = /^on:[ \t]*(.*)$/m.exec(text);
	if (!on) return [];
	const inline = on[1].replace(/#.*$/, '').trim();
	if (inline) return inline.replace(/[[\]]/g, '').split(',').map((t) => t.trim()).filter(Boolean);
	const out = [];
	for (const l of text.slice(on.index).split('\n').slice(1)) {
		if (isBlankOrComment(l)) continue;
		if (indentOf(l) === 0) break;
		const m = /^ {2}-?\s*([\w-]+):?/.exec(l);
		if (m && indentOf(l) === 2) out.push(m[1]);
	}
	return out;
}

/**
 * amoSecretProblems (#754): the AMO secrets reach one step only, of a job that runs only for a published release's
 * v* tag and never for a pre-release, in a workflow nothing but a release starts; the step reads them from its own
 * env, never prints them, and without them ends green with a notice instead of failing the release.
 */
export function amoSecretProblems(text) {
	const uses = AMO_SECRETS.filter((s) => new RegExp(`secrets\\.${s}\\b`).test(text));
	if (!uses.length) return [];
	const bad = [];
	if (uses.length !== AMO_SECRETS.length) bad.push(`only ${uses.join(', ')} of the AMO secrets`);
	const on = triggers(text);
	if (on.length !== 1 || on[0] !== 'release') bad.push(`started by ${on.join(', ') || 'nothing'}, not only by a release`);
	if (!/^ {2}release:\s*\n {4}types:\s*\[\s*released\s*\]/m.test(text)) bad.push('release types other than [released]');
	const secretLine = (l) => AMO_SECRETS.some((s) => new RegExp(`secrets\\.${s}\\b`).test(l));
	for (const j of jobs(text)) {
		if (!j.lines.some(secretLine)) continue;
		const cond = j.lines.find((l) => /^ {4}if:/.test(l)) ?? '';
		if (!/startsWith\(github\.ref, 'refs\/tags\/v'\)/.test(cond)) bad.push(`${j.name}: not limited to v* tags`);
		if (!/!github\.event\.release\.prerelease/.test(cond)) bad.push(`${j.name}: not kept from pre-releases`);
		const holding = steps(j.lines.join('\n')).filter((s) => s.some(secretLine));
		if (holding.length !== 1) bad.push(`${j.name}: the AMO secrets in ${holding.length} steps, not one`);
		for (const s of holding) {
			const envAt = s.findIndex((l) => /^\s+env:\s*$/.test(l));
			const runAt = s.findIndex((l) => /^\s+run:/.test(l));
			const inEnv = s.filter(secretLine).every((l, _i, all) => {
				const at = s.indexOf(l);
				return envAt >= 0 && at > envAt && (runAt < 0 || at < runAt) && all.length > 0;
			});
			if (!inEnv) bad.push(`${j.name}: an AMO secret outside the step's env`);
			const script = runAt >= 0 ? s.slice(runAt).join('\n') : '';
			if (/\bset\s+-[a-z]*x/.test(script)) bad.push(`${j.name}: set -x would print the secrets`);
			if (/\b(echo|printf)\b[^\n]*\$\{?WEB_EXT_API_(KEY|SECRET)/.test(script)) bad.push(`${j.name}: prints a secret`);
			if (!/if \[ -z "\$WEB_EXT_API_KEY" \] \|\| \[ -z "\$WEB_EXT_API_SECRET" \]; then[\s\S]*?::notice[\s\S]*?exit 0/.test(script))
				bad.push(`${j.name}: no notice and green end without the secrets`);
		}
	}
	return bad;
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

test('triggers reads the events of a workflow in its three forms', () => {
	assert.deepEqual(triggers('on: push\njobs:\n'), ['push']);
	assert.deepEqual(triggers('on: [push, pull_request]\n'), ['push', 'pull_request']);
	assert.deepEqual(triggers('on:\n  release:\n    types: [released]\n  push:\n    tags: ["v*"]\njobs:\n'), ['release', 'push']);
});

test('amoSecretProblems: one step of a release-only, tag-only job, from env, with a green skip without them (#754)', () => {
	const job = ({ on = '  release:\n    types: [released]\n', cond = "github.event_name == 'release' && startsWith(github.ref, 'refs/tags/v') && !github.event.release.prerelease", script = '          if [ -z "$WEB_EXT_API_KEY" ] || [ -z "$WEB_EXT_API_SECRET" ]; then\n            echo "::notice title=Not signed::no AMO credentials"\n            exit 0\n          fi\n          npx web-ext sign --channel=unlisted\n', extra = '' } = {}) =>
		`on:\n${on}permissions:\n  contents: read\njobs:\n  sign:\n    if: ${cond}\n    permissions:\n      contents: write\n    timeout-minutes: 30\n    steps:\n      - name: Sign\n        env:\n          WEB_EXT_API_KEY: \${{ secrets.AMO_JWT_ISSUER }}\n          WEB_EXT_API_SECRET: \${{ secrets.AMO_JWT_SECRET }}\n        run: |\n${script}${extra}`;
	assert.deepEqual(amoSecretProblems(job()), []);
	assert.deepEqual(amoSecretProblems('on: push\njobs:\n  a:\n    steps:\n      - run: echo\n'), [], 'no AMO secret, nothing to say');
	assert.deepEqual(amoSecretProblems(job({ on: '  release:\n    types: [released]\n  push:\n    tags: ["v*"]\n' })), [
		'started by release, push, not only by a release'
	]);
	assert.deepEqual(amoSecretProblems(job({ on: '  release:\n    types: [published]\n' })), ['release types other than [released]']);
	assert.deepEqual(amoSecretProblems(job({ cond: '!github.event.release.prerelease' })), ['sign: not limited to v* tags']);
	assert.deepEqual(amoSecretProblems(job({ cond: "startsWith(github.ref, 'refs/tags/v')" })), ['sign: not kept from pre-releases']);
	assert.deepEqual(amoSecretProblems(job({ script: '          set -eux\n          npx web-ext sign\n' })), [
		'sign: set -x would print the secrets',
		'sign: no notice and green end without the secrets'
	]);
	assert.deepEqual(
		amoSecretProblems(job({ extra: '          echo "$WEB_EXT_API_SECRET"\n' })),
		['sign: prints a secret']
	);
	assert.deepEqual(
		amoSecretProblems(job({ extra: '      - name: Again\n        env:\n          K: ${{ secrets.AMO_JWT_ISSUER }}\n        run: echo hi\n' })),
		['sign: the AMO secrets in 2 steps, not one', 'sign: no notice and green end without the secrets']
	);
	assert.deepEqual(
		amoSecretProblems(job({ script: '          npx web-ext sign --api-key ${{ secrets.AMO_JWT_ISSUER }}\n' })),
		['sign: an AMO secret outside the step\'s env', 'sign: no notice and green end without the secrets']
	);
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

test('unpinnedContainers wants digests on job containers and service images, in both forms', () => {
	const digest = '@sha256:' + 'b'.repeat(64);
	const wf = [
		'jobs:',
		'  a:',
		'    container: alpine:3.25',
		'  b:',
		`    container: "alpine:3.25${digest}" # pinned`,
		'  c:',
		'    container:',
		'      image: rust:1-alpine',
		'      options: --user root',
		'  d:',
		'    container:',
		`      image: alpine:3.25${digest}`,
		'    services:',
		'      db:',
		'        image: postgres:17',
		'      cache:',
		`        image: 'redis:8${digest}'`,
		'    steps:',
		'      - run: echo image: not-a-container'
	].join('\n');
	assert.deepEqual(unpinnedContainers(wf), ['alpine:3.25', 'rust:1-alpine', 'postgres:17']);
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

test('signingProblems: the publishing job signs its pushed digest; id-token: write nowhere else', () => {
	const wf = (job, top = '') => `permissions:\n  contents: read\n${top}jobs:\n${job}`;
	const perms = (idToken) => `    permissions:\n      packages: write\n${idToken ? '      id-token: write\n' : ''}`;
	const installer = '      - uses: sigstore/cosign-installer@881c63bd87e38389154debd8331404ce7ca8a3ab # v4.1.4\n';
	const push = (id = 'push') =>
		`      - ${id ? `id: ${id}\n        ` : ''}uses: docker/build-push-action@c3c9e263c25d99ce0380d002d59b67737d91b0dc # v7.4.0\n        with:\n          push: true\n`;
	const sign = (target, from = 'push') =>
		`      - name: Sign\n        env:\n          DIGEST: \${{ steps.${from}.outputs.digest }}\n        run: |\n          cosign sign --yes ${target}\n`;
	const good = `  image:\n${perms(true)}    steps:\n${push()}${installer}${sign('"ghcr.io/o/r@${DIGEST}"')}`;
	assert.deepEqual(signingProblems(wf(good)), []);
	assert.deepEqual(signingProblems(wf(good.replace('${DIGEST}"', '$DIGEST"'))), []);
	// by tag
	assert.deepEqual(signingProblems(wf(`  image:\n${perms(true)}    steps:\n${push()}${installer}${sign('ghcr.io/o/r:latest')}`)), [
		'image: cosign sign not by digest: cosign sign --yes ghcr.io/o/r:latest',
		'image: the image pushed by step push is not signed'
	]);
	// a digest that is not the pushed one
	assert.deepEqual(signingProblems(wf(`  image:\n${perms(true)}    steps:\n${push()}${installer}${sign('"r@$DIGEST"', 'scan')}`)), [
		'image: cosign sign not by the pushed digest: cosign sign --yes "r@$DIGEST"',
		'image: the image pushed by step push is not signed'
	]);
	// no signing at all, no installer, no id-token, no step id
	assert.deepEqual(signingProblems(wf(`  image:\n${perms(false)}    steps:\n${push('')}`)), [
		'image: publishes an image without id-token: write',
		'image: no sigstore/cosign-installer',
		'image: the push step has no id (its digest cannot be signed)'
	]);
	// id-token: write outside the publishing job, or at the top level
	const other = `  test:\n    permissions:\n      contents: read\n      id-token: write\n    steps:\n      - run: echo\n`;
	assert.deepEqual(signingProblems(wf(good + other)), ['test: id-token: write in a job that publishes no image']);
	assert.deepEqual(signingProblems(wf(good, '  id-token: write\n')), ['top level: id-token: write']);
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
	test(`${name}: job containers and services by digest`, () => assert.deepEqual(unpinnedContainers(text), []));
	test(`${name}: pushed images signed by digest, id-token: write only where they are`, () =>
		assert.deepEqual(signingProblems(text), []));
}

// The repository's own composite actions (#416): the step rules of the workflows hold inside them too.
const actionsDir = join(root, '.github', 'actions');
const composites = readdirSync(actionsDir, { withFileTypes: true })
	.filter((d) => d.isDirectory())
	.map((d) => ({ name: d.name, text: readFileSync(join(actionsDir, d.name, 'action.yml'), 'utf8') }));

for (const { name, text } of composites) {
	test(`actions/${name}: a composite action`, () => assert.match(text, /^runs:\n\s+using: composite$/m));
	test(`actions/${name}: actions pinned to commit SHAs`, () => assert.deepEqual(unpinnedUses(text), []));
	test(`actions/${name}: no expressions inside run scripts`, () => assert.deepEqual(runExpressions(text), []));
	test(`actions/${name}: checkouts do not keep the token`, () => assert.equal(checkoutsKeepingCredentials(text), 0));
	test(`actions/${name}: npm ci, never npm install`, () => assert.deepEqual(npmInstalls(text), []));
	test(`actions/${name}: no secrets`, () => assert.doesNotMatch(text, /secrets\./));
}

test('every local action a workflow uses exists', () => {
	for (const { name, text } of workflows) {
		for (const m of text.matchAll(/uses:\s*\.\/\.github\/actions\/([\w-]+)\s*$/gm)) {
			assert.ok(
				composites.some((c) => c.name === m[1]),
				`${name} uses ./.github/actions/${m[1]}`
			);
		}
	}
});

test('the AMO secrets: only in addon-sign.yml, and there only as amoSecretProblems allows (#754)', () => {
	for (const { name, text } of workflows) {
		assert.deepEqual(amoSecretProblems(text), [], name);
		if (name !== 'addon-sign.yml') assert.doesNotMatch(text, /AMO_JWT/, `${name} names an AMO secret`);
	}
	for (const { name, text } of composites) assert.doesNotMatch(text, /AMO_JWT/, `actions/${name}`);
	const sign = workflows.find((w) => w.name === 'addon-sign.yml');
	assert.ok(sign, 'addon-sign.yml signs the Firefox add-on');
	for (const s of AMO_SECRETS) assert.match(sign.text, new RegExp(`secrets\\.${s}\\b`));
});

test('addon-sign.yml signs unlisted, checks what it got and publishes the update manifest beside the .xpi (#754)', () => {
	const text = workflows.find((w) => w.name === 'addon-sign.yml').text;
	const code = text
		.split('\n')
		.filter((l) => !l.trim().startsWith('#'))
		.join('\n');
	assert.match(code, /web-ext sign --channel=unlisted\b/);
	assert.match(code, /npm ci --ignore-scripts\b/);
	assert.match(code, /sha256sum -c --ignore-missing SHA256SUMS/, 'the downloaded zip is the one the release lists');
	assert.match(code, /node scripts\/addon-update-manifest\.mjs\b/);
	assert.match(code, /gh release upload "\$TAG"[^\n]*updates\.json[^\n]*--clobber/);
	assert.match(code, /qinqin-addon-firefox-\$VERSION\.xpi/);
	// The secrets come after the checkout and the install, never before code the job did not choose runs.
	const order = ['actions/checkout@', 'npm ci --ignore-scripts', 'secrets.AMO_JWT_ISSUER', 'addon-update-manifest.mjs'];
	const at = order.map((s) => code.indexOf(s));
	assert.ok(at.every((n, i) => n >= 0 && (i === 0 || n > at[i - 1])), `in this order: ${order.join(', ')}`);
});

test('build.yml publishes the image from one job, and that job signs it (#450)', () => {
	const text = readFileSync(join(wfDir, 'build.yml'), 'utf8');
	const publishing = jobs(text).filter((j) => j.lines.some((l) => /^\s+push:\s*true\b/.test(l)));
	assert.deepEqual(publishing.map((j) => j.name), ['image']);
	const withIdToken = jobs(text).filter((j) => j.lines.some((l) => /^ {6}id-token:\s*write\b/.test(l)));
	assert.deepEqual(withIdToken.map((j) => j.name), ['image']);
	assert.match(publishing[0].lines.join('\n'), /\bcosign sign\b/);
});

test('speech-engine.yml builds in the runtime base of the Dockerfile, locked, and checks the crate licences', () => {
	const text = readFileSync(join(wfDir, 'speech-engine.yml'), 'utf8');
	const df = readFileSync(join(root, 'Dockerfile'), 'utf8');
	// The runtime stage is the last FROM; the sidecar is built and tested in that same pinned alpine:3.25 (D1, option a).
	const runtime = [...df.matchAll(/^FROM\s+(\S+)/gm)].at(-1)[1];
	assert.match(runtime, /^alpine:3\.25@sha256:[0-9a-f]{64}$/);
	const code = text
		.split('\n')
		.filter((l) => !l.trim().startsWith('#'))
		.join('\n');
	const container = /^ {4}container:\s*\n {6}image:\s*(\S+)/m.exec(code) ?? /^ {4}container:\s*(\S+)/m.exec(code);
	assert.equal(container?.[1], runtime);
	assert.doesNotMatch(code, /\brust:[\w.-]+/, 'no rust:* image (there is none for Alpine 3.25)');
	const cargo = code.match(/\bcargo (?:fetch|test|build|clippy|metadata)\b[^\n]*/g) ?? [];
	assert.ok(cargo.length >= 5, 'fetch, clippy, test, build and metadata');
	for (const cmd of cargo) assert.match(cmd, /--locked\b/, cmd);
	assert.match(code, /cargo metadata [^\n]*\| node scripts\/check-licences\.mjs cargo -/);
	assert.match(code, /node scripts\/speech-third-party\.mjs --check/);
	assert.match(code, /sha256sum -c/);
	assert.doesNotMatch(code, /download-binaries/);
});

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
