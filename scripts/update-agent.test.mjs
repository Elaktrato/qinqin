// The host agent of #155 (deploy/host-agent/qinqin-update.sh) against a fake
// docker: node --test scripts/update-agent.test.mjs
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { chmodSync, existsSync, lstatSync, mkdtempSync, readdirSync, readFileSync, symlinkSync, writeFileSync, mkdirSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const script = join(root, 'deploy', 'host-agent', 'qinqin-update.sh');
const nonce = '0123456789abcdef0123456789abcdef';

const digest = 'sha256:' + 'ab'.repeat(32);
const repo = 'ghcr.io/elaktrato/qinqin';
// cosign prints compact JSON; optional carries annotations, which the agent
// must not read a digest from.
const signed = (...ds) =>
	JSON.stringify(
		ds.map((d) => ({
			critical: { identity: { 'docker-reference': repo }, image: { 'docker-manifest-digest': d }, type: 'cosign container image signature' },
			optional: { note: { 'docker-manifest-digest': 'sha256:' + 'ff'.repeat(32) } }
		}))
	) + '\n';

// A fake docker that logs its calls and fails the ones that contain
// dockerFails. A fake cosign logs its verify calls, prints verifyOut and
// exits with cosignExit; `cosign version` prints cosignVersion.
function setup({ composePull = true, dockerFails = '', cosign = 'absent', cosignExit = 0, cosignVersion = 'v3.0.2', verifyOut = signed(digest), verify = '' } = {}) {
	const dir = mkdtempSync(join(tmpdir(), '155-agent-'));
	const compose = join(dir, 'compose');
	const updates = join(dir, 'updates');
	const state = join(dir, 'state');
	mkdirSync(compose);
	mkdirSync(updates);
	writeFileSync(join(compose, '.env'), 'QINQIN_PORT=8080\nQINQIN_IMAGE=ghcr.io/elaktrato/qinqin:v0.9.0\n');
	const log = join(dir, 'docker.log');
	const docker = join(dir, 'docker');
	writeFileSync(
		docker,
		`#!/bin/sh\nif [ "$*" = "compose up --help" ]; then ${composePull ? "echo '      --pull string   Pull image before running'" : 'echo'}; exit 0; fi\necho "$*" >> "${log}"\ncase "$*" in *"${dockerFails}"*) [ -n "${dockerFails}" ] && exit 1 ;; esac\nexit 0\n`
	);
	chmodSync(docker, 0o755);
	const cosignLog = join(dir, 'cosign.log');
	const cosignBin = join(dir, 'cosign');
	const homeLog = join(dir, 'cosign.home');
	if (cosign === 'present') {
		writeFileSync(join(dir, 'verify.out'), verifyOut);
		writeFileSync(
			cosignBin,
			`#!/bin/sh
if [ "$1" = version ]; then printf 'GitVersion:    %s\\n' "${cosignVersion}"; exit 0; fi
echo "$*" >> "${cosignLog}"
echo 'Verification for ${repo}@sha256:${'ee'.repeat(32)} --' >&2
printf '%s' "$HOME" > "${homeLog}"
cat "${join(dir, 'verify.out')}"
exit ${cosignExit}
`
		);
		chmodSync(cosignBin, 0o755);
	}
	const conf = join(dir, 'agent.conf');
	writeFileSync(
		conf,
		`COMPOSE_DIR=${compose}\nUPDATES_DIR=${updates}\nIMAGE_REPO=${repo}\nSTATE_DIR=${state}\nDOCKER=${docker}\nCOSIGN=${cosignBin}\n` +
			(verify ? `VERIFY_SIGNATURE=${verify}\n` : '')
	);
	const request = (body) => writeFileSync(join(updates, 'request.json'), JSON.stringify(body) + '\n');
	const run = (extra = {}) => spawnSync('sh', [script], { env: { PATH: process.env.PATH, QINQIN_AGENT_CONF: conf, ...extra }, encoding: 'utf8' });
	const status = () => JSON.parse(readFileSync(join(updates, 'status.json'), 'utf8'));
	const calls = () => (existsSync(log) ? readFileSync(log, 'utf8').trim().split('\n') : []);
	const cosignCalls = () => (existsSync(cosignLog) ? readFileSync(cosignLog, 'utf8').trim().split('\n') : []);
	const cosignHome = () => readFileSync(homeLog, 'utf8');
	const env = () => readFileSync(join(compose, '.env'), 'utf8');
	return { request, run, status, calls, cosignCalls, cosignHome, env, updates, state };
}

const good = { version: 1, id: 4, nonce, tag: 'v0.10.0', requestedAt: '2026-12-01T10:00:00Z' };

test('no request: nothing happens', () => {
	const a = setup();
	const r = a.run();
	assert.equal(r.status, 0, r.stderr);
	assert.deepEqual(a.calls(), []);
	assert.equal(existsSync(join(a.updates, 'status.json')), false);
});

test('a request pins the tag, pulls and recreates the service, and reports done', () => {
	const a = setup();
	a.request(good);
	const r = a.run();
	assert.equal(r.status, 0, r.stderr);
	assert.deepEqual(a.calls(), ['pull ghcr.io/elaktrato/qinqin:v0.10.0', 'compose up -d qinqin']);
	assert.match(a.env(), /^QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.10\.0$/m);
	assert.match(a.env(), /^QINQIN_PORT=8080$/m);
	const st = a.status();
	assert.equal(st.nonce, nonce);
	assert.equal(st.state, 'done');
	assert.match(st.message, /signature not checked: cosign is not installed/);
	assert.match(st.at, /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/);
	assert.equal(existsSync(join(a.updates, 'request.json')), false);
});

test('the same nonce is refused the second time', () => {
	const a = setup();
	a.request(good);
	a.run();
	a.request(good);
	const r = a.run();
	assert.notEqual(r.status, 0);
	assert.equal(a.status().state, 'failed');
	assert.equal(a.calls().length, 2, 'docker ran again');
});

test('the request cannot choose the repository or smuggle a command', () => {
	for (const tag of ['v1.0.0;reboot', '$(reboot)', 'evil/image:latest', 'v1', '']) {
		const a = setup();
		a.request({ ...good, tag, image: 'evil.example.org/x' });
		const r = a.run();
		assert.notEqual(r.status, 0, tag);
		assert.equal(a.status().state, 'failed', tag);
		assert.deepEqual(a.calls(), [], tag);
		assert.match(a.env(), /QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.9\.0/);
	}
	const a = setup();
	a.request({ ...good, image: 'evil.example.org/x' });
	a.run();
	assert.match(a.env(), /^QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.10\.0$/m);
});

test('a request without a valid nonce is refused', () => {
	const a = setup();
	a.request({ ...good, nonce: 'short' });
	assert.notEqual(a.run().status, 0);
	assert.equal(a.status().state, 'failed');
	assert.deepEqual(a.calls(), []);
});

test('latest stays latest, and a missing QINQIN_IMAGE line is added', () => {
	const a = setup();
	writeFileSync(join(dirname(a.updates), 'compose', '.env'), 'QINQIN_PORT=8080\n');
	a.request({ ...good, tag: 'latest' });
	assert.equal(a.run().status, 0);
	assert.match(a.env(), /^QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:latest$/m);
});

test('a failing pull is reported', () => {
	const a = setup({ dockerFails: 'pull' });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	const st = a.status();
	assert.equal(st.state, 'failed');
	assert.match(st.message, /pull failed/);
	assert.deepEqual(a.calls(), ['pull ghcr.io/elaktrato/qinqin:v0.10.0']);
	assert.match(a.env(), /QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.9\.0/, 'the compose file changed before the pull');
});

// #330 review infra-1: the shared updates directory is writable by the
// container, which may plant symlinks there. The agent runs as root on the
// host, so it must never follow one.
test('a request.taken symlink to a host directory does not receive the request', () => {
	const a = setup();
	const hostDir = join(dirname(a.updates), 'host-cron.d');
	mkdirSync(hostDir);
	writeFileSync(join(a.updates, 'request.json'), '* * * * * root id > /tmp/pwned\n');
	symlinkSync(hostDir, join(a.updates, 'request.taken'));
	a.run();
	assert.deepEqual(readdirSync(hostDir), []);
	assert.deepEqual(a.calls(), []);
});

test('planted status symlinks never overwrite a host file', () => {
	const a = setup();
	const hostFile = join(dirname(a.updates), 'shadow');
	writeFileSync(hostFile, 'precious host file\n');
	symlinkSync(hostFile, join(a.updates, 'status.json'));
	// The container cannot see host PIDs, so it sprays a range of .status.<pid>.
	const base = spawnSync('sh', ['-c', 'echo $$'], { encoding: 'utf8' }).stdout.trim();
	for (let p = Number(base); p < Number(base) + 3000; p++) symlinkSync(hostFile, join(a.updates, `.status.${p}`));
	a.request(good);
	const r = a.run();
	assert.equal(r.status, 0, r.stderr);
	assert.equal(readFileSync(hostFile, 'utf8'), 'precious host file\n');
	assert.equal(lstatSync(join(a.updates, 'status.json')).isSymbolicLink(), false);
	assert.equal(a.status().state, 'done');
});

test('a request.json that is a symlink is refused without reading its target', () => {
	const a = setup();
	const hostFile = join(dirname(a.updates), 'elsewhere.json');
	writeFileSync(hostFile, JSON.stringify(good) + '\n');
	symlinkSync(hostFile, join(a.updates, 'request.json'));
	const r = a.run();
	assert.notEqual(r.status, 0);
	assert.deepEqual(a.calls(), []);
	assert.equal(a.status().state, 'failed');
	assert.equal(existsSync(join(a.updates, 'request.json')), false);
	assert.equal(readFileSync(hostFile, 'utf8'), JSON.stringify(good) + '\n');
});

test('a request.json that is not a regular file (a FIFO) is refused without hanging', () => {
	const a = setup();
	const mk = spawnSync('mkfifo', [join(a.updates, 'request.json')]);
	if (mk.status !== 0) return;
	const r = spawnSync('sh', [script], {
		env: { PATH: process.env.PATH, QINQIN_AGENT_CONF: join(dirname(a.updates), 'agent.conf') },
		encoding: 'utf8',
		timeout: 10000
	});
	assert.equal(r.error, undefined, 'the agent hung on a FIFO');
	assert.notEqual(r.status, 0);
	assert.deepEqual(a.calls(), []);
});

test('the agent leaves no file of its own with a predictable name in the shared directory', () => {
	const a = setup();
	a.request(good);
	assert.equal(a.run().status, 0);
	assert.deepEqual(readdirSync(a.updates).sort(), ['status.json']);
});

// #582: the agent checks the image's cosign signature before it changes
// anything, then pulls the digest it checked.
const fixedOld = /QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.9\.0/;

test('with cosign installed, the tag is verified against the release workflow of that tag, then its digest is pulled and tagged', () => {
	const a = setup({ cosign: 'present' });
	a.request(good);
	const r = a.run();
	assert.equal(r.status, 0, r.stderr);
	assert.deepEqual(a.cosignCalls(), [
		`verify ${repo}:v0.10.0 --certificate-identity https://github.com/Elaktrato/qinqin/.github/workflows/build.yml@refs/tags/v0.10.0 --certificate-oidc-issuer https://token.actions.githubusercontent.com`
	]);
	assert.deepEqual(a.calls(), [`pull ${repo}@${digest}`, `tag ${repo}@${digest} ${repo}:v0.10.0`, 'compose up -d --pull never qinqin']);
	assert.equal(a.status().state, 'done');
	assert.match(a.status().message, /signature verified \(sha256:ab/);
	assert.match(a.env(), /^QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.10\.0$/m);
});

test('cosign gets a HOME under systemd, which sets none', () => {
	const a = setup({ cosign: 'present' });
	a.request(good);
	assert.equal(a.run().status, 0);
	const own = spawnSync('sh', ['-c', 'getent passwd "$(id -u)" | cut -d: -f6'], { encoding: 'utf8' }).stdout.trim();
	assert.equal(a.cosignHome(), own || a.state, "the account's own home, where the registry logins are");
	const b = setup({ cosign: 'present' });
	b.request(good);
	assert.equal(b.run({ HOME: '/root' }).status, 0);
	assert.equal(b.cosignHome(), '/root', 'a HOME that is set is kept');
});

test('latest must be signed by a run on main', () => {
	const a = setup({ cosign: 'present' });
	a.request({ ...good, tag: 'latest' });
	assert.equal(a.run().status, 0);
	assert.match(a.cosignCalls()[0], /^verify ghcr\.io\/elaktrato\/qinqin:latest --certificate-identity https:\/\/github\.com\/Elaktrato\/qinqin\/\.github\/workflows\/build\.yml@refs\/heads\/main /);
});

test('a signature that does not verify refuses the update before docker runs', () => {
	const a = setup({ cosign: 'present', cosignExit: 1, verifyOut: '' });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	const st = a.status();
	assert.equal(st.state, 'failed');
	assert.match(st.message, /could not be verified/);
	assert.deepEqual(a.calls(), []);
	assert.match(a.env(), fixedOld);
});

test('cosign output without exactly one digest is refused', () => {
	for (const verifyOut of ['', '[]', signed('sha256:short'), signed(digest, 'sha256:' + 'cd'.repeat(32))]) {
		const a = setup({ cosign: 'present', verifyOut });
		a.request(good);
		assert.notEqual(a.run().status, 0, verifyOut);
		assert.match(a.status().message, /no single verified digest/, verifyOut);
		assert.deepEqual(a.calls(), [], verifyOut);
	}
	const a = setup({ cosign: 'present', verifyOut: signed(digest, digest) });
	a.request(good);
	assert.equal(a.run().status, 0, 'two signatures on one digest');
});

test('cosign older than version 3 is refused with its own message', () => {
	const a = setup({ cosign: 'present', cosignVersion: 'v2.4.1' });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	assert.match(a.status().message, /cosign 3 or newer/);
	assert.deepEqual(a.cosignCalls(), []);
	assert.deepEqual(a.calls(), []);
});

test('a failing pull or tag of the verified digest leaves the compose file alone', () => {
	for (const dockerFails of ['pull', 'tag']) {
		const a = setup({ cosign: 'present', dockerFails });
		a.request(good);
		assert.notEqual(a.run().status, 0, dockerFails);
		assert.equal(a.status().state, 'failed', dockerFails);
		assert.ok(!a.calls().some((c) => c.startsWith('compose up')), dockerFails);
		assert.match(a.env(), fixedOld, dockerFails);
	}
});

test('VERIFY_SIGNATURE=require refuses an update without cosign before pulling', () => {
	const a = setup({ verify: 'require' });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	assert.match(a.status().message, /cosign is not installed/);
	assert.deepEqual(a.calls(), []);
});

test('VERIFY_SIGNATURE=off never runs cosign, pulls the tag, and says so', () => {
	const a = setup({ verify: 'off', cosign: 'present', cosignExit: 1 });
	a.request(good);
	assert.equal(a.run().status, 0);
	assert.deepEqual(a.cosignCalls(), []);
	assert.deepEqual(a.calls(), [`pull ${repo}:v0.10.0`, 'compose up -d qinqin']);
	assert.match(a.status().message, /signature not checked: VERIFY_SIGNATURE=off/);
});

test('an unknown VERIFY_SIGNATURE is refused', () => {
	const a = setup({ verify: 'maybe', cosign: 'present' });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	assert.equal(a.status().state, 'failed');
	assert.deepEqual(a.calls(), []);
});

test('output shaped like cosign 3 (a leading newline, the signature and SBOM attestations on one digest) gives that digest', () => {
	const entry = (type) => ({ critical: { identity: { 'docker-reference': repo }, image: { 'docker-manifest-digest': digest }, type }, optional: {} });
	const verifyOut = '\n' + JSON.stringify([entry('cosign container image signature'), entry('https://spdx.dev/Document'), entry('https://cyclonedx.org/bom')]) + '\n';
	const a = setup({ cosign: 'present', verifyOut });
	a.request(good);
	const r = a.run();
	assert.equal(r.status, 0, r.stderr);
	assert.equal(a.calls()[0], `pull ${repo}@${digest}`);
});

test('a Compose without up --pull is refused before the host changes', () => {
	const a = setup({ cosign: 'present', composePull: false });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	assert.match(a.status().message, /docker compose is too old/);
	assert.deepEqual(a.calls(), []);
	assert.match(a.env(), fixedOld);
});

// The shared directory's path is the agent's too: when it sits in a directory
// the container owns, the container can swap it for a link to a host
// directory. The agent refuses such a directory before it moves anything.
test('an UPDATES_DIR swapped for a link does not steer the agent into a host directory', () => {
	const dir = mkdtempSync(join(tmpdir(), '155-agent-dir-'));
	const compose = join(dir, 'compose');
	const data = join(dir, 'data');
	const hostDir = join(dir, 'host-etc');
	for (const d of [compose, data, hostDir]) mkdirSync(d);
	writeFileSync(join(compose, '.env'), 'QINQIN_IMAGE=ghcr.io/elaktrato/qinqin:v0.9.0\n');
	const docker = join(dir, 'docker');
	writeFileSync(docker, '#!/bin/sh\nif [ "$*" = "compose up --help" ]; then echo "      --pull string"; fi\nexit 0\n');
	chmodSync(docker, 0o755);
	const updates = join(data, 'updates');
	symlinkSync(hostDir, updates);
	writeFileSync(join(hostDir, 'request.json'), JSON.stringify({ nonce, tag: 'v0.10.0' }));
	const conf = join(dir, 'agent.conf');
	writeFileSync(conf, `COMPOSE_DIR=${compose}\nUPDATES_DIR=${updates}\nIMAGE_REPO=${repo}\nSTATE_DIR=${join(dir, 'state')}\nDOCKER=${docker}\nVERIFY_SIGNATURE=off\n`);
	const r = spawnSync('sh', [script], { env: { PATH: process.env.PATH, QINQIN_AGENT_CONF: conf }, encoding: 'utf8' });
	assert.notEqual(r.status, 0);
	assert.match(r.stderr, /refusing UPDATES_DIR/);
	assert.equal(existsSync(join(hostDir, 'status.json')), false);
	assert.equal(existsSync(join(hostDir, 'request.json')), true);
});
