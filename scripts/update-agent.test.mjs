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

// A fake docker that logs its calls; `image inspect` answers from files the
// test writes (the tag's image ID before the pull, the pulled image's repo
// digests). A fake cosign logs its calls and exits with cosignExit.
function setup({ dockerFails = '', cosign = 'absent', cosignExit = 0, verify = '', digests = `${repo}@${digest}`, oldId = '' } = {}) {
	const dir = mkdtempSync(join(tmpdir(), '155-agent-'));
	const compose = join(dir, 'compose');
	const updates = join(dir, 'updates');
	const state = join(dir, 'state');
	mkdirSync(compose);
	mkdirSync(updates);
	writeFileSync(join(compose, '.env'), 'QINQIN_PORT=8080\nQINQIN_IMAGE=ghcr.io/elaktrato/qinqin:v0.9.0\n');
	const log = join(dir, 'docker.log');
	const docker = join(dir, 'docker');
	writeFileSync(join(dir, 'digests'), digests ? digests + '\n' : '');
	if (oldId) writeFileSync(join(dir, 'old-id'), oldId + '\n');
	writeFileSync(
		docker,
		`#!/bin/sh
echo "$*" >> "${log}"
if [ "$1 $2" = "image inspect" ]; then
	case "$*" in
	*RepoDigests*) cat "${join(dir, 'digests')}" ;;
	*) [ -f "${join(dir, 'old-id')}" ] || exit 1; cat "${join(dir, 'old-id')}" ;;
	esac
	exit 0
fi
case "$*" in *"${dockerFails}"*) [ -n "${dockerFails}" ] && exit 1 ;; esac
exit 0
`
	);
	chmodSync(docker, 0o755);
	const cosignLog = join(dir, 'cosign.log');
	const cosignBin = join(dir, 'cosign');
	if (cosign === 'present') {
		writeFileSync(cosignBin, `#!/bin/sh\necho "$*" >> "${cosignLog}"\nexit ${cosignExit}\n`);
		chmodSync(cosignBin, 0o755);
	}
	const conf = join(dir, 'agent.conf');
	writeFileSync(
		conf,
		`COMPOSE_DIR=${compose}\nUPDATES_DIR=${updates}\nIMAGE_REPO=${repo}\nSTATE_DIR=${state}\nDOCKER=${docker}\nCOSIGN=${cosignBin}\n` +
			(verify ? `VERIFY_SIGNATURE=${verify}\n` : '')
	);
	const request = (body) => writeFileSync(join(updates, 'request.json'), JSON.stringify(body) + '\n');
	const run = () => spawnSync('sh', [script], { env: { PATH: process.env.PATH, QINQIN_AGENT_CONF: conf }, encoding: 'utf8' });
	const status = () => JSON.parse(readFileSync(join(updates, 'status.json'), 'utf8'));
	const calls = () => (existsSync(log) ? readFileSync(log, 'utf8').trim().split('\n') : []);
	const cosignCalls = () => (existsSync(cosignLog) ? readFileSync(cosignLog, 'utf8').trim().split('\n') : []);
	const env = () => readFileSync(join(compose, '.env'), 'utf8');
	return { request, run, status, calls, cosignCalls, env, updates };
}

// The docker calls that change something (image inspect only reads).
const changes = (calls) => calls.filter((c) => !c.startsWith('image inspect'));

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
	assert.deepEqual(changes(a.calls()), ['pull ghcr.io/elaktrato/qinqin:v0.10.0', 'compose up -d qinqin']);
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
	assert.equal(changes(a.calls()).length, 2, 'docker ran again');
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
	assert.deepEqual(changes(a.calls()), ['pull ghcr.io/elaktrato/qinqin:v0.10.0']);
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

// #582: the agent checks the image's cosign signature before it recreates the
// container.
test('with cosign installed, the pulled digest is verified against the release workflow of its tag, then pinned', () => {
	const a = setup({ cosign: 'present' });
	a.request(good);
	const r = a.run();
	assert.equal(r.status, 0, r.stderr);
	assert.deepEqual(a.cosignCalls(), [
		`verify ${repo}@${digest} --certificate-identity https://github.com/Elaktrato/qinqin/.github/workflows/build.yml@refs/tags/v0.10.0 --certificate-oidc-issuer https://token.actions.githubusercontent.com`
	]);
	assert.deepEqual(changes(a.calls()), [`pull ${repo}:v0.10.0`, `tag ${repo}@${digest} ${repo}:v0.10.0`, 'compose up -d qinqin']);
	assert.equal(a.status().state, 'done');
	assert.match(a.status().message, /signature verified/);
	assert.match(a.env(), /^QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.10\.0$/m);
});

test('latest must be signed by a run on main', () => {
	const a = setup({ cosign: 'present' });
	a.request({ ...good, tag: 'latest' });
	assert.equal(a.run().status, 0);
	assert.match(a.cosignCalls()[0], /--certificate-identity https:\/\/github\.com\/Elaktrato\/qinqin\/\.github\/workflows\/build\.yml@refs\/heads\/main /);
});

test('a signature that does not verify refuses the update and puts the tag back', () => {
	const a = setup({ cosign: 'present', cosignExit: 1, oldId: 'sha256:' + '11'.repeat(32) });
	a.request({ ...good, tag: 'latest' });
	writeFileSync(join(dirname(a.updates), 'compose', '.env'), 'QINQIN_IMAGE=ghcr.io/elaktrato/qinqin:latest\n');
	assert.notEqual(a.run().status, 0);
	const st = a.status();
	assert.equal(st.state, 'failed');
	assert.match(st.message, /did not verify/);
	assert.deepEqual(changes(a.calls()), [`pull ${repo}:latest`, `tag sha256:${'11'.repeat(32)} ${repo}:latest`]);
	assert.equal(a.env(), 'QINQIN_IMAGE=ghcr.io/elaktrato/qinqin:latest\n');
});

test('a refused image that was new to the host is untagged, and the compose file is unchanged', () => {
	const a = setup({ cosign: 'present', cosignExit: 1 });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	assert.deepEqual(changes(a.calls()), [`pull ${repo}:v0.10.0`, `image rm ${repo}:v0.10.0`]);
	assert.match(a.env(), /QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.9\.0/);
});

test('a pulled image with no digest from the configured repository is refused', () => {
	for (const digests of ['', `evil.example.org/qinqin@${digest}`, `ghcrxio/elaktrato/qinqin@${digest}`, `${repo}@sha256:short`]) {
		const a = setup({ cosign: 'present', digests });
		a.request(good);
		assert.notEqual(a.run().status, 0, digests);
		assert.equal(a.status().state, 'failed', digests);
		assert.match(a.status().message, /no digest/, digests);
		assert.deepEqual(a.cosignCalls(), [], digests);
		assert.ok(!changes(a.calls()).includes('compose up -d qinqin'), digests);
	}
});

test('VERIFY_SIGNATURE=require refuses an update without cosign before pulling', () => {
	const a = setup({ verify: 'require' });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	assert.match(a.status().message, /cosign is not installed/);
	assert.deepEqual(a.calls(), []);
});

test('VERIFY_SIGNATURE=off never runs cosign, and says so', () => {
	const a = setup({ verify: 'off', cosign: 'present', cosignExit: 1 });
	a.request(good);
	assert.equal(a.run().status, 0);
	assert.deepEqual(a.cosignCalls(), []);
	assert.match(a.status().message, /signature not checked: VERIFY_SIGNATURE=off/);
});

test('an unknown VERIFY_SIGNATURE is refused', () => {
	const a = setup({ verify: 'maybe', cosign: 'present' });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	assert.equal(a.status().state, 'failed');
	assert.deepEqual(a.calls(), []);
});
